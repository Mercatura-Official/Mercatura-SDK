# SPDX-License-Identifier: MIT
"""Bounded consolidation previews over the existing selection/funding engine.

No alternate reservation, signing, broadcasting or automated sweeping path.
"""
from dataclasses import dataclass,field,replace
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionOutput,SpentOutput,compact
from mercatura.transactions.independent import TransactionResources
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .groups import GroupManager
from .group_selection import GroupCoinSelector,GroupSelectionPolicy
from .group_fees import GroupFundingPreview,GroupCostComparison,fund_grouped,compare_group_costs
from .fees import DEFAULT_DUST_RATE
from .provider import Availability


@dataclass(frozen=True)
class GroupConsolidationPolicy:
    minimum_inputs: int=2
    minimum_input_total: Amount=Amount(1)
    minimum_output: Amount=Amount(1)
    allow_external_destinations: bool=False

    def __post_init__(self):
        if type(self.minimum_inputs) is not int or not 2<=self.minimum_inputs<=1000 or type(self.minimum_input_total) is not Amount or type(self.minimum_output) is not Amount or self.minimum_output.units<=0 or type(self.allow_external_destinations) is not bool:raise ValidationError(4001)


@dataclass(frozen=True)
class GroupConsolidationPreview:
    funding: GroupFundingPreview
    comparison: GroupCostComparison
    owned_destination: bool
    financial_authorization: bool=field(default=False,init=False)
    reservation_created: bool=field(default=False,init=False)


class GroupConsolidationPlanner:
    def __init__(self,groups: GroupManager,provider,*,policy: GroupConsolidationPolicy|None=None,selection_policy: GroupSelectionPolicy|None=None,resources: TransactionResources|None=None):
        if type(groups) is not GroupManager or provider.network!=groups.database.identity.network:raise ValidationError(4001)
        self.policy=GroupConsolidationPolicy() if policy is None else policy
        self.selection_policy=GroupSelectionPolicy(strategy='consolidation') if selection_policy is None else selection_policy
        self.resources=TransactionResources() if resources is None else resources
        if type(self.policy) is not GroupConsolidationPolicy or type(self.selection_policy) is not GroupSelectionPolicy or self.selection_policy.strategy not in ('consolidation','manual') or self.selection_policy.maximum_inputs<self.policy.minimum_inputs or type(self.resources) is not TransactionResources:raise ValidationError(4001)
        self.groups=groups;self.database=groups.database;self.provider=provider
        self.selector=GroupCoinSelector(groups,provider,policy=self.selection_policy,resources=self.resources)

    def preview(self,destination: Address,*,rate: FeeRate,limits: FeeLimits,explicit_inputs: tuple[OutPoint,...]|None=None) -> GroupConsolidationPreview:
        """Quote a single exact output; default destination must be owned/issued.

        A bounded candidate sample is not the wallet's lifetime inventory. Manual
        input selection is preserved exactly, including order, or rejected.
        """
        if type(destination) is not Address or destination.network!=self.database.identity.network or type(rate) is not FeeRate or type(limits) is not FeeLimits:raise ValidationError(4001)
        if rate>limits.maximum_rate:raise FinancialSafetyError(8007)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT sequence FROM wallet_addresses WHERE script=?',(destination.script_pub_key,)).fetchone()
            owned=row is not None
            if owned and destination.witness_version==3:owned=db.execute('SELECT 1 FROM wallet_group_issuance WHERE address_sequence=?',(row[0],)).fetchone() is not None
        if not owned and not self.policy.allow_external_destinations:raise WalletError(6007)
        base=4+1+1+8+len(compact(len(destination.script_pub_key)))+len(destination.script_pub_key)+4
        selection=self.selector.plan(Amount(1),fee_rate=rate,base_size=base,maximum_fee=limits.maximum_fee,explicit_inputs=explicit_inputs)
        if len(selection.outputs)<self.policy.minimum_inputs or selection.total<self.policy.minimum_input_total:raise FinancialSafetyError(8003)
        payout=Amount(selection.total.units-selection.estimated_fee.units)
        if payout<self.policy.minimum_output:raise FinancialSafetyError(8003)
        selection=replace(selection,target=payout);spent=[]
        for row in selection.outputs:
            old=row.observation;previous=self.provider.previous_output(old.outpoint,block_hash=old.block_hash)
            if previous.availability!=Availability.PRESENT or previous.output is None or previous.output.amount!=old.amount:raise WalletError(6007)
            spent.append(SpentOutput(old.outpoint,previous.output.amount,previous.output.script))
        status=self.provider.status()
        if not status.synchronized or (status.height,status.block_hash)!=(selection.height,selection.block_hash):raise WalletError(6007)
        funding=fund_grouped(self.groups.native,self.database.identity.network,selection,(TransactionOutput(destination,payout),),spent_outputs=tuple(spent),change_address=destination,limits=limits,dust_rate=DEFAULT_DUST_RATE,resources=self.resources)
        if funding.change is not None or funding.encoded_fee!=selection.estimated_fee or funding.prepared.estimated_signed_metrics!=selection.metrics:raise FinancialSafetyError(8006)
        return GroupConsolidationPreview(funding,compare_group_costs(funding.prepared,rate),owned)
