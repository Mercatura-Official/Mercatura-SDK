# SPDX-License-Identifier: MIT
"""Bounded exact group/address balance reports over the existing output ledger."""
from dataclasses import dataclass
from mercatura.errors import ValidationError,WalletError,CompatibilityError,MercaturaError
from .groups import GroupManager,WalletGroup
from .group_addresses import GroupAddress
from .independent import WalletKind
from .sync import WalletSynchronizer,SyncPolicy,SyncProgress,BalanceSnapshot,_checkpoint,_save
from .provider import BlockchainProvider
from .balance_ledger import COLUMNS,totals,contributions


@dataclass(frozen=True)
class GroupBalancePolicy:
    records_per_step: int=128

    def __post_init__(self):
        if type(self.records_per_step) is not int or not 1<=self.records_per_step<=16384:raise ValidationError(4001)


@dataclass(frozen=True)
class GroupBalanceSnapshot:
    scope: str
    confirmed: int
    unconfirmed: int
    immature: int
    unknown: int
    conflicted: int
    reserved: int
    available: int|None
    height: int
    block_hash: str|None
    ledger_revision: int
    complete_at_anchor: bool
    state: str
    processed: int


class GroupMonitor:
    def __init__(self,groups: GroupManager,provider: BlockchainProvider,*,policy: GroupBalancePolicy|None=None,sync_policy: SyncPolicy|None=None):
        if type(groups) is not GroupManager or getattr(provider,'network',None)!=groups.database.identity.network:raise ValidationError(4001)
        if groups.database.identity.kind==WalletKind.RPC_BACKED:raise CompatibilityError(5004)
        self.groups=groups;self.database=groups.database;self.provider=provider
        self.policy=GroupBalancePolicy() if policy is None else policy
        if type(self.policy) is not GroupBalancePolicy or self.policy.records_per_step>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        self.sync=WalletSynchronizer(self.database,provider,policy=sync_policy)

    def step(self) -> SyncProgress:
        """Existing bounded chain/mempool/reorganization processing, no private data."""
        return self.sync.step()

    def wallet_balances(self) -> BalanceSnapshot:
        return self.sync.balances()

    @staticmethod
    def _validate(value):
        keys={'scope','ledger_revision','member_target','output_target','member','output_after','done','totals'}
        if type(value) is not dict or set(value)!=keys or type(value['scope']) is not str or type(value['done']) is not bool or type(value['totals']) is not dict or set(value['totals'])!=set(COLUMNS):raise WalletError(6008)
        for key in ('ledger_revision','member_target','output_target','member','output_after'):
            if type(value[key]) is not int or not 0<=value[key]<=2**63-1:raise WalletError(6008)
        for total in value['totals'].values():
            if type(total) is not str or not total.isascii() or not total.isdecimal() or len(total)>64 or str(int(total))!=total:raise WalletError(6008)
        if value['output_after']>value['output_target'] or value['member']>value['member_target']:raise WalletError(6008)

    def balances(self,group: WalletGroup|None=None,*,address: GroupAddress|None=None,restart: bool=False) -> GroupBalanceSnapshot:
        """Advance one durable bounded report; explicit restart after a stale ledger.

        group=None reports all MercaWeave members, not unrelated Standard PQ funds.
        Enumerated data and financially available balances remain separate states.
        """
        try:return self._balances(group,address=address,restart=restart)
        except MercaturaError as error:
            if error.sdk_code==6008:
                try:
                    with self.database._atomic() as db:
                        db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
                        self.sync.store._audit(db,'GROUP_BALANCE_HOLD',dict(sdk_code=6008))
                except MercaturaError:pass
            raise

    def _balances(self,group,*,address,restart):
        if type(restart) is not bool:raise ValidationError(4001)
        current=None if group is None else self.groups._current(group)
        if address is not None:
            if current is None or type(address) is not GroupAddress or address.wallet_id!=self.database.identity.wallet_id or address.genesis_hash!=self.database.identity.network.genesis_hash or address.group_id!=current.record_id:raise WalletError(6011)
        scope=('all' if current is None else current.record_id)+(':'+str(address.record.sequence) if address is not None else '')
        name='__sdk7_balances:'+scope
        with self.database._atomic() as db:
            values=totals(db);revision=values['revision']
            if address is not None:
                found=db.execute('SELECT address_sequence FROM wallet_group_members WHERE address_sequence=? AND group_sequence=?',(address.record.sequence,current.sequence)).fetchone()
                if found is None:raise WalletError(6011)
                member_target=address.record.sequence
            elif current is None:member_target=db.execute('SELECT COALESCE(MAX(address_sequence),0) FROM wallet_group_members').fetchone()[0]
            else:member_target=db.execute('SELECT COALESCE(MAX(address_sequence),0) FROM wallet_group_members WHERE group_sequence=?',(current.sequence,)).fetchone()[0]
            work=_checkpoint(db,name)
            if work is not None:self._validate(work)
            if work is not None and work['scope']!=scope:raise WalletError(6008)
            stale=work is not None and (work['ledger_revision']!=revision or work['member_target']!=member_target)
            if work is None or restart:
                work=dict(scope=scope,ledger_revision=revision,member_target=member_target,output_target=db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_outputs').fetchone()[0],member=0,output_after=0,done=False,totals={key:'0' for key in COLUMNS});stale=False
            processed=0
            if not stale:
                budget=self.policy.records_per_step
                while budget and not work['done']:
                    if work['member']==0:
                        if address is not None:member=address.record.sequence if not work['output_after'] else None
                        else:
                            query='SELECT address_sequence FROM wallet_group_members WHERE address_sequence<=?'
                            args=[member_target]
                            if current is not None:query+=' AND group_sequence=?';args.append(current.sequence)
                            member=db.execute(query+' ORDER BY address_sequence LIMIT 1',args).fetchone();member=None if member is None else member[0]
                        if member is None:work['done']=True;break
                        work['member']=member
                    page_limit=budget
                    rows=tuple(db.execute('SELECT o.sequence,b.bucket,b.reserved,b.units FROM wallet_outputs o LEFT JOIN wallet_output_buckets b ON b.output_sequence=o.sequence WHERE o.address_sequence=? AND o.sequence>? AND o.sequence<=? ORDER BY o.sequence LIMIT ?',(work['member'],work['output_after'],work['output_target'],page_limit)))
                    if rows:
                        for sequence,bucket,reserved,units in rows:
                            if bucket not in ('CONFIRMED','UNCONFIRMED','IMMATURE','UNKNOWN','CONFLICTED','SPENT') or type(reserved) is not int or reserved not in (0,1) or type(units) is not int or units<0:raise WalletError(6008)
                            add=contributions(bucket,reserved,units)
                            for key in COLUMNS:
                                total=int(work['totals'][key])+add[key]
                                if len(str(total))>64:raise WalletError(6008)
                                work['totals'][key]=str(total)
                            work['output_after']=sequence;processed+=1;budget-=1
                    if len(rows)<page_limit:
                        if address is not None:work['done']=True;break
                        query='SELECT address_sequence FROM wallet_group_members WHERE address_sequence>? AND address_sequence<=?'
                        args=[work['member'],member_target]
                        if current is not None:query+=' AND group_sequence=?';args.append(current.sequence)
                        member=db.execute(query+' ORDER BY address_sequence LIMIT 1',args).fetchone()
                        if member is None:work['done']=True;break
                        work['member']=member[0];work['output_after']=0;budget-=1;processed+=1
                _save(db,name,work,work['done'])
            result={key:int(work['totals'][key]) for key in COLUMNS}
            if result['reserved_confirmed']>result['confirmed'] or result['reserved_confirmed']>result['reserved']:raise WalletError(6008)
        # Revalidate the live accounting hold and ledger stamp before publishing.
        final=self.sync.balances()
        with self.database._atomic(write=False) as db:
            unchanged=totals(db)['revision']==work['ledger_revision']
            if current is None:
                unchanged=unchanged and db.execute('SELECT COALESCE(MAX(address_sequence),0) FROM wallet_group_members').fetchone()[0]==member_target
        ready=not stale and unchanged and work['done'] and final.complete_at_anchor
        return GroupBalanceSnapshot(scope,result['confirmed'],result['unconfirmed'],result['immature'],result['unknown'],result['conflicted'],result['reserved'],result['confirmed']-result['reserved_confirmed'] if ready else None,final.height,final.block_hash,work['ledger_revision'],ready,'STALE_RESTART_REQUIRED' if stale or not unchanged else 'COMPLETE' if ready else 'ACCOUNTING_HELD' if work['done'] else 'SCANNING',processed)
