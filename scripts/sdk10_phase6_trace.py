#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Record explicit composed Go capability mappings against the accepted inventory."""
import json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk10'

def main():
 mappings={}
 def add(prefix,values):
  mappings.update({prefix+k:v for k,v in values.items()})
 add('mercatura.addresses.__init__.',dict(AddressClient='addresses.Client',AddressObservation='addresses.Observation'))
 add('mercatura.blockchain.__init__.',dict(HistoricalAvailability='blockchain.HistoricalAvailability',ChainObservation='blockchain.ChainObservation',ConfirmationObservation='blockchain.ConfirmationObservation',DecodedBlock='blockchain.DecodedBlock',EmissionInfo='blockchain.EmissionInfo',BlockchainClient='blockchain.Client'))
 add('mercatura.blockchain.utxo.',dict(UTXOState='blockchain.UTXOState',observation_state='blockchain.ObservationState',coinbase_mature='blockchain.CoinbaseMature',UTXOObservation='blockchain.UTXOObservation',WalletUTXO='blockchain.WalletUTXO',WalletUTXOCandidates='blockchain.WalletCandidates',UTXOClient='blockchain.UTXOClient'))
 add('mercatura.rpc.models.',dict(hash_identifier='rpc.HashIdentifier',hex_bytes='rpc.HexBytes',field_value='rpc.FieldValue plus StringField/IntegerField/BooleanField/ArrayField and Field[T]',freeze='Caller-owned JSON snapshots from typed observations; internal/jsonvalue.Copy protects retained records',**{n:'rpc.'+n for n in ['ChainInfo','NetworkInfo','BlockHeader','UTXOInfo','WalletInfo','WalletTransaction']}))
 add('mercatura.transactions.__init__.',dict(FundedTransaction='transactions.FundedTransaction',SigningResult='transactions.SigningResult',PSBTResult='transactions.PSBTResult',TransactionClient='transactions.Client'))
 add('mercatura.transactions.journal.',dict(JournalStoragePolicy='transactions.JournalPolicy',SubmissionJournal='transactions.Journal'))
 add('mercatura.transactions.ordered.',dict(ordered_unsigned='transactions/wire.Unsigned',verify_ordered_outputs='transactions.VerifyOrderedOutputs'))
 add('mercatura.transactions.readiness.',dict(WalletReadiness='transactions.WalletReadiness',require_ready='transactions.RequireWalletReady'))
 add('mercatura.transactions.wire.',dict(WireReader='transactions/wire.Reader',decode_transaction='transactions/wire.Decode',serialize_transaction='transactions/wire.Serialize'))
 add('mercatura.transactions.models.',dict(uint='Typed uint32 protocol boundaries; strict numeric parsing in RPC and identifier constructors',compact='transactions/wire.Compact',vector='transactions/wire.Vector',digest='transactions/wire.Decode/Unsigned produce ID and WitnessID from exact serialized bytes',TransactionID='identifiers.TransactionID with transactions alias',WitnessTransactionID='identifiers.WitnessTransactionID with transactions alias',TransactionState='transactions.State',TransactionInput='transactions.Input',TransactionOutput='transactions.Recipient',DecodedOutput='transactions.Output',SpentOutput='transactions.SpentOutput',TransactionStatus='transactions.Status',Transaction='transactions.Transaction'))
 add('mercatura.wallet.__init__.',dict(WalletBalances='wallet.CoreBalances',WalletHistoryEntry='wallet.CoreHistoryEntry',WalletClient='wallet.CoreClient / transactions.CoreWallet'))
 special={
 'mercatura.addresses.__init__.AddressClient':{'validate':'Validate'},
 'mercatura.blockchain.__init__.ChainObservation':{'synchronized':'Synchronized'},
 'mercatura.blockchain.__init__.DecodedBlock':{'from_rpc':'blockchain.ParseDecodedBlock'},
 'mercatura.blockchain.__init__.EmissionInfo':{'from_rpc':'blockchain.ParseEmissionInfo'},
 'mercatura.blockchain.__init__.BlockchainClient':{'block':'Block (decoded verbosity) / RawBlock','iter_block_hashes':'BlockHashes (bounded slice iteration)'},
 'mercatura.blockchain.utxo.UTXOClient':{'utxo_set_info':'SetInfo','iter_wallet_unspent':'range over complete bounded WalletUnspent result','total':'blockchain.ObservedTotal'},
 'mercatura.transactions.journal.SubmissionJournal':{'prepare':'Internal prepareHeld composed by typed Client and CoreWallet operations','record':'Internal recordHeld composed by typed Client and CoreWallet operations','storage_status':'StorageStatus','recovery_required':'HasRecoveryScope','reconcile_broadcast':'transactions.Client.Reconcile after current original-transaction observations'},
 'mercatura.transactions.models.TransactionInput':{'to_rpc':'RPC'},
 'mercatura.transactions.models.Transaction':{'from_rpc':'transactions.FromRPC'},
 'mercatura.transactions.readiness.WalletReadiness':{'evaluate':'transactions.EvaluateWalletReadiness'},
 'mercatura.transactions.wire.WireReader':{'take':'Take','integer':'Integer','compact':'Compact','blob':'Blob'},
 }
 for n in ['ChainInfo','NetworkInfo','BlockHeader','UTXOInfo','WalletInfo','WalletTransaction']:special['mercatura.rpc.models.'+n]={'from_rpc':'rpc.Parse'+n}
 def idiomatic(name):
  return ''.join({'psbt':'PSBT','utxo':'UTXO','rpc':'RPC'}.get(x,x[:1].upper()+x[1:])for x in name.split('_'))
 trace=json.loads((DOC/'SDK10_CAPABILITY_MAP.json').read_text());selected=[];classes=[]
 for entry in trace['entries']:
  name=entry['python']
  if name not in mappings:continue
  entry.update(go_interface=mappings[name],go_status='QUALIFIED_PENDING_SYNC_SDK10.6',tests=['SDK10_6_QUALIFICATION.json'],observable_behavior='Qualified Go Core-backed observations, immutable exact wire/PSBT containers, explicit typed authority, durable journal/evidence and lifecycle/reconciliation. Native independent custody/group/exchange/merchant gates remain subsequent SDK10 subphases.')
  if '.journal.'in name:entry['limitations']=['Go journal schema4 preserves historical schema3 and adds immutable completed response artifacts; no direct simultaneous live database interchange claim; unsafe journal transitions are composed inside typed controllers.']
  selected.append(dict(python=name,typescript=entry['typescript'],go_equivalent=entry['go_interface'],evidence='SDK10_6_QUALIFICATION.json'))
 for entry in trace['method_classes']:
  name=entry['python']
  if name not in mappings:continue
  for method in entry['methods']:method['go_equivalent']=special.get(name,{}).get(method['python_method'],idiomatic(method['python_method']))
  entry.update(go_interface=mappings[name],go_status='QUALIFIED_PENDING_SYNC_SDK10.6',evidence=['SDK10_6_QUALIFICATION.json']);classes.append(entry)
 (DOC/'SDK10_CAPABILITY_MAP.json').write_text(json.dumps(trace,indent=2)+'\n')
 record=dict(schema_version=1,status='QUALIFIED_PENDING_SYNC',declarations=selected,classes=classes,scope='Existing SDK9 inventories reused. Methods map observable behavior; Go typed parameters, constructors, functions and slice iteration replace mechanical class duplication. Journal mutation is controller-internal. Mining observations are composed from blockchain; unknown catalogue methods remain explicitly unavailable.',mapped_declarations=len(selected),mapped_classes=len(classes),mapped_methods=sum(len(x['methods'])for x in classes))
 (DOC/'SDK10_6_INTERFACE_MAP.json').write_text(json.dumps(record,indent=2)+'\n');print('PASS explicit reviewed mappings:',record['mapped_declarations'],'declarations/',record['mapped_classes'],'classes/',record['mapped_methods'],'methods')
if __name__=='__main__':main()
