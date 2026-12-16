#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Core-backed lifecycle qualification; only temporary local wallets and funds."""
from decimal import Decimal
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import CoreRPCError,FinancialSafetyError,TransportError,ExecutionState
from mercatura.transactions import (TransactionClient,SubmissionJournal,TransactionInput,
    TransactionOutput,TransactionState,WalletReadiness)


def main():
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk312-journal-') as directory:
        cli('createwallet','sdk312_qualification')
        def w(*args,**kwargs):return cli('-rpcwallet=sdk312_qualification',*args,**kwargs)
        params=rpc.endpoint.network
        def address(method='getnewaddress',*args):return Address.parse(w(method,*args),params)
        mining=address();other=address();change=address('getrawchangeaddress')
        grouped=(address('getnewmercaweaveaddress'),address('getnewmercaweaveaddress'))
        cli('generatetoaddress','102',mining.text,rpc_timeout=600)
        scoped=rpc.for_wallet('sdk312_qualification')
        assert WalletReadiness.evaluate(rpc.call('getblockchaininfo'),scoped.call('getwalletinfo'),mercaweave=True).ready
        limits=FeeLimits(Amount(10000),FeeRate(10,1));rate=FeeRate(1,1000)
        with SubmissionJournal(directory+'/submission.sqlite') as journal:
            tx=TransactionClient(scoped,journal)
            # Check Core's duplicate-destination restriction, including PSBT constructors.
            duplicate=[{other.text:Decimal('1.00')},{other.text:Decimal('2.00')}]
            for method,args in (('createrawtransaction',[[],duplicate]),('createpsbt',[[],duplicate]),
                                ('walletcreatefundedpsbt',[[],duplicate])):
                try:scoped._controlled_call(method,args)
                except CoreRPCError as error:assert error.core_rpc_code==-8
                else:raise AssertionError('Core duplicate destination unexpectedly supported')
            # Distinct outputs remain individually identifiable and ordered through funding/signing.
            outputs=tuple(TransactionOutput(a,Amount(100)) for a in (other,*grouped))
            raw=tx.construct((),outputs)
            funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='raw-fund',authorize=True,add_inputs=True,change_position=1)
            assert funded.change_position==1
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='raw-sign',authorize=True)
            assert signed.complete and tx.test_acceptance(signed.transaction.raw,limits=limits)['allowed']
            try:tx.broadcast(signed.transaction.raw,limits=limits,operation_id='unauthorized')
            except FinancialSafetyError:pass
            else:raise AssertionError('broadcast lacked explicit authorization')
            first=tx.broadcast(signed.transaction.raw,limits=limits,operation_id='raw-broadcast',authorize=True)
            assert journal.evidence('raw-broadcast')['evidence']['raw']==signed.transaction.raw
            assert tx.reconcile('raw-broadcast')==TransactionState.MEMPOOL_OBSERVED
            cli('generatetoaddress','1',mining.text)
            assert tx.reconcile('raw-broadcast')==TransactionState.CONFIRMED
            assert tx.status(first).state==TransactionState.CONFIRMATION_REQUIREMENT_MET
            assert tx.raw_transaction(first).raw==signed.transaction.raw
            assert tx.estimate_rate() is None or type(tx.estimate_rate()) is FeeRate
            # Spend two outputs from the same MercaWeave group through Core signing.
            group_inputs=tuple(TransactionInput(OutPoint(first.value,o.index)) for o in signed.transaction.outputs if o.script in {a.script_pub_key for a in grouped})
            assert len(group_inputs)==2
            raw=tx.construct(group_inputs,(TransactionOutput(other,Amount(100)),))
            funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='group-fund',authorize=True,spending_mode='v3')
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='group-sign',authorize=True)
            assert signed.complete and tx.test_acceptance(signed.transaction.raw,limits=limits)['allowed']
            assert len(signed.transaction.inputs[0].witness)>len(signed.transaction.inputs[1].witness)
            group_psbt=tx.psbt_fund(group_inputs,(TransactionOutput(other,Amount(100)),),change=change,
                rate=rate,limits=limits,operation_id='group-psbt-fund',authorize=True,spending_mode='v3')
            group_psbt=tx.psbt_process(group_psbt.psbt,limits=limits,operation_id='group-psbt-sign',authorize=True)
            group_final=tx.psbt_finalize(group_psbt.psbt)
            assert group_final.complete and tx.test_acceptance(group_final.transaction.raw,limits=limits)['allowed']
            tx.broadcast(signed.transaction.raw,limits=limits,operation_id='group-broadcast',authorize=True)
            cli('generatetoaddress','1',mining.text)
            # Core PSBT processing, partial/final separation and ordinary batching.
            psbt=tx.psbt_create((),(TransactionOutput(other,Amount(100)),))
            assert 'tx' in tx.psbt_inspect(psbt.psbt)
            psbt=tx.psbt_fund((),(TransactionOutput(other,Amount(100)),),change=change,rate=rate,
                limits=limits,operation_id='psbt-fund',authorize=True,add_inputs=True,spending_mode='v2')
            signed_psbt=tx.psbt_process(psbt.psbt,limits=limits,operation_id='psbt-sign',authorize=True)
            # With finalize=False, Core may keep complete=False even with the
            # native signature present. Only finalization establishes extraction.
            assert type(signed_psbt.complete) is bool
            final=tx.psbt_finalize(signed_psbt.psbt)
            assert final.complete and tx.test_acceptance(final.transaction.raw,limits=limits)['allowed']
            class DroppedReplyRPC:
                attempts=0
                def __getattr__(self,name):return getattr(scoped,name)
                def _controlled_call(self,method,params):
                    value=scoped._controlled_call(method,params)
                    if method=='sendrawtransaction':
                        self.attempts+=1
                        # Core has executed; only its successful reply is lost.
                        raise TransportError(1005,execution_state=ExecutionState.AMBIGUOUS)
                    return value
            dropped=DroppedReplyRPC();uncertain=TransactionClient(dropped,journal)
            try:uncertain.broadcast(final.transaction.raw,limits=limits,operation_id='psbt-broadcast',authorize=True)
            except TransportError:pass
            else:raise AssertionError('lost reply did not remain ambiguous')
            assert dropped.attempts==1 and journal.evidence('psbt-broadcast')['state']=='AMBIGUOUS'
            try:journal.prepare('forbidden-recreation','broadcast',{})
            except FinancialSafetyError:pass
            else:raise AssertionError('ambiguous operation did not block another mutation')
        # Durable evidence survives closing/reopening; no implicit replay.
        with SubmissionJournal(directory+'/submission.sqlite') as journal:
            assert journal.evidence('psbt-broadcast')['state']=='AMBIGUOUS'
            assert TransactionClient(scoped,journal).reconcile('psbt-broadcast')==TransactionState.MEMPOOL_OBSERVED
            assert journal.evidence('psbt-broadcast')['state']=='RECONCILED'
        print('PASS: isolated Standard PQ raw lifecycle, ordered batch/change, grouped MercaWeave spend, PSBT lifecycle, explicit authorization, durable evidence and reconciliation')


if __name__=='__main__':main()
