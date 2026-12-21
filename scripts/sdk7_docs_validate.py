#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintained SDK7 public API and role-specific guide validation, no frozen edits."""
from pathlib import Path
import argparse,hashlib,importlib,inspect,json,re,sys
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
DIRECTORY=ROOT/'docs/mercaweave'
TARGETS={
 'mercatura.wallet.groups':{'GroupPolicy':[],'WalletGroup':[],'GroupManager':['capabilities','create','inspect','page','label','retire','receive_core','trust_monitoring_signer','public_records','monitoring_certificate','import_records','restore_groups']},
 'mercatura.wallet.group_addresses':{'GroupAddress':[],'GroupAddressManager':['allocate','page','receive_core']},
 'mercatura.wallet.group_records':{'GroupEntry':[],'GroupRecords':['parse','encode','verify_private','verify_public'],'MonitoringCertificate':['parse','encode','verify']},
 'mercatura.wallet.group_balances':{'GroupBalancePolicy':[],'GroupBalanceSnapshot':[],'GroupMonitor':['step','wallet_balances','balances']},
 'mercatura.wallet.group_selection':{'GroupSelectionPolicy':[],'GroupInput':[],'GroupSelectionPlan':[],'GroupCoinSelector':['plan','reserve','reservation','cancel_unsigned']},
 'mercatura.transactions.mercaweave':{'GroupMember':[],'AuthorizationGroup':[],'UnsignedGroupTransaction':[]},
 'mercatura.transactions.group_authorization':{'GroupDigests':[]},
 'mercatura.wallet.group_fees':{'GroupFundingPreview':[],'FeeStrategyQuote':[],'GroupCostComparison':[],'GroupFeePlanner':['issue_change','preview']},
 'mercatura.wallet.group_signing':{'GroupWalletSigner':['approve','sign','evidence']},
 'mercatura.transactions.group_psbt':{'GroupPSBTInspection':[],'GroupPSBT':['parse','encode','merge','previous_outputs','prepared','inspect','finalize']},
 'mercatura.wallet.group_psbt':{'GroupWalletPSBT':['approve','export','sign','accept','result','cancel_unsigned']},
 'mercatura.wallet.group_recovery':{'GroupRecoveryPolicy':[],'GroupWalletRecovery':['issuance_digest','restore_distribution','restore_retirement','attest_group','attest_namespaces','attest_issuance','attest_financial_reconciliation','step','authorize_offline_custody']},
 'mercatura.wallet.group_consolidation':{'GroupConsolidationPolicy':[],'GroupConsolidationPreview':[],'GroupConsolidationPlanner':['preview']},
 'mercatura.wallet.submission':{'WalletSubmitter':['broadcast','reconcile']},
}
FUNCTIONS={
 'mercatura.transactions.mercaweave':['construct_grouped','group_manifest'],
 'mercatura.transactions.group_authorization':['grouped_digests','attach_group_signatures','verify_grouped'],
 'mercatura.wallet.group_fees':['fund_grouped','compare_group_costs','verify_grouped_fees'],
 'mercatura.transactions.group_psbt':['prepare_group_psbt'],
 'mercatura.wallet.group_recovery':['group_issuance_digest'],
}

# Reviewed names cover inherited interfaces as well as typed SDK7 declarations.
TYPES=dict(database='WalletDatabase',wallet='EncryptedWallet | None',native='NativeLibrary | None',core_wallet='WalletClient | None',policy='GroupPolicy | GroupSelectionPolicy | GroupBalancePolicy | GroupRecoveryPolicy | GroupConsolidationPolicy | None',provider='BlockchainProvider | None',journal='SubmissionJournal | None',sync_policy='SyncPolicy | None',operation='str',claim='str',authorize='bool',group='WalletGroup',record_id='str',public_key='bytes',genesis_hash='str',wallet_id='str',position='int',nonce='bytes',record='WalletAddress | StoredGroup',distribution_operation='str | None',account='int',purpose='int | str',group_index='int',index='int',after='int',limit='int | None',active_only='bool',label='str',commitment='bytes',evidence_sha256='str',expected_digest='str',replace_current='bytes | None',data='bytes | str',certificate='MonitoringCertificate | bytes | None',records='GroupRecords | tuple[tuple[WalletGroup,str,int],...]',trusted_commitment='bytes',master='MasterSeed',maximum_groups='int',other='GroupPSBT',maximum_bytes='int',resources='TransactionResources | None',selection_policy='GroupSelectionPolicy | None',dust_rate='FeeRate',rate='FeeRate',limits='FeeLimits',candidate_height='int',preview='GroupFundingPreview',ticket='PSBTApproval',psbt='GroupPSBT',recipients='tuple[TransactionOutput,...]',change_indexes='tuple[int,...]',allow_partial='bool',result='GroupPSBT',group_id='str',expected_namespace_count='int',ranges='tuple[tuple[int,int,int],...]',no_missing_operation_evidence='bool',change_group='WalletGroup',change='GroupAddress',change_address='Address',change_position='int | None',locktime='int',allow_fee_remainder='bool',sequences='tuple[int,...] | None',selection='GroupSelectionPlan',intent='dict[str,object]',reservation='InputReservation',target='Amount',fee_rate='FeeRate',base_size='int',maximum_fee='Amount',explicit_inputs='tuple[OutPoint,...] | None',prepared='UnsignedGroupTransaction',transaction='UnsignedGroupTransaction',signatures='tuple[bytes,...]',standard_witnesses='tuple[tuple[bytes,bytes] | None,...] | None',raw='bytes',raw_transaction='bytes',require_full='bool',options='dict[str,object]')
TYPES.update(plan='GroupSelectionPlan',value='bytes | str',network='NetworkParameters')
RETURNS=dict(capabilities='dict[str,bool]',create='WalletGroup',inspect='WalletGroup',page='tuple[WalletGroup,...]',label='WalletGroup',retire='WalletGroup',receive_core='Address',trust_monitoring_signer='None',public_records='GroupRecords',monitoring_certificate='tuple[MonitoringCertificate,tuple[int,int,int]]',import_records='tuple[WalletGroup,...]',restore_groups='tuple[WalletGroup,...]',allocate='GroupAddress',parse='GroupPSBT',encode='str',verify_private='None',verify_public='None',verify='None',step='RecoveryProgress',wallet_balances='BalanceSnapshot',balances='GroupBalanceSnapshot',plan='GroupSelectionPlan',reserve='InputReservation',reservation='InputReservation',cancel_unsigned='None',issue_change='GroupAddress',preview='GroupFundingPreview',approve='InputReservation',sign='SignedPayment',evidence='SignedPayment',merge='GroupPSBT',previous_outputs='tuple[SpentOutput,...]',prepared='UnsignedGroupTransaction',finalize='bytes',export='GroupPSBT',accept='bytes',result='GroupPSBT',issuance_digest='str',restore_distribution='None',attest_group='None',attest_namespaces='None',attest_issuance='None',attest_financial_reconciliation='None',authorize_offline_custody='RecoveryProgress',broadcast='SubmissionStatus',reconcile='SubmissionStatus',construct_grouped='UnsignedGroupTransaction',group_manifest='bytes',grouped_digests='GroupDigests',attach_group_signatures='bytes',verify_grouped='bool',fund_grouped='GroupFundingPreview',compare_group_costs='GroupCostComparison',verify_grouped_fees='Amount',prepare_group_psbt='GroupPSBT',group_issuance_digest='str')


def inventory():
    entries=[]
    def add(module,name,value,constructor=False):
        parameters=[]
        for key,parameter in inspect.signature(value).parameters.items():
            if key in ('self','cls'):continue
            annotation=parameter.annotation
            if annotation is inspect.Parameter.empty:
                if key not in TYPES:raise ValueError('Missing reviewed type: '+module+'.'+name+':'+key)
                kind=TYPES[key]
            else:kind=annotation.replace('|',' | ') if isinstance(annotation,str) else inspect.formatannotation(annotation)
            if key in ('provider','wallet','native') and parameter.default is inspect.Parameter.empty:kind=kind.replace(' | None','')
            if key=='provider' and name=='WalletSubmitter':kind='CoreBlockchainProvider'
            if parameter.default is None and '| None' not in kind:kind+=' | None'
            parameters.append(dict(name=key,type=kind,kind=parameter.kind.name,required=parameter.default is inspect.Parameter.empty and parameter.kind not in (inspect.Parameter.VAR_POSITIONAL,inspect.Parameter.VAR_KEYWORD),default=None if parameter.default is inspect.Parameter.empty else repr(parameter.default)))
        short=name.rsplit('.',1)[-1];annotation=inspect.signature(value).return_annotation
        result=name if constructor else (annotation if isinstance(annotation,str) else inspect.formatannotation(annotation)) if annotation is not inspect.Parameter.empty else RETURNS.get(short)
        if not constructor and short in ('approve','sign') and '.group_psbt' in module:result='PSBTApproval' if short=='approve' else 'GroupPSBT'
        if result is None:raise ValueError('Missing reviewed return: '+module+'.'+name)
        source=Path(inspect.getsourcefile(value));entries.append(dict(name=module+'.'+name,signature=str(inspect.signature(value)),parameters=parameters,returns=result,source=str(source.relative_to(ROOT)),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest()))
    for module,classes in TARGETS.items():
        imported=importlib.import_module(module)
        for name,methods in classes.items():
            value=getattr(imported,name);add(module,name,value,True)
            for method in methods:add(module,name+'.'+method,getattr(value,method))
    for module,names in FUNCTIONS.items():
        imported=importlib.import_module(module)
        for name in names:add(module,name,getattr(imported,name))
    return dict(schema_version=1,sdk_version=(ROOT/'VERSION').read_text().strip(),core='1.0.4',native_abi='1.0',platform='Linux x86-64 qualification profile',inherited_wallet_inventory='../wallet/API_INVENTORY.json',entrypoints=entries)


def validate(write=False):
    data=inventory();path=DIRECTORY/'API_INVENTORY.json'
    if write:path.write_text(json.dumps(data,indent=2)+'\n')
    assert json.loads(path.read_text())==data,'SDK7 API inventory drift'
    guides=sorted(DIRECTORY.glob('*.md'));assert len(guides)>=12
    links=0;paragraphs=[]
    for guide in guides:
        body=guide.read_text();assert 'MercaWeave' in body and 'MERCAWEAVE.md' in body,guide.name
        for term in ('standard pq','congestion','compromis','recover','configur'):
            assert term in body.lower(),(guide.name,'missing role-specific topic',term)
        for target in re.findall(r'\]\(([^)]+)\)',body):
            if '://' not in target and not target.startswith('#'):assert (guide.parent/target.split('#')[0]).exists(),(guide.name,target)
            links+=1
        for block in body.split('```python\n')[1:]:compile(block.split('```')[0],str(guide),'exec')
        paragraphs.append(hashlib.sha256(body.encode()).hexdigest())
    assert len(set(paragraphs))==len(guides),'Duplicated role guides'
    result=dict(status='PASS',api_entries=len(data['entrypoints']),role_guides=len(guides),links=links,scope='Actual callable/signature/source hashes; reviewed parameter/return types, local links and snippet syntax; executable examples separately tested')
    print(json.dumps(result,sort_keys=True));return result


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--write-inventory',action='store_true');args=parser.parse_args();validate(args.write_inventory)
