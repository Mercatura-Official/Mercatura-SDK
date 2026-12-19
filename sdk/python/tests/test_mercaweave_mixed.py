# SPDX-License-Identifier: MIT
"""Real native/Core mixed verification; chain provider fixtures remain synthetic."""
from dataclasses import replace
import hashlib,unittest
from unittest.mock import patch
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.blockchain.utxo import OutPoint
from mercatura.crypto.native import SecretKey
from mercatura.transactions.models import SpentOutput,TransactionOutput
from mercatura.transactions.mercaweave import construct_grouped
from mercatura.transactions.independent import UnsignedStandardTransaction
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.transactions.group_authorization import GROUP_CONTEXT,grouped_digests,attach_group_signatures,verify_grouped
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_selection import GroupCoinSelector,GroupSelectionPolicy
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.storage import OutputObservation
from mercatura.errors import MercaturaError,ResourceError
from test_wallet_sync import raw_transaction
import test_mercaweave_transactions as transactions_fixture
import test_mercaweave_authorization as authorization_fixture
import test_mercaweave_signing as signing_fixture


class MixedAuthorizationTests(unittest.TestCase):
    def setUp(self):self.fixture=transactions_fixture.GroupTransactionTests();self.fixture.setUp()
    def tearDown(self):self.fixture.tearDown()

    def test_actual_core_standard_and_group_digests_and_complete_verification(self):
        native=self.fixture.native;network=self.fixture.network
        for layout in ((None,0),(0,None,0),(None,0,None,1,0)):
            inputs,spent,members=self.fixture.fixture(layout)
            secret,public=self.fixture.master.derive_standard(network.genesis_bytes,0,0,0)
            with secret,public:
                script=b'\x52\x20'+public.standard_commitment()
                spent=tuple(replace(output,script=script) if layout[index] is None else output for index,output in enumerate(spent))
                prepared=construct_grouped(native,network,inputs,self.fixture.recipients,spent_outputs=spent,members=members,candidate_height=200)
                group_digests=grouped_digests(native,prepared);signatures=[]
                for group,digest in zip(prepared.groups,group_digests.authorization):
                    index=self.fixture.public.index(group.public_key);child,pk=self.fixture.master.derive_mercaweave(network.genesis_bytes,0,0,index)
                    with child,pk:signatures.append(child.sign(digest,context=GROUP_CONTEXT))
                standard=[];digests=[]
                for index,key in enumerate(layout):
                    if key is not None:standard.append(None);continue
                    digest=standard_auth_digest(native,network,prepared.transaction,spent,index);digests.append(digest)
                    standard.append((secret.sign(digest,context=STANDARD_CONTEXT),public.export()))
                raw=attach_group_signatures(prepared,tuple(signatures),standard_witnesses=tuple(standard))
            self.assertTrue(verify_grouped(native,prepared,raw))
            core=authorization_fixture.GroupAuthorizationTests.core(self,prepared,raw)
            self.assertTrue(core['signatures_valid']);self.assertEqual(core['standard_sha256'],hashlib.sha256(b''.join(digests)).hexdigest())
            decoded=decode_transaction(raw);witnesses=[item.witness for item in decoded.inputs]
            index=next(i for i,key in enumerate(layout) if key is None);witnesses[index]=(bytes(3309),witnesses[index][1])
            invalid=serialize_transaction(decoded,witnesses=tuple(witnesses))
            self.assertFalse(verify_grouped(native,prepared,invalid));self.assertFalse(authorization_fixture.GroupAuthorizationTests.core(self,prepared,invalid)['signatures_valid'])
            index=next(i for i,key in enumerate(layout) if key is not None)
            with self.assertRaises(MercaturaError):standard_auth_digest(native,network,prepared.transaction,spent,index)


class MixedControllerTests(unittest.TestCase):
    def setUp(self):self.fixture=signing_fixture.GroupSigningTests();self.fixture.setUp()
    def tearDown(self):self.fixture.tearDown()

    def prepare(self,*,standard_only=False,two_groups=False):
        f=self.fixture
        if two_groups:
            group=f.groups.create('second-receiving',authorize=True);address=GroupAddressManager(f.groups).page(group,limit=1)[0];sequence=address.record.sequence;script=address.script
        else:
            address=AddressManager(f.wallet.database,wallet=f.wallet).allocate('standard-receiving');sequence=address.sequence;script=address.script
        previous=raw_transaction(OutPoint('e'*64,0),[(200000 if standard_only else 100000,script)],2)
        f.provider.transactions[previous.txid.value]=previous;point=OutPoint(previous.txid.value,0);units=previous.outputs[0].amount
        f.store.observe_output(OutputObservation(point,units,sequence,'CONFIRMED',100,f.provider.tip));f.ready()
        policy=GroupSelectionPolicy(strategy='standard_only' if standard_only else 'automatic')
        selector=GroupCoinSelector(f.groups,f.provider,policy=policy)
        points=(point,) if standard_only else (point,f.spent[0].outpoint)
        plan=selector.plan(Amount(150000),fee_rate=FeeRate(1,1000),base_size=100,maximum_fee=Amount(1000),explicit_inputs=points)
        spent=tuple(SpentOutput(p,f.provider.transactions[p.txid].outputs[p.index].amount,f.provider.transactions[p.txid].outputs[p.index].script) for p in points)
        preview=f.planner.preview(plan,f.preview.recipients,spent_outputs=spent,change=f.change,limits=f.preview.limits)
        signer=GroupWalletSigner(f.groups,f.provider,selection_policy=policy)
        return signer,preview

    def test_mixed_first_standard_input_signs_and_matches_core(self):
        signer,preview=self.prepare();ticket=signer.approve('mixed',preview,authorize=True);signed=signer.sign('mixed',claim=ticket.claim,authorize=True)
        self.assertTrue(verify_grouped(self.fixture.native,preview.prepared,signed.raw))
        self.assertTrue(authorization_fixture.GroupAuthorizationTests.core(self,preview.prepared,signed.raw)['signatures_valid'])
        self.assertEqual(preview.prepared.groups[0].anchor,1)

    def test_standard_only_group_plan_uses_preserved_standard_engine(self):
        signer,preview=self.prepare(standard_only=True);self.assertIs(type(preview.prepared),UnsignedStandardTransaction)
        ticket=signer.approve('standard-only',preview,authorize=True);signed=signer.sign('standard-only',claim=ticket.claim,authorize=True)
        decoded=decode_transaction(signed.raw);self.assertEqual(tuple(map(len,decoded.inputs[0].witness)),(3309,1952))
        self.fixture.wallet.lock();self.assertEqual(signer.evidence('standard-only',claim=ticket.claim).raw,signed.raw)

    def test_multiple_group_controller_verifies_each_separate_authority(self):
        signer,preview=self.prepare(two_groups=True);self.assertEqual(len(preview.prepared.groups),2)
        ticket=signer.approve('two-groups',preview,authorize=True);signed=signer.sign('two-groups',claim=ticket.claim,authorize=True)
        self.assertTrue(verify_grouped(self.fixture.native,preview.prepared,signed.raw));self.assertTrue(authorization_fixture.GroupAuthorizationTests.core(self,preview.prepared,signed.raw)['signatures_valid'])

    def test_failure_after_group_signature_before_standard_keeps_one_time_hold(self):
        signer,preview=self.prepare();ticket=signer.approve('partial',preview,authorize=True);original=SecretKey.sign;calls=0
        def fail_second(secret,*args,**options):
            nonlocal calls
            calls+=1
            if calls==2:raise ResourceError(9008)
            return original(secret,*args,**options)
        with patch.object(SecretKey,'sign',fail_second):
            with self.assertRaises(MercaturaError):signer.sign('partial',claim=ticket.claim,authorize=True)
        self.assertEqual(calls,2);self.assertIsNone(self.fixture.store.signed_evidence('partial'))
        self.assertEqual(self.fixture.store.operation('partial').state,'EXTERNAL_SIGNING')
        with self.assertRaises(MercaturaError):signer.sign('partial',claim=ticket.claim,authorize=True)


if __name__=='__main__':unittest.main()
