// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixture(t *testing.T, policy exchange.StoragePolicy) (*Store, *exchange.Store) {
	return fixtureNetwork(t, policy, network.Options{})
}
func fixtureNetwork(t *testing.T, policy exchange.StoragePolicy, options network.Options) (*Store, *exchange.Store) {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("accepted SQLite requires cgo")
	}
	dir := os.Getenv("SDK10_MERCHANT_CRASH_DIRECTORY")
	if dir == "" {
		dir = t.TempDir()
	} else {
		owner := merchantLiveRead(t, filepath.Join(dir, "OWNER.json"))
		if owner["owner"] != "SDK10_MERCHANT_SIGKILL" || owner["nonce"] != os.Getenv("SDK10_MERCHANT_CRASH_NONCE") {
			t.Fatal("owned crash directory rejected")
		}
	}
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	owner, e := exchange.OpenStore(context.Background(), filepath.Join(dir, "exchange.sqlite"), policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { owner.Close() })
	profile, e := network.New(network.Regtest, options)
	if e != nil {
		t.Fatal(e)
	}
	identity, e := exchange.NewIdentity("merchant-tests", profile)
	if e != nil {
		t.Fatal(e)
	}
	s, e := NewStore(context.Background(), owner, identity)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Register(context.Background(), "merchant-a", map[string]any{"purpose": "owned synthetic fixture"}, true); e != nil {
		t.Fatal(e)
	}
	return s, owner
}
func testAmount(t *testing.T, n int64) amounts.Amount {
	t.Helper()
	a, e := amounts.New(n)
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func testAddress(t *testing.T, p network.Parameters, v byte) addresses.Address {
	t.Helper()
	program := make([]byte, 32)
	program[0] = v
	a, e := addresses.New(p, 2, program)
	if e != nil {
		t.Fatal(e)
	}
	return a
}

type fixtureProvider struct {
	wallet.BlockchainProvider
	profile network.Parameters
	status  wallet.ProviderStatus
}

func (p *fixtureProvider) Network() network.Parameters { return p.profile }
func (p *fixtureProvider) Status(ctx context.Context) (wallet.ProviderStatus, error) {
	if e := cancelled(ctx); e != nil {
		return wallet.ProviderStatus{}, e
	}
	return p.status, nil
}

type fixtureIssuer struct {
	binding   WalletBinding
	mu        sync.Mutex
	originals map[string]addresses.Address
	calls     atomic.Int64
	interrupt bool
}

func (i *fixtureIssuer) Binding() WalletBinding { return i.binding }
func (i *fixtureIssuer) Context() (map[string]any, error) {
	return map[string]any{"source": i.binding.sourceKey, "group": nil}, nil
}
func (i *fixtureIssuer) check(ctx context.Context) error           { return cancelled(ctx) }
func (i *fixtureIssuer) ready(ctx context.Context, s string) error { return i.check(ctx) }
func (i *fixtureIssuer) sharedStore() *exchange.Store              { return nil }
func (i *fixtureIssuer) Issue(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !authorize || cancelled(ctx) != nil || scheme != "STANDARD_PQ" {
		return addresses.Address{}, nil, invalid()
	}
	a, ok := i.originals[op]
	if !ok {
		i.calls.Add(1)
		program := make([]byte, 32)
		program[0] = byte(i.calls.Load())
		var e error
		a, e = addresses.New(i.binding.network, 2, program)
		if e != nil {
			return addresses.Address{}, nil, e
		}
		i.originals[op] = a
	}
	if i.interrupt {
		return addresses.Address{}, nil, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return a, map[string]any{"record_id": "owned-" + op, "wallet": i.binding.wallet, "sequence": i.calls.Load()}, nil
}
func (i *fixtureIssuer) Recover(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	i.mu.Lock()
	_, ok := i.originals[op]
	i.mu.Unlock()
	if !ok {
		return addresses.Address{}, nil, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return i.Issue(ctx, op, scheme, authorize)
}
func invoiceFixture(t *testing.T, policy exchange.StoragePolicy) (*Store, *InvoiceService, *fixtureIssuer, *fixtureProvider) {
	t.Helper()
	s, _ := fixture(t, policy)
	binding, e := NewWalletBinding("receiving", s.identity.Network(), PrivateWallet, "owned-public-source", []string{"monitor", "issue"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(context.Background(), "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	issuer := &fixtureIssuer{binding: binding, originals: map[string]addresses.Address{}}
	allocator, e := NewAddressAllocator(context.Background(), s, "merchant-a", issuer)
	if e != nil {
		t.Fatal(e)
	}
	hash, _ := id.ParseBlockHash(strings.Repeat("1", 64))
	provider := &fixtureProvider{profile: s.identity.Network(), status: wallet.ProviderStatus{Network: s.identity.Network(), Height: 150, BlockHash: hash, Synchronized: true, CoreVersion: 10004}}
	service, e := NewInvoiceService(context.Background(), allocator, provider, InvoicePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	return s, service, issuer, provider
}

func TestMerchantPermanentAllocationClaimsAndScope(t *testing.T) {
	s, owner := fixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	binding, e := NewWalletBinding("wallet-a", s.identity.Network(), RPCBacked, "original-owner", []string{"monitor", "issue"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	if e = s.Register(ctx, "merchant-b", nil, true); e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, "merchant-b", binding, true); e == nil {
		t.Fatal("same source crossed merchant scope")
	}
	var wg sync.WaitGroup
	var created atomic.Int64
	var failed atomic.Int64
	for j := 0; j < 12; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := s.ReserveAllocation(ctx, "merchant-a", AllocationRequest{InvoiceID: "one", OrderReference: "order-one", WalletID: binding.wallet, Authorize: true})
			if e != nil {
				failed.Add(1)
				return
			}
			if r.Created() {
				created.Add(1)
			}
		}()
	}
	wg.Wait()
	if created.Load() != 1 || failed.Load() != 0 {
		t.Fatal("claim ownership", created.Load(), failed.Load())
	}
	r, e := s.ReserveAllocation(ctx, "merchant-a", AllocationRequest{InvoiceID: "one", OrderReference: "order-one", WalletID: binding.wallet, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	a := testAddress(t, s.identity.Network(), 8)
	if _, e = s.CompleteAllocation(ctx, "merchant-a", "one", strings.Repeat("0", 32), a, map[string]any{"proof": "original"}); e == nil {
		t.Fatal("wrong token")
	}
	original, e := s.CompleteAllocation(ctx, "merchant-a", "one", r.Token(), a, map[string]any{"proof": "original"})
	if e != nil {
		t.Fatal(e)
	}
	if original.state != "READY" {
		t.Fatal("not ready")
	}
	if _, e = s.CompleteAllocation(ctx, "merchant-a", "one", r.Token(), a, map[string]any{"proof": "different"}); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("replacement evidence", e)
	}
	if _, _, e = s.Allocation(ctx, "merchant-b", "one"); e != nil {
		t.Fatal(e)
	}
	if e = owner.Close(); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.Allocation(ctx, "merchant-a", "one"); e == nil {
		t.Fatal("closed parent accepted")
	}
}

func TestInvoiceOriginalObligationIdempotencyAndReadOnlyFacade(t *testing.T) {
	s, service, issuer, provider := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	now := time.Now().Unix()
	opts := CreateInvoiceOptions{InvoiceID: "invoice", OrderReference: "order", Amount: testAmount(t, 100), CreatedAt: &now, Authorize: true}
	invoice, e := service.Create(ctx, opts)
	if e != nil {
		t.Fatal(e)
	}
	if invoice.state != AwaitingPayment || invoice.confirmations != 6 || invoice.expires-now != 1800 || issuer.calls.Load() != 1 {
		t.Fatal("default obligation")
	}
	again, e := service.Create(ctx, opts)
	if e != nil || !reflect.DeepEqual(again, invoice) || issuer.calls.Load() != 1 {
		t.Fatal("idempotent create", e)
	}
	opts.Amount = testAmount(t, 101)
	if _, e = service.Create(ctx, opts); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("mutated original", e)
	}
	reader, e := NewInvoiceReader(ctx, s, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	issuer.interrupt = true
	provider.status.Synchronized = false
	got, ok, e := reader.Get(ctx, "invoice")
	if e != nil || !ok || !reflect.DeepEqual(got, invoice) {
		t.Fatal("reader depended on custody/provider", e)
	}
	record, e := got.CanonicalRecord()
	if e != nil || record["amount_base_units"] != "100" {
		t.Fatal("exact public record", e)
	}
	request, e := got.PaymentRequest("owned", "test")
	if e != nil || !strings.Contains(request.Text(), "amount=1.00") {
		t.Fatal("payment request", request.Text(), e)
	}
	page, e := reader.Page(ctx, "", 1)
	if e != nil || len(page) != 1 {
		t.Fatal(e)
	}
	e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE m_invoices SET state='COMPLETED' WHERE instance=? AND merchant=? AND id=?", s.instance, "merchant-a", "invoice")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	got, ok, e = reader.Get(ctx, "invoice")
	if e != nil || !ok || got.state != Completed {
		t.Fatal("public state", e)
	}
}

func TestInvoiceInterruptedIssuanceRequiresOriginalRecovery(t *testing.T) {
	s, service, issuer, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	issuer.interrupt = true
	opts := CreateInvoiceOptions{InvoiceID: "interrupted", OrderReference: "interrupted", Amount: testAmount(t, 50), Authorize: true}
	if _, e := service.Create(ctx, opts); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal(e)
	}
	issuer.interrupt = false
	if _, e := service.Create(ctx, opts); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("automatic replacement", e)
	}
	if issuer.calls.Load() != 1 {
		t.Fatal("duplicate issuance")
	}
	allocation, e := service.allocator.Reconcile(ctx, "interrupted", true)
	if e != nil || allocation.state != "READY" {
		t.Fatal("original reconciliation", e)
	}
	got, e := service.Create(ctx, opts)
	if e != nil || got.amount.Units() != 50 || issuer.calls.Load() != 1 {
		t.Fatal("reconciled invoice", e)
	}
	if _, _, e = s.Allocation(ctx, "merchant-a", "missing"); e != nil {
		t.Fatal(e)
	}
	if _, e = service.allocator.Reconcile(ctx, "missing", true); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("missing original created", e)
	}
}

func TestInvoiceExpiryCancellationAndRetirement(t *testing.T) {
	s, service, _, provider := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	past := time.Now().Unix() - 2000
	expired, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "expired", OrderReference: "expired", Amount: testAmount(t, 5), CreatedAt: &past, Authorize: true})
	if e != nil || expired.state != Expired {
		t.Fatal(e)
	}
	cancelled, e := service.Cancel(ctx, "expired", true)
	if e != nil || cancelled.state != Cancelled {
		t.Fatal(e)
	}
	if _, e = service.Create(ctx, CreateInvoiceOptions{InvoiceID: "active", OrderReference: "active", Amount: testAmount(t, 5), Authorize: true}); e != nil {
		t.Fatal(e)
	}
	before := time.Now().Unix()
	unchanged, e := service.Expire(ctx, "active", &before, true)
	if e != nil || unchanged.state != AwaitingPayment {
		t.Fatal(e)
	}
	provider.status.Synchronized = false
	if _, e = service.Create(ctx, CreateInvoiceOptions{InvoiceID: "unsafe", OrderReference: "unsafe", Amount: testAmount(t, 5), Authorize: true}); e == nil {
		t.Fatal("unsynced issuance")
	}
	provider.status.Synchronized = true
	if e = s.Retire(ctx, "merchant-a", true); e != nil {
		t.Fatal(e)
	}
	if _, e = service.Create(ctx, CreateInvoiceOptions{InvoiceID: "retired", OrderReference: "retired", Amount: testAmount(t, 5), Authorize: true}); e == nil {
		t.Fatal("retired merchant issuance")
	}
	if got, found, e := service.Get(ctx, "active"); e != nil || !found || got.amount.Units() != 5 {
		t.Fatal("retirement discarded obligation", e)
	}
}

func TestInvoiceEventPressureAtomicRollback(t *testing.T) {
	policy, e := exchange.NewStoragePolicy(exchange.StorageOptions{MaximumPendingEvents: 1})
	if e != nil {
		t.Fatal(e)
	}
	s, service, issuer, _ := invoiceFixture(t, policy)
	ctx := context.Background()
	for n := 1; n <= 2; n++ {
		_, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: fmt.Sprint("invoice", n), OrderReference: fmt.Sprint("order", n), Amount: testAmount(t, 1), Authorize: true})
		if n == 1 && e != nil || n == 2 && !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
			t.Fatal(n, e)
		}
	}
	if issuer.calls.Load() != 2 {
		t.Fatal("original issuance missing")
	}
	if _, found, e := service.Get(ctx, "invoice2"); e != nil || found {
		t.Fatal("partial invoice commit", e)
	}
	allocation, found, e := s.Allocation(ctx, "merchant-a", "invoice2")
	if e != nil || !found || allocation.state != "READY" {
		t.Fatal("lost original allocation", e)
	}
}

func TestMerchantZeroAndCancelledValuesFailClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var s Store
	var r InvoiceReader
	var l InvoiceLifecycle
	var service InvoiceService
	var a AddressAllocator
	var i IndependentIssuer
	var rpc RPCIssuer
	var watch WatchOnlyIssuer
	checks := []func() error{func() error { return s.Register(ctx, "a", nil, true) }, func() error { return s.BindWallet(ctx, "a", WalletBinding{}, true) }, func() error { _, _, e := s.Allocation(ctx, "a", "a"); return e }, func() error { _, e := s.Allocations(ctx, "a", "", 1); return e }, func() error { _, _, e := r.Get(ctx, "a"); return e }, func() error { _, e := l.Cancel(ctx, "a", true); return e }, func() error { _, e := service.Create(ctx, CreateInvoiceOptions{Authorize: true}); return e }, func() error { return a.check(ctx) }, func() error { return i.check(ctx) }, func() error { return rpc.check(ctx) }, func() error { return watch.check(ctx) }}
	for index, f := range checks {
		if e := f(); e == nil {
			t.Fatal("zero accepted", index)
		}
	}
	_, svc, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	if _, e := svc.Create(ctx, CreateInvoiceOptions{InvoiceID: "a", OrderReference: "a", Amount: testAmount(t, 1), Authorize: true}); !errors.Is(e, context.Canceled) {
		t.Fatal("lost cancellation", e)
	}
}
