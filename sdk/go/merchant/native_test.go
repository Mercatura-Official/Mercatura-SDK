// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeMerchantIndependentStandardGroupAndOwnerOnlyWatchMirror(t *testing.T) {
	if !native.Available() {
		t.Skip("qualified native integration requires cgo")
	}
	ctx := context.Background()
	s, _ := fixtureNetwork(t, exchange.StoragePolicy{}, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	path := os.Getenv("SDK10_WALLET_NATIVE_LIBRARY")
	if path == "" {
		path = filepath.Join("..", "..", "..", "build", "sdk7-native-install", "lib", "libmercatura.so")
	}
	absolute, e := filepath.Abs(path)
	if e != nil {
		t.Fatal(e)
	}
	library, e := native.Open(ctx, native.Config{Path: absolute})
	if e != nil {
		t.Fatal(e)
	}
	defer library.Close()
	directory := t.TempDir()
	if e = os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	automatic := time.Duration(0)
	owner, e := wallet.CreateEncrypted(ctx, filepath.Join(directory, "private.sqlite"), s.identity.Network(), []byte("owned synthetic merchant password"), library, wallet.Private, wallet.EncryptedOptions{AutomaticLock: &automatic})
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Close()
	database, e := owner.Database()
	if e != nil {
		t.Fatal(e)
	}
	manager, e := wallet.NewAddressManager(database, owner)
	if e != nil {
		t.Fatal(e)
	}
	issuer, e := NewIndependentIssuer(ctx, manager, nil, wallet.WalletGroup{})
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = issuer.Issue(ctx, "locked-original", "STANDARD_PQ", true); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("locked merchant issuance", e)
	}
	if e = owner.Unlock(ctx, []byte("owned synthetic merchant password")); e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, "merchant-a", issuer.Binding(), true); e != nil {
		t.Fatal(e)
	}
	allocator, e := NewAddressAllocator(ctx, s, "merchant-a", issuer)
	if e != nil {
		t.Fatal(e)
	}
	tip, _ := id.ParseBlockHash(strings.Repeat("1", 64))
	provider := &fixtureProvider{profile: s.identity.Network(), status: wallet.ProviderStatus{Network: s.identity.Network(), Height: 150, BlockHash: tip, Synchronized: true, CoreVersion: 10004}}
	service, e := NewInvoiceService(ctx, allocator, provider, InvoicePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	standard, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "native-standard", OrderReference: "native-standard", Amount: testAmount(t, 20), Authorize: true})
	if e != nil || standard.AddressScheme() != "STANDARD_PQ" {
		t.Fatal("actual standard invoice", e)
	}
	original, e := allocator.Reconcile(ctx, "native-standard", true)
	if e != nil || original.address.String() != standard.address.String() {
		t.Fatal("native original recovery", e)
	}
	groups, e := wallet.NewGroupManager(database, wallet.GroupManagerOptions{Wallet: owner})
	if e != nil {
		t.Fatal(e)
	}
	group, e := groups.Create(ctx, "merchant-group", wallet.GroupCreateOptions{Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	groupAddresses, e := wallet.NewGroupAddressManager(groups)
	if e != nil {
		t.Fatal(e)
	}
	groupIssuer, e := NewIndependentIssuer(ctx, nil, groupAddresses, group)
	if e != nil {
		t.Fatal(e)
	}
	groupAllocator, e := NewAddressAllocator(ctx, s, "merchant-a", groupIssuer)
	if e != nil {
		t.Fatal(e)
	}
	groupService, e := NewInvoiceService(ctx, groupAllocator, provider, InvoicePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	groupInvoice, e := groupService.Create(ctx, CreateInvoiceOptions{InvoiceID: "native-group", OrderReference: "native-group", Amount: testAmount(t, 30), Scheme: "MERCAWEAVE", Authorize: true})
	if e != nil || groupInvoice.AddressScheme() != "MERCAWEAVE" {
		t.Fatal("actual group invoice", e)
	}
	retired, e := groups.Retire(ctx, "retire-merchant-group", group, true)
	if e != nil || !retired.Record().Retired {
		t.Fatal(e)
	}
	if recovered, e := groupAllocator.Reconcile(ctx, "native-group", true); e != nil || recovered.address.String() != groupInvoice.address.String() {
		t.Fatal("retirement lost original merchant distribution", e)
	}
	if _, _, e = groupIssuer.Issue(ctx, "post-retirement", "MERCAWEAVE", true); e == nil {
		t.Fatal("retired group new issuance")
	}
	watchIdentity, e := wallet.NewIdentity("40000000-0000-4000-8000-000000000012", wallet.WatchOnly, s.identity.Network(), "")
	if e != nil {
		t.Fatal(e)
	}
	watchDB, e := wallet.CreateDatabase(ctx, filepath.Join(directory, "watch.sqlite"), watchIdentity, wallet.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer watchDB.Close()
	watchManager, e := wallet.NewAddressManager(watchDB, nil)
	if e != nil {
		t.Fatal(e)
	}
	publicIssuer, e := NewIndependentIssuer(ctx, watchManager, nil, wallet.WalletGroup{})
	if e != nil {
		t.Fatal(e)
	}
	mirror, e := NewWatchOnlyIssuer(ctx, issuer, publicIssuer)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, "merchant-a", mirror.Binding(), true); e != nil {
		t.Fatal(e)
	}
	mirrorAllocator, e := NewAddressAllocator(ctx, s, "merchant-a", mirror)
	if e != nil {
		t.Fatal(e)
	}
	mirrorService, e := NewInvoiceService(ctx, mirrorAllocator, provider, InvoicePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	mirrored, e := mirrorService.Create(ctx, CreateInvoiceOptions{InvoiceID: "native-public-mirror", OrderReference: "native-public-mirror", Amount: testAmount(t, 40), Authorize: true})
	if e != nil {
		t.Fatal("actual owner/watch mirror", e)
	}
	if _, found, e := watchManager.Lookup(ctx, mirrored.address.ScriptPubKey()); e != nil || !found {
		t.Fatal("public ownership missing", e)
	}
	syncer, e := wallet.NewSynchronizer(watchDB, provider, wallet.SyncPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	source, e := NewNativeReceiptSource(syncer)
	if e != nil {
		t.Fatal(e)
	}
	processor, _ := NewProcessor(s, "native-gateway")
	scope, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = processor.AssignWallet(ctx, "merchant-a", mirror.binding.wallet, []string{"monitor"}, true); e != nil {
		t.Fatal(e)
	}
	publicMonitor, e := scope.Monitor(ctx, source)
	if e != nil {
		t.Fatal("key-free source rejected", e)
	}
	if publicMonitor.source.(*NativeReceiptSource).database != watchDB {
		t.Fatal("wrong public database")
	}
	admin, _ := NewAccessAdmin(processor)
	client, e := admin.Grant(ctx, "merchant-a", "gateway", "read-only", []Permission{Read, Monitor}, true)
	if e != nil {
		t.Fatal(e)
	}
	planner, e := wallet.NewGroupConsolidationPlanner(groups, provider, wallet.GroupConsolidationPolicy{}, wallet.GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	previewController, e := NewIndependentConsolidation(ctx, s, "merchant-a", planner, []addresses.Address{standard.address}, "native-private-public-graph", true)
	if e != nil {
		t.Fatal("public planner composition", e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximum, _ := amounts.NewFeeRate(1, 1)
	limits, _ := amounts.NewFeeLimits(testAmount(t, 100), maximum)
	if _, e = previewController.Preview(ctx, standard.address, rate, limits, nil); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("invoice receiving destination accepted as internal consolidation", e)
	}
	if _, e = NewIndependentConsolidationAPI(ctx, client, previewController); e == nil {
		t.Fatal("gateway retained private database preview scope")
	}
	if _, e = NewInvoiceAPI(ctx, client, mirrorService); e == nil {
		t.Fatal("gateway retained owner coordinator")
	}
	reader, e := scope.Invoices(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = owner.Lock(); e != nil {
		t.Fatal(e)
	}
	if library.Resources().LiveHandles != 0 {
		t.Fatal("locked merchant retained secret handle")
	}
	if e = owner.Close(); e != nil {
		t.Fatal(e)
	}
	if e = library.Close(); e != nil {
		t.Fatal(e)
	}
	got, found, e := reader.Get(ctx, mirrored.id)
	if e != nil || !found || got.address.String() != mirrored.address.String() {
		t.Fatal("public reader retained dependency on private custody", e)
	}
	if got, found, e := client.Invoice(ctx, mirrored.id); e != nil || !found || got.amount.Units() != 40 {
		t.Fatal("public grant retained private dependency", e)
	}
	if _, e = source.Snapshot(ctx); e != nil {
		t.Fatal("public initial snapshot required native custody", e)
	}
}
