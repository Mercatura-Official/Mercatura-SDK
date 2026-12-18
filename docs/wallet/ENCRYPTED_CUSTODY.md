# Independent encrypted custody (SDK6 development)

This guide covers the independent wallet's native encryption foundation. It does
not establish complete wallet acceptance, independent transaction readiness, or
production certification. SDK3/SDK4 Core-backed APIs remain usable without any
native library; independent custody explicitly requires a qualified libmercatura.
The current native wallet dependency profile is qualified on Linux x86-64 only.
Use Python3.10+, the pinned Core1.0.4 compatibility baseline for blockchain access,
and trusted, verified local native artifacts. No library downloads occur at runtime.

## Create, unlock, derive and close

The database parent must be an owned private directory (0700). The database is
created exclusively as0600 and never overwrites an existing wallet. Load the
native library by its verified absolute path. Supply password bytes explicitly;
there is no implicit text normalization. Prefer caller-owned bytearrays that your
application can wipe. Python/host copies are not universally protected or erasable.

```python
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet

# Isolated development directory; obtain the password through your own secure UI.
# native_path and password are explicit caller inputs, never log either secret.
native = NativeLibrary(native_path)
directory = Path(development_directory).resolve()
directory.mkdir(mode=0o700, exist_ok=True)
with EncryptedWallet.create(
    directory / 'independent.sqlite', network_parameters('regtest'), password,
    native=native, automatic_lock_seconds=300,
) as wallet:
    wallet.unlock(password)
    public_record = wallet.derive('receive-reservation-0001', account=0, branch=0)
    # This is a public key record, not evidence of blockchain synchronization.
    wallet.lock()
```

`EncryptedWallet.create` returns locked. Open an existing wallet through
`EncryptedWallet(WalletDatabase(absolute_path), native)` and explicitly unlock.
`derive(operation, account=0, branch=0)` reserves a durable coordinate first;
repeating an operation returns the same key and changing its details is rejected.
Receive and change branches are0 and1. Use context managers or `close()`;
garbage collection and interpreter shutdown are not lifetime guarantees.
No application or provider should receive the native master/child key handles.

## Imported keys and password changes

`wallet.import_child_seed(operation, child_seed32, authorize=True)` imports the
approved raw child seed into native custody and persists authenticated ciphertext
atomically with its public record. It does not accept arbitrary expanded keys or
pretend to parse Core portable files. Portable .pqseed/.pqkey and full restoration
remain the distinct SDK6.15 gate. A master seed alone cannot recover imported keys.
The lower-level KeyManager RAM-only import primitive is rejected once an encrypted
vault exists; use EncryptedWallet for durable imported custody.

`wallet.change_password(old_password, new_password, authorize=True)` verifies the
old envelope and seed identity and atomically rewraps the data key. It locks the
current session. Other open sessions fail on their next custody operation through
a durable generation check; password change is not a mechanism for preemptively
revoking arbitrary native handles previously given to a caller. A process crash
before commit preserves the old password; after commit the new password applies.
Earlier independently retained backups still use their earlier passwords.

The default automatic lock is300 seconds from successful unlock, without extension
on activity. Configure0 to disable it explicitly, or1..86400 seconds. Both timer and
monotonic deadline checks apply; stale cancelled timers cannot lock a newer session.
An active operation is serialized with locking: locking does not interrupt native
code halfway through an operation. No automatic Core wallet unlocking is involved.

## Cryptographic and resource policy

Profile1 is Argon2id1.3,65536KiB,3passes,4lanes,1worker,32-byte salt and32-byte key.
XChaCha20-Poly1305 uses fresh24-byte nonces and16-byte tags. The password wraps a
random data key; that key encrypts master/imported seeds in native secure buffers.
Wallet UUID, full canonical identity/network context, genesis, record UUID, kind,
format, profile and envelope header are authenticated. Unknown formats/profiles,
incorrect context, wrong passwords and tampering fail before private publication.
There is no implicit data-key export and no silent downgrade to salt16.

Passwords are1..1024 bytes. At most two native KDFs per library instance run at once;
excess requests fail9008. Budget approximately128MiB for two workspaces, plus
process overhead. Separate processes need their own operator concurrency budget.
`require_lock=True` propagates to sensitive native allocations, including the KDF
workspace; insufficient OS memory-lock allowance fails9008. Default locking is best
effort. A held handle's `memory_locked` reports that handle's storage, not protection
of every stack, caller copy, backend intermediate or the host itself.

Authentication failure is6009; invalid format6008; invalid parameters4001;
unavailable native capability5004; RNG failure7002; allocation failure9007;
resource/required-lock failure9008. Errors contain stable codes and no passwords,
seeds or ciphertext dumps. Do not convert a failed unlock into an empty/new wallet.
Storage failures retain pending identities; a public file alone is not a key backup.

## Standard PQ and MercaWeave custody planning

Standard PQ wallet keys authorize individual witness-v2 inputs. MercaWeave groups
eligible post-quantum spending authorization so multiple inputs can share signature
overhead. Suitable high-volume custodians can reduce transaction size, fees and
block-space consumption, lowering congestion pressure. Paying a MercaWeave address
does not by itself compress the sender's current authorization; group membership,
UTXO selection and batching determine eligibility and actual savings.

For an encrypted-wallet integrator, backup completeness is more important than
compression. Preserve imported keys and issuance metadata as well as the master.
Future independent MercaWeave custody also requires the correct group/recovery
records; arbitrary inputs must never be assumed to share a group. SDK6 recognizes
MercaWeave destinations but does not implement independent grouped wallet issuance,
spending or group restoration. Those are SDK7, and are not implied by this encryption
API. Core remains the authority for currently supported Core-backed grouped flows.
See the [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[SDK6 architecture](../implementation/sdk6/SDK6_ARCHITECTURE.md), and
[authenticated native format](../implementation/sdk6/SDK6_ENCRYPTION_DESIGN.md).

## Deployment restrictions

Retain restricted local Setuptools build controls (SDK3-BUILD-001): explicit packages,
exact content inventory, approved data only, pinned builder and provenance checks.
No public package distribution, stable release, independent security certification
or unrestricted production approval is granted. Source distributions have a separate
qualification gate. Preserve all existing maturity, ordered-output and Core history
compatibility restrictions. Back up and reconcile safely before relying on a wallet;
these encryption tests do not prove complete blockchain discovery or recoverability.
