# SPDX-License-Identifier: MIT
"""Verified synchronous RPC client with conservative execution policy."""
from enum import Enum
from contextlib import contextmanager
import math
import random
import re
import threading
import time
from mercatura.network import _supported_core_version
from .codec import JSONRPCCodec, RPCRequest
from .config import Endpoint, CredentialProvider, CookieCredentials
from .transport import HTTPTransport
from mercatura.errors import (MercaturaError, CompatibilityError, FinancialSafetyError,
                             HTTPError, TransportError, ProtocolError, ExecutionState)

# Explicit, small qualified read-only registry; never infer safety from a name prefix.
READ_ONLY = frozenset(('getprivatebroadcastinfo','getblockchaininfo','getnetworkinfo','getblockhash','getblockcount',
    'getbestblockhash','getblockheader','getblock','getblockstats','getdifficulty',
    'getmempoolinfo','getrawmempool','getpeerinfo','getconnectioncount','getmininginfo',
    'gettxout','getrawtransaction','decoderawtransaction','decodepsbt','analyzepsbt',
    'getwalletinfo','getbalances','getbalance','listunspent','listtransactions',
    'gettransaction','getaddressinfo','validateaddress','estimatesmartfee','listwallets',
    'listwalletdir','listlockunspent','listsinceblock','getaddressesbylabel','gettxoutsetinfo','getemissioninfo','getdeploymentinfo','getzmqnotifications','help'))
ADMIN_MUTATIONS=frozenset(('ping','setnetworkactive','scantxoutset'))


from .methods import method_registry
METHODS=method_registry(READ_ONLY,ADMIN_MUTATIONS)

class ConnectionState(str,Enum):
    DISCONNECTED='DISCONNECTED'
    CONNECTING='CONNECTING'
    VERIFYING='VERIFYING'
    READY='READY'
    DEGRADED='DEGRADED'
    CLOSED='CLOSED'


class RPCClient:
    def __init__(self, endpoint: Endpoint, credentials: CredentialProvider, *, transport=None,
                 timeout: float = 60, maximum_retries: int = 2, max_response_bytes: int = 67108864):
        if type(endpoint) is not Endpoint or endpoint.wallet is not None: raise ValueError('root Endpoint required')
        if type(timeout) not in (int,float) or not math.isfinite(timeout) or timeout<=0: raise ValueError('positive finite timeout required')
        if type(maximum_retries) is not int or not 0<=maximum_retries<=2: raise ValueError('maximum retries must be 0..2')
        if not callable(getattr(credentials,'get_credentials',None)): raise ValueError('credential provider required')
        self.endpoint=endpoint;self.credentials=credentials;self.codec=JSONRPCCodec(response_limit=max_response_bytes,allow_large_response=type(max_response_bytes) is int and max_response_bytes>67108864)
        self.timeout=timeout;self.maximum_retries=maximum_retries
        self._root=self;self._closed=False;self._state=ConnectionState.DISCONNECTED
        self._lock=threading.RLock();self._chain=None;self._node=None
        self.transport=transport if transport is not None else HTTPTransport(endpoint,response_limit=max_response_bytes,allow_large_response=max_response_bytes>67108864)
        try:self.transport.set_connection_verifier(self._verify_connection)
        except (AttributeError,ValueError):raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED) from None

    @property
    def state(self): return ConnectionState.CLOSED if self._closed else self._root._state
    @property
    def synchronized(self):
        chain=self._root._chain
        return (self.state==ConnectionState.READY and type(chain) is dict
                and chain.get('initialblockdownload') is False
                and type(chain.get('blocks')) is int and type(chain.get('headers')) is int
                and 0<=chain['blocks']==chain['headers'])
    @property
    def financially_ready(self):
        # Node connectivity/sync cannot establish wallet recovery/accounting readiness.
        return False

    def _verify_connection(self,connection,deadline,cancel):
        self._state=ConnectionState.VERIFYING
        try:
            def query(method,params):
                if cancel is not None and cancel.is_set(): raise TransportError(1007,execution_state=ExecutionState.NOT_SUBMITTED)
                if time.monotonic()>=deadline:raise TransportError(1004,execution_state=ExecutionState.NOT_SUBMITTED)
                request=RPCRequest(method,params)
                if connection.sock is None:raise TransportError(1005,execution_state=ExecutionState.NOT_SUBMITTED)
                connection.sock.settimeout(min(30,max(.001,deadline-time.monotonic())))
                connection.request('POST','/',body=self.codec.encode(request),headers={'Content-Type':'application/json','Authorization':self.credentials.get_credentials().basic_header(),'Accept-Encoding':'identity'})
                response=connection.getresponse()
                if response.status!=200:
                    raise HTTPError(2002 if response.status==401 else 2003 if response.status==403 else 2001,http_status=response.status,
                                    execution_state=ExecutionState.REJECTED if response.status in (401,403) else ExecutionState.AMBIGUOUS)
                body=response.read(self.codec.response_limit+1)
                if len(body)>self.codec.response_limit:raise ProtocolError(3003)
                decoded=self.codec.decode(body,request.request_id)
                if decoded.error is not None:raise decoded.error
                return decoded.result
            chain=query('getblockchaininfo',[])
            genesis=query('getblockhash',[0])
            node=query('getnetworkinfo',[])
            if type(chain) is not dict or type(node) is not dict:raise ProtocolError(3003)
            challenge=chain.get('signet_challenge')
            if self.endpoint.network.expected_signet_challenge is not None:
                if type(challenge) is not str or len(challenge)>20000 or len(challenge)%2 or re.fullmatch('[0-9a-fA-F]+',challenge) is None:raise CompatibilityError(5010)
                try:challenge=bytes.fromhex(challenge)
                except ValueError:raise CompatibilityError(5010) from None
            try:self.endpoint.network.verify_identity(chain.get('chain'),genesis,signet_challenge=challenge)
            except ValueError:raise CompatibilityError(5001) from None
            if not _supported_core_version(node.get('version')):raise CompatibilityError(5003)
            for key in ('blocks','headers'):
                if type(chain.get(key)) is not int or chain[key]<0:raise ProtocolError(3003)
            if type(chain.get('initialblockdownload')) is not bool:raise ProtocolError(3003)
            self._chain=chain;self._node=node;self._state=ConnectionState.READY
        except Exception:
            self._state=ConnectionState.DEGRADED
            raise

    def for_wallet(self,name: str):
        if self.endpoint.wallet is not None:raise ValueError('wallet scope already selected')
        endpoint=self.endpoint.for_wallet(name)
        child=object.__new__(RPCClient)
        child.__dict__.update(self.__dict__)
        child.endpoint=endpoint;child._root=self._root;child._closed=False
        return child

    def _check(self):
        if self._closed or self._root._closed:raise TransportError(1006,execution_state=ExecutionState.NOT_SUBMITTED)

    @contextmanager
    def _operation_lock(self,deadline,cancel):
        while True:
            self._check()
            if cancel is not None and cancel.is_set():raise TransportError(1007,execution_state=ExecutionState.NOT_SUBMITTED)
            remaining=deadline-time.monotonic()
            if remaining<=0:raise TransportError(1004,execution_state=ExecutionState.NOT_SUBMITTED)
            if self._lock.acquire(timeout=min(.05,remaining)):break
        try:yield
        finally:self._lock.release()

    def call(self,method: str,params=None,*,authorize_mutation: bool = False,timeout: float | None = None,cancel=None):
        return self._invoke(method,params,authorize_mutation=authorize_mutation,timeout=timeout,cancel=cancel)

    def _controlled_call(self,method,params,*,timeout=None,cancel=None):
        # Internal one-shot boundary for explicitly authorized, journal-backed APIs.
        if method not in ('createrawtransaction','fundrawtransaction','createpsbt','converttopsbt',
                          'walletcreatefundedpsbt','walletprocesspsbt','finalizepsbt',
                          'signrawtransactionwithwallet','testmempoolaccept','sendrawtransaction',
                          'createwallet','loadwallet','unloadwallet','getnewaddress','getnewmercaweaveaddress',
                          'walletlock','walletpassphrase','backupwallet','restorewallet','rescanblockchain','abortrescan'):
            raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED)
        return self._invoke(method,params,timeout=timeout,cancel=cancel,controlled=True)

    def _invoke(self,method,params,*,authorize_mutation=False,timeout=None,cancel=None,controlled=False):
        self._check()
        request=RPCRequest(method,[] if params is None else params)
        metadata=METHODS.get(method)
        if metadata is not None and metadata.wallet_scope=='wallet_required' and self.endpoint.wallet is None:
            from mercatura.errors import WalletError
            raise WalletError(6001,execution_state=ExecutionState.NOT_SUBMITTED)
        readonly=method in READ_ONLY
        if not readonly and not controlled:
            # Financial and unknown operations remain unavailable until journal-backed
            # transaction workflows are installed; raw RPC cannot bypass this boundary.
            if method not in ADMIN_MUTATIONS:raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED)
            if authorize_mutation is not True:raise FinancialSafetyError(8011,execution_state=ExecutionState.NOT_SUBMITTED)
        budget=self.timeout if timeout is None else timeout
        if type(budget) not in (int,float) or not math.isfinite(budget) or budget<=0:raise ValueError('positive finite timeout required')
        deadline=time.monotonic()+budget
        payload=self.codec.encode(request)
        cookie_refreshed=False
        with self._operation_lock(deadline,cancel):
            for attempt in range(self.maximum_retries+1):
                self._check()
                if self._root._state==ConnectionState.DISCONNECTED:self._root._state=ConnectionState.CONNECTING
                try:
                    response=self.transport.request(payload,self.credentials.get_credentials(),path=self.endpoint.path,deadline=deadline,cancel=cancel)
                    if response.status!=200:raise HTTPError(2001,http_status=response.status)
                    decoded=self.codec.decode(response.body,request.request_id)
                    if decoded.error is not None:raise decoded.error
                    if method=='getblockchaininfo':self._root._chain=decoded.result
                    return decoded.result
                except MercaturaError as error:
                    if controlled:
                        error.retryable=False
                        if error.execution_state in (ExecutionState.AMBIGUOUS,ExecutionState.RPC_ERROR):
                            error.reconciliation_required=True
                    if isinstance(error,TransportError):self._root._state=ConnectionState.DEGRADED
                    if (readonly and isinstance(self.credentials,CookieCredentials) and isinstance(error,HTTPError)
                            and error.sdk_code==2002 and error.execution_state==ExecutionState.REJECTED
                            and not cookie_refreshed and attempt<self.maximum_retries):
                        self.credentials.get_credentials(refresh=True)
                        cookie_refreshed=True
                        continue
                    transient=isinstance(error,TransportError) and error.sdk_code in (1001,1002,1003,1004,1005,1008)
                    if controlled or not readonly or not transient or attempt>=self.maximum_retries:raise
                    delay=min(5,.5*(2**attempt)*random.uniform(.8,1.2))
                    if time.monotonic()+delay>=deadline:raise
                    if cancel is not None:
                        if cancel.wait(delay):raise TransportError(1007,execution_state=error.execution_state)
                    else:time.sleep(delay)

    def batch(self, requests: list[RPCRequest], *, timeout: float | None = None,cancel=None):
        self._check()
        if type(requests) is not list or any(type(r) is not RPCRequest or r.method not in READ_ONLY or
                (METHODS[r.method].wallet_scope=='wallet_required' and self.endpoint.wallet is None) for r in requests):
            raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED)
        payload=self.codec.encode_batch(requests)
        budget=self.timeout if timeout is None else timeout
        if type(budget) not in (int,float) or not math.isfinite(budget) or budget<=0:raise ValueError('positive finite timeout required')
        deadline=time.monotonic()+budget
        with self._operation_lock(deadline,cancel):
            self._check()
            try:
                response=self.transport.request(payload,self.credentials.get_credentials(),path=self.endpoint.path,deadline=deadline,cancel=cancel)
                if response.status!=200:raise HTTPError(2001,http_status=response.status)
                return self.codec.decode_batch(response.body,[r.request_id for r in requests])
            except TransportError:
                self._root._state=ConnectionState.DEGRADED
                raise

    def close(self):
        self._closed=True
        if self._root is self:self.transport.close();self._state=ConnectionState.CLOSED

    def __enter__(self):self._check();return self
    def __exit__(self,*args):self.close()
