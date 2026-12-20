#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only approved wire-format interoperability, never application runtime."""
import hashlib,json,sys
from pathlib import Path
from mercatura.merchant.webhook_auth import WebhookSecret,WebhookRetryPolicy,webhook_frame,webhook_mac,webhook_headers,verify_webhook
ROOT=Path(__file__).resolve().parents[1]
def main():
 out=Path(sys.argv[1]);go=json.loads((out/'GO.json').read_text());body=bytes.fromhex(go['body_hex']);secret=WebhookSecret(bytes.fromhex(go['secret_hex']));checks=0
 for row in json.loads((ROOT/'docs/implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json').read_text())['cases']:
  key=WebhookSecret(bytes.fromhex(row['secret_hex']));b=bytes.fromhex(row['body_hex']);ts=int(row['timestamp_uint64_decimal']);event=row['event_id_utf8']
  assert webhook_frame(ts,event,b).hex()==row['frame_hex'];assert webhook_mac(key,ts,event,b)==row['hmac_sha3_384_hex'];checks+=2
 for now in (1699999700,1700000000,1700000300):assert verify_webhook(secret,go['headers'],body,now=now).body==body;checks+=1
 assert WebhookRetryPolicy().to_dict()==go['policy'];checks+=1
 event=go['headers']['X-Mercatura-Event-Id'];headers=webhook_headers(secret,1700000015,event,body)
 result=dict(status='PASS',checks=checks,body_hex=body.hex(),headers=headers,accepted_source_sha256=hashlib.sha256((ROOT/'sdk/python/src/mercatura/merchant/webhook_auth.py').read_bytes()).hexdigest())
 (out/'PYTHON.json').write_text(json.dumps(result,indent=2)+'\n');print('PASS Python webhook interop',checks)
if __name__=='__main__':main()
