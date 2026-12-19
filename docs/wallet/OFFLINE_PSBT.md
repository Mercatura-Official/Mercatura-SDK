# Standard PQ offline PSBT signing

SDK development version 1.0.0-dev; qualified Linux x86-64 native ABI1.0 and pinned Core1.0.4. Use disposable regtest funds first. Native signing does not contact a node. Preparation and watch-only storage work without native cryptography; final cryptographic verification needs libmercatura. Offline approval is not evidence of current input spendability.

`prepare_psbt(unsigned_raw: bytes, previous_transactions: tuple[bytes, ...], *, public_keys: tuple[bytes | None, ...] | None = None) -> StandardPSBT` requires complete previous transactions in input order. Their canonical transaction bodies must match every input transaction ID, index, amount and Standard PQ script. Witness-only previous-output claims are insufficient. Core's canonical stripping of previous-transaction witness is accepted only when the complete stripped transaction bytes agree.

`StandardPSBT.parse(bytes_or_base64)` parses canonical PSBTv0. `encode()` returns Base64. Unknown fields survive merge; conflicting fields or different unsigned transactions fail. Mercatura's exact proprietary public-key/signature fields carry1952/3309 bytes, with DEFAULT sighash0 and no appended byte. ECDSA partial signatures do not substitute for post-quantum authorization. Finalization requires all inputs' valid native signatures, exact original transaction contents and approved fee limits.

With an explicitly loaded `native: NativeLibrary`, an existing unlocked `EncryptedWallet`, validated `recipients: tuple[TransactionOutput, ...]`, `limits: FeeLimits`, and original `psbt`:

```python
from mercatura.wallet.psbt import WalletPSBT

engine = WalletPSBT(wallet.database, wallet=wallet)
ticket = engine.approve("unique-offline-operation", psbt, recipients,
                        change_indexes=(), limits=limits, authorize=True)
signed = engine.sign(ticket, authorize=True)
raw = signed.finalize(native, wallet.identity.network, limits=limits)
```

`sign` persists the signed transaction and PSBT atomically before returning. An owned change output must be from the derived change branch. Recipient ordering and repeated destination outputs remain distinct. The ticket binds wallet identity, original unsigned bytes and immutable input/output/fee approval. `result(ticket)` reads retained evidence after restart; it does not sign again.

For watch-only preparation use `WalletPSBT(watch_database)`, approve permanent known public ownership, then `export(ticket, authorize=True)`. Export writes durable evidence and an unresolved financial hold before returning. An independently controlled offline signer approves the same original inputs, recipients, change and limits in its own custody database. Transfer only the public PSBT. On return, `accept(ticket, signed, native=native, authorize=True)` verifies the original transaction and signatures, then persists exact signed bytes. Watch-only capability never gains private signing authority.

`sign(..., allow_partial=True)` signs only owned inputs. Missing others keep the operation EXTERNAL_SIGNING and funds reserved. Merge the remaining valid signatures and explicitly accept the complete original result. A partial artifact must never be represented as final. `cancel_unsigned(ticket, authorize=True)` is restricted to a never-exported, never-started unsigned operation. An exported artifact, interrupted signer or absent local completion record cannot establish non-execution. No automatic recreation, re-signing, reservation expiry or financial retry is provided. Independent submissions remain a separate lifecycle.

Storage schema11 adds permanent PSBT approvals, outpoint reservations and append-only artifacts; schema12 protects reservation identities and prohibits reactivation. Per-operation PSBT bytes are bounded at8MiB, approval at1MiB, maps at4096 entries and transactions at1000 inputs/outputs, further constrained by wallet resource budgets,400000-byte default, separate Core weight and verification-cost limits. These are processing limits, not lifetime record ceilings. Inconsistent hashes, stale tickets, conflicting claims or storage failures fail closed and preserve evidence. Relevant structured errors:4001/4005 malformed input,6007 readiness/hold,6008 inconsistent storage,6011 state/claim conflict,6014 missing signing authority,8006 changed approval,8007 missing authorization,8008 quarantined evidence.

## MercaWeave for offline-signing integrators

Standard PQ uses an independent ML-DSA authorization for each input. MercaWeave can group eligible inputs sharing the required authorization-group identity, reducing signature overhead, transaction bytes, potential fees, block-space use and congestion pressure. Paying a MercaWeave destination does not compress this transaction's Standard PQ input authorizations. The Standard signer above remains supported. SDK7 GroupWalletPSBT adds exact group/mixed metadata, native offline signing and watch-only handoff after current group recovery. See [group PSBT workflows](../mercaweave/MIXED_PSBT.md). Do not import arbitrary group fields as Standard PQ authorization or assume arbitrary MercaWeave keys can combine. Keep current seed/imported-key records, group membership, permanent issuance/operation evidence and independently current recovery attestations. Configure parser/resource limits explicitly. Compromised group custody can expose associated funds; public monitoring proofs do not grant signing authority. See [MercaWeave architecture and limits](../native/MERCAWEAVE.md) and the [authoritative MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
