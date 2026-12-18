# Independent ordered transaction containers

Use the same reviewed ordered unsigned primitive as SDK4. Independent construction
and local decoding require neither Core nor libmercatura. Construction does not
prove input ownership, previous-output amounts, fees, authorization, maturity or
mempool acceptance. Financial controllers must separately verify that evidence.

```python
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput, TransactionOutput
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.wire import decode_transaction

# Explicit network and public synthetic data, for a local preview only.
destination = Address(network, 2, bytes(32))
inputs = (TransactionInput(OutPoint("11" * 32, 0)),)
recipients = (TransactionOutput(destination, Amount(100)),
              TransactionOutput(destination, Amount(100)))
prepared = construct_standard(network, inputs, recipients)
assert prepared.recipient_indexes == (0, 1)
assert decode_transaction(bytes.fromhex(prepared.transaction.raw)).txid == prepared.transaction.txid
```

`construct_standard(network, inputs, recipients, *, change=None,
change_position=None, locktime=0, resources=None)` returns an immutable public
`UnsignedStandardTransaction`: explicit network context, transaction, exact
recipient indexes, optional change index, estimated signed metrics and verification
cost. Inputs/recipients are tuples. Repeated destinations and amounts remain distinct
outputs in caller order. Input order, uint32 sequences and locktime remain explicit.
Change can be inserted at any valid position; identify it by the returned index,
not address equality. The wallet must prove change ownership separately. Spending
inputs must be empty-scriptSig, unsigned, non-coinbase Standard PQ candidates.
This container checks their structure; ownership/signing belongs to SDK6.12.

`decode_transaction(raw: bytes, *, maximum_bytes=400000, maximum_inputs=1000,
maximum_outputs=1000)` checks bounded canonical CompactSize framing, fields,
unique inputs, monetary ranges/totals, complete consumption and non-superfluous
witness encoding. It correlates local TxId/WTxId. This is container decoding,
not script or signature verification or a replacement consensus implementation.
`serialize_transaction(transaction, *, witnesses=None, maximum_bytes=8388608)`
checks resource budgets before joining variable buffers. Witness override is for
explicit signing assembly; synthetic witness bytes are never valid-signature evidence.
Raw transactions contain no network identifier: preserve SDK network context and
require authoritative network binding during signing, not serialization alone.

`TransactionResources` defaults to400000 serialized bytes,400000 Core standard
weight and16000 standard verification-cost units. These are separate guards.
Standard PQ estimated witness length is5268 bytes per input plus the transaction
marker. Verification cost is4 units per input. Weight is3 times stripped bytes plus
full serialized bytes. Fee accounting receives no inherited witness discount:
fee size is full serialized bytes, subject to applicable verification accounting.
The Core standard weight/verification ceilings cannot be raised through this
construction policy; operators may choose stricter limits. Configuring larger
byte transport budgets does not waive Core policy. Default construction supports
up to1000 inputs/total outputs, additionally constrained by signed resource limits.

The former100000-byte application restriction remains removed. Qualification includes
local predicted signed size beyond100000 bytes and preserves the earlier SDK4
confirmed101012-byte evidence. Pinned Core decoder parity covers repeated identical
and different outputs, multiple repeated destinations, Standard PQ/MercaWeave
recipients, every change position and unsigned/synthetic witness framing. Decoder
parity is not evidence of valid signatures or successful submission. Real independent
Standard PQ signing and acceptance is a separate mandatory gate.

## MercaWeave for transaction builders

Standard PQ uses separate post-quantum ownership authorizations. MercaWeave groups
eligible input authorizations to reduce signatures, transaction size, fees and
block-space/congestion pressure. Paying a MercaWeave destination alone does not
compress the current inputs. Eligible group identities, UTXO management and batching
must be considered together; arbitrary keys cannot be combined into a group.
This builder supports mixed witness-v2/v3 destinations and preserves repeated
outputs without merging them. Its spending-size model is Standard PQ only;
independent grouped and mixed-input witnesses remain SDK7. Use qualified Core-backed
SDK3/4 workflows for current MercaWeave custody. Retain group backup/recovery evidence
before distributing addresses or selecting compressed authorization; smaller size
never justifies weaker recovery. See the [comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [input planning guide](COIN_SELECTION.md).
