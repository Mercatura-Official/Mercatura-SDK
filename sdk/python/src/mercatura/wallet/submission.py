# SPDX-License-Identifier: MIT
"""Explicit Core broadcast of retained independent signatures; never recreate/retry."""
from dataclasses import dataclass
import hashlib
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CoreRPCError
from mercatura.transactions import TransactionClient
from mercatura.transactions.journal import SubmissionJournal
from mercatura.transactions.psbt import StandardPSBT
from mercatura.transactions.group_psbt import GroupPSBT
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.blockchain.utxo import UTXOState
from .provider import CoreBlockchainProvider,Availability
from .independent_store import WalletDatabase,_encode
from .storage import WalletStateStore,_decode,_OPERATION_COLUMNS
from .signing_store import WalletSigningStore
from .sync import WalletSynchronizer


@dataclass(frozen=True)
class SubmissionStatus:
    operation: str
    txid: str
    state: str
    confirmations: int|None
    observed_tip: str


def _retained_witness_layout(transaction,scripts):
    """Public structural check; original local signatures and fresh Core policy
    validation remain separate. No native-library loading or private custody.
    """
    if len(scripts)!=len(transaction.inputs):raise WalletError(6008)
    anchors={};keys=set()
    for index,(item,script) in enumerate(zip(transaction.inputs,scripts)):
        if type(script) is not bytes or len(script)!=34 or item.script_sig:raise WalletError(6008)
        sizes=tuple(map(len,item.witness))
        if script[:2]==b'\x52\x20':
            if sizes!=(3309,1952):raise WalletError(6008)
        elif script[:2]==b'\x53\x20':
            if sizes==(3309,1952,32):
                key=item.witness[1]
                if key in keys:raise WalletError(6008)
                keys.add(key);anchors[index]=key
            elif sizes==(32,4):
                reference=int.from_bytes(item.witness[1],'little')
                if reference>=index or reference not in anchors:raise WalletError(6008)
            else:raise WalletError(6008)
        else:raise WalletError(6008)


class WalletSubmitter:
    """Core-backed public-only channel. Does not unlock a wallet or load native keys."""
    def __init__(self,database,provider,journal):
        if type(database) is not WalletDatabase or type(provider) is not CoreBlockchainProvider or type(journal) is not SubmissionJournal or provider.network!=database.identity.network:raise ValidationError(4001)
        self.database=database;self.provider=provider;self.rpc=provider._rpc;self.journal=journal;self.store=WalletStateStore(database);self.client=TransactionClient(self.rpc,journal)

    def _original(self,operation,claim):
        op=self.store.operation(operation);held=self.store.signed_evidence(operation)
        if op is None or claim is None or op.claim!=claim or held is None:raise WalletError(6011)
        signed=decode_transaction(held[1],maximum_bytes=self.database.storage_policy.maximum_transaction_bytes)
        if signed.txid.value!=held[0]:raise WalletError(6008)
        if op.kind=='PAYMENT':
            approved=WalletSigningStore(self.database).construction(operation,claim=claim);original=approved.raw
            limits=FeeLimits(Amount(approved.request['limits']['fee']),FeeRate(*approved.request['limits']['rate']))
            selected=approved.request['selected']
            try:
                if len(selected)!=len(signed.inputs) or any((row['txid'],row['vout'])!=(item.outpoint.txid,item.outpoint.index) for row,item in zip(selected,signed.inputs)):raise WalletError(6008)
                scripts=tuple(bytes.fromhex(row['script']) for row in selected)
            except (KeyError,TypeError,ValueError):raise WalletError(6008) from None
        else:
            with self.database._atomic(write=False) as db:
                row=db.execute("SELECT CASE WHEN typeof(original)='blob' AND length(original)<=8388608 THEN original END,CASE WHEN typeof(approval)='blob' AND length(approval)<=1048576 THEN approval END,original_hash,approval_hash FROM wallet_psbt_operations WHERE operation_sequence=?",(op.sequence,)).fetchone()
            if row is None or row[0] is None or row[1] is None or hashlib.sha256(row[0]).hexdigest()!=row[2] or hashlib.sha256(row[1]).hexdigest()!=row[3] or op.approval!=dict(original_hash=row[2],approval_hash=row[3]):raise WalletError(6008)
            import json
            approval=_decode(row[1],1048576)
            if approval['identity']!=json.loads(_encode(self.database.identity)):raise WalletError(6010)
            authorization=approval.get('authorization')
            if authorization not in (None,'MercaWeave'):raise WalletError(6008)
            psbt=(GroupPSBT if authorization=='MercaWeave' else StandardPSBT).parse(row[0])
            original=bytes.fromhex(psbt.unsigned.raw);limits=FeeLimits(Amount(approval['maximum_fee']),FeeRate(*approval['maximum_rate']))
            scripts=tuple(output.script for output in psbt.previous_outputs())
        if serialize_transaction(signed,witnesses=tuple(() for _ in signed.inputs))!=original:raise FinancialSafetyError(8006)
        _retained_witness_layout(signed,scripts)
        return op,signed,held[1],held[2],limits

    def _journal_id(self,operation):
        return 'mca6:'+hashlib.sha256((_encode(self.database.identity)+'\0'+operation).encode('ascii')).hexdigest()

    def _evidence(self,operation,transaction,raw):
        return dict(scope=dict(wallet_id=self.database.identity.wallet_id,identity_sha256=hashlib.sha256(_encode(self.database.identity).encode('ascii')).hexdigest()),operation=operation,raw=raw.hex(),txid=transaction.txid.value,wtxid=transaction.wtxid.value)

    def _transition(self,op,state,kind,data):
        with self.database._atomic() as db:
            if db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(op.sequence,)).fetchone()!=(op.state,op.version):raise WalletError(6011)
            db.execute('UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?',(state,op.sequence));self.store._audit(db,kind,data,op.sequence)

    def broadcast(self,operation,*,claim,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        op,transaction,raw,digest,limits=self._original(operation,claim)
        if op.state!='SIGNED':raise WalletError(6011)
        status=self.provider.status();balance=WalletSynchronizer(self.database,self.provider).balances()
        if not status.synchronized or not balance.complete_at_anchor or balance.block_hash!=status.block_hash:raise WalletError(6007)
        # Fresh Core unspent evidence and policy validation are distinct from signing.
        for item in transaction.inputs:
            evidence=self.provider.unspent(item.outpoint)
            if evidence.state!=UTXOState.UNSPENT or evidence.coinbase and (evidence.confirmations is None or evidence.confirmations<101):raise WalletError(6007)
        accepted=self.client.test_acceptance(raw.hex(),limits=limits)
        if accepted.get('allowed') is not True:raise FinancialSafetyError(8013)
        if self.provider.status()!=status:raise WalletError(6007)
        journal_id=self._journal_id(operation)
        with self.database._atomic() as db:
            if db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(op.sequence,)).fetchone()!=('SIGNED',op.version):raise WalletError(6011)
            if db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE sequence!=? AND state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')",(op.sequence,)).fetchone():raise WalletError(6007)
            if db.execute('SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1').fetchone()!=('READY',status.height,status.block_hash):raise WalletError(6007)
            db.execute('INSERT INTO wallet_submissions VALUES(?,?,?,?)',(op.sequence,journal_id,digest,status.block_hash))
            db.execute("UPDATE wallet_operations SET state='SUBMITTING',version=version+1 WHERE sequence=?",(op.sequence,));self.store._audit(db,'SUBMISSION_INTENT',dict(txid=transaction.txid.value,journal_id=journal_id),op.sequence)
        # SDK DB, journal and Core are separate durable boundaries. Any interruption holds.
        try:
            self.journal.prepare(journal_id,'broadcast',self._evidence(operation,transaction,raw))
            current=self.store.operation(operation)
            if current.state!='SUBMITTING' or current.version!=op.version+1 or self.provider.status()!=status:raise WalletError(6007)
            value=self.rpc._controlled_call('sendrawtransaction',[raw.hex()])
            if value!=transaction.txid.value:raise FinancialSafetyError(8008)
            self.journal.record(journal_id,'COMPLETED')
            self._transition(current,'SUBMITTED','SUBMISSION_RESPONSE',dict(txid=value))
        except Exception:
            # This includes rejected/invalid responses and local post-send storage errors.
            # No inference of non-execution, even if the journal was not prepared.
            try:
                saved=self.journal.evidence(journal_id)
                if saved is not None and saved['state']=='PREPARED':self.journal.record(journal_id,'AMBIGUOUS')
            except Exception:pass
            try:
                current=self.store.operation(operation)
                if current.state=='SUBMITTING':self._transition(current,'AMBIGUOUS','SUBMISSION_UNCERTAIN',dict(txid=transaction.txid.value))
            except Exception:pass
            raise FinancialSafetyError(8008) from None
        return SubmissionStatus(operation,transaction.txid.value,'SUBMITTED',0,status.block_hash)

    def reconcile(self,operation,*,claim):
        op,transaction,raw,digest,limits=self._original(operation,claim)
        if op.state not in ('SUBMITTING','AMBIGUOUS','SUBMITTED','CONFIRMED','CONFLICTED','RECONCILIATION'):raise WalletError(6011)
        self._transition(op,'RECONCILIATION','RECONCILIATION_STARTED',dict(txid=transaction.txid.value))
        op=self.store.operation(operation);status=self.provider.status()
        journal_id=self._journal_id(operation)
        with self.database._atomic(write=False) as db:intent=db.execute('SELECT journal_id,raw_hash FROM wallet_submissions WHERE operation_sequence=?',(op.sequence,)).fetchone()
        if intent!=(journal_id,digest):raise WalletError(6008)
        saved=self.journal.evidence(journal_id)
        if saved is not None and (saved['kind']!='broadcast' or saved['evidence']!=self._evidence(operation,transaction,raw)):raise WalletError(6008)
        found=self.provider.transaction(transaction.txid.value);state='UNKNOWN';confirmations=None
        if found.availability==Availability.PRESENT and found.transaction is not None:
            observed=decode_transaction(bytes.fromhex(found.transaction.raw),maximum_bytes=self.database.storage_policy.maximum_transaction_bytes)
            if observed.txid!=transaction.txid or observed.wtxid!=transaction.wtxid or bytes.fromhex(observed.raw)!=raw:raise FinancialSafetyError(8008)
            block=found.transaction.additional_fields.get('blockhash')
            if block is not None:
                header=self.provider.header(block)
                if header.confirmations>0 and self.provider.block_hash(header.height)==block:
                    state='CONFIRMED';confirmations=status.height-header.height+1
            else:
                pool=self.provider.mempool_snapshot()
                if pool.tip_hash!=status.block_hash:raise WalletError(6007)
                if transaction.txid.value in pool.transaction_ids:state='SUBMITTED';confirmations=0
        if state=='UNKNOWN':
            # Indexed wallet observations identify candidate spenders. Recheck actual
            # public Core presence; a stale local spend never establishes conflict.
            with self.database._atomic(write=False) as db:
                spenders=set()
                for item in transaction.inputs:
                    row=db.execute("SELECT spending_txid FROM wallet_outputs WHERE txid=? AND vout=? AND state='SPENT'",(item.outpoint.txid,item.outpoint.index)).fetchone()
                    if row and row[0] and row[0]!=transaction.txid.value:spenders.add(row[0])
            points={(i.outpoint.txid,i.outpoint.index) for i in transaction.inputs}
            for spender in sorted(spenders):
                other=self.provider.transaction(spender)
                if other.availability!=Availability.PRESENT or other.transaction is None:continue
                decoded=decode_transaction(bytes.fromhex(other.transaction.raw))
                if decoded.txid.value!=spender or not any((i.outpoint.txid,i.outpoint.index) in points for i in decoded.inputs):raise WalletError(6008)
                block=other.transaction.additional_fields.get('blockhash');active=False
                if block is not None:
                    header=self.provider.header(block);active=header.confirmations>0 and self.provider.block_hash(header.height)==block
                else:
                    pool=self.provider.mempool_snapshot()
                    if pool.tip_hash!=status.block_hash:raise WalletError(6007)
                    active=spender in pool.transaction_ids
                if active:state='CONFLICTED';break
        if self.provider.status()!=status:raise WalletError(6007)
        # Uncertain/reorganized/conflicting operations stay globally suspended. Claims
        # and signed bytes remain permanent, including after positive confirmation.
        target=state if state!='UNKNOWN' else 'RECONCILIATION'
        if state in ('SUBMITTED','CONFIRMED') and saved is not None:self.journal.reconcile_broadcast(journal_id)
        self._transition(op,target,'ORIGINAL_RECONCILED',dict(txid=transaction.txid.value,result=state,confirmations=confirmations,tip=status.block_hash))
        return SubmissionStatus(operation,transaction.txid.value,state,confirmations,status.block_hash)
