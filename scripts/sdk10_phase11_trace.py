#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse accepted reference inventories; inventory presence is not qualification."""
import copy,hashlib,json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def camel(s):return ''.join(w[:1].upper()+w[1:]for w in s.split('_'))
renames={'AccountingOperation':'FinancialRecord','AddressAllocation':'Allocation','ExchangeIdentity':'Identity','ExchangePolicy':'Policy','NodeObservation':'NodeObservation','ExchangeStore':'Store','SQLiteExchangeStore':'Store','ExecutionControl':'ExecutionController','ExternalApprovalPolicy':'ApprovalPolicy'}
composed={
 'exchange.fees.approved_fee_policy':'exchange.AccountingService.Fees / WithdrawalService.Authorize; private approvedFeePolicy with exact legacy interpretation',
 'exchange.fees.customer_debit_limit':'exchange.FeePolicy.CustomerDebitLimit',
 'exchange.fees.charge_summary':'exchange.AccountingService.Fees / ChargeSummary.Record',
 'exchange.fees.compare_fee_outcomes':'exchange.CompareFeeQuotes / CompareFeeMeasurements; bounded specific structures only',
 'exchange.history.initial_history':'exchange.Store.BeginHistory; accepted normalized initial history and checksum',
 'exchange.history.validate_history':'exchange.Store.HistoryState / HistorySave; private exact history grammar and digest',
 'exchange.history.WalletHistoryPager':'exchange.DepositMonitor.Poll / Store.HistoryState / Store.HistoryPage; private bounded advanceHistory composes durable lease/CAS/source audit',
 'exchange.models.identifier':'exchange.NewIdentity / Store methods and all operation constructors; private exact identifier validator',
 'exchange.models.canonical':'exchange.Canonical',
 'exchange.models.network_scope':'exchange.NetworkScope',
 'exchange.reconciliation.contribution':'exchange.Store.AdvanceSourceReconciliation; private validated immutable contribution and exact totals',
 'exchange.reconciliation.SourceReconciliation':'exchange.Store.BeginSourceReconciliation / AdvanceSourceReconciliation / SourceReconciliationState',
 'exchange.selection.economical_inputs':'exchange.MercaWeaveOptimizer.PlanInputs / BatchWithdrawalService.Reserve; private bounded economic selection',
 'exchange.selection.measure_authorization':'exchange.MeasureAuthorization',
 'exchange.fees.proportional_allocation':'exchange.ProportionalAllocation',
 'exchange.fees.allocate_network_fee':'exchange.AllocateNetworkFee',
 'exchange.accounting.AccountingOperation':'exchange.FinancialRecord / Store.FinancialOperation; immutable decoded records',
 'exchange.models.Operation':'exchange.Operation / Store.Operation; immutable decoded records',
 'exchange.__init__.Exchange':'exchange.Exchange / NewExchange / OpenExchange',
}
overrides={
 'Exchange':{'open':['OpenExchange'],'observe_async':['Exchange.Observe']},
 'FinancialRecord':{'from_row':['Store.FinancialOperation']},
 'Operation':{'from_row':['Store.Operation']},
 'ReconciliationReport':{'to_json':['ReconciliationReport.JSON']},
 'FeePolicy':{'to_dict':['FeePolicy.Record']},
 'DepositMonitor':{'event_identity':['DepositEventIdentity'],'poll_async':['DepositMonitor.Poll']},
 'OperationalSnapshot':{'to_dict':['OperationalSnapshot.Record'],'to_json':['OperationalSnapshot.JSON']},
 'OperationalMonitor':{'collect_async':['OperationalMonitor.Collect']},
 'ConfirmationPolicy':{'to_dict':['ConfirmationPolicy.Record']},
 'TreasuryEnvelope':{'to_dict':['TreasuryEnvelope.Record'],'to_json':['TreasuryEnvelope.JSON'],'from_json':['ParseTreasuryEnvelope']},
 'OfflineCustodyManifest':{'to_dict':['OfflineCustodyManifest.Record']},
 'Store':{'record_settlements':['Store.AdvanceSettlementWork'],'verify_withdrawal_claim':['WithdrawalService.Claim','WithdrawalService.Reserve','WithdrawalService.Reconcile']},
 'WalletHistoryPager':{'advance':['DepositMonitor.Poll','Store.HistoryPage']},
 'SourceReconciliation':{'advance':['Store.AdvanceSourceReconciliation'],'state':['Store.SourceReconciliationState']},
 'BatchWithdrawalService':{'validate':['WithdrawalService.Validate'],'broadcast':['WithdrawalService.Broadcast']},
 'ConsolidationService':{'claim':['WithdrawalService.Claim'],'validate':['WithdrawalService.Validate']},
}
def main():
 api=json.loads((ROOT/'.qualification/sdk10/exchange/PUBLIC_API_SYNTAX.json').read_text())
 names={v['name'].replace('*','')for v in api['entries']if v['package']=='sdk/go/exchange'}
 for name,methods in {'IdempotentLedgerConsumer':['Accept'],'ApprovalPolicy':['Approvers'],'BackupVerifier':['Preflight','Verify']}.items():
  assert name in names
  for method in methods:names.add(name+'.'+method)
 cap=json.loads((D/'SDK10_CAPABILITY_MAP.json').read_text());mapped=[]
 for original in cap['entries']:
  if not original['python'].startswith('mercatura.exchange.'):continue
  key=original['python'].removeprefix('mercatura.');name=key.rsplit('.',1)[1];target=renames.get(name,name)
  go=composed.get(key,'exchange.'+target)
  if key not in composed:assert target in names,(key,target)
  assert sha(ROOT/original['python_source'])==original['python_source_sha256']
  for source,digest in original['typescript_sources'].items():assert sha(ROOT/source)==digest
  original.update(go_interface=go,go_status='IMPLEMENTED_UNACCEPTED_SDK10.11',tests=['SDK10_11_QUALIFICATION.json'],observable_behavior='Scoped explicit exchange controllers, complete bounded normalized history, immutable ownership/claims/original bytes, exact accounting and fees, independent readiness, original-only reconciliation, MercaWeave/shared group selection, offline custody handoff, durable events and operational fencing. See class method mapping; presence is not acceptance.',limitations=['Qualified Linux development baseline only','No live SQLite cross-language sharing','Core internal wallet history processing cost remains inherited','No universal savings/finality or SDK-executed external ledger effects','Go receipt review is an explicit additional bounded recovery interface'])
  mapped.append(copy.deepcopy(original))
 classes=[]
 for original in json.loads((ROOT/'docs/implementation/sdk9/SDK9_METHOD_COMPATIBILITY.json').read_text())['entries']:
  if not original['python'].startswith('mercatura.exchange.'):continue
  name=original['python'].rsplit('.',1)[1];receiver=renames.get(name,name)
  original.update(go_interface=composed.get(original['python'].removeprefix('mercatura.'),'exchange.'+receiver),go_status='IMPLEMENTED_UNACCEPTED_SDK10.11',evidence=['SDK10_11_QUALIFICATION.json'])
  for method in original['methods']:
   op=method['python_method'];targets=overrides.get(receiver,{}).get(op,[receiver+'.'+camel(op)])
   for target in targets:assert target in names,(name,op,target)
   method.update(go_equivalent=['exchange.'+v for v in targets],go_status='IMPLEMENTED_UNACCEPTED_SDK10.11',evidence=['SDK10_11_QUALIFICATION.json'],composition='Context-aware synchronous operation; caller owns goroutines for async equivalents. Storage/provider guards stay private where Go composes a complete public controller.')
  classes.append(copy.deepcopy(original))
 by_class={v['python']:v for v in classes}
 for original in cap['method_classes']:
  if original['python']in by_class:original.update(copy.deepcopy(by_class[original['python']]))
 write(D/'SDK10_CAPABILITY_MAP.json',cap)
 write(D/'SDK10_11_INTERFACE_MAP.json',dict(schema_version=1,status='IMPLEMENTED_UNACCEPTED_SDK10.11',declarations=mapped,classes=classes,mapped_declarations=len(mapped),mapped_class_methods=sum(len(v['methods'])for v in classes),unique_provider_operations=102,provider_compositions={'record_settlements':'Store.AdvanceSettlementWork applies the immutable bound confirmation policy atomically; no arbitrary caller callback can declare eligibility','verify_withdrawal_claim':'private withdrawalOwner is checked in each atomic transition and public controller'},additional_interface='AccountingService.ReconcileCreditReceipts explicitly reviews unchanged original external effects under independent complete revision-fenced evidence; no external ledger invocation',evidence_policy='Actual tests and input hashes in qualification report determine acceptance; this inventory alone proves no functionality'))
 print('PASS',len(mapped),'reference declarations;',sum(len(v['methods'])for v in classes),'class methods; SDK10.11 remains unaccepted')
if __name__=='__main__':main()
