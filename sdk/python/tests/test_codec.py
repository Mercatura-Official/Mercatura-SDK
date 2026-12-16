# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
from decimal import Decimal
import json
from pathlib import Path
import unittest
from mercatura.rpc import RPCRequest, JSONRPCCodec
from mercatura.errors import MercaturaError, ResourceError, ProtocolError
from mercatura.amounts import Amount

V=json.loads((Path(__file__).resolve().parents[3]/'test-vectors/rpc-transport-v1.json').read_text())['categories']


class CodecTests(unittest.TestCase):
    def test_request_vectors(self):
        codec=JSONRPCCodec()
        for row in V['request_valid']:
            request=RPCRequest(row['method'],row['params'],row['id'])
            self.assertEqual(codec.loads(codec.encode(request)),dict(jsonrpc='2.0',**row))
        for row in V['request_invalid']:
            with self.assertRaises(MercaturaError): RPCRequest(row['method'],row['params'],row['id'])

    def test_response_vectors(self):
        codec=JSONRPCCodec()
        for row in V['response_valid']:
            response=codec.decode(row['body'].encode(),row['id'])
            self.assertEqual(response.request_id,row['id'])
        for row in V['response_invalid']:
            with self.subTest(body=row['body'][:40]):
                with self.assertRaises(MercaturaError): codec.decode(row['body'].encode(),row['id'])

    def test_exact_values(self):
        codec=JSONRPCCodec()
        for row in V['numeric_precision']:
            value=codec.loads(row['token'].encode())
            self.assertEqual(Decimal(value),Decimal(row['expected']))
        self.assertEqual(codec.dumps([Amount(1),Decimal('9007199254740993.01')]),b'[0.01,9007199254740993.01]')
        for value in (0.01,float('nan'),float('inf'),Decimal('NaN')):
            with self.assertRaises(MercaturaError):codec.dumps(value)

    def test_batch_vectors(self):
        codec=JSONRPCCodec()
        for kind in ('batch_valid','batch_invalid'):
            for row in V[kind]:
                body=codec.dumps([dict(jsonrpc='2.0',id=v,result=i) for i,v in enumerate(row['responses'])])
                if kind=='batch_invalid':
                    with self.assertRaises(MercaturaError):codec.decode_batch(body,row['requests'])
                else:self.assertEqual([r.result for r in codec.decode_batch(body,row['requests'])],row['expected_indices'])
        with self.assertRaises(MercaturaError):codec.encode_batch([RPCRequest('x',[], 'same')]*2)
        with self.assertRaises(MercaturaError):codec.encode_batch([])

    def test_preparser_limits_and_utf8(self):
        codec=JSONRPCCodec()
        self.assertEqual(codec.loads(b'['*64+b'0'+b']'*64)[0][0][0][0][0][0][0][0][0][0].__class__,list)
        for body in (b'['*65+b'0'+b']'*65,b'1'*257,b'"\xff"',b'"\\ud800"',b'1e999999999999999999999999999999999999'):
            with self.assertRaises(MercaturaError):codec.loads(body)
        self.assertEqual(codec.loads(b'1'*256),int('1'*256))
        small=JSONRPCCodec(request_limit=8,response_limit=8)
        self.assertEqual(small.dumps('123456'),b'"123456"')
        with self.assertRaises(ResourceError):small.dumps('1234567')
        with self.assertRaises(ResourceError):small.loads(b' '*9)
        nested=0
        for _ in range(64):nested=[nested]
        self.assertEqual(codec.loads(codec.dumps(nested)),nested)
        with self.assertRaises(ResourceError):codec.dumps([nested])
        circular=[];circular.append(circular)
        with self.assertRaises(ResourceError):codec.dumps(circular)

    def test_unique_concurrent_ids(self):
        with ThreadPoolExecutor(max_workers=8) as pool:
            ids=list(pool.map(lambda _:RPCRequest('getblockcount').request_id,range(2000)))
        self.assertEqual(len(set(ids)),2000)

    def test_forward_fields_and_secret_redaction(self):
        codec=JSONRPCCodec()
        response=codec.decode(b'{"jsonrpc":"2.0","id":"x","result":null,"future":5}','x')
        self.assertTrue(response.successful)
        self.assertIsNone(response.result)
        self.assertEqual(response.additional_fields,{'future':5})
        response=codec.decode(b'{"jsonrpc":"2.0","id":"x","error":{"code":-8,"message":"synthetic-secret","data":"synthetic-secret"}}','x')
        self.assertNotIn('synthetic-secret',repr(response))
        self.assertEqual(response.error_data,'[REDACTED]')
        self.assertNotIn('synthetic-secret',json.dumps(response.error.to_dict()))
