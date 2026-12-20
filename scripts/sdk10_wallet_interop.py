#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python verification of actual Go portable artifacts.

All credentials/seeds belong to public synthetic local fixtures. No Core access,
production data, live database sharing or Go runtime Python dependency exists.
"""
import hashlib,json,sys
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.wallet.backup import restore_backup,create_backup,backup_freshness
from mercatura.wallet.independent_store import WalletDatabase,_encode
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.psbt import WalletPSBT,PSBTApproval
from mercatura.wallet.storage import WalletStateStore
from mercatura.wallet.recovery_state import recovery_state
from mercatura.transactions.psbt import StandardPSBT
from mercatura.errors import WalletError
root=Path(__file__).resolve().parents[1];directory=Path(sys.argv[1]).resolve();manifest=json.loads((directory/'manifest.json').read_text());profile=network_parameters('regtest');native=NativeLibrary(root/'build/sdk7-native-install/lib/libmercatura.so.1.0.0');password=manifest['password'].encode('utf-8');checks=0
assert hashlib.sha256((directory/'go.backup').read_bytes()).hexdigest()==manifest['backup_sha256'];checks+=1
restored=restore_backup(directory/'go.backup',directory/'python-restored',password,profile,native=native,authorize=True);checks+=1
with WalletDatabase(restored/'wallet.sqlite')as database:
 assert _encode(database.identity)==manifest['identity'];checks+=1
 with database._atomic(write=False)as db:
  rows=tuple(db.execute('SELECT sequence,record_id,operation,address,script,origin FROM wallet_addresses ORDER BY sequence'))
  state=recovery_state(db);assert state['phase']=='RECONCILIATION_REQUIRED' and state['freshness']=='UNKNOWN' and state['issuance_evidence']is None and state['financial_evidence']is None;checks+=1
 for row,expected in zip(rows,manifest['addresses']):
  assert row==(expected['sequence'],expected['record_id'],expected['operation'],expected['address'],bytes.fromhex(expected['script']),expected['origin']);checks+=1
 assert len(rows)==len(manifest['addresses']);assert backup_freshness(database)=='UNKNOWN';checks+=2
 with EncryptedWallet(database,native)as wallet:
  wallet.unlock(password);checks+=1
  ticket=PSBTApproval(manifest['psbt_operation'],manifest['psbt_claim'],manifest['unsigned_txid']);controller=WalletPSBT(database,wallet=wallet);result=controller.result(ticket)
  assert result.finalize(native,profile,limits=FeeLimits(Amount(100),FeeRate(1,100))).hex()==manifest['signed_raw'];checks+=1
  evidence=WalletStateStore(database).signed_evidence(ticket.operation);assert evidence[1].hex()==manifest['signed_raw'];checks+=1
  receipt=create_backup(wallet,directory/'python.backup',password,authorize=True);checks+=1
seed,metadata=native.import_portable((directory/'go.pqseed').read_bytes(),profile.genesis_bytes,format=1)
with seed:
 assert metadata==(0,3,1);checks+=1
 secret,public=seed.derive_standard(profile.genesis_bytes,0,0,0)
 with secret,public:assert public.standard_commitment().hex()==manifest['root_commitment'];checks+=1
child,_=native.import_portable((directory/'go.pqkey').read_bytes(),profile.genesis_bytes,format=2)
with child:
 secret,public=child.keypair()
 with secret,public:assert b'\x52\x20'+public.standard_commitment()==bytes.fromhex(manifest['addresses'][-1]['script']);checks+=1
psbt=StandardPSBT.parse((directory/'go-signed.psbt').read_bytes());assert psbt.finalize(native,profile,limits=FeeLimits(Amount(100),FeeRate(1,100))).hex()==manifest['signed_raw'];checks+=1
print(json.dumps(dict(status='PASS',checks=checks,source='accepted unchanged Python',scope='actual Go full encrypted archive, ownership, recovery holds, signed PSBT and portable seed/child interchange; reverse authenticated Python archive produced',python_backup_sha256=hashlib.sha256((directory/'python.backup').read_bytes()).hexdigest()),sort_keys=True))
