# SPDX-License-Identifier: MIT
import base64
from dataclasses import FrozenInstanceError
import os
from pathlib import Path
import ssl
import tempfile
import unittest
from unittest.mock import patch
from mercatura.network import network_parameters
from mercatura.rpc import (Endpoint, Credentials, CookieCredentials, StaticCredentials,
                          EnvironmentCredentials, ApplicationCredentials)
from mercatura.errors import MercaturaError


class ConfigTests(unittest.TestCase):
    def test_defaults_and_wallet_routing(self):
        e=Endpoint(network_parameters('regtest'))
        self.assertEqual((e.host,e.port,e.path),('127.0.0.1',27773,'/'))
        self.assertEqual(e.for_wallet('wallet /?#ü').path,'/wallet/wallet%20%2F%3F%23%C3%BC')
        with self.assertRaises(FrozenInstanceError):e.wallet='x'
        with self.assertRaises(MercaturaError):e.for_wallet('a').for_wallet('b')
        for name in ('',None,'\x00'):
            with self.assertRaises(MercaturaError):e.for_wallet(name)

    def test_endpoint_negative_cases(self):
        network=network_parameters('testnet')
        for url in ('http://user:synthetic-secret@127.0.0.1:29776','http://127.0.0.1/wallet/x','ftp://localhost','http://127.0.0.1?x=1','http://127.0.0.1#x','http://127.0.0.1:99999','http://host name','http://127.0.0.1\n'):
            with self.assertRaises(MercaturaError): Endpoint.from_url(network,url)
        for host in ('user:secret@localhost','localhost/path','host name','127.0.0.1\r\nX: y','localhost%00'):
            with self.assertRaises(MercaturaError):Endpoint(network,host=host)
        with self.assertRaises(MercaturaError):Endpoint(network,host='192.0.2.1')
        self.assertEqual(Endpoint.from_url(network,'https://example.com:443/').port,443)
        self.assertEqual(Endpoint.from_url(network,'http://[::1]:1234').host,'::1')
        self.assertEqual(Endpoint(network,host='10.0.0.1',private_tunnel=True).host,'10.0.0.1')
        with self.assertRaises(MercaturaError):Endpoint(network,port=True)

    def test_credentials_and_providers(self):
        c=Credentials('synthetic-user','synthetic-secret')
        self.assertEqual(base64.b64decode(c.basic_header()[6:]),b'synthetic-user:synthetic-secret')
        self.assertNotIn('synthetic-secret',repr(c))
        self.assertEqual(StaticCredentials(c).get_credentials(),c)
        with patch.dict(os.environ,{'SDK_TEST_USER':'synthetic-user','SDK_TEST_PASS':'synthetic-secret'}):
            provider=EnvironmentCredentials('SDK_TEST_USER','SDK_TEST_PASS')
            self.assertEqual(provider.get_credentials(),c)
        with self.assertRaises(MercaturaError):provider.get_credentials()
        self.assertEqual(ApplicationCredentials(lambda:c).get_credentials(),c)
        def failure():raise RuntimeError('synthetic-secret')
        with self.assertRaises(MercaturaError) as error:ApplicationCredentials(failure).get_credentials()
        self.assertNotIn('synthetic-secret',str(error.exception))
        for user,password in (('a:b','p'),('u','p\n'),('u',''),('u',True)):
            with self.assertRaises(MercaturaError):Credentials(user,password)

    @unittest.skipUnless(os.name=='posix','POSIX cookie permission qualification')
    def test_cookie_rotation_permissions_and_types(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'cookie';provider=CookieCredentials(path)
            path.write_text('u:first');path.chmod(0o600)
            self.assertEqual(provider.get_credentials(),Credentials('u','first'))
            replacement=Path(d)/'new';replacement.write_text('u:second');replacement.chmod(0o600);replacement.replace(path)
            self.assertEqual(provider.get_credentials(refresh=True),Credentials('u','second'))
            path.chmod(0o644)
            with self.assertRaises(MercaturaError):provider.get_credentials()
            path.chmod(0o600)
            link=Path(d)/'link';link.symlink_to(path)
            with self.assertRaises(MercaturaError):CookieCredentials(link).get_credentials()
            with self.assertRaises(MercaturaError):CookieCredentials(Path(d)).get_credentials()
            path.write_text('x'*8193)
            with self.assertRaises(MercaturaError):provider.get_credentials()
            path.unlink()
            with self.assertRaises(MercaturaError):provider.get_credentials()

    def test_tls_verification(self):
        e=Endpoint(network_parameters('signet'),scheme='https',host='example.com')
        context=e.tls_context()
        self.assertTrue(context.check_hostname)
        self.assertEqual(context.verify_mode,ssl.CERT_REQUIRED)
        self.assertEqual(context.minimum_version,ssl.TLSVersion.TLSv1_2)
        with tempfile.TemporaryDirectory() as d:
            with self.assertRaises(MercaturaError):Endpoint(e.network,scheme='https',ca_file=Path(d)/'missing').tls_context()
