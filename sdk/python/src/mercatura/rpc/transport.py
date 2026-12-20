# SPDX-License-Identifier: MIT
"""Bounded standard-library HTTP transport, without retries or redirects."""
from dataclasses import dataclass, field
import http.client
import math
import socket
import ssl
import threading
import time
import sys
from typing import Protocol
from .config import Endpoint, Credentials
from mercatura.errors import TransportError, HTTPError, ResourceError, ExecutionState, MercaturaError


@dataclass(frozen=True)
class TransportResponse:
    status: int
    body: bytes = field(repr=False)


class Transport(Protocol):
    def request(self, payload: bytes, credentials: Credentials, *, path: str | None = None,
                deadline: float | None = None, cancel: threading.Event | None = None) -> TransportResponse: ...
    def set_connection_verifier(self, verifier) -> None: ...
    def close(self) -> None: ...


def _interrupt_socket(connection_socket):
    try:
        # Interrupt the descriptor without changing the TLS wrapper's state.
        socket.socket.shutdown(connection_socket,socket.SHUT_RDWR)
    except OSError:
        pass


class HTTPTransport:
    def __init__(self, endpoint: Endpoint, *, connection_timeout: float = 5,
                 response_timeout: float = 30, total_timeout: float = 60,
                 pool_timeout: float = 5, idle_timeout: float = 60,
                 max_connections: int = 4, max_queued: int = 256,
                 request_limit: int = 16777216, response_limit: int = 67108864, allow_large_response: bool = False):
        if type(endpoint) is not Endpoint: raise ValueError('Endpoint required')
        for value in (connection_timeout,response_timeout,total_timeout,pool_timeout,idle_timeout):
            if type(value) not in (int,float) or not math.isfinite(value) or value<=0:
                raise ValueError('finite positive transport timeouts required')
        if type(allow_large_response) is not bool:raise ValueError("explicit response authorization required")
        for value,maximum in ((max_connections,4),(max_queued,256),(request_limit,16777216),(response_limit,sys.maxsize if allow_large_response else 67108864)):
            if type(value) is not int or not 1<=value<=maximum: raise ValueError('invalid transport resource limit')
        self.endpoint=endpoint
        self.connection_timeout=connection_timeout; self.response_timeout=response_timeout
        self.total_timeout=total_timeout; self.pool_timeout=pool_timeout; self.idle_timeout=idle_timeout
        self.max_connections=max_connections; self.max_queued=max_queued
        self.request_limit=request_limit; self.response_limit=response_limit
        self._condition=threading.Condition(); self._closed=False; self._active=0; self._queued=0
        self._idle=[]; self._connections=set(); self._connection_verifier=None

    def set_connection_verifier(self, verifier) -> None:
        with self._condition:
            if self._active or self._connections or self._connection_verifier is not None or not callable(verifier):
                raise ValueError('connection verifier must be installed once before use')
            self._connection_verifier=verifier

    def _check(self, deadline, cancel, submitted=False):
        state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED
        if self._closed: raise TransportError(1006,execution_state=state)
        if cancel is not None and cancel.is_set(): raise TransportError(1007,execution_state=state)
        if time.monotonic()>=deadline: raise TransportError(1004,execution_state=state)

    def _acquire(self, deadline, cancel):
        with self._condition:
            self._check(deadline,cancel)
            if self._active>=self.max_connections:
                if self._queued>=self.max_queued: raise ResourceError(9006,execution_state=ExecutionState.NOT_SUBMITTED)
                self._queued+=1
                try:
                    pool_end=min(deadline,time.monotonic()+self.pool_timeout)
                    while self._active>=self.max_connections:
                        self._check(deadline,cancel)
                        remaining=pool_end-time.monotonic()
                        if remaining<=0: raise TransportError(1008,execution_state=ExecutionState.NOT_SUBMITTED)
                        self._condition.wait(min(remaining,0.05))
                finally:self._queued-=1
            self._check(deadline,cancel)
            self._active+=1
            now=time.monotonic()
            while self._idle:
                connection,used=self._idle.pop()
                if now-used<self.idle_timeout:return connection
                connection.close();self._connections.discard(connection)
            return None

    def request(self, payload: bytes, credentials: Credentials, *, path: str | None = None,
                deadline: float | None = None, cancel: threading.Event | None = None) -> TransportResponse:
        if type(payload) is not bytes or type(credentials) is not Credentials: raise ValueError('exact payload and credentials required')
        if len(payload)>self.request_limit: raise ResourceError(9001,execution_state=ExecutionState.NOT_SUBMITTED)
        if deadline is not None and (type(deadline) not in (int,float) or not math.isfinite(deadline)):
            raise ValueError('finite monotonic deadline required')
        endpoint_path=self.endpoint.path if path is None else path
        # Routing may change wallet scope only, never origin, scheme or host.
        if type(endpoint_path) is not str or len(endpoint_path)>4096 or not (endpoint_path=='/' or endpoint_path.startswith('/wallet/')) or any(c in endpoint_path for c in '\r\n?#') or not endpoint_path.isascii():
            raise ValueError('invalid explicit RPC path')
        if self.endpoint.wallet is not None and endpoint_path!=self.endpoint.path: raise ValueError('wallet fallback prohibited')
        end=deadline if deadline is not None else time.monotonic()+self.total_timeout
        connection=self._acquire(end,cancel); reusable=False; submitted=False
        deadline_timer=None
        try:
            self._check(end,cancel)
            new_connection=connection is None
            if new_connection:
                timeout=min(self.connection_timeout,end-time.monotonic())
                if self.endpoint.scheme=='https':
                    connection=http.client.HTTPSConnection(self.endpoint.host,self.endpoint.port,timeout=timeout,context=self.endpoint.tls_context())
                else:connection=http.client.HTTPConnection(self.endpoint.host,self.endpoint.port,timeout=timeout)
                # Only the explicit connect/verify path may open a socket.
                # http.client otherwise reconnects inside send() after a close race.
                connection.auto_open=0
                with self._condition:
                    self._check(end,cancel)
                    self._connections.add(connection)
                connection.connect()
            current_socket=connection.sock
            if current_socket is None: raise TransportError(1006,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED)
            self._check(end,cancel)
            # A buffered HTTP read can perform many socket reads. The socket's
            # inactivity timeout alone cannot enforce an absolute deadline.
            timer=threading.Timer(max(0,end-time.monotonic()),_interrupt_socket,(current_socket,))
            timer.daemon=True
            timer.start()
            deadline_timer=timer
            if new_connection and self._connection_verifier is not None:
                self._connection_verifier(connection,end,cancel)
            self._check(end,cancel)
            if connection.sock is not current_socket:
                raise TransportError(1006,execution_state=ExecutionState.NOT_SUBMITTED)
            current_socket.settimeout(min(self.response_timeout,max(.001,end-time.monotonic())))
            # A failure in request() can occur after partial transmission.
            submitted=True
            connection.request('POST',endpoint_path,body=payload,headers={'Content-Type':'application/json','Authorization':credentials.basic_header(),'Accept-Encoding':'identity'})
            self._check(end,cancel,True)
            current_socket=connection.sock
            if current_socket is None: raise TransportError(1006,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED)
            current_socket.settimeout(min(self.response_timeout,max(.001,end-time.monotonic())))
            response=connection.getresponse()
            if 300<=response.status<=399: raise HTTPError(2009,http_status=response.status)
            if response.status in (401,403):
                raise HTTPError(2002 if response.status==401 else 2003,http_status=response.status,execution_state=ExecutionState.REJECTED)
            if response.getheader('Content-Encoding','identity').lower()!='identity': raise HTTPError(2001,http_status=response.status)
            lengths=response.headers.get_all('Content-Length',[])
            if len(lengths)>1 or (lengths and (not lengths[0].isascii() or not lengths[0].isdigit())):
                raise HTTPError(2001,http_status=response.status)
            if lengths and (len(lengths[0])>20 or int(lengths[0])>self.response_limit): raise ResourceError(9002)
            if lengths and response.getheader('Transfer-Encoding') is not None: raise HTTPError(2001,http_status=response.status)
            parts=[];size=0
            while True:
                self._check(end,cancel,True)
                current_socket.settimeout(min(self.response_timeout,max(.001,end-time.monotonic())))
                chunk=response.read(min(65536,self.response_limit-size+1))
                if not chunk:break
                size+=len(chunk)
                if size>self.response_limit:raise ResourceError(9002)
                parts.append(chunk)
            if lengths and size!=int(lengths[0]):raise HTTPError(2001,http_status=response.status)
            self._check(end,cancel,True)
            reusable=not response.will_close
            return TransportResponse(response.status,b''.join(parts))
        except ssl.SSLCertVerificationError:
            raise HTTPError(2007,execution_state=ExecutionState.NOT_SUBMITTED) from None
        except MercaturaError:
            if time.monotonic()>=end:raise TransportError(1004,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED) from None
            raise
        except (socket.timeout,TimeoutError):
            code=1004 if time.monotonic()>=end else (1003 if submitted else 1002)
            raise TransportError(code,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED) from None
        except (OSError,http.client.HTTPException):
            if time.monotonic()>=end:raise TransportError(1004,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED) from None
            raise TransportError(1005 if submitted else 1001,execution_state=ExecutionState.AMBIGUOUS if submitted else ExecutionState.NOT_SUBMITTED) from None
        finally:
            if deadline_timer is not None:
                deadline_timer.cancel()
                deadline_timer.join()
            with self._condition:
                self._active-=1
                if connection is not None:
                    if reusable and not self._closed and time.monotonic()<end:self._idle.append((connection,time.monotonic()))
                    else:connection.close();self._connections.discard(connection)
                self._condition.notify_all()

    def close(self) -> None:
        with self._condition:
            self._closed=True
            for connection in self._connections: connection.close()
            self._idle.clear();self._connections.clear();self._condition.notify_all()

    def __enter__(self):
        if self._closed:raise TransportError(1006,execution_state=ExecutionState.NOT_SUBMITTED)
        return self

    def __exit__(self,*args):self.close()
