# Package blockchain

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="chainobservation"></a>

## ChainObservation

ChainObservation is a caller-owned bounded snapshot, not an atomic node view.

```go
type ChainObservation struct {
	observed                         bool
	BestBlockHash                    id.BlockHash
	Height, Headers                  int64
	InitialBlockDownload             bool
	VerificationProgress, Difficulty rpc.ExactNumber
	Chainwork                        id.Hash256
	Pruned                           bool
	PruneHeight                      *int64
}
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="chainobservation-synchronized"></a>

## ChainObservation.Synchronized

```go
func (o ChainObservation) Synchronized() bool
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="confirmationobservation"></a>

## ConfirmationObservation

ConfirmationObservation explicitly records multi-call chain anchoring; Atomic
remains false. Ordinary confirmation policy is not a guarantee of finality.

```go
type ConfirmationObservation struct {
	BlockHash     id.BlockHash
	BlockHeight   int64
	TipHash       id.BlockHash
	TipHeight     int64
	Active        bool
	Confirmations int64
	Source        string
	Atomic        bool
}
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="historicalavailability"></a>

## HistoricalAvailability

```go
type HistoricalAvailability string
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="pruned"></a>

## Pruned

```go
const Pruned HistoricalAvailability = "PRUNED"
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="notdownloaded"></a>

## NotDownloaded

```go
const NotDownloaded HistoricalAvailability = "NOT_DOWNLOADED"
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown HistoricalAvailability = "UNKNOWN"
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="bodyexpected"></a>

## BodyExpected

```go
const BodyExpected HistoricalAvailability = "BODY_EXPECTED"
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="decodedblock"></a>

## DecodedBlock

```go
type DecodedBlock struct {
	Hash                  id.BlockHash
	Height, Confirmations int64
	transactions          []any
	additional            map[string]any
}
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="decodedblock-transactions"></a>

## DecodedBlock.Transactions

```go
func (b DecodedBlock) Transactions() []any
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="decodedblock-additionalfields"></a>

## DecodedBlock.AdditionalFields

```go
func (b DecodedBlock) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="parsedecodedblock"></a>

## ParseDecodedBlock

```go
func ParseDecodedBlock(value any) (DecodedBlock, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="emissioninfo"></a>

## EmissionInfo

```go
type EmissionInfo struct {
	Height         int64
	BestBlockHash  id.BlockHash
	Phase          string
	CurrentSubsidy *amounts.Amount
	NextHeight     int64
	NextSubsidy    amounts.Amount
	additional     map[string]any
}
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="emissioninfo-additionalfields"></a>

## EmissionInfo.AdditionalFields

```go
func (e EmissionInfo) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="parseemissioninfo"></a>

## ParseEmissionInfo

```go
func ParseEmissionInfo(value any) (EmissionInfo, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client"></a>

## Client

Client requires an explicitly selected root RPC client and starts no workers.
Its zero value is invalid. It borrows the RPC client; Close belongs to its owner.

```go
type Client struct {
	rpc   *rpc.Client
	typed *rpc.TypedClient
}
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="new"></a>

## New

```go
func New(client *rpc.Client) (*Client, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-info"></a>

## *Client.Info

```go
func (c *Client) Info(ctx context.Context) (rpc.ChainInfo, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-height"></a>

## *Client.Height

```go
func (c *Client) Height(ctx context.Context) (int64, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-bestblockhash"></a>

## *Client.BestBlockHash

```go
func (c *Client) BestBlockHash(ctx context.Context) (id.BlockHash, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-blockhash"></a>

## *Client.BlockHash

```go
func (c *Client) BlockHash(ctx context.Context, h int64) (id.BlockHash, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-header"></a>

## *Client.Header

```go
func (c *Client) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-networkinfo"></a>

## *Client.NetworkInfo

```go
func (c *Client) NetworkInfo(ctx context.Context) (rpc.NetworkInfo, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-observation"></a>

## *Client.Observation

```go
func (c *Client) Observation(ctx context.Context) (ChainObservation, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-historicalavailability"></a>

## *Client.HistoricalAvailability

```go
func (c *Client) HistoricalAvailability(ctx context.Context, h int64) (HistoricalAvailability, ChainObservation, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-rawblock"></a>

## *Client.RawBlock

```go
func (c *Client) RawBlock(ctx context.Context, hash id.BlockHash) ([]byte, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-block"></a>

## *Client.Block

```go
func (c *Client) Block(ctx context.Context, hash id.BlockHash, verbosity int) (DecodedBlock, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-blockstatistics"></a>

## *Client.BlockStatistics

```go
func (c *Client) BlockStatistics(ctx context.Context, hash id.BlockHash, fields []string) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-confirmations"></a>

## *Client.Confirmations

```go
func (c *Client) Confirmations(ctx context.Context, hash id.BlockHash) (ConfirmationObservation, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-isactive"></a>

## *Client.IsActive

```go
func (c *Client) IsActive(ctx context.Context, hash id.BlockHash) (bool, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-difficulty"></a>

## *Client.Difficulty

```go
func (c *Client) Difficulty(ctx context.Context) (rpc.ExactNumber, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-chainwork"></a>

## *Client.Chainwork

```go
func (c *Client) Chainwork(ctx context.Context) (*big.Int, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-mempool"></a>

## *Client.Mempool

```go
func (c *Client) Mempool(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-mining"></a>

## *Client.Mining

```go
func (c *Client) Mining(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-activations"></a>

## *Client.Activations

```go
func (c *Client) Activations(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-emission"></a>

## *Client.Emission

```go
func (c *Client) Emission(ctx context.Context) (EmissionInfo, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-peers"></a>

## *Client.Peers

```go
func (c *Client) Peers(ctx context.Context) ([]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-capacity"></a>

## *Client.Capacity

```go
func (c *Client) Capacity(h int64) (int64, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-nativeactivations"></a>

## *Client.NativeActivations

```go
func (c *Client) NativeActivations(h int64) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="client-blockhashes"></a>

## *Client.BlockHashes

BlockHashes performs bounded client-side iteration with a checked anchor. It
invents no server pagination and stops on cancellation or changed chain context.

```go
// BlockHashes performs bounded client-side iteration with a checked anchor. It
// invents no server pagination and stops on cancellation or changed chain context.
func (c *Client) BlockHashes(ctx context.Context, start, stop int64, maximum int) ([]struct {
	Height int64
	Hash   id.BlockHash
}, error)
```

[Source](../../../sdk/go/blockchain/blockchain.go)

<a id="utxostate"></a>

## UTXOState

```go
type UTXOState string
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="unspent"></a>

## Unspent

```go
const Unspent UTXOState = "UNSPENT"
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="spent"></a>

## Spent

```go
const Spent UTXOState = "SPENT"
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="unknownutxo"></a>

## UnknownUTXO

```go
const UnknownUTXO UTXOState = "UNKNOWN"
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="inconsistent"></a>

## Inconsistent

```go
const Inconsistent UTXOState = "INCONSISTENT"
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="observationstate"></a>

## ObservationState

```go
func ObservationState(found *bool, spentEvidence bool) UTXOState
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="coinbasemature"></a>

## CoinbaseMature

```go
func CoinbaseMature(created, candidate int64) (bool, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoobservation"></a>

## UTXOObservation

UTXOObservation records unknown amount/script separately from a known zero.
A missing gettxout response does not establish that an output was spent.

```go
type UTXOObservation struct {
	Outpoint      id.Outpoint
	State         UTXOState
	BestBlockHash id.BlockHash
	Amount        *amounts.Amount
	Confirmations *int64
	Coinbase      *bool
	Script        *addresses.ScriptPubKey
	Source        string
}
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoobservation-mature"></a>

## UTXOObservation.Mature

```go
func (o UTXOObservation) Mature() *bool
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="walletutxo"></a>

## WalletUTXO

```go
type WalletUTXO struct {
	Outpoint                  id.Outpoint
	Amount                    amounts.Amount
	Confirmations             int64
	Script                    addresses.ScriptPubKey
	Spendable, Solvable, Safe bool
	Observation               UTXOObservation
	Locked, WalletEligible    bool
	additional                map[string]any
}
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="walletutxo-eligible"></a>

## WalletUTXO.Eligible

```go
func (w WalletUTXO) Eligible() bool
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="walletutxo-additionalfields"></a>

## WalletUTXO.AdditionalFields

```go
func (w WalletUTXO) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="walletcandidates"></a>

## WalletCandidates

```go
type WalletCandidates struct {
	Outputs        []WalletUTXO
	Complete       bool
	MaximumOutputs int
}
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxooptions"></a>

## UTXOOptions

UTXOOptions limits a single current observation, not lifetime financial history.
Zero selects minimum1/maximum9999999 confirmations and100outputs.

```go
type UTXOOptions struct {
	MinimumConfirmations, MaximumConfirmations *int64
	MaximumOutputs                             int
	IncludeImmature, EligibleOnly              bool
	Addresses                                  []addresses.Address
}
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient"></a>

## UTXOClient

```go
type UTXOClient struct {
	rpc   *rpc.Client
	typed *rpc.TypedClient
}
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="newutxo"></a>

## NewUTXO

```go
func NewUTXO(client *rpc.Client) (*UTXOClient, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="utxoclient-lookup"></a>

## *UTXOClient.Lookup

```go
func (c *UTXOClient) Lookup(ctx context.Context, point id.Outpoint, includeMempool bool) (UTXOObservation, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-walletlocks"></a>

## *UTXOClient.WalletLocks

```go
func (c *UTXOClient) WalletLocks(ctx context.Context) ([]id.Outpoint, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-walletcandidates"></a>

## *UTXOClient.WalletCandidates

```go
func (c *UTXOClient) WalletCandidates(ctx context.Context, options UTXOOptions) (WalletCandidates, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-walletunspent"></a>

## *UTXOClient.WalletUnspent

```go
func (c *UTXOClient) WalletUnspent(ctx context.Context, options UTXOOptions) ([]WalletUTXO, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-setinfo"></a>

## *UTXOClient.SetInfo

```go
func (c *UTXOClient) SetInfo(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-scanaddresses"></a>

## *UTXOClient.ScanAddresses

```go
func (c *UTXOClient) ScanAddresses(ctx context.Context, values []addresses.Address, authorize bool, maximumOutputs int) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-scanstatus"></a>

## *UTXOClient.ScanStatus

```go
func (c *UTXOClient) ScanStatus(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="utxoclient-abortscan"></a>

## *UTXOClient.AbortScan

```go
func (c *UTXOClient) AbortScan(ctx context.Context, authorize bool) (bool, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)

<a id="observedtotal"></a>

## ObservedTotal

```go
func ObservedTotal(values []WalletUTXO) (amounts.Amount, error)
```

[Source](../../../sdk/go/blockchain/utxo.go)
