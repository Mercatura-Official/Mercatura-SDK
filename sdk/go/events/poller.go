// SPDX-License-Identifier: MIT
package events

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"sync"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type PollerOptions struct {
	SourceID, StreamID                  string
	StartHeight, RequiredConfirmations  int64
	RecentHistory, MaximumBlocksPerPoll int
	Interval, OperationTimeout          time.Duration
	WalletJournal                       *transactions.Journal
	ChainOnly                           bool
}

// Poller borrows RPC, Store and optional wallet journal. Construction starts no
// workers. Poll is nonoverlapping; Run is an explicit blocking loop. Close cancels
// accepted read-only polling and drains it, without closing borrowed resources.
// ChainOnly omits the finite legacy wallet map and claims no wallet accounting
// completeness; exchange monitoring separately normalizes permanent wallet history.
type Poller struct {
	rpc     *rpc.Client
	store   CheckpointStore
	options PollerOptions
	gate    sync.Mutex
	stop    context.Context
	cancel  context.CancelFunc
}

func NewPoller(client *rpc.Client, store CheckpointStore, options PollerOptions) (*Poller, error) {
	if client == nil || client.State() == rpc.Closed || store == nil {
		return nil, invalid()
	}
	identity, e := StreamIdentity(client.Endpoint(), options.SourceID, options.StreamID)
	if e != nil {
		return nil, e
	}
	if !identity.Equal(store.Identity()) {
		return nil, failure.New(sdk.NETWORK_MISMATCH)
	}
	if options.RequiredConfirmations == 0 {
		options.RequiredConfirmations = 6
	}
	if options.RecentHistory == 0 {
		options.RecentHistory = 2048
	}
	if options.MaximumBlocksPerPoll == 0 {
		options.MaximumBlocksPerPoll = 1000
	}
	if options.Interval == 0 {
		options.Interval = 5 * time.Second
	}
	if options.OperationTimeout == 0 {
		options.OperationTimeout = 60 * time.Second
	}
	if options.StartHeight < 0 || options.StartHeight > 2147483647 || options.RequiredConfirmations < 1 || options.RequiredConfirmations > 1000000 || options.RecentHistory < 1 || options.RecentHistory > 2048 || options.MaximumBlocksPerPoll < 1 || options.MaximumBlocksPerPoll > 1000 || options.Interval <= 0 || options.Interval > time.Hour || options.OperationTimeout <= 0 || options.OperationTimeout > 24*time.Hour {
		return nil, invalid()
	}
	stop, cancel := context.WithCancel(context.Background())
	return &Poller{rpc: client, store: store, options: options, stop: stop, cancel: cancel}, nil
}
func (p *Poller) valid() error {
	if p == nil || p.rpc == nil || p.store == nil || p.stop == nil {
		return invalid()
	}
	if p.stop.Err() != nil {
		return failure.New(sdk.CLIENT_CLOSED)
	}
	return nil
}
func (p *Poller) Poll(ctx context.Context) (out Checkpoint, err error) {
	if e := checkContext(ctx); e != nil {
		return out, e
	}
	if e := p.valid(); e != nil {
		return out, e
	}
	if !p.gate.TryLock() {
		return out, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer p.gate.Unlock()
	if e := p.valid(); e != nil {
		return out, e
	}
	ctx, cancel := context.WithTimeout(ctx, p.options.OperationTimeout)
	defer cancel()
	stop := context.AfterFunc(p.stop, cancel)
	defer stop()
	out, err = p.poll(ctx)
	if err != nil {
		cleanup, finish := context.WithTimeout(context.Background(), 5*time.Second)
		hold := p.store.MarkRequired(cleanup)
		finish()
		if hold != nil {
			return out, errors.Join(err, hold)
		}
	}
	return
}
func (p *Poller) callObject(ctx context.Context, method string, params any) (map[string]any, error) {
	value, e := p.rpc.Call(ctx, method, params)
	if e != nil {
		return nil, e
	}
	return rpc.Object(value)
}
func (p *Poller) hash(ctx context.Context, method string, params any) (string, error) {
	value, e := p.rpc.Call(ctx, method, params)
	if e != nil {
		return "", e
	}
	hash, e := rpc.HashIdentifier(value)
	return hash.String(), e
}
func (p *Poller) wallet(ctx context.Context, state map[string]any, events *[]PendingEvent, chain map[string]any) (string, bool, error) {
	if p.options.ChainOnly {
		return chain["bestblockhash"].(string), false, nil
	}
	info, e := p.callObject(ctx, "getwalletinfo", nil)
	if e != nil {
		return "", false, e
	}
	processed, ok := info["lastprocessedblock"].(map[string]any)
	if !ok {
		return "", false, required()
	}
	height, e := signed(chain["blocks"])
	if e != nil {
		return "", false, e
	}
	processedHeight, e := signed(processed["height"])
	if e != nil || processedHeight != height || processed["hash"] != chain["bestblockhash"] {
		return "", false, required()
	}
	checkpoint := state["checkpoint"].(map[string]any)
	cursor := checkpoint["wallet_cursor"]
	if cursor == nil {
		cursor = checkpoint["block_hash"]
	}
	result, e := p.callObject(ctx, "listsinceblock", []any{cursor, 1, false, true})
	if e != nil {
		return "", false, e
	}
	current, ok := result["transactions"].([]any)
	if !ok {
		return "", false, invalid()
	}
	removed, ok := result["removed"].([]any)
	if !ok || len(current)+len(removed) > 4096 {
		return "", false, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	tracked := state["transactions"].(map[string]any)
	ids := map[string]bool{}
	for hash := range tracked {
		ids[hash] = true
	}
	for _, value := range append(append([]any{}, current...), removed...) {
		m, ok := value.(map[string]any)
		if !ok {
			return "", false, invalid()
		}
		hash, e := rpc.HashIdentifier(m["txid"])
		if e != nil {
			return "", false, e
		}
		ids[hash.String()] = true
	}
	if len(ids) > 4096 {
		return "", false, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	ordered := make([]string, 0, len(ids))
	for hash := range ids {
		ordered = append(ordered, hash)
	}
	sort.Strings(ordered)
	for _, txid := range ordered {
		before, exists := tracked[txid]
		now := map[string]any{"confirmations": nil, "block_hash": nil}
		transaction, e := p.callObject(ctx, "gettransaction", []any{txid})
		if e != nil {
			var typed *sdk.Error
			if !errors.As(e, &typed) {
				return "", false, e
			}
			code, ok := typed.CoreRPCCode()
			if !ok || code != -5 {
				return "", false, e
			}
		} else {
			hash, e := rpc.HashIdentifier(transaction["txid"])
			if e != nil || hash.String() != txid {
				return "", false, invalid()
			}
			count, e := signed(transaction["confirmations"])
			if e != nil || count < -2147483648 || count > 2147483647 {
				return "", false, invalid()
			}
			now["confirmations"] = count
			if value := transaction["blockhash"]; value != nil {
				hash, e := rpc.HashIdentifier(value)
				if e != nil {
					return "", false, e
				}
				now["block_hash"] = hash.String()
			}
		}
		beforeJSON, e := encode(before, 4096)
		if e != nil {
			return "", false, e
		}
		nowJSON, e := encode(now, 4096)
		if e != nil {
			return "", false, e
		}
		if exists && beforeJSON == nowJSON {
			continue
		}
		var oldCount *int64
		var oldBlock any
		if exists {
			m, ok := before.(map[string]any)
			if !ok {
				return "", false, storageError()
			}
			oldBlock = m["block_hash"]
			if value := m["confirmations"]; value != nil {
				count, e := signed(value)
				if e != nil {
					return "", false, e
				}
				oldCount = &count
			}
		}
		payload := map[string]any{"txid": txid, "confirmations": now["confirmations"], "block_hash": now["block_hash"]}
		appendEvent := func(kind string) { *events = append(*events, PendingEvent{kind, payload}) }
		if !exists {
			appendEvent("TRANSACTION_DETECTED")
		}
		appendEvent("CONFIRMATIONS_CHANGED")
		var count *int64
		if value := now["confirmations"]; value != nil {
			n := value.(int64)
			count = &n
		}
		switch {
		case count == nil:
			appendEvent("TRANSACTION_STATUS_UNKNOWN")
		case *count < 0:
			appendEvent("TRANSACTION_CONFLICTED")
		case *count > 0:
			appendEvent("TRANSACTION_CONFIRMED")
		}
		if oldCount != nil && *oldCount > 0 && (count == nil || *count < *oldCount || oldBlock != now["block_hash"]) {
			appendEvent("TRANSACTION_REORGANIZED")
		}
		if count != nil && *count >= p.options.RequiredConfirmations && (oldCount == nil || *oldCount < p.options.RequiredConfirmations) {
			appendEvent("CONFIRMATION_THRESHOLD_REACHED")
		}
		if oldCount != nil && *oldCount >= p.options.RequiredConfirmations && (count == nil || *count < p.options.RequiredConfirmations) {
			appendEvent("CONFIRMATION_THRESHOLD_LOST")
		}
		copy, e := object(nowJSON, 4096)
		if e != nil {
			return "", false, e
		}
		tracked[txid] = copy
	}
	hash, e := rpc.HashIdentifier(result["lastblock"])
	if e != nil || hash.String() != chain["bestblockhash"] {
		return "", false, required()
	}
	accounting := false
	if p.options.WalletJournal != nil {
		wallet, e := transactions.NewCoreWallet(p.rpc, p.options.WalletJournal)
		if e != nil {
			return "", false, e
		}
		ready, e := wallet.Readiness(ctx, false)
		if e != nil {
			return "", false, e
		}
		accounting = ready.Ready
	}
	return hash.String(), accounting, nil
}
func (p *Poller) poll(ctx context.Context) (Checkpoint, error) {
	snapshot, e := p.store.Snapshot(ctx)
	if e != nil {
		return Checkpoint{}, e
	}
	state := snapshot.State
	chain, e := p.callObject(ctx, "getblockchaininfo", nil)
	if e != nil {
		return Checkpoint{}, e
	}
	policy := map[string]any{"start_height": p.options.StartHeight, "required_confirmations": p.options.RequiredConfirmations, "recent_history": p.options.RecentHistory}
	policyJSON, e := encode(policy, 4096)
	if e != nil {
		return Checkpoint{}, e
	}
	if previous, exists := state["policy"]; exists {
		previousJSON, e := encode(previous, 4096)
		if e != nil || previousJSON != policyJSON {
			return Checkpoint{}, invalid()
		}
	}
	state["policy"] = policy
	height, e := signed(chain["blocks"])
	if e != nil || height < p.options.StartHeight || height > 2147483647 {
		return Checkpoint{}, required()
	}
	tipHash, e := rpc.HashIdentifier(chain["bestblockhash"])
	if e != nil {
		return Checkpoint{}, e
	}
	tip := tipHash.String()
	chain["bestblockhash"] = tip
	events := []PendingEvent{}
	checkpoint, exists := state["checkpoint"].(map[string]any)
	if !exists {
		block, e := p.hash(ctx, "getblockhash", []any{p.options.StartHeight})
		if e != nil {
			return Checkpoint{}, e
		}
		identity, e := p.store.Identity().Record()
		if e != nil {
			return Checkpoint{}, e
		}
		sequence, e := unsigned(state["sequence"])
		if e != nil {
			return Checkpoint{}, e
		}
		checkpoint = map[string]any{"schema_version": 1, "genesis_hash": identity["genesis_hash"], "source_id": identity["source_id"], "stream_id": identity["stream_id"], "block_height": p.options.StartHeight, "block_hash": block, "last_event_sequence": strconv.FormatUint(sequence, 10), "recovery_state": "RECONCILING", "accounting_complete": false, "reconciliation_required": true, "updated_at": time.Now().Unix()}
		state["checkpoint"] = checkpoint
		state["history"] = map[string]any{strconv.FormatInt(p.options.StartHeight, 10): block}
		if wallet := p.rpc.Endpoint().Wallet(); wallet != "" {
			checkpoint["wallet_id"] = wallet
			checkpoint["wallet_cursor"] = block
		}
	}
	oldHeight, e := numericHeight(checkpoint["block_height"])
	if e != nil {
		return Checkpoint{}, e
	}
	ancestor := min(oldHeight, height)
	history := state["history"].(map[string]any)
	foundAncestor := false
	for ancestor >= 0 {
		old, exists := history[strconv.FormatInt(ancestor, 10)]
		if !exists {
			break
		}
		hash, e := p.hash(ctx, "getblockhash", []any{ancestor})
		if e != nil {
			return Checkpoint{}, e
		}
		if hash == old {
			foundAncestor = true
			break
		}
		ancestor--
	}
	if !foundAncestor {
		if checkpoint["recovery_state"] != "RECONCILIATION_REQUIRED" {
			events = append(events, PendingEvent{"CHAIN_RECONCILIATION_REQUIRED", map[string]any{"reason": "ancestor_outside_retained_history"}})
		}
		checkpoint["recovery_state"] = "RECONCILIATION_REQUIRED"
		checkpoint["accounting_complete"] = false
		checkpoint["reconciliation_required"] = true
		checkpoint["updated_at"] = time.Now().Unix()
		if e = p.store.Commit(ctx, snapshot, events); e != nil {
			return Checkpoint{}, e
		}
		result, found, e := p.store.Checkpoint(ctx)
		if e != nil {
			return Checkpoint{}, e
		}
		if !found {
			return Checkpoint{}, storageError()
		}
		return result, nil
	}
	for h := oldHeight; h > ancestor; h-- {
		block, ok := history[strconv.FormatInt(h, 10)].(string)
		if !ok {
			return Checkpoint{}, storageError()
		}
		events = append(events, PendingEvent{"BLOCK_DISCONNECTED", map[string]any{"height": h, "block_hash": block}})
	}
	for key := range history {
		h, e := strconv.ParseInt(key, 10, 32)
		if e != nil {
			return Checkpoint{}, storageError()
		}
		if h > ancestor {
			delete(history, key)
		}
	}
	target := min(height, ancestor+int64(min(p.options.RecentHistory, p.options.MaximumBlocksPerPoll)))
	previous, ok := history[strconv.FormatInt(ancestor, 10)].(string)
	if !ok {
		return Checkpoint{}, storageError()
	}
	for h := ancestor + 1; h <= target; h++ {
		hash, e := p.hash(ctx, "getblockhash", []any{h})
		if e != nil {
			return Checkpoint{}, e
		}
		header, e := p.callObject(ctx, "getblockheader", []any{hash})
		if e != nil {
			return Checkpoint{}, e
		}
		headerHeight, e := signed(header["height"])
		if e != nil {
			return Checkpoint{}, e
		}
		confirmations, e := signed(header["confirmations"])
		if e != nil || confirmations <= 0 || header["hash"] != hash || headerHeight != h || header["previousblockhash"] != previous {
			return Checkpoint{}, required()
		}
		events = append(events, PendingEvent{"BLOCK_CONNECTED", map[string]any{"height": h, "block_hash": hash}})
		history[strconv.FormatInt(h, 10)] = hash
		previous = hash
	}
	if ancestor < oldHeight {
		events = append(events, PendingEvent{"CHAIN_REORGANIZED", map[string]any{"common_ancestor": ancestor, "old_height": oldHeight, "new_height": target}})
	}
	if checkpoint["block_hash"] != previous {
		events = append(events, PendingEvent{"CHAIN_TIP_CHANGED", map[string]any{"height": target, "block_hash": previous}})
	}
	ready := target == height
	accounting := false
	cursor := ""
	if ready && p.rpc.Endpoint().Wallet() != "" {
		cursor, accounting, e = p.wallet(ctx, state, &events, chain)
		if e != nil {
			return Checkpoint{}, e
		}
	}
	current, e := p.hash(ctx, "getbestblockhash", nil)
	if e != nil {
		return Checkpoint{}, e
	}
	if current != tip {
		return Checkpoint{}, required()
	}
	retained := map[string]any{}
	for key, value := range history {
		h, e := strconv.ParseInt(key, 10, 32)
		if e != nil {
			return Checkpoint{}, e
		}
		if h >= target-int64(p.options.RecentHistory)+1 {
			retained[key] = value
		}
	}
	state["history"] = retained
	checkpoint["block_height"] = target
	checkpoint["block_hash"] = previous
	checkpoint["recovery_state"] = "RECONCILING"
	if ready {
		checkpoint["recovery_state"] = "READY"
	}
	checkpoint["accounting_complete"] = accounting
	checkpoint["reconciliation_required"] = !ready
	checkpoint["updated_at"] = time.Now().Unix()
	if cursor != "" {
		checkpoint["wallet_id"] = p.rpc.Endpoint().Wallet()
		checkpoint["wallet_cursor"] = cursor
	}
	if e = p.store.Commit(ctx, snapshot, events); e != nil {
		return Checkpoint{}, e
	}
	result, found, e := p.store.Checkpoint(ctx)
	if e != nil {
		return Checkpoint{}, e
	}
	if !found {
		return Checkpoint{}, storageError()
	}
	return result, nil
}
func numericHeight(value any) (int64, error) {
	switch n := value.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	default:
		return signed(value)
	}
}

// Run blocks until caller cancellation or Close. It creates no worker and retries
// only read-only polling, with bounded backoff; consumers retain independent ack.
func (p *Poller) Run(ctx context.Context) error {
	if e := checkContext(ctx); e != nil {
		return e
	}
	if e := p.valid(); e != nil {
		return e
	}
	delay := p.options.Interval
	for {
		if _, e := p.Poll(ctx); e != nil {
			if ctx.Err() != nil {
				return checkContext(ctx)
			}
			if p.stop.Err() != nil {
				return nil
			}
			delay = min(time.Minute, max(15*time.Second, delay*2))
		} else {
			delay = p.options.Interval
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return checkContext(ctx)
		case <-p.stop.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}
func (p *Poller) Consume(ctx context.Context, subscription string, callback func(Event) error, limit int) error {
	if e := p.valid(); e != nil {
		return e
	}
	if callback == nil {
		return invalid()
	}
	events, e := p.store.Read(ctx, subscription, limit)
	if e != nil {
		return e
	}
	for _, event := range events {
		if e = checkContext(ctx); e != nil {
			return e
		}
		if e = callback(event); e != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			saved := p.store.DeliveryFailed(cleanup, subscription, event.Sequence)
			cancel()
			wrapped, _ := sdk.New(sdk.INTERNAL_ERROR, sdk.Options{Cause: e})
			if saved != nil {
				return errors.Join(wrapped, saved)
			}
			return wrapped
		}
		if e = p.store.Acknowledge(ctx, subscription, event.Sequence); e != nil {
			return e
		}
	}
	return nil
}
func (p *Poller) ZMQCapability(ctx context.Context) (rpc.CapabilityState, error) {
	if e := p.valid(); e != nil {
		return rpc.CapabilityUnavailable, e
	}
	value, e := p.rpc.Call(ctx, "getzmqnotifications", nil)
	if e != nil {
		var typed *sdk.Error
		if errors.As(e, &typed) {
			if code, ok := typed.CoreRPCCode(); ok && code == -32601 {
				return rpc.CapabilityUnavailable, nil
			}
		}
		return rpc.CapabilityUnavailable, e
	}
	if _, ok := value.([]any); !ok {
		return rpc.CapabilityUnavailable, invalid()
	}
	return rpc.CapabilityAvailable, nil
}
func (p *Poller) Close() error {
	if p == nil || p.cancel == nil {
		return nil
	}
	p.cancel()
	p.gate.Lock()
	p.gate.Unlock()
	return nil
}
