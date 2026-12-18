# SPDX-License-Identifier: MIT
"""Bounded SDK pages over supported Core history; Core prefix costs are separate."""
from mercatura.errors import FinancialSafetyError,ValidationError,ResourceError
from mercatura.rpc.models import hash_identifier


def initial_history():
    return dict(phase='BOOTSTRAP',offset=0,last_count=0,watch_after='',audit_after='',
        reorg_ancestor=None,reorg_after=[-1,''],event_work=None,tip=None,height=0)


def validate_history(value):
    if type(value) is not dict or set(value)!=set(initial_history()):raise ValidationError(4005)
    if value['phase'] not in ('BOOTSTRAP','HEAD','HELD'):raise ValidationError(4005)
    for key in ('offset','last_count','height'):
        if type(value[key]) is not int or not 0<=value[key]<2**31:raise ValidationError(4005)
    for key in ('watch_after','audit_after'):
        if value[key]!='':hash_identifier(value[key])
    if value['tip'] is not None:hash_identifier(value['tip'])
    if value['reorg_ancestor'] is not None and (type(value['reorg_ancestor']) is not int or value['reorg_ancestor']<0):raise ValidationError(4005)
    cursor=value['reorg_after']
    if type(cursor) is not list or len(cursor)!=2 or type(cursor[0]) is not int or cursor[0]<-1:raise ValidationError(4005)
    if cursor[1]!='':hash_identifier(cursor[1])
    work=value['event_work']
    if work is not None:
        if type(work) is not dict or set(work)!={'sequence','block','position'} or type(work['sequence']) is not str or not work['sequence'].isdigit():raise ValidationError(4005)
        hash_identifier(work['block'])
        if type(work['position']) is not int or work['position']<0:raise ValidationError(4005)


class WalletHistoryPager:
    """No lifetime SDK map or offset ceiling below the native RPC integer range.

    History pages return a bounded list. Core1.0.4 internally builds a count+skip
    prefix; owner-approved compatibility finding SDK4-HISTORY-001 records that cost.
    SQL identities deduplicate overlapping pages as new wallet entries arrive.
    A decreasing wallet count or incomplete identity coverage fails closed.
    """
    def __init__(self,monitor):
        self.monitor=monitor;self.store=monitor.store;self.instance=monitor.instance;self.alias=monitor.alias
        self.store.begin_history(self.instance,self.alias)

    def advance(self,tip,height,client):
        token=self.store.history_claim(self.instance,self.alias)
        try:return self._advance(tip,height,client,token)
        finally:self.store.history_release(self.instance,self.alias,token)

    def _advance(self,tip,height,client,token):
        monitor=self.monitor;maximum=monitor.maximum
        loaded=self.store.history_state(self.instance,self.alias);state=loaded['value'];revision=loaded['revision']
        info=monitor.rpc.call('getwalletinfo');count=info.get('txcount')
        if type(count) is not int or not 0<=count<2**31:raise FinancialSafetyError(8011)
        if count<state['last_count'] or state['phase']=='HELD':
            state['phase']='HELD';self.store.history_save(self.instance,self.alias,token,revision,state)
            raise FinancialSafetyError(8011)
        state['last_count']=count
        # Header/reorg events are the durable SDK3 foundation. A block's txid list
        # is bounded by transport/consensus size; position is durable between calls.
        events=monitor.events.read(monitor.subscription,limit=maximum)
        used=0
        for event in events:
            payload=event['payload'];kind=event['event_type']
            if kind=='CHAIN_RECONCILIATION_REQUIRED':raise FinancialSafetyError(8011)
            if 'txid' in payload:
                monitor._transaction(hash_identifier(payload['txid']),None,tip,height,client,history_token=token)
            if kind=='CHAIN_REORGANIZED':
                ancestor=payload['common_ancestor']
                if type(ancestor) is not int or ancestor<0:raise FinancialSafetyError(8011)
                # Confirmation loss can cross settlement/maturity thresholds even
                # when the transaction's own block remains active. Revisit the
                # bounded-height threshold window as well as disconnected blocks.
                boundary=max(0,min(ancestor,height-max(self.store.history_target(self.instance,self.alias),101)))
                state['reorg_ancestor']=boundary;state['reorg_after']=[boundary,'']
            if kind=='BLOCK_CONNECTED':
                block=hash_identifier(payload['block_hash'])
                current=state['event_work'];sequence=str(event['sequence'])
                position=current['position'] if current is not None and current['sequence']==sequence and current['block']==block else 0
                values=monitor.rpc.call('getblock',[block,1]).get('tx')
                if type(values) is not list or position>len(values):raise FinancialSafetyError(8011)
                for txid in values[position:position+maximum-used]:
                    hash_identifier(txid)
                    if self.store.history_contains(self.instance,self.alias,txid):monitor._transaction(txid,None,tip,height,client,history_token=token)
                    position+=1;used+=1
                if position<len(values):
                    state['event_work']=dict(sequence=sequence,block=block,position=position);break
                state['event_work']=None
            # Persist event-induced work before ack. If ack is interrupted, replay
            # is idempotent; it cannot create another deposit or financial effect.
            self.store.history_save(self.instance,self.alias,token,revision,state);revision+=1
            monitor.events.acknowledge(monitor.subscription,event['sequence'])
            if used>=maximum:break
        if state['reorg_ancestor'] is not None:
            rows=self.store.history_page(self.instance,self.alias,kind='affected',after=state['reorg_after'],ancestor=state['reorg_ancestor'],limit=maximum)
            for row in rows:
                monitor._transaction(row['txid'],None,tip,height,client,history_token=token);state['reorg_after']=row['cursor']
            if len(rows)<maximum:state['reorg_ancestor']=None;state['reorg_after']=[-1,'']
        else:
            # Offset pagination is only for discovery, never a spending retry. Core
            # appends wallet entries at the front; overlap is harmless and count
            # coverage catches new records not yet visited at the head.
            rows=monitor.rpc.call('listtransactions',['*',maximum,state['offset'],False])
            if type(rows) is not list or len(rows)>maximum:raise ResourceError(9011)
            ids=set()
            for row in rows:ids.add(hash_identifier(row.get('txid')))
            for txid in sorted(ids):monitor._transaction(txid,None,tip,height,client,history_token=token)
            state['offset']+=len(rows)
            if state['offset']>=2**31:raise ResourceError(9011)
            known=self.store.history_state(self.instance,self.alias)['known']
            if len(rows)<maximum:
                state['offset']=0
                if known==count:state['phase']='HEAD'
                elif state['phase']=='HEAD':state['phase']='BOOTSTRAP'
                else:
                    # One full pass plus a head catch-up pass may be necessary
                    # after concurrent insertions. Repetition remains bounded.
                    state['phase']='BOOTSTRAP'
            elif state['phase']=='HEAD' and known==count:
                state['offset']=0
            # Only active immature/unconfirmed records need routine refresh. Mature
            # records are revisited by affected reorg/block identities or explicit
            # bounded audit, not by lifetime materialization every poll.
            active=self.store.history_page(self.instance,self.alias,kind='watch',after=state['watch_after'],limit=maximum)
            for row in active:monitor._transaction(row['txid'],None,tip,height,client,history_token=token)
            state['watch_after']=active[-1]['txid'] if len(active)==maximum else ''
        addresses_ready=self.store.history_match_addresses(self.instance,self.alias,token,limit=maximum,height=height)
        state['tip']=tip;state['height']=height
        if monitor.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8008)
        final_count=monitor.rpc.call('getwalletinfo').get('txcount')
        self.store.history_save(self.instance,self.alias,token,revision,state)
        return (type(final_count) is int and final_count==count and state['reorg_ancestor'] is None
            and state['event_work'] is None and addresses_ready and self.store.history_ready(self.instance,self.alias,count))
