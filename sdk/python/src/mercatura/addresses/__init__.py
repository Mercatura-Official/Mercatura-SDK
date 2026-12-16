# SPDX-License-Identifier: MIT
# Bech32m algorithm follows pinned Core src/bech32.cpp; see BECH32_LICENSE.txt.
"""Native witness address encoding; no ownership or signing implementation."""
from dataclasses import dataclass
from enum import Enum
from mercatura.network import NetworkParameters, PROTOCOL
from mercatura.errors import ValidationError, CompatibilityError

CHARSET=PROTOCOL['address_encoding']['charset']
CHECKSUM=PROTOCOL['address_encoding']['bech32m_checksum_constant']


def _invalid():return ValidationError(4012)


def _polymod(values):
    checksum=1
    for value in values:
        top=checksum>>25
        checksum=((checksum & 0x1ffffff)<<5)^value
        for index,generator in enumerate((0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3)):
            if (top>>index)&1:checksum^=generator
    return checksum


def _expand(hrp):return [ord(c)>>5 for c in hrp]+[0]+[ord(c)&31 for c in hrp]


def _bits(values,source,target,pad):
    accumulator=0;bits=0;result=[];mask=(1<<target)-1
    for value in values:
        if type(value) is not int or value<0 or value>>source:raise _invalid()
        accumulator=((accumulator<<source)|value)&((1<<(source+target-1))-1)
        bits+=source
        while bits>=target:
            bits-=target;result.append((accumulator>>bits)&mask)
    if pad:
        if bits:result.append((accumulator<<(target-bits))&mask)
    elif bits>=source or ((accumulator<<(target-bits))&mask):raise _invalid()
    return result


class AddressKind(str,Enum):
    STANDARD_PQ='STANDARD_PQ'
    MERCAWEAVE='MERCAWEAVE'
    UNKNOWN='UNKNOWN'


def recognize(version: int, program_bytes: int) -> AddressKind:
    if type(version) is not int or type(program_bytes) is not int:return AddressKind.UNKNOWN
    return AddressKind.STANDARD_PQ if version==2 and program_bytes==32 else AddressKind.MERCAWEAVE if version==3 and program_bytes==32 else AddressKind.UNKNOWN


@dataclass(frozen=True)
class Address:
    network: NetworkParameters
    witness_version: int
    program: bytes

    def __post_init__(self):
        if type(self.network) is not NetworkParameters:raise ValidationError(4020)
        if type(self.program) is not bytes or recognize(self.witness_version,len(self.program))==AddressKind.UNKNOWN:raise _invalid()

    @property
    def kind(self) -> AddressKind:return recognize(self.witness_version,len(self.program))

    @property
    def text(self) -> str:
        hrp=self.network.bech32_hrp
        values=[self.witness_version]+_bits(self.program,8,5,True)
        checksum=_polymod(_expand(hrp)+values+[0]*6)^CHECKSUM
        return hrp+'1'+''.join(CHARSET[v] for v in values+[(checksum>>(5*(5-i)))&31 for i in range(6)])

    def __str__(self):return self.text

    @property
    def script_pub_key(self) -> bytes:return bytes((0x50+self.witness_version,32))+self.program

    @classmethod
    def parse(cls,text: str,network: NetworkParameters):
        if type(network) is not NetworkParameters:raise ValidationError(4020)
        if type(text) is not str or not 8<=len(text)<=90 or any(not 33<=ord(c)<=126 for c in text):raise _invalid()
        if text.lower()!=text and text.upper()!=text:raise _invalid()
        text=text.lower();position=text.rfind('1')
        if position<1 or position+7>len(text):raise _invalid()
        hrp=text[:position]
        if hrp!=network.bech32_hrp:raise CompatibilityError(5001)
        try:values=[CHARSET.index(c) for c in text[position+1:]]
        except ValueError:raise _invalid() from None
        if _polymod(_expand(hrp)+values)!=CHECKSUM:raise _invalid()
        data=values[:-6]
        if not data:raise _invalid()
        return cls(network,data[0],bytes(_bits(data[1:],5,8,False)))


@dataclass(frozen=True)
class ScriptPubKey:
    raw: bytes
    def __post_init__(self):
        if type(self.raw) is not bytes or len(self.raw)>16777216:raise ValidationError(4018)
    @property
    def kind(self) -> AddressKind:
        if len(self.raw)!=34 or self.raw[1]!=32:return AddressKind.UNKNOWN
        return recognize(self.raw[0]-0x50,32)
    def address(self,network: NetworkParameters) -> Address:
        if self.kind==AddressKind.UNKNOWN:raise _invalid()
        return Address(network,self.raw[0]-0x50,self.raw[2:])


@dataclass(frozen=True)
class AddressObservation:
    address: Address
    syntax_valid: bool
    core_valid: bool
    owned: bool | None = None
    spendable: bool | None = None


class AddressClient:
    def __init__(self,rpc):self.rpc=rpc
    def validate(self,address: Address) -> AddressObservation:
        if type(address) is not Address or address.network!=self.rpc.endpoint.network:raise CompatibilityError(5001)
        result=self.rpc.call('validateaddress',[address.text])
        if type(result) is not dict or type(result.get('isvalid')) is not bool:raise ValidationError(4005)
        if result['isvalid']:
            if result.get('scriptPubKey')!=address.script_pub_key.hex():raise ValidationError(4005)
        return AddressObservation(address,True,result['isvalid'])


__all__=['Address','AddressKind','ScriptPubKey','AddressObservation','AddressClient','recognize']
