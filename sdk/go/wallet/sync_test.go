// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

type syntheticChain struct {
	mu          sync.Mutex
	network     network.Parameters
	blocks      []BlockData
	mempool     []wire.Transaction
	sequence    uint64
	unavailable bool
	statusError error
}

func (p *syntheticChain) Network() network.Parameters { return p.network }
func (p *syntheticChain) Status(ctx context.Context) (ProviderStatus, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.statusError != nil {
		return ProviderStatus{}, p.statusError
	}
	height := int64(len(p.blocks))
	hash, _ := id.ParseBlockHash(p.network.GenesisHash())
	if height > 0 {
		hash = p.blocks[height-1].header.Hash
	}
	return ProviderStatus{p.network, height, hash, true, false, 0, 10004}, nil
}
func (p *syntheticChain) BlockHash(ctx context.Context, height int64) (id.BlockHash, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if height == 0 {
		return id.ParseBlockHash(p.network.GenesisHash())
	}
	if height < 0 || height > int64(len(p.blocks)) {
		return id.BlockHash{}, walletError(sdk.INVALID_BLOCK_HEIGHT)
	}
	return p.blocks[height-1].header.Hash, nil
}
func (p *syntheticChain) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error) {
	b, e := p.Block(ctx, hash)
	return b.Header(), e
}
func (p *syntheticChain) HeaderPage(context.Context, *BlockCursor, int) (HeaderPage, error) {
	return HeaderPage{}, walletError(sdk.UNSUPPORTED_RPC_METHOD)
}
func (p *syntheticChain) Block(ctx context.Context, hash id.BlockHash) (BlockData, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, b := range p.blocks {
		if b.header.Hash == hash {
			return b, nil
		}
	}
	return BlockData{}, walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
}
func (p *syntheticChain) Transaction(ctx context.Context, txid id.TransactionID, hash *id.BlockHash) (TransactionEvidence, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.unavailable {
		return TransactionEvidence{Availability: Unknown}, nil
	}
	for _, tx := range p.mempool {
		if tx.ID() == txid {
			return TransactionEvidence{Present, tx, "OWNED_SYNTHETIC"}, nil
		}
	}
	return TransactionEvidence{Availability: Unknown}, nil
}
func (p *syntheticChain) PreviousOutput(context.Context, id.Outpoint, *id.BlockHash) (PreviousOutputEvidence, error) {
	return PreviousOutputEvidence{Availability: Unknown}, nil
}
func (p *syntheticChain) Unspent(ctx context.Context, point id.Outpoint) (blockchain.UTXOObservation, error) {
	s, e := p.Status(ctx)
	if e != nil {
		return blockchain.UTXOObservation{}, e
	}
	return blockchain.UTXOObservation{Outpoint: point, State: blockchain.UTXOState("UNKNOWN"), BestBlockHash: s.BlockHash}, nil
}
func (p *syntheticChain) MempoolSnapshot(ctx context.Context, maximum int) (MempoolSnapshot, error) {
	s, e := p.Status(ctx)
	if e != nil {
		return MempoolSnapshot{}, e
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.mempool) > maximum {
		return MempoolSnapshot{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	ids := make([]id.TransactionID, len(p.mempool))
	var text strings.Builder
	for i, tx := range p.mempool {
		ids[i] = tx.ID()
		text.WriteString(tx.ID().String())
	}
	hash := sha256.Sum256([]byte(text.String()))
	return MempoolSnapshot{p.sequence, ids, hex.EncodeToString(hash[:]), s.BlockHash}, nil
}
func transactionRPC(tx wire.Transaction) map[string]any {
	n := func(v any) json.Number { return json.Number(fmt.Sprint(v)) }
	inputs := make([]any, len(tx.Inputs()))
	for i, in := range tx.Inputs() {
		o := map[string]any{"sequence": n(in.Sequence())}
		if in.Coinbase() {
			o["coinbase"] = hex.EncodeToString(in.ScriptSig())
		} else {
			o["txid"] = in.Outpoint().Transaction.String()
			o["vout"] = n(in.Outpoint().Index)
			o["scriptSig"] = map[string]any{"hex": hex.EncodeToString(in.ScriptSig())}
		}
		witness := in.Witness()
		if len(witness) > 0 {
			items := make([]any, len(witness))
			for j, v := range witness {
				items[j] = hex.EncodeToString(v)
			}
			o["txinwitness"] = items
		}
		inputs[i] = o
	}
	outputs := make([]any, len(tx.Outputs()))
	for i, out := range tx.Outputs() {
		outputs[i] = map[string]any{"n": n(out.Index()), "value": json.Number(out.Amount().String()), "scriptPubKey": map[string]any{"hex": hex.EncodeToString(out.Script())}}
	}
	return map[string]any{"hex": tx.Hex(), "txid": tx.ID().String(), "hash": tx.WitnessID().String(), "version": n(tx.Version()), "locktime": n(tx.Locktime()), "size": n(len(tx.Raw())), "vsize": n(len(tx.Raw())), "weight": n(tx.Metrics().Weight()), "vin": inputs, "vout": outputs}
}
func syntheticTransaction(t *testing.T, profile network.Parameters, point id.Outpoint, address addresses.Address, units int64) wire.Transaction {
	t.Helper()
	input, e := wire.NewInput(point, math.MaxUint32-1, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	amount, _ := amounts.New(units)
	recipient, e := wire.NewRecipient(address, amount)
	if e != nil {
		t.Fatal(e)
	}
	tx, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	return tx
}
func (p *syntheticChain) appendBlock(t *testing.T, label string, transactions ...wire.Transaction) {
	t.Helper()
	height := int64(len(p.blocks) + 1)
	previous, _ := id.ParseBlockHash(p.network.GenesisHash())
	if height > 1 {
		previous = p.blocks[height-2].header.Hash
	}
	digest := sha256.Sum256([]byte(label))
	hash := id.BlockHash(digest)
	raw := make([]any, len(transactions))
	for i, tx := range transactions {
		raw[i] = transactionRPC(tx)
	}
	p.blocks = append(p.blocks, BlockData{rpc.BlockHeader{Hash: hash, Height: height, Confirmations: 1, Previous: &previous}, raw})
}
func syncFixture(t *testing.T) (*Database, *StateStore, *syntheticChain, addresses.Address, wire.Transaction) {
	t.Helper()
	d, store, record := stateFixture(t)
	identity, _ := d.Identity()
	address, e := addresses.Parse(record.Address, identity.Network())
	if e != nil {
		t.Fatal(e)
	}
	p := &syntheticChain{network: identity.Network(), sequence: 1}
	foreign, _ := id.ParseTransactionID(strings.Repeat("aa", 32))
	tx := syntheticTransaction(t, identity.Network(), id.Outpoint{Transaction: foreign}, address, 123)
	p.appendBlock(t, "first owned synthetic block", tx)
	return d, store, p, address, tx
}
func syncToCompletion(t *testing.T, d *Database, p BlockchainProvider, budget int, maximum int) BalanceSnapshot {
	t.Helper()
	for i := 0; i < maximum; i++ {
		controller, e := NewSynchronizer(d, p, SyncPolicy{EventsPerStep: budget})
		if e != nil {
			t.Fatal(e)
		}
		progress, e := controller.Step(context.Background())
		if e != nil {
			t.Fatalf("step%d: %v", i, e)
		}
		if progress.Events > budget {
			t.Fatal("unbounded processing", progress)
		}
		if progress.Complete {
			balance, e := controller.Balances(context.Background())
			if e != nil {
				t.Fatal(e)
			}
			return balance
		}
	}
	t.Fatal("bounded synchronization did not finish")
	return BalanceSnapshot{}
}
func TestIndependentDiscoveryResumesEverySingleEventAndUsesExactBalances(t *testing.T) {
	d, store, p, _, tx := syncFixture(t)
	b := syncToCompletion(t, d, p, 1, 50)
	if !b.CompleteAtAnchor || b.Confirmed.String() != "123" || b.Available == nil || b.Available.String() != "123" {
		t.Fatal(b)
	}
	outputs, e := store.OutputPage(context.Background(), 0, 4, "")
	if e != nil || len(outputs) != 1 || outputs[0].Observation.point.Transaction != tx.ID() {
		t.Fatal(outputs, e)
	}
	history, e := store.HistoryPage(context.Background(), 0, 4)
	if e != nil || len(history) != 1 || history[0].Observation.State != OutputConfirmed {
		t.Fatal(history, e)
	}
	controller, _ := NewSynchronizer(d, p, SyncPolicy{})
	p.mu.Lock()
	p.statusError = walletError(sdk.CONNECTION_LOST)
	p.mu.Unlock()
	if balance, e := controller.Balances(context.Background()); e == nil || balance.Available != nil {
		t.Fatal("stale readiness after provider failure", balance, e)
	}
}
func TestMempoolCaptureSpendRemovalAndDurableUnknownHold(t *testing.T) {
	d, store, p, address, tx := syncFixture(t)
	syncToCompletion(t, d, p, 2, 40)
	spend := syntheticTransaction(t, p.network, id.Outpoint{Transaction: tx.ID()}, address, 120)
	p.mu.Lock()
	p.mempool = []wire.Transaction{spend}
	p.sequence++
	p.mu.Unlock()
	b := syncToCompletion(t, d, p, 1, 50)
	if b.Confirmed.String() != "0" || b.Unconfirmed.String() != "120" || b.Available == nil || b.Available.String() != "0" {
		t.Fatal(b)
	}
	p.mu.Lock()
	p.mempool = nil
	p.sequence++
	p.mu.Unlock()
	controller, _ := NewSynchronizer(d, p, SyncPolicy{EventsPerStep: 1})
	for i := 0; i < 40; i++ {
		_, e := controller.Step(context.Background())
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := controller.Balances(context.Background())
	if e != nil || b.CompleteAtAnchor || b.Available != nil || b.Unknown.String() != "243" {
		t.Fatal("missing mempool evidence did not retain all current output uncertainty", b, e)
	}
	history, e := store.HistoryPage(context.Background(), 0, 5)
	if e != nil || len(history) != 2 || history[1].Observation.State != OutputUnknown {
		t.Fatal(history, e)
	}
}
func TestReorganizationPreservesOrphanHistoryOwnershipAndReadinessHold(t *testing.T) {
	d, store, p, address, tx := syncFixture(t)
	syncToCompletion(t, d, p, 2, 40)
	foreign, _ := id.ParseTransactionID(strings.Repeat("bb", 32))
	replacement := syntheticTransaction(t, p.network, id.Outpoint{Transaction: foreign}, address, 66)
	p.mu.Lock()
	p.blocks = nil
	p.appendBlock(t, "replacement owned block", replacement)
	p.mu.Unlock()
	controller, _ := NewSynchronizer(d, p, SyncPolicy{EventsPerStep: 1})
	for i := 0; i < 70; i++ {
		_, e := controller.Step(context.Background())
		if e != nil {
			t.Fatalf("reorg step%d: %v", i, e)
		}
	}
	b, e := controller.Balances(context.Background())
	if e != nil || b.CompleteAtAnchor || b.Available != nil || b.Confirmed.String() != "66" || b.Unknown.String() != "123" {
		t.Fatal(b, e)
	}
	history, e := store.HistoryPage(context.Background(), 0, 5)
	if e != nil || len(history) != 2 || history[0].Observation.TransactionID != tx.ID() || history[0].Observation.State != OutputUnknown {
		t.Fatal(history, e)
	}
	owners, e := d.AddressPage(context.Background(), 0, 2)
	if e != nil || len(owners) != 1 {
		t.Fatal(owners, e)
	}
}
func TestSynchronizerReadinessRejectsRecoveryHoldsAndCursorTampering(t *testing.T) {
	d, _, p, _, _ := syncFixture(t)
	syncToCompletion(t, d, p, 1, 50)
	controller, _ := NewSynchronizer(d, p, SyncPolicy{})
	ctx := context.Background()
	if e := d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		return saveInternalCheckpoint(tx, "__sdk6_recovery", map[string]any{"category": "MASTER_SEED", "phase": "RECONCILIATION_REQUIRED", "freshness": "UNKNOWN", "provenance": map[string]any{}, "address_after": 0, "address_target": 0, "issuance_evidence": nil, "financial_evidence": nil}, false)
	}); e != nil {
		t.Fatal(e)
	}
	b, e := controller.Balances(ctx)
	if e != nil || b.Available != nil || b.CompleteAtAnchor {
		t.Fatal(b, e)
	}
	if e = d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE wallet_checkpoints SET cursor=? WHERE name=?", []byte(`{"height":2}`), chainCheckpoint)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if _, e = controller.Balances(ctx); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("tampered checkpoint", e)
	}
}
func TestNewAddressDuringDiscoveryRestartsBoundedHistoricalScan(t *testing.T) {
	d, _, p, _, _ := syncFixture(t)
	syncToCompletion(t, d, p, 1, 50)
	profile := p.network
	program := make([]byte, 32)
	program[0] = 42
	second, _ := addresses.New(profile, 2, program)
	foreign, _ := id.ParseTransactionID(strings.Repeat("cc", 32))
	newPayment := syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, second, 7)
	p.mu.Lock()
	oldBlock := p.blocks[0]
	oldBlock.transactions = append(oldBlock.transactions, transactionRPC(newPayment))
	p.blocks[0] = oldBlock
	p.mu.Unlock()
	if _, e := d.RegisterAddress(context.Background(), "late-watch-address", second, AddressRegistration{Origin: WatchOnlyOrigin}); e != nil {
		t.Fatal(e)
	}
	b := syncToCompletion(t, d, p, 1, 70)
	if !b.CompleteAtAnchor || b.Confirmed.String() != "130" {
		t.Fatal(b)
	}
}

func TestUnavailableMempoolTransactionCannotReestablishFinancialReadiness(t *testing.T) {
	d, _, p, address, tx := syncFixture(t)
	syncToCompletion(t, d, p, 1, 50)
	spend := syntheticTransaction(t, p.network, id.Outpoint{Transaction: tx.ID()}, address, 120)
	p.mu.Lock()
	p.mempool = []wire.Transaction{spend}
	p.sequence++
	p.unavailable = true
	p.mu.Unlock()
	controller, _ := NewSynchronizer(d, p, SyncPolicy{EventsPerStep: 1})
	held := false
	for i := 0; i < 15; i++ {
		progress, e := controller.Step(context.Background())
		if e != nil {
			if !errors.Is(e, sdk.RECOVERY_HISTORY_UNAVAILABLE) {
				t.Fatal(e)
			}
			held = true
			break
		}
		if progress.Complete {
			t.Fatal("unavailable possible spend was skipped and financial readiness reopened")
		}
	}
	if !held {
		t.Fatal("no explicit unavailable-evidence hold")
	}
	balance, e := controller.Balances(context.Background())
	if e != nil || balance.Available != nil || balance.CompleteAtAnchor {
		t.Fatal(balance, e)
	}
}

type capturedMinedProvider struct {
	*syntheticChain
	mined         wire.Transaction
	block         id.BlockHash
	invalidHeight bool
}

func (p *capturedMinedProvider) Transaction(ctx context.Context, txid id.TransactionID, hash *id.BlockHash) (TransactionEvidence, error) {
	if p.mined.Valid() && p.mined.ID() == txid {
		value := transactionRPC(p.mined)
		value["blockhash"] = p.block.String()
		transaction, e := wire.FromRPC(value, p.mined.Raw())
		return TransactionEvidence{Present, transaction, "OWNED_MINED_CAPTURE"}, e
	}
	return p.syntheticChain.Transaction(ctx, txid, hash)
}
func (p *capturedMinedProvider) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error) {
	header, e := p.syntheticChain.Header(ctx, hash)
	if p.invalidHeight && hash == p.block {
		header.Height++
	}
	return header, e
}
func TestCapturedNewlyMinedTransactionRequiresCompleteActiveChainEvidence(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		t.Run(fmt.Sprint("invalid-header-", invalid), func(t *testing.T) {
			d, store, chain, address, original := syncFixture(t)
			syncToCompletion(t, d, chain, 1, 50)
			spend := syntheticTransaction(t, chain.network, id.Outpoint{Transaction: original.ID()}, address, 120)
			chain.mempool = []wire.Transaction{spend}
			chain.sequence++
			provider := &capturedMinedProvider{syntheticChain: chain, invalidHeight: invalid}
			controller, e := NewSynchronizer(d, provider, SyncPolicy{EventsPerStep: 1})
			if e != nil {
				t.Fatal(e)
			}
			captured := false
			for i := 0; i < 50; i++ {
				progress, e := controller.Step(context.Background())
				if e != nil {
					t.Fatal(e)
				}
				if progress.State == "MEMPOOL_CAPTURED" {
					captured = true
					break
				}
			}
			if !captured {
				t.Fatal("no captured pending transaction")
			}
			chain.appendBlock(t, "mined after durable snapshot capture", spend)
			provider.mined = spend
			provider.block = chain.blocks[1].header.Hash
			chain.mempool = nil
			chain.sequence++
			observed := false
			for i := 0; i < 70; i++ {
				progress, e := controller.Step(context.Background())
				if invalid && errors.Is(e, sdk.REORGANIZATION_DETECTED) {
					observed = true
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				if progress.State == "MEMPOOL_CONFIRMED_CHAIN_EVIDENCE" {
					observed = true
					break
				}
			}
			if !observed {
				t.Fatal("mined captured evidence boundary was not exercised")
			}
			if invalid {
				balance, e := controller.Balances(context.Background())
				if e != nil || balance.CompleteAtAnchor || balance.Available != nil {
					t.Fatal("invalid mined evidence opened financial readiness", e)
				}
				return
			}
			balance := syncToCompletion(t, d, provider, 1, 70)
			if !balance.CompleteAtAnchor || balance.Confirmed.String() != "120" || balance.Available == nil || balance.Available.String() != "120" {
				t.Fatal(balance)
			}
			history, e := store.HistoryPage(context.Background(), 0, 10)
			if e != nil || len(history) != 2 || history[1].Observation.State != OutputConfirmed {
				t.Fatal("mined history lost", e)
			}
		})
	}
}
