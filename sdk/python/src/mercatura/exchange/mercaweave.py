# SPDX-License-Identifier: MIT
"""Core-qualified group inventory and economic previews; no financial automation."""
from dataclasses import dataclass,field
import hashlib
from mercatura.amounts import Amount,authorization_witness_size
from mercatura.blockchain.utxo import UTXOClient
from mercatura.addresses import ScriptPubKey
from mercatura.errors import FinancialSafetyError,ValidationError,CompatibilityError
from mercatura.rpc.models import freeze
from .addresses import AddressAllocator,AddressPolicy
from .models import canonical,identifier
from .selection import economical_inputs


@dataclass(frozen=True)
class GroupInventory:
    scheme: str
    group_id: str | None=field(repr=False)
    inputs: tuple=field(repr=False)
    units: int
    estimated_signatures: int
    estimated_authorization_bytes: int
    candidate_view_complete: bool=True


@dataclass(frozen=True)
class InputPlan:
    wallet_alias: str
    observed_tip: str
    inputs: tuple=field(repr=False)
    estimates: object=field(repr=False)
    financial_authorization: bool=False


class MercaWeaveOptimizer:
    def __init__(self,registry,wallet_alias):
        identifier(wallet_alias)
        self.registry=registry;self.alias=wallet_alias;self.exchange=registry.exchange
        self.store=registry.store;self.instance=self.exchange.identity.instance_id

    def _snapshot(self):
        binding,client,info=self.registry._binding(self.alias)
        if not set(binding['roles'])&{'deposit','hot'} or binding['custody']!='online_signer':raise FinancialSafetyError(8011)
        health=self.registry.health(self.alias)
        if not health.monitoring_ready or not health.core_signer_ready or health.backup_status!='HASH_VERIFIED' or self.registry.journal.has_unresolved():raise FinancialSafetyError(8011)
        tip=self.exchange.rpc.call('getbestblockhash')
        page=UTXOClient(client.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True);values=page.outputs
        candidates=[dict(txid=u.outpoint.txid,vout=u.outpoint.index,units=u.amount.units,script=u.script_pub_key.raw.hex()) for u in values]
        candidates=self.store.unreserved_candidates(self.exchange.identity.network.genesis_hash,candidates)
        if any(c['script'].startswith('5320') for c in candidates) and not self.registry.health(self.alias,mercaweave=True).core_signer_ready:raise FinancialSafetyError(8011)
        if self.exchange.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        return tip,client,candidates,page.complete

    def inventory(self):
        tip,client,candidates,complete=self._snapshot();groups={};cache={};proof=AddressAllocator(self.registry)
        for candidate in candidates:
            script=candidate['script'];scheme='STANDARD_PQ';group=None
            if script.startswith('5320'):
                scheme='MERCAWEAVE'
                if script not in cache:
                    address=ScriptPubKey(bytes.fromhex(script)).address(self.exchange.identity.network)
                    data=proof._proof(client,address,AddressPolicy.MERCAWEAVE)
                    cache[script]=hashlib.sha256(canonical({k:v for k,v in data.items() if k not in ('pq_address_index','pq_address_nonce')}).encode()).hexdigest()
                group=cache[script]
            elif not script.startswith('5220'):raise CompatibilityError(5001)
            groups.setdefault((scheme,group),[]).append(candidate)
        if self.exchange.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        result=[]
        for (scheme,group),inputs in sorted(groups.items()):
            count=len(inputs);pq=count if scheme=='STANDARD_PQ' else 0;mw=count-pq
            result.append(GroupInventory(scheme,group,tuple(freeze(c) for c in inputs),sum(c['units'] for c in inputs),
                pq+(1 if mw else 0),authorization_witness_size(pq,1 if mw else 0,mw),complete))
        return tuple(result)

    def plan_inputs(self,amount,*,maximum_fee=Amount(0),maximum_inputs=1000):
        if type(amount) is not Amount or amount.units==0 or type(maximum_fee) is not Amount or type(maximum_inputs) is not int or not 1<=maximum_inputs<=1000:raise ValidationError(4005)
        required=amount+maximum_fee;tip,client,candidates,complete=self._snapshot()
        selected,estimates=economical_inputs(self.registry,client,candidates,required.units)
        if len(selected)>maximum_inputs:raise FinancialSafetyError(8007)
        pq=estimates['pq_inputs'];mw=estimates['mercaweave_inputs'];groups=estimates['authorization_groups']
        estimates.update(estimated_authorization_bytes=authorization_witness_size(pq,groups,mw),
            same_input_count_standard_authorization_bytes=5268*len(selected),required_units=required.units,
            backup_recovery_verified=True,claim_or_reservation_created=False,candidate_view_complete=complete)
        if self.exchange.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        return InputPlan(self.alias,tip,tuple(freeze(c) for c in selected),freeze(estimates))

    def consolidation_candidates(self,*,minimum_inputs=2):
        if type(minimum_inputs) is not int or not 2<=minimum_inputs<=1000:raise ValidationError(4005)
        return tuple(group for group in self.inventory() if group.scheme=='MERCAWEAVE' and len(group.inputs)>=minimum_inputs
            and group.estimated_authorization_bytes<5268*len(group.inputs))
