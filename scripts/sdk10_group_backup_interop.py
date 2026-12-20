#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python verification of Go group custody archives."""
import hashlib,json,sys
from dataclasses import replace
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.wallet.backup import restore_backup,create_backup,backup_freshness
from mercatura.wallet.independent_store import WalletDatabase,_encode
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_recovery import group_issuance_digest
from mercatura.wallet.group_records import GroupRecords,MonitoringCertificate
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.wallet.psbt import PSBTApproval
from mercatura.wallet.storage import WalletStateStore
from mercatura.wallet.recovery_state import recovery_state
from mercatura.transactions.group_psbt import GroupPSBT

directory=Path(sys.argv[1]).resolve();manifest=json.loads((directory/'manifest.json').read_text())
assert manifest['synthetic_owned_fixture_only'] is True
native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so')
profile=replace(network_parameters('regtest'),mercaweave_height=0)
password=manifest['password'].encode();checks=0
assert hashlib.sha256((directory/'go-group.backup').read_bytes()).hexdigest()==manifest['backup_sha256'];checks+=1
restored=restore_backup(directory/'go-group.backup',directory/'python-restored',password,profile,native=native,authorize=True);checks+=1
with WalletDatabase(restored/'wallet.sqlite') as database:
    assert _encode(database.identity)==manifest['identity'];checks+=1
    with database._atomic(write=False) as db:
        rows=tuple(db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses ORDER BY sequence'))
        state=recovery_state(db)
    assert len(rows)==193==len(manifest['addresses']);checks+=1
    for row,want in zip(rows,manifest['addresses']):
        assert row==(want['sequence'],want['record_id'],want['operation'],want['key_sequence'] or None,want['address'],bytes.fromhex(want['script']),want['origin']);checks+=1
    assert state['phase']=='RECONCILIATION_REQUIRED' and state['freshness']=='UNKNOWN' and state['issuance_evidence'] is None and state['financial_evidence'] is None;checks+=1
    assert backup_freshness(database)=='UNKNOWN';checks+=1
    with EncryptedWallet(database,native) as wallet:
        wallet.unlock(password);checks+=1
        groups=GroupManager(database,wallet=wallet);actual={g.record_id:g for g in groups.page(limit=128)}
        assert len(actual)==3;checks+=1
        for group in manifest['groups']:
            value=actual[group['record_id']]
            assert group_issuance_digest(groups,value)==group['issuance_digest'];checks+=1
        records=groups.public_records(authorize=True)
        assert records.encode()==(directory/'go-group.records').read_bytes();checks+=1
        certificate=MonitoringCertificate.parse((directory/'go-group.certificate').read_bytes())
        certificate.verify(records,native,trusted_commitment=bytes.fromhex(manifest['trusted_monitoring_commitment']));checks+=1
        ticket=PSBTApproval(manifest['psbt_operation'],manifest['psbt_claim'],manifest['unsigned_txid'])
        result=GroupWalletPSBT(groups,candidate_height=manifest['candidate_height']).result(ticket)
        limits=FeeLimits(Amount(30),FeeRate(1,100))
        assert result.finalize(native,profile,limits=limits,candidate_height=manifest['candidate_height']).hex()==manifest['signed_raw'];checks+=1
        assert WalletStateStore(database).signed_evidence(ticket.operation)[1].hex()==manifest['signed_raw'];checks+=1
        create_backup(wallet,directory/'python-group.backup',password,authorize=True);checks+=1
container=GroupPSBT.parse((directory/'go-group-signed.psbt').read_bytes())
assert container.finalize(native,profile,limits=FeeLimits(Amount(30),FeeRate(1,100)),candidate_height=manifest['candidate_height']).hex()==manifest['signed_raw'];checks+=1
print(json.dumps(dict(status='PASS',checks=checks,source='accepted unchanged Python',scope='actual Go authenticated group archive,193 permanent identities,original issuance/retirement digests,records MAC,independently pinned monitoring certificate,mixed PSBT/original bytes,recovery holds;reverse Python authenticated archive produced',reverse_backup_sha256=hashlib.sha256((directory/'python-group.backup').read_bytes()).hexdigest()),sort_keys=True))
