# Package transactions

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="client"></a>

## Client

Client composes explicitly authorized Core workflows and a concrete permanent
journal. It borrows both resources and performs no financial action on creation.
Wire-only users can import transactions/wire without SQLite or native crypto.

```go
type Client struct {
	rpc     *rpc.Client
	journal *Journal
	typed   *rpc.TypedClient
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="new"></a>

## New

```go
func New(client *rpc.Client, journal *Journal) (*Client, error)
```

[Source](../../../sdk/go/transactions/client.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-decode"></a>

## *Client.Decode

```go
func (c *Client) Decode(ctx context.Context, raw []byte) (Transaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-construct"></a>

## *Client.Construct

```go
func (c *Client) Construct(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32, replaceable bool) (Transaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-constructordered"></a>

## *Client.ConstructOrdered

```go
func (c *Client) ConstructOrdered(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32) (Transaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-rawtransaction"></a>

## *Client.RawTransaction

```go
func (c *Client) RawTransaction(ctx context.Context, txid TransactionID, block *BlockHash) (Transaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-wallettransaction"></a>

## *Client.WalletTransaction

```go
func (c *Client) WalletTransaction(ctx context.Context, txid TransactionID) (rpc.WalletTransaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="status"></a>

## Status

```go
type Status struct {
	ID            TransactionID
	State         State
	Confirmations *Confirmations
	Block         *BlockHash
	ObservedTip   BlockHash
	Source        string
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-status"></a>

## *Client.Status

```go
func (c *Client) Status(ctx context.Context, txid TransactionID, required uint32) (Status, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-estimaterate"></a>

## *Client.EstimateRate

```go
func (c *Client) EstimateRate(ctx context.Context, target uint32) (*amounts.FeeRate, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-spentoutputs"></a>

## *Client.SpentOutputs

```go
func (c *Client) SpentOutputs(ctx context.Context, tx Transaction) ([]SpentOutput, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="financialoptions"></a>

## FinancialOptions

FinancialOptions requires explicit authority, immutable limits and a permanent
operation ID. Its zero value cannot sign, fund, process or submit anything.

```go
type FinancialOptions struct {
	Authorize   bool
	OperationID string
	Limits      amounts.FeeLimits
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="fundingoptions"></a>

## FundingOptions

```go
type FundingOptions struct {
	FinancialOptions
	Change         addresses.Address
	Rate           amounts.FeeRate
	ChangePosition *uint32
	AddInputs      bool
	SpendingMode   string
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="fundedtransaction"></a>

## FundedTransaction

```go
type FundedTransaction struct {
	Transaction    Transaction
	Fee            amounts.Amount
	ChangePosition int64
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="signingresult"></a>

## SigningResult

```go
type SigningResult struct {
	Transaction Transaction
	Complete    bool
}
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-fund"></a>

## *Client.Fund

```go
func (c *Client) Fund(ctx context.Context, raw []byte, o FundingOptions) (FundedTransaction, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-sign"></a>

## *Client.Sign

```go
func (c *Client) Sign(ctx context.Context, raw []byte, o FinancialOptions) (SigningResult, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-testacceptance"></a>

## *Client.TestAcceptance

```go
func (c *Client) TestAcceptance(ctx context.Context, raw []byte, limits amounts.FeeLimits) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-broadcast"></a>

## *Client.Broadcast

```go
func (c *Client) Broadcast(ctx context.Context, raw []byte, o FinancialOptions) (TransactionID, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="client-reconcile"></a>

## *Client.Reconcile

```go
func (c *Client) Reconcile(ctx context.Context, operationID string) (State, error)
```

[Source](../../../sdk/go/transactions/client.go)

<a id="psbtresult"></a>

## PSBTResult

PSBTResult retains its exact portable encoding privately. Encoded is an explicit
sensitive-data export. Zero is invalid and grants no signing authority.

```go
type PSBTResult struct {
	encoded        string
	Complete       *bool
	Transaction    *Transaction
	Fee            *amounts.Amount
	ChangePosition *int64
}
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="psbtresult-encoded"></a>

## PSBTResult.Encoded

```go
func (p PSBTResult) Encoded() string
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="psbtresult-string"></a>

## PSBTResult.String

```go
func (p PSBTResult) String() string
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="psbtresult-gostring"></a>

## PSBTResult.GoString

```go
func (p PSBTResult) GoString() string
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="psbtresult-valid"></a>

## PSBTResult.Valid

```go
func (p PSBTResult) Valid() bool
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtcreate"></a>

## *Client.PSBTCreate

```go
func (c *Client) PSBTCreate(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32) (PSBTResult, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtinspect"></a>

## *Client.PSBTInspect

```go
func (c *Client) PSBTInspect(ctx context.Context, text string, analyze bool) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtconvert"></a>

## *Client.PSBTConvert

PSBTConvert enriches an already funded unsigned transaction without signing.
Core conversion and metadata processing never imply offline ownership proof.

```go
// PSBTConvert enriches an already funded unsigned transaction without signing.
// Core conversion and metadata processing never imply offline ownership proof.
func (c *Client) PSBTConvert(ctx context.Context, raw []byte, o FinancialOptions) (PSBTResult, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtprocess"></a>

## *Client.PSBTProcess

```go
func (c *Client) PSBTProcess(ctx context.Context, text string, o FinancialOptions) (PSBTResult, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtfund"></a>

## *Client.PSBTFund

```go
func (c *Client) PSBTFund(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32, o FundingOptions) (PSBTResult, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="client-psbtfinalize"></a>

## *Client.PSBTFinalize

PSBTFinalize extracts bytes only. It performs no submission; applications must
apply their independent authorization, fee and current-chain gates afterwards.

```go
// PSBTFinalize extracts bytes only. It performs no submission; applications must
// apply their independent authorization, fee and current-chain gates afterwards.
func (c *Client) PSBTFinalize(ctx context.Context, text string) (PSBTResult, error)
```

[Source](../../../sdk/go/transactions/core_psbt.go)

<a id="corewallet"></a>

## CoreWallet

CoreWallet borrows an explicitly selected Core RPC scope and permanent journal.
It holds no independent private key, creates no worker, and does nothing on import.
Its zero value is invalid. Close the RPC owner and journal explicitly.

```go
type CoreWallet struct {
	operations *Client
	ownsScope  bool
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-publicbinding"></a>

## *CoreWallet.PublicBinding

PublicBinding returns copied noncredential routing/identity evidence for
permanent higher-level custody bindings. It performs no RPC or financial action.
The endpoint is immutable and the returned scope is caller-owned.

```go
// PublicBinding returns copied noncredential routing/identity evidence for
// permanent higher-level custody bindings. It performs no RPC or financial action.
// The endpoint is immutable and the returned scope is caller-owned.
func (w *CoreWallet) PublicBinding() (rpc.Endpoint, map[string]any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="newcorewallet"></a>

## NewCoreWallet

```go
func NewCoreWallet(client *rpc.Client, journal *Journal) (*CoreWallet, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="walletoperation"></a>

## WalletOperation

WalletOperation's zero value cannot mutate a wallet or issue an address.

```go
type WalletOperation struct {
	Authorize   bool
	OperationID string
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-forwallet"></a>

## *CoreWallet.ForWallet

ForWallet returns a borrowed shared-transport scope. The returned child RPC
lifetime is bounded by its root owner; it creates no new background resource.

```go
// ForWallet returns a borrowed shared-transport scope. The returned child RPC
// lifetime is bounded by its root owner; it creates no new background resource.
func (w *CoreWallet) ForWallet(name string) (*CoreWallet, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-close"></a>

## *CoreWallet.Close

Close releases an owned child scope; borrowed root resources remain the explicit
application owner's responsibility. Closing during dispatch preserves ambiguity.

```go
// Close releases an owned child scope; borrowed root resources remain the explicit
// application owner's responsibility. Closing during dispatch preserves ambiguity.
func (w *CoreWallet) Close() error
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="walletinventory"></a>

## WalletInventory

```go
type WalletInventory struct {
	Loaded    []string
	Directory []any
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-inventory"></a>

## *CoreWallet.Inventory

```go
func (w *CoreWallet) Inventory(ctx context.Context) (WalletInventory, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-create"></a>

## *CoreWallet.Create

```go
func (w *CoreWallet) Create(ctx context.Context, name, passphrase string, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-load"></a>

## *CoreWallet.Load

```go
func (w *CoreWallet) Load(ctx context.Context, name string, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-unload"></a>

## *CoreWallet.Unload

```go
func (w *CoreWallet) Unload(ctx context.Context, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-info"></a>

## *CoreWallet.Info

```go
func (w *CoreWallet) Info(ctx context.Context) (rpc.WalletInfo, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-readiness"></a>

## *CoreWallet.Readiness

```go
func (w *CoreWallet) Readiness(ctx context.Context, mercaweave bool) (WalletReadiness, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-capabilities"></a>

## *CoreWallet.Capabilities

```go
func (w *CoreWallet) Capabilities(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="walletbalances"></a>

## WalletBalances

```go
type WalletBalances struct {
	Available                                        bool
	Confirmed, Trusted, UnconfirmedPending, Immature *amounts.Amount
	ObservedTip                                      *BlockHash
	Reason                                           string
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-balances"></a>

## *CoreWallet.Balances

```go
func (w *CoreWallet) Balances(ctx context.Context) (WalletBalances, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="receiveoptions"></a>

## ReceiveOptions

```go
type ReceiveOptions struct {
	WalletOperation
	Label      string
	MercaWeave bool
	Account    uint32
	Purpose    string
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-receive"></a>

## *CoreWallet.Receive

```go
func (w *CoreWallet) Receive(ctx context.Context, o ReceiveOptions) (addresses.Address, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-addressinfo"></a>

## *CoreWallet.AddressInfo

```go
func (w *CoreWallet) AddressInfo(ctx context.Context, a addresses.Address) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="wallethistoryentry"></a>

## WalletHistoryEntry

```go
type WalletHistoryEntry struct {
	ID            TransactionID
	Amount        amounts.SignedAmount
	Confirmations Confirmations
	Category      string
	additional    map[string]any
}
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="wallethistoryentry-additionalfields"></a>

## WalletHistoryEntry.AdditionalFields

```go
func (e WalletHistoryEntry) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-history"></a>

## *CoreWallet.History

```go
func (w *CoreWallet) History(ctx context.Context, count, skip int) ([]WalletHistoryEntry, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-lock"></a>

## *CoreWallet.Lock

```go
func (w *CoreWallet) Lock(ctx context.Context, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-unlock"></a>

## *CoreWallet.Unlock

```go
func (w *CoreWallet) Unlock(ctx context.Context, passphrase string, seconds uint32, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-backup"></a>

## *CoreWallet.Backup

```go
func (w *CoreWallet) Backup(ctx context.Context, nodePath string, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-restore"></a>

## *CoreWallet.Restore

```go
func (w *CoreWallet) Restore(ctx context.Context, name, nodePath string, issuedRangesReconciled bool, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-rescan"></a>

## *CoreWallet.Rescan

```go
func (w *CoreWallet) Rescan(ctx context.Context, start uint32, stop *uint32, readinessTimeout time.Duration, o WalletOperation) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-scanprogress"></a>

## *CoreWallet.ScanProgress

```go
func (w *CoreWallet) ScanProgress(ctx context.Context) (rpc.Field[any], error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-abortrescan"></a>

## *CoreWallet.AbortRescan

```go
func (w *CoreWallet) AbortRescan(ctx context.Context, o WalletOperation) (any, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="corewallet-receivereceipt"></a>

## *CoreWallet.ReceiveReceipt

ReceiveReceipt recovers only the original durable issuance result. A current
Core ownership/script observation is required before resolving an uncertain
issuance; this never asks Core to issue another address.

```go
// ReceiveReceipt recovers only the original durable issuance result. A current
// Core ownership/script observation is required before resolving an uncertain
// issuance; this never asks Core to issue another address.
func (w *CoreWallet) ReceiveReceipt(ctx context.Context, id string) (addresses.Address, error)
```

[Source](../../../sdk/go/transactions/core_wallet.go)

<a id="hash256"></a>

## Hash256

Identifier aliases preserve the transaction API while allowing RPC models and
blockchain queries to share types without a transport/transaction import cycle.

```go
type Hash256 = identifiers.Hash256
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="transactionid"></a>

## TransactionID

```go
type TransactionID = identifiers.TransactionID
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="witnesstransactionid"></a>

## WitnessTransactionID

```go
type WitnessTransactionID = identifiers.WitnessTransactionID
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="blockhash"></a>

## BlockHash

```go
type BlockHash = identifiers.BlockHash
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="outpoint"></a>

## Outpoint

```go
type Outpoint = identifiers.Outpoint
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="blockheight"></a>

## BlockHeight

```go
type BlockHeight = identifiers.BlockHeight
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="confirmations"></a>

## Confirmations

```go
type Confirmations = identifiers.Confirmations
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="parsehash256"></a>

## ParseHash256

```go
func ParseHash256(text string) (Hash256, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="parsetransactionid"></a>

## ParseTransactionID

```go
func ParseTransactionID(text string) (TransactionID, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="parsewitnesstransactionid"></a>

## ParseWitnessTransactionID

```go
func ParseWitnessTransactionID(text string) (WitnessTransactionID, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="parseblockhash"></a>

## ParseBlockHash

```go
func ParseBlockHash(text string) (BlockHash, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="parseoutpoint"></a>

## ParseOutpoint

```go
func ParseOutpoint(text string) (Outpoint, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

<a id="newblockheight"></a>

## NewBlockHeight

```go
func NewBlockHeight(height int64) (BlockHeight, error)
```

[Source](../../../sdk/go/transactions/identifiers.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="resourceoptions"></a>

## ResourceOptions

ResourceOptions and TransactionResources use the shared immutable wire budget.

```go
type ResourceOptions = wire.ResourceOptions
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="transactionresources"></a>

## TransactionResources

```go
type TransactionResources = wire.TransactionResources
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="newtransactionresources"></a>

## NewTransactionResources

```go
func NewTransactionResources(options ResourceOptions) (TransactionResources, error)
```

[Source](../../../sdk/go/transactions/independent.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="preparedstandard"></a>

## PreparedStandard

PreparedStandard is an immutable ordered container and exact signed-size
estimate. It contains no signature or permission to spend. Repeated recipient
addresses remain distinct, with independently mapped output positions.

```go
type PreparedStandard struct {
	profile     network.Parameters
	transaction wire.Transaction
	recipients  []int
	change      *int
	metrics     amounts.FeeSize
	cost        int64
}
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-network"></a>

## PreparedStandard.Network

```go
func (p PreparedStandard) Network() network.Parameters
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-transaction"></a>

## PreparedStandard.Transaction

```go
func (p PreparedStandard) Transaction() wire.Transaction
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-recipientindexes"></a>

## PreparedStandard.RecipientIndexes

```go
func (p PreparedStandard) RecipientIndexes() []int
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-changeindex"></a>

## PreparedStandard.ChangeIndex

```go
func (p PreparedStandard) ChangeIndex() *int
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-estimatedsignedmetrics"></a>

## PreparedStandard.EstimatedSignedMetrics

```go
func (p PreparedStandard) EstimatedSignedMetrics() amounts.FeeSize
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="preparedstandard-verificationcost"></a>

## PreparedStandard.VerificationCost

```go
func (p PreparedStandard) VerificationCost() int64
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="constructstandardoptions"></a>

## ConstructStandardOptions

ConstructStandardOptions contains only copied public transaction parameters.
ChangePosition nil appends change. A position without change is invalid.

```go
type ConstructStandardOptions struct {
	Change         *wire.Recipient
	ChangePosition *int
	Locktime       uint32
	Resources      TransactionResources
}
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="constructstandard"></a>

## ConstructStandard

```go
func ConstructStandard(profile network.Parameters, inputs []wire.Input, recipients []wire.Recipient, options ConstructStandardOptions) (PreparedStandard, error)
```

[Source](../../../sdk/go/transactions/independent.go)

<a id="journalpolicy"></a>

## JournalPolicy

JournalPolicy specifies local provisioning limits separately from spending
policy. There is no default lifetime operation ceiling or eviction policy.

```go
type JournalPolicy struct {
	WarningUsedPercent, CriticalUsedPercent int
	MaximumOperations                       *int64
	MaximumDatabaseBytes                    int64
	MinimumFreeBytes                        uint64
	BusyMilliseconds, CacheKiB              int
	Timeout                                 time.Duration
}
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal"></a>

## Journal

Journal owns a dedicated private local SQLite schema4 database. It retains
permanent claims and original submission evidence. Close prevents new leases
and waits for already accepted financial operations to persist their outcomes.
Zero is closed. SQLite/ACL qualification currently requires Linux and cgo.

```go
type Journal struct {
	done                 chan struct{}
	closeError           error
	maximumDatabaseBytes int64
	minimumFreeBytes     uint64
	warning, critical    int
	mu                   sync.Mutex
	closing              bool
	active               sync.WaitGroup
	db                   *sqlite.DB
	maximumOperations    *int64
}
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="newjournal"></a>

## NewJournal

```go
func NewJournal(ctx context.Context, path string, policy JournalPolicy) (*Journal, error)
```

[Source](../../../sdk/go/transactions/journal.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="journal-close"></a>

## *Journal.Close

```go
func (j *Journal) Close() error
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-string"></a>

## *Journal.String

```go
func (j *Journal) String() string
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-gostring"></a>

## *Journal.GoString

```go
func (j *Journal) GoString() string
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journalrecord"></a>

## JournalRecord

JournalRecord returns explicit original evidence only through Evidence().
Ordinary formatting redacts all contents and operation identifiers.

```go
type JournalRecord struct {
	ID, Kind, Digest, State string
	payload                 map[string]any
}
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journalrecord-evidence"></a>

## JournalRecord.Evidence

```go
func (r JournalRecord) Evidence() map[string]any
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journalrecord-string"></a>

## JournalRecord.String

```go
func (r JournalRecord) String() string
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journalrecord-gostring"></a>

## JournalRecord.GoString

```go
func (r JournalRecord) GoString() string
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-evidence"></a>

## *Journal.Evidence

```go
func (j *Journal) Evidence(ctx context.Context, operationID string) (*JournalRecord, error)
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-hasunresolved"></a>

## *Journal.HasUnresolved

```go
func (j *Journal) HasUnresolved(ctx context.Context) (bool, error)
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-hasrecoveryscope"></a>

## *Journal.HasRecoveryScope

```go
func (j *Journal) HasRecoveryScope(ctx context.Context, scope map[string]any) (bool, error)
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journalstoragestatus"></a>

## JournalStorageStatus

```go
type JournalStorageStatus struct {
	SchemaVersion             int
	Status                    string
	UsedPercent               int64
	Operations, DatabaseBytes int64
	MaximumOperations         *int64
	MaximumDatabaseBytes      *int64
	FilesystemFreeBytes       uint64
	Unresolved                bool
	Retention                 string
}
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="journal-storagestatus"></a>

## *Journal.StorageStatus

```go
func (j *Journal) StorageStatus(ctx context.Context) (JournalStorageStatus, error)
```

[Source](../../../sdk/go/transactions/journal.go)

<a id="ownedjournal"></a>

## OwnedJournal

OwnedJournal is a sealed SDK implementation bridge. External applications
cannot create the required internal permit. Its zero value is closed. Close
drains scope calls and releases the journal lease; aliases share ownership.

```go
type OwnedJournal struct{ state *ownedJournalState }
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="journal-leaseowned"></a>

## *Journal.LeaseOwned

```go
func (j *Journal) LeaseOwned(permit journalaccess.Permit) (*OwnedJournal, error)
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-close"></a>

## *OwnedJournal.Close

```go
func (o *OwnedJournal) Close() error
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-prepare"></a>

## *OwnedJournal.Prepare

```go
func (o *OwnedJournal) Prepare(ctx context.Context, id, kind string, evidence map[string]any) error
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-record"></a>

## *OwnedJournal.Record

```go
func (o *OwnedJournal) Record(ctx context.Context, id, state string) error
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-evidence"></a>

## *OwnedJournal.Evidence

```go
func (o *OwnedJournal) Evidence(ctx context.Context, id string) (*JournalRecord, error)
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-reconcilebroadcast"></a>

## *OwnedJournal.ReconcileBroadcast

```go
func (o *OwnedJournal) ReconcileBroadcast(ctx context.Context, id string) error
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-reconcileaddress"></a>

## *OwnedJournal.ReconcileAddress

ReconcileAddress records reconciliation by a sealed SDK controller only after
it independently verifies original permanent issuance identity and current
Core ownership. This cannot dispatch another issuance or grant financial RPC
authority. The underlying journal checks the exact original scope and method.

```go
// ReconcileAddress records reconciliation by a sealed SDK controller only after
// it independently verifies original permanent issuance identity and current
// Core ownership. This cannot dispatch another issuance or grant financial RPC
// authority. The underlying journal checks the exact original scope and method.
func (o *OwnedJournal) ReconcileAddress(ctx context.Context, id string, scope map[string]any, method string) error
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="ownedjournal-string"></a>

## *OwnedJournal.String

```go
func (o *OwnedJournal) String() string
```

[Source](../../../sdk/go/transactions/journal_owned.go)

<a id="journal-resultevidence"></a>

## *Journal.ResultEvidence

ResultEvidence explicitly exports a copy of original completed signing or PSBT
bytes. It remains available after cancellation, Close/reopen or reconciliation.
Presence establishes recorded evidence, never transaction acceptance or finality.

```go
// ResultEvidence explicitly exports a copy of original completed signing or PSBT
// bytes. It remains available after cancellation, Close/reopen or reconciliation.
// Presence establishes recorded evidence, never transaction acceptance or finality.
func (j *Journal) ResultEvidence(ctx context.Context, id string) (map[string]any, error)
```

[Source](../../../sdk/go/transactions/journal_results.go)

<a id="snapshotoptions"></a>

## SnapshotOptions

SnapshotOptions bounds a consistent private offline journal copy. Zero selects
a 1 GiB limit, 128 pages per copy step and 64 MiB free-space reserve.

```go
type SnapshotOptions = sqlite.SnapshotOptions
```

[Source](../../../sdk/go/transactions/journal_snapshot.go)

<a id="journal-snapshot"></a>

## *Journal.Snapshot

Snapshot creates a new private offline evidence file. It drains already
accepted journal work and copies through the qualified SQLite engine; the
caller must protect this financial metadata. This does not authorize spending.

```go
// Snapshot creates a new private offline evidence file. It drains already
// accepted journal work and copies through the qualified SQLite engine; the
// caller must protect this financial metadata. This does not authorize spending.
func (j *Journal) Snapshot(ctx context.Context, destination string, options SnapshotOptions) error
```

[Source](../../../sdk/go/transactions/journal_snapshot.go)

<a id="verifyorderedoutputs"></a>

## VerifyOrderedOutputs

VerifyOrderedOutputs returns one independently mapped index per original
recipient, including repeated destinations. It validates identity/accounting;
cryptographic verification, policy acceptance and submission remain separate.

```go
// VerifyOrderedOutputs returns one independently mapped index per original
// recipient, including repeated destinations. It validates identity/accounting;
// cryptographic verification, policy acceptance and submission remain separate.
func VerifyOrderedOutputs(transaction Transaction, recipients []Recipient, funded FundedTransaction, change addresses.Address, limits amounts.FeeLimits) ([]uint32, error)
```

[Source](../../../sdk/go/transactions/ordered.go)

<a id="walletreadiness"></a>

## WalletReadiness

WalletReadiness keeps independent evidence gates explicit. A zero value is not
ready. Missing booleans are unknown, never inferred false or financially ready.

```go
type WalletReadiness struct {
	Ready       bool
	Reasons     []string
	ObservedTip *BlockHash
}
```

[Source](../../../sdk/go/transactions/readiness.go)

<a id="evaluatewalletreadiness"></a>

## EvaluateWalletReadiness

```go
func EvaluateWalletReadiness(chain, wallet map[string]any, mercaweave bool) WalletReadiness
```

[Source](../../../sdk/go/transactions/readiness.go)

<a id="requirewalletready"></a>

## RequireWalletReady

```go
func RequireWalletReady(ctx context.Context, client *rpc.Client, mercaweave bool) (WalletReadiness, error)
```

[Source](../../../sdk/go/transactions/readiness.go)

<a id="maxrawbytes"></a>

## MaxRawBytes

```go
const MaxRawBytes = wire.MaxRawBytes
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="state"></a>

## State

```go
type State = wire.State
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="draft"></a>

## Draft

```go
const Draft = wire.Draft
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="funded"></a>

## Funded

```go
const Funded = wire.Funded
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="signed"></a>

## Signed

```go
const Signed = wire.Signed
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="locallyvalidated"></a>

## LocallyValidated

```go
const LocallyValidated = wire.LocallyValidated
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="broadcastsubmitted"></a>

## BroadcastSubmitted

```go
const BroadcastSubmitted = wire.BroadcastSubmitted
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="mempoolobserved"></a>

## MempoolObserved

```go
const MempoolObserved = wire.MempoolObserved
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="confirmed"></a>

## Confirmed

```go
const Confirmed = wire.Confirmed
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="confirmationrequirementmet"></a>

## ConfirmationRequirementMet

```go
const ConfirmationRequirementMet = wire.ConfirmationRequirementMet
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="rejected"></a>

## Rejected

```go
const Rejected = wire.Rejected
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="ambiguous"></a>

## Ambiguous

```go
const Ambiguous = wire.Ambiguous
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="conflicted"></a>

## Conflicted

```go
const Conflicted = wire.Conflicted
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="replaced"></a>

## Replaced

```go
const Replaced = wire.Replaced
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="evicted"></a>

## Evicted

```go
const Evicted = wire.Evicted
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="reorganized"></a>

## Reorganized

```go
const Reorganized = wire.Reorganized
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown = wire.Unknown
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="input"></a>

## Input

```go
type Input = wire.Input
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="recipient"></a>

## Recipient

```go
type Recipient = wire.Recipient
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="output"></a>

## Output

```go
type Output = wire.Output
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="spentoutput"></a>

## SpentOutput

```go
type SpentOutput = wire.SpentOutput
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="transaction"></a>

## Transaction

```go
type Transaction = wire.Transaction
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="limits"></a>

## Limits

```go
type Limits = wire.Limits
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="wirereader"></a>

## WireReader

```go
type WireReader = wire.Reader
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="compact"></a>

## Compact

```go
func Compact(n uint64) []byte
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="vector"></a>

## Vector

```go
func Vector(raw []byte) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="newinput"></a>

## NewInput

```go
func NewInput(point Outpoint, sequence uint32, script []byte, witness [][]byte) (Input, error)
```

[Source](../../../sdk/go/transactions/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newrecipient"></a>

## NewRecipient

```go
func NewRecipient(address addresses.Address, amount amounts.Amount) (Recipient, error)
```

[Source](../../../sdk/go/transactions/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newoutput"></a>

## NewOutput

```go
func NewOutput(index uint32, amount amounts.Amount, script []byte) (Output, error)
```

[Source](../../../sdk/go/transactions/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newspentoutput"></a>

## NewSpentOutput

```go
func NewSpentOutput(point Outpoint, amount amounts.Amount, script []byte, tip *BlockHash) (SpentOutput, error)
```

[Source](../../../sdk/go/transactions/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newwirereader"></a>

## NewWireReader

```go
func NewWireReader(raw []byte, maximum int) (*WireReader, error)
```

[Source](../../../sdk/go/transactions/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="encode"></a>

## Encode

```go
func Encode(version uint32, inputs []Input, outputs []Output, locktime uint32, witnesses [][][]byte, maximum int) ([]byte, []byte, error)
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="decode"></a>

## Decode

```go
func Decode(raw []byte, limits Limits) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="serialize"></a>

## Serialize

```go
func Serialize(transaction Transaction, witnesses [][][]byte, maximum int) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="unsigned"></a>

## Unsigned

```go
func Unsigned(params network.Parameters, inputs []Input, recipients []Recipient, locktime uint32) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire.go)

<a id="fromrpc"></a>

## FromRPC

```go
func FromRPC(value any, raw []byte) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire.go)
