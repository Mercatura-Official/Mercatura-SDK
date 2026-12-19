# SPDX-License-Identifier: MIT
"""Independent Standard PQ signing with immutable approval and durable evidence.

Core provides public data only. No private key/seed is exported to the provider.
Broadcasting and Core policy validation are separate operations.
"""
from contextlib import contextmanager,ExitStack
from dataclasses import dataclass,field
import json
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address,ScriptPubKey
from mercatura.blockchain.utxo import OutPoint,UTXOState
from mercatura.transactions.models import SpentOutput,TransactionOutput
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent_store import _encode
from .encryption import EncryptedWallet
from .keys import PublicKeyRecord,operation_id
from .storage import WalletStateStore,StoredOutput,OutputObservation
from .selection import WalletCoinSelector,SelectionPlan
from .fees import FundingPreview,fund_standard,verify_signed_fees,DEFAULT_DUST_RATE
from .signing_store import WalletSigningStore,approval_envelope
from .provider import Availability
from .sync import WalletSynchronizer


@dataclass(frozen=True)
class SignedPayment:
    operation: str
    txid: str
    wtxid: str
    encoded_fee: Amount
    state: str
    raw: bytes=field(repr=False)


@contextmanager
def owned_standard_key(wallet,address_sequence,script):
    with wallet.database._atomic(write=False) as db:
        row=db.execute("SELECT k.sequence,k.record_id,k.operation,k.origin,k.account,k.branch,k.child_index,k.state,CASE WHEN typeof(k.public_key)='blob' AND length(k.public_key)=1952 THEN k.public_key ELSE NULL END,k.commitment,a.script,a.origin FROM wallet_addresses a JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.sequence=?",(address_sequence,)).fetchone()
    if row is None or row[10]!=script or row[11]!=row[3]:raise WalletError(6014)
    record=PublicKeyRecord(*row[:10])
    if record.state!='READY':raise WalletError(6007)
    with ExitStack() as stack:
        if record.origin=='DERIVED':
            master=stack.enter_context(wallet.session._private_material())
            secret,public=master.derive_standard(wallet.identity.network.genesis_bytes,record.account,record.branch,record.index,require_lock=wallet._require_lock)
        else:
            child=stack.enter_context(wallet.imported_seed(record));secret,public=child.keypair(require_lock=wallet._require_lock)
        stack.enter_context(secret);stack.enter_context(public)
        if public.export()!=record.public_key or b'\x52\x20'+public.standard_commitment()!=script:raise WalletError(6008)
        yield secret,public


class StandardWalletSigner:
    _verify_fees=staticmethod(verify_signed_fees)
    def __init__(self,wallet,provider,*,dust_rate=DEFAULT_DUST_RATE):
        if type(wallet) is not EncryptedWallet or provider.network!=wallet.identity.network or type(dust_rate) is not FeeRate:raise ValidationError(4001)
        self.wallet=wallet;self.database=wallet.database;self.provider=provider;self.dust_rate=dust_rate
        self.store=WalletStateStore(self.database);self.signing=WalletSigningStore(self.database);self.selector=WalletCoinSelector(self.database,provider)

    def _owned_key(self,address_sequence,script):
        return owned_standard_key(self.wallet,address_sequence,script)

    def _selection_from_saved(self,saved,outputs):
        return SelectionPlan(saved['wallet_id'],saved['genesis_hash'],tuple(outputs),Amount(saved['target']),Amount(saved['estimated_fee']),saved['estimated_signed_size'],saved['base_size'],FeeRate(*saved['rate']),Amount(saved['maximum_fee']),saved['height'],saved['block_hash'],saved['revision'],saved['strategy'])

    def _fund_preview(self,selection,recipients,**options):
        return fund_standard(self.wallet.identity.network,selection,recipients,**options)

    def _validate_preview(self,preview,*,verify_ownership=True):
        if type(preview) is not FundingPreview or preview.selection.wallet_id!=self.wallet.identity.wallet_id or preview.prepared.network!=self.wallet.identity.network:raise ValidationError(4001)
        raw=bytes.fromhex(preview.prepared.transaction.raw);decoded=decode_transaction(raw,maximum_bytes=preview.resources.maximum_bytes)
        if decoded!=preview.prepared.transaction:raise FinancialSafetyError(8006)
        change_record=None
        if preview.change is not None:
            with self.database._atomic(write=False) as db:
                row=db.execute('SELECT a.sequence,a.record_id,k.branch,k.origin FROM wallet_addresses a JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.script=?',(preview.change.address.script_pub_key,)).fetchone()
            if row is None or row[2:]!=(1,'DERIVED'):raise WalletError(6007)
            if verify_ownership:
                with self._owned_key(row[0],preview.change.address.script_pub_key):pass
            change_address=preview.change.address;change_record=row[1]
        else:
            with self.database._atomic(write=False) as db:row=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(preview.selection.outputs[0].observation.address_sequence,)).fetchone()
            if row is None:raise WalletError(6008)
            change_address=ScriptPubKey(row[0]).address(self.wallet.identity.network)
        rebuilt=fund_standard(self.wallet.identity.network,preview.selection,preview.recipients,change_address=change_address,limits=preview.limits,dust_rate=self.dust_rate,change_position=preview.prepared.change_index,locktime=decoded.locktime,allow_fee_remainder=preview.allow_fee_remainder,resources=preview.resources,sequences=tuple(item.sequence for item in decoded.inputs))
        if rebuilt.prepared.transaction!=decoded or rebuilt.prepared.recipient_indexes!=preview.prepared.recipient_indexes or rebuilt.encoded_fee!=preview.encoded_fee or rebuilt.required_fee!=preview.required_fee or rebuilt.prepared.change_index!=preview.prepared.change_index:raise FinancialSafetyError(8006)
        return rebuilt,change_record

    def _request(self,preview,change_record):
        selected=[]
        with self.database._atomic(write=False) as db:
            for row in preview.selection.outputs:
                old=row.observation;script=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(old.address_sequence,)).fetchone()
                if script is None:raise WalletError(6008)
                selected.append(dict(sequence=row.sequence,version=row.version,txid=old.outpoint.txid,vout=old.outpoint.index,units=old.amount.units,address_sequence=old.address_sequence,state=old.state,height=old.height,block_hash=old.block_hash,coinbase=old.coinbase,spending_txid=old.spending_txid,script=script[0].hex()))
        return dict(format=1,identity=json.loads(_encode(self.wallet.identity)),selection=preview.selection.approval(),selected=selected,
                    recipients=[dict(address=item.address.text,units=item.amount.units) for item in preview.recipients],
                    change=None if preview.change is None else dict(address=preview.change.address.text,units=preview.change.amount.units,index=preview.prepared.change_index,record_id=change_record),
                    fee=preview.encoded_fee.units,rate=[preview.selection.rate.numerator,preview.selection.rate.denominator],
                    limits=dict(fee=preview.limits.maximum_fee.units,rate=[preview.limits.maximum_rate.numerator,preview.limits.maximum_rate.denominator]),
                    resources=dict(maximum_bytes=preview.resources.maximum_bytes,maximum_weight=preview.resources.maximum_weight,maximum_verification_cost=preview.resources.maximum_verification_cost,maximum_inputs=preview.resources.maximum_inputs,maximum_outputs=preview.resources.maximum_outputs),
                    allow_fee_remainder=preview.allow_fee_remainder,locktime=preview.prepared.transaction.locktime,sequences=[item.sequence for item in preview.prepared.transaction.inputs])

    def approve(self,operation,preview,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation)
        with self.wallet._custody():
            validated,change_record=self._validate_preview(preview);raw=bytes.fromhex(validated.prepared.transaction.raw);request=self._request(validated,change_record);envelope=approval_envelope(self.database,raw,request)
            self.store.record_operation(operation,'PAYMENT',dict(intent=envelope,selection=validated.selection.approval()))
            self.signing.retain_request(operation,raw,request,generation=self.wallet._generation)
            ticket=self.selector.reserve(operation,validated.selection,wallet=self.wallet,intent=envelope,authorize=True)
            self.signing.complete_reservation(operation,claim=ticket.claim,generation=self.wallet._generation)
            return self.selector.reservation(operation,claim=ticket.claim)

    def _preview_from_request(self,construction,*,verify_ownership=True):
        request=construction.request
        if request.get('format')!=1 or request.get('identity')!=json.loads(_encode(self.wallet.identity)):raise WalletError(6010)
        try:
            saved=request['selection'];outputs=[]
            for item in request['selected']:
                observation=OutputObservation(OutPoint(item['txid'],item['vout']),Amount(item['units']),item['address_sequence'],item['state'],item['height'],item['block_hash'],item['coinbase'],item['spending_txid'])
                outputs.append(StoredOutput(item['sequence'],observation,item['version']))
            selection=self._selection_from_saved(saved,outputs)
            if selection.approval()!=saved:raise WalletError(6008)
            recipients=tuple(TransactionOutput(Address.parse(item['address'],self.wallet.identity.network),Amount(item['units'])) for item in request['recipients'])
            change=request['change'];change_address=Address.parse(change['address'],self.wallet.identity.network) if change is not None else ScriptPubKey(bytes.fromhex(request['selected'][0]['script'])).address(self.wallet.identity.network)
            limits=FeeLimits(Amount(request['limits']['fee']),FeeRate(*request['limits']['rate']))
            preview=self._fund_preview(selection,recipients,change_address=change_address,limits=limits,dust_rate=self.dust_rate,change_position=None if change is None else change['index'],locktime=request['locktime'],allow_fee_remainder=request['allow_fee_remainder'],resources=TransactionResources(**request['resources']),sequences=tuple(request['sequences']))
            if bytes.fromhex(preview.prepared.transaction.raw)!=construction.raw or preview.encoded_fee.units!=request['fee']:raise WalletError(6008)
            return self._validate_preview(preview,verify_ownership=verify_ownership)[0]
        except (KeyError,TypeError,ValueError,IndexError):raise WalletError(6008) from None

    def _trusted_context(self,construction,preview):
        if not WalletSynchronizer(self.database,self.provider).balances().complete_at_anchor:raise WalletError(6007)
        status=self.provider.status();spent=[];current=[]
        op=self.store.operation(construction.operation)
        if op is None or op.state!='CONSTRUCTED' or op.claim!=construction.claim:raise WalletError(6011)
        for saved in construction.request['selected']:
            point=OutPoint(saved['txid'],saved['vout']);row=self.store.output(point)
            if row is None or row.observation.state!='CONFIRMED' or row.observation.amount.units!=saved['units'] or row.observation.address_sequence!=saved['address_sequence']:raise WalletError(6007)
            with self.database._atomic(write=False) as db:
                reservation=db.execute('SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND operation_sequence=? AND active=1',(row.sequence,op.sequence)).fetchone()
                script=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone()
            if reservation is None or script!=(bytes.fromhex(saved['script']),):raise WalletError(6007)
            observed=self.provider.unspent(point);previous=self.provider.previous_output(point,block_hash=row.observation.block_hash)
            if observed.state!=UTXOState.UNSPENT or observed.best_block_hash!=status.block_hash or observed.amount!=row.observation.amount or observed.script_pub_key is None or observed.script_pub_key.raw!=script[0] or observed.coinbase!=row.observation.coinbase or type(observed.confirmations) is not int or observed.confirmations<(101 if observed.coinbase else 1) or status.height-observed.confirmations+1!=row.observation.height:raise WalletError(6007)
            if previous.availability!=Availability.PRESENT or previous.output is None or previous.transaction is None or previous.transaction.txid.value!=point.txid or not 0<=point.index<len(previous.transaction.outputs) or previous.output!=previous.transaction.outputs[point.index] or previous.output.amount!=observed.amount or previous.output.script!=script[0]:raise FinancialSafetyError(8004)
            try:past=decode_transaction(bytes.fromhex(previous.transaction.raw),maximum_bytes=8388608,maximum_inputs=100000,maximum_outputs=100000)
            except (ValueError,TypeError):raise FinancialSafetyError(8004) from None
            if past.txid.value!=point.txid or not 0<=point.index<len(past.outputs) or past.outputs[point.index]!=previous.output or past.inputs[0].coinbase!=observed.coinbase:raise FinancialSafetyError(8004)
            spent.append(SpentOutput(point,observed.amount,script[0],status.block_hash));current.append(row)
        if self.provider.status().block_hash!=status.block_hash:raise FinancialSafetyError(8016)
        return tuple(spent),tuple(current)

    def _signing_context(self):
        self.wallet._native.validate_protocol_context(4,STANDARD_CONTEXT)

    def _sign_witnesses(self,preview,spent,current):
        witnesses=[]
        for index,row in enumerate(current):
            digest=standard_auth_digest(self.wallet._native,self.wallet.identity.network,preview.prepared.transaction,spent,index)
            with self._owned_key(row.observation.address_sequence,spent[index].script) as (secret,public):
                signature=secret.sign(digest,context=STANDARD_CONTEXT)
                if not public.verify(digest,signature,context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
                witnesses.append((signature,public.export()))
        return tuple(witnesses)

    def sign(self,operation,*,claim,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        with self.wallet._custody():
            construction=self.signing.construction(operation,claim=claim)
            if construction.state!='CONSTRUCTED':raise WalletError(6011)
            preview=self._preview_from_request(construction);spent,current=self._trusted_context(construction,preview)
            self._signing_context()
            owner=self.signing.begin_signing(construction,generation=self.wallet._generation)
            witnesses=self._sign_witnesses(preview,spent,current)
            raw=serialize_transaction(preview.prepared.transaction,witnesses=tuple(witnesses),maximum_bytes=preview.resources.maximum_bytes)
            self._verify_fees(preview,raw);signed=decode_transaction(raw,maximum_bytes=preview.resources.maximum_bytes)
            held=self.store._persist_signed(operation,signed.txid.value,raw,claim=claim,signing_owner=owner,expected_generation=self.wallet._generation,expected_outputs=tuple((row.sequence,row.version) for row in current))
            if held:raise FinancialSafetyError(8008)
            return SignedPayment(operation,signed.txid.value,signed.wtxid.value,preview.encoded_fee,'SIGNED',raw)

    def evidence(self,operation,*,claim):
        construction=self.signing.construction(operation,claim=claim);evidence=self.store.signed_evidence(operation)
        if evidence is None:raise WalletError(6008)
        preview=self._preview_from_request(construction,verify_ownership=False);self._verify_fees(preview,evidence[1]);signed=decode_transaction(evidence[1],maximum_bytes=preview.resources.maximum_bytes)
        if signed.txid.value!=evidence[0]:raise WalletError(6008)
        return SignedPayment(operation,signed.txid.value,signed.wtxid.value,preview.encoded_fee,construction.state,evidence[1])
