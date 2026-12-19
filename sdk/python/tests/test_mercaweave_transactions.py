# SPDX-License-Identifier: MIT
"""Public layout/serialization parity. Synthetic witness bytes are NOT signatures."""
from dataclasses import replace
import hashlib,json,os,subprocess,unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,MAX_MONEY
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.mercaweave import GroupMember,AuthorizationGroup,construct_grouped,group_manifest
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.wire import serialize_transaction,decode_transaction
from mercatura.errors import MercaturaError


class GroupTransactionTests(unittest.TestCase):
    def setUp(self):
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
        self.network=replace(network_parameters('regtest'),mercaweave_height=0)
        self.master=self.native.master_seed(bytes(range(32)));self.keys=[];self.public=[]
        for group in range(2):
            secret,public=self.master.derive_mercaweave(self.network.genesis_bytes,0,0,group)
            secret.close();self.public.append(public.export());public.close()
        self.destination=Address(self.network,2,bytes(32));self.weave_destination=Address(self.network,3,bytes([1])*32)
        self.recipients=(TransactionOutput(self.destination,Amount(100)),TransactionOutput(self.destination,Amount(100)),TransactionOutput(self.destination,Amount(200)),TransactionOutput(self.weave_destination,Amount(300)))

    def tearDown(self):self.master.close()

    def fixture(self,layout):
        inputs=[];spent=[];members=[]
        for index,key in enumerate(layout):
            point=OutPoint(f'{index+1:064x}',index)
            inputs.append(TransactionInput(point,sequence=4294967295-index))
            if key is None:script=Address(self.network,2,bytes([7])*32).script_pub_key
            else:
                nonce=self.master.address_nonce(self.network.genesis_bytes,0,0,key,index%64)
                with self.native.public_key(self.public[key]) as public:program=public.mercaweave_commitment(self.network.genesis_bytes,nonce)
                script=Address(self.network,3,program).script_pub_key;members.append(GroupMember(index,self.public[key],nonce))
            spent.append(SpentOutput(point,Amount(100000),script))
        return tuple(inputs),tuple(spent),tuple(members)

    def build(self,layout=(0,1,0,None),**options):
        inputs,spent,members=self.fixture(layout)
        return construct_grouped(self.native,self.network,inputs,self.recipients,spent_outputs=spent,members=members,candidate_height=200,**options)

    @staticmethod
    def dummy_wire(prepared):
        witnesses=[(bytes(3309),bytes(1952)) for _ in prepared.transaction.inputs]
        for group in prepared.groups:
            for member in group.members:
                witnesses[member.input_index]=(bytes(3309),group.public_key,member.nonce) if member.input_index==group.anchor else (member.nonce,group.anchor.to_bytes(4,'little'))
        return serialize_transaction(prepared.transaction,witnesses=tuple(witnesses))

    def test_repeated_recipients_change_and_multiple_groups_preserve_exact_order(self):
        for position in range(5):
            prepared=self.build(change=TransactionOutput(self.weave_destination,Amount(11)),change_position=position,locktime=7)
            self.assertEqual(prepared.change_index,position)
            self.assertEqual(tuple(prepared.transaction.outputs[index].amount.units for index in prepared.recipient_indexes),(100,100,200,300))
            self.assertEqual([(group.anchor,tuple(member.input_index for member in group.members)) for group in prepared.groups],[(0,(0,2)),(1,(1,))])
            self.assertEqual(prepared.verification_cost,15)
            self.assertEqual(prepared.transaction.inputs[3].sequence,4294967292)

    def test_actual_core_layout_wire_manifest_and_resource_parity(self):
        for layout in ((0,),(0,0),(0,)*64,(0,1,0),(None,0,None,1,0)):
            prepared=self.build(layout);raw=self.dummy_wire(prepared)
            envelope=len(raw).to_bytes(4,'little')+raw+self.network.genesis_bytes+len(prepared.spent_outputs).to_bytes(4,'little')+b''.join(output.amount.units.to_bytes(8,'little')+output.script for output in prepared.spent_outputs)
            result=subprocess.run([os.environ['SDK7_CORE_ORACLE'],'--sdk7-transaction'],input=envelope,capture_output=True,timeout=10,check=True)
            core=json.loads(result.stdout);metrics=prepared.estimated_signed_metrics
            self.assertEqual((core['total'],core['stripped'],core['weight'],core['fee_bytes']),(metrics.serialized,metrics.stripped,metrics.weight,metrics.effective))
            self.assertEqual(core['stripped_sha256'],hashlib.sha256(bytes.fromhex(prepared.transaction.raw)).hexdigest())
            self.assertEqual(core['manifest_sha256'],hashlib.sha256(group_manifest(prepared.groups)).hexdigest())
            count=sum(len(group.members) for group in prepared.groups)
            self.assertEqual(core['group_cost'],4*len(prepared.groups)+count)
            self.assertEqual(prepared.verification_cost,core['group_cost']+4*(len(layout)-count))
            decoded=decode_transaction(raw);self.assertEqual(decoded.txid,prepared.transaction.txid)

    def test_missing_wrong_duplicate_and_cross_network_ownership_are_rejected(self):
        inputs,spent,members=self.fixture((0,0))
        for invalid in ((),members[:1],members+(members[0],),(replace(members[0],nonce=bytes(32)),members[1]),(replace(members[0],public_key=self.public[1]),members[1])):
            with self.assertRaises(MercaturaError):construct_grouped(self.native,self.network,inputs,self.recipients,spent_outputs=spent,members=invalid,candidate_height=200)
        with self.assertRaises(MercaturaError):construct_grouped(self.native,self.network,inputs,self.recipients,spent_outputs=(replace(spent[0],outpoint=spent[1].outpoint),spent[1]),members=members,candidate_height=200)
        with self.assertRaises(MercaturaError):construct_grouped(self.native,network_parameters('testnet'),inputs,self.recipients,spent_outputs=spent,members=members,candidate_height=200)

    def test_activation_is_explicit_and_disabled_profile_is_not_overridden(self):
        inputs,spent,members=self.fixture((0,))
        for network,height in ((network_parameters('regtest'),200),(replace(self.network,mercaweave_height=201),200)):
            with self.assertRaises(MercaturaError) as caught:construct_grouped(self.native,network,inputs,self.recipients,spent_outputs=spent,members=members,candidate_height=height)
            self.assertEqual(caught.exception.sdk_code,5004)

    def test_exact_resource_limits_and_no_standard_estimate_false_rejection(self):
        prepared=self.build((0,)*64)
        self.assertLess(prepared.estimated_signed_metrics.serialized,20000)
        for resources in (TransactionResources(maximum_bytes=1000),TransactionResources(maximum_weight=1000),TransactionResources(maximum_verification_cost=4),TransactionResources(maximum_inputs=2)):
            with self.assertRaises(MercaturaError):self.build(resources=resources)
        self.assertEqual(prepared.verification_cost,68)

    def test_manifest_rejects_noncanonical_anchors_duplicate_keys_or_members(self):
        groups=self.build().groups
        for invalid in ((groups[1],groups[0]),groups+(groups[0],)):
            with self.assertRaises(MercaturaError):group_manifest(invalid)
        with self.assertRaises(MercaturaError):AuthorizationGroup(2,groups[0].public_key,groups[0].members)
        with self.assertRaises(MercaturaError):AuthorizationGroup(0,groups[0].public_key,tuple(reversed(groups[0].members)))

    def test_insufficient_value_and_input_total_overflow_are_controlled(self):
        inputs,spent,members=self.fixture((0,0))
        for units in (1,MAX_MONEY):
            invalid=tuple(replace(output,amount=Amount(units)) for output in spent)
            with self.assertRaises(MercaturaError) as caught:construct_grouped(self.native,self.network,inputs,self.recipients,spent_outputs=invalid,members=members,candidate_height=200)
            self.assertEqual(caught.exception.sdk_code,8006)


if __name__=='__main__':unittest.main()
