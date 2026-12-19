# SPDX-License-Identifier: MIT
import json
import os
from pathlib import Path
import random
import subprocess
import unittest

from mercatura.addresses import Address
from mercatura.amounts import Amount, MAX_MONEY
from mercatura.errors import MercaturaError
from mercatura.merchant import PaymentURI, QRPayload, parse_payment_uri
from mercatura.network import network_parameters


class MerchantURITests(unittest.TestCase):
    def setUp(self):
        self.network=network_parameters('regtest')
        self.address=Address(self.network,2,bytes(range(32)))
        self.prefix='mercatura:'+self.address.text

    def test_exact_amounts_and_canonical_generation(self):
        for units in [0,1,10,100,101,MAX_MONEY]:
            request=PaymentURI(self.address,Amount(units))
            self.assertEqual(request.text,self.prefix+'?amount='+str(Amount(units)))
            self.assertEqual(parse_payment_uri(request.text,self.network),request)
        self.assertIsNone(parse_payment_uri(self.prefix,self.network).amount)
        self.assertEqual(parse_payment_uri(self.prefix+'?amount=1.2',self.network).amount,Amount(120))

    def test_standard_and_group_addresses_and_explicit_networks(self):
        for name in ['mainnet','testnet','signet','regtest']:
            network=network_parameters(name)
            for version in [2,3]:
                address=Address(network,version,bytes(range(32)))
                value=PaymentURI(address,Amount(1))
                parsed=parse_payment_uri(value.text,network)
                self.assertEqual(parsed.destination,address)
                self.assertEqual(parsed.destination.kind,address.kind)
        with self.assertRaises(MercaturaError):parse_payment_uri(self.prefix,network_parameters('mainnet'))

    def test_required_aliases_and_literal_plus(self):
        result=parse_payment_uri(self.prefix+'?req-amount=1&req-label=A+B&req-message=%E5%95%86%E5%BA%97&optional=yes',self.network)
        self.assertEqual(result.amount,Amount(100));self.assertEqual(result.label,'A+B');self.assertEqual(result.message,'商店')
        self.assertEqual(result.required,('amount','label','message'))
        self.assertIn('req-label=A%2BB',result.text)
        self.assertEqual(parse_payment_uri(result.text,self.network),result)
        self.assertEqual(PaymentURI(self.address,Amount(1),required=('message','amount')).required,('amount','message'))

    def test_duplicate_recognized_fields_and_encoded_aliases_reject(self):
        for query in ['amount=1&amount=2','amount=1&req-amount=1','req-label=a&label=b',
                      'message=x&req-message=x','amount=1&%61mount=1','label=a&%72eq-label=b']:
            with self.subTest(query=query),self.assertRaises(MercaturaError):parse_payment_uri(self.prefix+'?'+query,self.network)

    def test_malformed_and_unknown_required_fields_reject(self):
        for suffix in ['?req-unknown=1','?amount','?=x','?label=%','?label=%GG','?label=%FF',
                       '?label=%00','?label=%0D%0A','?label=\ud800','?label=x&&message=y','#fragment','/']:
            with self.subTest(suffix=suffix),self.assertRaises(MercaturaError):parse_payment_uri(self.prefix+suffix,self.network)
        for value in [self.prefix.replace(':', '://',1),'bitcoin:'+self.address.text,' '+self.prefix,
                      self.prefix+'\n',self.prefix.replace(self.address.text,'not-an-address'),None,True]:
            with self.subTest(value=value),self.assertRaises(MercaturaError):parse_payment_uri(value,self.network)

    def test_strict_monetary_text_and_types(self):
        for text in ['', '-1', '+1', '01', '1.', '.1', '1.001', '1.000', '1e2', '1,000', ' 1', '1 ', '١', '10000000000000000']:
            with self.subTest(text=text),self.assertRaises(MercaturaError):parse_payment_uri(self.prefix+'?amount='+text,self.network)
        for value in [1,1.0,True,'1.00']:
            with self.assertRaises(MercaturaError):PaymentURI(self.address,value)
        for required in [('unknown',),('amount','amount'),['amount'],('amount',)]:
            with self.assertRaises(MercaturaError):PaymentURI(self.address,required=required)

    def test_utf8_encoding_and_untrusted_labels(self):
        request=PaymentURI(self.address,Amount(101),'Café & 商店','order?+%#=é')
        self.assertNotIn(' ',request.text);self.assertIn('%26',request.text);self.assertIn('%23',request.text)
        self.assertEqual(parse_payment_uri(request.text,self.network),request)
        for bad in ['\x00','\r','\n','\udfff']:
            with self.assertRaises(MercaturaError):PaymentURI(self.address,label=bad)

    def test_bounded_uri_queries_and_metadata(self):
        with self.assertRaises(MercaturaError):parse_payment_uri(self.prefix+'?'+'&'.join('x='+str(i) for i in range(33)),self.network)
        with self.assertRaises(MercaturaError):PaymentURI(self.address,label='x'*2049)
        with self.assertRaises(MercaturaError):parse_payment_uri(self.prefix+'?label='+'x'*8192,self.network)
        with self.assertRaises(MercaturaError):PaymentURI(self.address,label='é'*1024,message='é'*1024)

    def test_qr_profile_boundaries_and_exact_render_adapter(self):
        count=255-len((self.prefix+'?label=').encode())
        request=PaymentURI(self.address,label='x'*count)
        payload=request.qr_payload();self.assertEqual(len(payload.data),255)
        class Renderer:
            def render(inner,data,*,error_correction,mode):
                self.assertEqual(data,request.text.encode());self.assertEqual((error_correction,mode),('L','8'));return 'rendered'
        self.assertEqual(payload.render(Renderer()),'rendered')
        long=PaymentURI(self.address,label='x'*(count+1))
        self.assertEqual(parse_payment_uri(long.text,self.network),long)
        with self.assertRaises(MercaturaError):long.qr_payload()
        with self.assertRaises(MercaturaError):payload.render(object())
        for raw in [b'',b'\xff',b'a'*256,'text']:
            with self.assertRaises(MercaturaError):QRPayload(raw)

    def test_thousand_reproducible_roundtrips(self):
        rng=random.Random(8002)
        for i in range(1000):
            network=network_parameters(['mainnet','testnet','signet','regtest'][i%4])
            address=Address(network,2+i%2,bytes(rng.randrange(256) for _ in range(32)))
            request=PaymentURI(address,Amount(rng.randrange(MAX_MONEY+1)),str(i)+' +é&','order?'+str(i))
            self.assertEqual(parse_payment_uri(request.text,network),request)
            self.assertEqual(parse_payment_uri(request.text,network).text,request.text)

    def test_actual_pinned_core_qt_parser_adapter(self):
        oracle=Path(os.environ['SDK8_URI_ORACLE']);requests=[]
        for version in [2,3]:
            for units in [0,1,101,MAX_MONEY]:
                requests.append(PaymentURI(Address(self.network,version,bytes(32)),Amount(units),'Order1001'))
        wire='\n'.join(r.text for r in requests)+'\n'+self.prefix+'?amount=1&amount=2\n'+self.prefix+'?req-unknown=x\n'
        run=subprocess.run([str(oracle)],input=wire,text=True,capture_output=True,check=True,timeout=10)
        results=[json.loads(line) for line in run.stdout.splitlines()]
        self.assertEqual(len(results),10)
        for request,result in zip(requests,results):
            self.assertTrue(result['valid']);self.assertEqual(int(result['amount']),request.amount.units)
            self.assertEqual(result['address'].lower(),request.destination.text);self.assertEqual(result['label'],'Order1001')
        self.assertTrue(results[-2]['valid']);self.assertEqual(results[-2]['amount'],'200')
        self.assertFalse(results[-1]['valid'])
