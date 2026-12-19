# SPDX-License-Identifier: MIT
"""Explicit portable recovery and bounded issuance/history recovery. No mutation retry."""
from pathlib import Path
from dataclasses import dataclass
import hashlib,os,tempfile,uuid
from mercatura.crypto import NativeLibrary
from mercatura.addresses import Address
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CompatibilityError
from mercatura.transactions.wire import decode_transaction
from .independent import WalletIdentity,WalletKind,_root
from .independent_store import WalletDatabase,_path,_file
from .encryption import EncryptedWallet,custody_context
from .keys import coordinate,PublicKeyRecord
from .backup import _create,_fsync_dir,_hash,storage_errors
from .storage import WalletStateStore
from .sync import _checkpoint,_save,WalletSynchronizer
from .provider import Availability
from .recovery_state import RECOVERY,recovery_state,initialize_recovery

RANGES='__sdk6_recover_account:'
VERIFY='__sdk6_recover_verify'


def _evidence(value):
    if type(value) is not str or len(value)!=64:raise ValidationError(4001)
    try:
        if bytes.fromhex(value).hex()!=value:raise ValueError()
    except ValueError:raise ValidationError(4001) from None
    return value


def _publish_record(destination,record):
    destination=_path(destination)
    with tempfile.TemporaryDirectory(prefix='.sdk6-portable-',dir=destination.parent) as temp:
        stage=Path(temp)/'record'
        with _create(stage) as output:output.write(record);output.flush();os.fsync(output.fileno())
        os.link(stage,destination,follow_symlinks=False);stage.unlink();_fsync_dir(destination.parent)
    return destination


@storage_errors
def export_seed_record(wallet,destination,*,account=0,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8007)
    if type(wallet) is not EncryptedWallet:raise ValidationError(4001)
    coordinate(account)
    with wallet._custody(),wallet.session._private_material() as master:
        with wallet.database._atomic(write=False) as db:
            values=dict(db.execute('SELECT branch,next_index FROM key_counters WHERE account=?',(account,)))
        next_external=values.get(0,0);next_internal=values.get(1,0)
        # Core's uint32 highwater cannot represent exhausted2^32. Never truncate.
        coordinate(next_external);coordinate(next_internal)
        record=master.export_portable(wallet.identity.network.genesis_bytes,format=1,metadata=(account,next_external,next_internal),consent=True)
        return _publish_record(destination,record)


@storage_errors
def export_private_record(wallet,key,destination,*,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8007)
    if type(wallet) is not EncryptedWallet or type(key) is not PublicKeyRecord or key.origin!='IMPORTED':raise ValidationError(4001)
    with wallet.imported_seed(key) as child:
        record=child.export_portable(wallet.identity.network.genesis_bytes,format=2,consent=True)
        return _publish_record(destination,record)


def _read_portable(path,length):
    path=_path(path);before=_file(path)
    with open(path,'rb') as stream:
        if (os.fstat(stream.fileno()).st_dev,os.fstat(stream.fileno()).st_ino)!=before:raise WalletError(6008)
        raw=stream.read(length+1)
    if len(raw)!=length or _file(path)!=before:raise WalletError(6008)
    return raw


def _from_master(path,master,network,password,native,kind):
    identity=WalletIdentity(str(uuid.uuid4()),kind,network,_root(master,network))
    database=WalletDatabase(path,identity=identity)
    try:
        with native.wallet_key() as key:
            record=str(uuid.uuid4());database.initialize_vault(record,key.wrap(password,custody_context(identity,record,0)),key.seal_seed(master,custody_context(identity,record,1)))
        return EncryptedWallet(database,native)
    except BaseException:database.close();raise


@storage_errors
def restore_portable(source,destination_directory,password,network,*,native,format,kind=WalletKind.PRIVATE,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8007)
    if type(native) is not NativeLibrary or type(format) is not int or format not in (1,2) or kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise ValidationError(4001)
    destination=_path(destination_directory)
    if destination.exists() or destination.is_symlink():raise WalletError(6011)
    record=_read_portable(source,144 if format==1 else 160);seed,metadata=native.import_portable(record,network.genesis_bytes,format=format)
    with seed,tempfile.TemporaryDirectory(prefix='.sdk6-portable-restore-',dir=destination.parent) as temp:
        temp=Path(temp)
        if format==1:wallet=_from_master(temp/'wallet.sqlite',seed,network,password,native,kind)
        else:wallet=EncryptedWallet.create(temp/'wallet.sqlite',network,password,native=native,kind=kind)
        with wallet:
            if format==2:
                from .addresses import AddressManager
                wallet.unlock(password);key=wallet.import_native_child('portable-import',seed,authorize=True);AddressManager(wallet.database,wallet=wallet).allocate_imported('portable-imported-address',key)
            initialize_recovery(wallet.database,'MASTER_SEED' if format==1 else 'PRIVATE_CHILD_KEY',dict(portable_sha256=hashlib.sha256(record).hexdigest()))
            if format==1:
                account,receiving,change=metadata
                with wallet.database._atomic() as db:
                    for branch,target in enumerate((receiving,change)):db.execute('INSERT INTO key_counters VALUES(?,?,?)',(account,branch,target))
                    _save(db,RANGES+f'{account:08x}',dict(account=account,targets=[receiving,change],branch=0,index=0))
        os.mkdir(destination,0o700);claim=destination.stat()
        try:
            if destination.is_symlink() or destination.stat().st_ino!=claim.st_ino or any(destination.iterdir()):raise WalletError(6011)
            _fsync_dir(temp);os.rename(temp,destination);_fsync_dir(destination.parent)
        except BaseException:
            if destination.is_dir() and destination.stat().st_ino==claim.st_ino and not any(destination.iterdir()):destination.rmdir()
            raise
    return destination


@dataclass(frozen=True)
class RecoveryProgress:
    phase: str
    processed: int
    complete: bool


class WalletRecovery:
    _supports_groups=False
    def __init__(self,database,provider=None,*,wallet=None,journal=None,sync_policy=None):
        if type(database) is not WalletDatabase or provider is not None and provider.network!=database.identity.network or wallet is not None and (type(wallet) is not EncryptedWallet or wallet.database is not database):raise ValidationError(4001)
        from mercatura.transactions.journal import SubmissionJournal
        if journal is not None and type(journal) is not SubmissionJournal:raise ValidationError(4001)
        if provider is None and database.identity.kind not in (WalletKind.OFFLINE_SIGNER,WalletKind.WATCH_ONLY):raise ValidationError(4001)
        self.journal=journal
        self.database=database;self.provider=provider;self.wallet=wallet;self.monitor=WalletSynchronizer(database,provider,policy=sync_policy) if provider is not None else None;self.store=WalletStateStore(database)

    def attest_issuance(self,ranges,*,evidence_sha256,authorize=False):
        """Caller supplies independently trusted complete highwater evidence, in pages."""
        if authorize is not True:raise FinancialSafetyError(8007)
        _evidence(evidence_sha256)
        if type(ranges) is not tuple or len(ranges)>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        seen=set()
        for item in ranges:
            if type(item) is not tuple or len(item)!=3:raise ValidationError(4001)
            account,receiving,change=item;coordinate(account);coordinate(receiving,2**32);coordinate(change,2**32)
            if account in seen:raise ValidationError(4001)
            seen.add(account)
        with self.database._atomic() as db:
            state=recovery_state(db)
            if state is None or state['phase']=='COMPLETE' or state['issuance_evidence'] not in (None,evidence_sha256):raise WalletError(6011)
            if ranges and self.wallet is None:raise WalletError(6014)
            for account,receiving,change in ranges:
                current=dict(db.execute('SELECT branch,next_index FROM key_counters WHERE account=?',(account,)))
                if receiving<current.get(0,0) or change<current.get(1,0):raise WalletError(6008)
                name=RANGES+f'{account:08x}';old=_checkpoint(db,name)
                if old is not None and any(a>b for a,b in zip(old['targets'],(receiving,change))):raise WalletError(6008)
                if old is None or old['targets']!=[receiving,change]:_save(db,name,dict(account=account,targets=[receiving,change],branch=0,index=0))
                for branch,target in enumerate((receiving,change)):db.execute('INSERT INTO key_counters VALUES(?,?,?) ON CONFLICT(account,branch) DO UPDATE SET next_index=excluded.next_index',(account,branch,target))
            state['issuance_evidence']=evidence_sha256;state['freshness']='VERIFIED_EXTERNAL';_save(db,RECOVERY,state)

    def attest_financial_reconciliation(self,*,evidence_sha256,no_missing_operation_evidence=False,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        _evidence(evidence_sha256)
        if no_missing_operation_evidence is not True:raise WalletError(6007)
        with self.database._atomic() as db:
            state=recovery_state(db)
            if state is None or state['phase']=='COMPLETE' or state['financial_evidence'] not in (None,evidence_sha256):raise WalletError(6011)
            state['financial_evidence']=evidence_sha256;_save(db,RECOVERY,state)
            if _checkpoint(db,VERIFY) is None:_save(db,VERIFY,dict(stage='accounts',account_after=-1,operation_after=0))

    def authorize_offline_custody(self,*,evidence_sha256,authorize=False):
        """Local custody/issuance readiness only; never chain or spendability completion."""
        if authorize is not True:raise FinancialSafetyError(8007)
        _evidence(evidence_sha256)
        if self.database.identity.kind not in (WalletKind.OFFLINE_SIGNER,WalletKind.WATCH_ONLY):raise WalletError(6014)
        with self.database._atomic() as db:
            state=recovery_state(db);work=_checkpoint(db,VERIFY)
            if not self._supports_groups and ((state is not None and state['category']=='MERCAWEAVE_RECORDS') or db.execute('SELECT 1 FROM wallet_groups LIMIT 1').fetchone()):raise CompatibilityError(5004)
            if state is None or state['phase']!='SCANNING' or work is None or work['stage'] not in ('begin_replay','scan') or state['issuance_evidence'] is None or state['financial_evidence'] is None:raise WalletError(6007)
            if db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():raise WalletError(6007)
            state['phase']='OFFLINE_CUSTODY_READY';state['provenance']['offline_custody_evidence']=evidence_sha256;_save(db,RECOVERY,state,False)
            self.store._audit(db,'OFFLINE_CUSTODY_RECONCILED',dict(evidence_sha256=evidence_sha256),None)
        return RecoveryProgress('OFFLINE_CUSTODY_READY',0,False)

    def _recover_key(self,account,branch,index):
        if self.wallet is None:raise WalletError(6014)
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            secret,public=master.derive_standard(self.database.identity.network.genesis_bytes,account,branch,index,require_lock=self.wallet._require_lock)
            with secret,public:public_bytes=public.export();commitment=public.standard_commitment()
            with self.database._atomic() as db:
                if db.execute('SELECT generation FROM encrypted_vault').fetchone()!=(self.wallet._generation,):raise WalletError(6004)
                row=db.execute('SELECT sequence,operation,state,public_key,commitment FROM wallet_keys WHERE account=? AND branch=? AND child_index=?',(account,branch,index)).fetchone()
                operation=f'recovery-key:{account:x}:{branch}:{index:x}'
                if row is None:
                    db.execute("INSERT INTO wallet_keys(record_id,operation,origin,account,branch,child_index,state,public_key,commitment) VALUES(?,?,'DERIVED',?,?,?,'READY',?,?)",(str(uuid.uuid4()),operation,account,branch,index,public_bytes,commitment.hex()))
                    sequence=db.execute('SELECT sequence FROM wallet_keys WHERE operation=?',(operation,)).fetchone()[0]
                else:
                    sequence,operation,status,stored_public,stored_commitment=row
                    if status=='READY' and (stored_public!=public_bytes or stored_commitment!=commitment.hex()):raise WalletError(6008)
                    if status=='PENDING':db.execute("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE sequence=?",(public_bytes,commitment.hex(),sequence))
            address=Address(self.database.identity.network,2,commitment)
            with self.database._atomic(write=False) as db:known=db.execute('SELECT script FROM wallet_addresses WHERE key_sequence=?',(sequence,)).fetchone()
            if known is None:self.database.register_address(f'recovery-address:{account:x}:{branch}:{index:x}',address,key_sequence=sequence,origin='DERIVED',generation=self.wallet._generation,fresh_derivation=False)
            elif known!=(address.script_pub_key,):raise WalletError(6008)

    def step(self):
        with self.database._atomic(write=False) as db:
            state=recovery_state(db)
            if state is None:raise WalletError(6008)
            # Group custody/issuance attestation is an SDK7.15 acceptance gate.
            # The Standard-only recovery engine must never imply it completed.
            if not self._supports_groups and (state['category']=='MERCAWEAVE_RECORDS' or db.execute('SELECT 1 FROM wallet_groups LIMIT 1').fetchone()):raise CompatibilityError(5004)
            if state['phase']=='COMPLETE':return RecoveryProgress('COMPLETE',0,True)
            if state['issuance_evidence'] is None or state['financial_evidence'] is None:return RecoveryProgress('RECONCILIATION_REQUIRED',0,False)
            pending=db.execute('SELECT name FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 ORDER BY name LIMIT 1',(RANGES,RANGES+'~')).fetchone()
        budget=self.database.storage_policy.mutation_batch
        if pending:
            name=pending[0]
            for processed in range(budget):
                with self.database._atomic(write=False) as db:value=_checkpoint(db,name)
                if type(value) is not dict or set(value)!={'account','targets','branch','index'} or type(value['targets']) is not list or len(value['targets'])!=2:raise WalletError(6008)
                previous=dict(value);previous['targets']=list(value['targets']);account=value['account'];branch=value['branch'];index=value['index'];coordinate(account);coordinate(branch,2);coordinate(index,2**32)
                for target in value['targets']:coordinate(target,2**32)
                if branch==2:break
                if index<value['targets'][branch]:self._recover_key(account,branch,index);value['index']+=1
                else:value['branch']+=1;value['index']=0
                with self.database._atomic() as db:
                    if _checkpoint(db,name)!=previous or recovery_state(db)['phase']=='COMPLETE':raise WalletError(6011)
                    _save(db,name,value,value['branch']==2)
                if value['branch']==2:break
            return RecoveryProgress('RECOVERING_KEYS',processed+1,False)
        with self.database._atomic() as db:
            work=_checkpoint(db,VERIFY)
            if work is None:raise WalletError(6008)
            if work['stage']=='accounts':
                accounts=tuple(db.execute('SELECT DISTINCT account FROM key_counters WHERE account>? ORDER BY account LIMIT ?',(work['account_after'],budget)))
                for (account,) in accounts:
                    value=_checkpoint(db,RANGES+f'{account:08x}')
                    if value is None or value['branch']!=2:raise WalletError(6007)
                    work['account_after']=account
                if not accounts:work['stage']='addresses'
                _save(db,VERIFY,work);return RecoveryProgress('VERIFYING_ISSUANCE',len(accounts),False)
        if work['stage']=='operations':
            operations=self.store.operation_page(after=work['operation_after'],limit=min(budget,self.database.storage_policy.maximum_page_size))
            for operation in operations:
                signed=self.store.signed_evidence(operation.operation)
                if signed is None and operation.state in ('SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','CONFLICTED','RECONCILIATION'):raise WalletError(6007)
                if signed is not None:
                    if self.provider is None:return RecoveryProgress('WAITING_FOR_PUBLIC_EVIDENCE',0,False)
                    if operation.state in ('APPROVED','RESERVED','CONSTRUCTED','CANCELLED'):raise WalletError(6008)
                    evidence=self.provider.transaction(signed[0])
                    if evidence.availability!=Availability.PRESENT or evidence.transaction is None or bytes.fromhex(evidence.transaction.raw)!=signed[1]:raise WalletError(6007)
                    tx=decode_transaction(signed[1]);block=evidence.transaction.additional_fields.get('blockhash')
                    if block is not None:
                        header=self.provider.header(block)
                        if header.confirmations<=0 or self.provider.block_hash(header.height)!=block:raise WalletError(6007)
                    elif tx.txid.value not in self.provider.mempool_snapshot().transaction_ids:raise WalletError(6007)
                    with self.database._atomic(write=False) as db:intent=db.execute('SELECT 1 FROM wallet_submissions WHERE operation_sequence=?',(operation.sequence,)).fetchone()
                    if intent:
                        if self.journal is None:raise WalletError(6007)
                        from .submission import WalletSubmitter
                        WalletSubmitter(self.database,self.provider,self.journal).reconcile(operation.operation,claim=operation.claim)
                    else:
                        with self.database._atomic() as db:
                            if db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(operation.sequence,)).fetchone()!=(operation.state,operation.version):raise WalletError(6011)
                            db.execute('UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?',('CONFIRMED' if block is not None else 'SUBMITTED',operation.sequence))
                            self.store._audit(db,'RECOVERED_ORIGINAL_PRESENT',dict(txid=tx.txid.value),operation.sequence)
                work['operation_after']=operation.sequence
            if not operations:work['stage']='finish'
            with self.database._atomic() as db:_save(db,VERIFY,work)
            return RecoveryProgress('VERIFYING_FINANCIAL_RECORDS',len(operations),False)
        if work['stage']=='addresses':
            with self.database._atomic() as db:
                current=recovery_state(db)
                current['address_target']=db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0]
                rows=tuple(db.execute('SELECT sequence FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT ?',(current['address_after'],budget)))
                for (sequence,) in rows:
                    db.execute('UPDATE wallet_address_scan SET from_height=0,anchor_hash=NULL,scan_required=1 WHERE address_sequence=?',(sequence,));current['address_after']=sequence
                if not rows:
                    current['phase']='SCANNING';work['stage']='begin_replay'
                _save(db,RECOVERY,current);_save(db,VERIFY,work)
            return RecoveryProgress('PREPARING_SCAN',len(rows),False)
        if work['stage']=='begin_replay':
            if self.monitor is None:return RecoveryProgress('SCANNING_REQUIRED',0,False)
            status=self.provider.status()
            if not status.synchronized or status.available_from_height>1:raise WalletError(6016)
            with self.database._atomic() as db:
                old_height,old_hash=db.execute('SELECT height,block_hash FROM wallet_sync').fetchone()
                genesis=self.database.identity.network.genesis_hash
                db.execute('INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(0,?,NULL,1)',(genesis,))
                # Reuse qualified bounded rollback instead of dropping old anchors or
                # retaining stale confirmed outputs across a restoration/reorganization.
                rollback=dict(phase='HISTORY',done=False,old_height=max(0,old_height),old_hash=old_hash or genesis,new_height=status.height,ancestor_height=0,ancestor_hash=genesis,after=0)
                _save(db,'__sdk6_reorg',rollback)
                db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
                work['stage']='scan';_save(db,VERIFY,work)
            return RecoveryProgress('PREPARING_HISTORICAL_REPLAY',0,False)
        if work['stage']=='scan':
            if self.monitor is None:return RecoveryProgress('SCANNING_REQUIRED',0,False)
            progress=self.monitor.step()
            if not progress.complete:return RecoveryProgress('SCANNING',progress.events,False)
            with self.database._atomic() as db:
                work['stage']='operations';work['operation_after']=0;_save(db,VERIFY,work)
            return RecoveryProgress('VERIFYING_FINANCIAL_RECORDS',0,False)
        if work['stage']!='finish':raise WalletError(6008)
        status=self.provider.status()
        if self.journal is not None and self.journal.has_unresolved():raise WalletError(6007)
        with self.database._atomic() as db:
            current=recovery_state(db)
            if db.execute('SELECT 1 FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 LIMIT 1',(RANGES,RANGES+'~')).fetchone():raise WalletError(6007)
            if db.execute('SELECT state,height,block_hash FROM wallet_sync').fetchone()!=('READY',status.height,status.block_hash) or not status.synchronized or db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():raise WalletError(6007)
            current['phase']='COMPLETE';_save(db,RECOVERY,current,True);self.store._audit(db,'RECOVERY_COMPLETE',dict(tip=status.block_hash),None)
        return RecoveryProgress('COMPLETE',0,True)
