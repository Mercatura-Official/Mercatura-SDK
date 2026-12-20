#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Project accepted SDK9 inventories onto qualified Go wallet compositions.

This records actual interfaces rather than synthesizing acceptance from counts.
Private helpers are mapped to the public controller that enforces their contract.
"""
import copy,hashlib,json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,value):p.write_text(json.dumps(value,indent=2)+'\n')
declarations={
 'wallet.addresses.WalletAddress':'wallet.AddressRecord',
 'wallet.addresses.AddressManager':'wallet.AddressManager / NewAddressManager',
 'wallet.backup.BackupPolicy':'wallet.BackupPolicy',
 'wallet.backup.BackupReceipt':'wallet.BackupReceipt',
 'wallet.backup.storage_errors':'Structured SQLite/native error translation composed by wallet.CreateBackup / RestoreBackup',
 'wallet.backup.create_backup':'wallet.CreateBackup / CreateWatchOnlyBackup',
 'wallet.backup.restore_backup':'wallet.RestoreBackup',
 'wallet.backup.backup_freshness':'wallet.BackupFreshness',
 'wallet.balance_ledger.totals':'wallet.Synchronizer.Balances; private bounded exact ledger helpers',
 'wallet.balance_ledger.contributions':'wallet.StateStore.ObserveOutput / Synchronizer.Step; exact ledger contributions',
 'wallet.balance_ledger.refresh_output_bucket':'wallet.StateStore.ObserveOutput / Synchronizer.Step; atomic indexed ledger deltas',
 'wallet.checkpoint_integrity.digest':'wallet.StateStore.Checkpoint / Synchronizer.Step; private frozen cursor digest',
 'wallet.checkpoint_integrity.record':'wallet.StateStore.SaveCheckpoint / Synchronizer.Step; private cursor integrity records',
 'wallet.checkpoint_integrity.verify':'wallet.StateStore.Checkpoint / Synchronizer.Step; private cursor verification',
 'wallet.encryption.custody_context':'wallet.CustodyContext',
 'wallet.encryption.EncryptedWallet':'wallet.Encrypted / CreateEncrypted / OpenEncrypted',
 'wallet.fees.dust_threshold':'wallet.DustThreshold',
 'wallet.fees.FundingPreview':'wallet.FundingPreview',
 'wallet.fees.fund_standard':'wallet.FundStandard',
 'wallet.fees.verify_signed_fees':'wallet.VerifySignedFees',
 'wallet.fees.WalletFeePlanner':'wallet.FeePlanner / NewFeePlanner',
 'wallet.independent.SessionReadiness':'wallet.SessionReadiness',
 'wallet.independent.WalletSession':'wallet.Session / CreateSession / OpenSession',
 'wallet.independent_store.WalletDatabase':'wallet.Database / CreateDatabase / OpenDatabase / Database.OpenSession',
 'wallet.keys.coordinate':'Checked uint32 derivation fields and branch validation at KeyManager/AddressManager boundaries',
 'wallet.keys.operation_id':'Permanent operation identifier validation at wallet controller/store boundaries',
 'wallet.keys.PublicKeyRecord':'wallet.KeyRecord; scoped Standard PQ scheme, copied public data',
 'wallet.keys.KeyManager':'wallet.KeyManager / NewKeyManager',
 'wallet.psbt.PSBTApproval':'wallet.PSBTApproval',
 'wallet.psbt.prepare_psbt':'psbt.PrepareStandard',
 'wallet.psbt.WalletPSBT':'wallet.PSBTController / NewPSBTController',
 'wallet.recovery.export_seed_record':'wallet.ExportSeedRecord',
 'wallet.recovery.export_private_record':'wallet.ExportPrivateRecord',
 'wallet.recovery.restore_portable':'wallet.RestorePortable',
 'wallet.recovery.RecoveryProgress':'wallet.RecoveryProgress',
 'wallet.recovery.WalletRecovery':'wallet.Recovery / NewRecovery',
 'wallet.recovery_state.recovery_state':'wallet.Recovery / StateStore.Checkpoint; private checked recovery state',
 'wallet.recovery_state.recovery_held':'wallet.Session.Readiness / Synchronizer.Balances / Recovery.Step; independent fail-closed gates',
 'wallet.recovery_state.require_issuance':'wallet.AddressManager / KeyManager / PSBTController / Recovery; private issuance guard',
 'wallet.recovery_state.initialize_recovery':'wallet.RestoreBackup / RestorePortable; private held restoration initialization',
 'wallet.selection.SelectionPolicy':'wallet.SelectionPolicy',
 'wallet.selection.SelectionPlan':'wallet.SelectionPlan',
 'wallet.selection.InputReservation':'wallet.InputReservation',
 'wallet.selection.WalletCoinSelector':'wallet.CoinSelector / NewCoinSelector',
 'wallet.signing.SignedPayment':'wallet.SignedPayment',
 'wallet.signing.owned_standard_key':'wallet.StandardSigner / PSBTController; private scoped native key ownership validation',
 'wallet.signing.StandardWalletSigner':'wallet.StandardSigner / NewStandardSigner',
 'wallet.signing_store.approval_envelope':'wallet.ApprovalEnvelope',
 'wallet.signing_store.ApprovedConstruction':'wallet.ApprovedConstruction',
 'wallet.signing_store.WalletSigningStore':'wallet.SigningStore / NewSigningStore; private mutation composed by StandardSigner',
 'wallet.storage.identifier':'Checked wallet.StateStore permanent identifier boundaries',
 'wallet.storage.OutputObservation':'wallet.OutputObservation / NewOutputObservation',
 'wallet.storage.StoredOutput':'wallet.StoredOutput',
 'wallet.storage.StoredOperation':'wallet.StoredOperation',
 'wallet.storage.WalletStateStore':'wallet.StateStore / NewStateStore',
 'wallet.submission.SubmissionStatus':'wallet.SubmissionStatus',
 'wallet.submission.WalletSubmitter':'wallet.Submitter / NewSubmitter',
 'wallet.sync.SyncPolicy':'wallet.SyncPolicy',
 'wallet.sync.SyncProgress':'wallet.SyncProgress',
 'wallet.sync.BalanceSnapshot':'wallet.BalanceSnapshot',
 'wallet.sync.WalletSynchronizer':'wallet.Synchronizer / NewSynchronizer',
 'wallet.sync_recovery.reorg_step':'wallet.Synchronizer.Step; bounded durable reorganization phases',
 'transactions.authorization.standard_auth_digest':'crypto.NewStandardAuthorization / StandardAuthorization.Digest',
 'transactions.independent.TransactionResources':'transactions.TransactionResources / NewTransactionResources (immutable wire resources)',
 'transactions.independent.UnsignedStandardTransaction':'transactions.PreparedStandard',
 'transactions.independent.construct_standard':'transactions.ConstructStandard',
 'transactions.psbt.StandardPSBT':'psbt.Container / New / Parse / ParseBytes / PrepareStandard / FinalizeStandard',
 'transactions.psbt.verify_psbt_signatures':'psbt.Container.VerifySuppliedStandard',
}
for name in ['ProviderPolicy','ProviderStatus','BlockCursor','HeaderPage','Availability','TransactionEvidence','PreviousOutputEvidence','MempoolSnapshot','BlockchainProvider','BlockData','CoreBlockchainProvider']:
 declarations['wallet.provider.'+name]='wallet.'+name
classes={
 'wallet.addresses.AddressManager':('AddressManager',{}),
 'wallet.encryption.EncryptedWallet':('Encrypted',{'create':'wallet.CreateEncrypted','imported_seed':'wallet.ExportPrivateRecord (explicit export consent) + native.ImportPortable for caller-owned opaque operations; internal signing uses private scoped withImported'}),
 'wallet.fees.WalletFeePlanner':('FeePlanner',{}),
 'wallet.independent.WalletSession':('Session',{'create':'wallet.CreateSession / OpenSession'}),
 'wallet.independent_store.WalletDatabase':('Database',{}),
 'wallet.keys.PublicKeyRecord':('KeyRecord',{'scheme':'wallet.KeyRecord is Standard PQ by KeyManager/Database contract; addresses.StandardPQ supplies exact stable scheme value'}),
 'wallet.keys.KeyManager':('KeyManager',{}),
 'wallet.provider.ProviderStatus':('ProviderStatus',{}),
 'wallet.provider.BlockchainProvider':('BlockchainProvider',{}),
 'wallet.provider.BlockData':('BlockData',{}),
 'wallet.provider.CoreBlockchainProvider':('CoreBlockchainProvider',{}),
 'wallet.psbt.WalletPSBT':('PSBTController',{}),
 'wallet.recovery.WalletRecovery':('Recovery',{}),
 'wallet.selection.SelectionPlan':('SelectionPlan',{}),
 'wallet.selection.WalletCoinSelector':('CoinSelector',{}),
 'wallet.signing.StandardWalletSigner':('StandardSigner',{}),
 'wallet.signing_store.WalletSigningStore':('SigningStore',{'retain_request':'wallet.StandardSigner.Approve; private SigningStore.retainRequest','complete_reservation':'wallet.StandardSigner.Approve; private SigningStore.completeReservation','begin_signing':'wallet.StandardSigner.Sign; private SigningStore.beginSigning under custody and one-time claim'}),
 'wallet.storage.WalletStateStore':('StateStore',{}),
 'wallet.submission.WalletSubmitter':('Submitter',{}),
 'wallet.sync.WalletSynchronizer':('Synchronizer',{}),
 'transactions.independent.TransactionResources':('transactions.TransactionResources',{'validate':'transactions.TransactionResources.Validate (alias of wire.TransactionResources.Validate)'}),
 'transactions.psbt.StandardPSBT':('psbt.Container',{'parse':'psbt.Parse / ParseBytes','encode':'psbt.Container.Bytes / Encoded','unsigned':'psbt.Container.Unsigned','merge':'psbt.Container.Merge','previous_outputs':'psbt.Container.PreviousOutputs','finalize':'psbt.Container.FinalizeStandard'}),
}
renames={'storage_status':'StorageStatus','operation_id':'OperationID'}
def camel(s):return ''.join(v.capitalize()for v in s.split('_')).replace('Psbt','PSBT')
def main():
 capability=json.loads((D/'SDK10_CAPABILITY_MAP.json').read_text())
 api=json.loads((D/'SDK10_API_INVENTORY.json').read_text())
 names={e['package'].removeprefix('sdk/go/').replace('/','.')+'.'+e['name'].replace('*','')for e in api['entries']}
 evidence=['SDK10_9_QUALIFICATION.json']
 mapped=[];seen=set()
 for original in capability['entries']:
  key=original['python'].removeprefix('mercatura.')
  if key not in declarations:continue
  assert sha(ROOT/original['python_source'])==original['python_source_sha256']
  for source,digest in original['typescript_sources'].items():assert sha(ROOT/source)==digest
  original.update(go_interface=declarations[key],go_status='QUALIFIED_PENDING_SYNC_SDK10.9',tests=evidence,observable_behavior='Concrete independent Standard PQ custody/discovery/signing/PSBT/submission/recovery; native established engine, durable original evidence and separate readiness. See per-class/method mapping and owned qualification.',limitations=['No direct simultaneous live cross-language SQLite access; portable authenticated formats qualified','MercaWeave-specific group orchestration remains SDK10.10'] if key.startswith('wallet.') else [])
  mapped.append(copy.deepcopy(original));seen.add(key)
 assert seen==set(declarations),set(declarations)-seen
 methodClasses=[]
 for original in capability['method_classes']:
  key=original['python'].removeprefix('mercatura.')
  if key not in classes:continue
  receiver,overrides=classes[key]
  package='wallet'
  if '.'in receiver:package,receiver=receiver.split('.')
  original.update(go_interface=declarations[key],go_status='QUALIFIED_PENDING_SYNC_SDK10.9',evidence=evidence)
  for method in original['methods']:
   operation=method['python_method'];target=overrides.get(operation,package+'.'+receiver+'.'+renames.get(operation,camel(operation)))
   if operation not in overrides:
    assert target in names or receiver=='BlockchainProvider',(key,operation,target)
   method.update(go_equivalent=target,go_status='QUALIFIED_PENDING_SYNC_SDK10.9',evidence=evidence)
  methodClasses.append(copy.deepcopy(original))
 assert len(methodClasses)==len(classes),(len(methodClasses),len(classes))
 write(D/'SDK10_CAPABILITY_MAP.json',capability)
 write(D/'SDK10_9_INTERFACE_MAP.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNC_SDK10.9',declarations=mapped,classes=methodClasses,mapped_declarations=len(mapped),qualified_methods=sum(len(c['methods'])for c in methodClasses),public_surface='Idiomatic public controllers and composed private safety boundaries; no arbitrary financial mutation/callback API introduced',sealed_interfaces=['transactions.Journal.LeaseOwned requires unconstructible external internal/journalaccess.Permit; SDK-composed completed-evidence lifetime only','rpc.Client.ExecuteControlled retains internal authorization permit restriction'],scope='Standard PQ equivalent observable behavior, explicit plaintext portable export only with consent; separate group/integration/event gates remain open'))
 print('PASS mapped',len(mapped),'declarations and',sum(len(c['methods'])for c in methodClasses),'accepted methods without rediscovery')
if __name__=='__main__':main()
