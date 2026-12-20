#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse accepted SDK9 inventories for actual Go group compositions."""
import copy,hashlib,json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
mapping={
'transactions.group_authorization.GroupDigests':'crypto.GroupDigests',
'transactions.group_authorization.grouped_digests':'crypto.GroupedDigests',
'transactions.group_authorization.attach_group_signatures':'mercaweave.AttachSignatures',
'transactions.group_authorization.verify_grouped':'crypto.VerifyGrouped',
'transactions.group_psbt.GroupPSBTInspection':'psbt.GroupInspection',
'transactions.group_psbt.GroupPSBT':'psbt.Container / ValidateGrouped / PreparedGrouped / InspectGrouped / FinalizeGrouped',
'transactions.group_psbt.prepare_group_psbt':'psbt.PrepareGrouped',
'transactions.mercaweave.GroupMember':'mercaweave.Member / NewMember',
'transactions.mercaweave.AuthorizationGroup':'mercaweave.AuthorizationGroup / NewAuthorizationGroup',
'transactions.mercaweave.UnsignedGroupTransaction':'mercaweave.Prepared / wallet.GroupPrepared (Standard PQ alternative)',
'transactions.mercaweave.group_manifest':'mercaweave.Manifest',
'transactions.mercaweave.construct_grouped':'mercaweave.Construct',
'wallet.group_addresses.GroupAddress':'wallet.GroupAddress',
'wallet.group_addresses.GroupAddressManager':'wallet.GroupAddressManager / NewGroupAddressManager',
'wallet.group_balances.GroupBalancePolicy':'wallet.GroupBalancePolicy',
'wallet.group_balances.GroupBalanceSnapshot':'wallet.GroupBalanceSnapshot',
'wallet.group_balances.GroupMonitor':'wallet.GroupMonitor / NewGroupMonitor (retains public storage/provider only)',
'wallet.group_consolidation.GroupConsolidationPolicy':'wallet.GroupConsolidationPolicy',
'wallet.group_consolidation.GroupConsolidationPreview':'wallet.GroupConsolidationPreview',
'wallet.group_consolidation.GroupConsolidationPlanner':'wallet.GroupConsolidationPlanner / NewGroupConsolidationPlanner',
'wallet.group_fees.GroupFundingPreview':'wallet.GroupFundingPreview',
'wallet.group_fees.FeeStrategyQuote':'wallet.FeeStrategyQuote',
'wallet.group_fees.GroupCostComparison':'wallet.GroupCostComparison',
'wallet.group_fees.compare_group_costs':'wallet.CompareGroupCosts',
'wallet.group_fees.fund_grouped':'wallet.FundGrouped',
'wallet.group_fees.verify_grouped_fees':'wallet.VerifyGroupedFees',
'wallet.group_fees.GroupFeePlanner':'wallet.GroupFeePlanner / NewGroupFeePlanner',
'wallet.group_psbt.GroupWalletPSBT':'wallet.GroupPSBTController / NewGroupPSBTController; shared sealed durable PSBT lifecycle',
'wallet.group_records.GroupEntry':'mercaweave.Entry / NewEntry',
'wallet.group_records.GroupRecords':'mercaweave.Records / NewRecords / ParseRecords',
'wallet.group_records.MonitoringCertificate':'mercaweave.MonitoringCertificate / NewMonitoringCertificate / ParseMonitoringCertificate',
'wallet.group_recovery.GroupRecoveryPolicy':'wallet.GroupRecoveryPolicy',
'wallet.group_recovery.group_issuance_digest':'wallet.GroupIssuanceDigest / GroupIssuanceDigestForFormat',
'wallet.group_recovery.GroupWalletRecovery':'wallet.GroupRecovery / NewGroupRecovery; shares standard/history/financial gates',
'wallet.group_schema.migrate_addresses':'wallet.CreateDatabase / OpenDatabase; existing frozen in-process historical migrations and permanent group member ownership',
'wallet.group_selection.GroupSelectionPolicy':'wallet.GroupSelectionPolicy',
'wallet.group_selection.GroupInput':'wallet.GroupInput',
'wallet.group_selection.selection_metrics':'wallet.GroupSelectionPlan.Metrics',
'wallet.group_selection.GroupSelectionPlan':'wallet.GroupSelectionPlan',
'wallet.group_selection.GroupCoinSelector':'wallet.GroupCoinSelector / NewGroupCoinSelector',
'wallet.group_signing.owned_group_key':'wallet.GroupSigner / GroupPSBTController; private scoped native key/nonce/vault ownership validation',
'wallet.group_signing.GroupWalletSigner':'wallet.GroupSigner / NewGroupSigner; shared SigningStore/StateStore/Submitter lifecycle',
'wallet.group_storage.StoredGroup':'wallet.StoredGroup',
'wallet.group_storage.GroupStore':'wallet.GroupManager / GroupAddressManager / GroupRecovery; private atomic storage operations, no public bypass',
'wallet.groups.GroupPolicy':'wallet.GroupPolicy',
'wallet.groups.WalletGroup':'wallet.WalletGroup',
'wallet.groups.GroupManager':'wallet.GroupManager / NewGroupManager',
}
classes={
'transactions.group_psbt.GroupPSBT':('psbt.Container',{'prepared':'psbt.Container.PreparedGrouped','inspect':'psbt.Container.InspectGrouped','finalize':'psbt.Container.FinalizeGrouped'}),
'wallet.group_addresses.GroupAddress':('wallet.GroupAddress',{}),
'wallet.group_addresses.GroupAddressManager':('wallet.GroupAddressManager',{}),
'wallet.group_balances.GroupMonitor':('wallet.GroupMonitor',{}),
'wallet.group_consolidation.GroupConsolidationPlanner':('wallet.GroupConsolidationPlanner',{}),
'wallet.group_fees.GroupCostComparison':('wallet.GroupCostComparison',{}),
'wallet.group_fees.GroupFeePlanner':('wallet.GroupFeePlanner',{}),
'wallet.group_records.GroupEntry':('mercaweave.Entry',{}),
'wallet.group_records.GroupRecords':('mercaweave.Records',{'parse':'mercaweave.ParseRecords'}),
'wallet.group_records.MonitoringCertificate':('mercaweave.MonitoringCertificate',{'parse':'mercaweave.ParseMonitoringCertificate'}),
'wallet.group_recovery.GroupWalletRecovery':('wallet.GroupRecovery',{}),
'wallet.group_selection.GroupSelectionPlan':('wallet.GroupSelectionPlan',{}),
'wallet.group_selection.GroupCoinSelector':('wallet.GroupCoinSelector',{}),
'wallet.groups.WalletGroup':('wallet.WalletGroup',{'record_id':'wallet.WalletGroup.RecordID'}),
'wallet.groups.GroupManager':('wallet.GroupManager',{}),
}
def camel(s):return ''.join(v.capitalize()for v in s.split('_')).replace('Psbt','PSBT')
def main():
 cap=json.loads((D/'SDK10_CAPABILITY_MAP.json').read_text());api=json.loads((D/'SDK10_API_INVENTORY.json').read_text())
 names={e['package'].removeprefix('sdk/go/').replace('/','.')+'.'+e['name'].replace('*','')for e in api['entries']}
 mapped=[]
 for original in cap['entries']:
  key=original['python'].removeprefix('mercatura.')
  if key not in mapping:continue
  assert sha(ROOT/original['python_source'])==original['python_source_sha256']
  for source,digest in original['typescript_sources'].items():assert sha(ROOT/source)==digest
  original.update(go_interface=mapping[key],go_status='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10',tests=['SDK10_10_QUALIFICATION.json'],observable_behavior='Independent opaque MercaWeave/mixed custody,permanent distribution/retirement,bounded selection/fees/monitoring,one-time signing/offline PSBT,original submission,authenticated backup and separately attested recovery. See exact class/method mapping and qualification.',limitations=['Qualified Linux development baseline only','No simultaneous live cross-language SQLite access','Bounded portable export4096records; full backups preserve larger ownership','No universal savings/finality guarantee','Explicit Python-v1/TypeScript-v1 recovery attestation digest grammar; accepted reference default digests differ'])
  mapped.append(copy.deepcopy(original))
 assert len(mapped)==len(mapping),(len(mapped),len(mapping))
 methods=[]
 for original in json.loads((ROOT/'docs/implementation/sdk9/SDK9_METHOD_COMPATIBILITY.json').read_text())['entries']:
  key=original['python'].removeprefix('mercatura.')
  if key not in classes:continue
  receiver,overrides=classes[key];original.update(go_interface=mapping[key],go_status='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10',evidence=['SDK10_10_QUALIFICATION.json'])
  for method in original['methods']:
   op=method['python_method'];target=overrides.get(op,receiver+'.'+camel(op));assert target in names,(key,op,target)
   method.update(go_equivalent=target,go_status='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10',evidence=['SDK10_10_QUALIFICATION.json'])
  methods.append(copy.deepcopy(original))
 assert len(methods)==len(classes),(len(methods),len(classes))
 by_class={v['python']:v for v in methods}
 for original in cap['method_classes']:
  if original['python'] in by_class:original.update(copy.deepcopy(by_class[original['python']]))
 write(D/'SDK10_CAPABILITY_MAP.json',cap)
 write(D/'SDK10_10_INTERFACE_MAP.json',dict(schema_version=1,status='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10',declarations=mapped,classes=methods,mapped_declarations=len(mapped),qualified_methods=sum(len(c['methods'])for c in methods),public_surface='Idiomatic composed controllers. No arbitrary financial mutation, independent cryptographic engine, database backend or generic private callback introduced.',additional_compatibility='SDK10-GROUP-INTEROP-001 explicit named reference recovery attestation grammars; exact original source evidence retained',exchange_group_optimizer='Remains SDK10.11; intentionally excluded from wallet phase projection'))
 print('PASS mapped',len(mapped),'declarations and',sum(len(c['methods'])for c in methods),'accepted public methods; no acceptance inferred from inventory counts')
if __name__=='__main__':main()
