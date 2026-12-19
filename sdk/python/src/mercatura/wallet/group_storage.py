# SPDX-License-Identifier: MIT
"""Bounded group persistence inside WalletDatabase; no signing or ownership proof.

Controllers must verify derivation/certificates before using these internal storage
primitives. A public record or database row never grants private authority.
"""
from dataclasses import dataclass,field
import uuid
from mercatura.addresses import Address,AddressKind
from mercatura.errors import ValidationError,WalletError,ResourceError
from .independent import WalletKind
from .independent_store import WalletDatabase
from .keys import coordinate,operation_id
from .recovery_state import require_issuance,recovery_state
from .storage import WalletStateStore

_GROUP_COLUMNS="sequence,record_id,operation,account,purpose,group_index,CASE WHEN typeof(public_key)='blob' AND length(public_key)=1952 THEN public_key END,origin,vault_record_id,state,CASE WHEN typeof(label)='text' AND length(label)<=256 THEN label END,retired,version"


def _uuid(value):
    try:
        if type(value) is not str or str(uuid.UUID(value))!=value or uuid.UUID(value).version!=4:raise ValueError()
    except (ValueError,AttributeError,TypeError):raise WalletError(6008) from None
    return value


def _label(value):
    try:
        if type(value) is not str or len(value.encode('utf-8'))>256 or '\x00' in value:raise ValueError()
    except (ValueError,UnicodeError):raise ValidationError(4001) from None
    return value


@dataclass(frozen=True)
class StoredGroup:
    sequence: int
    record_id: str
    operation: str
    account: int
    purpose: int
    group_index: int
    public_key: bytes=field(repr=False)
    origin: str
    vault_record_id: str|None
    state: str
    label: str=field(repr=False)
    retired: int
    version: int

    def __post_init__(self):
        try:
            _uuid(self.record_id);operation_id(self.operation)
            coordinate(self.sequence,2**63-1);coordinate(self.account);coordinate(self.purpose,2);coordinate(self.group_index);coordinate(self.version,2**63-1)
            if self.sequence==0 or type(self.public_key) is not bytes or len(self.public_key)!=1952:raise ValueError()
            if self.origin not in ('DERIVED','RECOVERED','WATCH_ONLY','CORE_BACKED') or self.state not in ('PREPARING','READY') or type(self.retired) is not int or self.retired not in (0,1):raise ValueError()
            if self.origin in ('DERIVED','RECOVERED'):_uuid(self.vault_record_id)
            elif self.vault_record_id is not None:raise ValueError()
            _label(self.label)
        except (ValueError,ValidationError):raise WalletError(6008) from None


class GroupStore:
    """Private storage API; group controllers supply cryptographically checked data."""
    def __init__(self,database: WalletDatabase):
        if type(database) is not WalletDatabase:raise ValidationError(4001)
        self.database=database

    @staticmethod
    def _row(db,record_id):
        row=db.execute('SELECT '+_GROUP_COLUMNS+' FROM wallet_groups WHERE record_id=?',(record_id,)).fetchone()
        return None if row is None else StoredGroup(*row)

    def lookup(self,record_id: str) -> StoredGroup|None:
        _uuid(record_id)
        with self.database._atomic(write=False) as db:return self._row(db,record_id)

    def by_operation(self,operation: str) -> StoredGroup|None:
        operation_id(operation)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT '+_GROUP_COLUMNS+' FROM wallet_groups WHERE operation=?',(operation,)).fetchone()
            return None if row is None else StoredGroup(*row)

    def by_coordinates(self,account: int,purpose: int,group_index: int) -> StoredGroup|None:
        coordinate(account);coordinate(purpose,2);coordinate(group_index)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT '+_GROUP_COLUMNS+' FROM wallet_groups WHERE account=? AND purpose=? AND group_index=?',(account,purpose,group_index)).fetchone()
            return None if row is None else StoredGroup(*row)

    @staticmethod
    def _import_context(db,recovery_import):
        if type(recovery_import) is not bool:raise ValidationError(4001)
        if not recovery_import:require_issuance(db)
        else:
            state=recovery_state(db)
            if state is None or state['category']!='MERCAWEAVE_RECORDS' or state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY'):raise WalletError(6007)

    def next_group(self,account: int,purpose: int) -> int:
        coordinate(account);coordinate(purpose,2)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?',(account,purpose)).fetchone()
            return 0 if row is None else coordinate(row[0],4294967296)

    def page(self,*,after: int=0,limit: int|None=None,account: int|None=None,purpose: int|None=None,active_only: bool=False) -> tuple[StoredGroup,...]:
        coordinate(after,2**63-1);limit=self.database.storage_policy.page_size if limit is None else limit
        coordinate(limit,self.database.storage_policy.maximum_page_size)
        if limit==0 or type(active_only) is not bool or (account is None)!=(purpose is None):raise ValidationError(4001)
        where='sequence>?';values=[after]
        if account is not None:
            coordinate(account);coordinate(purpose,2);where+=' AND account=? AND purpose=?';values.extend((account,purpose))
        if active_only:where+=" AND retired=0 AND state='READY'"
        with self.database._atomic(write=False) as db:
            return tuple(StoredGroup(*row) for row in db.execute('SELECT '+_GROUP_COLUMNS+' FROM wallet_groups WHERE '+where+' ORDER BY sequence LIMIT ?',(*values,limit)))

    def reserve(self,operation: str,account: int,purpose: int,group_index: int,public_key: bytes,*,origin: str='DERIVED',generation: int|None=None,label: str='',recovery_import: bool=False) -> StoredGroup:
        operation_id(operation);coordinate(account);coordinate(purpose,2);coordinate(group_index);_label(label)
        if type(public_key) is not bytes or len(public_key)!=1952 or origin not in ('DERIVED','RECOVERED','WATCH_ONLY','CORE_BACKED'):raise ValidationError(4001)
        with self.database._atomic() as db:
            self._import_context(db,recovery_import);vault=None
            if recovery_import and origin=='DERIVED':raise WalletError(6014)
            if origin in ('DERIVED','RECOVERED'):
                if self.database.identity.kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise WalletError(6014)
                vault=db.execute('SELECT record_id,generation FROM encrypted_vault WHERE singleton=1').fetchone()
                if vault is None or vault[1]!=generation:raise WalletError(6004)
            elif self.database.identity.kind!=(WalletKind.WATCH_ONLY if origin=='WATCH_ONLY' else WalletKind.RPC_BACKED):raise WalletError(6014)
            prior=db.execute('SELECT '+_GROUP_COLUMNS+' FROM wallet_groups WHERE operation=?',(operation,)).fetchone()
            immutable=(account,purpose,group_index,public_key,origin,None if vault is None else vault[0])
            if prior:
                row=StoredGroup(*prior)
                if (row.account,row.purpose,row.group_index,row.public_key,row.origin,row.vault_record_id)!=immutable:raise WalletError(6011)
                return row
            counter=db.execute('SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?',(account,purpose)).fetchone()
            if group_index!=(0 if counter is None else counter[0]):raise WalletError(6011)
            if counter is None:db.execute('INSERT INTO wallet_group_counters VALUES(?,?,1)',(account,purpose))
            else:db.execute('UPDATE wallet_group_counters SET next_group=next_group+1 WHERE account=? AND purpose=?',(account,purpose))
            record_id=str(uuid.uuid4())
            db.execute("INSERT INTO wallet_groups(record_id,operation,account,purpose,group_index,public_key,origin,vault_record_id,state,label,retired,version) VALUES(?,?,?,?,?,?,?,?,'PREPARING',?,0,0)",(record_id,operation,*immutable[:4],immutable[4],immutable[5],label))
            WalletStateStore._audit(db,'GROUP_RESERVED',dict(group=record_id),None)
            return self._row(db,record_id)

    def finish(self,record_id: str,members: tuple[tuple[int,bytes,Address],...],*,generation: int|None=None,recovery_import: bool=False) -> StoredGroup:
        _uuid(record_id)
        if type(members) is not tuple or not members or len(members)>64 or len(members)>self.database.storage_policy.mutation_batch:raise ResourceError(9008)
        for position,item in enumerate(members):
            if type(item) is not tuple or len(item)!=3:raise ValidationError(4001)
            index,nonce,address=item
            if type(index) is not int or index!=position or type(nonce) is not bytes or len(nonce)!=32 or type(address) is not Address or address.network!=self.database.identity.network or address.kind!=AddressKind.MERCAWEAVE:raise ValidationError(4001)
        with self.database._atomic() as db:
            self._import_context(db,recovery_import);group=self._row(db,record_id)
            if group is None:raise WalletError(6006)
            if group.origin in ('DERIVED','RECOVERED'):
                if len(members)!=64 or db.execute('SELECT record_id,generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(group.vault_record_id,generation):raise WalletError(6004)
            prior=tuple(db.execute('SELECT m.address_index,m.nonce,a.address FROM wallet_group_members m JOIN wallet_addresses a ON a.sequence=m.address_sequence WHERE m.group_sequence=? ORDER BY m.address_index LIMIT 65',(group.sequence,)))
            requested=tuple((index,nonce,address.text) for index,nonce,address in members)
            if group.state=='READY':
                if prior==requested:return group
                if group.origin not in ('WATCH_ONLY','CORE_BACKED') or requested[:len(prior)]!=prior or len(requested)<=len(prior):raise WalletError(6011)
            elif prior:raise WalletError(6008)
            sync=db.execute('SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1').fetchone()
            height=sync[1] if group.origin=='DERIVED' and sync is not None and sync[0]!='RECONCILIATION' and sync[1]>=0 and sync[2] is not None else 0
            anchor=sync[2] if height>0 else None
            for index,nonce,address in members[len(prior):]:
                address_id=str(uuid.uuid4());operation='mw:'+record_id+':'+str(index)
                cursor=db.execute("INSERT INTO wallet_addresses(record_id,operation,key_sequence,address,script,origin) VALUES(?,?,NULL,?,?,'MERCAWEAVE')",(address_id,operation,address.text,address.script_pub_key))
                address_sequence=cursor.lastrowid
                db.execute('INSERT INTO wallet_group_members VALUES(?,?,?,?)',(address_sequence,group.sequence,index,nonce))
                db.execute('INSERT INTO wallet_address_scan VALUES(?,?,?,1)',(address_sequence,height,anchor))
            db.execute("UPDATE wallet_groups SET state='READY',version=version+1 WHERE sequence=?",(group.sequence,))
            db.execute("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'UNSYNCED' END,revision=revision+1 WHERE singleton=1")
            WalletStateStore._audit(db,'GROUP_MEMBERS_READY',dict(group=record_id,count=len(members)),None)
            return self._row(db,record_id)

    def members(self,record_id: str,*,after: int=-1,limit: int|None=None) -> tuple[tuple,...]:
        _uuid(record_id)
        if type(after) is not int or not -1<=after<=63:raise ValidationError(4001)
        limit=self.database.storage_policy.page_size if limit is None else limit;coordinate(limit,self.database.storage_policy.maximum_page_size)
        if not limit:raise ValidationError(4001)
        with self.database._atomic(write=False) as db:
            return tuple(db.execute("SELECT m.address_index,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce END,a.sequence,a.record_id,a.operation,a.key_sequence,CASE WHEN typeof(a.address)='text' AND length(a.address)<=90 THEN a.address END,CASE WHEN typeof(a.script)='blob' AND length(a.script)=34 THEN a.script END,a.origin FROM wallet_groups g JOIN wallet_group_members m ON m.group_sequence=g.sequence JOIN wallet_addresses a ON a.sequence=m.address_sequence WHERE g.record_id=? AND m.address_index>? ORDER BY m.address_index LIMIT ?",(record_id,after,limit)))

    def issue(self,operation: str,record_id: str) -> tuple:
        operation_id(operation);_uuid(record_id)
        with self.database._atomic() as db:
            require_issuance(db);group=self._row(db,record_id)
            if group is None:raise WalletError(6006)
            prior=db.execute('SELECT group_sequence,address_sequence FROM wallet_group_issuance WHERE operation=?',(operation,)).fetchone()
            if prior:
                if prior[0]!=group.sequence:raise WalletError(6011)
                sequence=prior[1]
            else:
                if group.retired or group.state!='READY':raise WalletError(6007)
                row=db.execute('SELECT m.address_sequence FROM wallet_group_members m WHERE m.group_sequence=? AND NOT EXISTS(SELECT 1 FROM wallet_group_issuance i WHERE i.address_sequence=m.address_sequence) ORDER BY m.address_index LIMIT 1',(group.sequence,)).fetchone()
                if row is None:raise WalletError(6007)
                sequence=row[0]
                db.execute('INSERT INTO wallet_group_issuance(operation,group_sequence,address_sequence) VALUES(?,?,?)',(operation,group.sequence,sequence))
                WalletStateStore._audit(db,'GROUP_ADDRESS_DISTRIBUTED',dict(group=record_id,address_sequence=sequence),None)
            return db.execute("SELECT sequence,record_id,operation,key_sequence,CASE WHEN typeof(address)='text' AND length(address)<=90 THEN address END,CASE WHEN typeof(script)='blob' AND length(script)=34 THEN script END,origin FROM wallet_addresses WHERE sequence=?",(sequence,)).fetchone()

    def metadata(self,operation: str,record_id: str,*,label: str|None=None,retire: bool=False) -> StoredGroup:
        operation_id(operation);_uuid(record_id)
        if type(retire) is not bool or (label is None)==(retire is False):raise ValidationError(4001)
        if label is not None:_label(label)
        kind='RETIRE' if retire else 'LABEL'
        with self.database._atomic() as db:
            if retire:require_issuance(db)
            group=self._row(db,record_id)
            if group is None:raise WalletError(6006)
            prior=db.execute('SELECT group_sequence,kind,label FROM wallet_group_actions WHERE operation=?',(operation,)).fetchone()
            if prior:
                if prior!=(group.sequence,kind,label):raise WalletError(6011)
                return group
            db.execute('INSERT INTO wallet_group_actions(operation,group_sequence,kind,label) VALUES(?,?,?,?)',(operation,group.sequence,kind,label))
            db.execute('UPDATE wallet_groups SET label=?,retired=?,version=version+1 WHERE sequence=?',(group.label if label is None else label,1 if retire else group.retired,group.sequence))
            WalletStateStore._audit(db,'GROUP_'+kind,dict(group=record_id),None)
            return self._row(db,record_id)
