# SPDX-License-Identifier: MIT
"""Exact payment requests and conservative QR payloads, without custody authority."""
from dataclasses import dataclass
import re
from typing import Protocol
from urllib.parse import quote, unquote_to_bytes

from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.errors import ValidationError, ResourceError
from mercatura.network import NetworkParameters

MAX_URI_BYTES = 8192
MAX_TEXT_BYTES = 2048
MAX_QUERY_FIELDS = 32
QR_MAX_BYTES = 255
PARAMETERS = ('amount', 'label', 'message')


def _text(value: str) -> str:
    if type(value) is not str:
        raise ValidationError(4005)
    try:
        size = len(value.encode('utf-8'))
    except UnicodeError:
        raise ValidationError(4005) from None
    if size > MAX_TEXT_BYTES:
        raise ResourceError(9011)
    if any(ord(c) < 32 or ord(c) == 127 for c in value):
        raise ValidationError(4005)
    return value


def _decode(value: str) -> str:
    if re.search(r'%(?![0-9a-fA-F]{2})', value):
        raise ValidationError(4005)
    try:
        # URI query '+' is literal, never application/x-www-form-urlencoded.
        return _text(unquote_to_bytes(value).decode('utf-8', errors='strict'))
    except UnicodeError:
        raise ValidationError(4005) from None


class QRRenderer(Protocol):
    """Trusted integrator renderer. Its image/scanner support needs qualification."""
    def render(self, payload: bytes, *, error_correction: str, mode: str) -> object: ...


@dataclass(frozen=True)
class QRPayload:
    """255-byte UTF-8 interoperable profile; length is not a URI validity limit."""
    data: bytes

    def __post_init__(self):
        if type(self.data) is not bytes or not self.data or len(self.data) > QR_MAX_BYTES:
            raise ValidationError(4005)
        try:
            self.data.decode('utf-8', errors='strict')
        except UnicodeError:
            raise ValidationError(4005) from None

    def render(self, renderer: QRRenderer) -> object:
        """Pass exact bytes with Core's L / byte-mode settings; never truncate."""
        if not callable(getattr(renderer, 'render', None)):
            raise ValidationError(4005)
        return renderer.render(self.data, error_correction='L', mode='8')


@dataclass(frozen=True)
class PaymentURI:
    """Recognized destination bound to an explicit network, never ownership proof.

    Amount may be absent for a general payment request or zero as in Core.
    Issued invoices separately require a positive immutable amount.
    """
    destination: Address
    amount: Amount | None = None
    label: str = ''
    message: str = ''
    required: tuple[str, ...] = ()

    def __post_init__(self):
        if type(self.destination) is not Address or (self.amount is not None and type(self.amount) is not Amount):
            raise ValidationError(4005)
        _text(self.label); _text(self.message)
        if (type(self.required) is not tuple or len(self.required) > 3
                or any(type(p) is not str or p not in PARAMETERS for p in self.required)
                or len(set(self.required)) != len(self.required)
                or ('amount' in self.required and self.amount is None)):
            raise ValidationError(4005)
        object.__setattr__(self, 'required', tuple(p for p in PARAMETERS if p in self.required))
        # Validate the encoded operational budget even before rendering.
        if len(self.text.encode('utf-8')) > MAX_URI_BYTES:
            raise ResourceError(9011)

    @property
    def text(self) -> str:
        values = {'amount': None if self.amount is None else str(self.amount),
                  'label': self.label, 'message': self.message}
        parts = []
        for name in PARAMETERS:
            value = values[name]
            if value is None or (value == '' and name not in self.required):
                continue
            key = ('req-' if name in self.required else '') + name
            parts.append(key + '=' + quote(value, safe='', encoding='utf-8', errors='strict'))
        return 'mercatura:' + self.destination.text + ('?' + '&'.join(parts) if parts else '')

    def qr_payload(self) -> QRPayload:
        return QRPayload(self.text.encode('utf-8'))


def parse_payment_uri(value: str, network: NetworkParameters) -> PaymentURI:
    """Reject unknown required fields and duplicate recognized/req-alias fields.

    Unknown optional fields are ignored after structural/UTF-8 validation. Bounds
    are SDK parsing budgets, not consensus or general URI protocol limits.
    """
    if type(network) is not NetworkParameters:
        raise ValidationError(4020)
    if type(value) is not str or len(value) > MAX_URI_BYTES:
        raise ValidationError(4005)
    try:
        size = len(value.encode('utf-8'))
    except UnicodeError:
        raise ValidationError(4005) from None
    if size > MAX_URI_BYTES:
        raise ResourceError(9011)
    if any(ord(c) < 32 or ord(c) == 127 for c in value) or '#' in value:
        raise ValidationError(4005)
    scheme, separator, rest = value.partition(':')
    if not separator or scheme.lower() != 'mercatura' or rest.startswith('//'):
        raise ValidationError(4005)
    address, question, query = rest.partition('?')
    destination = Address.parse(address, network)
    fields = query.split('&') if query else []
    if len(fields) > MAX_QUERY_FIELDS:
        raise ResourceError(9011)
    found = {}; required = []
    for field in fields:
        key, equal, raw = field.partition('=')
        if not equal or not key:
            raise ValidationError(4005)
        key = _decode(key); content = _decode(raw)
        must = key.startswith('req-')
        name = key[4:] if must else key
        if name not in PARAMETERS:
            if must:
                raise ValidationError(4005)
            continue
        if name in found:
            raise ValidationError(4005)
        found[name] = content
        if must:
            required.append(name)
    try:
        amount = Amount.parse(found['amount']) if 'amount' in found else None
    except ValueError:
        raise ValidationError(4005) from None
    return PaymentURI(destination, amount, found.get('label', ''), found.get('message', ''),
                      tuple(name for name in PARAMETERS if name in required))
