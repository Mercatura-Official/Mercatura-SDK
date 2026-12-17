# SPDX-License-Identifier: MIT
"""Bounded input plans using qualified Core group membership and exact byte estimates."""
from mercatura.amounts import authorization_witness_size,authorization_cost
from mercatura.addresses import ScriptPubKey
from mercatura.errors import FinancialSafetyError
from .addresses import AddressAllocator,AddressPolicy
from .models import canonical
import hashlib


def economical_inputs(registry,client,candidates,required):
    """Choose among deterministic greedy/group candidates; never claim global optimum.

    Inputs have already passed Core UTXO readiness. Estimates are not authorization
    or final fee evidence; Core verifies the actual funded/signed transaction.
    """
    groups={};by_script={};proof=AddressAllocator(registry)
    for candidate in candidates:
        script=candidate['script']
        if script.startswith('5320'):
            if script not in by_script:
                address=ScriptPubKey(bytes.fromhex(script)).address(registry.exchange.identity.network)
                data=proof._proof(client,address,AddressPolicy.MERCAWEAVE)
                by_script[script]=hashlib.sha256(canonical({k:v for k,v in data.items() if k!='pq_address_index' and k!='pq_address_nonce'}).encode()).hexdigest()
            groups[(candidate['txid'],candidate['vout'])]=by_script[script]
        elif not script.startswith('5220'):raise FinancialSafetyError(8004)
    order=lambda c:(-c['units'],c['txid'],c['vout'])
    largest=sorted(candidates,key=order)
    def cover(values):
        result=[];units=0
        for value in values:
            result.append(value);units+=value['units']
            if units>=required:return result
        return None
    def metrics(values):
        grouped=[groups[(v['txid'],v['vout'])] for v in values if (v['txid'],v['vout']) in groups]
        count=len(set(grouped));pq=len(values)-len(grouped)
        return dict(estimated_input_bytes=41*len(values)+authorization_witness_size(pq,count,len(grouped)),
            pq_inputs=pq,mercaweave_inputs=len(grouped),authorization_groups=count,
            estimated_signatures=pq+count,estimated_verification_cost=authorization_cost(pq,count,len(grouped)))
    baseline=cover(largest)
    if baseline is None:raise FinancialSafetyError(8006)
    plans=[baseline]
    for group in sorted(set(groups.values())):
        members=[c for c in largest if groups.get((c['txid'],c['vout']))==group]
        others=[c for c in largest if groups.get((c['txid'],c['vout']))!=group]
        plan=cover(members+others)
        if plan is not None:plans.append(plan)
    chosen=min(plans,key=lambda values:(metrics(values)['estimated_input_bytes'],len(values),tuple((v['txid'],v['vout']) for v in values)))
    report=metrics(chosen);report.update(baseline_estimated_input_bytes=metrics(baseline)['estimated_input_bytes'],globally_optimal=False,source='Core authenticated group metadata; pinned witness/container constants')
    return chosen,report


def measure_authorization(transaction,input_scripts):
    """Count public witness structure; Core must separately validate authorization."""
    pq=0;grouped=0;anchors=set();witness_bytes=0
    from mercatura.transactions.models import compact,vector
    for index,item in enumerate(transaction.inputs):
        script=input_scripts.get((item.outpoint.txid,item.outpoint.index))
        witness=item.witness
        witness_bytes+=len(compact(len(witness)))+sum(len(vector(value)) for value in witness)
        if script is not None and script.startswith('5220'):
            if tuple(map(len,witness))!=(3309,1952):raise FinancialSafetyError(8006)
            pq+=1
        elif script is not None and script.startswith('5320'):
            grouped+=1
            if tuple(map(len,witness))==(3309,1952,32):anchors.add(index)
            elif tuple(map(len,witness))==(32,4):
                if int.from_bytes(witness[1],'little') not in anchors:raise FinancialSafetyError(8006)
            else:raise FinancialSafetyError(8006)
        else:raise FinancialSafetyError(8004)
    if witness_bytes!=authorization_witness_size(pq,len(anchors),grouped):raise FinancialSafetyError(8006)
    return dict(pq_inputs=pq,mercaweave_inputs=grouped,authorization_groups=len(anchors),
        signatures=pq+len(anchors),authorization_witness_bytes=witness_bytes,
        verification_cost=authorization_cost(pq,len(anchors),grouped),serialized_bytes=transaction.metrics.serialized,
        cryptographic_authority='Core; structural measurement is not signature verification')
