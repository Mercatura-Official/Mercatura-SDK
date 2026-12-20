// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCoreWalletLifecycleOwnershipAndSecretExclusion(t *testing.T) {
	var issuance atomic.Int32
	var selected addresses.Address
	c, j, root := mockCore(t, func(r rpctest.Request) (rpctest.Reply, bool) {
		switch r.Method {
		case "listwallets":
			return rpctest.Reply{Result: []any{"owned"}}, true
		case "listwalletdir":
			return rpctest.Reply{Result: map[string]any{"wallets": []any{map[string]any{"name": "owned"}}}}, true
		case "createwallet", "loadwallet", "restorewallet":
			return rpctest.Reply{Result: map[string]any{"name": "owned"}}, true
		case "unloadwallet", "walletlock", "walletpassphrase", "backupwallet":
			return rpctest.Reply{Result: nil}, true
		case "getwalletinfo":
			_, wallet := readinessEvidence()
			wallet["walletname"] = "owned"
			wallet["walletversion"] = json.Number("1")
			return rpctest.Reply{Result: wallet}, true
		case "getnewaddress", "getnewmercaweaveaddress":
			issuance.Add(1)
			return rpctest.Reply{Result: selected.String()}, true
		case "getaddressinfo":
			return rpctest.Reply{Result: map[string]any{"ismine": true, "scriptPubKey": hex.EncodeToString(selected.ScriptPubKey())}}, true
		case "getbalances":
			return rpctest.Reply{Result: map[string]any{"mine": map[string]any{"trusted": json.Number("10.01"), "untrusted_pending": json.Number("0.02"), "immature": json.Number("0.03")}, "lastprocessedblock": map[string]any{"hash": syntheticTip}}}, true
		case "getbalance":
			return rpctest.Reply{Result: json.Number("10.01")}, true
		case "listtransactions":
			return rpctest.Reply{Result: []any{map[string]any{"txid": strings.Repeat("34", 32), "amount": json.Number("-0.01"), "confirmations": -2, "category": "send"}}}, true
		case "abortrescan":
			return rpctest.Reply{Result: true}, true
		}
		return rpctest.Reply{}, false
	})
	owner, e := NewCoreWallet(root, j)
	if e != nil {
		t.Fatal(e)
	}
	inventory, e := owner.Inventory(context.Background())
	if e != nil || len(inventory.Loaded) != 1 || len(inventory.Directory) != 1 {
		t.Fatal("wallet inventory", e)
	}
	secret := "owned-test-passphrase-never-journal"
	for _, fn := range []func() error{func() error {
		_, e := owner.Create(context.Background(), "created", secret, WalletOperation{true, "create"})
		return e
	}, func() error {
		_, e := owner.Load(context.Background(), "loaded", WalletOperation{true, "load"})
		return e
	}} {
		if e := fn(); e != nil {
			t.Fatal(e)
		}
	}
	w, e := owner.ForWallet("owned")
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	selected, e = addresses.New(c.rpc.Endpoint().Network(), 2, make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	issued, e := w.Receive(context.Background(), ReceiveOptions{WalletOperation: WalletOperation{true, "receive"}})
	if e != nil || issued.String() != selected.String() {
		t.Fatal("permanent Core issuance", e)
	}
	receipt, e := w.ReceiveReceipt(context.Background(), "receive")
	if e != nil || receipt.String() != issued.String() {
		t.Fatal("original durable issuance receipt", e)
	}
	if _, e = w.Receive(context.Background(), ReceiveOptions{WalletOperation: WalletOperation{true, "receive"}}); !errors.Is(e, sdk.DUPLICATE_OPERATION) || issuance.Load() != 1 {
		t.Fatal("duplicate address issued", e)
	}
	selected, _ = addresses.New(c.rpc.Endpoint().Network(), 3, make([]byte, 32))
	if _, e = w.Receive(context.Background(), ReceiveOptions{WalletOperation: WalletOperation{true, "receive:group"}, MercaWeave: true, Account: 3, Purpose: "change"}); e != nil {
		t.Fatal("Core MercaWeave issuance", e)
	}
	if ready, e := w.Readiness(context.Background(), true); e != nil || !ready.Ready {
		t.Fatal("independent wallet readiness", e)
	}
	if caps, e := w.Capabilities(context.Background()); e != nil || caps["accounting_complete"] != true {
		t.Fatal("capability evidence", e)
	}
	if info, e := w.Info(context.Background()); e != nil || info.WalletName != "owned" {
		t.Fatal("typed wallet info", e)
	}
	if balance, e := w.Balances(context.Background()); e != nil || !balance.Available || balance.Confirmed.Units() != 1001 || balance.UnconfirmedPending.Units() != 2 || balance.Immature.Units() != 3 {
		t.Fatal("exact balances", e)
	}
	if history, e := w.History(context.Background(), 1, 0); e != nil || len(history) != 1 || history[0].Amount.Units() != -1 || history[0].Confirmations != -2 {
		t.Fatal("bounded signed history", e)
	}
	for _, fn := range []func() error{func() error {
		_, e := w.Unlock(context.Background(), secret, 30, WalletOperation{true, "unlock"})
		return e
	}, func() error { _, e := w.Lock(context.Background(), WalletOperation{true, "lock"}); return e }, func() error {
		_, e := w.Backup(context.Background(), "/owned/node-backup", WalletOperation{true, "backup"})
		return e
	}, func() error { _, e := w.AbortRescan(context.Background(), WalletOperation{true, "abort"}); return e }} {
		if e := fn(); e != nil {
			t.Fatal(e)
		}
	}
	for _, id := range []string{"create", "unlock"} {
		record, e := j.Evidence(context.Background(), id)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := json.Marshal(record.Evidence())
		if e != nil || strings.Contains(string(raw), secret) {
			t.Fatal("secret entered durable evidence", e)
		}
	}
	if _, e = w.Unload(context.Background(), WalletOperation{true, "unload"}); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	if root.State() == rpc.Closed {
		t.Fatal("owned child Close closed application root")
	}
	if _, e = w.Info(context.Background()); e == nil {
		t.Fatal("closed child still operational")
	}
	owner.Close()
	if root.State() == rpc.Closed {
		t.Fatal("borrowed root owner closed")
	}
}
func TestCoreRestoreRequiresHistoricalOwnershipAndFullRescan(t *testing.T) {
	for _, full := range []bool{false, true} {
		name := "partial"
		if full {
			name = "full"
		}
		t.Run(name, func(t *testing.T) {
			_, j, root := mockCore(t, func(r rpctest.Request) (rpctest.Reply, bool) {
				switch r.Method {
				case "restorewallet":
					return rpctest.Reply{Result: map[string]any{"name": "restored"}}, true
				case "rescanblockchain":
					return rpctest.Reply{Result: map[string]any{"start_height": r.Parameters[0], "stop_height": 178}}, true
				}
				return rpctest.Reply{}, false
			})
			owner, _ := NewCoreWallet(root, j)
			if _, e := owner.Restore(context.Background(), "restored", "/owned/backup", false, WalletOperation{true, "restore:unacknowledged"}); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
				t.Fatal("ownership acknowledgment bypass", e)
			}
			if _, e := owner.Restore(context.Background(), "restored", "/owned/backup", true, WalletOperation{true, "restore"}); e != nil {
				t.Fatal(e)
			}
			w, e := owner.ForWallet("restored")
			if e != nil {
				t.Fatal(e)
			}
			defer w.Close()
			ready, e := w.Readiness(context.Background(), false)
			if e != nil || ready.Ready || len(ready.Reasons) != 1 || ready.Reasons[0] != "restore_rescan_required" {
				t.Fatal("restoration automatically ready", e)
			}
			start := uint32(1)
			if full {
				start = 0
			}
			_, e = w.Rescan(context.Background(), start, nil, 0, WalletOperation{true, "rescan"})
			if full {
				if e != nil {
					t.Fatal("complete rescan", e)
				}
				ready, e = w.Readiness(context.Background(), false)
				if e != nil || !ready.Ready {
					t.Fatal("verified full rescan did not establish readiness", e)
				}
			} else {
				if !errors.Is(e, sdk.AMBIGUOUS_PAYMENT) {
					t.Fatal("partial mutation outcome overstated", e)
				}
				hold, e := j.HasRecoveryScope(context.Background(), w.operations.scope())
				if e != nil || !hold {
					t.Fatal("partial scan cleared recovery hold", e)
				}
			}
		})
	}
}
func TestCoreWalletRejectsUnsafeNamesPathsAndUnscopedPrivateActions(t *testing.T) {
	_, j, root := mockCore(t, nil)
	owner, _ := NewCoreWallet(root, j)
	for _, name := range []string{"", "../wallet", "a/b", "a\\b", strings.Repeat("a", 129)} {
		if _, e := owner.Create(context.Background(), name, "", WalletOperation{true, "invalid"}); e == nil {
			t.Fatal("unsafe wallet identity")
		}
	}
	if _, e := owner.Lock(context.Background(), WalletOperation{true, "lock"}); !errors.Is(e, sdk.WALLET_REQUIRED) {
		t.Fatal("unscoped lock", e)
	}
	w, e := owner.ForWallet("owned")
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	for _, path := range []string{"relative", "/bad\npath", ""} {
		if _, e = w.Backup(context.Background(), path, WalletOperation{true, "backup"}); e == nil {
			t.Fatal("unsafe node backup path")
		}
	}
	if _, e = w.Unlock(context.Background(), "secret", 0, WalletOperation{true, "unlock"}); e == nil {
		t.Fatal("unbounded unlock policy")
	}
	if _, e = w.History(context.Background(), 1001, 0); e == nil {
		t.Fatal("history page bound")
	}
	if _, e = w.Receive(context.Background(), ReceiveOptions{WalletOperation: WalletOperation{true, "receive"}, Account: 1}); e == nil {
		t.Fatal("Standard PQ account semantics changed")
	}
}
func TestCoreReadinessNeverReturnsReadyAfterChangedOrMissingTip(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		name := "changed_tip"
		if unavailable {
			name = "unavailable_tip"
		}
		t.Run(name, func(t *testing.T) {
			c, j, _ := mockCore(t, func(r rpctest.Request) (rpctest.Reply, bool) {
				if r.Method == "getbestblockhash" {
					if unavailable {
						return rpctest.Reply{Code: -28}, true
					}
					return rpctest.Reply{Result: strings.Repeat("ff", 32)}, true
				}
				return rpctest.Reply{}, false
			})
			readiness, e := RequireWalletReady(context.Background(), c.rpc, false)
			if e == nil || readiness.Ready {
				t.Fatal("failed tip verification reported ready", e)
			}
			wallet, _ := NewCoreWallet(c.rpc, j)
			readiness, e = wallet.Readiness(context.Background(), false)
			if readiness.Ready {
				t.Fatal("public wallet facade reported ready")
			}
			if unavailable && e == nil {
				t.Fatal("transport/Core failure suppressed")
			}
			if !unavailable && (e != nil || len(readiness.Reasons) != 1 || readiness.Reasons[0] != "chain_changed") {
				t.Fatal("reorganization readiness parity", readiness, e)
			}
		})
	}
}
