# SPDX-License-Identifier: MIT
"""Exact Standard PQ funding previews, owned change issuance and signed-fee checks.

No function here authorizes signing, broadcasts, or changes an approved payment.
"""
from dataclasses import dataclass
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits,FeeSize,checked_total
from mercatura.transactions.models import TransactionInput,TransactionOutput,compact
from mercatura.transactions.independent import construct_standard,TransactionResources
from mercatura.transactions.independent import UnsignedStandardTransaction
from mercatura.network import NetworkParameters
from mercatura.transactions.wire import decode_transaction
from mercatura.errors import ValidationError,FinancialSafetyError,WalletError
from .selection import SelectionPlan
from .addresses import AddressManager,WalletAddress
from .encryption import EncryptedWallet

DEFAULT_DUST_RATE=FeeRate(1,1000)  # Pinned Core policy default; not consensus.


def dust_threshold(address,*,dust_rate=DEFAULT_DUST_RATE):
    if type(address) is not Address or type(dust_rate) is not FeeRate:raise ValidationError(4001)
    size=8+len(compact(len(address.script_pub_key)))+len(address.script_pub_key)+148
    try:return Amount(max(2,dust_rate.fee(size).units))
    except ValueError:raise FinancialSafetyError(8002) from None


@dataclass(frozen=True)
class FundingPreview:
    selection: SelectionPlan
    prepared: UnsignedStandardTransaction
    recipients: tuple[TransactionOutput,...]
    change: TransactionOutput|None
    encoded_fee: Amount
    required_fee: Amount
    limits: FeeLimits
    resources: TransactionResources
    allow_fee_remainder: bool


def _limits(limits,fee,size):
    try:limits.validate(fee,size)
    except ValueError:raise FinancialSafetyError(8002) from None


def _fund_transaction(network,selection,recipients,*,constructor,selection_type,preview_type,change_address,limits,dust_rate=DEFAULT_DUST_RATE,change_position=None,locktime=0,allow_fee_remainder=False,resources=None,sequences=None):
    if type(network) is not NetworkParameters or type(selection) is not selection_type or selection.genesis_hash!=network.genesis_hash or type(limits) is not FeeLimits or type(change_address) is not Address or change_address.network!=network or type(allow_fee_remainder) is not bool:raise ValidationError(4001)
    resources=TransactionResources() if resources is None else resources
    if type(resources) is not TransactionResources or type(recipients) is not tuple or not recipients:raise ValidationError(4001)
    if len(recipients)>resources.maximum_outputs:
        from mercatura.errors import ResourceError
        raise ResourceError(9008)
    if any(type(item) is not TransactionOutput for item in recipients):raise ValidationError(4001)
    if change_position is not None and (type(change_position) is not int or not 0<=change_position<=len(recipients)):raise ValidationError(4001)
    if any(item.address.network!=network for item in recipients):raise ValidationError(4001)
    if checked_total(item.amount for item in recipients)!=selection.target:raise FinancialSafetyError(8006)
    if any(item.amount<dust_threshold(item.address,dust_rate=dust_rate) for item in recipients):raise FinancialSafetyError(8006)
    if sequences is not None and (type(sequences) is not tuple or len(sequences)!=len(selection.outputs)):raise ValidationError(4001)
    inputs=tuple(TransactionInput(row.observation.outpoint,sequence=4294967295 if sequences is None else sequences[index]) for index,row in enumerate(selection.outputs))
    plain=constructor(network,inputs,recipients,locktime=locktime,resources=resources)
    try:plain_fee=selection.rate.fee(plain.estimated_signed_metrics.effective)
    except ValueError:raise FinancialSafetyError(8002) from None
    surplus=selection.total.units-selection.target.units
    if surplus<plain_fee.units:raise FinancialSafetyError(8003)
    if surplus==plain_fee.units:
        if plain_fee>selection.maximum_fee:raise FinancialSafetyError(8002)
        _limits(limits,plain_fee,plain.estimated_signed_metrics.effective)
        return preview_type(selection,plain,recipients,None,plain_fee,plain_fee,limits,resources,allow_fee_remainder)
    # A placeholder computes exact output/count framing before choosing change.
    with_change=constructor(network,inputs,recipients,change=TransactionOutput(change_address,Amount(1)),change_position=change_position,locktime=locktime,resources=resources)
    try:change_fee=selection.rate.fee(with_change.estimated_signed_metrics.effective)
    except ValueError:raise FinancialSafetyError(8002) from None
    remaining=surplus-change_fee.units
    if remaining>=dust_threshold(change_address,dust_rate=dust_rate).units:
        change=TransactionOutput(change_address,Amount(remaining));prepared=constructor(network,inputs,recipients,change=change,change_position=change_position,locktime=locktime,resources=resources);fee=change_fee;required=change_fee
    else:
        if surplus>plain_fee.units and not allow_fee_remainder:raise FinancialSafetyError(8002)
        change=None;prepared=plain;fee=Amount(surplus);required=plain_fee
    if fee>selection.maximum_fee:raise FinancialSafetyError(8002)
    _limits(limits,fee,prepared.estimated_signed_metrics.effective)
    return preview_type(selection,prepared,recipients,change,fee,required,limits,resources,allow_fee_remainder)


def fund_standard(network,selection,recipients,*,change_address,limits,dust_rate=DEFAULT_DUST_RATE,change_position=None,locktime=0,allow_fee_remainder=False,resources=None,sequences=None):
    return _fund_transaction(network,selection,recipients,constructor=construct_standard,selection_type=SelectionPlan,preview_type=FundingPreview,change_address=change_address,limits=limits,dust_rate=dust_rate,change_position=change_position,locktime=locktime,allow_fee_remainder=allow_fee_remainder,resources=resources,sequences=sequences)


def verify_signed_fees(preview,raw):
    """Verify container/financial equality only; cryptographic checks are separate."""
    if type(preview) is not FundingPreview:raise ValidationError(4001)
    original=preview.prepared.transaction
    signed=decode_transaction(raw,maximum_bytes=preview.resources.maximum_bytes,maximum_inputs=preview.resources.maximum_inputs,maximum_outputs=preview.resources.maximum_outputs)
    if signed.txid!=original.txid or signed.version!=original.version or signed.locktime!=original.locktime or [(item.outpoint,item.sequence,item.script_sig) for item in signed.inputs]!=[(item.outpoint,item.sequence,item.script_sig) for item in original.inputs] or signed.outputs!=original.outputs:raise FinancialSafetyError(8006)
    if any(tuple(map(len,item.witness))!=(3309,1952) for item in signed.inputs):raise FinancialSafetyError(8006)
    metrics=FeeSize(signed.metrics.serialized,signed.metrics.stripped,preview.prepared.verification_cost)
    preview.resources.validate(metrics,preview.prepared.verification_cost)
    try:fee=Amount(preview.selection.total.units-checked_total(item.amount for item in signed.outputs).units)
    except ValueError:raise FinancialSafetyError(8006) from None
    if metrics.serialized!=preview.prepared.estimated_signed_metrics.serialized or fee!=preview.encoded_fee or fee>preview.selection.maximum_fee:raise FinancialSafetyError(8006)
    _limits(preview.limits,fee,metrics.effective)
    if fee<preview.selection.rate.fee(metrics.effective):raise FinancialSafetyError(8002)
    return fee


class WalletFeePlanner:
    def __init__(self,wallet):
        if type(wallet) is not EncryptedWallet:raise ValidationError(4001)
        self.wallet=wallet;self.database=wallet.database

    def issue_change(self,operation,*,account=0,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        return AddressManager(self.database,wallet=self.wallet).allocate(operation,account=account,branch=1)

    def preview(self,selection,recipients,*,change,limits,**options):
        if type(change) is not WalletAddress or type(selection) is not SelectionPlan:raise ValidationError(4001)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE sequence=?',(change.sequence,)).fetchone()
            if row is None or WalletAddress(*row)!=change:raise WalletError(6011)
            key=db.execute('SELECT branch,origin,state FROM wallet_keys WHERE sequence=?',(change.key_sequence,)).fetchone()
            if key!=(1,'DERIVED','READY'):raise WalletError(6007)
        if selection.wallet_id!=self.wallet.identity.wallet_id:raise WalletError(6011)
        return fund_standard(self.wallet.identity.network,selection,recipients,change_address=Address.parse(change.address,self.wallet.identity.network),limits=limits,**options)
