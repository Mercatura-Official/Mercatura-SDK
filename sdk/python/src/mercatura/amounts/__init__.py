# SPDX-License-Identifier: MIT
"""Exact, bounded monetary values. Integer constructors always use base units."""
from dataclasses import dataclass
from decimal import Decimal, localcontext
from fractions import Fraction
from functools import total_ordering
import re
from typing import Iterable
from mercatura.network import PROTOCOL

MAX_MONEY = int(PROTOCOL['currency']['max_money_base_units'])
INT32_MAX = 2**31 - 1


def _integer(value, low=0, high=MAX_MONEY):
    if type(value) is not int or not low <= value <= high:
        raise ValueError('integer outside permitted range')
    return value


def _parse(text, signed=False):
    if not isinstance(text, str) or len(text) > 20:
        raise ValueError('invalid amount text')
    pattern = r'-?(?:0|[1-9][0-9]*)(?:\.[0-9]{1,2})?' if signed else r'(?:0|[1-9][0-9]*)(?:\.[0-9]{1,2})?'
    if re.fullmatch(pattern, text) is None:
        raise ValueError('invalid canonical amount')
    negative = text.startswith('-')
    whole, _, part = text.lstrip('-').partition('.')
    value = int(whole)*100 + int(part.ljust(2, '0'))
    return -value if negative else value


def rpc_units(value: str | Decimal | int, *, decimals: int = 2, signed: bool = False) -> int:
    """Decode an exact RPC number; never accept binary floating point."""
    _integer(decimals, 0, 3)
    if type(value) not in (str, Decimal, int):
        raise ValueError('exact RPC monetary token required')
    if isinstance(value, Decimal):
        if not value.is_finite() or len(value.as_tuple().digits) > 256:
            raise ValueError('RPC numeric limit exceeded')
    text = str(value)
    if len(text) > 256 or re.fullmatch(r'-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?', text) is None:
        raise ValueError('invalid RPC monetary token')
    with localcontext() as ctx:
        ctx.prec = 512
        number = Decimal(text)
        if not -512 <= number.as_tuple().exponent <= 512:
            raise ValueError('RPC exponent limit exceeded')
        scaled = number.scaleb(decimals)
        if scaled != scaled.to_integral_value():
            raise ValueError('fractional base units')
        if not (-MAX_MONEY if signed else 0) <= scaled <= MAX_MONEY:
            raise ValueError('RPC monetary value outside range')
        return int(scaled)


@dataclass(frozen=True, order=True)
class Amount:
    units: int

    def __post_init__(self):
        _integer(self.units)

    @classmethod
    def parse(cls, text: str):
        return cls(_parse(text, cls is SignedAmount))

    @classmethod
    def from_rpc(cls, value: str | Decimal | int):
        return cls(rpc_units(value, signed=cls is SignedAmount))

    def __str__(self):
        whole, part = divmod(abs(self.units), 100)
        return ('-' if self.units < 0 else '') + f'{whole}.{part:02d}'

    def to_json(self) -> str:
        """Canonical cross-language base-unit integer string."""
        return str(self.units)

    def __add__(self, other):
        if type(other) is not type(self): return NotImplemented
        return type(self)(self.units + other.units)

    def __sub__(self, other):
        if type(other) is not type(self): return NotImplemented
        return type(self)(self.units - other.units)

    def __mul__(self, multiplier):
        _integer(multiplier, -MAX_MONEY if type(self) is SignedAmount else 0)
        return type(self)(self.units * multiplier)

    __rmul__ = __mul__


@dataclass(frozen=True, order=True)
class SignedAmount(Amount):
    def __post_init__(self):
        _integer(self.units, -MAX_MONEY)


@total_ordering
@dataclass(frozen=True, eq=False)
class FeeRate:
    numerator: int
    denominator: int

    def __post_init__(self):
        _integer(self.numerator)
        _integer(self.denominator, 1, INT32_MAX)
        rate = Fraction(self.numerator, self.denominator)
        object.__setattr__(self, 'numerator', rate.numerator)
        object.__setattr__(self, 'denominator', rate.denominator)

    def __eq__(self, other):
        if not isinstance(other, FeeRate): return NotImplemented
        return self.numerator * other.denominator == other.numerator * self.denominator

    def __lt__(self, other):
        if not isinstance(other, FeeRate): return NotImplemented
        return self.numerator * other.denominator < other.numerator * self.denominator

    def __hash__(self):
        return hash((self.numerator, self.denominator))

    def fee(self, size: int) -> Amount:
        _integer(size, 0, INT32_MAX)
        return Amount((self.numerator * size + self.denominator - 1)//self.denominator)

    @classmethod
    def from_rpc_maxfeerate(cls, token):
        units = rpc_units(token)
        if units >= 100: raise ValueError('maxfeerate must be below 1 MCA/kvB')
        return cls(units, 1000)

    @classmethod
    def from_rpc_wallet_fee_rate(cls, token):
        return cls(rpc_units(token, decimals=3), 1000)


@dataclass(frozen=True)
class FeeSize:
    serialized: int
    stripped: int
    sigop_cost: int = 0
    bytes_per_sigop: int = 20

    def __post_init__(self):
        for v in (self.serialized, self.stripped, self.sigop_cost, self.bytes_per_sigop):
            _integer(v, 0, INT32_MAX)
        if self.stripped > self.serialized: raise ValueError('stripped size exceeds serialized size')

    @property
    def weight(self): return 3*self.stripped + self.serialized
    @property
    def virtual(self): return (self.weight+3)//4
    @property
    def effective(self): return (max(4*self.serialized, self.sigop_cost*self.bytes_per_sigop)+3)//4


def authorization_witness_size(pq: int, groups: int, grouped: int) -> int:
    _integer(pq, 0, INT32_MAX); _integer(groups, 0, 256); _integer(grouped, 0, 4096)
    if not groups <= grouped <= groups*1024: raise ValueError('invalid authorization group accounting')
    return 5268*pq + 5301*groups + 39*(grouped-groups)


def authorization_cost(pq: int, groups: int, grouped: int) -> int:
    authorization_witness_size(pq, groups, grouped)
    return 4*pq + 4*groups + grouped


def checked_total(values: Iterable[Amount], *, limit: int = 100000) -> Amount:
    _integer(limit, 1, 100000)
    total = Amount(0)
    for index, value in enumerate(values):
        if index >= limit or type(value) is not Amount: raise ValueError('invalid or excessive monetary entries')
        total = total + value
    return total


@dataclass(frozen=True)
class Balance:
    input_total: Amount
    output_total: Amount
    fee: Amount

    def __post_init__(self):
        if any(type(v) is not Amount for v in (self.input_total, self.output_total, self.fee)):
            raise ValueError('bounded amounts required')
        if self.input_total.units != self.output_total.units + self.fee.units:
            raise ValueError('inconsistent transaction balance')


def transaction_balance(inputs: Iterable[tuple[str, Amount]], outputs: Iterable[Amount]) -> Balance:
    seen = set(); amounts = []
    for key, amount in inputs:
        if len(seen) >= 100000 or not isinstance(key, str) or not key or len(key) > 128 or key in seen:
            raise ValueError('duplicate or invalid input identity')
        seen.add(key); amounts.append(amount)
    output_values = []
    for amount in outputs:
        if len(output_values) >= 100000: raise ValueError('too many outputs')
        output_values.append(amount)
    if not amounts or not output_values: raise ValueError('missing transaction amounts')
    incoming, outgoing = checked_total(amounts), checked_total(output_values)
    return Balance(incoming, outgoing, incoming-outgoing)


@dataclass(frozen=True)
class FeeQuote:
    rate: FeeRate
    size: FeeSize
    estimated: bool = True

    def __post_init__(self):
        if type(self.rate) is not FeeRate or type(self.size) is not FeeSize or type(self.estimated) is not bool:
            raise ValueError('invalid fee quote')

    @property
    def fee(self): return self.rate.fee(self.size.effective)


@dataclass(frozen=True)
class FeeLimits:
    maximum_fee: Amount
    maximum_rate: FeeRate

    def __post_init__(self):
        if type(self.maximum_fee) is not Amount or type(self.maximum_rate) is not FeeRate:
            raise ValueError('explicit fee limits required')

    def validate(self, fee: Amount, size: int) -> None:
        if type(fee) is not Amount: raise ValueError('Amount required')
        _integer(size, 1, INT32_MAX)
        if fee > self.maximum_fee or FeeRate(fee.units, size) > self.maximum_rate:
            raise ValueError('fee safety limit exceeded')


def historical_total(values: Iterable[int], *, max_entries: int, max_digits: int) -> int:
    _integer(max_entries, 1, 1000000); _integer(max_digits, 1, 4096)
    bound = 10**max_digits
    total = 0
    for index, value in enumerate(values):
        if index >= max_entries or type(value) is not int or abs(value) >= bound:
            raise ValueError('historical aggregate input limit exceeded')
        total += value
        if abs(total) >= bound: raise ValueError('historical aggregate limit exceeded')
    return total

__all__ = ["Amount", "SignedAmount", "FeeRate", "FeeSize", "FeeQuote", "FeeLimits",
           "Balance", "checked_total", "transaction_balance", "historical_total",
           "rpc_units", "authorization_witness_size", "authorization_cost", "MAX_MONEY"]
