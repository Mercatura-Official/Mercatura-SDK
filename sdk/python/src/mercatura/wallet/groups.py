# SPDX-License-Identifier: MIT
"""MercaWeave lifecycle controllers over the existing wallet and custody engine."""
from dataclasses import dataclass
import hashlib
from contextlib import nullcontext
from mercatura.addresses import Address
from mercatura.crypto import NativeLibrary
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CompatibilityError,ResourceError
from .independent import WalletKind
from .independent_store import WalletDatabase
from .encryption import EncryptedWallet
from .group_storage import GroupStore,StoredGroup
from .keys import coordinate,operation_id
from .group_records import GroupEntry,GroupRecords,MonitoringCertificate,MONITORING_CONTEXT
from .sync import _checkpoint,_save
from .storage import WalletStateStore,identifier
from .recovery_state import initialize_recovery


@dataclass(frozen=True)
class GroupPolicy:
    maximum_import_groups: int=64
    maximum_import_records: int=4096

    def __post_init__(self):
        for value in (self.maximum_import_groups,self.maximum_import_records):
            if type(value) is not int or not 1<=value<=4096:raise ValidationError(4001)


@dataclass(frozen=True)
class WalletGroup:
    wallet_id: str
    genesis_hash: str
    record: StoredGroup

    @property
    def record_id(self) -> str:return self.record.record_id


class GroupManager:
    def __init__(self,database: WalletDatabase,*,wallet: EncryptedWallet|None=None,native: NativeLibrary|None=None,core_wallet: 'WalletClient|None'=None,policy: GroupPolicy|None=None):
        if type(database) is not WalletDatabase:raise ValidationError(4001)
        if wallet is not None and (type(wallet) is not EncryptedWallet or wallet.database is not database):raise ValidationError(4001)
        if native is not None and type(native) is not NativeLibrary:raise ValidationError(4001)
        if wallet is not None and native is not None and native is not wallet._native:raise ValidationError(4001)
        self.database=database;self.wallet=wallet;self.native=wallet._native if wallet is not None else native
        self.store=GroupStore(database);self.core_wallet=core_wallet
        self.policy=GroupPolicy() if policy is None else policy
        if type(self.policy) is not GroupPolicy:raise ValidationError(4001)
        if database.identity.kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER) and wallet is None:raise WalletError(6014)
        if database.identity.kind==WalletKind.WATCH_ONLY and wallet is not None:raise WalletError(6014)
        if database.identity.kind==WalletKind.RPC_BACKED and (wallet is not None or core_wallet is None):raise WalletError(6014)
        if database.identity.kind==WalletKind.RPC_BACKED:
            from . import WalletClient
            if type(core_wallet) is not WalletClient or core_wallet.rpc.endpoint.network!=database.identity.network:raise WalletError(6010)
            if core_wallet.rpc.endpoint.wallet is None:raise WalletError(6001)
        if self.native is not None:self.native._require(4|16|512)

    def _bound(self,row: StoredGroup) -> WalletGroup:
        return WalletGroup(self.database.identity.wallet_id,self.database.identity.network.genesis_hash,row)

    @staticmethod
    def _trust(db):
        value=_checkpoint(db,'__sdk7_monitor_signer')
        if value is not None:
            if type(value) is not dict or set(value)!={'commitment','evidence'}:raise WalletError(6008)
            try:identifier(value['commitment']);identifier(value['evidence'])
            except ValidationError:raise WalletError(6008) from None
        return value

    def _current(self,group: WalletGroup) -> StoredGroup:
        if type(group) is not WalletGroup or type(group.record) is not StoredGroup or group.wallet_id!=self.database.identity.wallet_id or group.genesis_hash!=self.database.identity.network.genesis_hash:raise WalletError(6011)
        row=self.store.lookup(group.record_id)
        if row is None or (row.account,row.purpose,row.group_index,row.public_key,row.origin,row.vault_record_id)!=(group.record.account,group.record.purpose,group.record.group_index,group.record.public_key,group.record.origin,group.record.vault_record_id):raise WalletError(6011)
        return row

    def capabilities(self) -> dict[str,bool]:
        private=self.wallet is not None
        core=self.database.identity.kind==WalletKind.RPC_BACKED
        from .recovery_state import recovery_state
        with self.database._atomic(write=False) as db:state=recovery_state(db)
        return dict(independent_creation=private,private_custody=private,monitoring_import=self.database.identity.kind==WalletKind.WATCH_ONLY and self.native is not None,public_inspection=not core,retirement=not core,core_receive=core,group_recovery_complete=not core and (state is None or state['phase']=='COMPLETE'))

    def create(self,operation: str,*,account: int=0,purpose: int=0,label: str='',authorize: bool=False) -> WalletGroup:
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation);coordinate(account);coordinate(purpose,2)
        if self.wallet is None:raise WalletError(6014)
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            prior=self.store.by_operation(operation)
            if prior is not None and (prior.account,prior.purpose)!=(account,purpose):raise WalletError(6011)
            index=self.store.next_group(account,purpose) if prior is None else prior.group_index
            coordinate(index)
            secret,public=master.derive_mercaweave(self.database.identity.network.genesis_bytes,account,purpose,index,require_lock=self.wallet.session._requires_locked_memory)
            with secret,public:
                key=public.export()
                row=self.store.reserve(operation,account,purpose,index,key,generation=self.wallet._generation,label=label)
                members=[]
                for position in range(64):
                    nonce=master.address_nonce(self.database.identity.network.genesis_bytes,account,purpose,index,position)
                    address=Address(self.database.identity.network,3,public.mercaweave_commitment(self.database.identity.network.genesis_bytes,nonce))
                    members.append((position,nonce,address))
                return self._bound(self.store.finish(row.record_id,tuple(members),generation=self.wallet._generation))

    def inspect(self,group: WalletGroup) -> WalletGroup:
        return self._bound(self._current(group))

    def page(self,*,after: int=0,limit: int|None=None,account: int|None=None,purpose: int|None=None,active_only: bool=False) -> tuple[WalletGroup,...]:
        if self.database.identity.kind==WalletKind.RPC_BACKED:raise CompatibilityError(5004)
        return tuple(self._bound(row) for row in self.store.page(after=after,limit=limit,account=account,purpose=purpose,active_only=active_only))

    def label(self,operation: str,group: WalletGroup,label: str,*,authorize: bool=False) -> WalletGroup:
        if authorize is not True:raise FinancialSafetyError(8007)
        row=self._current(group)
        if self.database.identity.kind==WalletKind.RPC_BACKED:raise CompatibilityError(5004)
        return self._bound(self.store.metadata(operation,row.record_id,label=label))

    def retire(self,operation: str,group: WalletGroup,*,authorize: bool=False) -> WalletGroup:
        if authorize is not True:raise FinancialSafetyError(8007)
        row=self._current(group)
        if self.database.identity.kind==WalletKind.RPC_BACKED:raise CompatibilityError(5004)
        return self._bound(self.store.metadata(operation,row.record_id,retire=True))

    def receive_core(self,operation: str,*,account: int=0,purpose: str='receive',label: str='',authorize: bool=False) -> Address:
        """Delegate already-qualified Core custody/issuance, never emulate Core policy."""
        if authorize is not True:raise FinancialSafetyError(8007)
        if self.database.identity.kind!=WalletKind.RPC_BACKED or self.core_wallet is None:raise WalletError(6014)
        if self.core_wallet.rpc.endpoint.network!=self.database.identity.network:raise WalletError(6010)
        endpoint=self.core_wallet.rpc.endpoint
        binding=dict(scope=self.core_wallet._operations._scope(),host=endpoint.host,port=endpoint.port,scheme=endpoint.scheme)
        with self.database._atomic() as db:
            prior=_checkpoint(db,'__sdk7_core_binding')
            if prior is not None and prior!=binding:raise WalletError(6011)
            if prior is None:_save(db,'__sdk7_core_binding',binding,True)
        return self.core_wallet.receive(operation_id=operation,authorize=authorize,label=label,mercaweave=True,account=account,purpose=purpose)

    def trust_monitoring_signer(self,operation: str,commitment: bytes,*,evidence_sha256: str,replace_current: bytes|None=None,authorize: bool=False) -> None:
        """Explicit independent trust configuration; never take trust from a certificate."""
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation);identifier(evidence_sha256)
        if self.database.identity.kind!=WalletKind.WATCH_ONLY or type(commitment) is not bytes or len(commitment)!=32 or replace_current is not None and (type(replace_current) is not bytes or len(replace_current)!=32):raise ValidationError(4001)
        name='__sdk7_trust_'+hashlib.sha256(operation.encode()).hexdigest()
        details=dict(commitment=commitment.hex(),evidence=evidence_sha256,previous=None if replace_current is None else replace_current.hex())
        with self.database._atomic() as db:
            prior=_checkpoint(db,name)
            if prior is not None:
                if prior!=details:raise WalletError(6011)
                return
            current=self._trust(db)
            if current is not None and current['commitment']!=commitment.hex() and current['commitment']!=details['previous']:raise WalletError(6011)
            if current is None and replace_current is not None:raise WalletError(6011)
            _save(db,'__sdk7_monitor_signer',dict(commitment=commitment.hex(),evidence=evidence_sha256),True)
            _save(db,name,details,True)
            WalletStateStore._audit(db,'GROUP_MONITOR_TRUST',dict(operation=operation,commitment=commitment.hex()),None)

    def public_records(self,*,authorize: bool=False) -> GroupRecords:
        if authorize is not True:raise FinancialSafetyError(8007)
        if self.wallet is None:raise WalletError(6014)
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            with self.database._atomic(write=False) as db:
                rows=tuple(db.execute('SELECT g.account,g.purpose,g.group_index,m.address_index,CASE WHEN typeof(g.public_key)=\'blob\' AND length(g.public_key)=1952 THEN g.public_key END,CASE WHEN typeof(m.nonce)=\'blob\' AND length(m.nonce)=32 THEN m.nonce END FROM wallet_group_members m CROSS JOIN wallet_groups g WHERE g.sequence=m.group_sequence ORDER BY m.address_sequence LIMIT 4097'))
            if not rows or len(rows)>4096:raise ResourceError(9008)
            # Fetch the bounded set in database order, then serialize by derivation
            # coordinates. Completion order can differ from reservation order.
            ordered = sorted(rows, key=lambda row: row[:4])
            records=GroupRecords(self.database.identity.network,tuple(GroupEntry(*row) for row in ordered),bytes(48))
            return GroupRecords(records.network,records.entries,master.group_records_mac(records.network.genesis_bytes,records.metadata))

    def monitoring_certificate(self,records: GroupRecords,*,authorize: bool=False) -> tuple[MonitoringCertificate,tuple[int,int,int]]:
        if authorize is not True:raise FinancialSafetyError(8007)
        if self.wallet is None or type(records) is not GroupRecords or records.network!=self.database.identity.network:raise WalletError(6014)
        # A persisted Standard PQ locator makes the trust commitment recoverable.
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            records.verify_private(master,maximum_groups=self.policy.maximum_import_groups,require_lock=self.wallet.session._requires_locked_memory)
            key=self.wallet.derive('mw.monitoring-signer.v1',account=0,branch=1)
            secret,public=master.derive_standard(records.network.genesis_bytes,key.account,key.branch,key.index,require_lock=self.wallet.session._requires_locked_memory)
            with secret,public:
                if public.export()!=key.public_key:raise WalletError(6008)
                return MonitoringCertificate(public.export(),secret.sign(records.serialized,context=MONITORING_CONTEXT)),(key.account,key.branch,key.index)

    def import_records(self,operation: str,data: bytes,*,certificate: MonitoringCertificate|None=None,authorize: bool=False) -> tuple[WalletGroup,...]:
        """Authenticate/persist group custody metadata, retaining an explicit recovery hold."""
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation)
        if self.native is None or self.database.identity.kind==WalletKind.RPC_BACKED:raise CompatibilityError(5004)
        if certificate is not None and type(certificate) is not MonitoringCertificate:raise ValidationError(4001)
        records=GroupRecords.parse(data,self.database.identity.network)
        coordinates=tuple(dict.fromkeys((row.account,row.purpose,row.group) for row in records.entries))
        if len(records.entries)>self.policy.maximum_import_records or len(coordinates)>self.policy.maximum_import_groups:raise ResourceError(9008)
        encoded_certificate=b'' if certificate is None else certificate.encode()
        fingerprint=hashlib.sha256(data+encoded_certificate).hexdigest();name='__sdk7_group_import_'+hashlib.sha256(operation.encode()).hexdigest()
        with self.database._atomic(write=False) as db:
            work=_checkpoint(db,name)
            if work is not None:
                if type(work) is not dict or set(work)!={'fingerprint','after','done'} or type(work['after']) is not int or not 0<=work['after']<=len(coordinates) or type(work['done']) is not bool:raise WalletError(6008)
                try:identifier(work['fingerprint'])
                except ValidationError:raise WalletError(6008) from None
                if work['done'] and work['after']!=len(coordinates):raise WalletError(6008)
            if work is not None and work['fingerprint']!=fingerprint:raise WalletError(6011)
            if work is not None and work['done']:
                proof=db.execute('SELECT fingerprint FROM wallet_group_proofs WHERE operation=?',(operation,)).fetchone()
                if proof!=(fingerprint,):raise WalletError(6008)
                groups=[]
                for key in coordinates:
                    row=db.execute('SELECT record_id FROM wallet_groups WHERE account=? AND purpose=? AND group_index=?',key).fetchone()
                    if row is None:raise WalletError(6008)
                    groups.append(self.store._row(db,row[0]))
                return tuple(self._bound(row) for row in groups)
            trust=self._trust(db) if self.wallet is None else None
        private=self.wallet is not None
        with self.wallet._custody() if private else nullcontext():
            with self.wallet.session._private_material() if private else nullcontext(None) as master:
                if private:
                    if certificate is not None:raise ValidationError(4001)
                    records.verify_private(master,maximum_groups=self.policy.maximum_import_groups,require_lock=self.wallet.session._requires_locked_memory)
                    records.verify_public(self.native)
                else:
                    if type(certificate) is not MonitoringCertificate or trust is None:raise WalletError(6009)
                    certificate.verify(records,self.native,trusted_commitment=bytes.fromhex(trust['commitment']))
                grouped={key:[] for key in coordinates}
                for entry in records.entries:grouped[(entry.account,entry.purpose,entry.group)].append(entry)
                base='mwi:'+hashlib.sha256(operation.encode()).hexdigest()+':'
                # Reject an authoritative shorter replacement before changing any state.
                for key,entries in grouped.items():
                    old=self.store.by_coordinates(*key)
                    if old is not None:
                        if old.public_key!=entries[0].public_key:raise WalletError(6008)
                        known=self.store.members(old.record_id)
                        if len(known)>len(entries) and old.operation!=base+':'.join(map(str,key)):raise WalletError(6008)
                if work is None:
                    initialize_recovery(self.database,'MERCAWEAVE_RECORDS',dict(operation=operation,fingerprint=fingerprint))
                    with self.database._atomic() as db:
                        _save(db,name,dict(fingerprint=fingerprint,after=0,done=False))
                        db.execute('INSERT INTO wallet_group_proofs(operation,fingerprint,records,certificate,trusted_commitment,authentication) VALUES(?,?,?,?,?,?)',(operation,fingerprint,data,None if private else encoded_certificate,None if private else bytes.fromhex(trust['commitment']),'PRIVATE_DERIVATION' if private else 'MONITORING_CERTIFICATE'))
                    work=dict(fingerprint=fingerprint,after=0,done=False)
                with self.database._atomic(write=False) as db:
                    proof=db.execute('SELECT sequence,fingerprint FROM wallet_group_proofs WHERE operation=?',(operation,)).fetchone()
                    if proof is None or proof[1]!=fingerprint:raise WalletError(6008)
                result=[]
                for ordinal,(key,entries) in enumerate(grouped.items()):
                    old=self.store.by_coordinates(*key);internal=base+':'.join(map(str,key))
                    if ordinal<work['after']:
                        if old is None or old.state!='READY':raise WalletError(6008)
                        result.append(self._bound(old));continue
                    group=old if old is not None else self.store.reserve(internal,*key,entries[0].public_key,origin='RECOVERED' if private else 'WATCH_ONLY',generation=self.wallet._generation if private else None,recovery_import=True)
                    if private:
                        secret,public=master.derive_mercaweave(records.network.genesis_bytes,*key,require_lock=self.wallet.session._requires_locked_memory)
                        with secret,public:
                            members=[]
                            for index in range(64):
                                nonce=master.address_nonce(records.network.genesis_bytes,*key,index)
                                members.append((index,nonce,Address(records.network,3,public.mercaweave_commitment(records.network.genesis_bytes,nonce))))
                    else:
                        with self.native.public_key(entries[0].public_key) as public:members=[(entry.position,entry.nonce,Address(records.network,3,public.mercaweave_commitment(records.network.genesis_bytes,entry.nonce))) for entry in entries]
                    group=self.store.finish(group.record_id,tuple(members),generation=self.wallet._generation if private else None,recovery_import=True)
                    result.append(self._bound(group))
                    with self.database._atomic() as db:
                        db.execute('INSERT OR IGNORE INTO wallet_group_proof_links VALUES(?,?)',(group.sequence,proof[0]))
                        current=_checkpoint(db,name)
                        if type(current) is not dict or set(current)!={'fingerprint','after','done'} or current['fingerprint']!=fingerprint or type(current['after']) is not int or not 0<=current['after']<=len(coordinates) or type(current['done']) is not bool:raise WalletError(6008)
                        if current['after']<ordinal+1:_save(db,name,dict(fingerprint=fingerprint,after=ordinal+1,done=False))
                with self.database._atomic() as db:
                    _save(db,name,dict(fingerprint=fingerprint,after=len(coordinates),done=True),True)
                    WalletStateStore._audit(db,'GROUP_RECORDS_IMPORTED',dict(operation=operation,fingerprint=fingerprint,groups=len(coordinates)),None)
                return tuple(result)

    def restore_groups(self,operation: str,data: bytes,*,certificate: MonitoringCertificate|None=None,authorize: bool=False) -> tuple[WalletGroup,...]:
        return self.import_records(operation,data,certificate=certificate,authorize=authorize)
