#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintained SDK6 API/doc validation. Never rewrites frozen specifications."""
from pathlib import Path
import argparse,hashlib,importlib,inspect,json,re,sys
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
TARGETS={
 'mercatura.wallet.independent':{'WalletIdentity':[],'WalletSession':['create','close']},
 'mercatura.wallet.independent_store':{'WalletDatabase':['open_session','storage_status','key_page','close']},
 'mercatura.wallet.storage_policy':{'WalletStoragePolicy':[]},
 'mercatura.wallet.encryption':{'EncryptedWallet':['create','unlock','lock','close','derive','import_child_seed','import_native_child','change_password']},
 'mercatura.wallet.addresses':{'AddressManager':['allocate','allocate_imported','watch','destination','page','lookup']},
 'mercatura.wallet.provider':{'ProviderPolicy':[],'CoreBlockchainProvider':['status','header','block_hash','block','header_page','transaction','previous_output','unspent','mempool_snapshot','fee_quote']},
 'mercatura.wallet.sync':{'SyncPolicy':[],'WalletSynchronizer':['step','balances']},
 'mercatura.wallet.selection':{'SelectionPolicy':[],'WalletCoinSelector':['plan','reserve','reservation','cancel_unsigned']},
 'mercatura.wallet.fees':{'WalletFeePlanner':['issue_change','preview']},
 'mercatura.wallet.signing':{'StandardWalletSigner':['approve','sign','evidence']},
 'mercatura.transactions.independent':{'TransactionResources':[]},
 'mercatura.transactions.psbt':{'StandardPSBT':['parse','encode','merge','previous_outputs','finalize']},
 'mercatura.wallet.psbt':{'WalletPSBT':['approve','export','sign','accept','result','cancel_unsigned']},
 'mercatura.wallet.submission':{'WalletSubmitter':['broadcast','reconcile']},
 'mercatura.wallet.backup':{'BackupPolicy':[]},
 'mercatura.wallet.recovery':{'WalletRecovery':['attest_issuance','attest_financial_reconciliation','authorize_offline_custody','step']},
}
FUNCTIONS={'mercatura.transactions.independent':['construct_standard'],'mercatura.wallet.psbt':['prepare_psbt'],'mercatura.wallet.backup':['create_backup','restore_backup','backup_freshness'],'mercatura.wallet.recovery':['export_seed_record','export_private_record','restore_portable']}
TYPES=dict(expected_identity='WalletIdentity',dust_rate='FeeRate',value='bytes | str',other='StandardPSBT',path='str | Path',identity='WalletIdentity | None',database='WalletDatabase',native='NativeLibrary | None',kind='WalletKind',network='NetworkParameters',root_commitment='str | None',wallet_id='str',master='MasterSeed | None',rpc='RPCClient',wallet='EncryptedWallet | None',provider='BlockchainProvider | None',journal='SubmissionJournal',source='EncryptedWallet | WalletDatabase | str | Path',destination='str | Path',destination_directory='str | Path',password='bytes | bytearray',old_password='bytes | bytearray',new_password='bytes | bytearray',seed='bytes | bytearray',child='MasterSeed',operation='str',claim='str',authorize='bool',require_lock='bool',automatic_lock_seconds='int',busy_timeout_ms='int',maximum_loaded_imports='int',storage_policy='WalletStoragePolicy | None',sync_policy='SyncPolicy | None',account='int',branch='int',index='int',after='int',limit='int | None',key='PublicKeyRecord',record='PublicKeyRecord',address='Address',text='str',script='bytes',cursor='BlockCursor | None',block_hash='str | None',height='int',txid='str',outpoint='OutPoint',maximum_transactions='int',serialized_bytes='int',verification_cost='int',limits='FeeLimits',confirmation_target='int',rate='FeeRate | None',target='Amount',fee_rate='FeeRate',base_size='int',maximum_fee='Amount',explicit_inputs='tuple[OutPoint, ...] | None',plan='SelectionPlan',intent='dict[str, object]',reservation='InputReservation',selection='SelectionPlan',recipients='tuple[TransactionOutput, ...]',change='WalletAddress',preview='FundingPreview',ticket='PSBTApproval',psbt='StandardPSBT',allow_partial='bool',result='StandardPSBT',unsigned_raw='bytes',previous_transactions='tuple[bytes, ...]',public_keys='tuple[bytes | None, ...] | None',inputs='tuple[TransactionInput, ...]',outputs='tuple[TransactionOutput, ...]',resources='TransactionResources | None',locktime='int',change_position='int | None',change_indexes='tuple[int, ...]',ranges='tuple[tuple[int, int, int], ...]',evidence_sha256='str',no_missing_operation_evidence='bool',format='int',data='bytes | str',require_full='bool',options='dict[str, object]')
RETURNS=dict(create='EncryptedWallet | WalletSession',close='None',unlock='None',lock='None',change_password='None',derive='PublicKeyRecord',import_child_seed='PublicKeyRecord',import_native_child='PublicKeyRecord',allocate='WalletAddress',allocate_imported='WalletAddress',watch='WalletAddress',destination='Address',page='tuple[WalletAddress, ...]',lookup='WalletAddress | None',status='ProviderStatus',header='BlockHeader',block_hash='str',block='BlockData',header_page='HeaderPage',transaction='TransactionEvidence',previous_output='PreviousOutputEvidence',unspent='UTXOObservation',mempool_snapshot='MempoolSnapshot',fee_quote='FeeQuote',balances='BalanceSnapshot',plan='SelectionPlan',reserve='InputReservation',reservation='InputReservation',cancel_unsigned='None',issue_change='WalletAddress',preview='FundingPreview',evidence='SignedPayment',parse='StandardPSBT',encode='str',merge='StandardPSBT',previous_outputs='tuple[SpentOutput, ...]',finalize='bytes',export='StandardPSBT',accept='bytes',result='StandardPSBT',broadcast='SubmissionStatus',reconcile='SubmissionStatus',prepare_psbt='StandardPSBT',construct_standard='UnsignedStandardTransaction',create_backup='BackupReceipt',restore_backup='Path',backup_freshness='str',export_seed_record='Path',export_private_record='Path',restore_portable='Path',attest_issuance='None',attest_financial_reconciliation='None',authorize_offline_custody='RecoveryProgress',open_session='WalletSession',storage_status='dict[str, object]',key_page='tuple[tuple, ...]')


def inventory():
    rows=[]
    def add(module,name,value,constructor=False):
        signature=inspect.signature(value);parameters=[]
        for key,param in signature.parameters.items():
            if key in ('self','cls'):continue
            if key=='policy':kind=('ProviderPolicy' if '.provider' in module else 'SelectionPolicy' if '.selection' in module else 'BackupPolicy' if '.backup' in module else 'SyncPolicy')+' | None'
            elif param.annotation is not inspect.Parameter.empty:kind=inspect.formatannotation(param.annotation)
            else:
                if key not in TYPES:raise RuntimeError('Missing reviewed API parameter type: '+module+'.'+name+':'+key)
                kind=TYPES[key]
            if key in ('wallet','native','provider') and param.default is inspect.Parameter.empty:kind=kind.replace(' | None','')
            if key=='provider' and name=='WalletSubmitter':kind='CoreBlockchainProvider'
            if key=='source':kind='EncryptedWallet | WalletDatabase' if name=='create_backup' else 'str | Path'
            if param.default is None and '| None' not in kind:kind+=' | None'
            required=param.default is inspect.Parameter.empty and param.kind not in (inspect.Parameter.VAR_POSITIONAL,inspect.Parameter.VAR_KEYWORD)
            parameters.append(dict(name=key,type=kind,kind=param.kind.name,required=required,default=None if param.default is inspect.Parameter.empty else repr(param.default)))
        short=name.rsplit('.',1)[-1]
        returns=name if constructor else RETURNS.get(short)
        if short=='step':returns='RecoveryProgress' if '.recovery' in module else 'SyncProgress'
        if short=='approve':returns='PSBTApproval' if '.psbt' in module else 'InputReservation'
        if short=='sign':returns='StandardPSBT' if '.psbt' in module else 'SignedPayment'
        if returns is None:raise RuntimeError('Missing reviewed return type: '+name)
        if short=='create':returns='EncryptedWallet' if name.startswith('EncryptedWallet.') else 'WalletSession'
        source=Path(inspect.getsourcefile(value) or inspect.getsourcefile(importlib.import_module(module)))
        rows.append(dict(qualified_name=module+'.'+name,signature=str(signature),parameters=parameters,returns=returns,source=source.relative_to(ROOT).as_posix(),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest()))
    for module,classes in TARGETS.items():
        loaded=importlib.import_module(module)
        for name,methods in classes.items():
            cls=getattr(loaded,name);add(module,name,cls,True)
            for method in methods:add(module,name+'.'+method,getattr(cls,method))
    for module,functions in FUNCTIONS.items():
        loaded=importlib.import_module(module)
        for name in functions:add(module,name,getattr(loaded,name))
    return dict(schema_version=1,sdk_version='1.0.0-dev',python_minimum='3.10',native_abi=65536,core_reference='a2e485bfa85c621a9dbace3e6a587544ac3fafdd',scope='Reviewed SDK6 wallet integration entrypoints; lower-level storage methods are not financial authorization APIs',entrypoints=rows,native_contract='../implementation/sdk6/SDK6_CURRENT_ABI.json',error_reference='ERROR_REFERENCE.json')


def validate(write=False):
    directory=ROOT/'docs/wallet';current=inventory();path=directory/'API_INVENTORY.json'
    if write:
        path.write_text(json.dumps(current,indent=2)+'\n')
        errors=json.loads((ROOT/'specifications/SDK_ERROR_CODES.json').read_text());(directory/'ERROR_REFERENCE.json').write_text(json.dumps(dict(schema_version=1,sdk_version='1.0.0-dev',authoritative_source='../../specifications/SDK_ERROR_CODES.json',source_sha256=hashlib.sha256((ROOT/'specifications/SDK_ERROR_CODES.json').read_bytes()).hexdigest(),categories=errors['categories'],retired_codes=errors['retired_codes']),indent=2)+'\n')
    assert json.loads(path.read_text())==current,'API inventory drift'
    guide_names=['README.md','LIFECYCLE_ADDRESSES.md','PROVIDERS_BALANCES.md','PAYMENTS.md','OFFLINE_PSBT.md','SUBMISSION_RECOVERY.md','BACKUP_RECOVERY.md','SECURITY_ERRORS.md','API_REFERENCE.md','GROUPS.md','CONSOLIDATION.md']
    links=0
    for name in guide_names:
        path=directory/name;body=path.read_text();assert 'MercaWeave' in body and 'MERCAWEAVE.md' in body
        for target in re.findall(r'\]\(([^)]+)\)',body):
            if '://' not in target and not target.startswith('#'):assert (path.parent/target.split('#')[0]).exists(),(name,target)
            links+=1
        for block in body.split('```python\n')[1:]:compile(block.split('```')[0],str(path),'exec')
    errors=json.loads((directory/'ERROR_REFERENCE.json').read_text());assert errors['source_sha256']==hashlib.sha256((ROOT/'specifications/SDK_ERROR_CODES.json').read_bytes()).hexdigest()
    print('PASS',len(current['entrypoints']),'reviewed typed API entries;',len(guide_names),'role-specific MercaWeave guides;',links,'links and Python snippet syntax')
    return dict(status='PASS',api_entries=len(current['entrypoints']),integration_guides=len(guide_names),links=links)

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--write-inventory',action='store_true');a=p.parse_args();validate(a.write_inventory)
