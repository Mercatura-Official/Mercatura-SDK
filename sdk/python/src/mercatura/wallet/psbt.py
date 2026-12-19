# SPDX-License-Identifier: MIT
"""Durable offline Standard PQ PSBT approval/signing; no blockchain provider required."""
from dataclasses import dataclass
import base64
import hashlib
import json
import uuid
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,FeeSize,authorization_cost,authorization_witness_size,checked_total
from mercatura.crypto import NativeLibrary
from mercatura.transactions.models import TransactionOutput
from mercatura.transactions.psbt import StandardPSBT,PUBLIC_KEY,SIGNATURE,verify_psbt_signatures
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent_store import WalletDatabase,_encode
from .independent import WalletKind
from .encryption import EncryptedWallet
from .signing import owned_standard_key
from .storage import WalletStateStore,_OPERATION_COLUMNS,_json,_decode
from .balance_ledger import refresh_output_bucket
from .keys import operation_id


@dataclass(frozen=True)
class PSBTApproval:
    operation: str
    claim: str
    unsigned_txid: str


def prepare_psbt(unsigned_raw,previous_transactions,*,public_keys=None):
    """Public preparation, usable by a watch-only application without native crypto."""
    tx=decode_transaction(unsigned_raw)
    if type(previous_transactions) is not tuple or len(previous_transactions)!=len(tx.inputs):raise FinancialSafetyError(8004)
    if public_keys is not None and (type(public_keys) is not tuple or len(public_keys)!=len(tx.inputs)):raise ValidationError(4005)
    maps=[]
    for index,raw in enumerate(previous_transactions):
        previous=decode_transaction(raw,maximum_bytes=8388608,maximum_inputs=100000,maximum_outputs=100000)
        values={b'\0':serialize_transaction(previous,witnesses=tuple(() for _ in previous.inputs))}
        if public_keys is not None and public_keys[index] is not None:values[PUBLIC_KEY]=public_keys[index]
        maps.append(tuple(sorted(values.items())))
    result=StandardPSBT(((b'\0',unsigned_raw),),tuple(maps),tuple(() for _ in tx.outputs));result.previous_outputs();return result


class WalletPSBT:
    _psbt_type=StandardPSBT
    def __init__(self,database,*,wallet=None):
        if type(database) is not WalletDatabase or wallet is not None and (type(wallet) is not EncryptedWallet or wallet.database is not database):raise ValidationError(4001)
        if wallet is None and database.identity.kind!=WalletKind.WATCH_ONLY:raise WalletError(6014)
        self.database=database;self.wallet=wallet;self.store=WalletStateStore(database)

    def _approval_extra(self):return {}

    def _verify_approval(self,approval):pass

    def _verify_supplied(self,psbt,native):return verify_psbt_signatures(psbt,native,self.database.identity.network)

    def _finalize(self,psbt,native,limits):return psbt.finalize(native,self.database.identity.network,limits=limits)

    def _owned_inputs(self,spent):
        with self.database._atomic(write=False) as db:
            return tuple(None if (row:=db.execute('SELECT sequence FROM wallet_addresses WHERE script=? AND key_sequence IS NOT NULL',(output.script,)).fetchone()) is None else row[0] for output in spent)

    def _verify_change_key(self,address_sequence,script):
        with owned_standard_key(self.wallet,address_sequence,script):pass

    def _sign_maps(self,psbt,spent,owned):
        maps=[];tx=psbt.unsigned
        for index,(entries,address_sequence) in enumerate(zip(psbt.input_maps,owned)):
            values=dict(entries)
            if address_sequence is not None and SIGNATURE not in values and b'\x08' not in values:
                with owned_standard_key(self.wallet,address_sequence,spent[index].script) as (secret,public):
                    signature=secret.sign(standard_auth_digest(self.wallet._native,self.database.identity.network,tx,spent,index),context=STANDARD_CONTEXT)
                    if not public.verify(standard_auth_digest(self.wallet._native,self.database.identity.network,tx,spent,index),signature,context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
                    if PUBLIC_KEY in values and values[PUBLIC_KEY]!=public.export() or SIGNATURE in values:raise FinancialSafetyError(8006)
                    values[PUBLIC_KEY]=public.export();values[SIGNATURE]=signature
            maps.append(tuple(sorted(values.items())))
        return self._psbt_type(psbt.global_map,tuple(maps),psbt.output_maps)

    def _complete(self,psbt):return all(SIGNATURE in dict(entries) or b'\x08' in dict(entries) for entries in psbt.input_maps)

    def _verify_expected(self,psbt,recipients,change_indexes,limits):
        if type(psbt) is not StandardPSBT or type(recipients) is not tuple or not recipients or len(recipients)>1000 or any(type(item) is not TransactionOutput or item.address.network!=self.database.identity.network for item in recipients) or type(change_indexes) is not tuple or type(limits) is not FeeLimits:raise ValidationError(4001)
        tx=psbt.unsigned;spent=psbt.previous_outputs()
        if len(tx.inputs)>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        if any(type(index) is not int or not 0<=index<len(tx.outputs) for index in change_indexes) or len(set(change_indexes))!=len(change_indexes):raise ValidationError(4005)
        payout=tuple(output for output in tx.outputs if output.index not in change_indexes)
        if [(item.amount,item.script) for item in payout]!=[(item.amount,item.address.script_pub_key) for item in recipients]:raise FinancialSafetyError(8006)
        with self.database._atomic(write=False) as db:
            for index in change_indexes:
                row=db.execute('SELECT a.origin,k.branch FROM wallet_addresses a LEFT JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.script=?',(tx.outputs[index].script,)).fetchone()
                if row is None or self.wallet is not None and row!=('DERIVED',1):raise WalletError(6007)
            if self.wallet is None:
                for output in spent:
                    if db.execute('SELECT 1 FROM wallet_addresses WHERE script=?',(output.script,)).fetchone() is None:raise WalletError(6014)
        metrics=FeeSize(tx.metrics.serialized+2+authorization_witness_size(len(tx.inputs),0,0),tx.metrics.serialized,authorization_cost(len(tx.inputs),0,0));TransactionResources(maximum_bytes=self.database.storage_policy.maximum_transaction_bytes).validate(metrics,metrics.sigop_cost)
        try:fee=Amount(checked_total(item.amount for item in spent).units-checked_total(item.amount for item in tx.outputs).units);limits.validate(fee,metrics.effective)
        except ValueError:raise FinancialSafetyError(8002) from None
        return tx,spent,fee

    def approve(self,operation,psbt,recipients,*,change_indexes=(),limits,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        from .recovery_state import require_issuance
        with self.database._atomic(write=False) as db:require_issuance(db)
        operation_id(operation);tx,spent,fee=self._verify_expected(psbt,recipients,change_indexes,limits)
        if self.wallet is not None:self._verify_supplied(psbt,self.wallet._native)
        original=base64.b64decode(psbt.encode());approval=dict(identity=json.loads(_encode(self.database.identity)),recipients=[dict(address=item.address.text,units=item.amount.units) for item in recipients],change_indexes=list(change_indexes),maximum_fee=limits.maximum_fee.units,maximum_rate=[limits.maximum_rate.numerator,limits.maximum_rate.denominator],fee=fee.units)
        approval.update(self._approval_extra());payload=_json(approval,1048576);original_hash=hashlib.sha256(original).hexdigest();approval_hash=hashlib.sha256(payload).hexdigest();intent=dict(original_hash=original_hash,approval_hash=approval_hash)
        self.store.record_operation(operation,'PSBT',intent);claim=str(uuid.uuid4())
        with self.database._atomic() as db:
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.state!='APPROVED' or op.claim is not None or op.approval!=intent:raise WalletError(6011)
            if db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('EXTERNAL_SIGNING','AMBIGUOUS','SUBMITTING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():raise WalletError(6007)
            db.execute('INSERT INTO wallet_psbt_operations VALUES(?,?,?,?,?,0,0)',(op.sequence,original,payload,original_hash,approval_hash))
            for output in spent:
                if db.execute('SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1',(output.outpoint.txid,output.outpoint.index)).fetchone() or db.execute('SELECT 1 FROM wallet_outputs o JOIN wallet_reservations r ON r.output_sequence=o.sequence WHERE o.txid=? AND o.vout=? AND r.active=1',(output.outpoint.txid,output.outpoint.index)).fetchone():raise WalletError(6007)
                db.execute('INSERT INTO wallet_psbt_reservations(txid,vout,operation_sequence,active) VALUES(?,?,?,1)',(output.outpoint.txid,output.outpoint.index,op.sequence))
                row=db.execute('SELECT sequence FROM wallet_outputs WHERE txid=? AND vout=?',(output.outpoint.txid,output.outpoint.index)).fetchone()
                if row:refresh_output_bucket(db,row[0])
            db.execute("UPDATE wallet_operations SET state='CONSTRUCTED',claim=?,version=version+1 WHERE sequence=?",(claim,op.sequence));db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            self.store._audit(db,'OFFLINE_PSBT_APPROVED',dict(unsigned_txid=tx.txid.value),op.sequence)
        return PSBTApproval(operation,claim,tx.txid.value)

    def _load(self,ticket):
        if type(ticket) is not PSBTApproval:raise ValidationError(4001)
        with self.database._atomic(write=False) as db:
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(ticket.operation,)).fetchone())
            if op is None or op.kind!='PSBT' or op.claim!=ticket.claim:raise WalletError(6011)
            row=db.execute("SELECT CASE WHEN typeof(original)='blob' AND length(original)<=8388608 THEN original ELSE NULL END,CASE WHEN typeof(approval)='blob' AND length(approval)<=1048576 THEN approval ELSE NULL END,original_hash,approval_hash,exported,sign_started FROM wallet_psbt_operations WHERE operation_sequence=?",(op.sequence,)).fetchone()
        if row is None or row[0] is None or row[1] is None or hashlib.sha256(row[0]).hexdigest()!=row[2] or hashlib.sha256(row[1]).hexdigest()!=row[3] or op.approval!=dict(original_hash=row[2],approval_hash=row[3]):raise WalletError(6008)
        psbt=self._psbt_type.parse(row[0]);approval=_decode(row[1],1048576);self._verify_approval(approval)
        if approval['identity']!=json.loads(_encode(self.database.identity)) or psbt.unsigned.txid.value!=ticket.unsigned_txid:raise WalletError(6010)
        limits=FeeLimits(Amount(approval['maximum_fee']),FeeRate(*approval['maximum_rate']))
        recipients=tuple(TransactionOutput(Address.parse(item['address'],self.database.identity.network),Amount(item['units'])) for item in approval['recipients'])
        self._verify_expected(psbt,recipients,tuple(approval['change_indexes']),limits)
        return op,psbt,approval,limits,row[4],row[5]

    def _artifact(self,db,sequence,kind,psbt):
        payload=base64.b64decode(psbt.encode());db.execute('INSERT INTO wallet_psbt_artifacts(operation_sequence,kind,payload,sha256) VALUES(?,?,?,?)',(sequence,kind,payload,hashlib.sha256(payload).hexdigest()))

    def export(self,ticket,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        op,psbt,approval,limits,exported,started=self._load(ticket)
        with self.database._atomic() as db:
            if db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(op.sequence,)).fetchone()!=(op.state,op.version) or op.state!='CONSTRUCTED' or exported or started:raise WalletError(6011)
            db.execute('UPDATE wallet_psbt_operations SET exported=1 WHERE operation_sequence=?',(op.sequence,));db.execute("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?",(op.sequence,));self._artifact(db,op.sequence,'EXPORTED',psbt)
        return psbt

    def sign(self,ticket,*,authorize=False,allow_partial=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        if self.wallet is None:raise WalletError(6014)
        if type(allow_partial) is not bool:raise ValidationError(4001)
        with self.wallet._custody():
            from .recovery_state import require_issuance
            with self.database._atomic(write=False) as db:require_issuance(db)
            op,psbt,approval,limits,exported,started=self._load(ticket)
            if op.state!='CONSTRUCTED' or started or exported:raise WalletError(6011)
            tx=psbt.unsigned;spent=psbt.previous_outputs()
            self._verify_supplied(psbt,self.wallet._native);owned=self._owned_inputs(spent)
            if not any(value is not None for value in owned) or not allow_partial and any(value is None for value in owned):raise WalletError(6014)
            for index in approval['change_indexes']:
                with self.database._atomic(write=False) as db:address_sequence=db.execute('SELECT sequence FROM wallet_addresses WHERE script=?',(tx.outputs[index].script,)).fetchone()[0]
                self._verify_change_key(address_sequence,tx.outputs[index].script)
            with self.database._atomic() as db:
                if db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(op.sequence,)).fetchone()!=('CONSTRUCTED',op.version):raise WalletError(6011)
                db.execute('UPDATE wallet_psbt_operations SET sign_started=1 WHERE operation_sequence=?',(op.sequence,));db.execute("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?",(op.sequence,))
            result=self._sign_maps(psbt,spent,owned);complete=self._complete(result)
            raw=self._finalize(result,self.wallet._native,limits) if complete else None
            if not complete:
                with self.database._atomic() as db:self._artifact(db,op.sequence,'PARTIAL',result)
            if raw is not None:
                held=self.store._persist_signed(op.operation,result.unsigned.txid.value,raw,claim=op.claim,expected_generation=self.wallet._generation,external_psbt=True,require_chain_ready=False,psbt_artifact=base64.b64decode(result.encode()))
                if held:raise FinancialSafetyError(8008)
            return result

    def accept(self,ticket,result,*,native,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        if type(native) is not NativeLibrary or type(result) is not self._psbt_type:raise ValidationError(4001)
        op,original,approval,limits,exported,started=self._load(ticket)
        if op.state!='EXTERNAL_SIGNING' or not (exported or started):raise WalletError(6011)
        result=original.merge(result)  # preserve original unknown/evidence fields
        raw=self._finalize(result,native,limits)
        self.store._persist_signed(op.operation,result.unsigned.txid.value,raw,claim=op.claim,external_psbt=True,psbt_artifact=base64.b64decode(result.encode()))
        return raw

    def result(self,ticket):
        op,*_=self._load(ticket)
        with self.database._atomic(write=False) as db:row=db.execute("SELECT CASE WHEN typeof(payload)='blob' AND length(payload) BETWEEN 5 AND 8388608 THEN payload ELSE NULL END,sha256 FROM wallet_psbt_artifacts WHERE operation_sequence=? ORDER BY sequence DESC LIMIT 1",(op.sequence,)).fetchone()
        if row is None or row[0] is None or hashlib.sha256(row[0]).hexdigest()!=row[1]:raise WalletError(6008)
        return self._psbt_type.parse(row[0])

    def cancel_unsigned(self,ticket,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        op,psbt,approval,limits,exported,started=self._load(ticket)
        with self.database._atomic() as db:
            if op.state!='CONSTRUCTED' or exported or started or db.execute('SELECT state,version FROM wallet_operations WHERE sequence=?',(op.sequence,)).fetchone()!=(op.state,op.version) or db.execute('SELECT 1 FROM wallet_signed_evidence WHERE operation_sequence=?',(op.sequence,)).fetchone():raise WalletError(6011)
            points=tuple(db.execute('SELECT txid,vout FROM wallet_psbt_reservations WHERE operation_sequence=? AND active=1 ORDER BY sequence LIMIT 1001',(op.sequence,)))
            if len(points)>1000:raise WalletError(6008)
            db.execute('UPDATE wallet_psbt_reservations SET active=0 WHERE operation_sequence=?',(op.sequence,));db.execute("UPDATE wallet_operations SET state='CANCELLED',version=version+1 WHERE sequence=?",(op.sequence,))
            for point in points:
                row=db.execute('SELECT sequence FROM wallet_outputs WHERE txid=? AND vout=?',point).fetchone()
                if row:refresh_output_bucket(db,row[0])
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1');self.store._audit(db,'UNEXPORTED_PSBT_CANCELLED',{},op.sequence)
