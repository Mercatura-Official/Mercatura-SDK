// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"math"
	"math/big"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// SyncPolicy bounds each durable step. Zero selects 128 events and 10000 active
// mempool transactions. Disabling mempool observation prevents readiness.
type SyncPolicy struct {
	EventsPerStep, MaximumMempoolTransactions int
	DisableMempool                            bool
}

func (p SyncPolicy) normalized() (SyncPolicy, error) {
	if p.EventsPerStep == 0 {
		p.EventsPerStep = 128
	}
	if p.MaximumMempoolTransactions == 0 {
		p.MaximumMempoolTransactions = 10000
	}
	if p.EventsPerStep < 1 || p.EventsPerStep > 16384 || p.MaximumMempoolTransactions < 1 || p.MaximumMempoolTransactions > 100000 {
		return p, walletError(sdk.INVALID_PARAMETER)
	}
	return p, nil
}

type SyncProgress struct {
	State    string
	Height   int64
	Events   int
	Complete bool
}

// BalanceSnapshot separates exact current-asset aggregates from individual
// protocol amounts. Available is nil until independent readiness gates pass.
type BalanceSnapshot struct {
	Confirmed, Unconfirmed, Immature, Unknown, Conflicted, Reserved amounts.Aggregate
	Available                                                       *amounts.Aggregate
	Height                                                          int64
	BlockHash                                                       *id.BlockHash
	CompleteAtAnchor                                                bool
}

// Synchronizer borrows a public provider and database. Step performs bounded,
// resumable work; callers schedule it explicitly. No background workers start.
// Copies share admission state. Concurrent handles use durable revision fencing.
type Synchronizer struct {
	database      *Database
	provider      BlockchainProvider
	store         *StateStore
	policy        SyncPolicy
	gate, pending chan struct{}
}

func NewSynchronizer(database *Database, provider BlockchainProvider, policy SyncPolicy) (*Synchronizer, error) {
	s, e := NewStateStore(database)
	if e != nil {
		return nil, e
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	if provider == nil || !provider.Network().Equal(identity.Network()) {
		return nil, walletError(sdk.NETWORK_MISMATCH)
	}
	p, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	return &Synchronizer{database, provider, s, p, make(chan struct{}, 1), make(chan struct{}, 257)}, nil
}
func syncRevision(tx *sqlite.Tx, expected int64) error {
	row, e := dbOne(tx, "SELECT revision FROM wallet_sync WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(row) != 1 || row[0] != expected {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	return nil
}

const chainCheckpoint = "__sdk6_chain"

type chainCursor struct {
	height      int64
	hash        *id.BlockHash
	transaction int64
	phase       string
	item        int64
	owned       bool
	addresses   int64
}

func (c chainCursor) record() map[string]any {
	return map[string]any{"height": c.height, "block_hash": nullableBlock(c.hash), "transaction": c.transaction, "phase": c.phase, "item": c.item, "owned": c.owned, "address_highwater": c.addresses}
}
func parseChainCursor(v map[string]any) (chainCursor, error) {
	var c chainCursor
	bad := func() (chainCursor, error) { return chainCursor{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(v) != 7 {
		return bad()
	}
	var ok bool
	c.height, ok = jsonInt(v["height"])
	if !ok || c.height < 1 || c.height > 2147483648 {
		return bad()
	}
	c.transaction, ok = jsonInt(v["transaction"])
	if !ok || c.transaction < 0 || c.transaction > 1000000 {
		return bad()
	}
	c.phase, ok = v["phase"].(string)
	if !ok || !map[string]bool{"inputs": true, "outputs": true, "transaction": true, "classify": true, "mature": true}[c.phase] {
		return bad()
	}
	c.item, ok = jsonInt(v["item"])
	maximum := int64(100000)
	if c.phase == "classify" || c.phase == "mature" {
		maximum = math.MaxInt64
	}
	if !ok || c.item < 0 || c.item > maximum {
		return bad()
	}
	c.owned, ok = v["owned"].(bool)
	if !ok {
		return bad()
	}
	c.addresses, ok = jsonInt(v["address_highwater"])
	if !ok || c.addresses < 0 {
		return bad()
	}
	if v["block_hash"] != nil {
		s, ok := v["block_hash"].(string)
		if !ok {
			return bad()
		}
		h, e := id.ParseBlockHash(s)
		if e != nil {
			return bad()
		}
		c.hash = &h
	}
	return c, nil
}
func (s *Synchronizer) status(ctx context.Context) (ProviderStatus, error) {
	status, e := s.provider.Status(ctx)
	if e != nil {
		return status, e
	}
	if !status.Network.Equal(s.database.state.identity.Network()) || status.Height < 0 || status.Height > 2147483647 || status.AvailableFromHeight < 0 || status.AvailableFromHeight > status.Height || !reference.SupportsCoreVersion(status.CoreVersion) {
		return ProviderStatus{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	return status, nil
}
func (s *Synchronizer) Balances(ctx context.Context) (BalanceSnapshot, error) {
	var result BalanceSnapshot
	if s == nil || s.database == nil || s.provider == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	var revision int64
	ready := false
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		bootstrap, e := internalCheckpoint(tx, "__sdk6_bootstrap")
		if e != nil {
			return e
		}
		cursor, e := internalCheckpoint(tx, chainCheckpoint)
		if e != nil {
			return e
		}
		values, _, e := balanceTotals(tx)
		if e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(row) != 4 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		state, ok := row[0].(string)
		height, h := row[1].(int64)
		rev, r := row[3].(int64)
		if !ok || !h || !r || height < -1 || rev < 0 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		revision = rev
		result.Height = height
		if row[2] != nil {
			v, ok := row[2].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			b, e := id.ParseBlockHash(v)
			if e != nil {
				return e
			}
			result.BlockHash = &b
		}
		if state == "READY" {
			if bootstrap == nil || bootstrap["done"] != true || cursor == nil {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			c, e := parseChainCursor(cursor)
			if e != nil {
				return e
			}
			if c.height != height+1 || c.phase != "inputs" || c.item != 0 || c.transaction != 0 || c.hash != nil || c.owned {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		unresolved, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		held, e := recoveryHeld(tx)
		if e != nil {
			return e
		}
		ready = state == "READY" && unresolved == nil && !held
		targets := []*amounts.Aggregate{&result.Confirmed, &result.Unconfirmed, &result.Immature, &result.Unknown, &result.Conflicted, &result.Reserved}
		for i, target := range targets {
			*target, e = amounts.HistoricalTotal([]string{values[i].String()}, 1, 64)
			if e != nil {
				return e
			}
		}
		if ready {
			available := newAggregateDifference(values[0].String(), values[6].String())
			v, e := amounts.HistoricalTotal([]string{available}, 1, 64)
			if e != nil {
				return e
			}
			result.Available = &v
		}
		return nil
	})
	if e != nil {
		return BalanceSnapshot{}, e
	}
	if ready {
		status, e := s.status(ctx)
		if e != nil {
			return BalanceSnapshot{}, e
		}
		ready = status.Synchronized && status.Height == result.Height && result.BlockHash != nil && status.BlockHash == *result.BlockHash
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			e := syncRevision(tx, revision)
			if e != nil {
				ready = false
			}
			return e
		})
		if e != nil {
			return BalanceSnapshot{}, e
		}
	}
	result.CompleteAtAnchor = ready
	if !ready {
		result.Available = nil
	}
	return result, nil
}
func newAggregateDifference(a, b string) string {
	x, _ := newBig(a)
	y, _ := newBig(b)
	return x.Sub(x, y).String()
}
func (s *Synchronizer) Step(ctx context.Context) (SyncProgress, error) {
	var result SyncProgress
	if ctx == nil || s == nil || s.database == nil || s.provider == nil || s.gate == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	select {
	case s.pending <- struct{}{}:
		defer func() { <-s.pending }()
	default:
		return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	select {
	case s.gate <- struct{}{}:
		defer func() { <-s.gate }()
	case <-ctx.Done():
		return result, walletContextError(ctx)
	}
	ctx, release, e := s.database.leaseContext(ctx)
	if e != nil {
		return result, e
	}
	defer release()
	result, e = s.step(ctx)
	if e != nil && !isWalletConflict(e) {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		_ = s.database.atomic(cleanup, true, func(tx *sqlite.Tx) error {
			_, e := tx.Exec("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
			return e
		})
	}
	return result, e
}
func (s *Synchronizer) bootstrap(tx *sqlite.Tx) (bool, int, error) {
	v, e := internalCheckpoint(tx, "__sdk6_bootstrap")
	if e != nil {
		return false, 0, e
	}
	if len(v) != 5 {
		return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	done, ok := v["done"].(bool)
	if !ok {
		return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	numbers := map[string]int64{}
	for _, key := range []string{"address_after", "address_target", "output_after", "output_target"} {
		n, ok := jsonInt(v[key])
		if !ok || n < 0 {
			return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		numbers[key] = n
	}
	if numbers["address_after"] > numbers["address_target"] || numbers["output_after"] > numbers["output_target"] || done && (numbers["address_after"] != numbers["address_target"] || numbers["output_after"] != numbers["output_target"]) {
		return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if done {
		return false, 0, nil
	}
	count := 0
	budget := s.policy.EventsPerStep
	p, e := tx.Query("SELECT sequence FROM wallet_addresses WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?", budget, numbers["address_after"], numbers["address_target"], budget)
	if e != nil {
		return false, 0, e
	}
	for _, row := range p.Rows {
		n, ok := row[0].(int64)
		if !ok {
			return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if _, e = tx.Exec("INSERT OR IGNORE INTO wallet_address_scan VALUES(?,0,NULL,1)", n); e != nil {
			return false, 0, e
		}
		numbers["address_after"] = n
		count++
	}
	budget -= count
	if len(p.Rows) == 0 {
		numbers["address_after"] = numbers["address_target"]
	}
	if budget > 0 && numbers["address_after"] >= numbers["address_target"] {
		p, e = tx.Query("SELECT sequence FROM wallet_outputs WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?", budget, numbers["output_after"], numbers["output_target"], budget)
		if e != nil {
			return false, 0, e
		}
		for _, row := range p.Rows {
			n, ok := row[0].(int64)
			if !ok {
				return false, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if e = refreshOutputBucket(tx, n); e != nil {
				return false, 0, e
			}
			numbers["output_after"] = n
			count++
		}
		if len(p.Rows) == 0 {
			numbers["output_after"] = numbers["output_target"]
		}
	}
	for k, n := range numbers {
		v[k] = n
	}
	done = numbers["address_after"] >= numbers["address_target"] && numbers["output_after"] >= numbers["output_target"]
	v["done"] = done
	return true, count, saveInternalCheckpoint(tx, "__sdk6_bootstrap", v, done)
}
func (s *Synchronizer) step(ctx context.Context) (SyncProgress, error) {
	var result SyncProgress
	var revision, height int64
	var anchor *id.BlockHash
	var cursor *chainCursor
	var reorg map[string]any
	bootstrapped := false
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := tx.Exec("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'SCANNING' END,revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT revision,height,block_hash FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(row) != 3 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		var ok bool
		revision, ok = row[0].(int64)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		height, ok = row[1].(int64)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if row[2] != nil {
			str, ok := row[2].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			h, e := id.ParseBlockHash(str)
			if e != nil {
				return e
			}
			anchor = &h
		}
		var count int
		bootstrapped, count, e = s.bootstrap(tx)
		if e != nil {
			return e
		}
		if bootstrapped {
			result = SyncProgress{"BOOTSTRAP", height, count, false}
			return nil
		}
		v, e := internalCheckpoint(tx, chainCheckpoint)
		if e != nil {
			return e
		}
		if v != nil {
			c, e := parseChainCursor(v)
			if e != nil {
				return e
			}
			cursor = &c
		}
		reorg, e = internalCheckpoint(tx, "__sdk6_reorg")
		return e
	})
	if e != nil || bootstrapped {
		return result, e
	}
	status, e := s.status(ctx)
	if e != nil {
		return result, e
	}
	if !status.Synchronized {
		return SyncProgress{"WAITING_FOR_NODE", height, 0, false}, nil
	}
	if reorg != nil && reorg["done"] != true {
		return s.reorgStep(ctx, revision, status, reorg)
	}
	if cursor != nil && cursor.hash != nil && (cursor.phase == "inputs" || cursor.phase == "outputs" || cursor.phase == "transaction") {
		if cursor.height > status.Height {
			return s.beginReorg(ctx, revision, cursor.height, *cursor.hash, status)
		}
		h, e := s.provider.BlockHash(ctx, cursor.height)
		if e != nil {
			return result, e
		}
		if h != *cursor.hash {
			return s.beginReorg(ctx, revision, cursor.height, *cursor.hash, status)
		}
	}
	if height >= 0 {
		if anchor == nil {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if height > status.Height {
			return s.beginReorg(ctx, revision, height, *anchor, status)
		}
		h, e := s.provider.BlockHash(ctx, height)
		if e != nil {
			return result, e
		}
		if h != *anchor {
			return s.beginReorg(ctx, revision, height, *anchor, status)
		}
	}
	classified := false
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		if cursor == nil {
			if status.AvailableFromHeight > 1 {
				return walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
			}
			row, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
			if e != nil {
				return e
			}
			maximum, ok := row[0].(int64)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			genesis, _ := id.ParseBlockHash(s.database.state.identity.Network().GenesisHash())
			if _, e = tx.Exec("INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(0,?,NULL,1)", genesis.String()); e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE wallet_sync SET height=0,block_hash=? WHERE singleton=1", genesis.String()); e != nil {
				return e
			}
			cursor = &chainCursor{height: 1, phase: "inputs", addresses: maximum}
			if e = saveInternalCheckpoint(tx, chainCheckpoint, cursor.record(), false); e != nil {
				return e
			}
		}
		if cursor.phase == "classify" || cursor.phase == "mature" {
			var e error
			result, e = s.classify(tx, cursor)
			classified = true
			return e
		}
		return nil
	})
	if e != nil || classified {
		return result, e
	}
	if cursor.height > status.Height {
		if s.policy.DisableMempool {
			return SyncProgress{"CHAIN_COMPLETE_AWAITING_MEMPOOL", status.Height, 0, false}, nil
		}
		return s.mempoolStep(ctx, revision, status, *cursor)
	}
	events, end, e := s.gather(ctx, *cursor, status)
	if e != nil {
		return result, e
	}
	tip, e := s.provider.BlockHash(ctx, status.Height)
	if e != nil {
		return result, e
	}
	if tip != status.BlockHash {
		return result, walletError(sdk.REORGANIZATION_DETECTED)
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		owned := cursor.owned
		for _, event := range events {
			switch event.kind {
			case "spend", "receive":
				v, e := s.applyEvent(tx, event)
				if e != nil {
					return e
				}
				owned = owned || v
			case "transaction":
				if owned {
					if e := s.recordHistory(tx, event.txid, OutputConfirmed, &event.height, &event.hash); e != nil {
						return e
					}
				}
				owned = false
			case "block":
				parent, e := dbOne(tx, "SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?", event.height-1)
				if e != nil {
					return e
				}
				if len(parent) != 1 || parent[0] != event.previous.String() {
					return walletError(sdk.REORGANIZATION_DETECTED)
				}
				old, e := dbOne(tx, "SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?", event.height)
				if e != nil {
					return e
				}
				if old != nil && old[0] != event.hash.String() {
					return walletError(sdk.REORGANIZATION_DETECTED)
				}
				if e = retainAnchor(tx, event.height, event.hash, event.previous, true); e != nil {
					return e
				}
				if _, e = tx.Exec("UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1", event.height, event.hash.String()); e != nil {
					return e
				}
			}
		}
		end.owned = owned
		if end.hash != nil {
			block, e := s.providerAnchor(events, *end.hash)
			if e != nil {
				return e
			}
			if block != nil {
				if e = retainAnchor(tx, end.height, *end.hash, *block, false); e != nil {
					return e
				}
			}
		}
		if e := saveInternalCheckpoint(tx, chainCheckpoint, end.record(), false); e != nil {
			return e
		}
		if _, e := tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT height FROM wallet_sync")
		if e != nil {
			return e
		}
		result = SyncProgress{"SCANNING", row[0].(int64), len(events), false}
		return nil
	})
	return result, e
}
func retainAnchor(tx *sqlite.Tx, height int64, hash, previous id.BlockHash, active bool) error {
	old, e := dbOne(tx, "SELECT height,previous_hash FROM wallet_chain_anchors WHERE block_hash=?", hash.String())
	if e != nil {
		return e
	}
	if old != nil && (old[0] != height || old[1] != previous.String()) {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if _, e = tx.Exec("INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(?,?,?,?)", height, hash.String(), previous.String(), active); e != nil {
		return e
	}
	if active {
		_, e = tx.Exec("UPDATE wallet_chain_anchors SET active=1 WHERE block_hash=?", hash.String())
	}
	return e
}

type syncEvent struct {
	kind           string
	point          id.Outpoint
	txid           id.TransactionID
	output         wire.Output
	coinbase       bool
	height         int64
	hash, previous id.BlockHash
}

func (s *Synchronizer) providerAnchor(events []syncEvent, hash id.BlockHash) (*id.BlockHash, error) {
	for _, v := range events {
		if v.hash == hash {
			x := v.previous
			return &x, nil
		}
	}
	return nil, nil
}
func (s *Synchronizer) gather(ctx context.Context, c chainCursor, status ProviderStatus) ([]syncEvent, chainCursor, error) {
	hash, e := s.provider.BlockHash(ctx, c.height)
	if e != nil {
		return nil, c, e
	}
	block, e := s.provider.Block(ctx, hash)
	if e != nil {
		return nil, c, e
	}
	h := block.Header()
	if h.Hash != hash || h.Height != c.height || h.Confirmations < 1 || h.Previous == nil || c.hash != nil && *c.hash != hash {
		return nil, c, walletError(sdk.REORGANIZATION_DETECTED)
	}
	c.hash = &hash
	events := make([]syncEvent, 0, s.policy.EventsPerStep)
	cachedIndex := int64(-1)
	var transaction wire.Transaction
	for len(events) < s.policy.EventsPerStep {
		base := syncEvent{height: c.height, hash: hash, previous: *h.Previous}
		if c.transaction >= int64(block.TransactionCount()) {
			if c.transaction != int64(block.TransactionCount()) || c.phase != "inputs" || c.item != 0 {
				return nil, c, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			base.kind = "block"
			events = append(events, base)
			c.phase = "classify"
			c.item = 0
			c.transaction = 0
			c.owned = false
			break
		}
		if cachedIndex != c.transaction {
			transaction, e = block.Transaction(int(c.transaction))
			if e != nil {
				return nil, c, e
			}
			cachedIndex = c.transaction
		}
		inputs, outputs := transaction.Inputs(), transaction.Outputs()
		if len(inputs) == 0 {
			return nil, c, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		base.txid = transaction.ID()
		base.coinbase = inputs[0].Coinbase()
		switch c.phase {
		case "inputs":
			if c.item > int64(len(inputs)) {
				return nil, c, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if c.item == int64(len(inputs)) {
				c.phase = "outputs"
				c.item = 0
				continue
			}
			input := inputs[c.item]
			base.kind = "noop"
			if !input.Coinbase() {
				base.kind = "spend"
				base.point = input.Outpoint()
			}
			c.item++
		case "outputs":
			if c.item > int64(len(outputs)) {
				return nil, c, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if c.item == int64(len(outputs)) {
				c.phase = "transaction"
				c.item = 0
				continue
			}
			output := outputs[c.item]
			script := output.Script()
			base.kind = "noop"
			if len(script) == 34 && (script[0] == 0x52 || script[0] == 0x53) && script[1] == 32 {
				base.kind = "receive"
				base.output = output
			}
			c.item++
		case "transaction":
			base.kind = "transaction"
			c.phase = "inputs"
			c.item = 0
			c.transaction++
		default:
			return nil, c, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		events = append(events, base)
	}
	return events, c, nil
}
func (s *Synchronizer) applyEvent(tx *sqlite.Tx, event syncEvent) (bool, error) {
	if event.kind == "spend" {
		row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", event.point.Transaction.String(), event.point.Index)
		if e != nil || row == nil {
			return false, e
		}
		old, e := storedOutput(row)
		if e != nil {
			return false, e
		}
		v := old.Observation
		value, e := NewOutputObservation(v.point, v.amount, v.address, OutputSpent, v.height, v.block, v.coinbase, &event.txid)
		if e != nil {
			return false, e
		}
		if _, e = s.store.observeOutput(tx, value, &old.Version); e != nil {
			return false, e
		}
		return true, s.recordHistory(tx, event.txid, eventState(event), eventHeight(event), eventHash(event))
	}
	if event.kind == "receive" {
		row, e := dbOne(tx, "SELECT sequence FROM wallet_addresses WHERE script=?", event.output.Script())
		if e != nil || row == nil {
			return false, e
		}
		address, ok := row[0].(int64)
		if !ok {
			return false, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		point := id.Outpoint{Transaction: event.txid, Index: event.output.Index()}
		prior, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", point.Transaction.String(), point.Index)
		if e != nil {
			return false, e
		}
		var expected *int64
		if prior != nil {
			old, e := storedOutput(prior)
			if e != nil {
				return false, e
			}
			expected = &old.Version
		}
		value, e := NewOutputObservation(point, event.output.Amount(), address, eventState(event), eventHeight(event), eventHash(event), event.coinbase, nil)
		if e != nil {
			return false, e
		}
		if _, e = s.store.observeOutput(tx, value, expected); e != nil {
			return false, e
		}
		return true, s.recordHistory(tx, event.txid, eventState(event), eventHeight(event), eventHash(event))
	}
	return false, nil
}
func eventState(e syncEvent) OutputState {
	if e.height < 0 {
		return OutputUnconfirmed
	}
	return OutputConfirmed
}
func eventHeight(e syncEvent) *int64 {
	if e.height < 0 {
		return nil
	}
	x := e.height
	return &x
}
func eventHash(e syncEvent) *id.BlockHash {
	if e.height < 0 {
		return nil
	}
	x := e.hash
	return &x
}
func (s *Synchronizer) recordHistory(tx *sqlite.Tx, txid id.TransactionID, state OutputState, height *int64, hash *id.BlockHash) error {
	row, e := dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", txid.String())
	if e != nil {
		return e
	}
	var expected *int64
	var fee *amounts.Amount
	if row != nil {
		old, e := historyRecord(row)
		if e != nil {
			return e
		}
		expected = &old.Version
		fee = old.Observation.Fee
	}
	_, e = s.store.observeTransaction(tx, TransactionObservation{txid, state, height, hash, fee}, expected)
	return e
}
func (s *Synchronizer) classify(tx *sqlite.Tx, c *chainCursor) (SyncProgress, error) {
	target := c.height
	if c.phase == "mature" {
		target -= 100
	}
	var rows [][]any
	if target >= 0 {
		page, e := tx.Query("SELECT sequence FROM wallet_outputs WHERE height=? AND sequence>? ORDER BY sequence LIMIT ?", s.policy.EventsPerStep, target, c.item, s.policy.EventsPerStep)
		if e != nil {
			return SyncProgress{}, e
		}
		rows = page.Rows
	}
	for _, row := range rows {
		sequence, ok := row[0].(int64)
		if !ok {
			return SyncProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if e := refreshOutputBucket(tx, sequence); e != nil {
			return SyncProgress{}, e
		}
		c.item = sequence
	}
	height := c.height
	if len(rows) == 0 {
		if c.phase == "classify" {
			c.phase = "mature"
			c.item = 0
		} else {
			c.height++
			c.hash = nil
			c.transaction = 0
			c.phase = "inputs"
			c.item = 0
			c.owned = false
		}
	}
	if e := saveInternalCheckpoint(tx, chainCheckpoint, c.record(), false); e != nil {
		return SyncProgress{}, e
	}
	_, e := tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
	return SyncProgress{"CLASSIFYING", height, len(rows), false}, e
}
func (s *Synchronizer) beginReorg(ctx context.Context, revision, height int64, anchor id.BlockHash, status ProviderStatus) (SyncProgress, error) {
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		if _, e := tx.Exec("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		if e := saveInternalCheckpoint(tx, "__sdk6_reorg", map[string]any{"old_height": height, "old_hash": anchor.String(), "new_height": status.Height, "new_hash": status.BlockHash.String(), "phase": "FIND_ANCESTOR"}, false); e != nil {
			return e
		}
		return walletAudit(tx, "REORGANIZATION_HOLD", map[string]any{"old_height": height, "new_height": status.Height}, nil)
	})
	return SyncProgress{"RECONCILIATION_REQUIRED", height, 0, false}, e
}

const cleanupTimeout = 5 * time.Second

func newBig(v string) (*big.Int, bool) { return new(big.Int).SetString(v, 10) }
func isWalletConflict(e error) bool    { return errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) }
