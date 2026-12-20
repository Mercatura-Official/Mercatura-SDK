// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func merchantLiveWrite(t *testing.T, path string, value any) {
	t.Helper()
	raw, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	temporary := path + ".writing"
	file, e := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.Write(append(raw, '\n')); e != nil {
		file.Close()
		t.Fatal(e)
	}
	if e = file.Sync(); e != nil {
		file.Close()
		t.Fatal(e)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(temporary, path); e != nil {
		t.Fatal(e)
	}
	directory, e := os.Open(filepath.Dir(path))
	if e != nil {
		t.Fatal(e)
	}
	defer directory.Close()
	if e = directory.Sync(); e != nil {
		t.Fatal(e)
	}
}
func merchantLiveRead(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	value, e := (rpc.Codec{ResponseLimit: 32 << 20, DepthLimit: 32, NumericLimit: 20}).Decode(raw)
	if e != nil {
		t.Fatal(e)
	}
	m, e := rpc.Object(value)
	if e != nil {
		t.Fatal(e)
	}
	return m
}

// This entry point requires an explicit owned fixture controller and never
// starts Core or spends during ordinary go test. The maintainer pins datadir,
// owner nonce, source maturity and all retained never-spend offline inputs.
func TestOwnedLiveMerchant(t *testing.T) {
	path := os.Getenv("SDK10_MERCHANT_LIVE_CONFIG")
	if path == "" {
		t.Skip("owned live merchant explicitly opt-in")
	}
	var cfg struct {
		Owner, Core, Root, Cookie, Source, SourceUnits, Change, FixtureNonce string
		Port                                                                 uint16
		SourceHeight                                                         int64
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &cfg); e != nil {
		t.Fatal(e)
	}
	project, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	fixture := filepath.Join(project, ".qualification", "sdk8", "fixtures", "merchant-main")
	owner := merchantLiveRead(t, filepath.Join(fixture, "owner.json"))
	if cfg.Owner != "SDK10_GO_MERCHANT" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || cfg.Root != filepath.Join(project, ".qualification", "sdk10", "merchant", "live", "application") || cfg.Cookie != filepath.Join(fixture, "node", "regtest", ".cookie") || owner["nonce"] != cfg.FixtureNonce || owner["core_commit"] != cfg.Core || cfg.SourceHeight < 18 {
		t.Fatal("owned fixture identity rejected")
	}
	port, e := number(owner["rpc_port"])
	if e != nil || port != int64(cfg.Port) {
		t.Fatal("owned endpoint rejected", e)
	}
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{Port: cfg.Port})
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := rpc.NewCookieCredentials(cfg.Cookie)
	if e != nil {
		t.Fatal(e)
	}
	client, e := rpc.New(endpoint, credentials, rpc.Config{DisableRetries: true, Timeout: 30 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	journal, e := transactions.NewJournal(ctx, filepath.Join(cfg.Root, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	base, e := exchange.OpenStore(ctx, filepath.Join(cfg.Root, "exchange.sqlite"), exchange.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer base.Close()
	identity, _ := exchange.NewIdentity("sdk10-owned-merchant", profile)
	ex, e := exchange.NewExchange(ctx, identity, base, client, "owned-main", exchange.Policy{EnableBatching: true})
	if e != nil {
		t.Fatal(e)
	}
	defer ex.Close()
	registry, e := exchange.NewWalletRegistry(ctx, ex, journal, exchange.UnlockPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	store, e := NewStore(ctx, base, identity)
	if e != nil {
		t.Fatal(e)
	}
	for _, merchant := range []string{"merchant-a", "merchant-b"} {
		if e = store.Register(ctx, merchant, map[string]any{"purpose": "SDK10 owned synthetic merchant qualification"}, true); e != nil {
			t.Fatal(e)
		}
	}
	core, e := transactions.NewCoreWallet(client, journal)
	if e != nil {
		t.Fatal(e)
	}
	provider, e := wallet.NewCoreBlockchainProvider(client, profile, wallet.ProviderPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	allocator, e := exchange.NewAddressAllocator(registry)
	if e != nil {
		t.Fatal(e)
	}
	state := map[string]string{}
	statePath := filepath.Join(cfg.Root, "STATE.json")
	if data, e := os.ReadFile(statePath); e == nil {
		if e = json.Unmarshal(data, &state); e != nil {
			t.Fatal(e)
		}
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	save := func() { merchantLiveWrite(t, statePath, state) }
	amount := func(n int64) amounts.Amount {
		a, e := amounts.New(n)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	address := func(text string) addresses.Address {
		a, e := addresses.Parse(text, profile)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	rootScope, e := exchange.NetworkScope(profile)
	if e != nil {
		t.Fatal(e)
	}
	delete(rootScope, "core_version")
	rootScope["wallet"] = nil
	mode := os.Getenv("SDK10_MERCHANT_LIVE_MODE")
	maximumRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(100), maximumRate)
	if mode == "prepare" {
		if state["stage"] != "" && state["stage"] != "PREPARING" {
			t.Fatal("preparation already completed")
		}
		state["stage"] = "PREPARING"
		save()
		for _, alias := range []string{"deposit-a", "deposit-b", "finance"} {
			name := "sdk10-go-merchant-" + alias
			operation := "merchant-live-create-" + alias
			prior, e := journal.Evidence(ctx, operation)
			if e != nil {
				t.Fatal(e)
			}
			if prior == nil {
				if _, e = core.Create(ctx, name, "", transactions.WalletOperation{Authorize: true, OperationID: operation}); e != nil {
					t.Fatal("owned wallet creation", alias, e)
				}
			} else {
				scope := rootScope
				if e != nil || prior.Kind != "wallet_mutation" || prior.State != "COMPLETED" || prior.Evidence()["method"] != "createwallet" || prior.Evidence()["wallet"] != name || !same(prior.Evidence()["scope"], scope) {
					t.Fatal("original wallet creation requires reconciliation", alias, e)
				}
			}
			scoped, e := core.ForWallet(name)
			if e != nil {
				t.Fatal(e)
			}
			operation = "merchant-live-anchor-" + alias
			var anchor addresses.Address
			if prior, e := journal.Evidence(ctx, operation); e != nil {
				scoped.Close()
				t.Fatal(e)
			} else if prior == nil {
				anchor, e = scoped.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: operation}, Label: "SDK10 owned merchant anchor"})
			} else {
				anchor, e = scoped.ReceiveReceipt(ctx, operation)
			}
			scoped.Close()
			if e != nil {
				t.Fatal("original anchor", alias, e)
			}
			state[alias+"-anchor"] = anchor.String()
			save()
			roles := []string{"deposit"}
			if alias == "finance" {
				roles = []string{"hot"}
			}
			if e = registry.Register(ctx, exchange.WalletRegistration{Alias: alias, Wallet: name, Anchor: anchor.String(), Roles: roles}, true); e != nil {
				t.Fatal("register native role", alias, e)
			}
			if alias != "finance" {
				issuer, e := NewRPCIssuer(ctx, allocator, alias, filepath.Join(cfg.Root, "binding-"+alias+".sqlite"))
				if e != nil {
					t.Fatal(e)
				}
				merchant := "merchant-a"
				if alias == "deposit-b" {
					merchant = "merchant-b"
				}
				if e = store.BindWallet(ctx, merchant, issuer.Binding(), true); e != nil {
					t.Fatal(e)
				}
			}
		}
		late := time.Now().Unix() - 2000
		if state["late-created"] != "" {
			late, e = strconv.ParseInt(state["late-created"], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
		} else {
			state["late-created"] = strconv.FormatInt(late, 10)
			save()
		}
		invoices := []struct {
			id, merchant, alias, scheme string
			units                       int64
			expired                     bool
		}{{"std-a", "merchant-a", "deposit-a", "STANDARD_PQ", 500, false}, {"mw-a", "merchant-a", "deposit-a", "MERCAWEAVE", 1000, false}, {"mw-a-2", "merchant-a", "deposit-a", "MERCAWEAVE", 1000, false}, {"partial-a", "merchant-a", "deposit-a", "STANDARD_PQ", 500, false}, {"excess-a", "merchant-a", "deposit-a", "STANDARD_PQ", 500, false}, {"late-a", "merchant-a", "deposit-a", "STANDARD_PQ", 50, true}, {"std-b", "merchant-b", "deposit-b", "STANDARD_PQ", 300, false}, {"unpaid-expired", "merchant-a", "deposit-a", "STANDARD_PQ", 10, true}, {"cancelled-a", "merchant-a", "deposit-a", "STANDARD_PQ", 10, false}}
		for _, v := range invoices {
			issuer, e := NewRPCIssuer(ctx, allocator, v.alias, filepath.Join(cfg.Root, v.id+"-backup.sqlite"))
			if e != nil {
				t.Fatal(e)
			}
			allocation, e := NewAddressAllocator(ctx, store, v.merchant, issuer)
			if e != nil {
				t.Fatal(e)
			}
			service, e := NewInvoiceService(ctx, allocation, provider, InvoicePolicy{})
			if e != nil {
				t.Fatal(e)
			}
			o := CreateInvoiceOptions{InvoiceID: v.id, OrderReference: v.id, Amount: amount(v.units), Scheme: v.scheme, Authorize: true}
			if v.expired {
				o.CreatedAt = &late
			}
			invoice, e := service.Create(ctx, o)
			if e != nil {
				t.Fatal("invoice", v.id, e)
			}
			state[v.id] = invoice.address.String()
			save()
			if v.id == "cancelled-a" {
				if _, e = service.Cancel(ctx, v.id, true); e != nil {
					t.Fatal(e)
				}
			}
		}
		watchPath := filepath.Join(cfg.Root, "watch.sqlite")
		var watch *wallet.Database
		if _, e = os.Stat(watchPath); os.IsNotExist(e) {
			watchIdentity, _ := wallet.NewIdentity("40000000-0000-4000-8000-000000000012", wallet.WatchOnly, profile, "")
			watch, e = wallet.CreateDatabase(ctx, watchPath, watchIdentity, wallet.StoragePolicy{})
		} else if e == nil {
			watch, e = wallet.OpenDatabase(ctx, watchPath, wallet.StoragePolicy{})
		}
		if e != nil {
			t.Fatal(e)
		}
		defer watch.Close()
		manager, e := wallet.NewAddressManager(watch, nil)
		if e != nil {
			t.Fatal(e)
		}
		public, e := NewIndependentIssuer(ctx, manager, nil, wallet.WalletGroup{})
		if e != nil {
			t.Fatal(e)
		}
		ownerIssuer, e := NewRPCIssuer(ctx, allocator, "deposit-a", filepath.Join(cfg.Root, "watch-a-backup.sqlite"))
		if e != nil {
			t.Fatal(e)
		}
		mirror, e := NewWatchOnlyIssuer(ctx, ownerIssuer, public)
		if e != nil {
			t.Fatal(e)
		}
		if e = store.BindWallet(ctx, "merchant-a", mirror.Binding(), true); e != nil {
			t.Fatal(e)
		}
		allocation, e := NewAddressAllocator(ctx, store, "merchant-a", mirror)
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewInvoiceService(ctx, allocation, provider, InvoicePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "watch-a", OrderReference: "watch-a", Amount: amount(100), Authorize: true})
		if e != nil {
			t.Fatal("owner-only mirror invoice", e)
		}
		state["watch-a"] = invoice.address.String()
		save()
		verifier, e := exchange.NewLocalBackupVerifier(true, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = registry.Backup(ctx, "finance", filepath.Join(cfg.Root, "finance-original-backup.sqlite"), "merchant-finance-original-backup", true, verifier); e != nil {
			t.Fatal(e)
		}
		state["stage"] = "PREPARED"
		save()
		return
	}
	if mode == "fund" {
		if state["stage"] != "PREPARED" {
			t.Fatal("preserve original funding; no replay")
		}
		txid, e := id.ParseTransactionID(cfg.Source)
		if e != nil {
			t.Fatal(e)
		}
		point := id.Outpoint{Transaction: txid}
		for _, reserved := range []string{"1d73cdf3d8fc74835c4f40f4fc96801785e1c82dc6918e41c9868d5ac0590c5d:1", "1b3fa69ef36d72eed0e43a98e9e4568bb26998c54a9501b82de076778e54ad9b:1", "aabb36b0582c04d13111b39b95f93306b48a6d5fc8fd047446bad45af7d587d3:1"} {
			if point.String() == reserved {
				t.Fatal("never-spend offline fixture input")
			}
		}
		utxo, e := blockchain.NewUTXO(client)
		if e != nil {
			t.Fatal(e)
		}
		observed, e := utxo.Lookup(ctx, point, true)
		if e != nil || observed.State != blockchain.Unspent || observed.Coinbase == nil || !*observed.Coinbase || observed.Confirmations == nil || *observed.Confirmations < 101 || observed.Amount == nil {
			t.Fatal("owned funding maturity/availability", e)
		}
		sourceUnits, e := strconv.ParseInt(cfg.SourceUnits, 10, 64)
		if e != nil || observed.Amount.Units() != sourceUnits {
			t.Fatal("original input amount", e)
		}
		faucet, e := client.ForWallet("sdk8-faucet")
		if e != nil {
			t.Fatal(e)
		}
		defer faucet.Close()
		tx, e := transactions.New(faucet, journal)
		if e != nil {
			t.Fatal(e)
		}
		input, e := transactions.NewInput(point, math.MaxUint32, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		recipients := []transactions.Recipient{}
		total := int64(0)
		for _, r := range []struct {
			id    string
			units int64
		}{{"std-a", 500}, {"mw-a", 1000}, {"mw-a-2", 1000}, {"partial-a", 200}, {"excess-a", 600}, {"late-a", 50}, {"watch-a", 100}, {"std-b", 300}, {"cancelled-a", 10}, {"finance-anchor", 5000}} {
			recipient, e := transactions.NewRecipient(address(state[r.id]), amount(r.units))
			if e != nil {
				t.Fatal(e)
			}
			recipients = append(recipients, recipient)
			total += r.units
		}
		change, e := transactions.NewRecipient(address(cfg.Change), amount(sourceUnits-total-20))
		if e != nil {
			t.Fatal(e)
		}
		state["funding-change-units"] = strconv.FormatInt(sourceUnits-total-20, 10)
		state["funding-change-index"] = strconv.Itoa(len(recipients))
		recipients = append(recipients, change)
		draft, e := tx.ConstructOrdered(ctx, []transactions.Input{input}, recipients, 0)
		if e != nil {
			t.Fatal(e)
		}
		state["stage"] = "FUNDING_INTENT"
		save()
		signed, e := tx.Sign(ctx, draft.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "merchant-funding-sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal("retain original funding signature", e)
		}
		state["funding-raw"] = signed.Transaction.Hex()
		state["funding-txid"] = signed.Transaction.ID().String()
		state["stage"] = "FUNDING_SIGNED"
		save()
		if _, e = tx.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "merchant-funding-send", Limits: limits}); e != nil {
			t.Fatal("retain originals, do not replay publication", e)
		}
		state["stage"] = "FUNDED"
		save()
		return
	}
	if mode == "prepare-finance" {
		alias := "finance-qualified"
		name := "sdk10-go-merchant-" + alias
		operation := "merchant-live-create-" + alias
		prior, e := journal.Evidence(ctx, operation)
		if e != nil {
			t.Fatal(e)
		}
		if prior == nil {
			if _, e = core.Create(ctx, name, "", transactions.WalletOperation{Authorize: true, OperationID: operation}); e != nil {
				t.Fatal(e)
			}
		} else {
			scope := rootScope
			if e != nil || prior.State != "COMPLETED" || prior.Evidence()["method"] != "createwallet" || prior.Evidence()["wallet"] != name || !same(prior.Evidence()["scope"], scope) {
				t.Fatal("original finance wallet creation needs reconciliation", e)
			}
		}
		scoped, e := core.ForWallet(name)
		if e != nil {
			t.Fatal(e)
		}
		defer scoped.Close()
		operation = "merchant-live-anchor-" + alias
		var anchor addresses.Address
		if prior, e := journal.Evidence(ctx, operation); e != nil {
			t.Fatal(e)
		} else if prior == nil {
			anchor, e = scoped.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: operation}, Label: "SDK10 owned qualified merchant finance"})
		} else {
			anchor, e = scoped.ReceiveReceipt(ctx, operation)
		}
		if e != nil {
			t.Fatal(e)
		}
		if e = registry.Register(ctx, exchange.WalletRegistration{Alias: alias, Wallet: name, Anchor: anchor.String(), Roles: []string{"hot", "deposit"}}, true); e != nil {
			t.Fatal(e)
		}
		allocation, e := allocator.Allocate(ctx, exchange.AllocateOptions{Request: exchange.AllocationRequest{ID: "merchant-finance-qualified-funding", Alias: alias, Customer: "merchant-treasury-owner", Policy: exchange.StandardPQ}, BackupPath: filepath.Join(cfg.Root, "finance-qualified-original-backup.sqlite"), Authorize: true})
		if e != nil {
			t.Fatal(e)
		}
		receiving, e := allocation.Address()
		if e != nil {
			t.Fatal(e)
		}
		state["finance-qualified-anchor"] = anchor.String()
		state["finance-qualified-funding"] = receiving
		for _, key := range []string{"finance-group-1", "finance-group-2"} {
			allocation, e := allocator.Allocate(ctx, exchange.AllocateOptions{Request: exchange.AllocationRequest{ID: "merchant-" + key, Alias: alias, Customer: "merchant-treasury-owner-" + key, Policy: exchange.MercaWeave}, BackupPath: filepath.Join(cfg.Root, key+"-original-backup.sqlite"), Authorize: true})
			if e != nil {
				t.Fatal("permanent treasury group allocation", key, e)
			}
			receiving, e := allocation.Address()
			if e != nil {
				t.Fatal(e)
			}
			state[key] = receiving
			save()
		}
		// A distinct internal target has no merchant receiving allocation.
		targetAlias, targetName := "merchant-sweep", "sdk10-go-merchant-sweep"
		op := "merchant-sweep-create"
		if evidence, e := journal.Evidence(ctx, op); e != nil {
			t.Fatal(e)
		} else if evidence == nil {
			if _, e = core.Create(ctx, targetName, "", transactions.WalletOperation{Authorize: true, OperationID: op}); e != nil {
				t.Fatal(e)
			}
		} else {
			scope := rootScope
			if e != nil || evidence.State != "COMPLETED" || evidence.Evidence()["method"] != "createwallet" || evidence.Evidence()["wallet"] != targetName || !same(evidence.Evidence()["scope"], scope) {
				t.Fatal("original target creation needs reconciliation", e)
			}
		}
		target, e := core.ForWallet(targetName)
		if e != nil {
			t.Fatal(e)
		}
		defer target.Close()
		op = "merchant-sweep-anchor"
		var targetAddress addresses.Address
		if evidence, e := journal.Evidence(ctx, op); e != nil {
			t.Fatal(e)
		} else if evidence == nil {
			targetAddress, e = target.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: op}, Label: "owned merchant internal target"})
		} else {
			targetAddress, e = target.ReceiveReceipt(ctx, op)
		}
		if e != nil {
			t.Fatal(e)
		}
		if e = registry.Register(ctx, exchange.WalletRegistration{Alias: targetAlias, Wallet: targetName, Anchor: targetAddress.String(), Roles: []string{"hot"}}, true); e != nil {
			t.Fatal(e)
		}
		verifier, e := exchange.NewLocalBackupVerifier(true, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = registry.Backup(ctx, targetAlias, filepath.Join(cfg.Root, "merchant-sweep-original-backup.sqlite"), "merchant-sweep-original-backup", true, verifier); e != nil {
			t.Fatal(e)
		}
		state["merchant-sweep-anchor"] = targetAddress.String()
		state["finance-prepared"] = "PASS"
		save()
		return
	}
	if mode == "complete-funding" {
		if state["finance-prepared"] != "PASS" || state["second-funding-stage"] != "" {
			t.Fatal("preserve original second funding, no replay")
		}
		hash, e := id.ParseTransactionID(state["funding-txid"])
		if e != nil {
			t.Fatal(e)
		}
		index, e := strconv.ParseUint(state["funding-change-index"], 10, 32)
		if e != nil {
			t.Fatal(e)
		}
		point := id.Outpoint{Transaction: hash, Index: uint32(index)}
		units, e := strconv.ParseInt(state["funding-change-units"], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		utxo, e := blockchain.NewUTXO(client)
		if e != nil {
			t.Fatal(e)
		}
		observed, e := utxo.Lookup(ctx, point, true)
		if e != nil || observed.State != blockchain.Unspent || observed.Amount == nil || observed.Amount.Units() != units || observed.Coinbase == nil || *observed.Coinbase || observed.Confirmations == nil || *observed.Confirmations < 1 {
			t.Fatal("original owned funding change unavailable", e)
		}
		faucet, e := client.ForWallet("sdk8-faucet")
		if e != nil {
			t.Fatal(e)
		}
		defer faucet.Close()
		tx, e := transactions.New(faucet, journal)
		if e != nil {
			t.Fatal(e)
		}
		input, e := transactions.NewInput(point, math.MaxUint32, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		recipients := []transactions.Recipient{}
		for _, v := range []struct {
			text  string
			units int64
		}{{state["finance-qualified-funding"], 5000}, {state["partial-a"], 300}, {state["finance-group-1"], 1000}, {state["finance-group-2"], 1000}, {cfg.Change, units - 7320}} {
			recipient, e := transactions.NewRecipient(address(v.text), amount(v.units))
			if e != nil {
				t.Fatal(e)
			}
			recipients = append(recipients, recipient)
		}
		draft, e := tx.ConstructOrdered(ctx, []transactions.Input{input}, recipients, 0)
		if e != nil {
			t.Fatal(e)
		}
		state["second-funding-stage"] = "INTENT"
		save()
		signed, e := tx.Sign(ctx, draft.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "merchant-second-funding-sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal("retain original second funding signature", e)
		}
		state["second-funding-raw"] = signed.Transaction.Hex()
		state["second-funding-txid"] = signed.Transaction.ID().String()
		state["second-funding-stage"] = "SIGNED"
		save()
		if _, e = tx.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "merchant-second-funding-send", Limits: limits}); e != nil {
			t.Fatal("retain original second publication", e)
		}
		state["second-funding-stage"] = "SUBMITTED"
		save()
		return
	}
	// Remaining modes use real independent public sources and the qualified
	// financial controllers. Each process reopens all durable application state.
	readers := map[string]*InvoiceReader{}
	for _, merchant := range []string{"merchant-a", "merchant-b"} {
		reader, e := NewInvoiceReader(ctx, store, merchant)
		if e != nil {
			t.Fatal(e)
		}
		readers[merchant] = reader
	}
	sourceFor := func(merchant, alias, role string) (*CoreReceiptSource, *PaymentHandling, *exchange.AccountingService) {
		t.Helper()
		identity, e := exchange.DepositEventIdentity(ctx, registry, alias, role)
		if e != nil {
			t.Fatal(e)
		}
		eventStore, e := events.OpenStore(ctx, filepath.Join(cfg.Root, "source-"+alias+".sqlite"), identity, events.StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { eventStore.Close() })
		monitor, e := exchange.NewDepositMonitor(ctx, registry, alias, eventStore, exchange.DepositMonitorOptions{WalletRole: role})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { monitor.Close() })
		source, e := NewCoreReceiptSource(ctx, monitor, store, merchant)
		if e != nil {
			t.Fatal(e)
		}
		merchantMonitor, e := NewPaymentMonitor(ctx, store, merchant, source)
		if e != nil {
			t.Fatal(e)
		}
		settlement, e := NewSettlementEngine(merchantMonitor)
		if e != nil {
			t.Fatal(e)
		}
		handling, e := NewPaymentHandling(settlement)
		if e != nil {
			t.Fatal(e)
		}
		exchangeSettlement, e := exchange.NewSettlementEngine(ctx, monitor, exchange.ConfirmationPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		accounting, e := exchange.NewAccountingService(exchangeSettlement)
		if e != nil {
			t.Fatal(e)
		}
		return source, handling, accounting
	}
	sourceA, handlingA, accountingA := sourceFor("merchant-a", "deposit-a", "deposit")
	_, handlingB, _ := sourceFor("merchant-b", "deposit-b", "deposit")
	_ = sourceA
	_ = accountingA
	drive := func(handling *PaymentHandling) {
		t.Helper()
		for n := 0; n < 2000; n++ {
			progress, e := handling.Step(ctx, 128)
			if e != nil {
				t.Fatal("bounded actual merchant processing", n, e)
			}
			if progress.Complete {
				return
			}
		}
		t.Fatal("owned source failed to complete bounded work")
	}
	if mode == "observe" || mode == "settle" || mode == "settle-finance" {
		drive(handlingA)
		drive(handlingB)
		// Both independent consumers observe the instance's global permanent
		// source high-water. Reconcile A after B's newly recognized event; no
		// freshness gate may be relaxed merely because balances already match.
		drive(handlingA)
		report := map[string]any{}
		for _, id := range []string{"std-a", "mw-a", "mw-a-2", "partial-a", "excess-a", "late-a", "unpaid-expired", "cancelled-a"} {
			funding, e := handlingA.Snapshot(ctx, id, nil)
			if e != nil {
				t.Fatal(id, e)
			}
			value, e := funding.Record()
			if e != nil {
				t.Fatal(e)
			}
			report[id] = value
			merchantLiveWrite(t, filepath.Join(cfg.Root, mode+"-partial-report.json"), report)
			partialExpected := "PARTIAL"
			if mode == "settle-finance" {
				partialExpected = "EXACT"
			}
			if id == "partial-a" && funding.Funding != partialExpected || id == "excess-a" && funding.Funding != "EXCESS" || id == "late-a" && funding.Timing != "LATE_DISCOVERY" {
				t.Fatal("actual payment disposition", id, funding.Funding, funding.Timing, funding.SourceCurrent)
			}
			if mode == "observe" && funding.CurrentSettled != nil && *funding.CurrentSettled != "0" {
				t.Fatal("zero-confirmation settlement")
			}
			if (mode == "settle" || mode == "settle-finance") && (id == "std-a" || id == "partial-a" && mode == "settle-finance") && (funding.CurrentSettled == nil || *funding.CurrentSettled != "500") {
				t.Fatal("six-confirmation settlement", funding)
			}
		}
		if _, found, e := readers["merchant-b"].Get(ctx, "std-a"); e != nil || found {
			t.Fatal("cross merchant invoice read", e)
		}
		if _, e = store.Wallet(ctx, "merchant-b", "deposit-a"); e == nil {
			t.Fatal("cross merchant wallet read")
		}
		merchantLiveWrite(t, filepath.Join(cfg.Root, mode+"-report.json"), report)
		if mode == "settle" {
			state["stage"] = "SETTLED"
			save()
		}
		return
	}
	if mode == "watch" {
		if state["watch-qualified"] != "" {
			t.Fatal("watch qualification already completed; retain original revoked grant")
		}
		watch, e := wallet.OpenDatabase(ctx, filepath.Join(cfg.Root, "watch.sqlite"), wallet.StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		defer watch.Close()
		syncer, e := wallet.NewSynchronizer(watch, provider, wallet.SyncPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		source, e := NewNativeReceiptSource(syncer)
		if e != nil {
			t.Fatal(e)
		}
		processor, e := NewProcessor(store, "owned-watch-gateway")
		if e != nil {
			t.Fatal(e)
		}
		scope, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = processor.AssignWallet(ctx, "merchant-a", source.WalletID(), []string{"monitor"}, true); e != nil {
			t.Fatal(e)
		}
		admin, e := NewAccessAdmin(processor)
		if e != nil {
			t.Fatal(e)
		}
		client, e := admin.Grant(ctx, "merchant-a", "owned-gateway", "public-monitor", []Permission{Read, Monitor, Events, Notify}, true)
		if e != nil {
			t.Fatal(e)
		}
		monitor, e := scope.Monitor(ctx, source)
		if e != nil {
			t.Fatal(e)
		}
		settlement, e := NewSettlementEngine(monitor)
		if e != nil {
			t.Fatal(e)
		}
		api, e := NewMonitorAPI(ctx, client, settlement)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = api.Step(ctx, 128); e != nil {
			t.Fatal("scoped public monitoring", e)
		}
		handling, e := NewPaymentHandling(settlement)
		if e != nil {
			t.Fatal(e)
		}
		drive(handling)
		funding, e := handling.Snapshot(ctx, "watch-a", nil)
		if e != nil || funding.Funding != "EXACT" || !funding.SourceCurrent || funding.CurrentSettled == nil || *funding.CurrentSettled != "100" {
			t.Fatal("actual key-free gateway accounting", funding.Funding, funding.SourceCurrent, e)
		}
		balances, e := syncer.Balances(ctx)
		if e != nil || !balances.CompleteAtAnchor || balances.Confirmed.String() != "100" {
			t.Fatal("independent native wallet observation", e)
		}
		if invoice, found, e := client.Invoice(ctx, "watch-a"); e != nil || !found || invoice.amount.Units() != 100 {
			t.Fatal("gateway original invoice", e)
		}
		if _, e = admin.Grant(ctx, "merchant-a", "owned-gateway", "forbidden-sign", []Permission{Sign}, true); e == nil {
			t.Fatal("watch gateway signing grant")
		}
		report, e := funding.Record()
		if e != nil {
			t.Fatal(e)
		}
		before, e := source.Snapshot(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if e = admin.Revoke(ctx, "merchant-a", "owned-gateway", "public-monitor", true); e != nil {
			t.Fatal(e)
		}
		if _, e = api.Step(ctx, 128); e == nil {
			t.Fatal("revoked gateway processed source")
		}
		after, e := source.Snapshot(ctx)
		if e != nil || before.Revision != after.Revision {
			t.Fatal("revocation allowed public monitor execution", e)
		}
		merchantLiveWrite(t, filepath.Join(cfg.Root, "watch-report.json"), map[string]any{"status": "PASS", "funding": report, "wallet_confirmed_base_units": balances.Confirmed.String(), "watch_only_wallet": source.WalletID(), "private_owner_retained": false, "revocation_fenced_source_revision": before.Revision, "application_subprocesses": false})
		drive(handlingA)
		state["watch-qualified"] = "PASS"
		save()
		return
	}
	if mode == "merchant-reorg" || mode == "merchant-recover" {
		drive(handlingA)
		drive(handlingB)
		drive(handlingA)
		funding, e := handlingA.Snapshot(ctx, "std-a", nil)
		if e != nil {
			t.Fatal(e)
		}
		totals, e := handlingA.engine.Totals(ctx, "std-a")
		if e != nil || totals.KnownObserved != "500" || totals.SDKAccounted != "500" {
			t.Fatal("reorganization duplicated or lost original receipt", e)
		}
		if mode == "merchant-reorg" && funding.CurrentSettled != nil && *funding.CurrentSettled != "0" {
			t.Fatal("orphaned invoice retained spendable settlement")
		}
		if mode == "merchant-recover" && (!funding.SourceCurrent || funding.CurrentSettled == nil || *funding.CurrentSettled != "500") {
			t.Fatal("original invoice did not recover current eligibility")
		}
		balance := merchantLiveRefundBalance(t, cfg.Root, registry, store, handlingA.engine)
		if balance.Reserved != "500" || balance.Submitted != "500" {
			t.Fatal("reorganization replaced permanent refund budget")
		}
		if mode == "merchant-reorg" && (!balance.ReconciliationRequired || balance.Available != nil) {
			t.Fatal("orphaned invoice authorized a new refund")
		}
		if mode == "merchant-recover" && (balance.ReconciliationRequired || balance.Available == nil || *balance.Available != "0") {
			t.Fatal("recovered original refund accounting")
		}
		for _, key := range []string{"partial-refund", "full-refund", "payout-batch", "group-consolidation", "merchant-cold-in", "merchant-cold-out"} {
			row, found, e := base.Withdrawal(ctx, identity.InstanceID(), state[key+"-operation"])
			if e != nil || !found || row.SignedOrConstructedBytes() != state[key+"-raw"] {
				t.Fatal("permanent financial evidence replaced", key, e)
			}
		}
		report, e := funding.Record()
		if e != nil {
			t.Fatal(e)
		}
		merchantLiveWrite(t, filepath.Join(cfg.Root, mode+"-report.json"), map[string]any{"status": "PASS", "funding": report, "known_observed_base_units": totals.KnownObserved, "sdk_accounted_base_units": totals.SDKAccounted, "refund_reserved": balance.Reserved, "refund_submitted": balance.Submitted, "refund_reconciliation_required": balance.ReconciliationRequired, "original_signed_bytes_preserved": true, "automatic_financial_replay": false})
		state[mode+"-qualified"] = "PASS"
		save()
		return
	}
	merchantLiveFinance(t, cfg.Root, mode, cfg.Change, state, save, registry, store, handlingA, drive)
	return
}
