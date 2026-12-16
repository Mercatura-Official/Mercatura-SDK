# SPDX-License-Identifier: MIT
"""Precision-preserving JSON-RPC 2.0 with pre-parser resource enforcement."""
from dataclasses import dataclass, field
from decimal import Decimal, InvalidOperation
import json
import re
import uuid
import sys
from mercatura.amounts import Amount
from mercatura.errors import ProtocolError, ResourceError, CoreRPCError, ExecutionState


def _protocol(code):
    return ProtocolError(code)


@dataclass(frozen=True)
class RPCRequest:
    method: str
    params: list | tuple | dict = field(default_factory=list, repr=False)
    request_id: str = field(default_factory=lambda: uuid.uuid4().hex)

    def __post_init__(self):
        if not isinstance(self.method,str) or re.fullmatch(r'[A-Za-z][A-Za-z0-9_]{0,127}',self.method) is None:
            raise ProtocolError(3012,execution_state=ExecutionState.NOT_SUBMITTED)
        if type(self.params) not in (list,tuple,dict) or not isinstance(self.request_id,str) or not 1 <= len(self.request_id) <= 256:
            raise ProtocolError(3012,execution_state=ExecutionState.NOT_SUBMITTED)

    def as_object(self):
        return dict(jsonrpc='2.0',id=self.request_id,method=self.method,params=self.params)


@dataclass(frozen=True)
class RPCResponse:
    request_id: str
    result: object = field(default=None,repr=False)
    error: CoreRPCError | None = None
    additional_fields: dict = field(default_factory=dict,repr=False)
    error_data_present: bool = False
    error_data: object = field(default=None,repr=False)

    @property
    def successful(self): return self.error is None


@dataclass(frozen=True)
class JSONRPCCodec:
    request_limit: int = 16777216
    response_limit: int = 67108864
    depth_limit: int = 64
    numeric_limit: int = 256
    batch_limit: int = 100
    allow_large_response: bool = False

    def __post_init__(self):
        if type(self.allow_large_response) is not bool:raise ValueError("explicit response authorization required")
        for value,maximum in ((self.request_limit,16777216),(self.response_limit,sys.maxsize if self.allow_large_response else 67108864),
                              (self.depth_limit,64),(self.numeric_limit,256),(self.batch_limit,100)):
            if type(value) is not int or not 1 <= value <= maximum:
                raise ValueError('codec limits must be positive and within approved ceilings')

    def _scan(self,text):
        # Count nesting and numeric token length before allocating the JSON tree.
        depth=0; quoted=False; escaped=False; numeric=0
        for ch in text:
            if quoted:
                if escaped: escaped=False
                elif ch=='\\': escaped=True
                elif ch=='"': quoted=False
                continue
            if ch=='"': quoted=True; numeric=0
            elif ch in '[{':
                depth+=1; numeric=0
                if depth>self.depth_limit: raise ResourceError(9003)
            elif ch in ']}': depth-=1; numeric=0
            elif ch in '-+0123456789.eE':
                numeric+=1
                if numeric>self.numeric_limit: raise ResourceError(9004)
            else: numeric=0

    def loads(self,payload: bytes):
        if type(payload) is not bytes: raise ProtocolError(3001)
        if len(payload)>self.response_limit: raise ResourceError(9002)
        try: text=payload.decode('utf-8',errors='strict')
        except UnicodeError: raise ProtocolError(3001) from None
        self._scan(text)
        def pairs(items):
            result={}
            for key,value in items:
                if key in result: raise ProtocolError(3005)
                result[key]=value
            return result
        def constant(value): raise ProtocolError(3001)
        def number(token):
            if len(token)>self.numeric_limit: raise ResourceError(9004)
            return Decimal(token)
        try:
            value=json.loads(text,parse_float=number,parse_int=int,parse_constant=constant,object_pairs_hook=pairs)
        except (json.JSONDecodeError,UnicodeError,RecursionError,ValueError,InvalidOperation):
            raise ProtocolError(3001) from None
        def check_strings(item):
            if isinstance(item,str): item.encode('utf-8',errors='strict')
            elif isinstance(item,list):
                for child in item: check_strings(child)
            elif isinstance(item,dict):
                for key,child in item.items(): check_strings(key);check_strings(child)
        try: check_strings(value)
        except UnicodeError: raise ProtocolError(3001) from None
        return value

    def dumps(self,value) -> bytes:
        pieces=[]; used=0
        def emit(text):
            nonlocal used
            chunk=text.encode('utf-8',errors='strict');used+=len(chunk)
            if used>self.request_limit: raise ResourceError(9001,execution_state=ExecutionState.NOT_SUBMITTED)
            pieces.append(chunk)
        def write(item,depth):
            if type(item) in (list,tuple,dict) and depth>=self.depth_limit: raise ResourceError(9003,execution_state=ExecutionState.NOT_SUBMITTED)
            if item is None: emit('null')
            elif type(item) is bool: emit('true' if item else 'false')
            elif isinstance(item,Amount): emit(str(item))
            elif type(item) is int:
                if item.bit_length()>self.numeric_limit*4: raise ResourceError(9004)
                text=str(item)
                if len(text)>self.numeric_limit: raise ResourceError(9004)
                emit(text)
            elif type(item) is Decimal:
                if not item.is_finite() or len(item.as_tuple().digits)>self.numeric_limit: raise ProtocolError(3012)
                text=str(item)
                if len(text)>self.numeric_limit: raise ResourceError(9004)
                emit(text)
            elif type(item) is str:
                if len(item)>self.request_limit: raise ResourceError(9001)
                emit(json.dumps(item,ensure_ascii=False))
            elif type(item) in (list,tuple):
                emit('[')
                for i,child in enumerate(item):
                    if i: emit(',')
                    write(child,depth+1)
                emit(']')
            elif type(item) is dict:
                emit('{')
                for i,(key,child) in enumerate(item.items()):
                    if type(key) is not str: raise ProtocolError(3012)
                    if i: emit(',')
                    write(key,depth+1);emit(':');write(child,depth+1)
                emit('}')
            else: raise ProtocolError(3012,execution_state=ExecutionState.NOT_SUBMITTED)
        try: write(value,0)
        except (UnicodeError,RecursionError): raise ProtocolError(3012,execution_state=ExecutionState.NOT_SUBMITTED) from None
        return b''.join(pieces)

    def encode(self,request: RPCRequest) -> bytes:
        if type(request) is not RPCRequest: raise ProtocolError(3012)
        return self.dumps(request.as_object())

    def encode_batch(self,requests: list[RPCRequest]) -> bytes:
        if type(requests) is not list or not 1<=len(requests)<=self.batch_limit: raise ResourceError(9005)
        if any(type(r) is not RPCRequest for r in requests): raise ProtocolError(3012)
        if len({r.request_id for r in requests})!=len(requests): raise ProtocolError(3008)
        return self.dumps([r.as_object() for r in requests])

    def _response(self,value,expected):
        if type(value) is not dict: raise ProtocolError(3003)
        if value.get('jsonrpc')!='2.0': raise ProtocolError(3002)
        if type(value.get('id')) is not str or value['id']!=expected: raise ProtocolError(3004)
        if ('result' in value)==('error' in value): raise ProtocolError(3003)
        extra={k:v for k,v in value.items() if k not in ('jsonrpc','id','result','error')}
        if 'result' in value: return RPCResponse(expected,result=value['result'],additional_fields=extra)
        err=value['error']
        if type(err) is not dict or type(err.get('code')) is not int or not -2**31<=err['code']<2**31 or type(err.get('message')) is not str:
            raise ProtocolError(3006)
        # Unknown remote error data is retained only as an explicit redaction marker.
        return RPCResponse(expected,error=CoreRPCError(err['code']),additional_fields=extra,
                           error_data_present='data' in err,error_data='[REDACTED]' if 'data' in err else None)

    def decode(self,payload: bytes,expected_id: str) -> RPCResponse:
        return self._response(self.loads(payload),expected_id)

    def decode_batch(self,payload: bytes,expected_ids: list[str]) -> list[RPCResponse]:
        if type(expected_ids) is not list or not 1<=len(expected_ids)<=self.batch_limit or any(type(v) is not str for v in expected_ids): raise ProtocolError(3011)
        if len(set(expected_ids))!=len(expected_ids): raise ProtocolError(3008)
        values=self.loads(payload)
        if type(values) is not list or not 1<=len(values)<=self.batch_limit: raise ProtocolError(3011)
        indexed={}
        for value in values:
            if type(value) is not dict or type(value.get('id')) is not str: raise ProtocolError(3003)
            identity=value['id']
            if identity in indexed: raise ProtocolError(3008)
            if identity not in expected_ids: raise ProtocolError(3009)
            indexed[identity]=self._response(value,identity)
        if len(indexed)!=len(expected_ids): raise ProtocolError(3007)
        return [indexed[identity] for identity in expected_ids]
