# SPDX-License-Identifier: MIT
"""Explicit endpoint identity and lazy, secret-safe credential providers."""
import base64
from dataclasses import dataclass, field, replace
import ipaddress
import os
from pathlib import Path
import re
import ssl
import stat
from typing import Callable, Protocol
from urllib.parse import quote, urlsplit
from mercatura.network import NetworkParameters
from mercatura.errors import AuthenticationError, ValidationError, ExecutionState


def _auth(code): return AuthenticationError(code,execution_state=ExecutionState.NOT_SUBMITTED)
def _invalid(): return ValidationError(4020,execution_state=ExecutionState.NOT_SUBMITTED)


@dataclass(frozen=True, repr=False)
class Credentials:
    username: str = field(repr=False)
    password: str = field(repr=False)

    def __post_init__(self):
        if any(type(v) is not str or not 1<=len(v)<=4096 or any(ord(c)<32 or ord(c)==127 for c in v) for v in (self.username,self.password)) or ':' in self.username:
            raise _auth(2004)
        try: (self.username+':'+self.password).encode('utf-8',errors='strict')
        except UnicodeError: raise _auth(2004) from None

    def __repr__(self): return 'Credentials(<redacted>)'

    def basic_header(self) -> str:
        return 'Basic '+base64.b64encode((self.username+':'+self.password).encode('utf-8')).decode('ascii')


class CredentialProvider(Protocol):
    def get_credentials(self, *, refresh: bool = False) -> Credentials: ...


@dataclass(frozen=True, repr=False)
class StaticCredentials:
    credentials: Credentials
    def __post_init__(self):
        if type(self.credentials) is not Credentials: raise _auth(2004)
    def __repr__(self): return 'StaticCredentials(<redacted>)'
    def get_credentials(self, *, refresh: bool = False) -> Credentials: return self.credentials


@dataclass(frozen=True, repr=False)
class EnvironmentCredentials:
    username_variable: str
    password_variable: str
    def __post_init__(self):
        if any(type(v) is not str or re.fullmatch(r'[A-Za-z_][A-Za-z0-9_]{0,127}',v) is None for v in (self.username_variable,self.password_variable)):
            raise _auth(2004)
    def __repr__(self): return 'EnvironmentCredentials(<redacted>)'
    def get_credentials(self, *, refresh: bool = False) -> Credentials:
        try: return Credentials(os.environ[self.username_variable],os.environ[self.password_variable])
        except (KeyError,ValueError): raise _auth(2004) from None


@dataclass(frozen=True, repr=False)
class ApplicationCredentials:
    callback: Callable[[], Credentials] = field(repr=False)
    def __repr__(self): return 'ApplicationCredentials(<redacted>)'
    def get_credentials(self, *, refresh: bool = False) -> Credentials:
        try:
            result=self.callback()
            if type(result) is not Credentials: raise ValueError()
            return result
        except Exception: raise _auth(2010) from None


@dataclass(frozen=True, repr=False)
class CookieCredentials:
    path: Path = field(repr=False)
    def __repr__(self): return 'CookieCredentials(<redacted>)'
    def get_credentials(self, *, refresh: bool = False) -> Credentials:
        # Explicit path only, no discovery; read lazily on each authorized lookup.
        if os.name != 'posix': raise _auth(2006)
        fd=None
        try:
            path=Path(self.path)
            if path.is_symlink(): raise _auth(2006)
            fd=os.open(path,os.O_RDONLY | getattr(os,'O_NOFOLLOW',0) | getattr(os,'O_NONBLOCK',0))
            info=os.fstat(fd)
            if not stat.S_ISREG(info.st_mode): raise _auth(2006)
            if os.name=='posix' and (info.st_mode & 0o077 or info.st_uid!=os.getuid()): raise _auth(2006)
            if info.st_size>8192: raise _auth(2005)
            raw=os.read(fd,8193)
            if len(raw)>8192: raise _auth(2005)
            text=raw.decode('utf-8',errors='strict').removesuffix('\n')
            username,separator,password=text.partition(':')
            if not separator: raise _auth(2005)
            return Credentials(username,password)
        except (OSError,UnicodeError,TypeError,ValueError): raise _auth(2005) from None
        finally:
            if fd is not None: os.close(fd)


@dataclass(frozen=True)
class Endpoint:
    network: NetworkParameters
    host: str = '127.0.0.1'
    port: int | None = None
    scheme: str = 'http'
    wallet: str | None = field(default=None,repr=False)
    ca_file: Path | None = field(default=None,repr=False)
    private_tunnel: bool = False

    def __post_init__(self):
        if type(self.network) is not NetworkParameters or self.scheme not in ('http','https') or type(self.private_tunnel) is not bool:
            raise _invalid()
        if type(self.host) is not str or not 1<=len(self.host)<=253 or any(c in self.host for c in '/@?#%\\'):
            raise _invalid()
        try:
            address=ipaddress.ip_address(self.host)
            loopback=address.is_loopback
        except ValueError:
            if re.fullmatch(r'[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?',self.host) is None:
                raise _invalid()
            loopback=self.host.lower()=='localhost'
        if self.scheme=='http' and not loopback and not self.private_tunnel:
            raise _auth(2008)
        selected=self.network.rpc_port if self.port is None else self.port
        if type(selected) is not int or not 1<=selected<=65535: raise _invalid()
        object.__setattr__(self,'port',selected)
        if self.wallet is not None:
            if type(self.wallet) is not str or not 1<=len(self.wallet)<=256 or any(ord(c)<32 or ord(c)==127 for c in self.wallet):
                raise ValidationError(4017,execution_state=ExecutionState.NOT_SUBMITTED)
            try: self.wallet.encode('utf-8',errors='strict')
            except UnicodeError: raise ValidationError(4017) from None
        if self.ca_file is not None and self.scheme!='https': raise _invalid()

    @classmethod
    def from_url(cls,network: NetworkParameters,url: str,**kwargs):
        if type(url) is not str or len(url)>2048 or any(ord(c)<33 for c in url): raise _invalid()
        try:
            parts=urlsplit(url)
            if parts.username is not None or parts.password is not None or parts.path not in ('','/') or parts.query or parts.fragment:
                raise _invalid()
            return cls(network,host=parts.hostname,port=parts.port,scheme=parts.scheme,**kwargs)
        except ValueError: raise _invalid() from None

    @property
    def path(self) -> str:
        return '/' if self.wallet is None else '/wallet/'+quote(self.wallet,safe='',encoding='utf-8',errors='strict')

    def for_wallet(self,name: str):
        if self.wallet is not None: raise _invalid()
        if name is None: raise ValidationError(4017)
        return replace(self,wallet=name)

    def tls_context(self) -> ssl.SSLContext:
        if self.scheme!='https': raise _invalid()
        try:
            context=ssl.create_default_context(cafile=str(self.ca_file) if self.ca_file is not None else None)
            context.minimum_version=ssl.TLSVersion.TLSv1_2
            return context
        except (OSError,ssl.SSLError): raise _auth(2007) from None
