# Package wallet

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet`.

[Capability guide](../INDEPENDENT_WALLETS.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="addressmanager"></a>

## AddressManager

AddressManager borrows explicit public storage and optional private custody.
Watch-only construction accepts no private owner; read-only services must use
that form. Zero is invalid. Allocation never establishes financial readiness.

```go
type AddressManager struct {
	database *Database
	wallet   *Encrypted
}
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="newaddressmanager"></a>

## NewAddressManager

```go
func NewAddressManager(database *Database, wallet *Encrypted) (*AddressManager, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="addressmanager-allocate"></a>

## *AddressManager.Allocate

```go
func (a *AddressManager) Allocate(ctx context.Context, operation string, options DeriveOptions) (AddressRecord, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="addressmanager-allocateimported"></a>

## *AddressManager.AllocateImported

```go
func (a *AddressManager) AllocateImported(ctx context.Context, operation string, key KeyRecord) (AddressRecord, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="addressmanager-watch"></a>

## *AddressManager.Watch

```go
func (a *AddressManager) Watch(ctx context.Context, operation string, address addresses.Address, authorize bool) (AddressRecord, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="addressmanager-destination"></a>

## *AddressManager.Destination

```go
func (a *AddressManager) Destination(text string) (addresses.Address, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="addressmanager-page"></a>

## *AddressManager.Page

```go
func (a *AddressManager) Page(ctx context.Context, after int64, limit int) ([]AddressRecord, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="addressmanager-lookup"></a>

## *AddressManager.Lookup

```go
func (a *AddressManager) Lookup(ctx context.Context, script []byte) (AddressRecord, bool, error)
```

[Source](../../../sdk/go/wallet/address_manager.go)

<a id="backuppolicy"></a>

## BackupPolicy

BackupPolicy bounds streaming work. Zero fields select 64 KiB chunks, a 1 GiB
snapshot cap, 120 seconds and 128 pages per copy. Nil free-space reserve means
64 MiB; an explicit zero remains supported. It imposes no lifetime record cap.

```go
type BackupPolicy struct {
	ChunkBytes           int
	MaximumSnapshotBytes int64
	MaximumDuration      time.Duration
	CopyPages            int
	MinimumFreeBytes     *uint64
}
```

[Source](../../../sdk/go/wallet/backup.go)

<a id="backupreceipt"></a>

## BackupReceipt

BackupReceipt records an actually published no-overwrite file. A nonempty Path
alongside an error means publication completed but a later receipt step failed.
Authentication alone does not establish freshness or financial readiness.

```go
type BackupReceipt struct {
	BackupID, Category, Path, SHA256 string
	SnapshotBytes                    int64
}
```

[Source](../../../sdk/go/wallet/backup.go)

<a id="backupoptions"></a>

## BackupOptions

BackupOptions borrows an optional complete submission journal. The journal is
mandatory when wallet submission records exist; it is never inferred or omitted.

```go
type BackupOptions struct {
	Policy  BackupPolicy
	Journal *transactions.Journal
}
```

[Source](../../../sdk/go/wallet/backup.go)

<a id="backupcontext"></a>

## BackupContext

```go
func BackupContext(header map[string]any, index uint32, chunk uint64, length uint32) ([]byte, error)
```

[Source](../../../sdk/go/wallet/backup.go)

<a id="createbackup"></a>

## CreateBackup

CreateBackup captures opaque encrypted custody, durable wallet state and any
required submission journal in the established authenticated MCA6BKP1 format.
Source custody must be unlocked; no private key is exported into Go memory.

```go
// CreateBackup captures opaque encrypted custody, durable wallet state and any
// required submission journal in the established authenticated MCA6BKP1 format.
// Source custody must be unlocked; no private key is exported into Go memory.
func CreateBackup(ctx context.Context, source *Encrypted, destination string, password []byte, options BackupOptions, authorize bool) (BackupReceipt, error)
```

[Source](../../../sdk/go/wallet/backup.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="createwatchonlybackup"></a>

## CreateWatchOnlyBackup

CreateWatchOnlyBackup uses a dedicated ephemeral native data key and retains
no private wallet owner. Its plaintext snapshot must contain no custody rows.

```go
// CreateWatchOnlyBackup uses a dedicated ephemeral native data key and retains
// no private wallet owner. Its plaintext snapshot must contain no custody rows.
func CreateWatchOnlyBackup(ctx context.Context, database *Database, library *native.Library, destination string, password []byte, options BackupOptions, authorize bool) (BackupReceipt, error)
```

[Source](../../../sdk/go/wallet/backup.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="restorebackupoptions"></a>

## RestoreBackupOptions

RestoreBackupOptions preserves operator storage/resource policies and can
require native locked memory. Authentication never establishes freshness.

```go
type RestoreBackupOptions struct {
	Policy        BackupPolicy
	StoragePolicy StoragePolicy
	RequireLock   bool
}
```

[Source](../../../sdk/go/wallet/backup_restore.go)

<a id="restorebackup"></a>

## RestoreBackup

RestoreBackup authenticates every frame and file digest before SQLite parsing.
It publishes a new private directory only after identity/custody validation and
durable recovery holds. The restored wallet always reopens locked and unready.

```go
// RestoreBackup authenticates every frame and file digest before SQLite parsing.
// It publishes a new private directory only after identity/custody validation and
// durable recovery holds. The restored wallet always reopens locked and unready.
func RestoreBackup(ctx context.Context, source, destination string, password []byte, profile network.Parameters, library *native.Library, options RestoreBackupOptions, authorize bool) (string, error)
```

[Source](../../../sdk/go/wallet/backup_restore.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="backupfreshness"></a>

## BackupFreshness

BackupFreshness compares local retained evidence only. CURRENT is not an
independently trusted anti-rollback guarantee and does not authorize spending.

```go
// BackupFreshness compares local retained evidence only. CURRENT is not an
// independently trusted anti-rollback guarantee and does not authorize spending.
func BackupFreshness(ctx context.Context, database *Database) (string, error)
```

[Source](../../../sdk/go/wallet/backup_validation.go)

<a id="coreclient"></a>

## CoreClient

```go
type CoreClient = transactions.CoreWallet
```

[Source](../../../sdk/go/wallet/core.go)

<a id="coreoperation"></a>

## CoreOperation

```go
type CoreOperation = transactions.WalletOperation
```

[Source](../../../sdk/go/wallet/core.go)

<a id="corereceiveoptions"></a>

## CoreReceiveOptions

```go
type CoreReceiveOptions = transactions.ReceiveOptions
```

[Source](../../../sdk/go/wallet/core.go)

<a id="corebalances"></a>

## CoreBalances

```go
type CoreBalances = transactions.WalletBalances
```

[Source](../../../sdk/go/wallet/core.go)

<a id="corehistoryentry"></a>

## CoreHistoryEntry

```go
type CoreHistoryEntry = transactions.WalletHistoryEntry
```

[Source](../../../sdk/go/wallet/core.go)

<a id="newcore"></a>

## NewCore

NewCore borrows the selected RPC scope and concrete permanent submission journal.

```go
// NewCore borrows the selected RPC scope and concrete permanent submission journal.
func NewCore(client *rpc.Client, journal *transactions.Journal) (*CoreClient, error)
```

[Source](../../../sdk/go/wallet/core.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="database"></a>

## Database

Database owns one private SQLite connection with permanent immutable wallet
identity. Copies share state; Close revokes aliases and drains accepted calls.
Zero is closed. It stores encrypted custody and public state, never plaintext keys.

```go
type Database struct{ state *databaseState }
```

[Source](../../../sdk/go/wallet/database.go)

<a id="createdatabase"></a>

## CreateDatabase

CreateDatabase exclusively creates a wallet file in an existing owned private
directory. Existing files are never replaced, initialized or reassigned.

```go
// CreateDatabase exclusively creates a wallet file in an existing owned private
// directory. Existing files are never replaced, initialized or reassigned.
func CreateDatabase(ctx context.Context, path string, identity Identity, policy StoragePolicy) (*Database, error)
```

[Source](../../../sdk/go/wallet/database.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="opendatabase"></a>

## OpenDatabase

OpenDatabase opens an existing wallet, qualifies historical migrations and
preserves its identity. Opening never establishes synchronization or readiness.

```go
// OpenDatabase opens an existing wallet, qualifies historical migrations and
// preserves its identity. Opening never establishes synchronization or readiness.
func OpenDatabase(ctx context.Context, path string, policy StoragePolicy) (*Database, error)
```

[Source](../../../sdk/go/wallet/database.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="database-identity"></a>

## *Database.Identity

```go
func (d *Database) Identity() (Identity, error)
```

[Source](../../../sdk/go/wallet/database.go)

<a id="database-closed"></a>

## *Database.Closed

```go
func (d *Database) Closed() bool
```

[Source](../../../sdk/go/wallet/database.go)

<a id="database-close"></a>

## *Database.Close

```go
func (d *Database) Close() error
```

[Source](../../../sdk/go/wallet/database.go)

<a id="database-policy"></a>

## *Database.Policy

```go
func (d *Database) Policy() StoragePolicy
```

[Source](../../../sdk/go/wallet/database.go)

<a id="database-storagestatus"></a>

## *Database.StorageStatus

```go
func (d *Database) StorageStatus(ctx context.Context) (StorageStatus, error)
```

[Source](../../../sdk/go/wallet/database.go)

<a id="addressrecord"></a>

## AddressRecord

AddressRecord is copied permanent ownership evidence. KeySequence is zero when
absent; sequence identities are positive and never recycled. Script is copied.

```go
type AddressRecord struct {
	Sequence              int64
	RecordID, OperationID string
	KeySequence           int64
	Address               string
	Script                []byte
	Origin                Origin
}
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="addressregistration"></a>

## AddressRegistration

```go
type AddressRegistration struct {
	KeySequence     int64
	Origin          Origin
	Generation      int64
	FreshDerivation bool
}
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-registeraddress"></a>

## *Database.RegisterAddress

RegisterAddress retains Standard PQ ownership and idempotent issuance identity.
It never signs, scans or establishes readiness. Group ownership uses the group
controller's atomic distribution records rather than this Standard PQ path.

```go
// RegisterAddress retains Standard PQ ownership and idempotent issuance identity.
// It never signs, scans or establishes readiness. Group ownership uses the group
// controller's atomic distribution records rather than this Standard PQ path.
func (d *Database) RegisterAddress(ctx context.Context, operation string, address addresses.Address, options AddressRegistration) (AddressRecord, error)
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-addresspage"></a>

## *Database.AddressPage

```go
func (d *Database) AddressPage(ctx context.Context, after int64, limit int) ([]AddressRecord, error)
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-addresslookup"></a>

## *Database.AddressLookup

```go
func (d *Database) AddressLookup(ctx context.Context, script []byte) (AddressRecord, bool, error)
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-string"></a>

## *Database.String

```go
func (d *Database) String() string
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-gostring"></a>

## *Database.GoString

```go
func (d *Database) GoString() string
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="database-marshaljson"></a>

## *Database.MarshalJSON

```go
func (d *Database) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/wallet/database_addresses.go)

<a id="vault"></a>

## Vault

Vault contains copied encrypted custody records, never a private native handle.
Its zero value is absent. Ordinary formatting hides wallet ciphertext contents.

```go
type Vault struct {
	RecordID                 string
	Generation               int64
	WrappedKey, MasterCipher []byte
}
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="vault-string"></a>

## Vault.String

```go
func (v Vault) String() string
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="vault-gostring"></a>

## Vault.GoString

```go
func (v Vault) GoString() string
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-vault"></a>

## *Database.Vault

```go
func (d *Database) Vault(ctx context.Context) (Vault, bool, error)
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-initializevault"></a>

## *Database.InitializeVault

```go
func (d *Database) InitializeVault(ctx context.Context, recordID string, wrappedKey, masterCipher []byte) error
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-requiregeneration"></a>

## *Database.RequireGeneration

```go
func (d *Database) RequireGeneration(ctx context.Context, generation int64) error
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-rewrapvault"></a>

## *Database.RewrapVault

```go
func (d *Database) RewrapVault(ctx context.Context, generation int64, oldWrapped, newWrapped []byte) error
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-reserveimport"></a>

## *Database.ReserveImport

```go
func (d *Database) ReserveImport(ctx context.Context, operation string, generation int64) error
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-finishencryptedimport"></a>

## *Database.FinishEncryptedImport

```go
func (d *Database) FinishEncryptedImport(ctx context.Context, operation string, public []byte, commitment string, cipher []byte, generation int64) error
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="database-encryptedimport"></a>

## *Database.EncryptedImport

```go
func (d *Database) EncryptedImport(ctx context.Context, keySequence int64) ([]byte, error)
```

[Source](../../../sdk/go/wallet/database_custody.go)

<a id="origin"></a>

## Origin

```go
type Origin string
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="derived"></a>

## Derived

```go
const Derived Origin = "DERIVED"
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="imported"></a>

## Imported

```go
const Imported Origin = "IMPORTED"
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="watchonlyorigin"></a>

## WatchOnlyOrigin

```go
const WatchOnlyOrigin Origin = "WATCH_ONLY"
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="mercaweaveorigin"></a>

## MercaWeaveOrigin

```go
const MercaWeaveOrigin Origin = "MERCAWEAVE"
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="keyrecord"></a>

## KeyRecord

KeyRecord contains public ownership evidence, with uint32 coordinates only for
Origin Derived. PublicKey is a caller-owned copy; no private key is included.

```go
type KeyRecord struct {
	Sequence               int64
	RecordID, OperationID  string
	Origin                 Origin
	Account, Branch, Index uint32
	State                  string
	PublicKey              []byte
	Commitment             string
}
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="database-keyrecord"></a>

## *Database.KeyRecord

```go
func (d *Database) KeyRecord(ctx context.Context, operation string) (KeyRecord, bool, error)
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="database-reservekey"></a>

## *Database.ReserveKey

ReserveKey permanently reserves the next coordinate under an idempotent
operation identity. Reservation alone grants neither a usable key nor custody.

```go
// ReserveKey permanently reserves the next coordinate under an idempotent
// operation identity. Reservation alone grants neither a usable key nor custody.
func (d *Database) ReserveKey(ctx context.Context, operation string, account, branch uint32) error
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="database-finishkey"></a>

## *Database.FinishKey

```go
func (d *Database) FinishKey(ctx context.Context, operation string, public []byte, commitment string, imported bool) error
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="database-keypage"></a>

## *Database.KeyPage

```go
func (d *Database) KeyPage(ctx context.Context, after int64, limit int) ([]KeyRecord, error)
```

[Source](../../../sdk/go/wallet/database_keys.go)

<a id="encryptedoptions"></a>

## EncryptedOptions

```go
type EncryptedOptions struct {
	AutomaticLock        *time.Duration
	RequireLock          bool
	MaximumLoadedImports int
	StoragePolicy        StoragePolicy
}
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted"></a>

## Encrypted

Encrypted owns its Database after successful OpenEncrypted/CreateEncrypted and
borrows the explicit native Library. It always starts locked. Copies alias
ownership; Close revokes private authority and drains before closing storage.

```go
type Encrypted struct{ state *encryptedState }
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="custodycontext"></a>

## CustodyContext

CustodyContext returns the exact112-byte shared authenticated binding. It
contains public identity metadata only and never establishes private authority.

```go
// CustodyContext returns the exact112-byte shared authenticated binding. It
// contains public identity metadata only and never establishes private authority.
func CustodyContext(identity Identity, recordID string, kind uint32) ([]byte, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="openencrypted"></a>

## OpenEncrypted

```go
func OpenEncrypted(ctx context.Context, database *Database, library *native.Library, options EncryptedOptions) (*Encrypted, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="createencrypted"></a>

## CreateEncrypted

CreateEncrypted creates independent authenticated custody and returns locked.
Kind must be Private or OfflineSigner. Password is caller-owned during the
call; no plaintext seed/expanded key is copied into Go or persisted.

```go
// CreateEncrypted creates independent authenticated custody and returns locked.
// Kind must be Private or OfflineSigner. Password is caller-owned during the
// call; no plaintext seed/expanded key is copied into Go or persisted.
func CreateEncrypted(ctx context.Context, path string, profile network.Parameters, password []byte, library *native.Library, kind Kind, options EncryptedOptions) (*Encrypted, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="encrypted-identity"></a>

## *Encrypted.Identity

```go
func (w *Encrypted) Identity() (Identity, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-database"></a>

## *Encrypted.Database

```go
func (w *Encrypted) Database() (*Database, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-session"></a>

## *Encrypted.Session

```go
func (w *Encrypted) Session() (*Session, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-lock"></a>

## *Encrypted.Lock

Lock revokes future private dispatch immediately, then drains and destroys
already borrowed native resources. It does not discard completed signatures.

```go
// Lock revokes future private dispatch immediately, then drains and destroys
// already borrowed native resources. It does not discard completed signatures.
func (w *Encrypted) Lock() error
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-unlock"></a>

## *Encrypted.Unlock

```go
func (w *Encrypted) Unlock(ctx context.Context, password []byte) error
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-derive"></a>

## *Encrypted.Derive

```go
func (w *Encrypted) Derive(ctx context.Context, operation string, options DeriveOptions) (KeyRecord, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-close"></a>

## *Encrypted.Close

```go
func (w *Encrypted) Close() error
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-string"></a>

## *Encrypted.String

```go
func (w *Encrypted) String() string
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-gostring"></a>

## *Encrypted.GoString

```go
func (w *Encrypted) GoString() string
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-marshaljson"></a>

## *Encrypted.MarshalJSON

```go
func (w *Encrypted) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/wallet/encrypted.go)

<a id="encrypted-importchildseed"></a>

## *Encrypted.ImportChildSeed

```go
func (w *Encrypted) ImportChildSeed(ctx context.Context, operation string, seed []byte, authorize bool) (KeyRecord, error)
```

[Source](../../../sdk/go/wallet/encrypted_imports.go)

<a id="encrypted-importnativechild"></a>

## *Encrypted.ImportNativeChild

ImportNativeChild borrows the input only for this call and preserves its
encrypted recoverable seed before returning. It never takes caller ownership.

```go
// ImportNativeChild borrows the input only for this call and preserves its
// encrypted recoverable seed before returning. It never takes caller ownership.
func (w *Encrypted) ImportNativeChild(ctx context.Context, operation string, child *native.MasterSeed, authorize bool) (KeyRecord, error)
```

[Source](../../../sdk/go/wallet/encrypted_imports.go)

<a id="encrypted-changepassword"></a>

## *Encrypted.ChangePassword

```go
func (w *Encrypted) ChangePassword(ctx context.Context, oldPassword, newPassword []byte, authorize bool) error
```

[Source](../../../sdk/go/wallet/encrypted_imports.go)

<a id="defaultdustrate"></a>

## DefaultDustRate

DefaultDustRate is the pinned ordinary Core policy, not a consensus rule.

```go
// DefaultDustRate is the pinned ordinary Core policy, not a consensus rule.
func DefaultDustRate() amounts.FeeRate
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="dustthreshold"></a>

## DustThreshold

```go
func DustThreshold(address addresses.Address, rate amounts.FeeRate) (amounts.Amount, error)
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingoptions"></a>

## FundingOptions

FundingOptions requires an explicit destination for potential change and exact
fee limits. DustRate zero selects the pinned policy; fee remainder requires
separate consent. Sequences nil selects final (0xffffffff) input sequences.

```go
type FundingOptions struct {
	ChangeAddress     addresses.Address
	Limits            amounts.FeeLimits
	DustRate          amounts.FeeRate
	ChangePosition    *int
	Locktime          uint32
	AllowFeeRemainder bool
	Resources         transactions.TransactionResources
	Sequences         []uint32
}
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview"></a>

## FundingPreview

FundingPreview is immutable public evidence. It never authorizes signing.

```go
type FundingPreview struct {
	selection               SelectionPlan
	prepared                transactions.PreparedStandard
	recipients              []wire.Recipient
	change                  *wire.Recipient
	encodedFee, requiredFee amounts.Amount
	limits                  amounts.FeeLimits
	resources               transactions.TransactionResources
	remainder               bool
	dust                    amounts.FeeRate
}
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-selection"></a>

## FundingPreview.Selection

```go
func (p FundingPreview) Selection() SelectionPlan
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-prepared"></a>

## FundingPreview.Prepared

```go
func (p FundingPreview) Prepared() transactions.PreparedStandard
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-recipients"></a>

## FundingPreview.Recipients

```go
func (p FundingPreview) Recipients() []wire.Recipient
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-change"></a>

## FundingPreview.Change

```go
func (p FundingPreview) Change() *wire.Recipient
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-encodedfee"></a>

## FundingPreview.EncodedFee

```go
func (p FundingPreview) EncodedFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundingpreview-requiredfee"></a>

## FundingPreview.RequiredFee

```go
func (p FundingPreview) RequiredFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="fundstandard"></a>

## FundStandard

FundStandard preserves output ordering and independently computes the exact
fee for constructions with and without change. Sub-dust remainder is never
silently donated to fees. This function issues no address and reserves no input.

```go
// FundStandard preserves output ordering and independently computes the exact
// fee for constructions with and without change. Sub-dust remainder is never
// silently donated to fees. This function issues no address and reserves no input.
func FundStandard(profile network.Parameters, selection SelectionPlan, recipients []wire.Recipient, options FundingOptions) (FundingPreview, error)
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="verifysignedfees"></a>

## VerifySignedFees

VerifySignedFees verifies exact approved construction and resource accounting.
Cryptographic signature validation and chain eligibility are separate checks.

```go
// VerifySignedFees verifies exact approved construction and resource accounting.
// Cryptographic signature validation and chain eligibility are separate checks.
func VerifySignedFees(preview FundingPreview, raw []byte) (amounts.Amount, error)
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="feeplanner"></a>

## FeePlanner

FeePlanner borrows an independent encrypted wallet. Its previews verify that
change is a permanently owned derived branch-one address; no signing occurs.

```go
type FeePlanner struct {
	wallet   *Encrypted
	database *Database
}
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="newfeeplanner"></a>

## NewFeePlanner

```go
func NewFeePlanner(wallet *Encrypted) (*FeePlanner, error)
```

[Source](../../../sdk/go/wallet/fees.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="feeplanner-issuechange"></a>

## *FeePlanner.IssueChange

```go
func (p *FeePlanner) IssueChange(ctx context.Context, operation string, account uint32, authorize bool) (AddressRecord, error)
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="feeplanner-preview"></a>

## *FeePlanner.Preview

```go
func (p *FeePlanner) Preview(ctx context.Context, selection SelectionPlan, recipients []wire.Recipient, change AddressRecord, options FundingOptions) (FundingPreview, error)
```

[Source](../../../sdk/go/wallet/fees.go)

<a id="groupaddress"></a>

## GroupAddress

GroupAddress is immutable permanently owned address/distribution evidence.
An empty distribution operation means the prepared address has not been issued.

```go
type GroupAddress struct {
	walletID, genesis, groupID string
	position                   uint32
	nonce                      []byte
	record                     AddressRecord
	distribution               string
}
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-walletid"></a>

## GroupAddress.WalletID

```go
func (a GroupAddress) WalletID() string
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-genesishash"></a>

## GroupAddress.GenesisHash

```go
func (a GroupAddress) GenesisHash() string
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-groupid"></a>

## GroupAddress.GroupID

```go
func (a GroupAddress) GroupID() string
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-position"></a>

## GroupAddress.Position

```go
func (a GroupAddress) Position() uint32
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-nonce"></a>

## GroupAddress.Nonce

```go
func (a GroupAddress) Nonce() []byte
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-address"></a>

## GroupAddress.Address

```go
func (a GroupAddress) Address() string
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-script"></a>

## GroupAddress.Script

```go
func (a GroupAddress) Script() []byte
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-record"></a>

## GroupAddress.Record

```go
func (a GroupAddress) Record() AddressRecord
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddress-distributionoperation"></a>

## GroupAddress.DistributionOperation

```go
func (a GroupAddress) DistributionOperation() (string, bool)
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddressmanager"></a>

## GroupAddressManager

GroupAddressManager borrows its explicitly configured group controller. A
watch-only manager inherits no private wallet/seed owner. Zero is invalid.

```go
type GroupAddressManager struct{ groups *GroupManager }
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="newgroupaddressmanager"></a>

## NewGroupAddressManager

```go
func NewGroupAddressManager(groups *GroupManager) (*GroupAddressManager, error)
```

[Source](../../../sdk/go/wallet/group_addresses.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupaddressmanager-allocate"></a>

## *GroupAddressManager.Allocate

Allocate commits a permanent one-time distribution before returning the exact
native-verified owned address. Retirement never removes earlier distributions.
A later error retains the committed identity; it is never redistributed.

```go
// Allocate commits a permanent one-time distribution before returning the exact
// native-verified owned address. Retirement never removes earlier distributions.
// A later error retains the committed identity; it is never redistributed.
func (a *GroupAddressManager) Allocate(ctx context.Context, operation string, group WalletGroup, authorize bool) (GroupAddress, error)
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddressmanager-page"></a>

## *GroupAddressManager.Page

Page returns copied public ownership and original distribution evidence. It
verifies address/member consistency but does not grant financial authority.

```go
// Page returns copied public ownership and original distribution evidence. It
// verifies address/member consistency but does not grant financial authority.
func (a *GroupAddressManager) Page(ctx context.Context, group WalletGroup, after, limit int) ([]GroupAddress, error)
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupaddressmanager-receivecore"></a>

## *GroupAddressManager.ReceiveCore

```go
func (a *GroupAddressManager) ReceiveCore(ctx context.Context, operation string, options CoreReceiveOptions) (addresses.Address, error)
```

[Source](../../../sdk/go/wallet/group_addresses.go)

<a id="groupconsolidationpolicy"></a>

## GroupConsolidationPolicy

GroupConsolidationPolicy never authorizes spending. Zero selects two inputs,
one base unit minimum total/output and permanently owned destinations only.

```go
type GroupConsolidationPolicy struct {
	MinimumInputs                    int
	MinimumInputTotal, MinimumOutput amounts.Amount
	AllowExternalDestinations        bool
}
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="groupconsolidationpreview"></a>

## GroupConsolidationPreview

```go
type GroupConsolidationPreview struct {
	Funding          GroupFundingPreview
	Comparison       GroupCostComparison
	OwnedDestination bool
}
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="groupconsolidationpreview-financialauthorization"></a>

## GroupConsolidationPreview.FinancialAuthorization

```go
func (p GroupConsolidationPreview) FinancialAuthorization() bool
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="groupconsolidationpreview-reservationcreated"></a>

## GroupConsolidationPreview.ReservationCreated

```go
func (p GroupConsolidationPreview) ReservationCreated() bool
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="groupconsolidationplanner"></a>

## GroupConsolidationPlanner

```go
type GroupConsolidationPlanner struct {
	groups   *GroupManager
	provider BlockchainProvider
	selector *GroupCoinSelector
	policy   GroupConsolidationPolicy
}
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="newgroupconsolidationplanner"></a>

## NewGroupConsolidationPlanner

```go
func NewGroupConsolidationPlanner(groups *GroupManager, provider BlockchainProvider, policy GroupConsolidationPolicy, selection GroupSelectionPolicy, resources transactions.TransactionResources) (*GroupConsolidationPlanner, error)
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupconsolidationplanner-preview"></a>

## *GroupConsolidationPlanner.Preview

Preview quotes one exact output from a bounded candidate sample. It creates
no reservation, signature, broadcast, worker or automatic sweeping authority.
Manual inputs retain their exact order or fail; external destinations require
explicit configured policy and still need separate signer approval.

```go
// Preview quotes one exact output from a bounded candidate sample. It creates
// no reservation, signature, broadcast, worker or automatic sweeping authority.
// Manual inputs retain their exact order or fail; external destinations require
// explicit configured policy and still need separate signer approval.
func (p *GroupConsolidationPlanner) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, explicitInputs []id.Outpoint) (GroupConsolidationPreview, error)
```

[Source](../../../sdk/go/wallet/group_consolidation.go)

<a id="groupprepared"></a>

## GroupPrepared

GroupPrepared retains either a grouped/mixed construction or the Standard PQ
alternative selected by the same planner. Zero is invalid; no authority is
granted. Accessors return immutable values or independent copies.

```go
type GroupPrepared struct {
	grouped  mercaweave.Prepared
	standard transactions.PreparedStandard
}
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-valid"></a>

## GroupPrepared.Valid

```go
func (p GroupPrepared) Valid() bool
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-grouped"></a>

## GroupPrepared.Grouped

```go
func (p GroupPrepared) Grouped() (mercaweave.Prepared, bool)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-standard"></a>

## GroupPrepared.Standard

```go
func (p GroupPrepared) Standard() (transactions.PreparedStandard, bool)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-network"></a>

## GroupPrepared.Network

```go
func (p GroupPrepared) Network() network.Parameters
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-transaction"></a>

## GroupPrepared.Transaction

```go
func (p GroupPrepared) Transaction() wire.Transaction
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-estimatedsignedmetrics"></a>

## GroupPrepared.EstimatedSignedMetrics

```go
func (p GroupPrepared) EstimatedSignedMetrics() amounts.FeeSize
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-verificationcost"></a>

## GroupPrepared.VerificationCost

```go
func (p GroupPrepared) VerificationCost() int64
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-changeindex"></a>

## GroupPrepared.ChangeIndex

```go
func (p GroupPrepared) ChangeIndex() *int
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupprepared-recipientindexes"></a>

## GroupPrepared.RecipientIndexes

```go
func (p GroupPrepared) RecipientIndexes() []int
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview"></a>

## GroupFundingPreview

GroupFundingPreview is exact immutable construction evidence, not permission
to sign or submit. The selected resources and original input order are bound.

```go
type GroupFundingPreview struct {
	selection               GroupSelectionPlan
	prepared                GroupPrepared
	recipients              []wire.Recipient
	change                  *wire.Recipient
	encodedFee, requiredFee amounts.Amount
	limits                  amounts.FeeLimits
	resources               transactions.TransactionResources
	remainder               bool
	dust                    amounts.FeeRate
	spent                   []wire.SpentOutput
}
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-selection"></a>

## GroupFundingPreview.Selection

```go
func (p GroupFundingPreview) Selection() GroupSelectionPlan
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-prepared"></a>

## GroupFundingPreview.Prepared

```go
func (p GroupFundingPreview) Prepared() GroupPrepared
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-recipients"></a>

## GroupFundingPreview.Recipients

```go
func (p GroupFundingPreview) Recipients() []wire.Recipient
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-change"></a>

## GroupFundingPreview.Change

```go
func (p GroupFundingPreview) Change() *wire.Recipient
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-encodedfee"></a>

## GroupFundingPreview.EncodedFee

```go
func (p GroupFundingPreview) EncodedFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-requiredfee"></a>

## GroupFundingPreview.RequiredFee

```go
func (p GroupFundingPreview) RequiredFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfundingpreview-previousoutputs"></a>

## GroupFundingPreview.PreviousOutputs

```go
func (p GroupFundingPreview) PreviousOutputs() []wire.SpentOutput
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="fundgrouped"></a>

## FundGrouped

FundGrouped shares exact dust, change and explicit remainder policy with the
Standard PQ planner. Native work here validates public commitments only.

```go
// FundGrouped shares exact dust, change and explicit remainder policy with the
// Standard PQ planner. Native work here validates public commitments only.
func FundGrouped(ctx context.Context, library *native.Library, profile network.Parameters, selection GroupSelectionPlan, recipients []wire.Recipient, spent []wire.SpentOutput, options FundingOptions) (GroupFundingPreview, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="verifygroupedfees"></a>

## VerifyGroupedFees

VerifyGroupedFees verifies exact approved financial/layout equality. Signature
verification and authoritative chain eligibility remain separate checks.

```go
// VerifyGroupedFees verifies exact approved financial/layout equality. Signature
// verification and authoritative chain eligibility remain separate checks.
func VerifyGroupedFees(preview GroupFundingPreview, raw []byte) (amounts.Amount, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="feestrategyquote"></a>

## FeeStrategyQuote

FeeStrategyQuote explicitly labels estimated/measured container evidence.
Neither measurement nor a quote establishes signature validity or acceptance.

```go
type FeeStrategyQuote struct {
	Metrics                    amounts.FeeSize
	AuthorizationBytes         int64
	GroupCount, SignatureCount int
	RequiredFee                amounts.Amount
	Evidence                   string
}
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupcostcomparison"></a>

## GroupCostComparison

```go
type GroupCostComparison struct{ Standard, Grouped FeeStrategyQuote }
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupcostcomparison-savedbytes"></a>

## GroupCostComparison.SavedBytes

```go
func (c GroupCostComparison) SavedBytes() int64
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupcostcomparison-savedfeeunits"></a>

## GroupCostComparison.SavedFeeUnits

```go
func (c GroupCostComparison) SavedFeeUnits() int64
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupcostcomparison-bytesavingspercent"></a>

## GroupCostComparison.ByteSavingsPercent

ByteSavingsPercent returns a new caller-owned exact rational percentage.
Negative results are valid; a zero counterfactual size is invalid.

```go
// ByteSavingsPercent returns a new caller-owned exact rational percentage.
// Negative results are valid; a zero counterfactual size is invalid.
func (c GroupCostComparison) ByteSavingsPercent() (*big.Rat, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupcostcomparison-feesavingspercent"></a>

## GroupCostComparison.FeeSavingsPercent

FeeSavingsPercent returns an independent exact rational; false means the
counterfactual required fee is zero and no percentage denominator exists.

```go
// FeeSavingsPercent returns an independent exact rational; false means the
// counterfactual required fee is zero and no percentage denominator exists.
func (c GroupCostComparison) FeeSavingsPercent() (*big.Rat, bool)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="comparegroupcosts"></a>

## CompareGroupCosts

CompareGroupCosts compares the same qualified container with a counterfactual
Standard PQ layout. Savings can be negative; observedRaw nil selects estimates.

```go
// CompareGroupCosts compares the same qualified container with a counterfactual
// Standard PQ layout. Savings can be negative; observedRaw nil selects estimates.
func CompareGroupCosts(prepared GroupPrepared, rate amounts.FeeRate, observedRaw []byte, resources transactions.TransactionResources) (GroupCostComparison, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfeeplanner"></a>

## GroupFeePlanner

GroupFeePlanner borrows an explicitly configured group controller, including
its public-only watch configuration. Previews retain no new private owner.

```go
type GroupFeePlanner struct{ groups *GroupManager }
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="newgroupfeeplanner"></a>

## NewGroupFeePlanner

```go
func NewGroupFeePlanner(groups *GroupManager) (*GroupFeePlanner, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupfeeplanner-issuechange"></a>

## *GroupFeePlanner.IssueChange

```go
func (p *GroupFeePlanner) IssueChange(ctx context.Context, operation string, group WalletGroup, authorize bool) (GroupAddress, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupfeeplanner-preview"></a>

## *GroupFeePlanner.Preview

```go
func (p *GroupFeePlanner) Preview(ctx context.Context, selection GroupSelectionPlan, recipients []wire.Recipient, spent []wire.SpentOutput, change GroupAddress, options FundingOptions) (GroupFundingPreview, error)
```

[Source](../../../sdk/go/wallet/group_fees.go)

<a id="groupimportoptions"></a>

## GroupImportOptions

```go
type GroupImportOptions struct {
	Certificate *mercaweave.MonitoringCertificate
	Authorize   bool
}
```

[Source](../../../sdk/go/wallet/group_import.go)

<a id="groupmanager-importrecords"></a>

## *GroupManager.ImportRecords

ImportRecords authenticates exact portable evidence, preserves every existing
owned address, records original proof bytes and resumes bounded group work.
Even valid native MACs/certificates establish no fresh issuance/financial state:
a separate MercaWeave recovery hold is installed before new ownership appears.

```go
// ImportRecords authenticates exact portable evidence, preserves every existing
// owned address, records original proof bytes and resumes bounded group work.
// Even valid native MACs/certificates establish no fresh issuance/financial state:
// a separate MercaWeave recovery hold is installed before new ownership appears.
func (g *GroupManager) ImportRecords(ctx context.Context, operation string, data []byte, options GroupImportOptions) ([]WalletGroup, error)
```

[Source](../../../sdk/go/wallet/group_import.go)

<a id="groupmanager-restoregroups"></a>

## *GroupManager.RestoreGroups

```go
func (g *GroupManager) RestoreGroups(ctx context.Context, operation string, data []byte, options GroupImportOptions) ([]WalletGroup, error)
```

[Source](../../../sdk/go/wallet/group_import.go)

<a id="groupbalancepolicy"></a>

## GroupBalancePolicy

GroupBalancePolicy bounds one resumable report call, not historical records.
Zero selects 128 records/member transitions per call.

```go
type GroupBalancePolicy struct{ RecordsPerStep int }
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="groupbalancesnapshot"></a>

## GroupBalanceSnapshot

GroupBalanceSnapshot exposes exact immutable aggregates. Available nil means
financial completeness is held, even if enumeration has finished.

```go
type GroupBalanceSnapshot struct {
	Scope                                                           string
	Confirmed, Unconfirmed, Immature, Unknown, Conflicted, Reserved amounts.Aggregate
	Available                                                       *amounts.Aggregate
	Height                                                          int64
	BlockHash                                                       *id.BlockHash
	LedgerRevision                                                  int64
	CompleteAtAnchor                                                bool
	State                                                           string
	Processed                                                       int
}
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="groupmonitor"></a>

## GroupMonitor

GroupMonitor retains a database and public provider only, even when created
from a private group controller. It has no encrypted wallet, seed or secret
owner. It starts no worker; zero is invalid and all resources are borrowed.

```go
type GroupMonitor struct {
	database *Database
	sync     *Synchronizer
	policy   GroupBalancePolicy
}
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="newgroupmonitor"></a>

## NewGroupMonitor

```go
func NewGroupMonitor(groups *GroupManager, provider BlockchainProvider, policy GroupBalancePolicy, syncPolicy SyncPolicy) (*GroupMonitor, error)
```

[Source](../../../sdk/go/wallet/group_monitor.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupmonitor-step"></a>

## *GroupMonitor.Step

```go
func (m *GroupMonitor) Step(ctx context.Context) (SyncProgress, error)
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="groupmonitor-walletbalances"></a>

## *GroupMonitor.WalletBalances

```go
func (m *GroupMonitor) WalletBalances(ctx context.Context) (BalanceSnapshot, error)
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="groupmonitor-balances"></a>

## *GroupMonitor.Balances

Balances advances one durable report for all MercaWeave ownership (group nil),
one group, or an address in that group. Restart explicitly replaces a stale
report. Standard PQ balances are separate from the all-MercaWeave report.

```go
// Balances advances one durable report for all MercaWeave ownership (group nil),
// one group, or an address in that group. Restart explicitly replaces a stale
// report. Standard PQ balances are separate from the all-MercaWeave report.
func (m *GroupMonitor) Balances(ctx context.Context, group *WalletGroup, address *GroupAddress, restart bool) (GroupBalanceSnapshot, error)
```

[Source](../../../sdk/go/wallet/group_monitor.go)

<a id="grouppsbtcontroller"></a>

## GroupPSBTController

GroupPSBTController applies grouped authorization to the shared durable offline
approval/reservation lifecycle. Watch-only groups retain no private wallet.
No provider, subprocess, worker or submission is created. All owners are borrowed.

```go
type GroupPSBTController struct {
	groups *GroupManager
	base   *PSBTController
	height int64
}
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="newgrouppsbtcontroller"></a>

## NewGroupPSBTController

```go
func NewGroupPSBTController(groups *GroupManager, candidateHeight int64) (*GroupPSBTController, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="grouppsbtcontroller-approve"></a>

## *GroupPSBTController.Approve

```go
func (p *GroupPSBTController) Approve(ctx context.Context, operation string, c psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions, authorize bool) (PSBTApproval, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouppsbtcontroller-export"></a>

## *GroupPSBTController.Export

```go
func (p *GroupPSBTController) Export(ctx context.Context, ticket PSBTApproval, authorize bool) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouppsbtcontroller-result"></a>

## *GroupPSBTController.Result

```go
func (p *GroupPSBTController) Result(ctx context.Context, ticket PSBTApproval) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouppsbtcontroller-cancelunsigned"></a>

## *GroupPSBTController.CancelUnsigned

```go
func (p *GroupPSBTController) CancelUnsigned(ctx context.Context, ticket PSBTApproval, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouppsbtcontroller-accept"></a>

## *GroupPSBTController.Accept

```go
func (p *GroupPSBTController) Accept(ctx context.Context, ticket PSBTApproval, result psbt.Container, authorize bool) ([]byte, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouppsbtcontroller-sign"></a>

## *GroupPSBTController.Sign

```go
func (p *GroupPSBTController) Sign(ctx context.Context, ticket PSBTApproval, authorize, allowPartial bool) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/group_psbt.go)

<a id="grouprecoverypolicy"></a>

## GroupRecoveryPolicy

```go
type GroupRecoveryPolicy struct{ GroupsPerStep int }
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecoveryoptions"></a>

## GroupRecoveryOptions

```go
type GroupRecoveryOptions struct {
	Provider   BlockchainProvider
	Journal    *transactions.Journal
	SyncPolicy SyncPolicy
	Policy     GroupRecoveryPolicy
}
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery"></a>

## GroupRecovery

GroupRecovery adds complete authenticated custody, original distribution,
retirement and namespace evidence to shared historical/financial recovery.
All resources are borrowed; zero is invalid and no worker or spending begins.

```go
type GroupRecovery struct {
	*Recovery
	groups        *GroupManager
	policy        GroupRecoveryPolicy
	gate, pending chan struct{}
}
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="newgrouprecovery"></a>

## NewGroupRecovery

```go
func NewGroupRecovery(groups *GroupManager, options GroupRecoveryOptions) (*GroupRecovery, error)
```

[Source](../../../sdk/go/wallet/group_recovery.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupattestationformat"></a>

## GroupAttestationFormat

GroupAttestationFormat explicitly identifies the existing reference digest
grammar. Python/Go encode retirement as integer0/1; accepted TypeScript uses
a JSON boolean. These are local recovery attestations, not Core commitments.

```go
type GroupAttestationFormat string
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupattestationpythonv1"></a>

## GroupAttestationPythonV1

```go
const GroupAttestationPythonV1 GroupAttestationFormat = "python-v1"
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupattestationtypescriptv1"></a>

## GroupAttestationTypeScriptV1

```go
const GroupAttestationTypeScriptV1 GroupAttestationFormat = "typescript-v1"
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupissuancedigest"></a>

## GroupIssuanceDigest

GroupIssuanceDigest describes the current bounded source snapshot. It does not
attest its own freshness; recovery requires an independently current ledger.

```go
// GroupIssuanceDigest describes the current bounded source snapshot. It does not
// attest its own freshness; recovery requires an independently current ledger.
func GroupIssuanceDigest(ctx context.Context, groups *GroupManager, group WalletGroup) (string, error)
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupissuancedigestforformat"></a>

## GroupIssuanceDigestForFormat

GroupIssuanceDigestForFormat serializes one explicitly selected accepted
reference grammar. No source is guessed and no attestation is automatically
trusted. Applications must independently establish freshness/completeness.

```go
// GroupIssuanceDigestForFormat serializes one explicitly selected accepted
// reference grammar. No source is guessed and no attestation is automatically
// trusted. Applications must independently establish freshness/completeness.
func GroupIssuanceDigestForFormat(ctx context.Context, groups *GroupManager, group WalletGroup, format GroupAttestationFormat) (string, error)
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-issuancedigest"></a>

## *GroupRecovery.IssuanceDigest

```go
func (r *GroupRecovery) IssuanceDigest(ctx context.Context, group WalletGroup) (string, error)
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupdistributionrecord"></a>

## GroupDistributionRecord

```go
type GroupDistributionRecord struct {
	Group     WalletGroup
	Operation string
	Position  uint32
}
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-restoredistribution"></a>

## *GroupRecovery.RestoreDistribution

RestoreDistribution reinstates exact independently known original operation
identities before group attestations start. Portable records omit these mappings.

```go
// RestoreDistribution reinstates exact independently known original operation
// identities before group attestations start. Portable records omit these mappings.
func (r *GroupRecovery) RestoreDistribution(ctx context.Context, records []GroupDistributionRecord, evidence string, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-restoreretirement"></a>

## *GroupRecovery.RestoreRetirement

```go
func (r *GroupRecovery) RestoreRetirement(ctx context.Context, operation string, group WalletGroup, evidence string, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-attestgroup"></a>

## *GroupRecovery.AttestGroup

```go
func (r *GroupRecovery) AttestGroup(ctx context.Context, group WalletGroup, expectedDigest, evidence string, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-attestgroupforformat"></a>

## *GroupRecovery.AttestGroupForFormat

AttestGroupForFormat verifies the exact independently supplied reference
digest against the same current complete bounded group snapshot. Original
source format/digest/evidence are retained atomically; internal verification
continues using the unchanged Python/Go canonical digest. No group or history
requirement is relaxed, and unknown formats fail closed.

```go
// AttestGroupForFormat verifies the exact independently supplied reference
// digest against the same current complete bounded group snapshot. Original
// source format/digest/evidence are retained atomically; internal verification
// continues using the unchanged Python/Go canonical digest. No group or history
// requirement is relaxed, and unknown formats fail closed.
func (r *GroupRecovery) AttestGroupForFormat(ctx context.Context, group WalletGroup, expectedDigest string, format GroupAttestationFormat, evidence string, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="groupnamespacerange"></a>

## GroupNamespaceRange

```go
type GroupNamespaceRange struct {
	Account, Purpose uint32
	NextGroup        uint64
}
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-attestnamespaces"></a>

## *GroupRecovery.AttestNamespaces

```go
func (r *GroupRecovery) AttestNamespaces(ctx context.Context, ranges []GroupNamespaceRange, expectedCount int64, evidence string, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_recovery.go)

<a id="grouprecovery-step"></a>

## *GroupRecovery.Step

```go
func (r *GroupRecovery) Step(ctx context.Context) (RecoveryProgress, error)
```

[Source](../../../sdk/go/wallet/group_recovery_step.go)

<a id="grouprecovery-authorizeofflinecustody"></a>

## *GroupRecovery.AuthorizeOfflineCustody

```go
func (r *GroupRecovery) AuthorizeOfflineCustody(ctx context.Context, evidence string, authorize bool) (RecoveryProgress, error)
```

[Source](../../../sdk/go/wallet/group_recovery_step.go)

<a id="groupselectionpolicy"></a>

## GroupSelectionPolicy

GroupSelectionPolicy controls bounded deterministic heuristics, not global
fee optimization. Zero selects automatic, 4096 candidates, 128 inputs, pages
of 128, one confirmation (101 for coinbase), and 16 strategy trials.

```go
type GroupSelectionPolicy struct {
	Strategy                                                                                string
	MaximumCandidates, MaximumInputs, PageSize, MinimumConfirmations, MaximumStrategyTrials int
	SelectedGroups                                                                          []string
}
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupinput"></a>

## GroupInput

GroupInput is immutable verified public authorization metadata for one output.
Zero is invalid. Values are obtained through a qualified selection plan.

```go
type GroupInput struct {
	sequence      int64
	group         string
	public, nonce []byte
}
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupinput-outputsequence"></a>

## GroupInput.OutputSequence

```go
func (v GroupInput) OutputSequence() int64
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupinput-groupid"></a>

## GroupInput.GroupID

```go
func (v GroupInput) GroupID() string
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupinput-publickey"></a>

## GroupInput.PublicKey

```go
func (v GroupInput) PublicKey() []byte
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupinput-nonce"></a>

## GroupInput.Nonce

```go
func (v GroupInput) Nonce() []byte
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan"></a>

## GroupSelectionPlan

GroupSelectionPlan is an immutable estimate and grants no spending authority.
Embedded Standard PQ observations retain their original input ordering.

```go
type GroupSelectionPlan struct {
	SelectionPlan
	groups    []GroupInput
	resources transactions.TransactionResources
	limited   bool
}
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan-groupinputs"></a>

## GroupSelectionPlan.GroupInputs

```go
func (p GroupSelectionPlan) GroupInputs() []GroupInput
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan-candidatelimitreached"></a>

## GroupSelectionPlan.CandidateLimitReached

```go
func (p GroupSelectionPlan) CandidateLimitReached() bool
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan-resources"></a>

## GroupSelectionPlan.Resources

```go
func (p GroupSelectionPlan) Resources() transactions.TransactionResources
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan-metrics"></a>

## GroupSelectionPlan.Metrics

```go
func (p GroupSelectionPlan) Metrics() (amounts.FeeSize, error)
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupselectionplan-approval"></a>

## GroupSelectionPlan.Approval

```go
func (p GroupSelectionPlan) Approval() map[string]any
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupcoinselector"></a>

## GroupCoinSelector

GroupCoinSelector borrows explicit group custody and a public provider. Its
bounded read-only previews start no worker; only Reserve claims inputs.
Watch-only previews never acquire an independent private owner.

```go
type GroupCoinSelector struct {
	groups    *GroupManager
	source    *CoinSelector
	policy    GroupSelectionPolicy
	resources transactions.TransactionResources
}
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="newgroupcoinselector"></a>

## NewGroupCoinSelector

```go
func NewGroupCoinSelector(groups *GroupManager, provider BlockchainProvider, policy GroupSelectionPolicy, resources transactions.TransactionResources) (*GroupCoinSelector, error)
```

[Source](../../../sdk/go/wallet/group_selection.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupcoinselector-plan"></a>

## *GroupCoinSelector.Plan

```go
func (s *GroupCoinSelector) Plan(ctx context.Context, request SelectionRequest) (GroupSelectionPlan, error)
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupcoinselector-reserve"></a>

## *GroupCoinSelector.Reserve

Reserve revalidates public authorization metadata, exact fees, current chain
and native private ownership before the shared durable one-time claim.

```go
// Reserve revalidates public authorization metadata, exact fees, current chain
// and native private ownership before the shared durable one-time claim.
func (s *GroupCoinSelector) Reserve(ctx context.Context, operation string, plan GroupSelectionPlan, intent map[string]any, authorize bool) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupcoinselector-reservation"></a>

## *GroupCoinSelector.Reservation

```go
func (s *GroupCoinSelector) Reservation(ctx context.Context, operation, claim string) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupcoinselector-cancelunsigned"></a>

## *GroupCoinSelector.CancelUnsigned

```go
func (s *GroupCoinSelector) CancelUnsigned(ctx context.Context, reservation InputReservation, authorize bool) error
```

[Source](../../../sdk/go/wallet/group_selection.go)

<a id="groupsigner"></a>

## GroupSigner

GroupSigner borrows explicit independent custody and a public provider.
Approval, signing and submission are distinct operations. Each completed
signature is durably retained before another private operation is dispatched.
Zero is invalid; resource Close belongs to the configured owners.

```go
type GroupSigner struct {
	groups   *GroupManager
	base     *StandardSigner
	selector *GroupCoinSelector
}
```

[Source](../../../sdk/go/wallet/group_signing.go)

<a id="newgroupsigner"></a>

## NewGroupSigner

```go
func NewGroupSigner(groups *GroupManager, provider BlockchainProvider, policy GroupSelectionPolicy, resources transactions.TransactionResources, dust amounts.FeeRate) (*GroupSigner, error)
```

[Source](../../../sdk/go/wallet/group_signing.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupsigner-approve"></a>

## *GroupSigner.Approve

Approve verifies owned change and retains immutable intent before claiming
inputs. It performs no transaction signing and grants no broadcast permission.

```go
// Approve verifies owned change and retains immutable intent before claiming
// inputs. It performs no transaction signing and grants no broadcast permission.
func (s *GroupSigner) Approve(ctx context.Context, operation string, preview GroupFundingPreview, authorize bool) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/group_signing.go)

<a id="groupsigner-sign"></a>

## *GroupSigner.Sign

Sign is a one-time financial operation. A later lock or cancellation cannot
revoke completed native evidence; partial/original bytes remain durably held.

```go
// Sign is a one-time financial operation. A later lock or cancellation cannot
// revoke completed native evidence; partial/original bytes remain durably held.
func (s *GroupSigner) Sign(ctx context.Context, operation, claim string, authorize bool) (SignedPayment, error)
```

[Source](../../../sdk/go/wallet/group_signing.go)

<a id="groupsigner-evidence"></a>

## *GroupSigner.Evidence

```go
func (s *GroupSigner) Evidence(ctx context.Context, operation, claim string) (SignedPayment, error)
```

[Source](../../../sdk/go/wallet/group_signing.go)

<a id="storedgroup"></a>

## StoredGroup

StoredGroup contains copied permanent public group evidence. It is not private
authority, distribution completeness, retirement freshness or financial readiness.

```go
type StoredGroup struct {
	Sequence                            int64
	RecordID, Operation                 string
	Account, Purpose, GroupIndex        uint32
	PublicKey                           []byte
	Origin, VaultRecordID, State, Label string
	Retired                             bool
	Version                             int64
}
```

[Source](../../../sdk/go/wallet/group_store.go)

<a id="grouppageoptions"></a>

## GroupPageOptions

```go
type GroupPageOptions struct {
	After            int64
	Limit            int
	Account, Purpose *uint32
	ActiveOnly       bool
}
```

[Source](../../../sdk/go/wallet/group_store.go)

<a id="grouppolicy"></a>

## GroupPolicy

GroupPolicy bounds one authenticated portable import. Zero selects64groups
and4096records; these are operation budgets, never lifetime ownership ceilings.

```go
type GroupPolicy struct{ MaximumImportGroups, MaximumImportRecords int }
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="walletgroup"></a>

## WalletGroup

WalletGroup is an immutable wallet/network-bound reference. Its copied record
is public evidence, not private or financial authority. Zero is invalid.

```go
type WalletGroup struct {
	walletID, genesis string
	record            StoredGroup
}
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="walletgroup-walletid"></a>

## WalletGroup.WalletID

```go
func (g WalletGroup) WalletID() string
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="walletgroup-genesishash"></a>

## WalletGroup.GenesisHash

```go
func (g WalletGroup) GenesisHash() string
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="walletgroup-recordid"></a>

## WalletGroup.RecordID

```go
func (g WalletGroup) RecordID() string
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="walletgroup-record"></a>

## WalletGroup.Record

```go
func (g WalletGroup) Record() StoredGroup
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanageroptions"></a>

## GroupManagerOptions

```go
type GroupManagerOptions struct {
	Wallet *Encrypted
	Native *native.Library
	Core   *CoreClient
	Policy GroupPolicy
}
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager"></a>

## GroupManager

GroupManager borrows public storage and explicitly configured custody/native
or Core owners. Watch-only construction retains no private wallet. It starts
no worker; zero is invalid. Close the supplied owners after their callers stop.

```go
type GroupManager struct {
	database *Database
	wallet   *Encrypted
	library  *native.Library
	core     *CoreClient
	store    *groupStore
	policy   GroupPolicy
}
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="newgroupmanager"></a>

## NewGroupManager

```go
func NewGroupManager(database *Database, options GroupManagerOptions) (*GroupManager, error)
```

[Source](../../../sdk/go/wallet/groups.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="groupmanager-capabilities"></a>

## *GroupManager.Capabilities

Capabilities returns the accepted public capability identifiers and a current
durable group-recovery observation. Private capability does not imply unlocked
custody or financial readiness; each execution boundary rechecks authority.

```go
// Capabilities returns the accepted public capability identifiers and a current
// durable group-recovery observation. Private capability does not imply unlocked
// custody or financial readiness; each execution boundary rechecks authority.
func (g *GroupManager) Capabilities(ctx context.Context) (map[string]bool, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupcreateoptions"></a>

## GroupCreateOptions

```go
type GroupCreateOptions struct {
	Account, Purpose uint32
	Label            string
	Authorize        bool
}
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-create"></a>

## *GroupManager.Create

Create permanently reserves a namespace group and prepares all64owned addresses
before returning. Identical operations resume their original reservation. It
never signs a transaction, submits it or establishes financial readiness.

```go
// Create permanently reserves a namespace group and prepares all64owned addresses
// before returning. Identical operations resume their original reservation. It
// never signs a transaction, submits it or establishes financial readiness.
func (g *GroupManager) Create(ctx context.Context, operation string, options GroupCreateOptions) (WalletGroup, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-inspect"></a>

## *GroupManager.Inspect

```go
func (g *GroupManager) Inspect(ctx context.Context, group WalletGroup) (WalletGroup, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-page"></a>

## *GroupManager.Page

```go
func (g *GroupManager) Page(ctx context.Context, options GroupPageOptions) ([]WalletGroup, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-label"></a>

## *GroupManager.Label

```go
func (g *GroupManager) Label(ctx context.Context, operation string, group WalletGroup, label string, authorize bool) (WalletGroup, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-retire"></a>

## *GroupManager.Retire

```go
func (g *GroupManager) Retire(ctx context.Context, operation string, group WalletGroup, authorize bool) (WalletGroup, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-receivecore"></a>

## *GroupManager.ReceiveCore

ReceiveCore delegates explicitly authorized issuance to the already qualified
selected Core wallet. Its permanent local node/wallet binding cannot be moved.

```go
// ReceiveCore delegates explicitly authorized issuance to the already qualified
// selected Core wallet. Its permanent local node/wallet binding cannot be moved.
func (g *GroupManager) ReceiveCore(ctx context.Context, operation string, options CoreReceiveOptions) (addresses.Address, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-publicrecords"></a>

## *GroupManager.PublicRecords

PublicRecords uses the accepted bounded4097-row sample and sentinel. Only that
bounded sample is sorted by reservation/member order; no historical sort or
silent truncation is introduced. Concurrent completion order cannot reorder it.

```go
// PublicRecords uses the accepted bounded4097-row sample and sentinel. Only that
// bounded sample is sorted by reservation/member order; no historical sort or
// silent truncation is introduced. Concurrent completion order cannot reorder it.
func (g *GroupManager) PublicRecords(ctx context.Context, authorize bool) (mercaweave.Records, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-trustmonitoringsigner"></a>

## *GroupManager.TrustMonitoringSigner

TrustMonitoringSigner is explicit independent watch-only trust configuration.
Replacement requires the exact old commitment and an immutable operation proof.

```go
// TrustMonitoringSigner is explicit independent watch-only trust configuration.
// Replacement requires the exact old commitment and an immutable operation proof.
func (g *GroupManager) TrustMonitoringSigner(ctx context.Context, operation string, commitment []byte, evidence string, previous []byte, authorize bool) error
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="monitoringsignerlocator"></a>

## MonitoringSignerLocator

```go
type MonitoringSignerLocator struct{ Account, Branch, Index uint32 }
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="groupmanager-monitoringcertificate"></a>

## *GroupManager.MonitoringCertificate

MonitoringCertificate authenticates exact native-MAC-checked records with the
permanent Standard PQ locator. It does not establish freshness or readiness.

```go
// MonitoringCertificate authenticates exact native-MAC-checked records with the
// permanent Standard PQ locator. It does not establish freshness or readiness.
func (g *GroupManager) MonitoringCertificate(ctx context.Context, records mercaweave.Records, authorize bool) (mercaweave.MonitoringCertificate, MonitoringSignerLocator, error)
```

[Source](../../../sdk/go/wallet/groups.go)

<a id="kind"></a>

## Kind

```go
type Kind string
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="private"></a>

## Private

```go
const Private Kind = "PRIVATE"
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="watchonly"></a>

## WatchOnly

```go
const WatchOnly Kind = "WATCH_ONLY"
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="offlinesigner"></a>

## OfflineSigner

```go
const OfflineSigner Kind = "OFFLINE_SIGNER"
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="rpcbacked"></a>

## RPCBacked

```go
const RPCBacked Kind = "RPC_BACKED"
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity"></a>

## Identity

Identity is immutable public wallet identity. Zero is invalid. It proves
neither possession of a private root, backup completeness nor financial readiness.

```go
type Identity struct {
	id      string
	kind    Kind
	network network.Parameters
	root    string
}
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="newidentity"></a>

## NewIdentity

NewIdentity requires a canonical UUIDv4, explicit network and custody kind.
Private/offline identities require a 32-byte root commitment in lowercase hex;
watch-only/RPC-backed identities require an empty root commitment.

```go
// NewIdentity requires a canonical UUIDv4, explicit network and custody kind.
// Private/offline identities require a 32-byte root commitment in lowercase hex;
// watch-only/RPC-backed identities require an empty root commitment.
func NewIdentity(id string, kind Kind, profile network.Parameters, rootCommitment string) (Identity, error)
```

[Source](../../../sdk/go/wallet/identity.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="identity-valid"></a>

## Identity.Valid

```go
func (i Identity) Valid() bool
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-walletid"></a>

## Identity.WalletID

```go
func (i Identity) WalletID() string
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-kind"></a>

## Identity.Kind

```go
func (i Identity) Kind() Kind
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-network"></a>

## Identity.Network

```go
func (i Identity) Network() network.Parameters
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-rootcommitment"></a>

## Identity.RootCommitment

```go
func (i Identity) RootCommitment() string
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-equal"></a>

## Identity.Equal

```go
func (i Identity) Equal(other Identity) bool
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-record"></a>

## Identity.Record

```go
func (i Identity) Record() (map[string]any, error)
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-encode"></a>

## Identity.Encode

```go
func (i Identity) Encode() (string, error)
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="identity-marshaljson"></a>

## Identity.MarshalJSON

```go
func (i Identity) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="decodeidentity"></a>

## DecodeIdentity

DecodeIdentity accepts exactly the canonical shared public identity encoding.

```go
// DecodeIdentity accepts exactly the canonical shared public identity encoding.
func DecodeIdentity(text string) (Identity, error)
```

[Source](../../../sdk/go/wallet/identity.go)

<a id="keymanager"></a>

## KeyManager

KeyManager borrows a session and its exact public database context. It owns no
independent private handles. Zero is invalid; Close belongs to those owners.

```go
type KeyManager struct {
	session  *Session
	database *Database
}
```

[Source](../../../sdk/go/wallet/key_manager.go)

<a id="newkeymanager"></a>

## NewKeyManager

```go
func NewKeyManager(session *Session, database *Database) (*KeyManager, error)
```

[Source](../../../sdk/go/wallet/key_manager.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="deriveoptions"></a>

## DeriveOptions

```go
type DeriveOptions struct{ Account, Branch uint32 }
```

[Source](../../../sdk/go/wallet/key_manager.go)

<a id="keymanager-derive"></a>

## *KeyManager.Derive

```go
func (k *KeyManager) Derive(ctx context.Context, operation string, options DeriveOptions) (KeyRecord, error)
```

[Source](../../../sdk/go/wallet/key_manager.go)

<a id="keymanager-importchildseed"></a>

## *KeyManager.ImportChildSeed

ImportChildSeed is an explicitly authorized RAM-only import. Encrypted vaults
require Encrypted.ImportChildSeed so successful imports remain recoverable.

```go
// ImportChildSeed is an explicitly authorized RAM-only import. Encrypted vaults
// require Encrypted.ImportChildSeed so successful imports remain recoverable.
func (k *KeyManager) ImportChildSeed(ctx context.Context, operation string, seed []byte, profile network.Parameters, authorize bool) (KeyRecord, error)
```

[Source](../../../sdk/go/wallet/key_manager.go)

<a id="keymanager-page"></a>

## *KeyManager.Page

```go
func (k *KeyManager) Page(ctx context.Context, after int64, limit int) ([]KeyRecord, error)
```

[Source](../../../sdk/go/wallet/key_manager.go)

<a id="addressmanager-merchantdatabase"></a>

## *AddressManager.MerchantDatabase

MerchantDatabase exposes only borrowed public storage to sealed SDK merchant
controllers. It never exports the custody owner or a key handle.

```go
// MerchantDatabase exposes only borrowed public storage to sealed SDK merchant
// controllers. It never exports the custody owner or a key handle.
func (a *AddressManager) MerchantDatabase(p merchantaccess.Permit) (*Database, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="groupaddressmanager-merchantdatabase"></a>

## *GroupAddressManager.MerchantDatabase

```go
func (a *GroupAddressManager) MerchantDatabase(p merchantaccess.Permit) (*Database, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="groupaddressmanager-merchantgroup"></a>

## *GroupAddressManager.MerchantGroup

```go
func (a *GroupAddressManager) MerchantGroup(ctx context.Context, p merchantaccess.Permit, g WalletGroup) (WalletGroup, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="database-merchantbackend"></a>

## *Database.MerchantBackend

MerchantBackend shares the existing transaction lifetime and read/write
controls; no independent connection, schema or native custody is created.

```go
// MerchantBackend shares the existing transaction lifetime and read/write
// controls; no independent connection, schema or native custody is created.
func (d *Database) MerchantBackend(p merchantaccess.Permit) (*merchantaccess.Backend, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="database-merchantissuanceready"></a>

## *Database.MerchantIssuanceReady

```go
func (d *Database) MerchantIssuanceReady(ctx context.Context, p merchantaccess.Permit) error
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="synchronizer-merchantsource"></a>

## *Synchronizer.MerchantSource

MerchantSource provides only public storage, read-only provider and audit
state. A Synchronizer retains no private wallet or native signing authority.

```go
// MerchantSource provides only public storage, read-only provider and audit
// state. A Synchronizer retains no private wallet or native signing authority.
func (s *Synchronizer) MerchantSource(p merchantaccess.Permit) (*Database, BlockchainProvider, *StateStore, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="groupconsolidationplanner-merchantpublicplanner"></a>

## *GroupConsolidationPlanner.MerchantPublicPlanner

MerchantPublicPlanner reconstructs a public-only planner and selector graph.
Neither the original GroupManager nor its encrypted wallet/Core owner is
retained. Native public-key verification borrows only the explicit library.

```go
// MerchantPublicPlanner reconstructs a public-only planner and selector graph.
// Neither the original GroupManager nor its encrypted wallet/Core owner is
// retained. Native public-key verification borrows only the explicit library.
func (p *GroupConsolidationPlanner) MerchantPublicPlanner(permit merchantaccess.Permit) (*GroupConsolidationPlanner, *Database, map[string]any, error)
```

[Source](../../../sdk/go/wallet/merchant_backend.go)

<a id="providerpolicy"></a>

## ProviderPolicy

ProviderPolicy bounds each response and observation; it sets no lifetime limit.
Zero fields select 16 headers, 128 maximum headers and 100000 block transactions.

```go
type ProviderPolicy struct {
	HeaderBatch, MaximumHeaderBatch, MaximumBlockTransactions int
	MaximumRPCBytes                                           int64
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="providerstatus"></a>

## ProviderStatus

ProviderStatus is public node evidence. It never establishes wallet readiness.

```go
type ProviderStatus struct {
	Network                          network.Parameters
	Height                           int64
	BlockHash                        id.BlockHash
	Synchronized, Pruned             bool
	AvailableFromHeight, CoreVersion int64
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="providerstatus-financiallyready"></a>

## ProviderStatus.FinanciallyReady

```go
func (s ProviderStatus) FinanciallyReady() bool
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="providerstatus-canscanfrom"></a>

## ProviderStatus.CanScanFrom

```go
func (s ProviderStatus) CanScanFrom(height int64) bool
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockcursor"></a>

## BlockCursor

```go
type BlockCursor struct {
	Network   network.Parameters
	Height    int64
	BlockHash id.BlockHash
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="headerpage"></a>

## HeaderPage

```go
type HeaderPage struct {
	Headers               []rpc.BlockHeader
	Cursor, ObservedTip   BlockCursor
	CompleteAtObservedTip bool
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="availability"></a>

## Availability

```go
type Availability string
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="present"></a>

## Present

```go
const Present Availability = "PRESENT"
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown Availability = "UNKNOWN"
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="absent"></a>

## Absent

```go
const Absent Availability = "ABSENT"
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="transactionevidence"></a>

## TransactionEvidence

TransactionEvidence preserves unknown availability, including pruned Core data.

```go
type TransactionEvidence struct {
	Availability Availability
	Transaction  wire.Transaction
	Reason       string
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="previousoutputevidence"></a>

## PreviousOutputEvidence

```go
type PreviousOutputEvidence struct {
	Availability Availability
	Output       wire.Output
	Transaction  wire.Transaction
	Reason       string
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="mempoolsnapshot"></a>

## MempoolSnapshot

```go
type MempoolSnapshot struct {
	NodeSequence   uint64
	TransactionIDs []id.TransactionID
	Fingerprint    string
	TipHash        id.BlockHash
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockchainprovider"></a>

## BlockchainProvider

BlockchainProvider is a read-only, explicitly configured trusted data boundary.
An implementation must verify network identity and preserve unavailable evidence.

```go
type BlockchainProvider interface {
	Network() network.Parameters
	Status(context.Context) (ProviderStatus, error)
	Header(context.Context, id.BlockHash) (rpc.BlockHeader, error)
	BlockHash(context.Context, int64) (id.BlockHash, error)
	Block(context.Context, id.BlockHash) (BlockData, error)
	HeaderPage(context.Context, *BlockCursor, int) (HeaderPage, error)
	Transaction(context.Context, id.TransactionID, *id.BlockHash) (TransactionEvidence, error)
	PreviousOutput(context.Context, id.Outpoint, *id.BlockHash) (PreviousOutputEvidence, error)
	Unspent(context.Context, id.Outpoint) (blockchain.UTXOObservation, error)
	MempoolSnapshot(context.Context, int) (MempoolSnapshot, error)
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockdata"></a>

## BlockData

BlockData owns one bounded RPC block response. Individual transactions decode
lazily; callers should release each block before traversing the next one.

```go
type BlockData struct {
	header       rpc.BlockHeader
	transactions []any
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockdata-header"></a>

## BlockData.Header

```go
func (b BlockData) Header() rpc.BlockHeader
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockdata-transactioncount"></a>

## BlockData.TransactionCount

```go
func (b BlockData) TransactionCount() int
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="blockdata-transaction"></a>

## BlockData.Transaction

```go
func (b BlockData) Transaction(index int) (wire.Transaction, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider"></a>

## CoreBlockchainProvider

CoreBlockchainProvider borrows a root RPC client. It starts no workers and
provides no signing or broadcast channel. Its zero value is invalid.

```go
type CoreBlockchainProvider struct {
	client  *rpc.Client
	typed   *rpc.TypedClient
	utxo    *blockchain.UTXOClient
	network network.Parameters
	policy  ProviderPolicy
}
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="newcoreblockchainprovider"></a>

## NewCoreBlockchainProvider

```go
func NewCoreBlockchainProvider(client *rpc.Client, profile network.Parameters, policy ProviderPolicy) (*CoreBlockchainProvider, error)
```

[Source](../../../sdk/go/wallet/provider.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="coreblockchainprovider-network"></a>

## *CoreBlockchainProvider.Network

```go
func (p *CoreBlockchainProvider) Network() network.Parameters
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-status"></a>

## *CoreBlockchainProvider.Status

```go
func (p *CoreBlockchainProvider) Status(ctx context.Context) (ProviderStatus, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-blockhash"></a>

## *CoreBlockchainProvider.BlockHash

```go
func (p *CoreBlockchainProvider) BlockHash(ctx context.Context, height int64) (id.BlockHash, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-header"></a>

## *CoreBlockchainProvider.Header

```go
func (p *CoreBlockchainProvider) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-headerpage"></a>

## *CoreBlockchainProvider.HeaderPage

```go
func (p *CoreBlockchainProvider) HeaderPage(ctx context.Context, cursor *BlockCursor, limit int) (HeaderPage, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-block"></a>

## *CoreBlockchainProvider.Block

```go
func (p *CoreBlockchainProvider) Block(ctx context.Context, hash id.BlockHash) (BlockData, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-transaction"></a>

## *CoreBlockchainProvider.Transaction

```go
func (p *CoreBlockchainProvider) Transaction(ctx context.Context, txid id.TransactionID, block *id.BlockHash) (TransactionEvidence, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-previousoutput"></a>

## *CoreBlockchainProvider.PreviousOutput

```go
func (p *CoreBlockchainProvider) PreviousOutput(ctx context.Context, point id.Outpoint, block *id.BlockHash) (PreviousOutputEvidence, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-unspent"></a>

## *CoreBlockchainProvider.Unspent

```go
func (p *CoreBlockchainProvider) Unspent(ctx context.Context, point id.Outpoint) (blockchain.UTXOObservation, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="coreblockchainprovider-mempoolsnapshot"></a>

## *CoreBlockchainProvider.MempoolSnapshot

```go
func (p *CoreBlockchainProvider) MempoolSnapshot(ctx context.Context, maximum int) (MempoolSnapshot, error)
```

[Source](../../../sdk/go/wallet/provider.go)

<a id="feequote"></a>

## FeeQuote

FeeQuote preserves estimator unavailability. Source and minimum rates describe
public observations; the quote independently grants no spending authority.

```go
type FeeQuote struct {
	Available                                  bool
	Rate                                       *amounts.FeeRate
	MinimumRelayRate                           amounts.FeeRate
	SerializedBytes, VerificationCost, FeeSize int64
	NetworkFee                                 *amounts.Amount
	Source                                     string
}
```

[Source](../../../sdk/go/wallet/provider_fees.go)

<a id="feequoterequest"></a>

## FeeQuoteRequest

```go
type FeeQuoteRequest struct {
	SerializedBytes, VerificationCost int64
	Limits                            amounts.FeeLimits
	ConfirmationTarget                uint32
	Rate                              *amounts.FeeRate
}
```

[Source](../../../sdk/go/wallet/provider_fees.go)

<a id="coreblockchainprovider-feequote"></a>

## *CoreBlockchainProvider.FeeQuote

FeeQuote verifies a synchronized chain anchor around current Core relay,
mempool and estimation observations. Missing estimates stay unavailable; an
explicit rate below observed minimum policy is rejected rather than raised.

```go
// FeeQuote verifies a synchronized chain anchor around current Core relay,
// mempool and estimation observations. Missing estimates stay unavailable; an
// explicit rate below observed minimum policy is rejected rather than raised.
func (p *CoreBlockchainProvider) FeeQuote(ctx context.Context, request FeeQuoteRequest) (FeeQuote, error)
```

[Source](../../../sdk/go/wallet/provider_fees.go)

<a id="psbtapproval"></a>

## PSBTApproval

PSBTApproval is a durable explicit claim reference. Its fields are not by
themselves signing authority; every controller boundary verifies stored scope.

```go
type PSBTApproval struct {
	Operation, Claim      string
	UnsignedTransactionID id.TransactionID
}
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller"></a>

## PSBTController

PSBTController borrows a database and optionally exact independent custody.
A watch-only controller retains no encrypted wallet or native private handles.
It starts no workers and requires no blockchain provider for offline workflows.

```go
type PSBTController struct {
	database *Database
	wallet   *Encrypted
	store    *StateStore
	group    *GroupPSBTController
}
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="newpsbtcontroller"></a>

## NewPSBTController

```go
func NewPSBTController(database *Database, wallet *Encrypted) (*PSBTController, error)
```

[Source](../../../sdk/go/wallet/psbt.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="psbtapproveoptions"></a>

## PSBTApproveOptions

PSBTApproveOptions names every recipient and every change output. Limits must
be explicit. Repeated destinations are checked by position and never merged.

```go
type PSBTApproveOptions struct {
	ChangeIndexes []int
	Limits        amounts.FeeLimits
}
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller-approve"></a>

## *PSBTController.Approve

```go
func (p *PSBTController) Approve(ctx context.Context, operation string, container psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions, authorize bool) (PSBTApproval, error)
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller-export"></a>

## *PSBTController.Export

Export makes external signing exposure durable before returning any bytes.
Exposed operations cannot be canceled as provably unsigned.

```go
// Export makes external signing exposure durable before returning any bytes.
// Exposed operations cannot be canceled as provably unsigned.
func (p *PSBTController) Export(ctx context.Context, ticket PSBTApproval, authorize bool) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller-result"></a>

## *PSBTController.Result

```go
func (p *PSBTController) Result(ctx context.Context, ticket PSBTApproval) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller-cancelunsigned"></a>

## *PSBTController.CancelUnsigned

```go
func (p *PSBTController) CancelUnsigned(ctx context.Context, ticket PSBTApproval, authorize bool) error
```

[Source](../../../sdk/go/wallet/psbt.go)

<a id="psbtcontroller-sign"></a>

## *PSBTController.Sign

Sign performs a one-time private offline action under the durable approval.
No blockchain provider, broadcast or automatic spending authorization is used.
Partial results and completed bytes survive cancellation or custody revocation.

```go
// Sign performs a one-time private offline action under the durable approval.
// No blockchain provider, broadcast or automatic spending authorization is used.
// Partial results and completed bytes survive cancellation or custody revocation.
func (p *PSBTController) Sign(ctx context.Context, ticket PSBTApproval, authorize, allowPartial bool) (psbt.Container, error)
```

[Source](../../../sdk/go/wallet/psbt_signing.go)

<a id="psbtcontroller-accept"></a>

## *PSBTController.Accept

Accept verifies an externally signed PSBT against exact original approval and
retains original bytes. It borrows the native engine for public verification
only; a watch-only controller retains no private owner after the call.

```go
// Accept verifies an externally signed PSBT against exact original approval and
// retains original bytes. It borrows the native engine for public verification
// only; a watch-only controller retains no private owner after the call.
func (p *PSBTController) Accept(ctx context.Context, ticket PSBTApproval, result psbt.Container, library *native.Library, authorize bool) ([]byte, error)
```

[Source](../../../sdk/go/wallet/psbt_signing.go)

<a id="recoveryoptions"></a>

## RecoveryOptions

RecoveryOptions borrows explicit custody/public evidence. Provider nil supports
OfflineSigner and WatchOnly custody reconciliation, never financial readiness.

```go
type RecoveryOptions struct {
	Wallet     *Encrypted
	Provider   BlockchainProvider
	Journal    *transactions.Journal
	SyncPolicy SyncPolicy
}
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="recoveryprogress"></a>

## RecoveryProgress

RecoveryProgress separates local custody progress from full chain readiness.

```go
type RecoveryProgress struct {
	Phase     string
	Processed int
	Complete  bool
}
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="recovery"></a>

## Recovery

Recovery performs bounded resumable verification and never signs or broadcasts.
All resources are borrowed; scheduling is explicit and no workers start.

```go
type Recovery struct {
	database      *Database
	wallet        *Encrypted
	provider      BlockchainProvider
	journal       *transactions.Journal
	monitor       *Synchronizer
	store         *StateStore
	gate, pending chan struct{}
	groupScope    func(*sqlite.Tx, map[string]any) error
}
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="newrecovery"></a>

## NewRecovery

```go
func NewRecovery(database *Database, options RecoveryOptions) (*Recovery, error)
```

[Source](../../../sdk/go/wallet/recovery.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="issuancerange"></a>

## IssuanceRange

IssuanceRange contains trusted complete per-account highwaters, including the
exhausted 2^32 sentinel. It is not inferred from a seed or an address gap scan.

```go
type IssuanceRange struct {
	Account           uint32
	Receiving, Change uint64
}
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="recovery-attestissuance"></a>

## *Recovery.AttestIssuance

AttestIssuance records independently trusted complete evidence in bounded pages.
A hash identifies the caller's evidence; the SDK cannot authenticate an external
operator's assertion. Existing known highwaters can never be reduced.

```go
// AttestIssuance records independently trusted complete evidence in bounded pages.
// A hash identifies the caller's evidence; the SDK cannot authenticate an external
// operator's assertion. Existing known highwaters can never be reduced.
func (r *Recovery) AttestIssuance(ctx context.Context, ranges []IssuanceRange, evidenceSHA256 string, authorize bool) error
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="recovery-attestfinancialreconciliation"></a>

## *Recovery.AttestFinancialReconciliation

AttestFinancialReconciliation requires an independent assertion that no signed
operation evidence is missing. Authentication and matching balances do not
satisfy it; retained operations are subsequently verified independently.

```go
// AttestFinancialReconciliation requires an independent assertion that no signed
// operation evidence is missing. Authentication and matching balances do not
// satisfy it; retained operations are subsequently verified independently.
func (r *Recovery) AttestFinancialReconciliation(ctx context.Context, evidenceSHA256 string, noMissingOperationEvidence, authorize bool) error
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="recovery-authorizeofflinecustody"></a>

## *Recovery.AuthorizeOfflineCustody

AuthorizeOfflineCustody permits local issuance/offline signing only after
recovery has verified custody and issuance. It never establishes a spendable
balance, chain synchronization or broadcasting readiness.

```go
// AuthorizeOfflineCustody permits local issuance/offline signing only after
// recovery has verified custody and issuance. It never establishes a spendable
// balance, chain synchronization or broadcasting readiness.
func (r *Recovery) AuthorizeOfflineCustody(ctx context.Context, evidenceSHA256 string, authorize bool) (RecoveryProgress, error)
```

[Source](../../../sdk/go/wallet/recovery.go)

<a id="exportseedrecord"></a>

## ExportSeedRecord

ExportSeedRecord explicitly publishes a plaintext portable .pqseed recovery
record. This intentional secret export makes one managed record buffer, cleared
after writing; Go does not guarantee erasure. Protect the private destination.
Exhausted 2^32 counters cannot fit the Core record and are never truncated.

```go
// ExportSeedRecord explicitly publishes a plaintext portable .pqseed recovery
// record. This intentional secret export makes one managed record buffer, cleared
// after writing; Go does not guarantee erasure. Protect the private destination.
// Exhausted 2^32 counters cannot fit the Core record and are never truncated.
func ExportSeedRecord(ctx context.Context, wallet *Encrypted, destination string, account uint32, authorize bool) (string, error)
```

[Source](../../../sdk/go/wallet/recovery_portable.go)

<a id="exportprivaterecord"></a>

## ExportPrivateRecord

ExportPrivateRecord explicitly publishes one imported plaintext .pqkey record.
It never exports the wallet root or invokes a blockchain service.

```go
// ExportPrivateRecord explicitly publishes one imported plaintext .pqkey record.
// It never exports the wallet root or invokes a blockchain service.
func ExportPrivateRecord(ctx context.Context, wallet *Encrypted, key KeyRecord, destination string, authorize bool) (string, error)
```

[Source](../../../sdk/go/wallet/recovery_portable.go)

<a id="restoreportableoptions"></a>

## RestorePortableOptions

RestorePortableOptions requires an explicit Core portable format. Empty Kind
selects Private; OfflineSigner is also supported. No freshness is inferred.

```go
type RestorePortableOptions struct {
	Format    native.PortableFormat
	Kind      Kind
	Encrypted EncryptedOptions
}
```

[Source](../../../sdk/go/wallet/recovery_portable.go)

<a id="restoreportable"></a>

## RestorePortable

RestorePortable authenticates the established record with the native engine,
then creates independent encrypted custody in a new directory. Seed counters
are retained as recovery targets, never as proof of current complete issuance.
It returns locked, under independent issuance and financial reconciliation holds.

```go
// RestorePortable authenticates the established record with the native engine,
// then creates independent encrypted custody in a new directory. Seed counters
// are retained as recovery targets, never as proof of current complete issuance.
// It returns locked, under independent issuance and financial reconciliation holds.
func RestorePortable(ctx context.Context, source, destination string, password []byte, profile network.Parameters, library *native.Library, options RestorePortableOptions, authorize bool) (string, error)
```

[Source](../../../sdk/go/wallet/recovery_portable.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="recovery-step"></a>

## *Recovery.Step

```go
func (r *Recovery) Step(ctx context.Context) (RecoveryProgress, error)
```

[Source](../../../sdk/go/wallet/recovery_step.go)

<a id="selectionpolicy"></a>

## SelectionPolicy

SelectionPolicy bounds each search, not lifetime output history. Strategies are
largest_first (default) and oldest_first. Zero budgets select 4096/128/128.

```go
type SelectionPolicy struct {
	Strategy                                   string
	MaximumCandidates, MaximumInputs, PageSize int
}
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan"></a>

## SelectionPlan

SelectionPlan is an immutable estimate. It grants no signing or broadcast
authority. Its private provenance is rechecked during explicit reservation.

```go
type SelectionPlan struct {
	walletID, genesis              string
	outputs                        []StoredOutput
	target, fee, maximumFee, total amounts.Amount
	size, base, height, revision   int64
	rate                           amounts.FeeRate
	hash                           id.BlockHash
	strategy                       string
}
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-outputs"></a>

## SelectionPlan.Outputs

```go
func (p SelectionPlan) Outputs() []StoredOutput
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-target"></a>

## SelectionPlan.Target

```go
func (p SelectionPlan) Target() amounts.Amount
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-total"></a>

## SelectionPlan.Total

```go
func (p SelectionPlan) Total() amounts.Amount
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-estimatedfee"></a>

## SelectionPlan.EstimatedFee

```go
func (p SelectionPlan) EstimatedFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-estimatedsignedsize"></a>

## SelectionPlan.EstimatedSignedSize

```go
func (p SelectionPlan) EstimatedSignedSize() int64
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionplan-approval"></a>

## SelectionPlan.Approval

```go
func (p SelectionPlan) Approval() map[string]any
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="selectionrequest"></a>

## SelectionRequest

SelectionRequest requires explicit exact fee policy. BaseSize is the planned
unsigned overhead excluding input bytes, usually including a change output.
ExplicitInputs nil selects automatically; a nonnil empty list is invalid.

```go
type SelectionRequest struct {
	Target         amounts.Amount
	FeeRate        amounts.FeeRate
	BaseSize       int64
	MaximumFee     amounts.Amount
	ExplicitInputs []id.Outpoint
}
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="coinselector"></a>

## CoinSelector

CoinSelector borrows a wallet database and public blockchain provider. Plans
are read-only; Reserve requires an unlocked independent wallet and explicit
authorization. The selector starts no workers and has an invalid zero value.

```go
type CoinSelector struct {
	database     *Database
	provider     BlockchainProvider
	store        *StateStore
	synchronizer *Synchronizer
	policy       SelectionPolicy
}
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="newcoinselector"></a>

## NewCoinSelector

```go
func NewCoinSelector(database *Database, provider BlockchainProvider, policy SelectionPolicy) (*CoinSelector, error)
```

[Source](../../../sdk/go/wallet/selection.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="coinselector-plan"></a>

## *CoinSelector.Plan

```go
func (s *CoinSelector) Plan(ctx context.Context, request SelectionRequest) (SelectionPlan, error)
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="inputreservation"></a>

## InputReservation

InputReservation is a durable one-time claim; it does not authorize signing.
Claim tokens are explicit access values and are never recovered from expiry.

```go
type InputReservation struct {
	Operation, Claim string
	OperationVersion int64
	InputSequences   []int64
	State            string
}
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="coinselector-reserve"></a>

## *CoinSelector.Reserve

```go
func (s *CoinSelector) Reserve(ctx context.Context, operation string, plan SelectionPlan, wallet *Encrypted, intent map[string]any, authorize bool) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="coinselector-reservation"></a>

## *CoinSelector.Reservation

```go
func (s *CoinSelector) Reservation(ctx context.Context, operation, claim string) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="coinselector-cancelunsigned"></a>

## *CoinSelector.CancelUnsigned

```go
func (s *CoinSelector) CancelUnsigned(ctx context.Context, reservation InputReservation, authorize bool) error
```

[Source](../../../sdk/go/wallet/selection.go)

<a id="sessionoptions"></a>

## SessionOptions

```go
type SessionOptions struct {
	Library              *native.Library
	Master               *native.MasterSeed
	RequireLock          bool
	MaximumLoadedImports int
}
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session"></a>

## Session

Session owns opaque master/import handles after successful OpenSession. It
borrows its Library and bound Database. Copies alias ownership; zero is closed.
A private key being loaded never establishes transaction or broadcast readiness.

```go
type Session struct{ state *sessionState }
```

[Source](../../../sdk/go/wallet/session.go)

<a id="sessionreadiness"></a>

## SessionReadiness

```go
type SessionReadiness struct {
	Closed, PrivateKeyLoaded, CanDerive, CanSignTransaction, CanBroadcast, FinancialReady bool
	Reason                                                                                string
}
```

[Source](../../../sdk/go/wallet/session.go)

<a id="opensession"></a>

## OpenSession

OpenSession verifies exact public identity/root before taking ownership of the
supplied Master. On failure, ownership stays with the caller. No database or
network connection is created. Watch-only/RPC sessions accept no private master.

```go
// OpenSession verifies exact public identity/root before taking ownership of the
// supplied Master. On failure, ownership stays with the caller. No database or
// network connection is created. Watch-only/RPC sessions accept no private master.
func OpenSession(ctx context.Context, identity Identity, options SessionOptions) (*Session, error)
```

[Source](../../../sdk/go/wallet/session.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="createsession"></a>

## CreateSession

CreateSession creates scoped opaque RAM custody. Persistent encrypted custody
uses CreateEncrypted. A newly created session has no financial readiness.

```go
// CreateSession creates scoped opaque RAM custody. Persistent encrypted custody
// uses CreateEncrypted. A newly created session has no financial readiness.
func CreateSession(ctx context.Context, kind Kind, profile network.Parameters, options SessionOptions) (*Session, error)
```

[Source](../../../sdk/go/wallet/session.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="session-identity"></a>

## *Session.Identity

```go
func (s *Session) Identity() Identity
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-requirecontext"></a>

## *Session.RequireContext

```go
func (s *Session) RequireContext(identity Identity, profile network.Parameters) error
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-readiness"></a>

## *Session.Readiness

```go
func (s *Session) Readiness(ctx context.Context) (SessionReadiness, error)
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-close"></a>

## *Session.Close

```go
func (s *Session) Close() error
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-string"></a>

## *Session.String

```go
func (s *Session) String() string
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-gostring"></a>

## *Session.GoString

```go
func (s *Session) GoString() string
```

[Source](../../../sdk/go/wallet/session.go)

<a id="session-marshaljson"></a>

## *Session.MarshalJSON

```go
func (s *Session) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/wallet/session.go)

<a id="database-opensession"></a>

## *Database.OpenSession

```go
func (d *Database) OpenSession(ctx context.Context, expected Identity, profile network.Parameters, options SessionOptions) (*Session, error)
```

[Source](../../../sdk/go/wallet/session.go)

<a id="standardsigner"></a>

## StandardSigner

StandardSigner borrows independent encrypted custody and a public provider.
Approval, signing and broadcast are distinct explicitly authorized operations.
Its zero value is invalid; Close belongs to the wallet/provider owners.

```go
type StandardSigner struct {
	wallet   *Encrypted
	database *Database
	provider BlockchainProvider
	store    *StateStore
	signing  *SigningStore
	selector *CoinSelector
	dust     amounts.FeeRate
}
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="newstandardsigner"></a>

## NewStandardSigner

```go
func NewStandardSigner(wallet *Encrypted, provider BlockchainProvider, dust amounts.FeeRate) (*StandardSigner, error)
```

[Source](../../../sdk/go/wallet/signing.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="standardsigner-approve"></a>

## *StandardSigner.Approve

Approve retains immutable payment intent and obtains one durable reservation.
It proves owned change with opaque custody but performs no transaction signing.

```go
// Approve retains immutable payment intent and obtains one durable reservation.
// It proves owned change with opaque custody but performs no transaction signing.
func (s *StandardSigner) Approve(ctx context.Context, operation string, preview FundingPreview, authorize bool) (InputReservation, error)
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment"></a>

## SignedPayment

SignedPayment retains exact original bytes. Even when Sign returns an error,
nonempty Raw is completed financial evidence that must remain under a hold.

```go
type SignedPayment struct {
	operation, state string
	transaction      wire.Transaction
	fee              amounts.Amount
}
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-operation"></a>

## SignedPayment.Operation

```go
func (p SignedPayment) Operation() string
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-state"></a>

## SignedPayment.State

```go
func (p SignedPayment) State() string
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-transactionid"></a>

## SignedPayment.TransactionID

```go
func (p SignedPayment) TransactionID() id.TransactionID
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-witnessid"></a>

## SignedPayment.WitnessID

```go
func (p SignedPayment) WitnessID() id.WitnessTransactionID
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-encodedfee"></a>

## SignedPayment.EncodedFee

```go
func (p SignedPayment) EncodedFee() amounts.Amount
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="signedpayment-raw"></a>

## SignedPayment.Raw

```go
func (p SignedPayment) Raw() []byte
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="standardsigner-sign"></a>

## *StandardSigner.Sign

Sign is a one-time explicitly authorized private operation. Any incomplete
return leaves the durable signing claim and reservations under a hold. Completed
native signatures are retained before another private input is dispatched.

```go
// Sign is a one-time explicitly authorized private operation. Any incomplete
// return leaves the durable signing claim and reservations under a hold. Completed
// native signatures are retained before another private input is dispatched.
func (s *StandardSigner) Sign(ctx context.Context, operation, claim string, authorize bool) (SignedPayment, error)
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="standardsigner-evidence"></a>

## *StandardSigner.Evidence

Evidence verifies the retained immutable construction and exact signed fees
without reopening private custody. It does not authorize a submission.

```go
// Evidence verifies the retained immutable construction and exact signed fees
// without reopening private custody. It does not authorize a submission.
func (s *StandardSigner) Evidence(ctx context.Context, operation, claim string) (SignedPayment, error)
```

[Source](../../../sdk/go/wallet/signing.go)

<a id="approvalenvelope"></a>

## ApprovalEnvelope

ApprovalEnvelope binds public identity, original unsigned bytes and the exact
canonical request. It is immutable intent, not a signing authority.

```go
// ApprovalEnvelope binds public identity, original unsigned bytes and the exact
// canonical request. It is immutable intent, not a signing authority.
func ApprovalEnvelope(database *Database, raw []byte, request map[string]any) (map[string]any, error)
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction"></a>

## ApprovedConstruction

ApprovedConstruction is copied immutable durable intent. Accessors return
independent bytes/maps; it cannot grant or renew a financial operation claim.

```go
type ApprovedConstruction struct {
	operation, claim, state string
	version                 int64
	raw, request            []byte
}
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction-operation"></a>

## ApprovedConstruction.Operation

```go
func (c ApprovedConstruction) Operation() string
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction-state"></a>

## ApprovedConstruction.State

```go
func (c ApprovedConstruction) State() string
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction-operationversion"></a>

## ApprovedConstruction.OperationVersion

```go
func (c ApprovedConstruction) OperationVersion() int64
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction-raw"></a>

## ApprovedConstruction.Raw

```go
func (c ApprovedConstruction) Raw() []byte
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="approvedconstruction-request"></a>

## ApprovedConstruction.Request

```go
func (c ApprovedConstruction) Request() (map[string]any, error)
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="signingstore"></a>

## SigningStore

SigningStore borrows the wallet database. Construction exposes retained public
approvals only; mutation and one-time execution are confined to controllers.

```go
type SigningStore struct {
	database *Database
	store    *StateStore
}
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="newsigningstore"></a>

## NewSigningStore

```go
func NewSigningStore(database *Database) (*SigningStore, error)
```

[Source](../../../sdk/go/wallet/signing_store.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="signingstore-construction"></a>

## *SigningStore.Construction

```go
func (s *SigningStore) Construction(ctx context.Context, operation, claim string) (ApprovedConstruction, error)
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="signingartifact"></a>

## SigningArtifact

SigningArtifact exposes copied permanent public PSBT evidence. It contains
signatures and public transaction data, never private custody or new authority.

```go
type SigningArtifact struct {
	Sequence     int64
	Kind, SHA256 string
	payload      []byte
}
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="signingartifact-bytes"></a>

## SigningArtifact.Bytes

```go
func (a SigningArtifact) Bytes() []byte
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="signingstore-artifactpage"></a>

## *SigningStore.ArtifactPage

```go
func (s *SigningStore) ArtifactPage(ctx context.Context, operation, claim string, after int64, limit int) ([]SigningArtifact, error)
```

[Source](../../../sdk/go/wallet/signing_store.go)

<a id="outputstate"></a>

## OutputState

OutputState is an observation, never independent spending authority.

```go
type OutputState string
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputunconfirmed"></a>

## OutputUnconfirmed

```go
const OutputUnconfirmed OutputState = "UNCONFIRMED"
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputconfirmed"></a>

## OutputConfirmed

```go
const OutputConfirmed OutputState = "CONFIRMED"
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputspent"></a>

## OutputSpent

```go
const OutputSpent OutputState = "SPENT"
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputconflicted"></a>

## OutputConflicted

```go
const OutputConflicted OutputState = "CONFLICTED"
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputunknown"></a>

## OutputUnknown

```go
const OutputUnknown OutputState = "UNKNOWN"
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation"></a>

## OutputObservation

OutputObservation is immutable. Optional height, block and spending identifiers
are copied. A zero observation is invalid.

```go
type OutputObservation struct {
	point    id.Outpoint
	amount   amounts.Amount
	address  int64
	state    OutputState
	height   *int64
	block    *id.BlockHash
	coinbase bool
	spending *id.TransactionID
}
```

[Source](../../../sdk/go/wallet/state.go)

<a id="newoutputobservation"></a>

## NewOutputObservation

```go
func NewOutputObservation(point id.Outpoint, amount amounts.Amount, address int64, state OutputState, height *int64, block *id.BlockHash, coinbase bool, spending *id.TransactionID) (OutputObservation, error)
```

[Source](../../../sdk/go/wallet/state.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="outputobservation-outpoint"></a>

## OutputObservation.Outpoint

```go
func (v OutputObservation) Outpoint() id.Outpoint
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-amount"></a>

## OutputObservation.Amount

```go
func (v OutputObservation) Amount() amounts.Amount
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-addresssequence"></a>

## OutputObservation.AddressSequence

```go
func (v OutputObservation) AddressSequence() int64
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-state"></a>

## OutputObservation.State

```go
func (v OutputObservation) State() OutputState
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-height"></a>

## OutputObservation.Height

```go
func (v OutputObservation) Height() *int64
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-blockhash"></a>

## OutputObservation.BlockHash

```go
func (v OutputObservation) BlockHash() *id.BlockHash
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-coinbase"></a>

## OutputObservation.Coinbase

```go
func (v OutputObservation) Coinbase() bool
```

[Source](../../../sdk/go/wallet/state.go)

<a id="outputobservation-spendingtransaction"></a>

## OutputObservation.SpendingTransaction

```go
func (v OutputObservation) SpendingTransaction() *id.TransactionID
```

[Source](../../../sdk/go/wallet/state.go)

<a id="storedoutput"></a>

## StoredOutput

```go
type StoredOutput struct {
	Sequence    int64
	Observation OutputObservation
	Version     int64
}
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore"></a>

## StateStore

StateStore borrows a Database. Its public mutation methods retain observations
and immutable intent; none grants signing or submission authority.

```go
type StateStore struct{ database *Database }
```

[Source](../../../sdk/go/wallet/state.go)

<a id="newstatestore"></a>

## NewStateStore

```go
func NewStateStore(database *Database) (*StateStore, error)
```

[Source](../../../sdk/go/wallet/state.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="statestore-observeoutput"></a>

## *StateStore.ObserveOutput

```go
func (s *StateStore) ObserveOutput(ctx context.Context, value OutputObservation, expectedVersion *int64) (StoredOutput, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-output"></a>

## *StateStore.Output

```go
func (s *StateStore) Output(ctx context.Context, point id.Outpoint) (StoredOutput, bool, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-outputpage"></a>

## *StateStore.OutputPage

```go
func (s *StateStore) OutputPage(ctx context.Context, after int64, limit int, state OutputState) ([]StoredOutput, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="storedoperation"></a>

## StoredOperation

StoredOperation holds immutable intent with a defensively decoded approval.
Recording it does not authorize a financial action.

```go
type StoredOperation struct {
	Sequence                                   int64
	Operation, Kind, Fingerprint, State, Claim string
	Version                                    int64
	approval                                   []byte
}
```

[Source](../../../sdk/go/wallet/state.go)

<a id="storedoperation-approval"></a>

## StoredOperation.Approval

```go
func (o StoredOperation) Approval() (map[string]any, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-recordoperation"></a>

## *StateStore.RecordOperation

```go
func (s *StateStore) RecordOperation(ctx context.Context, operation, kind string, approval map[string]any) (StoredOperation, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-operation"></a>

## *StateStore.Operation

```go
func (s *StateStore) Operation(ctx context.Context, operation string) (StoredOperation, bool, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-operationpage"></a>

## *StateStore.OperationPage

```go
func (s *StateStore) OperationPage(ctx context.Context, after int64, limit int) ([]StoredOperation, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="checkpoint"></a>

## Checkpoint

Checkpoint is copied application progress. It provides no internal recovery or
financial readiness evidence; reserved SDK checkpoint names cannot be written.

```go
type Checkpoint struct {
	Cursor   map[string]any
	Complete bool
	Revision int64
}
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-savecheckpoint"></a>

## *StateStore.SaveCheckpoint

```go
func (s *StateStore) SaveCheckpoint(ctx context.Context, name string, cursor map[string]any, expected *int64, complete bool) (int64, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-checkpoint"></a>

## *StateStore.Checkpoint

```go
func (s *StateStore) Checkpoint(ctx context.Context, name string) (Checkpoint, bool, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="auditrecord"></a>

## AuditRecord

AuditRecord is permanent application-readable evidence, never an authority.

```go
type AuditRecord struct {
	Sequence          int64
	OperationSequence *int64
	Kind              string
	Data              map[string]any
}
```

[Source](../../../sdk/go/wallet/state.go)

<a id="statestore-auditpage"></a>

## *StateStore.AuditPage

```go
func (s *StateStore) AuditPage(ctx context.Context, after int64, limit int) ([]AuditRecord, error)
```

[Source](../../../sdk/go/wallet/state.go)

<a id="transactionobservation"></a>

## TransactionObservation

TransactionObservation preserves orphaned or unavailable history. Fee nil means
unavailable, not zero. Height and block must either both be supplied or absent.

```go
type TransactionObservation struct {
	TransactionID id.TransactionID
	State         OutputState
	Height        *int64
	BlockHash     *id.BlockHash
	Fee           *amounts.Amount
}
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="historyrecord"></a>

## HistoryRecord

```go
type HistoryRecord struct {
	Sequence    int64
	Observation TransactionObservation
	Version     int64
}
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="statestore-observetransaction"></a>

## *StateStore.ObserveTransaction

```go
func (s *StateStore) ObserveTransaction(ctx context.Context, v TransactionObservation, expected *int64) (HistoryRecord, error)
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="statestore-historypage"></a>

## *StateStore.HistoryPage

```go
func (s *StateStore) HistoryPage(ctx context.Context, after int64, limit int) ([]HistoryRecord, error)
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="signedevidence"></a>

## SignedEvidence

SignedEvidence is immutable original transaction evidence. Raw returns a copy.
Reading evidence does not authorize a broadcast or replacement transaction.

```go
type SignedEvidence struct {
	txid   id.TransactionID
	raw    []byte
	digest string
}
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="signedevidence-transactionid"></a>

## SignedEvidence.TransactionID

```go
func (s SignedEvidence) TransactionID() id.TransactionID
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="signedevidence-raw"></a>

## SignedEvidence.Raw

```go
func (s SignedEvidence) Raw() []byte
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="signedevidence-sha256"></a>

## SignedEvidence.SHA256

```go
func (s SignedEvidence) SHA256() string
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="statestore-signedevidence"></a>

## *StateStore.SignedEvidence

```go
func (s *StateStore) SignedEvidence(ctx context.Context, operation string) (SignedEvidence, bool, error)
```

[Source](../../../sdk/go/wallet/state_history.go)

<a id="storageoptions"></a>

## StorageOptions

StorageOptions sets per-operation infrastructure budgets, never lifetime row
ceilings. Zero fields select documented defaults. Pointer fields distinguish
an explicit zero from a default and are copied during construction.

```go
type StorageOptions struct {
	CacheKiB, PageSize, MaximumPageSize, MutationBatch, MaximumTransactionBytes int
	MaximumDatabaseBytes                                                        int64          // Zero means no operator size quota.
	MinimumFreeBytes                                                            *int64         // Nil selects 64 MiB; explicit zero is supported.
	BusyTimeout                                                                 *time.Duration // Nil selects five seconds.
	MigrationTimeout, OperationTimeout                                          time.Duration  // Defaults 120 and 60 seconds.
	WarningUsedPercent, CriticalUsedPercent                                     int            // Defaults 80 and 95.
}
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="storagepolicy"></a>

## StoragePolicy

StoragePolicy is immutable; zero selects the approved ordinary defaults.

```go
type StoragePolicy struct{ limits storageLimits }
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="newstoragepolicy"></a>

## NewStoragePolicy

```go
func NewStoragePolicy(o StorageOptions) (StoragePolicy, error)
```

[Source](../../../sdk/go/wallet/storage_policy.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="storagepolicy-pagesize"></a>

## StoragePolicy.PageSize

```go
func (p StoragePolicy) PageSize() int
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="storagepolicy-maximumpagesize"></a>

## StoragePolicy.MaximumPageSize

```go
func (p StoragePolicy) MaximumPageSize() int
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="storagepolicy-mutationbatch"></a>

## StoragePolicy.MutationBatch

```go
func (p StoragePolicy) MutationBatch() int
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="storagepolicy-maximumtransactionbytes"></a>

## StoragePolicy.MaximumTransactionBytes

```go
func (p StoragePolicy) MaximumTransactionBytes() int
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="storagestatus"></a>

## StorageStatus

StorageStatus observes capacity without granting signing or readiness.
UsedPercentKnown is false when no operator database-size quota is configured.

```go
type StorageStatus struct {
	SchemaVersion                       int
	Status                              string
	DatabaseBytes, MaximumDatabaseBytes int64
	FilesystemFreeBytes                 uint64
	UsedPercent                         int64
	UsedPercentKnown                    bool
	CacheKiB, PageSize, MaximumPageSize int
	Retention                           string
}
```

[Source](../../../sdk/go/wallet/storage_policy.go)

<a id="submissionstatus"></a>

## SubmissionStatus

SubmissionStatus records public observations of the original exact transaction.
UNKNOWN is retained under reconciliation; it is never proof of failed execution.

```go
type SubmissionStatus struct {
	Operation     string
	TransactionID id.TransactionID
	State         string
	Confirmations *int64
	ObservedTip   id.BlockHash
}
```

[Source](../../../sdk/go/wallet/submission.go)

<a id="submitter"></a>

## Submitter

Submitter borrows only public data and durable evidence. It retains no private
wallet, native library or secret handle. Broadcasting requires explicit consent
and fresh independent wallet/Core eligibility. Reconcile never broadcasts.

```go
type Submitter struct {
	database     *Database
	provider     *CoreBlockchainProvider
	journal      *transactions.Journal
	store        *StateStore
	client       *transactions.Client
	synchronizer *Synchronizer
}
```

[Source](../../../sdk/go/wallet/submission.go)

<a id="newsubmitter"></a>

## NewSubmitter

```go
func NewSubmitter(database *Database, provider *CoreBlockchainProvider, journal *transactions.Journal) (*Submitter, error)
```

[Source](../../../sdk/go/wallet/submission.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="submitter-broadcast"></a>

## *Submitter.Broadcast

Broadcast dispatches the original retained bytes once. It never rebuilds a
payment or retries an uncertain financial request. Cancellation after possible
dispatch remains ambiguous; durable intent/claims/reservations remain intact.

```go
// Broadcast dispatches the original retained bytes once. It never rebuilds a
// payment or retries an uncertain financial request. Cancellation after possible
// dispatch remains ambiguous; durable intent/claims/reservations remain intact.
func (s *Submitter) Broadcast(ctx context.Context, operation, claim string, authorize bool) (SubmissionStatus, error)
```

[Source](../../../sdk/go/wallet/submission.go)

<a id="submitter-reconcile"></a>

## *Submitter.Reconcile

Reconcile observes only the original transaction and positively verified
competing spenders. It never constructs, signs, broadcasts or replays anything.
Missing, pruned, removed or orphaned evidence leaves a durable global hold.

```go
// Reconcile observes only the original transaction and positively verified
// competing spenders. It never constructs, signs, broadcasts or replays anything.
// Missing, pruned, removed or orphaned evidence leaves a durable global hold.
func (s *Submitter) Reconcile(ctx context.Context, operation, claim string) (SubmissionStatus, error)
```

[Source](../../../sdk/go/wallet/submission_reconcile.go)

<a id="syncpolicy"></a>

## SyncPolicy

SyncPolicy bounds each durable step. Zero selects 128 events and 10000 active
mempool transactions. Disabling mempool observation prevents readiness.

```go
type SyncPolicy struct {
	EventsPerStep, MaximumMempoolTransactions int
	DisableMempool                            bool
}
```

[Source](../../../sdk/go/wallet/sync.go)

<a id="syncprogress"></a>

## SyncProgress

```go
type SyncProgress struct {
	State    string
	Height   int64
	Events   int
	Complete bool
}
```

[Source](../../../sdk/go/wallet/sync.go)

<a id="balancesnapshot"></a>

## BalanceSnapshot

BalanceSnapshot separates exact current-asset aggregates from individual
protocol amounts. Available is nil until independent readiness gates pass.

```go
type BalanceSnapshot struct {
	Confirmed, Unconfirmed, Immature, Unknown, Conflicted, Reserved amounts.Aggregate
	Available                                                       *amounts.Aggregate
	Height                                                          int64
	BlockHash                                                       *id.BlockHash
	CompleteAtAnchor                                                bool
}
```

[Source](../../../sdk/go/wallet/sync.go)

<a id="synchronizer"></a>

## Synchronizer

Synchronizer borrows a public provider and database. Step performs bounded,
resumable work; callers schedule it explicitly. No background workers start.
Copies share admission state. Concurrent handles use durable revision fencing.

```go
type Synchronizer struct {
	database      *Database
	provider      BlockchainProvider
	store         *StateStore
	policy        SyncPolicy
	gate, pending chan struct{}
}
```

[Source](../../../sdk/go/wallet/sync.go)

<a id="newsynchronizer"></a>

## NewSynchronizer

```go
func NewSynchronizer(database *Database, provider BlockchainProvider, policy SyncPolicy) (*Synchronizer, error)
```

[Source](../../../sdk/go/wallet/sync.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="synchronizer-balances"></a>

## *Synchronizer.Balances

```go
func (s *Synchronizer) Balances(ctx context.Context) (BalanceSnapshot, error)
```

[Source](../../../sdk/go/wallet/sync.go)

<a id="synchronizer-step"></a>

## *Synchronizer.Step

```go
func (s *Synchronizer) Step(ctx context.Context) (SyncProgress, error)
```

[Source](../../../sdk/go/wallet/sync.go)
