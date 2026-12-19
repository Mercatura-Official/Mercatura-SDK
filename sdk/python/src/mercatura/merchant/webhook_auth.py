# SPDX-License-Identifier: MIT
"""Owner-approved webhook v1 format, using established HMAC-SHA3-384 only."""
from dataclasses import dataclass,field
import hashlib
import hmac
import re
import struct
from mercatura.errors import ValidationError
from mercatura.events.store import identifier

PREFIX=b'Mercatura/MerchantWebhook/v1\x00'
TIMESTAMP_TOLERANCE=300
MAX_BODY_BYTES=262144
AUTH_HEADERS=('x-mercatura-version','x-mercatura-timestamp','x-mercatura-event-id','x-mercatura-signature')


@dataclass(frozen=True)
class WebhookSecret:
    """Dedicated notification secret supplied by a trusted secret provider.

    Never supply wallet, seed, signing or RPC authentication material. Native
    custody objects are not accepted, and representations never expose the key.
    """
    key: bytes=field(repr=False)
    def __post_init__(self):
        if type(self.key) is not bytes or not 32<=len(self.key)<=4096:raise ValidationError(4005)


@dataclass(frozen=True)
class VerifiedWebhook:
    event_id: str
    timestamp: int
    body: bytes=field(repr=False)


def webhook_frame(timestamp: int,event_id: str,body: bytes) -> bytes:
    if type(timestamp) is not int or not 0<=timestamp<=2**64-1 or type(event_id) is not str or type(body) is not bytes:raise ValidationError(4005)
    try:encoded=event_id.encode('utf-8')
    except UnicodeError:raise ValidationError(4005) from None
    if not 1<=len(encoded)<=65535 or len(body)>MAX_BODY_BYTES:raise ValidationError(4005)
    return PREFIX+struct.pack('>QH',timestamp,len(encoded))+encoded+struct.pack('>I',len(body))+body


def webhook_mac(secret: WebhookSecret,timestamp: int,event_id: str,body: bytes) -> str:
    if type(secret) is not WebhookSecret:raise ValidationError(4005)
    return hmac.new(secret.key,webhook_frame(timestamp,event_id,body),hashlib.sha3_384).hexdigest()


def webhook_headers(secret: WebhookSecret,timestamp: int,event_id: str,body: bytes) -> dict[str,str]:
    # The qualified HTTP profile uses existing SDK event identifiers. The framing
    # primitive itself preserves arbitrary UTF-8 identifiers without normalization.
    identifier(event_id)
    return {'X-Mercatura-Version':'1','X-Mercatura-Timestamp':str(timestamp),
        'X-Mercatura-Event-Id':event_id,'X-Mercatura-Signature':webhook_mac(secret,timestamp,event_id,body)}


def verify_webhook(secret: WebhookSecret,headers,body: bytes,*,now: int) -> VerifiedWebhook:
    if type(now) is not int or not 0<=now<=2**64-1:raise ValidationError(4005)
    try:items=list(headers.items())
    except (AttributeError,TypeError):raise ValidationError(4005) from None
    if len(items)>128:raise ValidationError(4005)
    values={}
    for key,value in items:
        if type(key) is not str:raise ValidationError(4005)
        name=key.lower()
        if name not in AUTH_HEADERS:continue
        if name in values or type(value) is not str:raise ValidationError(4005)
        values[name]=value
    if set(values)!=set(AUTH_HEADERS) or values['x-mercatura-version']!='1':raise ValidationError(4005)
    timestamp=values['x-mercatura-timestamp'];event_id=values['x-mercatura-event-id'];signature=values['x-mercatura-signature']
    if re.fullmatch(r'0|[1-9][0-9]{0,19}',timestamp) is None or re.fullmatch(r'[0-9a-f]{96}',signature) is None:raise ValidationError(4005)
    timestamp=int(timestamp);identifier(event_id)
    expected=webhook_mac(secret,timestamp,event_id,body)
    # Fixed-length canonical codes are compared in constant time, not with ==.
    if not hmac.compare_digest(expected,signature) or abs(now-timestamp)>TIMESTAMP_TOLERANCE:raise ValidationError(4005)
    return VerifiedWebhook(event_id,timestamp,body)


@dataclass(frozen=True)
class WebhookRetryPolicy:
    maximum_attempts: int=6
    delays_seconds: tuple[int,...]=(15,60,300,900,3600)
    timeout_seconds: int=10
    maximum_body_bytes: int=MAX_BODY_BYTES
    maximum_response_bytes: int=65536

    def __post_init__(self):
        if type(self.maximum_attempts) is not int or not 1<=self.maximum_attempts<=6 or type(self.delays_seconds) is not tuple or len(self.delays_seconds)!=self.maximum_attempts-1:raise ValidationError(4005)
        previous=15
        for delay in self.delays_seconds:
            if type(delay) is not int or not previous<=delay<=3600:raise ValidationError(4005)
            previous=delay
        for value,maximum in ((self.timeout_seconds,30),(self.maximum_body_bytes,MAX_BODY_BYTES),(self.maximum_response_bytes,65536)):
            if type(value) is not int or not 1<=value<=maximum:raise ValidationError(4005)

    def to_dict(self):
        return dict(maximum_attempts=self.maximum_attempts,delays_seconds=list(self.delays_seconds),timeout_seconds=self.timeout_seconds,
            maximum_body_bytes=self.maximum_body_bytes,maximum_response_bytes=self.maximum_response_bytes)
