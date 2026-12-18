# SPDX-License-Identifier: MIT
"""Durable output-level deposit recognition over the SDK3 polling stream."""
import asyncio
import hashlib
import threading
from mercatura.events import EventPoller,stream_identity
from mercatura.errors import FinancialSafetyError,CompatibilityError,ValidationError,CoreRPCError,ResourceError
from mercatura.rpc.models import field_value,hash_identifier
from .models import canonical
from .history import WalletHistoryPager


class _ExchangeChainPoller(EventPoller):
    def _wallet(self,state,events,chain):
        # Exchange wallet history is normalized/paginated separately. The inherited
        # finite legacy map is retained for compatibility, never grown or treated
        # as complete exchange accounting. DepositMonitor verifies native flags.
        return chain['bestblockhash'],True


class DepositMonitor:
    @staticmethod
    def event_identity(registry,alias,*,wallet_role='deposit'):
        if wallet_role not in ('deposit','hot','cold','monitoring'):raise ValidationError(4005)
        binding=registry.select(wallet_role,alias)
        source='sdk4-'+hashlib.sha256(canonical([registry.exchange.identity.instance_id,registry.exchange.node_id,alias]).encode()).hexdigest()
        return stream_identity(registry.exchange.rpc.for_wallet(binding['wallet']),source_id=source,stream_id='deposits')

    def __init__(self,registry,alias,event_store,*,start_height=0,maximum_transactions=128,wallet_role='deposit'):
        if type(start_height) is not int or start_height!=0:raise ValidationError(4005)
        identity=self.event_identity(registry,alias,wallet_role=wallet_role)
        if event_store.identity!=identity:raise CompatibilityError(5001)
        if type(maximum_transactions) is not int or not 1<=maximum_transactions<=128:raise ValidationError(4005)
        self.registry=registry;self.exchange=registry.exchange;self.store=registry.store
        self.instance=self.exchange.identity.instance_id;self.alias=alias;self.events=event_store
        self.start=start_height;self.maximum=maximum_transactions;self._lock=threading.Lock()
        wallet=registry.select(wallet_role,alias)['wallet'];self.rpc=self.exchange.rpc.for_wallet(wallet)
        self.poller=_ExchangeChainPoller(self.rpc,event_store,source_id=identity['source_id'],stream_id=identity['stream_id'],
            start_height=start_height,required_confirmations=self.exchange.policy.deposit_confirmations,wallet_journal=registry.journal)
        self.subscription='sdk4-output-recognition'
        policy=dict(identity=identity,start_height=start_height)
        if wallet_role!='deposit':policy['wallet_role']=wallet_role
        self.store.bind_monitor(self.instance,alias,policy)
        self.events.subscribe(self.subscription)
        self.history=WalletHistoryPager(self)

    def _accounting(self):
        binding,client,info=self.registry._binding(self.alias)
        chain=self.rpc.call('getblockchaininfo');wallet=self.rpc.call('getwalletinfo')
        tip=hash_identifier(chain.get('bestblockhash'));height=field_value(chain,'blocks',int)
        processed=field_value(wallet,'lastprocessedblock',dict)
        if (height<0 or chain.get('initialblockdownload') is not False or type(chain.get('headers')) is not int or chain.get('headers')!=height
                or processed.get('hash')!=tip or type(processed.get('height')) is not int or processed.get('height')!=height
                or wallet.get('scanning') is not False or wallet.get('accounting_complete') is not True
                or any(wallet.get(k) is not False for k in ('pq_group_authentication_pending','pq_group_catchup_pending','pq_recovery_pending'))
                or wallet.get('pq_group_catchup_error')!=''
                or self.registry.journal.recovery_required(client._operations._scope())):raise FinancialSafetyError(8011)
        recovery=wallet.get('mercaweave_recovery')
        if (type(recovery) is not dict or recovery.get('status')!='complete' or recovery.get('error')!=''
                or any(recovery.get(k) is not False for k in ('authentication_pending','authentication_failed','catchup_pending','catchup_in_progress'))):raise FinancialSafetyError(8011)
        # No claim of historical completeness when required block bodies were pruned.
        if type(chain.get('pruned')) is not bool:raise FinancialSafetyError(8011)
        if chain['pruned'] and (type(chain.get('pruneheight')) is not int or chain['pruneheight']>self.start):raise FinancialSafetyError(8011)
        return tip,height,client

    def _transaction(self,txid,scripts,tip,height,client,*,history_token=None):
        txid=hash_identifier(txid)
        try:value=self.rpc.call('gettransaction',[txid])
        except CoreRPCError as error:
            if error.core_rpc_code!=-5:raise
            if history_token is not None:
                self.store.history_observe(self.instance,self.alias,history_token,txid,
                    dict(status='UNKNOWN',confirmations=None,block_hash=None,active_chain=None),None,True,[])
            raise FinancialSafetyError(8008) from None
        if value.get('txid')!=txid:raise ValidationError(4013)
        count=field_value(value,'confirmations',int);block=value.get('blockhash')
        active=False;block_height=None
        if count>0:
            block=hash_identifier(block);header=self.rpc.call('getblockheader',[block])
            block_height=field_value(header,'height',int)
            if (header.get('hash')!=block or header.get('confirmations')!=count or height-block_height+1!=count
                    or self.rpc.call('getblockhash',[block_height])!=block):raise FinancialSafetyError(8008)
            active=True
        elif block is not None:hash_identifier(block)
        conflicts=field_value(value,'walletconflicts',list)
        if len(conflicts)>128:raise ResourceError(9011)
        for conflict in conflicts:hash_identifier(conflict)
        replaced=value.get('replaced_by_txid')
        if replaced is not None:hash_identifier(replaced)
        observation=dict(status='REPLACED' if replaced else ('CONFLICTED' if count<0 else ('CONFIRMED' if active else 'UNCONFIRMED')),
            confirmations=count,block_hash=block,active_chain=active,conflicts=conflicts,replaced_by=replaced)
        transaction=client._operations.decode(field_value(value,'hex',str))
        if transaction.txid.value!=txid:raise ValidationError(4013)
        if len(transaction.outputs)>10000:raise ResourceError(9011)
        coinbase=any(i.coinbase for i in transaction.inputs)
        if coinbase and count<=0:observation['status']='ORPHANED'
        if self.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8008)
        target=self.store.history_target(self.instance,self.alias)
        self.store.history_observe(self.instance,self.alias,history_token,txid,observation,block_height,
            count<max(target,101 if coinbase else target),
            [dict(vout=output.index,units=output.amount.units,script=output.script.hex(),coinbase=coinbase)
                for output in transaction.outputs if len(output.script)==34 and output.script[:1] in (b'\x52',b'\x53')])

    def poll(self):
        if not self._lock.acquire(blocking=False):raise ResourceError(9011)
        try:return self._poll()
        except Exception:
            self.store.update_monitor(self.instance,self.alias,status='RECONCILIATION_REQUIRED')
            raise
        finally:self._lock.release()

    def _poll(self):
        prior=self.store.monitor(self.instance,self.alias)
        self.store.update_monitor(self.instance,self.alias,status='RECONCILING',scan_digest=prior['scan_digest'],scan_after=prior['scan_after'])
        tip,height,client=self._accounting()
        # Drain previously committed work before producing another header chunk.
        # Catch-up checkpoints deliberately remain unready: waiting for READY before
        # acknowledging them can fill the durable outbox and prevent catch-up.
        batch=self.events.read(self.subscription,limit=self.maximum)
        if batch:checkpoint=self.events.checkpoint
        else:
            checkpoint=self.poller.poll()
            batch=self.events.read(self.subscription,limit=self.maximum)
        history_ready=self.history.advance(tip,height,client)
        pending=bool(self.events.read(self.subscription,limit=1))
        current_tip,_,_=self._accounting()
        if current_tip!=tip:raise FinancialSafetyError(8008)
        ready=(checkpoint is not None and checkpoint.ready and checkpoint.value['block_hash']==tip
            and checkpoint.value['block_height']==height and history_ready and not pending
            and not self.registry.journal.has_unresolved())
        self.store.update_monitor(self.instance,self.alias,status='READY' if ready else 'RECONCILING',tip=tip,
            scan_digest='normalized-core-history-v1',scan_after='~' if history_ready else '')
        return self.store.monitor(self.instance,self.alias)

    async def poll_async(self):return await asyncio.to_thread(self.poll)
    def close(self):self.poller.close()
