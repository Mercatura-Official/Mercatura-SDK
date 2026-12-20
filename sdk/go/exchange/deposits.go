// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"errors"
	"math"
	"sort"
	"sync"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func DepositEventIdentity(ctx context.Context, registry *WalletRegistry, alias, role string) (events.Identity, error) {
	ctx, release, e := registry.lease(ctx)
	if e != nil {
		return events.Identity{}, e
	}
	defer release()
	if role == "" {
		role = "deposit"
	}
	binding, e := registry.Select(ctx, role, alias)
	if e != nil {
		return events.Identity{}, e
	}
	digest, e := recordDigest([]any{registry.exchange.Identity().InstanceID(), registry.exchange.NodeID(), alias})
	if e != nil {
		return events.Identity{}, e
	}
	endpoint, e := registry.exchange.state.rpc.Endpoint().ForWallet(binding.Wallet)
	if e != nil {
		return events.Identity{}, e
	}
	return events.StreamIdentity(endpoint, "sdk4-"+digest, "deposits")
}

type DepositMonitorOptions struct {
	StartHeight         int64
	MaximumTransactions int
	WalletRole          string
}

// DepositMonitor borrows permanent stores, registry and journal. It owns only a
// temporary wallet RPC scope and an explicitly driven chain poller. Poll performs
// bounded resumable work. Close cancels/drains reads and never closes borrowed
// custody resources. It does not sign, submit or credit customer funds.
type DepositMonitor struct {
	registry              *WalletRegistry
	exchange              *Exchange
	store                 *Store
	instance, alias, role string
	client                *rpc.Client
	events                *events.Store
	poller                *events.Poller
	maximum               int
	gate                  sync.Mutex
	stop                  context.Context
	cancel                context.CancelFunc
}

const depositSubscription = "sdk4-output-recognition"

func NewDepositMonitor(ctx context.Context, registry *WalletRegistry, alias string, eventStore *events.Store, options DepositMonitorOptions) (*DepositMonitor, error) {
	ctx, release, e := registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if options.StartHeight != 0 || eventStore == nil {
		return nil, invalid()
	}
	if options.MaximumTransactions == 0 {
		options.MaximumTransactions = 128
	}
	if options.MaximumTransactions < 1 || options.MaximumTransactions > 128 {
		return nil, invalid()
	}
	if options.WalletRole == "" {
		options.WalletRole = "deposit"
	}
	identity, e := DepositEventIdentity(ctx, registry, alias, options.WalletRole)
	if e != nil {
		return nil, e
	}
	if !eventStore.Identity().Equal(identity) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	binding, e := registry.Select(ctx, options.WalletRole, alias)
	if e != nil {
		return nil, e
	}
	client, e := registry.exchange.state.rpc.ForWallet(binding.Wallet)
	if e != nil {
		return nil, e
	}
	digest, e := recordDigest([]any{registry.exchange.Identity().InstanceID(), registry.exchange.NodeID(), alias})
	if e != nil {
		client.Close()
		return nil, e
	}
	poller, e := events.NewPoller(client, eventStore, events.PollerOptions{SourceID: "sdk4-" + digest, StreamID: "deposits", RequiredConfirmations: registry.exchange.Policy().DepositConfirmations, WalletJournal: registry.journal, ChainOnly: true})
	if e != nil {
		client.Close()
		return nil, e
	}
	record, e := identity.Record()
	if e != nil {
		poller.Close()
		client.Close()
		return nil, e
	}
	policy := map[string]any{"identity": record, "start_height": 0}
	if options.WalletRole != "deposit" {
		policy["wallet_role"] = options.WalletRole
	}
	store, instance := registry.exchange.state.store, registry.exchange.Identity().InstanceID()
	if e = store.BindMonitor(ctx, instance, alias, policy); e == nil {
		e = eventStore.Subscribe(ctx, depositSubscription)
	}
	if e == nil {
		e = store.BeginHistory(ctx, instance, alias)
	}
	if e != nil {
		poller.Close()
		client.Close()
		return nil, e
	}
	stop, cancel := context.WithCancel(context.Background())
	return &DepositMonitor{registry: registry, exchange: registry.exchange, store: store, instance: instance, alias: alias, role: options.WalletRole, client: client, events: eventStore, poller: poller, maximum: options.MaximumTransactions, stop: stop, cancel: cancel}, nil
}
func (m *DepositMonitor) valid() error {
	if m == nil || m.exchange == nil || m.client == nil || m.poller == nil || m.stop == nil {
		return invalid()
	}
	if m.stop.Err() != nil {
		return financial(sdk.CLIENT_CLOSED)
	}
	return nil
}
func callObject(ctx context.Context, client *rpc.Client, method string, params any) (map[string]any, error) {
	value, e := client.Call(ctx, method, params)
	if e != nil {
		return nil, e
	}
	return rpc.Object(value)
}
func callHash(ctx context.Context, client *rpc.Client, method string, params any) (string, error) {
	value, e := client.Call(ctx, method, params)
	if e != nil {
		return "", e
	}
	hash, e := rpc.HashIdentifier(value)
	return hash.String(), e
}
func (m *DepositMonitor) accounting(ctx context.Context) (tip string, height int64, wallet *transactions.CoreWallet, err error) {
	if e := m.valid(); e != nil {
		return "", 0, nil, e
	}
	_, wallet, _, close, e := m.registry.binding(ctx, m.alias)
	if e != nil {
		return "", 0, nil, e
	}
	defer close()
	chain, e := callObject(ctx, m.client, "getblockchaininfo", nil)
	if e != nil {
		return "", 0, nil, e
	}
	info, e := callObject(ctx, m.client, "getwalletinfo", nil)
	if e != nil {
		return "", 0, nil, e
	}
	hash, e := rpc.HashIdentifier(chain["bestblockhash"])
	if e != nil {
		return "", 0, nil, e
	}
	tip = hash.String()
	height, e = number(chain["blocks"])
	if e != nil || height < 0 || height > math.MaxInt32 {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	headers, e := number(chain["headers"])
	if e != nil || headers != height {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	processed, ok := info["lastprocessedblock"].(map[string]any)
	if !ok {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	processedHeight, e := number(processed["height"])
	if e != nil || processedHeight != height || processed["hash"] != tip || chain["initialblockdownload"] != false || info["scanning"] != false || info["accounting_complete"] != true || info["pq_group_catchup_error"] != "" {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	for _, key := range []string{"pq_group_authentication_pending", "pq_group_catchup_pending", "pq_recovery_pending"} {
		if info[key] != false {
			return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	recovery, ok := info["mercaweave_recovery"].(map[string]any)
	if !ok || recovery["status"] != "complete" || recovery["error"] != "" {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	for _, key := range []string{"authentication_pending", "authentication_failed", "catchup_pending", "catchup_in_progress"} {
		if recovery[key] != false {
			return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	pruned, ok := chain["pruned"].(bool)
	if !ok {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if pruned {
		height, e := number(chain["pruneheight"])
		if e != nil || height > 0 {
			return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	_, scope, e := wallet.PublicBinding()
	if e != nil {
		return "", 0, nil, e
	}
	held, e := m.registry.journal.HasRecoveryScope(ctx, scope)
	if e != nil {
		return "", 0, nil, e
	}
	if held {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	// Return a facade bound to the monitor-owned scope, not the temporary binding
	// scope which is closed above. It borrows the same permanent journal.
	wallet, e = transactions.NewCoreWallet(m.client, m.registry.journal)
	return tip, height, wallet, e
}
func (m *DepositMonitor) transaction(ctx context.Context, txid, tip string, height int64, lease HistoryLease) error {
	value, e := callObject(ctx, m.client, "gettransaction", []any{txid})
	if e != nil {
		var typed *sdk.Error
		if errors.As(e, &typed) {
			if code, ok := typed.CoreRPCCode(); ok && code == -5 {
				if saved := m.store.HistoryObserve(ctx, m.instance, m.alias, lease, txid, DepositObservation{Status: "UNKNOWN"}, nil, true, nil); saved != nil {
					return errors.Join(e, saved)
				}
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
		}
		return e
	}
	hash, e := rpc.HashIdentifier(value["txid"])
	if e != nil || hash.String() != txid {
		return invalid()
	}
	count, e := number(value["confirmations"])
	if e != nil || count < math.MinInt32 || count > math.MaxInt32 {
		return invalid()
	}
	active := false
	block := ""
	var blockHeight *int64
	if blockValue := value["blockhash"]; blockValue != nil {
		hash, e := rpc.HashIdentifier(blockValue)
		if e != nil {
			return e
		}
		block = hash.String()
	}
	if count > 0 {
		if block == "" {
			return invalid()
		}
		header, e := callObject(ctx, m.client, "getblockheader", []any{block})
		if e != nil {
			return e
		}
		h, e := number(header["height"])
		if e != nil || h < 0 || h > height {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		confirmations, e := number(header["confirmations"])
		if e != nil || header["hash"] != block || confirmations != count || height-h+1 != count {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		current, e := callHash(ctx, m.client, "getblockhash", []any{h})
		if e != nil {
			return e
		}
		if current != block {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		blockHeight = &h
		active = true
	}
	conflictsValue, ok := value["walletconflicts"].([]any)
	if !ok || len(conflictsValue) > 128 {
		return invalid()
	}
	conflicts := make([]string, 0, len(conflictsValue))
	for _, v := range conflictsValue {
		hash, e := rpc.HashIdentifier(v)
		if e != nil {
			return e
		}
		conflicts = append(conflicts, hash.String())
	}
	replaced := ""
	if v := value["replaced_by_txid"]; v != nil {
		hash, e := rpc.HashIdentifier(v)
		if e != nil {
			return e
		}
		replaced = hash.String()
	}
	status := "UNCONFIRMED"
	switch {
	case replaced != "":
		status = "REPLACED"
	case count < 0:
		status = "CONFLICTED"
	case active:
		status = "CONFIRMED"
	}
	raw, e := rpc.HexBytes(value["hex"], transactions.MaxRawBytes)
	if e != nil {
		return e
	}
	transaction, e := transactions.Decode(raw, transactions.Limits{MaximumInputs: 100000, MaximumOutputs: 10000})
	if e != nil {
		return e
	}
	if transaction.ID().String() != txid {
		return invalid()
	}
	coinbase := false
	for _, input := range transaction.Inputs() {
		coinbase = coinbase || input.Coinbase()
	}
	if coinbase && count <= 0 {
		status = "ORPHANED"
	}
	current, e := callHash(ctx, m.client, "getbestblockhash", nil)
	if e != nil {
		return e
	}
	if current != tip {
		return financial(sdk.RECONCILIATION_REQUIRED)
	}
	target, e := m.store.HistoryTarget(ctx, m.instance, m.alias)
	if e != nil {
		return e
	}
	if coinbase {
		target = max(target, 101)
	}
	outputs := []HistoryOutput{}
	for _, output := range transaction.Outputs() {
		script := output.Script()
		if len(script) == 34 && (script[0] == 0x52 || script[0] == 0x53) {
			outputs = append(outputs, HistoryOutput{Vout: output.Index(), Amount: output.Amount(), Script: hex.EncodeToString(script), Coinbase: coinbase})
		}
	}
	return m.store.HistoryObserve(ctx, m.instance, m.alias, lease, txid, DepositObservation{Status: status, Confirmations: &count, ActiveChain: &active, BlockHash: block, Conflicts: conflicts, ReplacedBy: replaced}, blockHeight, count < target, outputs)
}
func (m *DepositMonitor) advanceHistory(ctx context.Context, tip string, height int64) (out bool, err error) {
	lease, e := m.store.HistoryClaim(ctx, m.instance, m.alias, 120)
	if e != nil {
		return false, e
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		release := m.store.HistoryRelease(cleanup, m.instance, m.alias, lease)
		cancel()
		if release != nil {
			err = errors.Join(err, release)
			out = false
		}
	}()
	loaded, e := m.store.HistoryState(ctx, m.instance, m.alias)
	if e != nil {
		return false, e
	}
	state, e := loaded.Value()
	if e != nil {
		return false, e
	}
	revision := loaded.Revision
	info, e := callObject(ctx, m.client, "getwalletinfo", nil)
	if e != nil {
		return false, e
	}
	count, e := number(info["txcount"])
	if e != nil || count < 0 || count > math.MaxInt32 {
		return false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	lastCount, e := number(state["last_count"])
	if e != nil {
		return false, e
	}
	if count < lastCount || state["phase"] == "HELD" {
		state["phase"] = "HELD"
		if e = m.store.HistorySave(ctx, m.instance, m.alias, lease, revision, state); e != nil {
			return false, e
		}
		return false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	state["last_count"] = count
	batch, e := m.events.Read(ctx, depositSubscription, m.maximum)
	if e != nil {
		return false, e
	}
	used := 0
	for _, event := range batch {
		payload, e := event.Payload()
		if e != nil {
			return false, e
		}
		if event.Type == "CHAIN_RECONCILIATION_REQUIRED" {
			return false, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if v, exists := payload["txid"]; exists {
			hash, e := rpc.HashIdentifier(v)
			if e != nil {
				return false, e
			}
			if e = m.transaction(ctx, hash.String(), tip, height, lease); e != nil {
				return false, e
			}
		}
		if event.Type == "CHAIN_REORGANIZED" {
			ancestor, e := number(payload["common_ancestor"])
			if e != nil || ancestor < 0 {
				return false, financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			target, e := m.store.HistoryTarget(ctx, m.instance, m.alias)
			if e != nil {
				return false, e
			}
			boundary := max(int64(0), min(ancestor, height-max(target, 101)))
			state["reorg_ancestor"] = boundary
			state["reorg_after"] = []any{boundary, ""}
		}
		if event.Type == "BLOCK_CONNECTED" {
			hash, e := rpc.HashIdentifier(payload["block_hash"])
			if e != nil {
				return false, e
			}
			block := hash.String()
			position := int64(0)
			if current, ok := state["event_work"].(map[string]any); ok && current["sequence"] == event.Sequence && current["block"] == block {
				position, e = number(current["position"])
				if e != nil {
					return false, e
				}
			}
			value, e := callObject(ctx, m.client, "getblock", []any{block, 1})
			if e != nil {
				return false, e
			}
			txids, ok := value["tx"].([]any)
			if !ok || len(txids) > 100000 || position < 0 || position > int64(len(txids)) {
				return false, financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			end := min(int64(len(txids)), position+int64(m.maximum-used))
			for position < end {
				txid, e := rpc.HashIdentifier(txids[position])
				if e != nil {
					return false, e
				}
				known, e := m.store.HistoryContains(ctx, m.instance, m.alias, txid.String())
				if e != nil {
					return false, e
				}
				if known {
					if e = m.transaction(ctx, txid.String(), tip, height, lease); e != nil {
						return false, e
					}
				}
				position++
				used++
			}
			if position < int64(len(txids)) {
				state["event_work"] = map[string]any{"sequence": event.Sequence, "block": block, "position": position}
				break
			}
			state["event_work"] = nil
		}
		if e = m.store.HistorySave(ctx, m.instance, m.alias, lease, revision, state); e != nil {
			return false, e
		}
		revision++
		if e = m.events.Acknowledge(ctx, depositSubscription, event.Sequence); e != nil {
			return false, e
		}
		if used >= m.maximum {
			break
		}
	}
	if state["reorg_ancestor"] != nil {
		ancestor, e := currentInteger(state["reorg_ancestor"])
		if e != nil {
			return false, e
		}
		cursor, ok := state["reorg_after"].([]any)
		if !ok || len(cursor) != 2 {
			return false, invalid()
		}
		after, e := currentInteger(cursor[0])
		if e != nil {
			return false, e
		}
		key, ok := cursor[1].(string)
		if !ok {
			return false, invalid()
		}
		rows, e := m.store.HistoryPage(ctx, m.instance, m.alias, HistoryPageOptions{Kind: "affected", AfterTxID: key, AfterHeight: after, Ancestor: &ancestor, Limit: m.maximum})
		if e != nil {
			return false, e
		}
		for _, row := range rows {
			if e = m.transaction(ctx, row.TxID, tip, height, lease); e != nil {
				return false, e
			}
			state["reorg_after"] = []any{row.Height, row.TxID}
		}
		if len(rows) < m.maximum {
			state["reorg_ancestor"] = nil
			state["reorg_after"] = []any{-1, ""}
		}
	} else {
		offset, e := number(state["offset"])
		if e != nil {
			return false, e
		}
		value, e := m.client.Call(ctx, "listtransactions", []any{"*", m.maximum, offset, false})
		if e != nil {
			return false, e
		}
		rows, ok := value.([]any)
		if !ok || len(rows) > m.maximum {
			return false, financial(sdk.STORAGE_ERROR)
		}
		unique := map[string]bool{}
		for _, row := range rows {
			m, ok := row.(map[string]any)
			if !ok {
				return false, invalid()
			}
			hash, e := rpc.HashIdentifier(m["txid"])
			if e != nil {
				return false, e
			}
			unique[hash.String()] = true
		}
		ids := make([]string, 0, len(unique))
		for hash := range unique {
			ids = append(ids, hash)
		}
		sort.Strings(ids)
		for _, txid := range ids {
			if e = m.transaction(ctx, txid, tip, height, lease); e != nil {
				return false, e
			}
		}
		offset += int64(len(rows))
		if offset > math.MaxInt32 {
			return false, financial(sdk.STORAGE_ERROR)
		}
		state["offset"] = offset
		history, e := m.store.HistoryState(ctx, m.instance, m.alias)
		if e != nil {
			return false, e
		}
		if len(rows) < m.maximum {
			state["offset"] = 0
			if history.Known == count {
				state["phase"] = "HEAD"
			} else {
				state["phase"] = "BOOTSTRAP"
			}
		} else if state["phase"] == "HEAD" && history.Known == count {
			state["offset"] = 0
		}
		after, ok := state["watch_after"].(string)
		if !ok {
			return false, invalid()
		}
		active, e := m.store.HistoryPage(ctx, m.instance, m.alias, HistoryPageOptions{Kind: "watch", AfterTxID: after, Limit: m.maximum})
		if e != nil {
			return false, e
		}
		for _, row := range active {
			if e = m.transaction(ctx, row.TxID, tip, height, lease); e != nil {
				return false, e
			}
		}
		state["watch_after"] = ""
		if len(active) == m.maximum {
			state["watch_after"] = active[len(active)-1].TxID
		}
	}
	addressesReady, e := m.store.HistoryMatchAddresses(ctx, m.instance, m.alias, lease, m.maximum, height)
	if e != nil {
		return false, e
	}
	state["tip"] = tip
	state["height"] = height
	current, e := callHash(ctx, m.client, "getbestblockhash", nil)
	if e != nil {
		return false, e
	}
	if current != tip {
		return false, financial(sdk.RECONCILIATION_REQUIRED)
	}
	final, e := callObject(ctx, m.client, "getwalletinfo", nil)
	if e != nil {
		return false, e
	}
	finalCount, e := number(final["txcount"])
	if e != nil {
		return false, e
	}
	if e = m.store.HistorySave(ctx, m.instance, m.alias, lease, revision, state); e != nil {
		return false, e
	}
	historyReady, e := m.store.HistoryReady(ctx, m.instance, m.alias, count)
	if e != nil {
		return false, e
	}
	return finalCount == count && state["reorg_ancestor"] == nil && state["event_work"] == nil && addressesReady && historyReady, nil
}
func currentInteger(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	default:
		return number(value)
	}
}
func (m *DepositMonitor) Poll(ctx context.Context) (out MonitorState, err error) {
	if e := m.valid(); e != nil {
		return out, e
	}
	ctx, release, err := m.exchange.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !m.gate.TryLock() {
		return out, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer m.gate.Unlock()
	if e := m.valid(); e != nil {
		return out, e
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(m.stop, cancel)
	defer stop()
	defer func() {
		if err != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			hold := m.store.UpdateMonitor(cleanup, m.instance, m.alias, MonitorState{Status: "RECONCILIATION_REQUIRED"})
			cancel()
			if hold != nil {
				err = errors.Join(err, hold)
			}
		}
	}()
	prior, e := m.store.Monitor(ctx, m.instance, m.alias)
	if e != nil {
		return out, e
	}
	prior.Status = "RECONCILING"
	if e = m.store.UpdateMonitor(ctx, m.instance, m.alias, prior); e != nil {
		return out, e
	}
	tip, height, _, e := m.accounting(ctx)
	if e != nil {
		return out, e
	}
	batch, e := m.events.Read(ctx, depositSubscription, m.maximum)
	if e != nil {
		return out, e
	}
	checkpoint, hasCheckpoint, e := m.events.Checkpoint(ctx)
	if e != nil {
		return out, e
	}
	if len(batch) == 0 {
		checkpoint, e = m.poller.Poll(ctx)
		if e != nil {
			return out, e
		}
		hasCheckpoint = true
	}
	historyReady, e := m.advanceHistory(ctx, tip, height)
	if e != nil {
		return out, e
	}
	pending, e := m.events.Read(ctx, depositSubscription, 1)
	if e != nil {
		return out, e
	}
	current, _, _, e := m.accounting(ctx)
	if e != nil {
		return out, e
	}
	if current != tip {
		return out, financial(sdk.RECONCILIATION_REQUIRED)
	}
	unresolved, e := m.registry.journal.HasUnresolved(ctx)
	if e != nil {
		return out, e
	}
	ready := false
	if hasCheckpoint && checkpoint.Ready() {
		value, e := checkpoint.Record()
		if e != nil {
			return out, e
		}
		observed, e := number(value["block_height"])
		if e != nil {
			return out, e
		}
		ready = value["block_hash"] == tip && observed == height && historyReady && len(pending) == 0 && !unresolved
	}
	status := "RECONCILING"
	if ready {
		status = "READY"
	}
	after := ""
	if historyReady {
		after = "~"
	}
	out = MonitorState{Status: status, Tip: tip, ScanDigest: "normalized-core-history-v1", ScanAfter: after}
	if e = m.store.UpdateMonitor(ctx, m.instance, m.alias, out); e != nil {
		return MonitorState{}, e
	}
	return out, nil
}
func (m *DepositMonitor) Close() error {
	if m == nil || m.cancel == nil {
		return nil
	}
	m.cancel()
	m.poller.Close()
	m.gate.Lock()
	defer m.gate.Unlock()
	return m.client.Close()
}
