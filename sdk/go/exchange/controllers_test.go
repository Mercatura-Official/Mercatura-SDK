// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type exchangeControllerFixture struct {
	registry       *WalletRegistry
	allocator      *AddressAllocator
	exchange       *Exchange
	store          *Store
	journal        *transactions.Journal
	anchor         addresses.Address
	root           string
	mu             sync.Mutex
	issued         map[string]string
	issuances      int
	disconnectNext bool
	watch          bool
	ready          bool
	transactions   map[string]map[string]any
	balance        int64
	// Called under mu, solely for owned synthetic controller qualification.
	handler func(rpctest.Request) (rpctest.Reply, bool)
}

func (f *exchangeControllerFixture) blockHash(height int64) string {
	if height <= 0 {
		return f.anchor.Network().GenesisHash()
	}
	if height == 178 {
		return strings.Repeat("a", 64)
	}
	return fmt.Sprintf("%064x", height)
}

func exchangeControllers(t *testing.T, policies ...Policy) *exchangeControllerFixture {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("owned SQLite fixture requires cgo")
	}
	dir := t.TempDir()
	if owned := os.Getenv("SDK10_EXCHANGE_CRASH_DIRECTORY"); owned != "" {
		marker, e := os.ReadFile(filepath.Join(owned, "OWNER.json"))
		if e != nil {
			t.Fatal(e)
		}
		var record map[string]string
		if json.Unmarshal(marker, &record) != nil || record["owner"] != "SDK10_EXCHANGE_SIGKILL" || record["nonce"] != os.Getenv("SDK10_EXCHANGE_CRASH_NONCE") {
			t.Fatal("owned crash fixture rejected")
		}
		dir = owned
	}
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	fixture := &exchangeControllerFixture{root: dir, issued: map[string]string{}, ready: true, transactions: map[string]map[string]any{}}
	node, root := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		fixture.mu.Lock()
		defer fixture.mu.Unlock()
		if request.Method == "gettransaction" && request.Named != nil {
			request.Parameters = []any{request.Named["txid"]}
		}
		if fixture.handler != nil {
			if reply, handled := fixture.handler(request); handled {
				if reply.Code != 0 {
					t.Log("owned synthetic RPC rejection", request.Method, reply.Code, len(request.Parameters))
				}
				return reply
			}
		}
		tip := strings.Repeat("a", 64)
		switch request.Method {
		case "getblockchaininfo":
			return rpctest.Reply{Result: map[string]any{"chain": "regtest", "blocks": 178, "headers": 178, "bestblockhash": tip, "initialblockdownload": false, "pruned": false}}
		case "getnetworkinfo":
			return rpctest.Reply{Result: map[string]any{"version": 10004, "subversion": "/owned-qualification:1.0.4/", "protocolversion": 70016, "networkactive": false, "connections": 0}}
		case "getbestblockhash":
			return rpctest.Reply{Result: tip}
		case "getblockhash":
			height, _ := request.Parameters[0].(json.Number).Int64()
			return rpctest.Reply{Result: fixture.blockHash(height)}
		case "getblockheader":
			for height := int64(0); height <= 178; height++ {
				if fixture.blockHash(height) == request.Parameters[0] {
					return rpctest.Reply{Result: map[string]any{"hash": fixture.blockHash(height), "height": height, "confirmations": 179 - height, "previousblockhash": fixture.blockHash(height - 1)}}
				}
			}
			return rpctest.Reply{Code: -5}
		case "getblock":
			return rpctest.Reply{Result: map[string]any{"tx": []any{}}}
		case "listtransactions":
			maximum, _ := request.Parameters[1].(json.Number).Int64()
			offset, _ := request.Parameters[2].(json.Number).Int64()
			ids := make([]string, 0, len(fixture.transactions))
			for txid := range fixture.transactions {
				ids = append(ids, txid)
			}
			sort.Strings(ids)
			rows := []any{}
			for i := offset; i < int64(len(ids)) && i < offset+maximum; i++ {
				rows = append(rows, map[string]any{"txid": ids[i]})
			}
			return rpctest.Reply{Result: rows}
		case "gettransaction":
			row, ok := fixture.transactions[request.Parameters[0].(string)]
			if !ok {
				return rpctest.Reply{Code: -5}
			}
			return rpctest.Reply{Result: row}
		case "getwalletinfo":
			return rpctest.Reply{Result: map[string]any{"walletname": "owned-wallet", "walletversion": 1, "txcount": len(fixture.transactions), "scanning": false, "private_keys_enabled": !fixture.watch, "lastprocessedblock": map[string]any{"hash": tip, "height": 178}, "accounting_complete": fixture.ready, "pq_recovery_pending": false, "pq_group_authentication_pending": false, "pq_group_catchup_pending": false, "pq_group_catchup_error": "", "mercaweave_recovery": map[string]any{"status": "complete", "error": "", "authentication_pending": false, "authentication_failed": false, "catchup_pending": false, "catchup_in_progress": false}, "pq_capabilities": map[string]any{"native_wallet_initialized": true, "locked": false, "signature_algorithm": "ML-DSA-65", "standard_pq_available": true, "standard_pq_requires_unlock": false, "mercaweave_active": true, "mercaweave_available": true, "mercaweave_requires_unlock": false}}}
		case "getaddressinfo":
			text := request.Parameters[0].(string)
			address, e := addresses.Parse(text, fixture.anchor.Network())
			if e != nil {
				return rpctest.Reply{Code: -5}
			}
			m := map[string]any{"ismine": true, "scriptPubKey": hex.EncodeToString(address.ScriptPubKey())}
			if address.WitnessVersion() == 3 {
				m["pq_group_authenticated"] = true
				m["pq_group_authentication_pending"] = false
				m["mercaweave_active"] = true
				m["pq_group_account"] = 0
				m["pq_group_purpose"] = 0
				m["pq_group_index"] = 0
				m["pq_address_index"] = 0
				m["pq_group_public_key"] = strings.Repeat("01", 1952)
				m["pq_address_nonce"] = strings.Repeat("02", 32)
			}
			return rpctest.Reply{Result: m}
		case "getnewaddress", "getnewmercaweaveaddress":
			fixture.issuances++
			label := request.Parameters[0].(string)
			version := byte(2)
			if request.Method == "getnewmercaweaveaddress" {
				version = 3
			}
			program := make([]byte, 32)
			program[0] = byte(fixture.issuances)
			address, e := addresses.New(fixture.anchor.Network(), version, program)
			if e != nil {
				return rpctest.Reply{Code: -1}
			}
			fixture.issued[label] = address.String()
			if fixture.disconnectNext {
				fixture.disconnectNext = false
				return rpctest.Reply{Disconnect: true}
			}
			return rpctest.Reply{Result: address.String()}
		case "getaddressesbylabel":
			address, ok := fixture.issued[request.Parameters[0].(string)]
			if !ok {
				return rpctest.Reply{Code: -11}
			}
			return rpctest.Reply{Result: map[string]any{address: map[string]any{"purpose": "receive"}}}
		case "backupwallet":
			// An actual SQLite snapshot qualifies the local verifier and controller
			// lifecycle only; this synthetic RPC wallet is not a Core recovery proof.
			if e := fixture.store.state.db.Snapshot(context.Background(), request.Parameters[0].(string), sqlite.SnapshotOptions{}); e != nil {
				return rpctest.Reply{Code: -1}
			}
			return rpctest.Reply{Result: nil}
		case "getbalances":
			balance, _ := amounts.New(fixture.balance)
			return rpctest.Reply{Result: map[string]any{"mine": map[string]any{"trusted": json.Number(balance.String()), "untrusted_pending": json.Number("0.00"), "immature": json.Number("0.00")}, "lastprocessedblock": map[string]any{"hash": tip}}}
		case "getbalance":
			balance, _ := amounts.New(fixture.balance)
			return rpctest.Reply{Result: json.Number(balance.String())}
		case "listunspent", "listlockunspent":
			return rpctest.Reply{Result: []any{}}
		case "walletlock", "walletpassphrase":
			return rpctest.Reply{Result: nil}
		default:
			t.Log("unhandled owned synthetic RPC method", request.Method)
			return rpctest.Reply{Code: -32601}
		}
	})
	var e error
	fixture.anchor, e = addresses.New(node.Network, 2, make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	identity, e := NewIdentity("owned-exchange", node.Network)
	if e != nil {
		t.Fatal(e)
	}
	fixture.store, e = OpenStore(context.Background(), filepath.Join(dir, "exchange.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { fixture.store.Close() })
	fixture.journal, e = transactions.NewJournal(context.Background(), filepath.Join(dir, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { fixture.journal.Close() })
	policy := Policy{}
	if len(policies) > 0 {
		policy = policies[0]
	}
	fixture.exchange, e = NewExchange(context.Background(), identity, fixture.store, root, "owned-node", policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { fixture.exchange.Close() })
	fixture.registry, e = NewWalletRegistry(context.Background(), fixture.exchange, fixture.journal, UnlockPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	fixture.allocator, e = NewAddressAllocator(fixture.registry)
	if e != nil {
		t.Fatal(e)
	}
	if e = fixture.registry.Register(context.Background(), WalletRegistration{Alias: "hot", Wallet: "owned-wallet", Anchor: fixture.anchor.String(), Roles: []string{"deposit", "hot"}}, true); e != nil {
		t.Fatal(e)
	}
	return fixture
}
func TestCoreExchangeAllocationBackupReadinessAndNoDuplicateIssuance(t *testing.T) {
	f := exchangeControllers(t)
	ctx := context.Background()
	options := AllocateOptions{Request: AllocationRequest{ID: "customer-a-address", Alias: "hot", Customer: "customer-a", Policy: StandardPQ}, BackupPath: filepath.Join(f.root, "after-issuance.sqlite"), Authorize: true}
	a, e := f.allocator.Allocate(ctx, options)
	if e != nil {
		diagnoseAllocation(t, f, options.Request.ID)
		t.Fatal(e)
	}
	if a.State() != "READY" {
		t.Fatal(a)
	}
	text, e := a.Address()
	if e != nil || text == "" {
		t.Fatal(e)
	}
	again, e := f.allocator.Allocate(ctx, options)
	if e != nil || again.ID() != a.ID() {
		t.Fatal("stable release", e)
	}
	f.mu.Lock()
	issued := f.issuances
	f.mu.Unlock()
	if issued != 1 {
		t.Fatal("duplicate issuance", issued)
	}
	health, e := f.registry.Health(ctx, "hot", HealthOptions{})
	if e != nil || !health.MonitoringReady || !health.CoreSignerReady || !health.WithdrawalReady || health.BackupStatus != "HASH_VERIFIED" || health.Balances.Available == nil || health.Balances.Available.Units() != 0 {
		_, w, client, close, bindingError := f.registry.binding(ctx, "hot")
		if bindingError == nil {
			info, _ := w.Info(ctx)
			chain, _ := client.Call(ctx, "getblockchaininfo", nil)
			_, scope, _ := w.PublicBinding()
			held, _ := f.journal.HasRecoveryScope(ctx, scope)
			t.Log("synthetic health evidence", info.Scanning(), info.AdditionalFields()["lastprocessedblock"], info.AdditionalFields()["accounting_complete"], chain, held)
			close()
		}
		t.Fatal("health gates", health.MonitoringReady, health.CoreSignerReady, health.WithdrawalReady, health.BackupStatus, health.Reasons, health.UTXOViewComplete, health.Balances.Available, e)
	}
	f.mu.Lock()
	f.ready = false
	f.mu.Unlock()
	health, e = f.registry.Health(ctx, "hot", HealthOptions{})
	if e != nil || health.WithdrawalReady || health.MonitoringReady || health.Balances.Available != nil {
		t.Fatal("matching zero balance bypassed readiness", e)
	}
	if e = f.exchange.Close(); e != nil {
		t.Fatal(e)
	}
	if f.store.Closed() {
		t.Fatal("borrowed Store was closed")
	}
	if _, e = f.registry.Select(ctx, "hot", "hot"); !errors.Is(e, sdk.CLIENT_CLOSED) {
		t.Fatal("registry survived owner close", e)
	}
}
func TestAmbiguousAddressIssuanceReconcilesOriginalLabelWithoutReplay(t *testing.T) {
	f := exchangeControllers(t)
	ctx := context.Background()
	f.mu.Lock()
	f.disconnectNext = true
	f.mu.Unlock()
	options := AllocateOptions{Request: AllocationRequest{ID: "interrupted-address", Alias: "hot", Customer: "customer", Policy: MercaWeave}, BackupPath: filepath.Join(f.root, "recovered-backup.sqlite"), Authorize: true}
	if _, e := f.allocator.Allocate(ctx, options); e == nil {
		t.Fatal("lost response treated as success")
	}
	if _, e := f.allocator.Allocate(ctx, options); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("uncertain issuance silently replayed", e)
	}
	row, known, e := f.allocator.Reconcile(ctx, options.Request.ID, options.BackupPath, true)
	if e != nil || !known || row.State() != "READY" {
		diagnoseAllocation(t, f, options.Request.ID)
		t.Fatal("label reconciliation", e)
	}
	f.mu.Lock()
	issued := f.issuances
	f.mu.Unlock()
	if issued != 1 {
		t.Fatal("ambiguous key issued twice", issued)
	}
	groups, e := row.GroupInfo()
	if e != nil || groups == nil {
		t.Fatal("group ownership fields lost", e)
	}
	unresolved, e := f.journal.HasUnresolved(ctx)
	if e != nil || unresolved {
		t.Fatal("original issuance journal unresolved", e)
	}
}

func diagnoseAllocation(t *testing.T, f *exchangeControllerFixture, operation string) {
	t.Helper()
	ctx := context.Background()
	row, found, e := f.store.Allocation(ctx, f.exchange.Identity().InstanceID(), operation)
	t.Log("allocation stage", found, row.state, e)
	for _, fn := range []func(string) (string, error){f.allocator.issueID, f.allocator.backupID} {
		id, e := fn(operation)
		if e != nil {
			t.Log("operation identity error", e)
			continue
		}
		record, e := f.journal.Evidence(ctx, id)
		if record == nil {
			t.Log("journal record absent", e)
			continue
		}
		v := record.Evidence()
		t.Log("journal stage", record.Kind, record.State, v["method"], e)
		if v["method"] == "backupwallet" {
			_, wallet, _, close, e := f.registry.binding(ctx, "hot")
			if e != nil {
				t.Log(e)
				continue
			}
			_, scope, e := wallet.PublicBinding()
			close()
			left, le := Canonical(scope)
			right, re := Canonical(v["scope"])
			t.Log("backup scope matches", sameCanonical(scope, v["scope"]), "scope error", e, "canonical errors", le, re, "public synthetic scopes", left, right)
		}
	}
}
func TestLocalBackupVerifierRejectsReplacementLinksAndCorruption(t *testing.T) {
	f := exchangeControllers(t)
	ctx := context.Background()
	verifier, e := NewLocalBackupVerifier(true, 0)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(f.root, "verified.sqlite")
	if e = verifier.Preflight(ctx, path); e != nil {
		t.Fatal(e)
	}
	if _, e = f.registry.Backup(ctx, "hot", path, "backup-evidence", true, verifier); e != nil {
		t.Fatal(e)
	}
	if e = verifier.Preflight(ctx, path); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("existing backup overwritten", e)
	}
	link := filepath.Join(f.root, "symbolic.sqlite")
	if e = os.Symlink(path, link); e != nil {
		t.Fatal(e)
	}
	if _, e = verifier.Verify(ctx, link); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("symlink accepted", e)
	}
	hard := filepath.Join(f.root, "hard.sqlite")
	if e = os.Link(path, hard); e != nil {
		t.Fatal(e)
	}
	if _, e = verifier.Verify(ctx, path); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("hard-linked custody copy accepted", e)
	}
	if e = os.Remove(hard); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("not a SQLite backup"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = verifier.Verify(ctx, path); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("corrupt header accepted", e)
	}
}
