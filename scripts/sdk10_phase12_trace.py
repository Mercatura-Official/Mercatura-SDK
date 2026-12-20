#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse accepted SDK9 merchant inventories; composed interfaces require tests."""
import copy,hashlib,json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def camel(s):return ''.join(w[:1].upper()+w[1:]for w in s.split('_'))
renames={'IndependentMerchantIssuer':'IndependentIssuer','RPCMerchantIssuer':'RPCIssuer','WatchOnlyMerchantIssuer':'WatchOnlyIssuer','MerchantAddressAllocator':'AddressAllocator','MerchantPermission':'Permission','MerchantAccessAdmin':'AccessAdmin','MerchantClient':'Client','MerchantInvoiceAPI':'InvoiceAPI','MerchantMonitorAPI':'MonitorAPI','MerchantEventsAPI':'EventsAPI','MerchantFinanceAPI':'FinanceAPI','MerchantConsolidationPreview':'ConsolidationPreview','MerchantConsolidation':'Consolidation','IndependentMerchantConsolidation':'IndependentConsolidation','MerchantEvent':'Event','MerchantEventStream':'EventStream','InvoicePaymentHandling':'PaymentHandling','InvoiceHandlingPolicy':'HandlingPolicy','MerchantPaymentMonitor':'PaymentMonitor','MerchantProcessor':'Processor','MerchantScope':'Scope','MerchantSettlement':'Settlement','MerchantSettlementEngine':'SettlementEngine','MerchantWalletBinding':'WalletBinding','MerchantAllocation':'Allocation','MerchantStore':'Store','MerchantFinancialOperation':'FinancialOperation','MerchantPayouts':'Payouts','MerchantColdTreasury':'ColdTreasury','merchant_custody_identity':'CustodyIdentity','parse_payment_uri':'ParsePaymentURI'}
overrides={
 'Client':{'issuer':['NewInvoiceAPI'],'monitor':['NewMonitorAPI'],'events':['NewEventsAPI'],'finance':['NewRefundAPI','NewFinanceAPI']},
 'InvoiceFunding':{'remaining_requested_units':['InvoiceFunding.RemainingRequested'],'excess_units':['InvoiceFunding.Excess']},
 'EventStream':{'identity':['EventIdentity']},
 'Scope':{'events':['Scope.MerchantID','EventIdentity','NewEventStream','NewEventsAPI']},
 'RefundService':{'get_refund':['RefundService.Get']},
 'PaymentURI':{'qr_payload':['PaymentURI.QRPayload']},
 'Payouts':{'authorize_payout':['Payouts.Authorize']},
 'FinanceAPI':{'preview':['RefundAPI.Preview','FinanceAPI.PayoutPreview','FinanceAPI.ConsolidationPreview'],'balance':['RefundAPI.Balance','FinanceAPI.PayoutBalance'],'get':['RefundAPI.Get','FinanceAPI.Get'],'authorize_refund':['RefundAPI.Authorize']},
}
for name in ('IndependentIssuer','RPCIssuer','WatchOnlyIssuer'):overrides[name]={'check_binding':['NewAddressAllocator',name+'.Binding',name+'.Context',name+'.Issue',name+'.Recover']}
for name in ('NativeReceiptSource','CoreReceiptSource'):
 overrides[name]={method:['NewPaymentMonitor','PaymentMonitor.Step','SettlementEngine.Step']for method in ('events','event_observation','event_proof','acknowledge','invoice_page')}
for method in ('claim','reserve','construct','fund','sign','validate','broadcast','reconcile','cancel','recover_submission'):
 overrides['FinanceAPI'][method]=['RefundAPI.'+camel(method),'FinanceAPI.Pipeline','ScopedOperationAPI.'+camel(method)]

def main():
 api=json.loads((ROOT/'.qualification/sdk10/merchant/PUBLIC_API_SYNTAX.json').read_text());names={v['name'].replace('*','')for v in api['entries']if v['package']=='sdk/go/merchant'}
 renderer=next(v for v in api['entries']if v['package']=='sdk/go/merchant'and v['name']=='QRRenderer');assert 'Render('in renderer['declaration'];names.add('QRRenderer.Render')
 cap=json.loads((D/'SDK10_CAPABILITY_MAP.json').read_text());declarations=[]
 for original in cap['entries']:
  key=original['python']
  if not key.startswith('mercatura.merchant.')or'.webhook'in key:continue
  target=renames.get(key.rsplit('.',1)[1],key.rsplit('.',1)[1]);go='merchant.'+target
  if target=='update_activity':go='merchant.PaymentMonitor.Step / SettlementEngine.Step; private atomic receipt/activity extension';assert 'PaymentMonitor.Step'in names
  else:assert target in names,(key,target)
  assert sha(ROOT/original['python_source'])==original['python_source_sha256']
  for source,digest in original['typescript_sources'].items():assert sha(ROOT/source)==digest
  original.update(go_interface=go,go_status='IMPLEMENTED_UNACCEPTED_SDK10.12',tests=['SDK10_12_QUALIFICATION.json'],observable_behavior='Scoped permanent receiving ownership and immutable invoice obligations; exact bounded receipt/settlement/disposition; four deployment modes and execution-boundary grants; original-only explicit refunds/payouts/batches/group consolidation/cold handoff; public-only watch gateways; durable original notification bodies. Actual evidence determines acceptance.',limitations=['Qualified Linux development baseline only','QR image/scanner integration remains caller-provided trusted adapter with exact255-byte/L/byte-mode contract','No direct live SQLite cross-language interchange','Watch-only mirroring is explicit owner-side issuance; a deployed watch gateway retains only public monitoring graphs','Bounded caller-driven steps; callbacks must honor context; no notification or preview authorizes spending','Webhook authentication and delivery are SDK10.13, not accepted by this mapping'])
  declarations.append(copy.deepcopy(original))
 classes=[]
 for original in json.loads((ROOT/'docs/implementation/sdk9/SDK9_METHOD_COMPATIBILITY.json').read_text())['entries']:
  if not original['python'].startswith('mercatura.merchant.')or'.webhook'in original['python']:continue
  receiver=renames.get(original['python'].rsplit('.',1)[1],original['python'].rsplit('.',1)[1]);original.update(go_interface='merchant.'+receiver,go_status='IMPLEMENTED_UNACCEPTED_SDK10.12',evidence=['SDK10_12_QUALIFICATION.json'])
  for method in original['methods']:
   op=method['python_method'];default=receiver+'.'+('Record'if op=='to_dict'else camel(op));targets=overrides.get(receiver,{}).get(op,[default])
   for target in targets:assert target in names,(receiver,op,target)
   method.update(go_equivalent=['merchant.'+v for v in targets],go_status='IMPLEMENTED_UNACCEPTED_SDK10.12',evidence=['SDK10_12_QUALIFICATION.json'],composition='Idiomatic immutable values and scoped public controllers. Issuer identity validation runs in constructors and original Issue/Recover; sealed source event/proof/ack/page helpers compose atomic public monitor/settlement steps. Financial purposes use typed RefundAPI/FinanceAPI and scoped original-operation pipelines, retaining actual specialized engines.')
  classes.append(copy.deepcopy(original))
 lookup={v['python']:v for v in classes}
 for original in cap['method_classes']:
  if original['python']in lookup:original.update(copy.deepcopy(lookup[original['python']]))
 write(D/'SDK10_CAPABILITY_MAP.json',cap)
 write(D/'SDK10_12_INTERFACE_MAP.json',dict(schema_version=1,status='IMPLEMENTED_UNACCEPTED_SDK10.12',declarations=declarations,classes=classes,mapped_declarations=len(declarations),mapped_class_methods=sum(len(v['methods'])for v in classes),composed_boundaries=['Shared existing exchange22 schema and SQLite owner; merchant facade never closes owner','Private issuer/source/helper guards are qualified through real public controllers, not exported financial bypasses','Read-only public native consolidation reconstructs its whole planner graph and retains no private wallet owner','Webhook declarations explicitly remain for SDK10.13'],evidence_policy='Inventory presence and method names are not acceptance. Source, race, process, actual owned-Core financial stages and three-language public records are separate mandatory gates.'))
 print('PASS',len(declarations),'merchant declarations;',sum(len(v['methods'])for v in classes),'methods; SDK10.12 remains unaccepted')
if __name__=='__main__':main()
