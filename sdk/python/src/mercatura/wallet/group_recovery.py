# SPDX-License-Identifier: MIT
"""Group custody/freshness extension of the shared bounded recovery engine.

An expected issuance digest and complete namespace inventory must come from an
independently current operator ledger. A local backup/cursor is not that evidence.
"""
from dataclasses import dataclass
import hashlib
from mercatura.crypto import NativeLibrary
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .recovery import WalletRecovery,RecoveryProgress,_evidence
from .recovery_state import recovery_state
from .sync import _checkpoint,_save
from .groups import GroupManager,WalletGroup
from .group_records import GroupRecords,MonitoringCertificate
from .keys import coordinate,operation_id
from .storage import _json


@dataclass(frozen=True)
class GroupRecoveryPolicy:
    groups_per_step: int=1

    def __post_init__(self):
        if type(self.groups_per_step) is not int or not 1<=self.groups_per_step<=128:raise ValidationError(4001)


def _members(db,group):
    rows=tuple(db.execute("SELECT m.address_index,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce END,CASE WHEN typeof(a.script)='blob' AND length(a.script)=34 THEN a.script END,CASE WHEN typeof(i.operation)='text' AND length(i.operation)<=128 THEN i.operation END FROM wallet_group_members m JOIN wallet_addresses a ON a.sequence=m.address_sequence LEFT JOIN wallet_group_issuance i ON i.address_sequence=m.address_sequence WHERE m.group_sequence=? ORDER BY m.address_index LIMIT 65",(group.sequence,)))
    if not 1<=len(rows)<=64 or tuple(row[0] for row in rows)!=tuple(range(len(rows))) or any(type(row[1]) is not bytes or len(row[1])!=32 or type(row[2]) is not bytes or len(row[2])!=34 or row[2][:2]!=b'\x53\x20' for row in rows):raise WalletError(6008)
    return rows


def _digest(db,group,network,format="python-v1"):
    if type(format) is not str or format not in ("python-v1", "typescript-v1"):
        raise ValidationError(4001)
    if group.state!='READY':raise WalletError(6007)
    rows=_members(db,group)
    value=dict(genesis=network.genesis_hash,coordinates=[group.account,group.purpose,group.group_index],public_key=group.public_key.hex(),retired=bool(group.retired) if format=="typescript-v1" else int(group.retired),members=[[index,nonce.hex(),script.hex(),operation] for index,nonce,script,operation in rows])
    return hashlib.sha256(_json(value,65536)).hexdigest()


def group_issuance_digest(groups: GroupManager,group: WalletGroup,*,format: str="python-v1") -> str:
    """Current bounded source snapshot, not an independent freshness attestation."""
    if type(groups) is not GroupManager:raise ValidationError(4001)
    current=groups._current(group)
    with groups.database._atomic(write=False) as db:return _digest(db,current,groups.database.identity.network,format)


class GroupWalletRecovery(WalletRecovery):
    _supports_groups=True

    def __init__(self,groups: GroupManager,provider=None,*,journal=None,sync_policy=None,policy: GroupRecoveryPolicy|None=None):
        if type(groups) is not GroupManager or type(groups.native) is not NativeLibrary:raise ValidationError(4001)
        super().__init__(groups.database,provider,wallet=groups.wallet,journal=journal,sync_policy=sync_policy)
        self.groups=groups;self.policy=GroupRecoveryPolicy() if policy is None else policy
        if type(self.policy) is not GroupRecoveryPolicy or self.policy.groups_per_step>self.database.storage_policy.mutation_batch:raise ValidationError(4001)

    def issuance_digest(self,group: WalletGroup,*,format: str="python-v1") -> str:
        """Export a source snapshot digest; this does NOT attest its own freshness."""
        return group_issuance_digest(self.groups,group,format=format)

    def _names(self,db):
        state=recovery_state(db)
        if state is None:raise WalletError(6008)
        token=hashlib.sha256(_json(dict(category=state['category'],provenance=state['provenance']),16384)).hexdigest()
        return state,token,'__sdk7_gm:'+token,'__sdk7_gr:'+token+':','__sdk7_ga:'+token+':'

    def _targets(self,db):
        return [db.execute('SELECT COALESCE(MAX(sequence),0) FROM '+name).fetchone()[0] for name in ('wallet_groups','wallet_group_issuance','wallet_group_proofs')]

    def _meta(self,db,*,create=False,evidence=None):
        state,token,name,ranges,attestations=self._names(db);meta=_checkpoint(db,name)
        if meta is None:
            if not create:return state,name,ranges,attestations,None
            if state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY'):raise WalletError(6011)
            meta=dict(token=token,evidence=evidence,expected=None,attested=0,stage='ranges',counter_after=[-1,-1],group_after=0,observed=0,targets=self._targets(db))
        keys={'token','evidence','expected','attested','stage','counter_after','group_after','observed','targets'}
        if type(meta) is not dict or set(meta)!=keys or meta['token']!=token or meta['stage'] not in ('ranges','counters','groups','complete') or type(meta['counter_after']) is not list or len(meta['counter_after'])!=2 or type(meta['targets']) is not list or len(meta['targets'])!=3:raise WalletError(6008)
        _evidence(meta['evidence'])
        for value in [meta['attested'],meta['group_after'],meta['observed'],*meta['targets']]:coordinate(value,2**63-1)
        for value in meta['counter_after']:
            if type(value) is not int or not -1<=value<=2**32-1:raise WalletError(6008)
        if meta['expected'] is not None:coordinate(meta['expected'],2**63-1)
        if self._targets(db)!=meta['targets']:raise WalletError(6007)
        if evidence is not None and meta['evidence']!=evidence:raise WalletError(6011)
        return state,name,ranges,attestations,meta

    def restore_distribution(self,records: tuple[tuple[WalletGroup,str,int],...],*,evidence_sha256: str,authorize: bool=False) -> None:
        """Restore exact independently known identities before attesting recovery.

        Core portable group files do not contain SDK operation/customer mappings;
        they cannot substitute for this external history.
        """
        if authorize is not True:raise FinancialSafetyError(8007)
        _evidence(evidence_sha256)
        if type(records) is not tuple or len(records)>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        if any(type(record) is not tuple or len(record)!=3 for record in records):raise ValidationError(4001)
        checked=[]
        for group,operation,index in records:
            current=self.groups._current(group);operation_id(operation);coordinate(index,63);checked.append((current,operation,index))
        with self.database._atomic() as db:
            state,_,name,_,_=self._names(db)
            if state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY') or _checkpoint(db,name) is not None:raise WalletError(6011)
            for group,operation,index in checked:
                member=db.execute('SELECT address_sequence FROM wallet_group_members WHERE group_sequence=? AND address_index=?',(group.sequence,index)).fetchone()
                if member is None:raise WalletError(6008)
                old=db.execute('SELECT group_sequence,address_sequence FROM wallet_group_issuance WHERE operation=?',(operation,)).fetchone()
                if old is not None:
                    if old!=(group.sequence,member[0]):raise WalletError(6011)
                else:db.execute('INSERT INTO wallet_group_issuance(operation,group_sequence,address_sequence) VALUES(?,?,?)',(operation,group.sequence,member[0]))
            self.store._audit(db,'GROUP_DISTRIBUTION_RESTORED',dict(records=len(checked),evidence_sha256=evidence_sha256))

    def restore_retirement(self,operation: str,group: WalletGroup,*,evidence_sha256: str,authorize: bool=False) -> None:
        """Restore an independently known original retirement before attestation.

        Only monotonic retirement is possible. This neither issues an address nor
        releases custody/recovery holds; an exact prior operation is idempotent.
        """
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation);_evidence(evidence_sha256);current=self.groups._current(group)
        with self.database._atomic() as db:
            state,_,name,_,_=self._names(db);current=self.groups.store._row(db,current.record_id)
            prior=db.execute('SELECT group_sequence,kind,label FROM wallet_group_actions WHERE operation=?',(operation,)).fetchone()
            if prior is not None:
                if prior!=(current.sequence,'RETIRE',None):raise WalletError(6011)
                if not current.retired:raise WalletError(6008)
                return
            if state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY') or _checkpoint(db,name) is not None:raise WalletError(6011)
            db.execute("INSERT INTO wallet_group_actions(operation,group_sequence,kind,label) VALUES(?,?,'RETIRE',NULL)",(operation,current.sequence))
            db.execute('UPDATE wallet_groups SET retired=1,version=version+1 WHERE sequence=?',(current.sequence,))
            self.store._audit(db,'GROUP_RETIREMENT_RESTORED',dict(operation=operation,group=current.record_id,evidence_sha256=evidence_sha256))

    def attest_group(self,group: WalletGroup,*,expected_digest: str,evidence_sha256: str,
                     authorize: bool=False,format: str="python-v1") -> None:
        """Verify an explicitly named historical digest and retain its original evidence."""
        if authorize is not True:
            raise FinancialSafetyError(8007)
        _evidence(expected_digest)
        _evidence(evidence_sha256)
        current = self.groups._current(group)
        network = self.database.identity.network
        with self.database._atomic() as db:
            state,name,_,attestations,meta = self._meta(db,create=True,evidence=evidence_sha256)
            if state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY'):
                raise WalletError(6011)
            fresh = self.groups.store._row(db, current.record_id)
            if fresh is None:
                raise WalletError(6008)
            if _digest(db,fresh,network,format) != expected_digest:
                raise WalletError(6007)
            canonical = expected_digest if format == "python-v1" else _digest(db,fresh,network)
            key = attestations + f'{fresh.sequence:016x}'
            old = _checkpoint(db,key)
            value = dict(digest=canonical,group_id=fresh.record_id)
            if old is not None and old != value:
                raise WalletError(6011)
            if format != "python-v1":
                proof_key = "__sdk7_gd:" + meta["token"] + f":{fresh.sequence:016x}:" + format
                proof = dict(format=format,source_digest=expected_digest,canonical_digest=canonical,
                             evidence_sha256=evidence_sha256,group_id=fresh.record_id)
                prior = _checkpoint(db,proof_key)
                if prior is not None and prior != proof:
                    raise WalletError(6011)
                _save(db,proof_key,proof,True)
            _save(db,key,value,True)
            _save(db,name,meta)

    def attest_namespaces(self,records: tuple[tuple[int,int,int],...],*,expected_namespace_count: int,evidence_sha256: str,authorize: bool=False) -> None:
        """Independent complete account/purpose inventory and nondecreasing highwater."""
        if authorize is not True:raise FinancialSafetyError(8007)
        _evidence(evidence_sha256);coordinate(expected_namespace_count,2**63-1)
        if type(records) is not tuple or len(records)>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        for record in records:
            if type(record) is not tuple or len(record)!=3:raise ValidationError(4001)
            coordinate(record[0]);coordinate(record[1],2);coordinate(record[2],2**32)
        if len({record[:2] for record in records})!=len(records):raise ValidationError(4001)
        with self.database._atomic() as db:
            state,name,ranges,_,meta=self._meta(db,create=True,evidence=evidence_sha256)
            if state['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY') or meta['expected'] not in (None,expected_namespace_count):raise WalletError(6011)
            for account,purpose,target in records:
                counter=db.execute('SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?',(account,purpose)).fetchone()
                if target!=(0 if counter is None else counter[0]):raise WalletError(6007)
                key=ranges+f'{account:08x}:{purpose}';old=_checkpoint(db,key)
                if old is not None:
                    if (old['account'],old['purpose'],old['target'])!=(account,purpose,target):raise WalletError(6011)
                else:
                    _save(db,key,dict(account=account,purpose=purpose,target=target,index=0),target==0);meta['attested']+=1
            if meta['attested']>expected_namespace_count:raise WalletError(6008)
            meta['expected']=expected_namespace_count;_save(db,name,meta)

    def _verify_custody(self,group,rows):
        network=self.database.identity.network
        if self.wallet is not None:
            if group.origin not in ('DERIVED','RECOVERED') or len(rows)!=64:raise WalletError(6008)
            with self.wallet._custody(),self.wallet.session._private_material() as master:
                secret,public=master.derive_mercaweave(network.genesis_bytes,group.account,group.purpose,group.group_index,require_lock=self.wallet._require_lock)
                with secret,public:
                    if public.export()!=group.public_key:raise WalletError(6008)
                    for index,nonce,script,_ in rows:
                        if master.address_nonce(network.genesis_bytes,group.account,group.purpose,group.group_index,index)!=nonce or b'\x53\x20'+public.mercaweave_commitment(network.genesis_bytes,nonce)!=script:raise WalletError(6008)
            return
        with self.database._atomic(write=False) as db:
            proof=db.execute("SELECT CASE WHEN typeof(p.records)='blob' AND length(p.records)<=8179815 THEN p.records END,CASE WHEN typeof(p.certificate)='blob' AND length(p.certificate)=5265 THEN p.certificate END,CASE WHEN typeof(p.trusted_commitment)='blob' AND length(p.trusted_commitment)=32 THEN p.trusted_commitment END FROM wallet_group_proof_links l JOIN wallet_group_proofs p ON p.sequence=l.proof_sequence WHERE l.group_sequence=? ORDER BY l.proof_sequence DESC LIMIT 1",(group.sequence,)).fetchone()
        if proof is None or type(proof[0]) is not bytes or proof[1] is None or proof[2] is None:raise WalletError(6008)
        records=GroupRecords.parse(proof[0],network);certificate=MonitoringCertificate.parse(proof[1]);certificate.verify(records,self.groups.native,trusted_commitment=proof[2])
        entries=tuple(entry for entry in records.entries if (entry.account,entry.purpose,entry.group)==(group.account,group.purpose,group.group_index))
        if len(entries)!=len(rows) or any((entry.position,entry.public_key,entry.nonce)!=(row[0],group.public_key,row[1]) for entry,row in zip(entries,rows)):raise WalletError(6008)
        with self.groups.native.public_key(group.public_key) as public:
            for _,nonce,script,_ in rows:
                if b'\x53\x20'+public.mercaweave_commitment(network.genesis_bytes,nonce)!=script:raise WalletError(6008)

    def _group_step(self):
        with self.database._atomic(write=False) as db:
            completed=recovery_state(db)
            if completed is not None and completed['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY'):return None
            state,name,ranges,attestations,meta=self._meta(db)
            if meta is None or meta['expected'] is None or meta['attested']!=meta['expected']:return RecoveryProgress('GROUP_RECONCILIATION_REQUIRED',0,False)
            if state['category']=='MERCAWEAVE_RECORDS' and meta['targets'][0]==0:raise WalletError(6007)
            if meta['stage']=='complete':return None
            pending=db.execute('SELECT name FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 ORDER BY name LIMIT 1',(ranges,ranges+'~')).fetchone()
        if pending:
            for processed in range(self.policy.groups_per_step):
                with self.database._atomic(write=False) as db:
                    value=_checkpoint(db,pending[0]);previous=dict(value)
                    if set(value)!={'account','purpose','target','index'}:raise WalletError(6008)
                    coordinate(value['account']);coordinate(value['purpose'],2);coordinate(value['target'],2**32);coordinate(value['index'],value['target'])
                    identity=db.execute('SELECT record_id FROM wallet_groups WHERE account=? AND purpose=? AND group_index=?',(value['account'],value['purpose'],value['index'])).fetchone()
                    group=None if identity is None else self.groups.store._row(db,identity[0])
                    if group is None:raise WalletError(6007)
                    expected=_checkpoint(db,attestations+f'{group.sequence:016x}')
                    digest=_digest(db,group,self.database.identity.network);rows=_members(db,group)
                    if expected!=dict(digest=digest,group_id=group.record_id):return RecoveryProgress('GROUP_RECONCILIATION_REQUIRED',0,False)
                self._verify_custody(group,rows)
                with self.database._atomic() as db:
                    self._meta(db)
                    if _checkpoint(db,pending[0])!=previous or _digest(db,group,self.database.identity.network)!=digest:raise WalletError(6011)
                    if self.wallet is not None and db.execute('SELECT generation FROM encrypted_vault').fetchone()!=(self.wallet._generation,):raise WalletError(6004)
                    value['index']+=1;_save(db,pending[0],value,value['index']==value['target'])
                if value['index']==value['target']:break
            return RecoveryProgress('VERIFYING_GROUP_CUSTODY',processed+1,False)
        budget=min(self.database.storage_policy.mutation_batch,self.database.storage_policy.maximum_page_size)
        with self.database._atomic() as db:
            state,name,ranges,attestations,meta=self._meta(db)
            if meta['stage'] in ('ranges','counters'):
                meta['stage']='counters';rows=tuple(db.execute('SELECT account,purpose,next_group FROM wallet_group_counters WHERE (account,purpose)>(?,?) ORDER BY account,purpose LIMIT ?',(*meta['counter_after'],budget)))
                for account,purpose,target in rows:
                    value=_checkpoint(db,ranges+f'{account:08x}:{purpose}')
                    if value!=dict(account=account,purpose=purpose,target=target,index=target):raise WalletError(6007)
                    if db.execute('SELECT 1 FROM wallet_groups WHERE account=? AND purpose=? AND group_index>=? LIMIT 1',(account,purpose,target)).fetchone():raise WalletError(6008)
                    meta['counter_after']=[account,purpose];meta['observed']+=1
                if not rows:
                    if meta['observed']!=meta['expected']:raise WalletError(6007)
                    meta['stage']='groups'
                _save(db,name,meta);return RecoveryProgress('VERIFYING_GROUP_NAMESPACES',len(rows),False)
            rows=tuple(db.execute('SELECT sequence,account,purpose,group_index FROM wallet_groups WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?',(meta['group_after'],meta['targets'][0],budget)))
            for sequence,account,purpose,index in rows:
                value=_checkpoint(db,ranges+f'{account:08x}:{purpose}')
                if value is None or not index<value['index']==value['target']:raise WalletError(6008)
                meta['group_after']=sequence
            if not rows:meta['stage']='complete'
            _save(db,name,meta);return RecoveryProgress('VERIFYING_GROUP_COMPLETENESS',len(rows),False)

    def step(self):
        progress=self._group_step()
        return progress if progress is not None else super().step()

    def authorize_offline_custody(self,*,evidence_sha256,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        progress=self._group_step()
        if progress is not None:raise WalletError(6007)
        return super().authorize_offline_custody(evidence_sha256=evidence_sha256,authorize=True)
