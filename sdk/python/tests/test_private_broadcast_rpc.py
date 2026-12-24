# SPDX-License-Identifier: MIT
import unittest
from unittest.mock import Mock

from mercatura.errors import CoreRPCError, ValidationError
from mercatura.rpc import PrivateBroadcastPage
from mercatura.rpc.methods import TypedRPC


class PrivateBroadcastRPCTests(unittest.TestCase):
    def test_legacy_and_paged_contracts(self):
        row = {"txid": "1" * 64, "wtxid": "2" * 64, "hex": "ab",
               "peers": [{"address": "peer", "sent": 10, "received": 11}]}
        client = Mock()
        client.call.return_value = {"transactions": [row]}
        rpc = TypedRPC(client)
        legacy = rpc.private_broadcast_info()
        client.call.assert_called_once_with("getprivatebroadcastinfo", [])
        self.assertIsNone(legacy.next_cursor)
        self.assertIsNone(legacy.transactions[0].status)
        self.assertEqual(legacy.transactions[0].peers[0]["received"], 11)

        cursor = "2:" + "2" * 64
        client.call.return_value = {
            "transactions": [dict(row, time_added=7, status="exhausted", attempts_remaining=0)],
            "next_cursor": cursor,
        }
        page = rpc.private_broadcast_info(limit=1, cursor=cursor)
        client.call.assert_called_with("getprivatebroadcastinfo", {"limit": 1, "cursor": cursor})
        self.assertEqual((page.next_cursor, page.transactions[0].status, page.transactions[0].attempts_remaining),
                         (cursor, "exhausted", 0))
        with self.assertRaises(ValidationError):
            rpc.private_broadcast_info(limit=0)
        with self.assertRaises(ValidationError):
            PrivateBroadcastPage.from_rpc({"transactions": [dict(row, attempts_remaining=-1)]})

    def test_queue_full_classification(self):
        self.assertTrue(CoreRPCError(-37, financially_sensitive=True).private_broadcast_queue_full)
        self.assertFalse(CoreRPCError(-38).private_broadcast_queue_full)

    def test_nonterminal_page_requires_progress_and_bounded_cursor(self):
        for payload in ({"transactions": [], "next_cursor": ""},
                        {"transactions": [], "next_cursor": "1:" + "1" * 64},
                        {"transactions": [], "next_cursor": "x" * 86},
                        {"next_cursor": "1:" + "1" * 64}):
            with self.subTest(payload=payload), self.assertRaises(ValidationError):
                PrivateBroadcastPage.from_rpc(payload)
        self.assertEqual(PrivateBroadcastPage.from_rpc({"transactions": []}).transactions, ())
