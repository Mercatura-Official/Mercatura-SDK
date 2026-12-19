# SPDX-License-Identifier: MIT
"""Bounded HTTPS to explicit administrator-pinned destinations; no runtime DNS."""
from dataclasses import dataclass,field
import errno
import http.client
import io
import ipaddress
import re
import select
import socket
import ssl
import time
from urllib.parse import urlsplit
from mercatura.errors import ValidationError,ResourceError
from .webhook_auth import AUTH_HEADERS,WebhookRetryPolicy


@dataclass(frozen=True)
class WebhookEndpoint:
    url: str=field(repr=False)
    pinned_ips: tuple[str,...]=()
    permitted_private_ips: tuple[str,...]=()

    def __post_init__(self):
        if type(self.url) is not str or not 1<=len(self.url)<=2048 or any(not 33<=ord(c)<=126 for c in self.url) or '\\' in self.url:raise ValidationError(4005)
        try:
            value=urlsplit(self.url);host=value.hostname;port=443 if value.port is None else value.port
            if value.scheme!='https' or host is None or value.username is not None or value.password is not None or value.fragment or not 1<=port<=65535:raise ValueError()
            try:literal=ipaddress.ip_address(host)
            except ValueError:
                literal=None
                if len(host)>253 or any(re.fullmatch(r'[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?',label) is None for label in host.split('.')):raise ValueError()
            if type(self.pinned_ips) is not tuple or type(self.permitted_private_ips) is not tuple or len(self.permitted_private_ips)>8:raise ValueError()
            pins=(str(literal),) if not self.pinned_ips and literal is not None else self.pinned_ips
            if not 1<=len(pins)<=4 or len(set(pins))!=len(pins):raise ValueError()
            permitted=tuple(ipaddress.ip_address(ip) for ip in self.permitted_private_ips)
            normalized=[]
            for pin in pins:
                if type(pin) is not str or '%' in pin:raise ValueError()
                address=ipaddress.ip_address(pin);effective=address.ipv4_mapped if address.version==6 and address.ipv4_mapped else address
                if address.is_multicast or address.is_unspecified or effective.is_link_local:raise ValueError()
                if not effective.is_global and address not in permitted:raise ValueError()
                if literal is not None and address!=literal:raise ValueError()
                normalized.append(str(address))
            object.__setattr__(self,'pinned_ips',tuple(normalized))
            object.__setattr__(self,'permitted_private_ips',tuple(str(ip) for ip in permitted))
        except (ValueError,TypeError,AttributeError):raise ValidationError(4005) from None

    def to_dict(self):return dict(url=self.url,pinned_ips=list(self.pinned_ips),permitted_private_ips=list(self.permitted_private_ips))


def _wait(sock,deadline,write):
    while True:
        remaining=deadline-time.monotonic()
        if remaining<=0:raise TimeoutError()
        try:readable,writable,_=select.select([] if write else [sock],[sock] if write else [],[],remaining)
        except InterruptedError:continue
        if readable or writable:return
        raise TimeoutError()


def _io(sock,deadline,operation):
    while True:
        if time.monotonic()>=deadline:raise TimeoutError()
        try:return operation()
        except ssl.SSLWantReadError:_wait(sock,deadline,False)
        except ssl.SSLWantWriteError:_wait(sock,deadline,True)


class _ResponseReader(io.RawIOBase):
    def __init__(self,sock,deadline,maximum):self.sock=sock;self.deadline=deadline;self.maximum=maximum;self.received=0
    def readable(self):return True
    def readinto(self,buffer):
        view=memoryview(buffer)[:min(len(buffer),self.maximum-self.received+1)]
        count=_io(self.sock,self.deadline,lambda:self.sock.recv_into(view))
        self.received+=count
        if self.received>self.maximum:raise ResourceError(9011)
        return count


class _ResponseSocket:
    def __init__(self,reader):self.reader=reader
    def makefile(self,*args,**kwargs):return io.BufferedReader(self.reader)


@dataclass(frozen=True)
class WebhookHTTPResult:
    status: int
    response_bytes: int
    tls_version: str


class PinnedWebhookHTTPS:
    """No redirects/proxies/DNS; one absolute deadline includes TLS and reads.

    Integrators resolve DNS administratively and explicitly register validated
    addresses. A hostname requires pins; TLS still verifies its original name.
    Private resources require an exact authorized IP. Link-local/metadata,
    multicast and unspecified addresses are never qualified destinations.
    """
    def __init__(self,endpoint: WebhookEndpoint,*,tls_context=None):
        if type(endpoint) is not WebhookEndpoint:raise ValidationError(4005)
        context=ssl.create_default_context() if tls_context is None else tls_context
        self._validate_tls(context)
        self.endpoint=endpoint;self.context=context

    @staticmethod
    def _validate_tls(context):
        if (not isinstance(context,ssl.SSLContext) or context.verify_mode!=ssl.CERT_REQUIRED or context.check_hostname is not True
                or context.minimum_version<ssl.TLSVersion.TLSv1_2 or context.keylog_filename is not None):raise ValidationError(4005)

    def post(self,headers: dict,body: bytes,policy: WebhookRetryPolicy) -> WebhookHTTPResult:
        self._validate_tls(self.context)
        if type(self.endpoint) is not WebhookEndpoint:raise ValidationError(4005)
        if type(policy) is not WebhookRetryPolicy or type(body) is not bytes or len(body)>policy.maximum_body_bytes or type(headers) is not dict:raise ValidationError(4005)
        lowered=set()
        for name,value in headers.items():
            if type(name) is not str or type(value) is not str or name.lower() in lowered or name.lower() not in AUTH_HEADERS or len(value)>2048 or any(not 32<=ord(c)<=126 for c in value):raise ValidationError(4005)
            lowered.add(name.lower())
        if lowered!=set(AUTH_HEADERS):raise ValidationError(4005)
        target=urlsplit(self.endpoint.url);host=target.hostname;port=target.port or 443
        authority=('['+host+']') if ':' in host else host
        if port!=443:authority+=':'+str(port)
        path=(target.path or '/')+('?' + target.query if target.query else '')
        lines=['POST '+path+' HTTP/1.1','Host: '+authority,'Content-Type: application/json','Content-Length: '+str(len(body)),
            'Connection: close','User-Agent: mercatura-sdk/1.0.0-dev']+[name+': '+value for name,value in headers.items()]
        request=('\r\n'.join(lines)+'\r\n\r\n').encode('ascii')+body
        deadline=time.monotonic()+policy.timeout_seconds
        for pin in self.endpoint.pinned_ips:
            raw=secure=None
            try:
                address=ipaddress.ip_address(pin);raw=socket.socket(socket.AF_INET6 if address.version==6 else socket.AF_INET,socket.SOCK_STREAM);raw.setblocking(False)
                result=raw.connect_ex((pin,port))
                if result not in (0,errno.EINPROGRESS,errno.EWOULDBLOCK,errno.EALREADY):raise OSError()
                if result:
                    _wait(raw,deadline,True)
                    if raw.getsockopt(socket.SOL_SOCKET,socket.SO_ERROR):raise OSError()
                secure=self.context.wrap_socket(raw,server_hostname=host,do_handshake_on_connect=False)
                _io(secure,deadline,secure.do_handshake);sent=0
                while sent<len(request):
                    count=_io(secure,deadline,lambda:secure.send(memoryview(request)[sent:]))
                    if count<=0:raise OSError()
                    sent+=count
                reader=_ResponseReader(secure,deadline,policy.maximum_response_bytes)
                response=http.client.HTTPResponse(_ResponseSocket(reader));response.begin()
                if 300<=response.status<=399:
                    result=WebhookHTTPResult(response.status,reader.received,secure.version());response.close();return result
                length=response.getheader('Content-Length')
                if length is not None and (re.fullmatch(r'0|[1-9][0-9]{0,19}',length) is None or int(length)>policy.maximum_response_bytes):raise ResourceError(9011)
                response.read(policy.maximum_response_bytes+1)
                result=WebhookHTTPResult(response.status,reader.received,secure.version());response.close();return result
            except (OSError,ValueError,http.client.HTTPException,ResourceError):
                # A POST may already have arrived. Never retry another pin in
                # this attempt after connection/submission uncertainty.
                if secure is not None:raise ResourceError(9011) from None
                if time.monotonic()>=deadline:break
            finally:
                if secure is not None:secure.close()
                elif raw is not None:raw.close()
        raise ResourceError(9011)
