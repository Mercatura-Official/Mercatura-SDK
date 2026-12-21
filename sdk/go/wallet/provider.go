// SPDX-License-Identifier: MIT
package wallet

import (
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"strings"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// ProviderPolicy bounds each response and observation; it sets no lifetime limit.
// Zero fields select 16 headers, 128 maximum headers and 100000 block transactions.
type ProviderPolicy struct {
	HeaderBatch, MaximumHeaderBatch, MaximumBlockTransactions int
	MaximumRPCBytes                                           int64
}

func (p ProviderPolicy) normalized() (ProviderPolicy, error) {
	if p.MaximumRPCBytes == 0 {
		p.MaximumRPCBytes = 67108864
	}
	if p.HeaderBatch == 0 {
		p.HeaderBatch = 16
	}
	if p.MaximumHeaderBatch == 0 {
		p.MaximumHeaderBatch = 128
	}
	if p.MaximumBlockTransactions == 0 {
		p.MaximumBlockTransactions = 100000
	}
	if p.HeaderBatch < 1 || p.HeaderBatch > p.MaximumHeaderBatch || p.MaximumHeaderBatch > 1024 || p.MaximumBlockTransactions < 1 || p.MaximumBlockTransactions > 1000000 || p.MaximumRPCBytes < 1024 || p.MaximumRPCBytes > 1073741824 {
		return p, walletError(sdk.INVALID_PARAMETER)
	}
	return p, nil
}

// ProviderStatus is public node evidence. It never establishes wallet readiness.
type ProviderStatus struct {
	Network                          network.Parameters
	Height                           int64
	BlockHash                        id.BlockHash
	Synchronized, Pruned             bool
	AvailableFromHeight, CoreVersion int64
}

func (s ProviderStatus) FinanciallyReady() bool { return false }
func (s ProviderStatus) CanScanFrom(height int64) bool {
	return s.Network.Valid() && height >= 0 && height <= 2147483647 && s.Synchronized && s.AvailableFromHeight <= height && height <= s.Height+1
}

type BlockCursor struct {
	Network   network.Parameters
	Height    int64
	BlockHash id.BlockHash
}
type HeaderPage struct {
	Headers               []rpc.BlockHeader
	Cursor, ObservedTip   BlockCursor
	CompleteAtObservedTip bool
}
type Availability string

const (
	Present Availability = "PRESENT"
	Unknown Availability = "UNKNOWN"
	Absent  Availability = "ABSENT"
)

// TransactionEvidence preserves unknown availability, including pruned Core data.
type TransactionEvidence struct {
	Availability Availability
	Transaction  wire.Transaction
	Reason       string
}
type PreviousOutputEvidence struct {
	Availability Availability
	Output       wire.Output
	Transaction  wire.Transaction
	Reason       string
}
type MempoolSnapshot struct {
	NodeSequence   uint64
	TransactionIDs []id.TransactionID
	Fingerprint    string
	TipHash        id.BlockHash
}

// BlockchainProvider is a read-only, explicitly configured trusted data boundary.
// An implementation must verify network identity and preserve unavailable evidence.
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

// BlockData owns one bounded RPC block response. Individual transactions decode
// lazily; callers should release each block before traversing the next one.
type BlockData struct {
	header       rpc.BlockHeader
	transactions []any
}

func (b BlockData) Header() rpc.BlockHeader { return copiedBlockHeader(b.header) }
func copiedBlockHeader(h rpc.BlockHeader) rpc.BlockHeader {
	if h.Previous != nil {
		v := *h.Previous
		h.Previous = &v
	}
	if h.Next != nil {
		v := *h.Next
		h.Next = &v
	}
	return h
}
func (b BlockData) TransactionCount() int { return len(b.transactions) }
func (b BlockData) Transaction(index int) (wire.Transaction, error) {
	if index < 0 || index >= len(b.transactions) {
		return wire.Transaction{}, walletError(sdk.INVALID_PARAMETER)
	}
	return providerTransaction(b.transactions[index])
}

// CoreBlockchainProvider borrows a root RPC client. It starts no workers and
// provides no signing or broadcast channel. Its zero value is invalid.
type CoreBlockchainProvider struct {
	client  *rpc.Client
	typed   *rpc.TypedClient
	utxo    *blockchain.UTXOClient
	network network.Parameters
	policy  ProviderPolicy
}

func NewCoreBlockchainProvider(client *rpc.Client, profile network.Parameters, policy ProviderPolicy) (*CoreBlockchainProvider, error) {
	if client == nil || client.Endpoint().Wallet() != "" || client.State() == rpc.Closed || !profile.Valid() || !profile.Equal(client.Endpoint().Network()) {
		return nil, walletError(sdk.NETWORK_MISMATCH)
	}
	p, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	if client.ResponseLimit() > p.MaximumRPCBytes {
		return nil, walletError(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED)
	}
	t, e := rpc.NewTyped(client)
	if e != nil {
		return nil, e
	}
	u, e := blockchain.NewUTXO(client)
	if e != nil {
		return nil, e
	}
	return &CoreBlockchainProvider{client, t, u, profile, p}, nil
}
func (p *CoreBlockchainProvider) Network() network.Parameters {
	if p == nil {
		return network.Parameters{}
	}
	return p.network
}
func (p *CoreBlockchainProvider) check(ctx context.Context) error {
	if ctx == nil || p == nil || p.client == nil || !p.network.Valid() {
		return walletError(sdk.INVALID_CONFIGURATION)
	}
	if p.client.ResponseLimit() > p.policy.MaximumRPCBytes {
		return walletError(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED)
	}
	if p.client.Endpoint().Wallet() != "" || !p.client.Endpoint().Network().Equal(p.network) {
		return walletError(sdk.NETWORK_MISMATCH)
	}
	return nil
}
func (p *CoreBlockchainProvider) Status(ctx context.Context) (ProviderStatus, error) {
	var status ProviderStatus
	if e := p.check(ctx); e != nil {
		return status, e
	}
	chain, e := p.typed.ChainInfo(ctx)
	if e != nil {
		return status, e
	}
	node, e := p.typed.NetworkInfo(ctx)
	if e != nil {
		return status, e
	}
	genesis, e := p.BlockHash(ctx, 0)
	if e != nil {
		return status, e
	}
	var challenge []byte
	if p.network.ExpectedSignetChallenge() != nil {
		s, ok := chain.AdditionalFields()["signet_challenge"].(string)
		if !ok || len(s) > 20000 {
			return status, walletError(sdk.NETWORK_MISMATCH)
		}
		challenge, e = hex.DecodeString(s)
		if e != nil {
			return status, walletError(sdk.NETWORK_MISMATCH)
		}
	}
	if e = p.network.VerifyIdentity(chain.Chain, genesis.String(), challenge); e != nil {
		return status, e
	}
	if !reference.SupportsCoreVersion(node.Version) {
		return status, walletError(sdk.UNSUPPORTED_CORE_VERSION)
	}
	if chain.Blocks > 2147483647 || chain.Headers > 2147483647 {
		return status, walletError(sdk.INVALID_RESPONSE_FIELD)
	}
	tip, e := p.BlockHash(ctx, chain.Blocks)
	if e != nil {
		return status, e
	}
	if tip != chain.BestBlockHash {
		return status, walletError(sdk.REORGANIZATION_DETECTED)
	}
	earliest := int64(0)
	if chain.Pruned {
		earliest, e = rpc.IntegerField(chain.AdditionalFields(), "pruneheight")
		if e != nil || earliest < 0 || earliest > chain.Blocks {
			return status, walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
		}
	}
	return ProviderStatus{p.network, chain.Blocks, tip, !chain.InitialBlockDownload && chain.Blocks == chain.Headers, chain.Pruned, earliest, node.Version}, nil
}
func (p *CoreBlockchainProvider) BlockHash(ctx context.Context, height int64) (id.BlockHash, error) {
	if e := p.check(ctx); e != nil {
		return id.BlockHash{}, e
	}
	return p.typed.BlockHash(ctx, height)
}
func boundedProviderHeader(h rpc.BlockHeader) (rpc.BlockHeader, error) {
	extra := h.AdditionalFields()
	if len(extra) > 64 {
		return rpc.BlockHeader{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for k, v := range extra {
		if len(k) > 64 {
			return rpc.BlockHeader{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		switch x := v.(type) {
		case nil, bool:
		case string:
			if len(x) > 1024 {
				return rpc.BlockHeader{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
		case json.Number:
			if len(x) > 1024 {
				return rpc.BlockHeader{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
		default:
			return rpc.BlockHeader{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	return h, nil
}
func (p *CoreBlockchainProvider) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error) {
	if e := p.check(ctx); e != nil {
		return rpc.BlockHeader{}, e
	}
	h, e := p.typed.BlockHeader(ctx, hash)
	if e != nil {
		return h, e
	}
	if h.Hash != hash {
		return rpc.BlockHeader{}, walletError(sdk.INVALID_RESPONSE_FIELD)
	}
	return boundedProviderHeader(h)
}
func (p *CoreBlockchainProvider) HeaderPage(ctx context.Context, cursor *BlockCursor, limit int) (HeaderPage, error) {
	var result HeaderPage
	if e := p.check(ctx); e != nil {
		return result, e
	}
	if limit == 0 {
		limit = p.policy.HeaderBatch
	}
	if limit < 1 || limit > p.policy.MaximumHeaderBatch {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	s, e := p.Status(ctx)
	if e != nil {
		return result, e
	}
	tip := BlockCursor{p.network, s.Height, s.BlockHash}
	genesis, _ := id.ParseBlockHash(p.network.GenesisHash())
	current := BlockCursor{p.network, 0, genesis}
	if cursor != nil {
		current = *cursor
	}
	if !current.Network.Equal(p.network) || current.Height < 0 || current.Height > tip.Height {
		return result, walletError(sdk.NETWORK_MISMATCH)
	}
	h, e := p.BlockHash(ctx, current.Height)
	if e != nil {
		return result, e
	}
	if h != current.BlockHash {
		return result, walletError(sdk.REORGANIZATION_DETECTED)
	}
	headers := make([]rpc.BlockHeader, 0, limit)
	for i := 0; i < limit && current.Height < tip.Height; i++ {
		hash, e := p.BlockHash(ctx, current.Height+1)
		if e != nil {
			return result, e
		}
		header, e := p.Header(ctx, hash)
		if e != nil {
			return result, e
		}
		if header.Height != current.Height+1 || header.Confirmations < 1 || header.Previous == nil || *header.Previous != current.BlockHash {
			return result, walletError(sdk.REORGANIZATION_DETECTED)
		}
		headers = append(headers, header)
		current = BlockCursor{p.network, header.Height, hash}
	}
	for _, c := range []BlockCursor{current, tip} {
		h, e := p.BlockHash(ctx, c.Height)
		if e != nil {
			return result, e
		}
		if h != c.BlockHash {
			return result, walletError(sdk.REORGANIZATION_DETECTED)
		}
	}
	return HeaderPage{headers, current, tip, current.Height == tip.Height && current.BlockHash == tip.BlockHash}, nil
}
func unavailableCore(err error) bool {
	var typed *sdk.Error
	if errors.As(err, &typed) {
		n, ok := typed.CoreRPCCode()
		return ok && (n == -1 || n == -5)
	}
	return false
}
func providerTransaction(value any) (wire.Transaction, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return wire.Transaction{}, e
	}
	raw, e := rpc.HexBytes(o["hex"], 8<<20)
	if e != nil {
		return wire.Transaction{}, e
	}
	return wire.FromRPC(value, raw)
}
func (p *CoreBlockchainProvider) Block(ctx context.Context, hash id.BlockHash) (BlockData, error) {
	if e := p.check(ctx); e != nil {
		return BlockData{}, e
	}
	v, e := p.client.Call(ctx, "getblock", []any{hash.String(), 2})
	if e != nil {
		if unavailableCore(e) {
			e = walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
		}
		return BlockData{}, e
	}
	o, e := rpc.Object(v)
	if e != nil {
		return BlockData{}, e
	}
	transactions, e := rpc.ArrayField(o, "tx")
	if e != nil {
		return BlockData{}, e
	}
	if len(transactions) < 1 || len(transactions) > p.policy.MaximumBlockTransactions {
		return BlockData{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	delete(o, "tx")
	delete(o, "coinbase_tx")
	header, e := rpc.ParseBlockHeader(o)
	if e != nil {
		return BlockData{}, e
	}
	header, e = boundedProviderHeader(header)
	if e != nil {
		return BlockData{}, e
	}
	active, e := p.BlockHash(ctx, header.Height)
	if e != nil {
		return BlockData{}, e
	}
	if header.Hash != hash || header.Confirmations < 1 || active != hash {
		return BlockData{}, walletError(sdk.REORGANIZATION_DETECTED)
	}
	return BlockData{header, transactions}, nil
}
func (p *CoreBlockchainProvider) Transaction(ctx context.Context, txid id.TransactionID, block *id.BlockHash) (TransactionEvidence, error) {
	if e := p.check(ctx); e != nil {
		return TransactionEvidence{}, e
	}
	params := []any{txid.String(), true}
	if block != nil {
		params = append(params, block.String())
	}
	v, e := p.client.Call(ctx, "getrawtransaction", params)
	if e != nil {
		if unavailableCore(e) {
			return TransactionEvidence{Availability: Unknown, Reason: "CORE_DATA_UNAVAILABLE"}, nil
		}
		return TransactionEvidence{}, e
	}
	tx, e := providerTransaction(v)
	if e != nil {
		return TransactionEvidence{}, e
	}
	if tx.ID() != txid {
		return TransactionEvidence{}, walletError(sdk.INVALID_TRANSACTION)
	}
	return TransactionEvidence{Present, tx, "CORE_RAW_TRANSACTION_VALIDATED"}, nil
}
func (p *CoreBlockchainProvider) PreviousOutput(ctx context.Context, point id.Outpoint, block *id.BlockHash) (PreviousOutputEvidence, error) {
	e, err := p.Transaction(ctx, point.Transaction, block)
	if err != nil {
		return PreviousOutputEvidence{}, err
	}
	if e.Availability != Present {
		return PreviousOutputEvidence{Availability: Unknown, Reason: e.Reason}, nil
	}
	outputs := e.Transaction.Outputs()
	if uint64(point.Index) >= uint64(len(outputs)) {
		return PreviousOutputEvidence{Availability: Absent, Transaction: e.Transaction, Reason: "INDEX_NOT_IN_KNOWN_TRANSACTION"}, nil
	}
	return PreviousOutputEvidence{Present, outputs[point.Index], e.Transaction, "HISTORICAL_OUTPUT_NOT_UNSPENT_PROOF"}, nil
}
func (p *CoreBlockchainProvider) Unspent(ctx context.Context, point id.Outpoint) (blockchain.UTXOObservation, error) {
	if e := p.check(ctx); e != nil {
		return blockchain.UTXOObservation{}, e
	}
	return p.utxo.Lookup(ctx, point, true)
}

type hashHeap []string

func (h hashHeap) Len() int           { return len(h) }
func (h hashHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h hashHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hashHeap) Push(v any)        { *h = append(*h, v.(string)) }
func (h *hashHeap) Pop() any          { old := *h; v := old[len(old)-1]; *h = old[:len(old)-1]; return v }
func mempoolIDs(value any, maximum int) (uint64, map[string]bool, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return 0, nil, e
	}
	sequence, e := rpc.UnsignedField(o, "mempool_sequence")
	if e != nil {
		return 0, nil, e
	}
	values, e := rpc.ArrayField(o, "txids")
	if e != nil {
		return 0, nil, e
	}
	if len(values) > maximum {
		return 0, nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	ids := make(map[string]bool, len(values))
	for _, v := range values {
		h, e := rpc.HashIdentifier(v)
		if e != nil {
			return 0, nil, e
		}
		s := h.String()
		if ids[s] {
			return 0, nil, walletError(sdk.INVALID_RESPONSE_FIELD)
		}
		ids[s] = true
	}
	return sequence, ids, nil
}
func (p *CoreBlockchainProvider) MempoolSnapshot(ctx context.Context, maximum int) (MempoolSnapshot, error) {
	var result MempoolSnapshot
	if e := p.check(ctx); e != nil {
		return result, e
	}
	if maximum == 0 {
		maximum = 10000
	}
	if maximum < 1 || maximum > 100000 {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	before, e := p.client.Call(ctx, "getrawmempool", []any{false, true})
	if e != nil {
		return result, e
	}
	seq, ids, e := mempoolIDs(before, maximum)
	if e != nil {
		return result, e
	}
	s, e := p.Status(ctx)
	if e != nil {
		return result, e
	}
	v, e := p.client.Call(ctx, "getrawmempool", []any{true})
	if e != nil {
		return result, e
	}
	verbose, e := rpc.Object(v)
	if e != nil {
		return result, e
	}
	after, e := p.client.Call(ctx, "getrawmempool", []any{false, true})
	if e != nil {
		return result, e
	}
	seq2, ids2, e := mempoolIDs(after, maximum)
	if e != nil {
		return result, e
	}
	if seq != seq2 || len(ids) != len(ids2) || len(verbose) != len(ids) {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	dependencies := make(map[string]int, len(ids))
	children := make(map[string][]string, len(ids))
	ready := &hashHeap{}
	for txid := range ids {
		if !ids2[txid] {
			return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		parents, e := rpc.ArrayField(verbose[txid], "depends")
		if e != nil {
			return result, e
		}
		if len(parents) > maximum {
			return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		seen := map[string]bool{}
		for _, parent := range parents {
			h, e := rpc.HashIdentifier(parent)
			if e != nil {
				return result, e
			}
			key := h.String()
			if !ids[key] || seen[key] {
				return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			seen[key] = true
			children[key] = append(children[key], txid)
		}
		dependencies[txid] = len(parents)
		if len(parents) == 0 {
			heap.Push(ready, txid)
		}
	}
	ordered := make([]id.TransactionID, 0, len(ids))
	var fingerprint strings.Builder
	for ready.Len() > 0 {
		key := heap.Pop(ready).(string)
		h, _ := id.ParseTransactionID(key)
		ordered = append(ordered, h)
		fingerprint.WriteString(key)
		for _, child := range children[key] {
			dependencies[child]--
			if dependencies[child] == 0 {
				heap.Push(ready, child)
			}
		}
	}
	if len(ordered) != len(ids) {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	end, e := p.Status(ctx)
	if e != nil {
		return result, e
	}
	if end.BlockHash != s.BlockHash {
		return result, walletError(sdk.REORGANIZATION_DETECTED)
	}
	digest := sha256.Sum256([]byte(fingerprint.String()))
	return MempoolSnapshot{seq, ordered, hex.EncodeToString(digest[:]), s.BlockHash}, nil
}
