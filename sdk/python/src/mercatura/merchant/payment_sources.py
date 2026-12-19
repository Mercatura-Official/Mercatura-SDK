# SPDX-License-Identifier: MIT
"""Read-only receipt adapters over the qualified wallet audit and Core monitor."""
from dataclasses import dataclass
import hashlib
import json
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from mercatura.exchange.deposits import DepositMonitor
from mercatura.exchange.models import canonical
from mercatura.rpc.models import hash_identifier
from mercatura.wallet.storage import WalletStateStore
from mercatura.wallet.sync import WalletSynchronizer
from .storage import _hash


@dataclass(frozen=True)
class ReceiptObservation:
    outpoint: OutPoint
    amount: Amount
    script: bytes
    coinbase: bool
    status: str
    height: int|None
    block_hash: str|None
    confirmations: int|None
    active_chain: bool|None
    tip: str
    issuance_operation: str|None=None

    def __post_init__(self):
        if type(self.outpoint) is not OutPoint or type(self.amount) is not Amount or type(self.script) is not bytes or len(self.script)!=34 or type(self.coinbase) is not bool:raise ValidationError(4005)
        if self.status not in ('CONFIRMED','UNCONFIRMED','CONFLICTED','REPLACED','UNKNOWN'):raise ValidationError(4005)
        if self.height is not None and (type(self.height) is not int or not 0<=self.height<=2147483647):raise ValidationError(4005)
        if self.block_hash is not None:hash_identifier(self.block_hash)
        hash_identifier(self.tip)
        if self.confirmations is not None and (type(self.confirmations) is not int or not -2147483648<=self.confirmations<=2147483647):raise ValidationError(4005)
        if self.active_chain is not None and type(self.active_chain) is not bool:raise ValidationError(4005)
        if self.status=='CONFIRMED' and (self.height is None or self.block_hash is None or self.active_chain is not True or self.confirmations is None or self.confirmations<1):raise ValidationError(4005)
        if self.status=='UNCONFIRMED' and (self.active_chain is not False or self.confirmations!=0):raise ValidationError(4005)

    def observation(self):
        return dict(status=self.status,height=self.height,block_hash=self.block_hash,confirmations=self.confirmations,active_chain=self.active_chain,verified_tip=self.tip)


@dataclass(frozen=True)
class ReceiptSourceSnapshot:
    ready: bool
    height: int
    tip: str|None
    revision: int
    high_water: int

    def stamp(self):return dict(height=self.height,tip=self.tip,revision=self.revision,high_water=self.high_water)


def _audit_fingerprint(row):
    # Continuity evidence over the existing bounded, typed audit record, not an
    # independent freshness/authentication claim for a copied database.
    return hashlib.sha256(json.dumps(row,sort_keys=True,separators=(',',':'),allow_nan=False).encode()).hexdigest()


class NativeReceiptSource:
    def __init__(self,synchronizer: WalletSynchronizer):
        if type(synchronizer) is not WalletSynchronizer:raise ValidationError(4005)
        self.synchronizer=synchronizer;self.database=synchronizer.database;self.state=synchronizer.store
        self.network=self.database.identity.network;self.wallet_id=self.database.identity.wallet_id
        self.source_identity=self.wallet_id
        self.key=_hash([self.network.genesis_hash,'NATIVE_WALLET_AUDIT',self.wallet_id])

    def advance(self):self.synchronizer.step()

    def snapshot(self) -> ReceiptSourceSnapshot:
        balance=self.synchronizer.balances()
        with self.database._atomic(write=False) as db:
            state,height,tip,revision=db.execute('SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1').fetchone()
            high=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_audit').fetchone()[0]
        ready=(balance.complete_at_anchor and balance.unknown==0 and state=='READY' and balance.height==height and balance.block_hash==tip)
        return ReceiptSourceSnapshot(bool(ready),height,tip,revision,high)

    def events(self,after: int,proof: str|None,limit: int):
        if after:
            prior=self.state.audit_page(after=after-1,limit=1)
            if not prior or prior[0]['sequence']!=after or _audit_fingerprint(prior[0])!=proof:raise FinancialSafetyError(8011)
        rows=self.state.audit_page(after=after,limit=limit)
        if any(row['sequence']!=after+i+1 for i,row in enumerate(rows)):raise FinancialSafetyError(8011)
        return rows

    def event_observation(self,event,snapshot):
        if event['kind']!='OUTPUT_OBSERVED':return None
        data=event['data'];record=self.outpoint(OutPoint(data['txid'],data['vout']),snapshot)
        if record is None:raise FinancialSafetyError(8011)
        return record

    def event_proof(self,event):return _audit_fingerprint(event)
    def acknowledge(self,db,event):pass  # Permanent source audit, local cursor only.

    def outpoint(self,point: OutPoint,snapshot: ReceiptSourceSnapshot):
        row=self.state.output(point)
        if row is None:return None
        value=row.observation
        with self.database._atomic(write=False) as db:
            address=db.execute('SELECT script,operation,origin FROM wallet_addresses WHERE sequence=?',(value.address_sequence,)).fetchone()
            if address is None:raise FinancialSafetyError(8011)
            operation=address[1]
            if address[2]=='MERCAWEAVE':
                issued=db.execute('SELECT operation FROM wallet_group_issuance WHERE address_sequence=?',(value.address_sequence,)).fetchone()
                operation=None if issued is None else issued[0]
        height=value.height;block=value.block_hash;active=None;count=None;status='UNKNOWN'
        if height is not None and block is not None:
            if height>snapshot.height or self.synchronizer.provider.block_hash(height)!=block:raise FinancialSafetyError(8016)
            active=True;count=snapshot.height-height+1;status='CONFIRMED'
        elif value.state=='UNCONFIRMED':active=False;count=0;status='UNCONFIRMED'
        elif value.state=='CONFLICTED':active=False;count=-1;status='CONFLICTED'
        elif value.state=='SPENT':
            # A spent unconfirmed parent remains provisional, never a failed
            # payment inferred merely from output spendability or disappearance.
            status='UNKNOWN'
        return ReceiptObservation(point,value.amount,address[0],value.coinbase,status,height,block,count,active,snapshot.tip,operation)

    def invoice_page(self,evidence,after,limit,snapshot,expected_script):
        sequence=evidence.get('sequence')
        if type(sequence) is not int or sequence<1 or evidence.get('wallet')!=self.wallet_id:raise FinancialSafetyError(8011)
        with self.database._atomic(write=False) as db:
            owner=db.execute('SELECT script,record_id FROM wallet_addresses WHERE sequence=?',(sequence,)).fetchone()
            if owner!=(expected_script,evidence.get('record_id')):raise FinancialSafetyError(8011)
            rows=db.execute('SELECT sequence,txid,vout FROM wallet_outputs WHERE address_sequence=? AND sequence>? ORDER BY sequence LIMIT ?',(sequence,0 if after is None else after,limit)).fetchall()
        result=tuple((r[0],self.outpoint(OutPoint(r[1],r[2]),snapshot)) for r in rows)
        if any(record is None for _,record in result):raise FinancialSafetyError(8011)
        return result


class CoreReceiptSource:
    """Qualified DepositMonitor and independent SDK4 event-consumer adapter."""
    def __init__(self,monitor: DepositMonitor,merchant_store,merchant: str):
        if type(monitor) is not DepositMonitor or monitor.store is not merchant_store.store or monitor.instance!=merchant_store.instance:raise CompatibilityError(5001)
        self.monitor=monitor;self.store=monitor.store;self.network=monitor.exchange.identity.network;self.wallet_id=monitor.alias
        binding=monitor.registry._binding(monitor.alias)[0]
        self.source_identity=canonical(dict(endpoint=monitor.exchange._endpoint,wallet=binding['wallet'],anchor=binding['anchor']))
        self.key=_hash([self.network.genesis_hash,'CORE_DEPOSIT_MONITOR',self.source_identity])
        self.consumer='sdk8-'+_hash([merchant_store.instance,merchant,self.wallet_id])
        self.store.subscribe_accounting(monitor.instance,self.consumer)
        from mercatura.wallet.provider import CoreBlockchainProvider
        self.provider=CoreBlockchainProvider(monitor.exchange.rpc,self.network)

    def advance(self):self.monitor.poll()

    def snapshot(self):
        status=self.provider.status();view=self.store.monitor(self.monitor.instance,self.wallet_id)
        with self.store._read() as db:
            row=db.execute('SELECT revision FROM ex_history_state WHERE instance=? AND alias=?',(self.monitor.instance,self.wallet_id)).fetchone()
            high=db.execute('SELECT coalesce(max(sequence),0) FROM ex_event_positions WHERE instance=?',(self.monitor.instance,)).fetchone()[0]
        return ReceiptSourceSnapshot(bool(status.synchronized and view['status']=='READY' and view['tip']==status.block_hash),status.height,status.block_hash,0 if row is None else row[0],high)

    def events(self,after,proof,limit):return self.store.accounting_events(self.monitor.instance,self.consumer,limit=min(limit,1000))
    def event_proof(self,event):return event['event_id']
    def acknowledge(self,db,event):self.store._acknowledge_event(db,self.monitor.instance,self.consumer,event['event_id'])

    def event_observation(self,event,snapshot):
        data=event['payload']
        if not all(k in data for k in ('txid','vout')):return None
        return self.outpoint(OutPoint(data['txid'],data['vout']),snapshot)

    def outpoint(self,point,snapshot):
        with self.store._read() as db:
            row=db.execute('SELECT d.units,d.coinbase,d.observation,a.script,d.allocation FROM ex_deposits d JOIN ex_allocations a ON a.instance=d.instance AND a.id=d.allocation WHERE d.instance=? AND d.alias=? AND d.genesis=? AND d.txid=? AND d.vout=?',(self.monitor.instance,self.wallet_id,self.network.genesis_hash,point.txid,point.index)).fetchone()
        if row is None:return None
        if row[1] not in (0,1) or type(row[3]) is not str or len(row[3])!=68:raise FinancialSafetyError(8011)
        value=json.loads(row[2]);height=None;block=value.get('block_hash');active=value.get('active_chain');count=value.get('confirmations');status=value.get('status')
        if block is not None and active is True:
            header=self.provider.header(block);height=header.height
            if height>snapshot.height or self.provider.block_hash(height)!=block:raise FinancialSafetyError(8016)
            count=snapshot.height-height+1;status='CONFIRMED'
        if status not in ('CONFIRMED','UNCONFIRMED','CONFLICTED','REPLACED'):status='UNKNOWN'
        return ReceiptObservation(point,Amount(row[0]),bytes.fromhex(row[3]),bool(row[1]),status,height,block,count,active,snapshot.tip,row[4])

    def invoice_page(self,evidence,after,limit,snapshot,expected_script):
        allocation=evidence.get('allocation_id')
        if type(allocation) is not str or evidence.get('wallet')!=self.wallet_id:raise FinancialSafetyError(8011)
        # The qualified normalized-history script index supplies a bounded page;
        # never materialize all deposits for a transaction or wallet.
        with self.store._read() as db:
            address=db.execute('SELECT script FROM ex_allocations WHERE instance=? AND id=? AND alias=?',(self.monitor.instance,allocation,self.wallet_id)).fetchone()
            if address!=(expected_script.hex(),):raise FinancialSafetyError(8011)
            lower=['',-1] if after is None else after
            rows=db.execute('SELECT txid,vout FROM ex_history_outputs WHERE instance=? AND alias=? AND script=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT ?',(self.monitor.instance,self.wallet_id,address[0],*lower,limit)).fetchall()
        result=tuple(([r[0],r[1]],self.outpoint(OutPoint(*r),snapshot)) for r in rows)
        if any(record is None for _,record in result):raise FinancialSafetyError(8011)
        return result
