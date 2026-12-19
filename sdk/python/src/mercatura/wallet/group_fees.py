# SPDX-License-Identifier: MIT
"""Exact grouped funding/change using shared financial checks; no signing authority."""
from dataclasses import dataclass
from fractions import Fraction
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeSize,FeeLimits,checked_total,authorization_witness_size,authorization_cost
from mercatura.crypto import NativeLibrary
from mercatura.network import NetworkParameters
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.mercaweave import GroupMember,UnsignedGroupTransaction,construct_grouped
from mercatura.transactions.independent import TransactionResources,UnsignedStandardTransaction,construct_standard
from mercatura.transactions.wire import decode_transaction
from mercatura.errors import ValidationError,FinancialSafetyError,WalletError,CompatibilityError
from .group_selection import GroupSelectionPlan
from .groups import GroupManager,WalletGroup
from .group_addresses import GroupAddress,GroupAddressManager
from .fees import FundingPreview,DEFAULT_DUST_RATE,_fund_transaction,_limits


@dataclass(frozen=True)
class GroupFundingPreview(FundingPreview):
    selection: GroupSelectionPlan
    prepared: UnsignedGroupTransaction|UnsignedStandardTransaction


@dataclass(frozen=True)
class FeeStrategyQuote:
    metrics: FeeSize
    authorization_bytes: int
    group_count: int
    signature_count: int
    required_fee: Amount
    evidence: str


@dataclass(frozen=True)
class GroupCostComparison:
    standard: FeeStrategyQuote
    grouped: FeeStrategyQuote

    @property
    def saved_bytes(self) -> int:return self.standard.metrics.serialized-self.grouped.metrics.serialized
    @property
    def saved_fee_units(self) -> int:return self.standard.required_fee.units-self.grouped.required_fee.units
    @property
    def byte_savings_percent(self) -> Fraction:return Fraction(100*self.saved_bytes,self.standard.metrics.serialized)
    @property
    def fee_savings_percent(self) -> Fraction|None:
        return None if self.standard.required_fee.units==0 else Fraction(100*self.saved_fee_units,self.standard.required_fee.units)


def _measured(prepared,raw,resources):
    if type(prepared) not in (UnsignedGroupTransaction,UnsignedStandardTransaction) or type(resources) is not TransactionResources:raise ValidationError(4001)
    signed=decode_transaction(raw,maximum_bytes=resources.maximum_bytes,maximum_inputs=resources.maximum_inputs,maximum_outputs=resources.maximum_outputs)
    original=prepared.transaction
    if signed.txid!=original.txid or signed.version!=original.version or signed.locktime!=original.locktime or signed.outputs!=original.outputs or [(item.outpoint,item.sequence,item.script_sig) for item in signed.inputs]!=[(item.outpoint,item.sequence,item.script_sig) for item in original.inputs]:raise FinancialSafetyError(8006)
    memberships={member.input_index:(group,member) for group in getattr(prepared,'groups',()) for member in group.members}
    for index,item in enumerate(signed.inputs):
        if index in memberships:
            group,member=memberships[index]
            if index==group.anchor:
                if len(item.witness)!=3 or len(item.witness[0])!=3309 or item.witness[1:]!=(group.public_key,member.nonce):raise FinancialSafetyError(8006)
            elif item.witness!=(member.nonce,group.anchor.to_bytes(4,'little')):raise FinancialSafetyError(8006)
        elif tuple(map(len,item.witness))!=(3309,1952):raise FinancialSafetyError(8006)
    metrics=FeeSize(signed.metrics.serialized,signed.metrics.stripped,prepared.verification_cost)
    if metrics!=prepared.estimated_signed_metrics:raise FinancialSafetyError(8006)
    resources.validate(metrics,prepared.verification_cost)
    return signed,metrics


def compare_group_costs(prepared: UnsignedGroupTransaction|UnsignedStandardTransaction,rate: FeeRate,*,observed_raw: bytes|None=None,resources: TransactionResources|None=None) -> GroupCostComparison:
    """Same-container counterfactual Standard quote versus actual group layout.

    Measured container shape is not signature verification, mempool acceptance or
    proof of fees paid. required_fee is the exact quoted rate, not encoded fee.
    """
    if type(prepared) not in (UnsignedGroupTransaction,UnsignedStandardTransaction) or type(rate) is not FeeRate:raise ValidationError(4001)
    resources=TransactionResources() if resources is None else resources
    if type(resources) is not TransactionResources:raise ValidationError(4001)
    if observed_raw is None:
        metrics=prepared.estimated_signed_metrics;resources.validate(metrics,prepared.verification_cost);evidence='ESTIMATE'
    else:_,metrics=_measured(prepared,observed_raw,resources);evidence='MEASURED_CONTAINER_NOT_AUTHORIZATION'
    layout=getattr(prepared,'groups',());count=len(prepared.transaction.inputs);members=sum(len(group.members) for group in layout);groups=len(layout)
    standard_auth=authorization_witness_size(count,0,0);standard_cost=authorization_cost(count,0,0)
    standard_metrics=FeeSize(prepared.transaction.metrics.stripped+2+standard_auth,prepared.transaction.metrics.stripped,standard_cost)
    grouped_auth=authorization_witness_size(count-members,groups,members)
    return GroupCostComparison(FeeStrategyQuote(standard_metrics,standard_auth,0,count,rate.fee(standard_metrics.effective),'COUNTERFACTUAL_STANDARD_PQ'),FeeStrategyQuote(metrics,grouped_auth,groups,count-members+groups,rate.fee(metrics.effective),evidence))


def fund_grouped(native: NativeLibrary,network: NetworkParameters,selection: GroupSelectionPlan,recipients: tuple[TransactionOutput,...],*,spent_outputs: tuple[SpentOutput,...],change_address: Address,limits: FeeLimits,dust_rate: FeeRate=DEFAULT_DUST_RATE,change_position: int|None=None,locktime: int=0,allow_fee_remainder: bool=False,resources: TransactionResources|None=None,sequences: tuple[int,...]|None=None) -> GroupFundingPreview:
    if type(selection) is not GroupSelectionPlan or type(spent_outputs) is not tuple or len(spent_outputs)!=len(selection.outputs) or any(type(output) is not SpentOutput or output.outpoint!=row.observation.outpoint or output.amount!=row.observation.amount for row,output in zip(selection.outputs,spent_outputs)):raise FinancialSafetyError(8004)
    resources=selection.resources if resources is None else resources
    if resources!=selection.resources:raise FinancialSafetyError(8006)
    entries={entry.output_sequence:entry for entry in selection.group_inputs}
    if any(type(output.script) is not bytes or len(output.script)!=34 or output.script[:2]!=(b'\x53\x20' if row.sequence in entries else b'\x52\x20') for row,output in zip(selection.outputs,spent_outputs)):raise FinancialSafetyError(8004)
    members=tuple(GroupMember(index,entries[row.sequence].public_key,entries[row.sequence].nonce) for index,row in enumerate(selection.outputs) if row.sequence in entries)
    def construct(profile,inputs,outputs,**options):
        if not members:return construct_standard(profile,inputs,outputs,**options)
        return construct_grouped(native,profile,inputs,outputs,spent_outputs=spent_outputs,members=members,candidate_height=selection.height+1,**options)
    return _fund_transaction(network,selection,recipients,constructor=construct,selection_type=GroupSelectionPlan,preview_type=GroupFundingPreview,change_address=change_address,limits=limits,dust_rate=dust_rate,change_position=change_position,locktime=locktime,allow_fee_remainder=allow_fee_remainder,resources=resources,sequences=sequences)


def verify_grouped_fees(preview: GroupFundingPreview,raw: bytes) -> Amount:
    """Exact approved financial/layout equality; cryptographic verification separate."""
    if type(preview) is not GroupFundingPreview:raise ValidationError(4001)
    signed,metrics=_measured(preview.prepared,raw,preview.resources)
    try:fee=Amount(preview.selection.total.units-checked_total(output.amount for output in signed.outputs).units)
    except ValueError:raise FinancialSafetyError(8006) from None
    if fee!=preview.encoded_fee or fee>preview.selection.maximum_fee:raise FinancialSafetyError(8006)
    _limits(preview.limits,fee,metrics.effective)
    if fee<preview.selection.rate.fee(metrics.effective):raise FinancialSafetyError(8002)
    return fee


class GroupFeePlanner:
    def __init__(self,groups: GroupManager):
        if type(groups) is not GroupManager:raise ValidationError(4001)
        if groups.native is None:raise CompatibilityError(5004)
        self.groups=groups;self.database=groups.database

    def issue_change(self,operation: str,group: WalletGroup,*,authorize: bool=False) -> GroupAddress:
        if self.groups._current(group).purpose!=1:raise WalletError(6007)
        return GroupAddressManager(self.groups).allocate(operation,group,authorize=authorize)

    def preview(self,selection: GroupSelectionPlan,recipients: tuple[TransactionOutput,...],*,spent_outputs: tuple[SpentOutput,...],change: GroupAddress,limits: FeeLimits,**options) -> GroupFundingPreview:
        if type(selection) is not GroupSelectionPlan or type(change) is not GroupAddress or change.wallet_id!=self.database.identity.wallet_id or change.genesis_hash!=self.database.identity.network.genesis_hash or selection.wallet_id!=self.database.identity.wallet_id:raise WalletError(6011)
        group=self.groups.store.lookup(change.group_id)
        if group is None or group.purpose!=1 or group.state!='READY':raise WalletError(6007)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE sequence=?',(change.record.sequence,)).fetchone()
            issued=db.execute('SELECT operation FROM wallet_group_issuance WHERE address_sequence=? AND group_sequence=?',(change.record.sequence,group.sequence)).fetchone()
        if row is None or issued is None or issued!=(change.distribution_operation,):raise WalletError(6011)
        address=GroupAddressManager(self.groups)._record(group,row,issued[0])
        if address!=change:raise WalletError(6011)
        with self.groups.native.public_key(group.public_key) as public:
            if public.mercaweave_commitment(self.database.identity.network.genesis_bytes,change.nonce)!=change.script[2:]:raise WalletError(6008)
        if type(spent_outputs) is not tuple or len(spent_outputs)!=len(selection.outputs):raise FinancialSafetyError(8004)
        with self.database._atomic(write=False) as db:
            for row,output in zip(selection.outputs,spent_outputs):
                actual=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone()
                if type(output) is not SpentOutput or actual!=(output.script,):raise FinancialSafetyError(8004)
        return fund_grouped(self.groups.native,self.database.identity.network,selection,recipients,spent_outputs=spent_outputs,change_address=Address.parse(change.address,self.database.identity.network),limits=limits,**options)
