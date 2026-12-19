# SPDX-License-Identifier: MIT
"""1000 deterministic generated public container/resource cases, not valid spends."""
from dataclasses import replace
import hashlib,json,os,random,subprocess,unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.mercaweave import GroupMember,construct_grouped
from mercatura.transactions.group_authorization import attach_group_signatures
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.wallet.group_fees import compare_group_costs


class GroupGeneratedProperties(unittest.TestCase):
    def test_1000_ordered_group_container_fee_and_resource_cases(self):
        native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);network=replace(network_parameters('regtest'),mercaweave_height=0);rng=random.Random(700017)
        keys=[];scripts={};nonces={}
        with native.master_seed(bytes(range(32))) as master:
            for group in range(2):
                secret,public=master.derive_mercaweave(network.genesis_bytes,0,0,group)
                with secret,public:
                    keys.append(public.export())
                    for index in range(8):
                        nonce=master.address_nonce(network.genesis_bytes,0,0,group,index);nonces[group,index]=nonce;scripts[group,index]=b'\x53\x20'+public.mercaweave_commitment(network.genesis_bytes,nonce)
        for case in range(1000):
            count=rng.randrange(1,9);layout=tuple(rng.randrange(2) for _ in range(count));points=tuple(OutPoint(hashlib.sha256(f'group-property:{case}:{index}'.encode()).hexdigest(),rng.randrange(64)) for index in range(count))
            inputs=tuple(TransactionInput(point,sequence=rng.randrange(2**32)) for point in points)
            spent=tuple(SpentOutput(point,Amount(rng.randrange(10000,100000)),scripts[group,index]) for index,(point,group) in enumerate(zip(points,layout)))
            members=tuple(GroupMember(index,keys[group],nonces[group,index]) for index,group in enumerate(layout))
            total=sum(output.amount.units for output in spent);fee=rng.randrange(20,100);change_units=rng.randrange(100,1000) if case%4==0 else 0
            payout=total-fee-change_units;first=payout//2;address=Address(network,3,scripts[layout[0],0][2:])
            recipients=(TransactionOutput(address,Amount(first)),TransactionOutput(address,Amount(payout-first)))
            change=TransactionOutput(address,Amount(change_units)) if change_units else None;position=rng.randrange(3) if change else None
            prepared=construct_grouped(native,network,inputs,recipients,spent_outputs=spent,members=members,candidate_height=201,change=change,change_position=position,locktime=rng.randrange(2**32))
            # Deliberately invalid zero signatures test encoding only, never counted
            # as signed financial acceptance or known-answer authorization evidence.
            raw=attach_group_signatures(prepared,tuple(bytes(3309) for _ in prepared.groups));decoded=decode_transaction(raw)
            self.assertEqual(tuple(item.outpoint for item in decoded.inputs),points)
            self.assertEqual([(decoded.outputs[index].amount,decoded.outputs[index].script) for index in prepared.recipient_indexes],[(output.amount,output.address.script_pub_key) for output in recipients])
            self.assertEqual(total-sum(output.amount.units for output in decoded.outputs),fee)
            self.assertEqual(serialize_transaction(decoded,witnesses=tuple(() for _ in decoded.inputs)),bytes.fromhex(prepared.transaction.raw))
            rate=FeeRate(rng.randrange(1,10),rng.randrange(1000,5001));quote=compare_group_costs(prepared,rate,observed_raw=raw)
            self.assertEqual(quote.grouped.metrics.serialized,len(raw));self.assertEqual(quote.grouped.metrics.weight,3*decoded.metrics.stripped+len(raw))
            self.assertEqual(quote.grouped.metrics.sigop_cost,4*len(set(layout))+count);self.assertEqual(quote.grouped.signature_count,len(set(layout)))
            self.assertEqual(quote.grouped.required_fee.units,(len(raw)*rate.numerator+rate.denominator-1)//rate.denominator)
            if case<12:
                envelope=len(raw).to_bytes(4,'little')+raw+network.genesis_bytes+count.to_bytes(4,'little')+b''.join(output.amount.units.to_bytes(8,'little')+output.script for output in spent)
                core=json.loads(subprocess.run([os.environ['SDK7_CORE_ORACLE'],'--sdk7-transaction'],input=envelope,capture_output=True,timeout=10,check=True).stdout)
                self.assertFalse(core['signatures_valid']);self.assertEqual(core['groups'],len(set(layout)))


if __name__=='__main__':unittest.main()
