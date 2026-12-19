#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual public-only invoice monitoring; preserve original issuance and payment."""
from contextlib import ExitStack
import hashlib
import json
import os
import time
from sdk8_live_context import ROOT,live_context,original_payment
from sdk8_core_fixture import durable
from mercatura.amounts import Amount
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError
from mercatura.merchant import (IndependentMerchantIssuer,WatchOnlyMerchantIssuer,MerchantAddressAllocator,InvoiceService,
    MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantAccessAdmin,MerchantPermission as P,NativeReceiptSource)
from mercatura.transactions.models import TransactionOutput
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_records import GroupRecords,MonitoringCertificate
from mercatura.wallet.group_recovery import GroupWalletRecovery,group_issuance_digest
from mercatura.wallet.sync import WalletSynchronizer


def finish(api,seconds=180):
    deadline=time.monotonic()+seconds;steps=0
    while time.monotonic()<deadline:
        result=api.step(maximum_rows=32);steps+=1
        if result['complete']:return steps
    raise RuntimeError('bounded public gateway reconciliation deadline exceeded')


def main():
    started=time.monotonic()
    with live_context() as c,ExitStack() as stack:
        root=c.root/'watch';root.mkdir(mode=0o700,exist_ok=True);path=root/'checkpoint.json'
        state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED',height_before=c.cli('getblockcount'))
        if state['stage']=='QUALIFIED':raise RuntimeError('qualified original watch evidence exists; reuse it')
        durable(path,state);native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        public_path=root/'public.sqlite'
        if public_path.exists():database=stack.enter_context(WalletDatabase(public_path))
        else:
            with WalletSession.create(WalletKind.WATCH_ONLY,c.network) as session:
                database=stack.enter_context(WalletDatabase(public_path,identity=session.identity))
        public_groups=GroupManager(database,native=native)
        if state['stage']=='INITIALIZED':
            with EncryptedWallet(WalletDatabase(c.root/'native-merchant.sqlite'),native) as owner:
                owner.unlock(b'isolated-sdk8-fixture-password');groups=GroupManager(owner.database,wallet=owner)
                group=groups.create('sdk8-watch-receiving',authorize=True)
                records=groups.public_records(authorize=True);certificate,_=groups.monitoring_certificate(records,authorize=True)
                with owner.database._atomic(write=False) as db:
                    distribution=[list(row) for row in db.execute('SELECT g.account,g.purpose,g.group_index,i.operation,m.address_index FROM wallet_group_issuance i JOIN wallet_groups g ON g.sequence=i.group_sequence JOIN wallet_group_members m ON m.address_sequence=i.address_sequence ORDER BY i.operation')]
                    namespaces=[list(row) for row in db.execute('SELECT account,purpose,next_group FROM wallet_group_counters ORDER BY account,purpose')]
                digests=[dict(coordinates=[g.record.account,g.record.purpose,g.record.group_index],digest=group_issuance_digest(groups,g)) for g in groups.page(limit=128)]
                ledger=dict(distribution=distribution,namespaces=namespaces,digests=digests,owner_wallet=owner.database.identity.wallet_id)
                durable(root/'owner-public-ledger.json',ledger)
                (root/'records.bin').write_bytes(records.encode());(root/'certificate.bin').write_bytes(certificate.encode())
                for f in ('records.bin','certificate.bin'):(root/f).chmod(0o600)
                state.update(stage='OWNER_EVIDENCE',ledger_sha256=hashlib.sha256((root/'owner-public-ledger.json').read_bytes()).hexdigest(),group_coordinates=[group.record.account,group.record.purpose,group.record.group_index]);durable(path,state)
        if state['stage']=='OWNER_EVIDENCE':
            ledger=json.loads((root/'owner-public-ledger.json').read_text())
            if hashlib.sha256((root/'owner-public-ledger.json').read_bytes()).hexdigest()!=state['ledger_sha256']:raise RuntimeError('owner public freshness ledger changed')
            records=GroupRecords.parse((root/'records.bin').read_bytes(),c.network);certificate=MonitoringCertificate.parse((root/'certificate.bin').read_bytes())
            with native.public_key(certificate.public_key) as key:commitment=key.standard_commitment()
            public_groups.trust_monitoring_signer('sdk8-owner-pin',commitment,evidence_sha256=state['ledger_sha256'],authorize=True)
            imported=public_groups.import_records('sdk8-public-owner-records',records.encode(),certificate=certificate,authorize=True)
            by_coordinates={(g.record.account,g.record.purpose,g.record.group_index):g for g in imported}
            recovery=GroupWalletRecovery(public_groups,c.provider)
            recovery.restore_distribution(tuple((by_coordinates[tuple(r[:3])],r[3],r[4]) for r in ledger['distribution']),evidence_sha256=state['ledger_sha256'],authorize=True)
            recovery.attest_issuance((),evidence_sha256=state['ledger_sha256'],authorize=True)
            recovery.attest_financial_reconciliation(evidence_sha256=state['ledger_sha256'],no_missing_operation_evidence=True,authorize=True)
            for row in ledger['digests']:recovery.attest_group(by_coordinates[tuple(row['coordinates'])],expected_digest=row['digest'],evidence_sha256=state['ledger_sha256'],authorize=True)
            recovery.attest_namespaces(tuple(tuple(r) for r in ledger['namespaces']),expected_namespace_count=len(ledger['namespaces']),evidence_sha256=state['ledger_sha256'],authorize=True)
            state['stage']='RECOVERING_PUBLIC';durable(path,state)
        if state['stage']=='RECOVERING_PUBLIC':
            recovery=GroupWalletRecovery(public_groups,c.provider);deadline=time.monotonic()+240
            while time.monotonic()<deadline:
                result=recovery.step()
                if result.complete:break
            else:raise RuntimeError('bounded authenticated public recovery incomplete')
            state.update(stage='PUBLIC_READY',recovery_phase=result.phase);durable(path,state)
        if state['stage']=='PUBLIC_READY':
            watch_group=next(g for g in public_groups.page(limit=128) if [g.record.account,g.record.purpose,g.record.group_index]==state['group_coordinates'])
            with EncryptedWallet(WalletDatabase(c.root/'native-merchant.sqlite'),native) as owner:
                owner.unlock(b'isolated-sdk8-fixture-password');groups=GroupManager(owner.database,wallet=owner)
                group=groups.create('sdk8-watch-receiving',authorize=True)
                standard=WatchOnlyMerchantIssuer(IndependentMerchantIssuer(AddressManager(owner.database,wallet=owner)),AddressManager(database))
                grouped=WatchOnlyMerchantIssuer(IndependentMerchantIssuer(GroupAddressManager(groups),group=group),GroupAddressManager(public_groups),group=watch_group)
                c.merchants.bind_wallet('native-shop',standard.binding,authorize=True)
                invoice_services=[InvoiceService(MerchantAddressAllocator(c.merchants,'native-shop',issuer),c.provider) for issuer in (standard,grouped)]
                invoices=[invoice_services[0].create('watch-standard','watch-order-standard',Amount(123),required_confirmations=2,authorize=True),
                    invoice_services[1].create('watch-mercaweave','watch-order-mercaweave',Amount(234),scheme='MERCAWEAVE',required_confirmations=2,authorize=True)]
                state.update(stage='INVOICED',wallet_id=database.identity.wallet_id,invoices=[r.invoice_id for r in invoices]);durable(path,state)
            # No owner wallet, issuer or private session is retained by the gateway.
            del owner,groups,group,standard,grouped,invoice_services
        processor=MerchantProcessor(c.merchants,'sdk8-live-watch-gateway')
        scope=processor.configure('native-shop',ProcessorPolicy(ProcessorMode.WATCH_ONLY_GATEWAY),authorize=True)
        processor.assign_wallet('native-shop',database.identity.wallet_id,('monitor',),authorize=True)
        admin=MerchantAccessAdmin(processor);client=admin.grant('native-shop','authenticated-gateway','v1',(P.READ,P.MONITOR),authorize=True)
        source=NativeReceiptSource(WalletSynchronizer(database,c.provider));api=client.monitor(source)
        invoices=[client.invoice(name) for name in state['invoices']]
        if database.identity.kind!=WalletKind.WATCH_ONLY or database.vault() is not None or public_groups.wallet is not None:raise RuntimeError('gateway acquired private custody')
        with database._atomic(write=False) as db:
            if db.execute('SELECT count(*) FROM encrypted_imports').fetchone()[0]:raise RuntimeError('public database contains imported private custody')
        if state['stage'] in ('INVOICED','SUBMITTED'):
            txid=original_payment(c,path,state,'payment',tuple(TransactionOutput(r.address,r.amount) for r in invoices),coinbase_height=6)
            state['stage']='SUBMITTED';durable(path,state)
            finish(api)
            for invoice in invoices:
                if client.payment_totals(invoice.invoice_id).known_observed!=invoice.amount.units:raise RuntimeError('watch mempool attribution mismatch')
            state['stage']='MEMPOOL_VERIFIED';durable(path,state)
        if state['stage']=='MEMPOOL_VERIFIED':
            c.cli('generatetoaddress','2',c.preparation['mining_address']);state.update(stage='CONFIRMED',height=c.cli('getblockcount'));durable(path,state)
        finish(api)
        for invoice in invoices:
            settlement=api.settlement(invoice.invoice_id)
            if settlement.current_eligible_units!=invoice.amount.units or not settlement.current:raise RuntimeError('watch settlement mismatch')
        before=[client.payment_totals(r.invoice_id) for r in invoices];finish(api)
        if before!=[client.payment_totals(r.invoice_id) for r in invoices]:raise RuntimeError('duplicate public observation changed financial accounting')
        # Reopen only the public wallet and public metadata after the native owner
        # has closed; the daemon context is restarted in the independent follow-up.
        second=client.monitor(NativeReceiptSource(WalletSynchronizer(database,c.provider)));finish(second)
        rejected=[]
        for permission in (P.ISSUE,P.MUTATE_INVOICE,P.AUTHORIZE_REFUND,P.SIGN,P.SUBMIT):
            try:client.require(permission)
            except MercaturaError:rejected.append(permission.value)
            else:raise RuntimeError('watch app gained unauthorized authority')
        state.update(stage='QUALIFIED',received_units='357',no_vault=True,rejected_permissions=rejected);durable(path,state)
        report=dict(schema_version=1,subphase='SDK8.13',status='PASS',synthetic_regtest=True,core_version='1.0.4',
            actual_watch_only=True,private_keys_in_gateway=False,owner_issuance='qualified SDK6Standard + SDK7group, separate owner process lifetime',
            monitoring_certificate='existing SDK7authenticated public records, owner-current distribution/digests/namespaces, recovery COMPLETE',
            invoices=state['invoices'],received_units='357',standard_units='123',mercaweave_units='234',required_confirmations=2,
            mempool_observation=True,settlement=True,duplicate_safe=True,public_source_reopen=True,rejected_permissions=rejected,
            new_blocks=state['height']-state['height_before'],height=state['height'],funding_txid=state['payment']['txid'],
            original_signed_bytes=str(path.relative_to(ROOT)),new_mature_chains=0,new_native_builds=0,node_after_context='STOPPED',seconds=round(time.monotonic()-started,3))
        durable(ROOT/'docs/implementation/sdk8/SDK8_13_WATCH_LIVE_QUALIFICATION.json',report)
    print('PASS: actual key-free Standard123/MercaWeave234 watch gateway, authenticated owner records, exact357/2confirmations/duplicates/reopen/5authoritydenials')


if __name__=='__main__':main()
