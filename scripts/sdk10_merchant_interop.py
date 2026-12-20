#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python verification of actual Go public records."""
import hashlib,json,sys
from dataclasses import replace
from pathlib import Path
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.network import network_parameters
from mercatura.blockchain.utxo import OutPoint
from mercatura.merchant.uri import PaymentURI,parse_payment_uri
from mercatura.merchant.storage import MerchantWalletBinding
from mercatura.merchant.invoices import InvoicePolicy,InvoiceHandlingPolicy,Invoice,InvoiceState
from mercatura.merchant.processor import ProcessorMode,ProcessorPolicy
from mercatura.merchant.payment_sources import ReceiptObservation,ReceiptSourceSnapshot
from mercatura.merchant.payments import PaymentTotals
from mercatura.merchant.handling import InvoiceFunding
from mercatura.merchant.settlement import MerchantSettlement
from mercatura.merchant.treasury import merchant_custody_identity
from mercatura.exchange.models import canonical
from mercatura.exchange.treasury import OfflineCustodyManifest,TreasuryEnvelope
from mercatura.events.store import encode
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.psbt import StandardPSBT

def main():
 root=Path(sys.argv[1]).resolve();go=json.loads((root/'GO_PUBLIC.json').read_text());profile=replace(network_parameters('regtest'),mercaweave_height=0);checks=0
 for row in go['uris']:
  request=PaymentURI(Address.parse(row['destination'],profile),None if row['amount_base_units']is None else Amount(int(row['amount_base_units'])),row['label'],row['message'],tuple(row['required']))
  assert request.text==row['text']and parse_payment_uri(row['text'],profile).text==row['text'];checks+=1
  try:request.qr_payload();valid=True
  except Exception:valid=False
  assert valid==row['qr_valid'];checks+=1
 for value in go['invalid_uris']:
  try:parse_payment_uri(value,profile)
  except Exception:checks+=1
  else:raise AssertionError('Accepted invalid shared URI')
 b=go['binding'];binding=MerchantWalletBinding(b['wallet_id'],profile,b['mode'],b['source_identity'],tuple(b['capabilities']));assert binding.to_dict()==b and binding.source_key==go['binding_source_key'];checks+=1
 policy=InvoicePolicy();assert policy.lifetime_seconds==go['invoice_policy']['lifetime_seconds']and policy.required_confirmations==go['invoice_policy']['required_confirmations']and policy.settlement_policy.to_dict()==go['invoice_policy']['settlement_policy'];checks+=1
 for row in go['handling_policies']:assert InvoiceHandlingPolicy(**row).to_dict()==row;checks+=1
 for row in go['processor_policies']:
  p=row['record'];policy=ProcessorPolicy(ProcessorMode(p['mode']),p['spending_policy_id'],p['custody_authorization_id']);assert policy.to_dict()==p and policy.financial_role_available==row['financial_role'];checks+=1
 for row in go['receipt_observations']:
  point=row['outpoint'];observation=ReceiptObservation(OutPoint(point['txid'],point['vout']),Amount(int(row['amount_base_units'])),bytes.fromhex(row['script']),row['coinbase'],row['status'],row['height'],row['block_hash'],row['confirmations'],row['active_chain'],row['tip'],row['issuance_operation']);assert observation.observation()==row['observation'];checks+=1
 for row in go['snapshots']:assert ReceiptSourceSnapshot(row['ready'],row['height'],row['tip'],row['revision'],row['high_water']).stamp()==row['stamp'];checks+=1
 optional=lambda value:None if value is None else int(value)
 for row in go['totals']:
  totals=PaymentTotals(Amount(int(row['requested_base_units'])),int(row['known_observed_base_units']),int(row['sdk_accounted_base_units']),int(row['known_confirmed_base_units']),optional(row['current_confirmed_base_units']),optional(row['settled_base_units']),optional(row['refunded_base_units']),row['unknown_receipts'],row['source_current'],row['recorded_tip']);assert totals.to_dict()==row;checks+=1
 for row in go['funding']:
  funding=InvoiceFunding(Amount(int(row['requested_base_units'])),int(row['ever_observed_base_units']),int(row['known_active_base_units']),optional(row['current_active_base_units']),optional(row['current_late_base_units']),int(row['ever_late_base_units']),optional(row['current_settled_base_units']),row['funding'],row['timing'],row['expired'],tuple(row['review_reasons']),row['source_current']);assert funding.to_dict()==row;checks+=1
 for row in go['settlements']:
  settled=MerchantSettlement(int(row['known_eligible_base_units']),optional(row['current_eligible_base_units']),row['required_confirmations'],row['current'],row['recorded_tip']);assert settled.to_dict()==row;checks+=1
 assert merchant_custody_identity('sdk10-owned-merchant','merchant-a','owned-cold')==go['custody_identity'];checks+=1
 row=go['invoice'];invoice=Invoice(row['invoice_id'],row['merchant_id'],row['wallet_id'],row['order_reference'],Address.parse(row['address'],profile),Amount(int(row['amount_base_units'])),row['created_at'],row['expires_at'],row['required_confirmations'],InvoiceState(row['state']),row['revision']);assert invoice.genesis_hash==row['genesis_hash']and invoice.address_scheme==row['address_scheme']and invoice.payment_request().text==go['invoice_payment_request'];checks+=1
 assert encode(json.loads(go['event_body']))==go['event_body'];checks+=1
 for row in go['transactions']:
  tx=decode_transaction(bytes.fromhex(row['raw']));assert tx.txid.value==row['txid']and tx.wtxid.value==row['wtxid']and tx.metrics.serialized==row['serialized_bytes']and tx.metrics.weight==row['weight'];checks+=1
 m=go['manifest'];manifest=OfflineCustodyManifest(m['custody_id'],Address.parse(m['owner_anchor'],profile),tuple(Address.parse(a,profile)for a in m['addresses']),m['backup_sha256'],m['recovery_test_id'],m['snapshot_tip'],m['snapshot_height']);assert manifest.digest==go['manifest_digest'];checks+=1
 envelope=TreasuryEnvelope.from_json(go['treasury_signed']);psbt=StandardPSBT.parse(envelope.to_dict()['psbt']);assert envelope.to_json()==go['treasury_signed']and psbt.encode()==envelope.to_dict()['psbt'];checks+=1
 reverse_binding=MerchantWalletBinding('reverse-wallet',profile,'WATCH_ONLY','reverse-public-owner',('issue','monitor'))
 reverse_totals=PaymentTotals(Amount(37),9007199254740993001,9007199254740993001,0,None,None,None,1,False,None).to_dict()
 value=dict(status='PASS',producer='Python',checks=checks,reverse_uri=PaymentURI(Address.parse(go['uris'][0]['destination'],profile),Amount(37),'MercaWeave + €','注文 😀',('amount','message')).text,reverse_binding=reverse_binding.to_dict(),reverse_binding_source_key=reverse_binding.source_key,reverse_totals=reverse_totals,event_body=go['event_body'],manifest_digest=manifest.digest,scope='Exact public formats and parsing of real original signed transactions/PSBT; no live database interchange or SDK-executed ledger claim')
 (root/'PYTHON_PUBLIC.json').write_text(json.dumps(value,sort_keys=True,indent=2)+'\n');print('PASS Python',checks,'merchant public-format checks')
if __name__=='__main__':main()
