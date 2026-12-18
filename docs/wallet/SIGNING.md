# Independent Standard PQ signing (SDK6)

`StandardWalletSigner` uses local libmercatura for private ownership, derivation,
secure signing randomness and ML-DSA-65. Core supplies public blockchain data only.
No seed, expanded secret key or private recovery record is sent to that provider.
The configured Core1.0.4 node remains a trusted data source, not a proof of server
honesty or an independent consensus client. Native signing requires the explicitly
loaded qualified library; existing SDK3/4 RPC workflows remain usable without it.

```python
from mercatura.wallet.signing import StandardWalletSigner

# wallet: unlocked independent EncryptedWallet; provider: verified public provider.
# preview: funded immutable original payout/change/fee preview from WalletFeePlanner.
signer = StandardWalletSigner(wallet, provider)
reservation = signer.approve("unique-payment-operation", preview, authorize=True)
signed = signer.sign(reservation.operation, claim=reservation.claim, authorize=True)
# signed.raw remains a signed candidate. Validation and broadcast are separate.
```

Issue change before completing monitoring and selection. Approval checks explicit
wallet/full network identity, original recipients and amounts (including repeated
outputs), input order/sequence, locktime, owned derived branch1 change and exact fee
limits. It reconstructs the container instead of trusting mutable preview fields.
The entire original public request and unsigned bytes are retained before funds
are reserved. Large recipient evidence is retained separately from the compact
operation envelope, never silently truncated. Requests are bounded to1MiB; raw
containers obey configured byte and independent Core standard weight/cost limits.
These are per-operation resource budgets, not lifetime storage ceilings.

Signing accepts only an existing approved operation and its one-time claim, plus
fresh explicit authorization. Complete synchronized accounting, active reservations,
current unspent proof, amounts, scripts, coinbase eligibility and full previous
transaction hashes/output indexes must agree. Full previous containers are decoded
locally and correlated with their outpoints; supplied structured fields alone are
insufficient. The current provider needs the relevant unpruned historical block
(or otherwise qualified complete previous transaction data). Null/unavailable output
information remains unknown and fails closed. Default coinbase selection stays101
confirmations, separate from100-confirmation candidate-block consensus eligibility.

Derived keys are obtained through native account/branch/index derivation; imported
child seeds remain authenticated encrypted records and native handles. Native public
keys must match permanent records and exact spent Standard PQ commitments. Native
SHA3-384/domain primitives compute the approved five component commitments and300-byte
final payload. The final48-byte digest is signed with context `Mercatura/PQAuth/v1`,
without a terminating NUL or appended sighash byte. Every input includes exactly
3309 signature bytes and1952 public-key bytes. Local verification distinguishes an
invalid signature from inability to verify. No new cryptographic scheme is defined.

The wallet serializes the approved witness, rechecks actual full-byte fees and
resource limits, then persists signed transaction identity and evidence before
returning any signature-bearing result. Concurrent signing workers cannot acquire
a second signing claim. An interrupted/erroring signing attempt leaves a durable
financial hold; neither an expired process nor a missing callback authorizes re-signing,
reservation release, replacement or a new operation. If custody generation or input
observations change during signing, produced evidence is retained in reconciliation
and financial execution stays closed. Wallet password changes cannot revoke copies
of private material already retained elsewhere.

`signer.evidence(operation, claim=claim)` reads the exact durable original candidate,
including after wallet locking. It does not re-sign or retry submission. `signed.txid`,
`signed.wtxid` and `signed.encoded_fee` are identities/accounting evidence, not proof of
broadcast, confirmation or payment. The raw transaction is public on-chain material
but privacy-sensitive: avoid logging complete transactions, addresses or customer
associations. Keep credentials, passwords, private keys and seeds out of diagnostics.

For public Core validation, reuse `TransactionClient(rpc, journal).test_acceptance(
signed.raw.hex(), limits=limits)` with an explicitly owned `SubmissionJournal`.
Generic raw RPC cannot bypass the controlled transaction boundary. Validation is
not broadcasting. Native submission/recovery and offline PSBT are separately qualified
SDK6.14 andSDK6.13 gates; do not substitute a generic retry loop. The live SDK6.12
qualification used an explicit laboratory submission only after durable intent and
signature evidence, with isolated synthetic funds and zero Core wallets.

Qualification includes actual derived and imported native signatures in synthetic
provider tests, and a real Core-accepted/confirmed independent derived-key spend.
Core rejected altered signature, genesis, spent amount, context and payout mapping.
This is interoperability/testing evidence, not independent cryptographic certification
or unrestricted production release approval. Preserve restricted-build controls,
backup/recovery obligations and the remaining SDK6 integration/release gates.

## MercaWeave for independent signers

Standard PQ independently authorizes each spending input. MercaWeave groups eligible
post-quantum authorizations, reducing signature overhead, transaction size, potential
fees and blockchain congestion. Group identity and eligible input membership matter;
arbitrary keys cannot be grouped, and a MercaWeave recipient does not compress the
current Standard PQ witnesses. Group-aware UTXO retention, batching and consolidation
can improve high-volume economics while requiring complete group backup/recovery
metadata and readiness evidence. This signer authorizes Standard PQ inputs only;
construction supports witness-v2/v3 recipients. Independent grouped/mixed-input
signing and group recovery workflows remain SDK7. Existing qualified Core-backed
SDK3/4 MercaWeave workflows are separate; never weaken recovery safety to reduce
signature bytes. See the [comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[fee/change guide](FEES_AND_CHANGE.md) and [encrypted custody guide](ENCRYPTED_CUSTODY.md).
