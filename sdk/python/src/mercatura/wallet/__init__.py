# SPDX-License-Identifier: MIT
"""Explicit Core wallet lifecycle; private storage and cryptography stay in Core."""
from dataclasses import dataclass,field
from pathlib import PurePosixPath,PureWindowsPath
import re
import time
from mercatura.addresses import Address
from mercatura.amounts import Amount,SignedAmount
from mercatura.errors import FinancialSafetyError,ValidationError,WalletError,ExecutionState
from mercatura.rpc.models import WalletInfo,field_value,freeze,hash_identifier
from mercatura.transactions import TransactionClient,SubmissionJournal,WalletReadiness
from mercatura.transactions.readiness import require_ready


def _name(value):
    # Portable wallet identifiers, deliberately excluding filesystem traversal.
    if type(value) is not str or re.fullmatch(r'[A-Za-z0-9_-]{1,128}',value) is None:raise ValidationError(4005)
    return value


def _secret(value):
    if type(value) is not str or not 1<=len(value)<=4096 or '\x00' in value:raise ValidationError(4005)
    return value


def _path(value):
    if (type(value) is not str or not 1<=len(value)<=4096 or any(ord(c)<32 for c in value)
            or not (PurePosixPath(value).is_absolute() or PureWindowsPath(value).is_absolute())):
        raise ValidationError(4005)
    return value


@dataclass(frozen=True)
class WalletBalances:
    available: bool
    confirmed: Amount | None
    trusted: Amount | None
    unconfirmed_pending: Amount | None
    immature: Amount | None
    observed_tip: str | None
    reason: str | None=None


@dataclass(frozen=True)
class WalletHistoryEntry:
    txid: str
    amount: SignedAmount
    confirmations: int
    category: str
    additional_fields: object=field(repr=False)


class WalletClient:
    def __init__(self,rpc,journal: SubmissionJournal):
        self.rpc=rpc;self.journal=journal
        self._operations=TransactionClient(rpc,journal)

    def for_wallet(self,name):return WalletClient(self.rpc._root.for_wallet(_name(name)),self.journal)

    def _scoped(self):
        if self.rpc.endpoint.wallet is None:raise WalletError(6001,execution_state=ExecutionState.NOT_SUBMITTED)

    def _mutate(self,method,params,operation_id,authorize,evidence,decode=freeze):
        if authorize is not True:raise FinancialSafetyError(8001,execution_state=ExecutionState.NOT_SUBMITTED)
        # Evidence must never contain passphrases or recovery secrets.
        return self._operations._operation(method,params,operation_id,'wallet_mutation',dict(method=method,**evidence),decode)

    def inventory(self):
        root=self.rpc._root
        loaded=field_value(dict(value=root.call('listwallets')),'value',list)
        directory=field_value(root.call('listwalletdir'),'wallets',list)
        if len(loaded)>10000 or len(directory)>10000 or any(type(n) is not str for n in loaded):raise ValidationError(4005)
        return freeze(dict(loaded=loaded,directory=directory))

    def create(self,name,*,operation_id,authorize=False,passphrase=None):
        if self.rpc.endpoint.wallet is not None:raise ValidationError(4005)
        params=dict(wallet_name=_name(name),load_on_startup=False)
        if passphrase is not None:params['passphrase']=_secret(passphrase)
        return self._mutate('createwallet',params,operation_id,authorize,dict(wallet=name))

    def load(self,name,*,operation_id,authorize=False):
        if self.rpc.endpoint.wallet is not None:raise ValidationError(4005)
        return self._mutate('loadwallet',[_name(name),False],operation_id,authorize,dict(wallet=name))

    def unload(self,*,operation_id,authorize=False):
        self._scoped()
        return self._mutate('unloadwallet',[self.rpc.endpoint.wallet,False],operation_id,authorize,{})

    def info(self):self._scoped();return WalletInfo.from_rpc(self.rpc.call('getwalletinfo'))

    def readiness(self,*,mercaweave=False):
        self._scoped()
        if self.journal.recovery_required(self._operations._scope()):
            return WalletReadiness(False,('restore_rescan_required',),None)
        chain=self.rpc.call('getblockchaininfo');wallet=self.rpc.call('getwalletinfo')
        result=WalletReadiness.evaluate(chain,wallet,mercaweave=mercaweave)
        if result.observed_tip is not None and self.rpc.call('getbestblockhash')!=result.observed_tip:
            return WalletReadiness(False,('chain_changed',),result.observed_tip)
        return result

    def capabilities(self):
        self._scoped()
        value=self.rpc.call('getwalletinfo')
        # Missing fields stay absent; this is evidence, not an operational promise.
        return freeze({k:value[k] for k in ('pq_capabilities','mercaweave_recovery','accounting_complete',
            'pq_recovery_pending','pq_group_authentication_pending','pq_group_catchup_pending') if k in value})

    def balances(self):
        self._scoped()
        if self.journal.recovery_required(self._operations._scope()):
            return WalletBalances(False,None,None,None,None,None,'restore_rescan_required')
        info=self.rpc.call('getwalletinfo');tip=info.get('lastprocessedblock',{}).get('hash')
        if info.get('accounting_complete') is not True:
            return WalletBalances(False,None,None,None,None,tip,'accounting_incomplete')
        result=self.rpc.call('getbalances');mine=field_value(result,'mine',dict)
        confirmed=Amount.from_rpc(self.rpc.call('getbalance',['*',1,False,False]))
        tip=hash_identifier(field_value(field_value(result,'lastprocessedblock',dict),'hash',str))
        if self.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8008)
        return WalletBalances(True,confirmed,Amount.from_rpc(mine.get('trusted')),
            Amount.from_rpc(mine.get('untrusted_pending')),Amount.from_rpc(mine.get('immature')),tip)

    def receive(self,*,operation_id,authorize=False,label='',mercaweave=False,account=0,purpose='receive'):
        self._scoped()
        if type(label) is not str or len(label)>128 or type(mercaweave) is not bool:raise ValidationError(4005)
        if type(account) is not int or not 0<=account<2**32 or purpose not in ('receive','change','mining'):raise ValidationError(4005)
        require_ready(self.rpc,mercaweave=mercaweave)
        if not mercaweave and (account!=0 or purpose!='receive'):raise ValidationError(4005)
        method='getnewmercaweaveaddress' if mercaweave else 'getnewaddress'
        params=[label,account,purpose] if mercaweave else [label]
        def decode(value):
            result=Address.parse(value,self.rpc.endpoint.network)
            if result.witness_version!=(3 if mercaweave else 2):raise ValidationError(4005)
            return result
        return self._mutate(method,params,operation_id,authorize,dict(mercaweave=mercaweave,account=account,purpose=purpose),decode)

    def address_info(self,address):
        self._scoped()
        if type(address) is not Address or address.network!=self.rpc.endpoint.network:raise ValidationError(4005)
        return freeze(self.rpc.call('getaddressinfo',[address.text]))

    def history(self,*,count=100,skip=0):
        self._scoped()
        if type(count) is not int or not 1<=count<=1000 or type(skip) is not int or not 0<=skip<=1000000:raise ValidationError(4005)
        values=self.rpc.call('listtransactions',['*',count,skip,False])
        if type(values) is not list or len(values)>count:raise ValidationError(4005)
        return tuple(WalletHistoryEntry(hash_identifier(field_value(v,'txid',str)),SignedAmount.from_rpc(v.get('amount')),
            field_value(v,'confirmations',int),field_value(v,'category',str),freeze(v)) for v in values)

    def lock(self,*,operation_id,authorize=False):
        self._scoped();return self._mutate('walletlock',[],operation_id,authorize,{})

    def unlock(self,passphrase,*,seconds,operation_id,authorize=False):
        self._scoped()
        if type(seconds) is not int or not 1<=seconds<=100000000:raise ValidationError(4005)
        return self._mutate('walletpassphrase',[_secret(passphrase),seconds],operation_id,authorize,dict(seconds=seconds))

    def backup(self,node_path,*,operation_id,authorize=False):
        self._scoped();return self._mutate('backupwallet',[_path(node_path)],operation_id,authorize,dict(node_path=node_path))

    def restore(self,name,node_path,*,issued_ranges_reconciled=False,operation_id,authorize=False):
        if self.rpc.endpoint.wallet is not None:raise ValidationError(4005)
        # Core cannot know if an older backup omitted previously issued addresses.
        if issued_ranges_reconciled is not True:raise FinancialSafetyError(8011,execution_state=ExecutionState.NOT_SUBMITTED)
        return self._mutate('restorewallet',[_name(name),_path(node_path),False],operation_id,authorize,
            dict(wallet=name,node_path=node_path,issued_ranges_reconciled=True))

    def rescan(self,start=0,stop=None,*,operation_id,authorize=False,readiness_timeout=10):
        self._scoped()
        if type(start) is not int or not 0<=start<2**31 or stop is not None and (type(stop) is not int or not start<=stop<2**31):raise ValidationError(4005)
        if type(readiness_timeout) is not int or not 0<=readiness_timeout<=60:raise ValidationError(4005)
        def decode(value):
            first=field_value(value,'start_height',int)
            last=field_value(value,'stop_height',int,nullable=True)
            chain=self.rpc.call('getblockchaininfo')
            if first==0 and last==chain.get('blocks'):
                # Core schedules native group catch-up after the rescan RPC has
                # returned. Wait only for that known transient state, using reads;
                # never repeat the rescan or clear a recovery hold prematurely.
                deadline=time.monotonic()+readiness_timeout
                while True:
                    current=self.rpc.call('getblockchaininfo')
                    wallet=self.rpc.call('getwalletinfo')
                    ready=WalletReadiness.evaluate(current,wallet)
                    if current.get('bestblockhash')!=chain.get('bestblockhash'):raise FinancialSafetyError(8011)
                    if ready.ready:
                        if self.rpc.call('getbestblockhash')!=ready.observed_tip:raise FinancialSafetyError(8011)
                        return freeze(value)
                    transient={'accounting_incomplete','pq_group_catchup_pending','recovery_incomplete'}
                    remaining=deadline-time.monotonic()
                    if (wallet.get('pq_group_catchup_pending') is not True
                            or not set(ready.reasons)<=transient or remaining<=0):raise FinancialSafetyError(8011)
                    time.sleep(min(0.2,remaining))
            if self.journal.recovery_required(self._operations._scope()):raise FinancialSafetyError(8011)
            return freeze(value)
        result=self._mutate('rescanblockchain',[start] if stop is None else [start,stop],operation_id,authorize,dict(start=start,stop=stop),decode)
        if start==0:self.journal._complete_recovery(self._operations._scope())
        return result

    def scan_progress(self):self._scoped();return self.info().scanning

    def abort_rescan(self,*,operation_id,authorize=False):
        self._scoped();return self._mutate('abortrescan',[],operation_id,authorize,{})


__all__=['WalletClient','WalletBalances','WalletHistoryEntry','WalletReadiness']
