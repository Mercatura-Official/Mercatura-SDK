# SPDX-License-Identifier: MIT
"""Actual native signatures and unmodified Core verification, no live chain claim."""
from dataclasses import replace
import hashlib,json,os,subprocess,unittest
import test_mercaweave_transactions as transaction_fixture
from mercatura.transactions.group_authorization import GROUP_CONTEXT,grouped_digests,attach_group_signatures,verify_grouped
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.errors import MercaturaError
from mercatura.amounts import Amount


class GroupAuthorizationTests(unittest.TestCase):
    def setUp(self):self.fixture=transaction_fixture.GroupTransactionTests();self.fixture.setUp()
    def tearDown(self):self.fixture.tearDown()

    def core(self,prepared,raw):
        envelope=len(raw).to_bytes(4,'little')+raw+prepared.network.genesis_bytes+len(prepared.spent_outputs).to_bytes(4,'little')+b''.join(output.amount.units.to_bytes(8,'little')+output.script for output in prepared.spent_outputs)
        result=subprocess.run([os.environ['SDK7_CORE_ORACLE'],'--sdk7-transaction'],input=envelope,capture_output=True,timeout=10,check=True)
        return json.loads(result.stdout)

    def sign(self,prepared):
        digests=grouped_digests(self.fixture.native,prepared);signatures=[]
        for group,digest in zip(prepared.groups,digests.authorization):
            index=self.fixture.public.index(group.public_key)
            secret,public=self.fixture.master.derive_mercaweave(prepared.network.genesis_bytes,0,0,index)
            with secret,public:signatures.append(secret.sign(digest,context=GROUP_CONTEXT))
        return attach_group_signatures(prepared,tuple(signatures))

    def test_exact_core_components_final_digests_and_native_signature_verification(self):
        for layout in ((0,),(0,0),(0,)*64,(0,1,0)):
            prepared=self.fixture.build(layout);digests=grouped_digests(self.fixture.native,prepared)
            raw=self.sign(prepared);core=self.core(prepared,raw)
            self.assertEqual(core['components_sha256'],hashlib.sha256(b''.join(digests.components)+(digests.transaction+digests.manifest)).hexdigest())
            self.assertEqual(core['final_sha256'],hashlib.sha256(b''.join(digests.authorization)).hexdigest())
            self.assertTrue(core['signatures_valid']);self.assertTrue(verify_grouped(self.fixture.native,prepared,raw))

    def test_invalid_signature_is_false_and_malformed_reference_is_rejected(self):
        prepared=self.fixture.build((0,0));raw=self.sign(prepared);decoded=decode_transaction(raw)
        witnesses=tuple(item.witness for item in decoded.inputs)
        bad=(bytes(3309),)+witnesses[0][1:]
        invalid=serialize_transaction(decoded,witnesses=(bad,witnesses[1]))
        self.assertFalse(verify_grouped(self.fixture.native,prepared,invalid));self.assertFalse(self.core(prepared,invalid)['signatures_valid'])
        wrong=serialize_transaction(decoded,witnesses=(witnesses[0],(witnesses[1][0],(1).to_bytes(4,'little'))))
        with self.assertRaises(MercaturaError):verify_grouped(self.fixture.native,prepared,wrong)

    def test_transaction_and_spent_amounts_are_bound_and_mixed_never_bypassed(self):
        prepared=self.fixture.build((0,0));raw=self.sign(prepared)
        changed=self.fixture.build((0,0),locktime=1)
        with self.assertRaises(MercaturaError):verify_grouped(self.fixture.native,changed,raw)
        changed_spent=replace(prepared,spent_outputs=(replace(prepared.spent_outputs[0],amount=Amount(prepared.spent_outputs[0].amount.units+1)),)+prepared.spent_outputs[1:])
        self.assertFalse(verify_grouped(self.fixture.native,changed_spent,raw))
        self.assertFalse(self.core(changed_spent,raw)['signatures_valid'])
        with self.assertRaises(MercaturaError):grouped_digests(self.fixture.native,replace(prepared,groups=tuple(reversed(prepared.groups))+prepared.groups))
        mixed=self.fixture.build((0,None));digests=grouped_digests(self.fixture.native,mixed)
        self.assertEqual(len(digests.authorization),1)
        with self.assertRaises(MercaturaError) as caught:verify_grouped(self.fixture.native,mixed,self.fixture.dummy_wire(mixed))
        self.assertEqual(caught.exception.sdk_code,5004)


if __name__=='__main__':unittest.main()
