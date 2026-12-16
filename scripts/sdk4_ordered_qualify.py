#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Dedicated actual-Core repeated-output raw and PSBT qualification."""
from pathlib import Path
import json
import tempfile
from dataclasses import replace
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionInput,TransactionOutput,verify_ordered_outputs
from mercatura.errors import FinancialSafetyError


class DiagnosticTransactionClient(TransactionClient):
    def _operation(self,method,params,operation_id,kind,evidence,decode=lambda value:value):
        def checked(value):
            try:return decode(value)
            except Exception as error:
                print('FAIL:',operation_id,'local validation',type(error).__name__,getattr(error,'sdk_code',None),flush=True)
                if method=='fundrawtransaction':
                    before=self.decode(params[0]);after=self.decode(value['hex']);position=value['changepos']
                    recipients=[(o.amount,o.script) for o in after.outputs if o.index!=position]
                    expected=[(o.amount,o.script) for o in before.outputs]
                    print('fund evidence:',dict(inputs_before=len(before.inputs),inputs_after=len(after.inputs),
                        input_order_equal=before.inputs==after.inputs,outputs_before=len(expected),outputs_after=len(after.outputs),
                        recipient_order_equal=recipients==expected,change_position=position),flush=True)
                raise
        return super()._operation(method,params,operation_id,kind,evidence,checked)


def main():
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk48-') as directory:
        cli('createwallet','ordered48')
        def address(method='getnewaddress'):return Address.parse(cli('-rpcwallet=ordered48',method),rpc.endpoint.network)
        mining=address();a=address();b=address();change=address('getrawchangeaddress')
        ga=address('getnewmercaweaveaddress');gb=address('getnewmercaweaveaddress')
        cli('generatetoaddress','106',mining.text,rpc_timeout=600)
        scoped=rpc.for_wallet('ordered48');limits=FeeLimits(Amount(10000),FeeRate(10,1));rate=FeeRate(1,1000)
        with SubmissionJournal(Path(directory)/'journal') as journal:
            tx=DiagnosticTransactionClient(scoped,journal)
            def outputs(values):return tuple(TransactionOutput(address,Amount(units)) for address,units in values)
            seed=outputs(((ga,1000),(gb,1000),(b,1000)))
            raw=tx.construct_ordered((),seed)
            funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='seed-fund',authorize=True,add_inputs=True,spending_mode='v2')
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='seed-sign',authorize=True)
            tx.broadcast(signed.transaction.raw,limits=limits,operation_id='seed-submit',authorize=True)
            cli('generatetoaddress','1',mining.text)
            seed_inputs=tuple(TransactionInput(OutPoint(signed.transaction.txid.value,o.index)) for o in signed.transaction.outputs if o.script in (ga.script_pub_key,gb.script_pub_key,b.script_pub_key))
            assert len(seed_inputs)==3
            seed_standard=[dict(txid=i.outpoint.txid,vout=i.outpoint.index) for i in seed_inputs if signed.transaction.outputs[i.outpoint.index].script==b.script_pub_key]
            cli('-rpcwallet=ordered48','lockunspent','false',json.dumps(seed_standard))
            cases=(outputs(((a,100),(a,100))),outputs(((a,100),(a,200))),
                outputs(((a,100),(b,100),(a,101),(b,102))),outputs(((a,100),(ga,200),(a,100),(gb,300),(ga,201))))
            checked=0
            for index,requests in enumerate(cases):
                if index==3:cli('-rpcwallet=ordered48','lockunspent','true',json.dumps(seed_standard))
                points=seed_inputs if index==3 else ()
                raw=tx.construct_ordered(points,requests)
                decoded=tx.decode(raw)
                assert [(o.amount,o.script) for o in decoded.outputs]==[(o.amount,o.address.script_pub_key) for o in requests]
                position=(0,1,len(requests),2)[index]
                funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='case-'+str(index)+'-fund',authorize=True,
                    add_inputs=not points,change_position=position,spending_mode='automatic' if points else 'v2')
                mapping=verify_ordered_outputs(funded.transaction,requests,funded=funded,change=change,limits=limits)
                assert mapping==tuple(i if i<position else i+1 for i in range(len(requests)))
                signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='case-'+str(index)+'-raw-sign',authorize=True)
                assert signed.complete and verify_ordered_outputs(signed.transaction,requests,funded=funded,change=change,limits=limits)==mapping
                altered=requests[:-1]+(TransactionOutput(requests[-1].address,Amount(requests[-1].amount.units+1)),)
                try:verify_ordered_outputs(signed.transaction,altered,funded=funded,change=change,limits=limits)
                except FinancialSafetyError:pass
                else:raise AssertionError('changed approved amount passed final verification')
                wrong_change=replace(funded,change_position=(position+1)%len(funded.transaction.outputs))
                try:verify_ordered_outputs(signed.transaction,requests,funded=wrong_change,change=change,limits=limits)
                except FinancialSafetyError:pass
                else:raise AssertionError('incorrect change mapping passed final verification')
                assert tx.test_acceptance(signed.transaction.raw,limits=limits)['allowed']
                psbt=tx.psbt_convert(funded.transaction.raw,limits=limits,operation_id='case-'+str(index)+'-convert',authorize=True)
                assert journal.evidence('case-'+str(index)+'-convert')['evidence']['sign'] is False
                assert not tx.psbt_finalize(psbt.psbt).complete
                processed=tx.psbt_process(psbt.psbt,limits=limits,operation_id='case-'+str(index)+'-psbt-sign',authorize=True)
                final=tx.psbt_finalize(processed.psbt)
                assert final.complete and final.transaction.txid==funded.transaction.txid
                assert verify_ordered_outputs(final.transaction,requests,funded=funded,change=change,limits=limits)==mapping
                assert tx.test_acceptance(final.transaction.raw,limits=limits)['allowed']
                if index in (0,3):
                    selected=signed.transaction if index==0 else final.transaction
                    submitted=tx.broadcast(selected.raw,limits=limits,operation_id='case-'+str(index)+'-submit',authorize=True)
                    cli('generatetoaddress','1',mining.text)
                    assert tx.wallet_transaction(submitted).confirmations>0
                checked+=1
        print('PASS:',checked,'actual Core ordered raw+PSBT cases: identical/different/multiple repeated destinations, mixed PQ/MercaWeave inputs/outputs, change positions and exact vout mapping; raw and PSBT broadcasts confirmed')


if __name__=='__main__':main()
