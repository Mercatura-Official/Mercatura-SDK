// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/jsonvalue"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// CoreWallet borrows an explicitly selected Core RPC scope and permanent journal.
// It holds no independent private key, creates no worker, and does nothing on import.
// Its zero value is invalid. Close the RPC owner and journal explicitly.
type CoreWallet struct {
	operations *Client
	ownsScope  bool
}

// PublicBinding returns copied noncredential routing/identity evidence for
// permanent higher-level custody bindings. It performs no RPC or financial action.
// The endpoint is immutable and the returned scope is caller-owned.
func (w *CoreWallet) PublicBinding() (rpc.Endpoint, map[string]any, error) {
	if e := w.scoped(); e != nil {
		return rpc.Endpoint{}, nil, e
	}
	// scope() is SDK-generated and contains native integer activation heights.
	// The public-observation copier intentionally redacts arbitrary application
	// object types, including native integers. Canonical round-trip this trusted
	// exact record so its integers survive as json.Number without accepting any
	// private handles or relaxing the general observation-copy boundary.
	raw, e := canonicalRecord(w.operations.scope())
	if e != nil {
		return rpc.Endpoint{}, nil, e
	}
	value, e := (rpc.Codec{ResponseLimit: 4096}).Decode([]byte(raw))
	if e != nil {
		return rpc.Endpoint{}, nil, e
	}
	scope, e := rpc.Object(value)
	if e != nil {
		return rpc.Endpoint{}, nil, e
	}
	return w.operations.rpc.Endpoint(), scope, nil
}

func NewCoreWallet(client *rpc.Client, journal *Journal) (*CoreWallet, error) {
	c, e := New(client, journal)
	if e != nil {
		return nil, e
	}
	return &CoreWallet{operations: c}, nil
}
func (w *CoreWallet) check() error {
	if w == nil || w.operations == nil {
		return failure.New(sdk.INVALID_CONFIGURATION)
	}
	return w.operations.check()
}
func (w *CoreWallet) scoped() error {
	if e := w.check(); e != nil {
		return e
	}
	if w.operations.rpc.Endpoint().Wallet() == "" {
		return failure.New(sdk.WALLET_REQUIRED)
	}
	return nil
}

var walletName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func secretValid(s string) bool {
	return len(s) > 0 && len(s) <= 4096 && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}
func nodePathValid(s string) bool {
	if len(s) < 1 || len(s) > 4096 || !utf8.ValidString(s) {
		return false
	}
	for _, c := range s {
		if c < 32 {
			return false
		}
	}
	return filepath.IsAbs(s) || len(s) >= 3 && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) && s[1] == ':' && (s[2] == '\\' || s[2] == '/') || strings.HasPrefix(s, `\\`)
}

// WalletOperation's zero value cannot mutate a wallet or issue an address.
type WalletOperation struct {
	Authorize   bool
	OperationID string
}

func walletMutation[T any](ctx context.Context, w *CoreWallet, method string, params any, o WalletOperation, evidence map[string]any, decode func(any) (T, error)) (T, error) {
	var zero T
	if e := w.check(); e != nil {
		return zero, e
	}
	if e := authorize(o.Authorize); e != nil {
		return zero, e
	}
	evidence["method"] = method
	return operation(ctx, w.operations, method, params, o.OperationID, "wallet_mutation", evidence, decode)
}
func identity(value any) (any, error) { return value, nil }

// ForWallet returns a borrowed shared-transport scope. The returned child RPC
// lifetime is bounded by its root owner; it creates no new background resource.
func (w *CoreWallet) ForWallet(name string) (*CoreWallet, error) {
	if e := w.check(); e != nil {
		return nil, e
	}
	if !walletName.MatchString(name) {
		return nil, bad()
	}
	client, e := w.operations.rpc.ForWallet(name)
	if e != nil {
		return nil, e
	}
	result, e := NewCoreWallet(client, w.operations.journal)
	if e != nil {
		client.Close()
		return nil, e
	}
	result.ownsScope = true
	return result, nil
}

// Close releases an owned child scope; borrowed root resources remain the explicit
// application owner's responsibility. Closing during dispatch preserves ambiguity.
func (w *CoreWallet) Close() error {
	if w == nil || w.operations == nil || !w.ownsScope {
		return nil
	}
	return w.operations.rpc.Close()
}

type WalletInventory struct {
	Loaded    []string
	Directory []any
}

func (w *CoreWallet) Inventory(ctx context.Context) (WalletInventory, error) {
	if e := w.check(); e != nil {
		return WalletInventory{}, e
	}
	if w.operations.rpc.Endpoint().Wallet() != "" {
		return WalletInventory{}, bad()
	}
	loaded, e := w.operations.rpc.Call(ctx, "listwallets", nil)
	if e != nil {
		return WalletInventory{}, e
	}
	rows, ok := loaded.([]any)
	if !ok || len(rows) > 10000 {
		return WalletInventory{}, bad()
	}
	result := WalletInventory{Loaded: make([]string, len(rows))}
	for i, v := range rows {
		s, ok := v.(string)
		if !ok {
			return WalletInventory{}, bad()
		}
		result.Loaded[i] = s
	}
	directory, e := w.operations.rpc.Call(ctx, "listwalletdir", nil)
	if e != nil {
		return result, e
	}
	result.Directory, e = rpc.ArrayField(directory, "wallets")
	if e != nil || len(result.Directory) > 10000 {
		return WalletInventory{}, bad()
	}
	return result, nil
}
func (w *CoreWallet) Create(ctx context.Context, name, passphrase string, o WalletOperation) (any, error) {
	if e := w.check(); e != nil {
		return nil, e
	}
	if w.operations.rpc.Endpoint().Wallet() != "" || !walletName.MatchString(name) || passphrase != "" && !secretValid(passphrase) {
		return nil, bad()
	}
	params := map[string]any{"wallet_name": name, "load_on_startup": false}
	if passphrase != "" {
		params["passphrase"] = passphrase
	}
	return walletMutation(ctx, w, "createwallet", params, o, map[string]any{"wallet": name}, identity)
}
func (w *CoreWallet) Load(ctx context.Context, name string, o WalletOperation) (any, error) {
	if e := w.check(); e != nil {
		return nil, e
	}
	if w.operations.rpc.Endpoint().Wallet() != "" || !walletName.MatchString(name) {
		return nil, bad()
	}
	return walletMutation(ctx, w, "loadwallet", []any{name, false}, o, map[string]any{"wallet": name}, identity)
}
func (w *CoreWallet) Unload(ctx context.Context, o WalletOperation) (any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	return walletMutation(ctx, w, "unloadwallet", []any{w.operations.rpc.Endpoint().Wallet(), false}, o, map[string]any{}, identity)
}
func (w *CoreWallet) Info(ctx context.Context) (rpc.WalletInfo, error) {
	if e := w.scoped(); e != nil {
		return rpc.WalletInfo{}, e
	}
	return w.operations.typed.WalletInfo(ctx)
}
func (w *CoreWallet) Readiness(ctx context.Context, mercaweave bool) (WalletReadiness, error) {
	if e := w.scoped(); e != nil {
		return WalletReadiness{}, e
	}
	hold, e := w.operations.journal.HasRecoveryScope(ctx, w.operations.scope())
	if e != nil {
		return WalletReadiness{}, e
	}
	if hold {
		return WalletReadiness{Reasons: []string{"restore_rescan_required"}}, nil
	}
	value, e := RequireWalletReady(ctx, w.operations.rpc, mercaweave)
	if errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) && !value.Ready && len(value.Reasons) > 0 {
		return value, nil
	}
	return value, e
}
func (w *CoreWallet) Capabilities(ctx context.Context) (map[string]any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	v, e := w.operations.rpc.Call(ctx, "getwalletinfo", nil)
	if e != nil {
		return nil, e
	}
	object, e := rpc.Object(v)
	if e != nil {
		return nil, e
	}
	result := map[string]any{}
	for _, key := range []string{"pq_capabilities", "mercaweave_recovery", "accounting_complete", "pq_recovery_pending", "pq_group_authentication_pending", "pq_group_catchup_pending"} {
		if value, ok := object[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

type WalletBalances struct {
	Available                                        bool
	Confirmed, Trusted, UnconfirmedPending, Immature *amounts.Amount
	ObservedTip                                      *BlockHash
	Reason                                           string
}

func (w *CoreWallet) Balances(ctx context.Context) (WalletBalances, error) {
	if e := w.scoped(); e != nil {
		return WalletBalances{}, e
	}
	hold, e := w.operations.journal.HasRecoveryScope(ctx, w.operations.scope())
	if e != nil {
		return WalletBalances{}, e
	}
	if hold {
		return WalletBalances{Reason: "restore_rescan_required"}, nil
	}
	v, e := w.operations.rpc.Call(ctx, "getwalletinfo", nil)
	if e != nil {
		return WalletBalances{}, e
	}
	info, e := rpc.Object(v)
	if e != nil {
		return WalletBalances{}, e
	}
	if info["accounting_complete"] != true {
		return WalletBalances{Reason: "accounting_incomplete"}, nil
	}
	v, e = w.operations.rpc.Call(ctx, "getbalances", nil)
	if e != nil {
		return WalletBalances{}, e
	}
	mineValue, e := rpc.FieldValue(v, "mine")
	if e != nil {
		return WalletBalances{}, e
	}
	mine, e := rpc.Object(mineValue)
	if e != nil {
		return WalletBalances{}, e
	}
	confirmedValue, e := w.operations.rpc.Call(ctx, "getbalance", []any{"*", 1, false, false})
	if e != nil {
		return WalletBalances{}, e
	}
	token, e := rpcNumber(confirmedValue)
	if e != nil {
		return WalletBalances{}, e
	}
	confirmed, e := amounts.FromRPC(token)
	if e != nil {
		return WalletBalances{}, e
	}
	parse := func(key string) (*amounts.Amount, error) {
		token, e := rpcNumber(mine[key])
		if e != nil {
			return nil, e
		}
		a, e := amounts.FromRPC(token)
		return &a, e
	}
	trusted, e := parse("trusted")
	if e != nil {
		return WalletBalances{}, e
	}
	pending, e := parse("untrusted_pending")
	if e != nil {
		return WalletBalances{}, e
	}
	immature, e := parse("immature")
	if e != nil {
		return WalletBalances{}, e
	}
	processed, e := rpc.FieldValue(v, "lastprocessedblock")
	if e != nil {
		return WalletBalances{}, e
	}
	hashValue, e := rpc.FieldValue(processed, "hash")
	if e != nil {
		return WalletBalances{}, e
	}
	hash, e := rpc.HashIdentifier(hashValue)
	if e != nil {
		return WalletBalances{}, e
	}
	tip := BlockHash(hash)
	after, e := w.operations.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return WalletBalances{}, e
	}
	if after != tip.String() {
		return WalletBalances{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	return WalletBalances{true, &confirmed, trusted, pending, immature, &tip, ""}, nil
}

type ReceiveOptions struct {
	WalletOperation
	Label      string
	MercaWeave bool
	Account    uint32
	Purpose    string
}

func (w *CoreWallet) Receive(ctx context.Context, o ReceiveOptions) (addresses.Address, error) {
	if e := w.scoped(); e != nil {
		return addresses.Address{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return addresses.Address{}, e
	}
	purpose := o.Purpose
	if purpose == "" {
		purpose = "receive"
	}
	if !utf8.ValidString(o.Label) || len([]rune(o.Label)) > 128 || purpose != "receive" && purpose != "change" && purpose != "mining" || !o.MercaWeave && (o.Account != 0 || purpose != "receive") {
		return addresses.Address{}, bad()
	}
	if _, e := RequireWalletReady(ctx, w.operations.rpc, o.MercaWeave); e != nil {
		return addresses.Address{}, e
	}
	method := "getnewaddress"
	version := byte(2)
	params := []any{o.Label}
	if o.MercaWeave {
		method = "getnewmercaweaveaddress"
		version = 3
		params = []any{o.Label, o.Account, purpose}
	}
	return walletMutation(ctx, w, method, params, o.WalletOperation, map[string]any{"mercaweave": o.MercaWeave, "account": o.Account, "purpose": purpose}, func(v any) (addresses.Address, error) {
		text, ok := v.(string)
		if !ok {
			return addresses.Address{}, bad()
		}
		a, e := addresses.Parse(text, w.operations.rpc.Endpoint().Network())
		if e != nil {
			return addresses.Address{}, e
		}
		if a.WitnessVersion() != version {
			return addresses.Address{}, bad()
		}
		return a, nil
	})
}
func (w *CoreWallet) AddressInfo(ctx context.Context, a addresses.Address) (map[string]any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	text, e := w.operations.address(a)
	if e != nil {
		return nil, e
	}
	v, e := w.operations.rpc.Call(ctx, "getaddressinfo", []any{text})
	if e != nil {
		return nil, e
	}
	return rpc.Object(v)
}

type WalletHistoryEntry struct {
	ID            TransactionID
	Amount        amounts.SignedAmount
	Confirmations Confirmations
	Category      string
	additional    map[string]any
}

func (e WalletHistoryEntry) AdditionalFields() map[string]any {
	if e.additional == nil {
		return nil
	}
	return rpcClone(e.additional)
}
func rpcClone(v map[string]any) map[string]any { return jsonvalue.Copy(v).(map[string]any) }

func (w *CoreWallet) History(ctx context.Context, count, skip int) ([]WalletHistoryEntry, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	if count < 1 || count > 1000 || skip < 0 || skip > 1000000 {
		return nil, bad()
	}
	v, e := w.operations.rpc.Call(ctx, "listtransactions", []any{"*", count, skip, false})
	if e != nil {
		return nil, e
	}
	rows, ok := v.([]any)
	if !ok || len(rows) > count {
		return nil, bad()
	}
	result := make([]WalletHistoryEntry, len(rows))
	for i, row := range rows {
		o, e := rpc.Object(row)
		if e != nil {
			return nil, e
		}
		hash, e := rpc.HashIdentifier(o["txid"])
		if e != nil {
			return nil, e
		}
		token, e := rpcNumber(o["amount"])
		if e != nil {
			return nil, e
		}
		amount, e := amounts.SignedFromRPC(token)
		if e != nil {
			return nil, e
		}
		confirm, e := rpc.IntegerField(o, "confirmations")
		if e != nil {
			return nil, e
		}
		category, e := rpc.StringField(o, "category")
		if e != nil {
			return nil, e
		}
		result[i] = WalletHistoryEntry{TransactionID(hash), amount, Confirmations(confirm), category, o}
	}
	return result, nil
}
func (w *CoreWallet) Lock(ctx context.Context, o WalletOperation) (any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	return walletMutation(ctx, w, "walletlock", []any{}, o, map[string]any{}, identity)
}
func (w *CoreWallet) Unlock(ctx context.Context, passphrase string, seconds uint32, o WalletOperation) (any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	if !secretValid(passphrase) || seconds < 1 || seconds > 100000000 {
		return nil, bad()
	}
	return walletMutation(ctx, w, "walletpassphrase", []any{passphrase, seconds}, o, map[string]any{"seconds": seconds}, identity)
}
func (w *CoreWallet) Backup(ctx context.Context, nodePath string, o WalletOperation) (any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	if !nodePathValid(nodePath) {
		return nil, bad()
	}
	return walletMutation(ctx, w, "backupwallet", []any{nodePath}, o, map[string]any{"node_path": nodePath}, identity)
}
func (w *CoreWallet) Restore(ctx context.Context, name, nodePath string, issuedRangesReconciled bool, o WalletOperation) (any, error) {
	if e := w.check(); e != nil {
		return nil, e
	}
	if w.operations.rpc.Endpoint().Wallet() != "" || !walletName.MatchString(name) || !nodePathValid(nodePath) {
		return nil, bad()
	}
	if !issuedRangesReconciled {
		return nil, failure.New(sdk.FINANCIAL_READINESS_FAILED)
	}
	return walletMutation(ctx, w, "restorewallet", []any{name, nodePath, false}, o, map[string]any{"wallet": name, "node_path": nodePath, "issued_ranges_reconciled": true}, identity)
}
func (w *CoreWallet) Rescan(ctx context.Context, start uint32, stop *uint32, readinessTimeout time.Duration, o WalletOperation) (map[string]any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	if start >= 1<<31 || stop != nil && (*stop < start || *stop >= 1<<31) || readinessTimeout < 0 || readinessTimeout > 60*time.Second {
		return nil, bad()
	}
	release, e := w.operations.journal.retain()
	if e != nil {
		return nil, e
	}
	defer release()
	params := []any{start}
	var stopEvidence any
	if stop != nil {
		params = append(params, *stop)
		stopEvidence = *stop
	}
	full := false
	result, e := walletMutation(ctx, w, "rescanblockchain", params, o, map[string]any{"start": start, "stop": stopEvidence}, func(v any) (map[string]any, error) {
		object, e := rpc.Object(v)
		if e != nil {
			return nil, e
		}
		first, e := rpc.IntegerField(object, "start_height")
		if e != nil {
			return nil, e
		}
		lastValue, e := rpc.FieldValue(object, "stop_height")
		if e != nil {
			return nil, e
		}
		chainValue, e := w.operations.rpc.Call(ctx, "getblockchaininfo", nil)
		if e != nil {
			return nil, e
		}
		chain, e := rpc.Object(chainValue)
		if e != nil {
			return nil, e
		}
		height, e := rpc.IntegerField(chain, "blocks")
		if e != nil {
			return nil, e
		}
		last, ok := lastValue.(json.Number)
		lastHeight, parseError := last.Int64()
		if first == 0 && ok && parseError == nil && lastHeight == height {
			deadline := time.Now().Add(readinessTimeout)
			for {
				currentValue, e := w.operations.rpc.Call(ctx, "getblockchaininfo", nil)
				if e != nil {
					return nil, e
				}
				current, e := rpc.Object(currentValue)
				if e != nil {
					return nil, e
				}
				walletValue, e := w.operations.rpc.Call(ctx, "getwalletinfo", nil)
				if e != nil {
					return nil, e
				}
				wallet, e := rpc.Object(walletValue)
				if e != nil {
					return nil, e
				}
				ready := EvaluateWalletReadiness(current, wallet, false)
				if current["bestblockhash"] != chain["bestblockhash"] {
					return nil, failure.New(sdk.FINANCIAL_READINESS_FAILED)
				}
				if ready.Ready {
					tip, e := w.operations.rpc.Call(ctx, "getbestblockhash", nil)
					if e != nil {
						return nil, e
					}
					if ready.ObservedTip == nil || tip != ready.ObservedTip.String() {
						return nil, failure.New(sdk.FINANCIAL_READINESS_FAILED)
					}
					full = true
					return object, nil
				}
				transient := wallet["pq_group_catchup_pending"] == true
				for _, reason := range ready.Reasons {
					transient = transient && (reason == "accounting_incomplete" || reason == "pq_group_catchup_pending" || reason == "recovery_incomplete")
				}
				remaining := time.Until(deadline)
				if !transient || remaining <= 0 {
					return nil, failure.New(sdk.FINANCIAL_READINESS_FAILED)
				}
				timer := time.NewTimer(min(200*time.Millisecond, remaining))
				select {
				case <-ctx.Done():
					timer.Stop()
					return nil, ctx.Err()
				case <-timer.C:
				}
			}
		}
		held, e := w.operations.journal.HasRecoveryScope(ctx, w.operations.scope())
		if e != nil {
			return nil, e
		}
		if held {
			return nil, failure.New(sdk.FINANCIAL_READINESS_FAILED)
		}
		return object, nil
	})
	if e != nil {
		return result, e
	}
	if full {
		if e = w.operations.journal.completeRecoveryHeld(ctx, w.operations.scope()); e != nil {
			return result, e
		}
	}
	return result, nil
}
func (w *CoreWallet) ScanProgress(ctx context.Context) (rpc.Field[any], error) {
	info, e := w.Info(ctx)
	return info.Scanning(), e
}
func (w *CoreWallet) AbortRescan(ctx context.Context, o WalletOperation) (any, error) {
	if e := w.scoped(); e != nil {
		return nil, e
	}
	return walletMutation(ctx, w, "abortrescan", []any{}, o, map[string]any{}, identity)
}

// ReceiveReceipt recovers only the original durable issuance result. A current
// Core ownership/script observation is required before resolving an uncertain
// issuance; this never asks Core to issue another address.
func (w *CoreWallet) ReceiveReceipt(ctx context.Context, id string) (addresses.Address, error) {
	if e := w.scoped(); e != nil {
		return addresses.Address{}, e
	}
	j := w.operations.journal
	release, e := j.retain()
	if e != nil {
		return addresses.Address{}, e
	}
	defer release()
	record, e := j.evidenceHeld(ctx, id)
	if e != nil {
		return addresses.Address{}, e
	}
	if record == nil || record.Kind != "wallet_mutation" {
		return addresses.Address{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	method, ok := record.payload["method"].(string)
	if !ok || method != "getnewaddress" && method != "getnewmercaweaveaddress" {
		return addresses.Address{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	expected, e := canonicalRecord(w.operations.scope())
	if e != nil {
		return addresses.Address{}, e
	}
	actual, e := canonicalRecord(record.payload["scope"])
	if e != nil || expected != actual {
		return addresses.Address{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	artifact, e := j.ResultEvidence(ctx, id)
	if e != nil {
		return addresses.Address{}, e
	}
	text, ok := artifact["address"].(string)
	if !ok {
		return addresses.Address{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	address, e := addresses.Parse(text, w.operations.rpc.Endpoint().Network())
	if e != nil {
		return addresses.Address{}, e
	}
	want := byte(2)
	if method == "getnewmercaweaveaddress" {
		want = 3
	}
	if address.WitnessVersion() != want {
		return addresses.Address{}, bad()
	}
	info, e := w.AddressInfo(ctx, address)
	if e != nil {
		return addresses.Address{}, e
	}
	if info["ismine"] != true || info["scriptPubKey"] != hex.EncodeToString(address.ScriptPubKey()) {
		return addresses.Address{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	if e = j.reconcileAddressHeld(ctx, id, w.operations.scope(), method); e != nil {
		return addresses.Address{}, e
	}
	return address, nil
}
