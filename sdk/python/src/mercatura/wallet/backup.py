# SPDX-License-Identifier: MIT
"""Authenticated bounded SQLite snapshots. No plaintext seed export or overwrites."""
from dataclasses import dataclass
from contextlib import contextmanager
from pathlib import Path
import hashlib,json,os,shutil,sqlite3,stat,tempfile,time,uuid
from functools import wraps
from mercatura.crypto import NativeLibrary
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,ResourceError
from mercatura.transactions.journal import SubmissionJournal
from .independent import WalletKind
from .independent_store import WalletDatabase,_encode,_decode as decode_identity,_path,_file
from .encryption import EncryptedWallet,custody_context
from .storage import WalletStateStore
from .sync import _save

MAGIC=b'MCA6BKP1'

@dataclass(frozen=True)
class BackupPolicy:
    chunk_bytes: int=65536
    maximum_snapshot_bytes: int=1073741824
    maximum_seconds: int=120
    copy_pages: int=128
    minimum_free_bytes: int=67108864
    def __post_init__(self):
        for v,low,high in ((self.chunk_bytes,4096,1048576),(self.maximum_snapshot_bytes,1048576,2**50),(self.maximum_seconds,1,86400),(self.copy_pages,1,4096),(self.minimum_free_bytes,0,2**63-1)):
            if type(v) is not int or not low<=v<=high:raise ValidationError(4001)

@dataclass(frozen=True)
class BackupReceipt:
    backup_id: str
    category: str
    path: Path
    snapshot_bytes: int
    sha256: str


def storage_errors(function):
    @wraps(function)
    def call(*args,**kwargs):
        try:return function(*args,**kwargs)
        except FileExistsError:raise WalletError(6011) from None
        except (OSError,sqlite3.DatabaseError):raise ResourceError(9008) from None
    return call


def _canonical(value):return json.dumps(value,sort_keys=True,separators=(',',':'),ensure_ascii=True,allow_nan=False).encode('ascii')
def _budget(policy,parent,deadline):
    if time.monotonic()>deadline or shutil.disk_usage(parent).free<policy.minimum_free_bytes:raise ResourceError(9008)
def _hash(path,*,policy=None,deadline=None):
    digest=hashlib.sha256()
    with open(path,'rb') as stream:
        for data in iter(lambda:stream.read(1048576),b''):
            if policy is not None:_budget(policy,Path(path).parent,deadline)
            digest.update(data)
    return digest.hexdigest()
def _fsync_dir(path):
    fd=os.open(path,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(fd)
    finally:os.close(fd)
def _create(path):return os.fdopen(os.open(path,os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW|os.O_WRONLY,0o600),'wb')
def _read(stream,size):
    data=stream.read(size)
    if len(data)!=size:raise WalletError(6008)
    return data

def _context(header,index,chunk,length):
    return b'SDK6BAK1'+hashlib.sha256(_canonical(header)).digest()+uuid.UUID(header['backup_id']).bytes+decode_identity(header['identity']).network.genesis_bytes+index.to_bytes(4,'little')+chunk.to_bytes(8,'little')+length.to_bytes(4,'little')+(1).to_bytes(8,'little')

def _fingerprint(db):
    return [db.execute('SELECT revision FROM wallet_sync WHERE singleton=1').fetchone()[0],db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_keys').fetchone()[0],db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0],db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_audit').fetchone()[0],(db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone() or (0,))[0]]


def _snapshot(connection,destination,policy,deadline):
    with _create(destination):pass
    target=sqlite3.connect(destination)
    def progress(status,remaining,total):
        _budget(policy,destination.parent,deadline)
        if total*connection.execute('PRAGMA page_size').fetchone()[0]>policy.maximum_snapshot_bytes:raise ResourceError(9008)
    try:connection.backup(target,pages=policy.copy_pages,progress=progress,sleep=.05)
    finally:target.close()
    with open(destination,'rb') as stream:os.fsync(stream.fileno())


def _validate_submission_snapshots(wallet_path,journal_path,policy,deadline):
    with WalletDatabase(wallet_path) as database:
        with database._atomic(write=False) as db:needed=db.execute('SELECT 1 FROM wallet_submissions LIMIT 1').fetchone() is not None
        if needed and journal_path is None:raise WalletError(6008)
        if journal_path is None:return
        with SubmissionJournal(journal_path) as journal:
            after=0
            while True:
                with database._atomic(write=False) as db:
                    rows=tuple(db.execute('SELECT s.operation_sequence,s.journal_id,s.raw_hash,o.operation,o.state FROM wallet_submissions s JOIN wallet_operations o ON o.sequence=s.operation_sequence WHERE s.operation_sequence>? ORDER BY s.operation_sequence LIMIT 128',(after,)))
                if not rows:break
                for sequence,journal_id,raw_hash,operation,state in rows:
                    _budget(policy,wallet_path.parent,deadline);record=journal.evidence(journal_id)
                    if record is None:
                        # The durable DB intent can precede journal preparation. That
                        # incomplete boundary is retained and remains reconciliation-held.
                        if state not in ('SUBMITTING','AMBIGUOUS','RECONCILIATION'):raise WalletError(6008)
                    else:
                        value=record['evidence'];scope=dict(wallet_id=database.identity.wallet_id,identity_sha256=hashlib.sha256(_encode(database.identity).encode('ascii')).hexdigest())
                        try:matches=record['kind']=='broadcast' and value['scope']==scope and value['operation']==operation and hashlib.sha256(bytes.fromhex(value['raw'])).hexdigest()==raw_hash
                        except (KeyError,TypeError,ValueError):raise WalletError(6008) from None
                        if not matches:raise WalletError(6008)
                    after=sequence


@contextmanager
def _key(source,native):
    if type(source) is EncryptedWallet:
        with source._custody() as key:yield source.database,source._native,key,'FULL_ENCRYPTED_WALLET'
    elif type(source) is WalletDatabase and source.identity.kind==WalletKind.WATCH_ONLY and type(native) is NativeLibrary:
        with native.wallet_key() as key:yield source,native,key,'WATCH_ONLY'
    else:raise ValidationError(4001)


@storage_errors
def create_backup(source,destination,password,*,native=None,journal=None,authorize=False,policy=None):
    if authorize is not True:raise FinancialSafetyError(8007)
    policy=BackupPolicy() if policy is None else policy
    if type(policy) is not BackupPolicy or journal is not None and type(journal) is not SubmissionJournal:raise ValidationError(4001)
    destination=_path(destination)
    if destination.exists() or destination.is_symlink():raise WalletError(6011)
    deadline=time.monotonic()+policy.maximum_seconds;_budget(policy,destination.parent,deadline)
    backup_id=str(uuid.uuid4())
    with tempfile.TemporaryDirectory(prefix='.sdk6-backup-',dir=destination.parent) as temp,_key(source,native) as (database,native,key,category):
        temp=Path(temp);identity=database.identity
        with database._atomic(write=False) as db:
            if db.execute('SELECT 1 FROM wallet_submissions LIMIT 1').fetchone() and journal is None:raise WalletError(6007)
            if category=='WATCH_ONLY' and (db.execute('SELECT 1 FROM encrypted_vault LIMIT 1').fetchone() or db.execute('SELECT 1 FROM encrypted_imports LIMIT 1').fetchone()):raise WalletError(6008)
            _snapshot(db,temp/'wallet.sqlite',policy,deadline)
        names=['wallet.sqlite']
        if journal is not None:
            with journal._lock:
                journal._check();_snapshot(journal._db,temp/'journal.sqlite',policy,deadline)
            names.append('journal.sqlite')
        _validate_submission_snapshots(temp/'wallet.sqlite',temp/'journal.sqlite' if len(names)==2 else None,policy,deadline)
        snapshot=sqlite3.connect(temp/'wallet.sqlite')
        try:fingerprint=_fingerprint(snapshot)
        finally:snapshot.close()
        files=[dict(name=name,size=(temp/name).stat().st_size,sha256=_hash(temp/name,policy=policy,deadline=deadline)) for name in names]
        if sum(item['size'] for item in files)>policy.maximum_snapshot_bytes:raise ResourceError(9008)
        wrapped=key.wrap(password,custody_context(identity,backup_id,0))
        header=dict(version=1,backup_id=backup_id,category=category,identity=_encode(identity),chunk_bytes=policy.chunk_bytes,files=files,fingerprint=fingerprint,wrapped_key=wrapped.hex())
        encoded=_canonical(header)
        if len(encoded)>8192:raise ResourceError(9008)
        stage=temp/'container'
        with _create(stage) as output:
            output.write(MAGIC+len(encoded).to_bytes(4,'little')+encoded)
            for index,item in enumerate(files):
                with open(temp/item['name'],'rb') as data:
                    chunk=0
                    while True:
                        plain=data.read(policy.chunk_bytes)
                        if not plain:break
                        _budget(policy,destination.parent,deadline)
                        envelope=key.seal_chunk(plain,_context(header,index,chunk,len(plain)));output.write(len(envelope).to_bytes(4,'little')+envelope);chunk+=1
            output.flush();os.fsync(output.fileno())
        digest=_hash(stage,policy=policy,deadline=deadline);_budget(policy,destination.parent,deadline)
        os.link(stage,destination,follow_symlinks=False);stage.unlink();_fsync_dir(destination.parent)
        # Receipt is separate from publication. On failure, retain the valid no-overwrite file.
        with database._atomic() as db:_save(db,'__sdk6_backup',dict(backup_id=backup_id,category=category,sha256=digest,fingerprint=fingerprint),True)
        return BackupReceipt(backup_id,category,destination,sum(item['size'] for item in files),digest)


def _header(stream,policy,network):
    if _read(stream,8)!=MAGIC:raise WalletError(6008)
    length=int.from_bytes(_read(stream,4),'little')
    if not 2<=length<=8192:raise WalletError(6008)
    encoded=_read(stream,length)
    try:
        header=json.loads(encoded);identity=decode_identity(header['identity'])
        if _canonical(header)!=encoded or set(header)!={'version','backup_id','category','identity','chunk_bytes','files','fingerprint','wrapped_key'}:raise ValueError()
        if header['version']!=1 or type(header['version']) is not int or str(uuid.UUID(header['backup_id']))!=header['backup_id'] or uuid.UUID(header['backup_id']).version!=4:raise ValueError()
        if identity.network!=network:raise WalletError(6010)
        if header['category'] not in ('FULL_ENCRYPTED_WALLET','WATCH_ONLY') or (header['category']=='WATCH_ONLY')!=(identity.kind==WalletKind.WATCH_ONLY):raise ValueError()
        if type(header['chunk_bytes']) is not int or not 4096<=header['chunk_bytes']<=1048576 or type(header['files']) is not list or len(header['files']) not in (1,2):raise ValueError()
        for index,item in enumerate(header['files']):
            if type(item) is not dict or set(item)!={'name','size','sha256'} or item['name']!=('wallet.sqlite' if index==0 else 'journal.sqlite') or type(item['size']) is not int or not 4096<=item['size']<=policy.maximum_snapshot_bytes or type(item['sha256']) is not str or len(item['sha256'])!=64 or bytes.fromhex(item['sha256']).hex()!=item['sha256']:raise ValueError()
        if sum(item['size'] for item in header['files'])>policy.maximum_snapshot_bytes or len(bytes.fromhex(header['wrapped_key']))!=124:raise ValueError()
        if type(header['fingerprint']) is not list or len(header['fingerprint'])!=5 or any(type(x) is not int or not 0<=x<2**63 for x in header['fingerprint']):raise ValueError()
        return header,identity
    except (ValueError,TypeError,KeyError,UnicodeError,RecursionError):raise WalletError(6008) from None


@storage_errors
def restore_backup(source,destination_directory,password,network,*,native,authorize=False,policy=None):
    """Authenticates before SQLite parsing; returns new wallet/journal directory locked."""
    if authorize is not True:raise FinancialSafetyError(8007)
    policy=BackupPolicy() if policy is None else policy
    if type(policy) is not BackupPolicy or type(native) is not NativeLibrary:raise ValidationError(4001)
    source=_path(source);before=_file(source);source_stat=source.stat();stamp=(source_stat.st_size,source_stat.st_mtime_ns,source_stat.st_ctime_ns);destination=_path(destination_directory)
    if destination.exists() or destination.is_symlink():raise WalletError(6011)
    deadline=time.monotonic()+policy.maximum_seconds;_budget(policy,destination.parent,deadline)
    with tempfile.TemporaryDirectory(prefix='.sdk6-restore-',dir=destination.parent) as temp:
        temp=Path(temp)
        with open(source,'rb') as stream:
            if (os.fstat(stream.fileno()).st_dev,os.fstat(stream.fileno()).st_ino)!=before:raise WalletError(6008)
            header,identity=_header(stream,policy,network)
            with native.unwrap_wallet_key(password,custody_context(identity,header['backup_id'],0),bytes.fromhex(header['wrapped_key'])) as key:
                for index,item in enumerate(header['files']):
                    with _create(temp/item['name']) as output:
                        remaining=item['size'];chunk=0;digest=hashlib.sha256()
                        while remaining:
                            _budget(policy,destination.parent,deadline);size=min(remaining,header['chunk_bytes']);length=int.from_bytes(_read(stream,4),'little')
                            if length!=size+56:raise WalletError(6008)
                            plain=key.open_chunk(_read(stream,length),_context(header,index,chunk,size));output.write(plain);digest.update(plain);remaining-=size;chunk+=1
                        if digest.hexdigest()!=item['sha256']:raise WalletError(6008)
                        output.flush();os.fsync(output.fileno())
                if stream.read(1):raise WalletError(6008)
                if len(header['files'])==2:
                    with SubmissionJournal(temp/'journal.sqlite'):pass
                _validate_submission_snapshots(temp/'wallet.sqlite',temp/'journal.sqlite' if len(header['files'])==2 else None,policy,deadline)
                with WalletDatabase(temp/'wallet.sqlite') as database:
                    if database.identity!=identity:raise WalletError(6008)
                    if header['category']=='WATCH_ONLY':
                        with database._atomic(write=False) as db:
                            if db.execute('SELECT 1 FROM encrypted_vault LIMIT 1').fetchone() or db.execute('SELECT 1 FROM encrypted_imports LIMIT 1').fetchone():raise WalletError(6008)
                    else:
                        vault=database.vault()
                        if vault is None:raise WalletError(6008)
                        record,generation,wrapped,cipher=vault
                        from .independent import WalletSession
                        with key.open_seed(custody_context(identity,record,1),cipher) as master:
                            # Session takes ownership only after successful identity/root check.
                            session=WalletSession(identity,master=master);session.close()
                        after=0
                        while True:
                            with database._atomic(write=False) as db:
                                rows=tuple(db.execute("SELECT k.sequence,k.record_id,k.public_key,k.commitment,CASE WHEN typeof(e.cipher)='blob' AND length(e.cipher)=88 THEN e.cipher END FROM wallet_keys k LEFT JOIN encrypted_imports e ON e.key_sequence=k.sequence WHERE k.origin='IMPORTED' AND k.state='READY' AND k.sequence>? ORDER BY k.sequence LIMIT 128",(after,)))
                            if not rows:break
                            for sequence,record_id,public_bytes,commitment,ciphertext in rows:
                                _budget(policy,destination.parent,deadline)
                                if ciphertext is None:raise WalletError(6008)
                                with key.open_seed(custody_context(identity,record_id,2),ciphertext) as child:
                                    secret,public=child.keypair()
                                    with secret,public:
                                        if public.export()!=public_bytes or public.standard_commitment().hex()!=commitment:raise WalletError(6008)
                                after=sequence
                        with database._atomic() as db:db.execute('UPDATE encrypted_vault SET wrapped_key=?,generation=generation+1 WHERE singleton=1',(key.wrap(password,custody_context(identity,record,0)),))
                    from .recovery_state import initialize_recovery
                    initialize_recovery(database,header['category'],dict(backup_id=header['backup_id'],source_sha256=_hash(source,policy=policy,deadline=deadline)))
            after=source.stat()
            if _file(source)!=before or (after.st_size,after.st_mtime_ns,after.st_ctime_ns)!=stamp:raise WalletError(6008)
        # Claim a new empty directory exclusively; atomic rename replaces only our claim.
        os.mkdir(destination,0o700);claim=destination.stat()
        try:
            _budget(policy,destination.parent,deadline)
            if destination.is_symlink() or destination.stat().st_ino!=claim.st_ino or any(destination.iterdir()):raise WalletError(6011)
            _fsync_dir(temp);os.rename(temp,destination);_fsync_dir(destination.parent)
        except BaseException:
            if destination.is_dir() and destination.stat().st_ino==claim.st_ino and not any(destination.iterdir()):destination.rmdir()
            raise
        return destination


def backup_freshness(database):
    if type(database) is not WalletDatabase:raise ValidationError(4001)
    from .sync import _checkpoint
    from .recovery_state import recovery_held
    with database._atomic(write=False) as db:
        saved=_checkpoint(db,'__sdk6_backup')
        if saved is None:return 'UNKNOWN'
        if recovery_held(db) or db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():return 'UNKNOWN'
        return 'CURRENT' if saved.get('fingerprint')==_fingerprint(db) else 'STALE'
