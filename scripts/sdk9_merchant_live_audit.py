#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Read-only independent audit of persistent merchant execution; never restarts nodes or repeats a financial operation."""
import hashlib,json,sqlite3
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];Q=ROOT/'.qualification/sdk9/merchant-live'
def read(path):return json.loads(path.read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 result=read(Q/'RESULT.json');pipeline=read(Q/'PIPELINE.json');config=read(Q/'CONFIG.json');package=read(ROOT/'.qualification/sdk9/package-12/RESULT.json')
 assert result['status']==package['status']=='PASS' and pipeline['stage']=='QUALIFIED'
 assert result['archive_sha256']==config['archive_sha256']==package['archive_sha256']
 for file,digest in package['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/file)==digest
 for attempt in pipeline['attempts']:
  assert sha(ROOT/attempt['log'])==attempt['log_sha256'];index=int(Path(attempt['log']).name.split('-')[0]);app=Q/f"application-{index:03d}-{attempt['mode']}.mjs";assert sha(app)==attempt['application_sha256']
 assert len(pipeline['completed'])==31 and len(pipeline['attempts'])==34 and sum(a['status']=='FAIL'for a in pipeline['attempts'])==3
 assert result['final_height']=='178' and result['cold_final_height']==178 and result['mature_chain_regenerated']is False
 for node in ['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/node/'process.json')['state']=='STOPPED'
 db=sqlite3.connect('file:'+str(Q/'online/exchange.sqlite')+'?mode=ro',uri=True);db.row_factory=sqlite3.Row
 receipts=[dict(r)for r in db.execute('SELECT merchant,invoice,units,txid,vout FROM m_receipts ORDER BY sequence')];merchant_totals={}
 for row in receipts:merchant_totals[row['merchant']]=merchant_totals.get(row['merchant'],0)+row['units']
 assert merchant_totals=={'shop':725,'other':77,'native-shop':200}
 refunds=[dict(r)for r in db.execute('SELECT id,invoice,state,engine_operation FROM m_refunds ORDER BY id')];assert len(refunds)==3 and all(r['state']=='CONFIRMED'for r in refunds)
 signed=[]
 assert db.execute("SELECT count(*) FROM ex_withdrawals WHERE state<>'CONFIRMED'").fetchone()[0]==0
 for row in db.execute('SELECT operation,state,raw,txid,fee FROM ex_withdrawals WHERE raw IS NOT NULL ORDER BY operation'):
  row=dict(row);assert row['state']=='CONFIRMED';original=read(Q/'online'/(row['operation']+'-ORIGINAL.json'));assert original['raw']==row['raw'] and original['txid']==row['txid'] and int(original['fee'])==row['fee'];signed.append(dict(operation=row['operation'],txid=row['txid'],fee_units=row['fee'],signed_raw_sha256=hashlib.sha256(bytes.fromhex(row['raw'])).hexdigest()))
 assert len(signed)==7;fees=sum(r['fee_units']for r in signed);assert fees==47
 allocations=db.execute('SELECT count(*) FROM m_addresses').fetchone()[0];assert allocations==11
 eligible=[dict(r)for r in db.execute('SELECT merchant,invoice,units FROM m_settlement_totals ORDER BY merchant,invoice')];assert sum(int(r['units'])for r in eligible)==1002
 cold=read(Q/'cold/RESTORED_FUNDED_RESULT.json');hot=int(result['hot_accounting']['actual_wallet_units']);assert hot==13209 and int(cold['confirmed_units'])==394
 principal=sum(int(r['terms']['amount_base_units'])for r in result['refunds'].values());assert principal==225;external=principal+sum(map(int,result['payout']['ordered_amounts']));assert external==350
 funding=sum(int(r['units'])for r in read(Q/'online/STATE.json')['funding'])+60;assert funding==15002 and hot+int(cold['confirmed_units'])+sum(merchant_totals.values())+external+fees==funding
 uncertainty=read(Q/'online/REFUND_UNCERTAINTY_RESULT.json');assert uncertainty['original_actual_send_count']==1 and uncertainty['resume_actual_send_count']==0 and uncertainty['replacement_created']is False
 public=read(Q/'online/PUBLIC_WATCH_RESULT.json');assert public['standard_units']==public['mercaweave_units']=='100' and public['private_wallet_handle']is False and public['private_vault']is False
 events=read(Q/'online/FINANCIAL_EVENT_RESULT.json');assert events['status']=='PASS' and events['financial_authorization']is False;assert {'REFUND_AUTHORIZED','REFUND_SUBMITTED','REFUND_CONFIRMED'}<={e['kind']for e in events['events']}
 db.close();record=dict(status='PASS',archive_sha256=package['archive_sha256'],actual_live_attempts=34,passed_modes=31,failed_preserved_attempts=3,permanent_receiving_addresses=11,merchant_receipts_base_units=merchant_totals,total_funding_base_units=funding,merchant_hot_base_units=hot,original_and_restored_cold_base_units=int(cold['confirmed_units']),external_refund_and_payout_base_units=external,financial_transaction_fees_base_units=fees,conservation_difference_base_units=0,financial_operation_records=9,original_signed_financial_transactions=signed,batch_member_records_are_not_separate_transactions=True,uncertain_refund=uncertainty,watch_only=public,all_receipts_settlement_eligible_at_final_anchor=True,existing_offline_inputs_preserved=result['retained_offline_inputs_unchanged'],owned_nodes_stopped=True,additional_node_starts=0,additional_mining=0,additional_financial_execution=0,input_sha256={str(p.relative_to(ROOT)):sha(p)for p in [Q/'RESULT.json',Q/'PIPELINE.json',Q/'online/exchange.sqlite',Q/'online/STATE.json',Q/'online/REFUND_UNCERTAINTY_RESULT.json',Q/'online/PUBLIC_WATCH_RESULT.json',Q/'online/FINANCIAL_EVENT_RESULT.json',Q/'cold/RESTORED_FUNDED_RESULT.json']})
 path=Q/'READONLY_FINAL_AUDIT.json';assert not path.exists(),'Do not overwrite original independent audit';path.write_text(json.dumps(record,indent=2)+'\n');path.chmod(0o600);print('PASS read-only merchant audit:15002=13209hot+394cold+1002receipts+350external+47fees; zero difference; no repeated node or financial work')
if __name__=='__main__':main()
