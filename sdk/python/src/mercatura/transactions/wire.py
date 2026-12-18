# SPDX-License-Identifier: MIT
"""Strict bounded local wire-container decoding, not consensus validation."""
from mercatura.amounts import Amount,FeeSize
from mercatura.errors import ValidationError,ResourceError
from .models import Transaction,TransactionID,WitnessTransactionID,TransactionInput,DecodedOutput,compact,vector,digest,MAX_RAW_BYTES
from mercatura.blockchain.utxo import OutPoint
from mercatura.rpc.models import freeze


class WireReader:
    def __init__(self,data,*,maximum=MAX_RAW_BYTES):
        if type(data) is not bytes or not 0<=len(data)<=maximum:raise ValidationError(4005)
        self.data=data;self.position=0
    def take(self,count):
        if type(count) is not int or count<0 or count>len(self.data)-self.position:raise ValidationError(4005)
        result=self.data[self.position:self.position+count];self.position+=count;return result
    def integer(self,size):return int.from_bytes(self.take(size),'little')
    def compact(self,maximum):
        first=self.integer(1)
        if first<253:value=first
        else:
            size={253:2,254:4,255:8}[first];value=self.integer(size)
            if value<{253:253,254:65536,255:4294967296}[first]:raise ValidationError(4005)
        if value>maximum:raise ResourceError(9008)
        return value
    def blob(self,maximum):return self.take(self.compact(maximum))


def decode_transaction(raw,*,maximum_bytes=400000,maximum_inputs=1000,maximum_outputs=1000):
    for value,maximum in ((maximum_bytes,MAX_RAW_BYTES),(maximum_inputs,100000),(maximum_outputs,100000)):
        if type(value) is not int or not 1<=value<=maximum:raise ValidationError(4001)
    if type(raw) is not bytes or len(raw)>maximum_bytes:raise ResourceError(9008)
    reader=WireReader(raw,maximum=maximum_bytes);version=reader.integer(4)
    count=reader.compact(maximum_inputs);witness=False
    if count==0:
        if reader.integer(1)!=1:raise ValidationError(4005)
        witness=True;count=reader.compact(maximum_inputs)
    if count==0:raise ValidationError(4005)
    inputs=[];input_wire=[]
    for _ in range(count):
        txid=reader.take(32)[::-1].hex();index=reader.integer(4);script=reader.blob(maximum_bytes);sequence=reader.integer(4)
        point=OutPoint(txid,index);coinbase=txid=='0'*64 and index==4294967295
        inputs.append(TransactionInput(point,sequence,script,(),coinbase));input_wire.append(bytes.fromhex(txid)[::-1]+index.to_bytes(4,'little')+vector(script)+sequence.to_bytes(4,'little'))
    if len({item.outpoint for item in inputs})!=len(inputs):raise ValidationError(4005)
    output_count=reader.compact(maximum_outputs)
    if not output_count:raise ValidationError(4005)
    outputs=[];output_wire=[];total=0
    for index in range(output_count):
        try:amount=Amount(reader.integer(8));total+=amount.units;Amount(total)
        except ValueError:raise ValidationError(4005) from None
        script=reader.blob(maximum_bytes);outputs.append(DecodedOutput(index,amount,script));output_wire.append(amount.units.to_bytes(8,'little')+vector(script))
    if witness:
        from dataclasses import replace
        for index,item in enumerate(inputs):
            items=reader.compact(100000)
            parts=tuple(reader.blob(maximum_bytes) for _ in range(items));inputs[index]=replace(item,witness=parts)
        if not any(item.witness for item in inputs):raise ValidationError(4005)
    locktime=reader.integer(4)
    if reader.position!=len(raw):raise ValidationError(4005)
    stripped=version.to_bytes(4,'little')+compact(len(inputs))+b''.join(input_wire)+compact(len(outputs))+b''.join(output_wire)+locktime.to_bytes(4,'little')
    return Transaction(TransactionID(digest(stripped)),WitnessTransactionID(digest(raw)),version,locktime,tuple(inputs),tuple(outputs),FeeSize(len(raw),len(stripped)),raw.hex(),freeze({}))


def serialize_transaction(transaction,*,witnesses=None,maximum_bytes=MAX_RAW_BYTES):
    if type(transaction) is not Transaction or type(maximum_bytes) is not int or not 1<=maximum_bytes<=MAX_RAW_BYTES:raise ValidationError(4005)
    for value in (transaction.version,transaction.locktime):
        if type(value) is not int or not 0<=value<=4294967295:raise ValidationError(4005)
    if type(transaction.inputs) is not tuple or type(transaction.outputs) is not tuple or not 1<=len(transaction.inputs)<=100000 or not 1<=len(transaction.outputs)<=100000:raise ResourceError(9008)
    projected=8+len(compact(len(transaction.inputs)))+len(compact(len(transaction.outputs)))
    for item in transaction.inputs:
        if type(item) is not TransactionInput:raise ValidationError(4005)
        projected+=40+len(compact(len(item.script_sig)))+len(item.script_sig)
        if projected>maximum_bytes:raise ResourceError(9008)
    total=0
    for index,item in enumerate(transaction.outputs):
        if type(item) is not DecodedOutput or type(item.index) is not int or item.index!=index or type(item.amount) is not Amount or type(item.script) is not bytes:raise ValidationError(4005)
        try:total+=item.amount.units;Amount(total)
        except ValueError:raise ValidationError(4005) from None
        projected+=8+len(compact(len(item.script)))+len(item.script)
        if projected>maximum_bytes:raise ResourceError(9008)
    if witnesses is None:witnesses=tuple(item.witness for item in transaction.inputs)
    if type(witnesses) is not tuple or len(witnesses)!=len(transaction.inputs):raise ValidationError(4005)
    present=any(witnesses)
    if present:
        projected+=2
        for stack in witnesses:
            if type(stack) is not tuple or len(stack)>100000:raise ValidationError(4005)
            # Charge minimal item framing before walking the stack; even empty
            # items consume the finite wire budget and cannot create an unbounded
            # nested validation walk before the resource check.
            projected+=len(compact(len(stack)))+len(stack)
            if projected>maximum_bytes:raise ResourceError(9008)
            for value in stack:
                if type(value) is not bytes:raise ValidationError(4005)
                projected+=len(compact(len(value)))-1+len(value)
                if projected>maximum_bytes:raise ResourceError(9008)
    elif any(type(stack) is not tuple for stack in witnesses):raise ValidationError(4005)
    body=compact(len(transaction.inputs))+b''.join(bytes.fromhex(item.outpoint.txid)[::-1]+item.outpoint.index.to_bytes(4,'little')+vector(item.script_sig)+item.sequence.to_bytes(4,'little') for item in transaction.inputs)
    body+=compact(len(transaction.outputs))+b''.join(item.amount.units.to_bytes(8,'little')+vector(item.script) for item in transaction.outputs)
    encoded=transaction.version.to_bytes(4,'little')+(b'\x00\x01' if present else b'')+body
    if present:encoded+=b''.join(compact(len(stack))+b''.join(vector(value) for value in stack) for stack in witnesses)
    encoded+=transaction.locktime.to_bytes(4,'little')
    if len(encoded)!=projected or len(encoded)>maximum_bytes:raise ResourceError(9008)
    return encoded
