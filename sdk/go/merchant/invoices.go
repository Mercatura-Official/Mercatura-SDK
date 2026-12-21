// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"math"
	"strconv"
	"time"
)

func same(a, b any) bool {
	left, e := canonical(a)
	if e != nil {
		return false
	}
	right, e := canonical(b)
	return e == nil && left == right
}
func mapAt(m map[string]any, key string) (map[string]any, error) {
	v, ok := m[key].(map[string]any)
	if !ok {
		return nil, invalid()
	}
	return v, nil
}

// InvoiceReader borrows only scoped public storage. It retains no issuer,
// blockchain provider, wallet, signer, private key or owner-process coordinator.
// Zero is invalid. Reads never establish payment, custody or financial readiness.
type InvoiceReader struct {
	store    *Store
	merchant string
}

func NewInvoiceReader(ctx context.Context, store *Store, merchant string) (*InvoiceReader, error) {
	if e := store.valid(); e != nil {
		return nil, e
	}
	r := &InvoiceReader{store, merchant}
	e := store.atomic(ctx, false, func(tx *sqlite.Tx) error { _, e := store.merchant(tx, merchant, false); return e })
	if e != nil {
		return nil, e
	}
	return r, nil
}
func (r *InvoiceReader) valid() error {
	if r == nil || r.store == nil || identifiers(r.merchant) != nil {
		return invalid()
	}
	return r.store.valid()
}
func (r *InvoiceReader) invoice(tx *sqlite.Tx, id string) (Invoice, bool, error) {
	bad := func() (Invoice, bool, error) { return Invoice{}, false, financial(sdk.FINANCIAL_READINESS_FAILED) }
	if identifiers(id) != nil {
		return Invoice{}, false, invalid()
	}
	row, e := one(tx, "SELECT terms,state,revision FROM m_invoices WHERE instance=? AND merchant=? AND id=?", r.store.instance, r.merchant, id)
	if e != nil {
		return Invoice{}, false, e
	}
	if row == nil {
		return Invoice{}, false, nil
	}
	text, ok := row[0].(string)
	if !ok {
		return bad()
	}
	terms, e := object(text)
	if e != nil {
		return bad()
	}
	allocation, found, e := r.store.allocation(tx, r.merchant, id)
	if e != nil {
		return Invoice{}, false, e
	}
	if !found || allocation.state != "READY" || !allocation.hasAddress {
		return bad()
	}
	expected := map[string]any{"schema_version": int64(1), "invoice_id": id, "merchant_id": r.merchant, "wallet_id": allocation.wallet, "order_reference": allocation.order, "genesis_hash": r.store.identity.Network().GenesisHash(), "address": allocation.address.String(), "address_scheme": "STANDARD_PQ"}
	if allocation.address.WitnessVersion() == 3 {
		expected["address_scheme"] = "MERCAWEAVE"
	}
	for k, v := range expected {
		if !same(terms[k], v) {
			return bad()
		}
	}
	units, ok := terms["amount_base_units"].(string)
	if !ok || len(units) < 1 || len(units) > 18 || units[0] == '0' {
		return bad()
	}
	for _, c := range units {
		if c < '0' || c > '9' {
			return bad()
		}
	}
	n, e := strconv.ParseInt(units, 10, 64)
	if e != nil {
		return bad()
	}
	value, e := amounts.New(n)
	if e != nil {
		return bad()
	}
	created, e := number(terms["created_at"])
	if e != nil {
		return bad()
	}
	expires, e := number(terms["expires_at"])
	if e != nil {
		return bad()
	}
	conf, e := number(terms["required_confirmations"])
	if e != nil {
		return bad()
	}
	rev, e := integer(row[2])
	if e != nil {
		return bad()
	}
	state, ok := row[1].(string)
	if !ok {
		return bad()
	}
	request, e := allocation.Request()
	if e != nil {
		return bad()
	}
	details, e := mapAt(request, "details")
	if e != nil {
		return bad()
	}
	application, e := mapAt(details, "application")
	if e != nil {
		return bad()
	}
	original, e := mapAt(application, "invoice_request")
	if e != nil {
		return bad()
	}
	originalCreated := original["created_at"]
	if originalCreated == nil {
		originalCreated = allocation.reserved
	}
	if original["amount_base_units"] != units || !same(original["required_confirmations"], conf) || original["scheme"] != expected["address_scheme"] || original["wallet_id"] != allocation.wallet || !same(originalCreated, created) || !same(original["lifetime_seconds"], expires-created) {
		return bad()
	}
	i := Invoice{id, r.merchant, allocation.wallet, allocation.order, allocation.address, value, created, expires, conf, rev, InvoiceState(state)}
	if validInvoice(i) != nil {
		return bad()
	}
	return i, true, nil
}
func (r *InvoiceReader) Get(ctx context.Context, id string) (out Invoice, found bool, err error) {
	if e := r.valid(); e != nil {
		return out, false, e
	}
	err = r.store.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, found, e = r.invoice(tx, id); return e })
	return
}
func (r *InvoiceReader) Page(ctx context.Context, after string, limit int) (out []Invoice, err error) {
	if e := r.valid(); e != nil {
		return nil, e
	}
	if after != "" && identifiers(after) != nil || limit < 1 || limit > r.store.owner.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = r.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT id FROM m_invoices WHERE instance=? AND merchant=? AND id>? ORDER BY id LIMIT ?", limit, r.store.instance, r.merchant, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			id, ok := row[0].(string)
			if !ok {
				return invalid()
			}
			value, found, e := r.invoice(tx, id)
			if e != nil {
				return e
			}
			if !found {
				return invalid()
			}
			out = append(out, value)
		}
		return nil
	})
	return
}
func (InvoiceReader) String() string      { return "MerchantInvoiceReader([PUBLIC SCOPE REDACTED])" }
func (r *InvoiceReader) GoString() string { return r.String() }

// InvoiceLifecycle provides explicit local expiry/cancellation, never proof of
// settlement or fulfillment. It borrows only the public reader and shared store.
type InvoiceLifecycle struct{ *InvoiceReader }

func NewInvoiceLifecycle(ctx context.Context, store *Store, merchant string) (*InvoiceLifecycle, error) {
	r, e := NewInvoiceReader(ctx, store, merchant)
	if e != nil {
		return nil, e
	}
	return &InvoiceLifecycle{r}, nil
}
func (r *InvoiceReader) event(tx *sqlite.Tx, kind, invoice string, revision int64, payload map[string]any, now int64) error {
	if identifiers(kind, invoice) != nil || revision < 0 || utc(now) != nil {
		return invalid()
	}
	maximum := r.store.backend.MaximumPending
	if maximum < 1 {
		return invalid()
	}
	pending, e := tx.Query("SELECT sequence FROM m_outbox WHERE instance=? AND merchant=? AND published=0 ORDER BY sequence LIMIT ?", maximum, r.store.instance, r.merchant, maximum)
	if e != nil {
		return e
	}
	if len(pending.Rows) >= maximum {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	id, e := recordHash([]any{r.store.instance, r.merchant, invoice, revision, kind})
	if e != nil {
		return e
	}
	bodyPayload := map[string]any{"merchant_id": r.merchant, "invoice_id": invoice}
	for k, v := range payload {
		if k == "merchant_id" || k == "invoice_id" {
			return invalid()
		}
		bodyPayload[k] = v
	}
	body, e := canonical(map[string]any{"schema_version": int64(1), "event_id": id, "event_type": kind, "genesis_hash": r.store.identity.Network().GenesisHash(), "source_id": r.store.instance, "source_type": "LOCAL_OPERATION", "stream_id": r.merchant, "observed_at": now, "payload": bodyPayload})
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO m_outbox(instance,merchant,event,kind,body) VALUES (?,?,?,?,?)", r.store.instance, r.merchant, id, kind, body)
	return e
}
func (l *InvoiceLifecycle) transition(ctx context.Context, id string, target InvoiceState, now int64, authorize bool) (out Invoice, err error) {
	if !authorize {
		return out, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if l == nil || l.InvoiceReader == nil || l.valid() != nil || utc(now) != nil {
		return out, invalid()
	}
	err = l.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		current, found, e := l.invoice(tx, id)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		out = current
		if current.state == target {
			return nil
		}
		switch target {
		case Expired:
			if now < current.expires || current.state != Created && current.state != AwaitingPayment {
				return nil
			}
		case Cancelled:
			if current.state != Created && current.state != AwaitingPayment && current.state != Expired {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			row, e := one(tx, "SELECT 1 FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? LIMIT 1", l.store.instance, l.merchant, id)
			if e != nil {
				return e
			}
			if row != nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		default:
			return invalid()
		}
		if current.revision == math.MaxInt64 {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		rev := current.revision + 1
		if e = l.event(tx, "INVOICE_"+string(target), id, rev, map[string]any{"previous_state": string(current.state), "state": string(target)}, now); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?", string(target), rev, l.store.instance, l.merchant, id); e != nil {
			return e
		}
		out, _, e = l.invoice(tx, id)
		return e
	})
	return
}
func (l *InvoiceLifecycle) Expire(ctx context.Context, id string, now *int64, authorize bool) (Invoice, error) {
	t, e := currentUTC(now)
	if e != nil {
		return Invoice{}, e
	}
	return l.transition(ctx, id, Expired, t, authorize)
}
func (l *InvoiceLifecycle) Cancel(ctx context.Context, id string, authorize bool) (Invoice, error) {
	return l.transition(ctx, id, Cancelled, time.Now().Unix(), authorize)
}

// InvoiceService is an owner-side issuance controller. Read-only services use
// a separately constructed InvoiceReader, which cannot retain this controller.
type InvoiceService struct {
	*InvoiceLifecycle
	allocator *AddressAllocator
	provider  wallet.BlockchainProvider
	policy    InvoicePolicy
}

func NewInvoiceService(ctx context.Context, allocator *AddressAllocator, provider wallet.BlockchainProvider, policy InvoicePolicy) (*InvoiceService, error) {
	if allocator == nil || allocator.store == nil || provider == nil || !provider.Network().Equal(allocator.store.identity.Network()) {
		return nil, invalid()
	}
	policy, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	l, e := NewInvoiceLifecycle(ctx, allocator.store, allocator.merchant)
	if e != nil {
		return nil, e
	}
	return &InvoiceService{l, allocator, provider, policy}, nil
}
func (s *InvoiceService) ready(ctx context.Context, scheme string) error {
	if s == nil || s.provider == nil || s.allocator == nil {
		return invalid()
	}
	status, e := s.provider.Status(ctx)
	if e != nil {
		return e
	}
	if !status.Network.Equal(s.store.identity.Network()) || !status.Synchronized || !reference.SupportsCoreVersion(status.CoreVersion) || status.Height < 0 || status.Height > math.MaxInt32 || status.BlockHash.String() == "0000000000000000000000000000000000000000000000000000000000000000" {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if scheme == "MERCAWEAVE" {
		active, e := status.Network.Activation("mercaweave", status.Height)
		if e != nil {
			return e
		}
		if !active {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	return s.allocator.issuer.ready(ctx, scheme)
}

type CreateInvoiceOptions struct {
	InvoiceID, OrderReference, Scheme                 string
	Amount                                            amounts.Amount
	CreatedAt, LifetimeSeconds, RequiredConfirmations *int64
	Handling                                          *HandlingPolicy
	Authorize                                         bool
}

func (s *InvoiceService) Create(ctx context.Context, o CreateInvoiceOptions) (out Invoice, err error) {
	if !o.Authorize {
		return out, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if s == nil || s.InvoiceLifecycle == nil || s.InvoiceReader == nil {
		return out, invalid()
	}
	if identifiers(o.InvoiceID, o.OrderReference) != nil || o.Amount.Units() == 0 {
		return out, invalid()
	}
	if o.Scheme == "" {
		o.Scheme = "STANDARD_PQ"
	}
	if o.Scheme != "STANDARD_PQ" && o.Scheme != "MERCAWEAVE" {
		return out, invalid()
	}
	p := s.policy
	if o.LifetimeSeconds != nil {
		if *o.LifetimeSeconds < 1 {
			return out, invalid()
		}
		p.LifetimeSeconds = *o.LifetimeSeconds
	}
	if o.RequiredConfirmations != nil {
		if *o.RequiredConfirmations < 1 {
			return out, invalid()
		}
		p.RequiredConfirmations = *o.RequiredConfirmations
	}
	p, e := p.normalized()
	if e != nil {
		return out, e
	}
	var created any
	if o.CreatedAt != nil {
		if _, e = addTime(*o.CreatedAt, p.LifetimeSeconds); e != nil {
			return out, e
		}
		created = *o.CreatedAt
	}
	issuer, e := s.allocator.issuer.Context()
	if e != nil {
		return out, e
	}
	request := map[string]any{"wallet_id": s.allocator.issuer.Binding().wallet, "issuer_context": issuer, "amount_base_units": strconv.FormatInt(o.Amount.Units(), 10), "scheme": o.Scheme, "created_at": created, "lifetime_seconds": p.LifetimeSeconds, "required_confirmations": p.RequiredConfirmations}
	handling := HandlingPolicy{}
	if o.Handling != nil {
		handling = *o.Handling
	}
	hr, e := handling.Record()
	if e != nil {
		return out, e
	}
	if o.Handling != nil {
		request["handling_policy"] = hr
	}
	application := map[string]any{"invoice_request": request}
	old, found, e := s.Get(ctx, o.InvoiceID)
	if e != nil {
		return out, e
	}
	if found {
		allocation, _, e := s.store.Allocation(ctx, s.merchant, o.InvoiceID)
		if e != nil {
			return out, e
		}
		saved, e := allocation.Request()
		if e != nil {
			return out, e
		}
		details, e := mapAt(saved, "details")
		if e != nil {
			return out, e
		}
		if allocation.order != o.OrderReference || !same(details["application"], application) {
			return out, financial(sdk.DUPLICATE_OPERATION)
		}
		return old, nil
	}
	if e = s.ready(ctx, o.Scheme); e != nil {
		return out, e
	}
	allocation, e := s.allocator.Allocate(ctx, AllocationRequest{InvoiceID: o.InvoiceID, OrderReference: o.OrderReference, Scheme: o.Scheme, Details: application, Authorize: true})
	if e != nil {
		return out, e
	}
	if e = s.ready(ctx, o.Scheme); e != nil {
		return out, e
	}
	createdAt := allocation.reserved
	if o.CreatedAt != nil {
		createdAt = *o.CreatedAt
	}
	expires, e := addTime(createdAt, p.LifetimeSeconds)
	if e != nil {
		return out, e
	}
	now := time.Now().Unix()
	terms, e := canonical(map[string]any{"schema_version": int64(1), "invoice_id": o.InvoiceID, "merchant_id": s.merchant, "wallet_id": allocation.wallet, "order_reference": o.OrderReference, "genesis_hash": s.store.identity.Network().GenesisHash(), "address": allocation.address.String(), "address_scheme": o.Scheme, "amount_base_units": strconv.FormatInt(o.Amount.Units(), 10), "created_at": createdAt, "expires_at": expires, "required_confirmations": p.RequiredConfirmations})
	if e != nil {
		return out, e
	}
	handlingText, e := canonical(hr)
	if e != nil {
		return out, e
	}
	err = s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		previous, found, e := s.invoice(tx, o.InvoiceID)
		if e != nil {
			return e
		}
		if found {
			out = previous
			return nil
		}
		if _, e = s.store.merchant(tx, s.merchant, true); e != nil {
			return e
		}
		state := AwaitingPayment
		if now >= expires {
			state = Expired
		}
		if _, e = tx.Exec("INSERT INTO m_invoices(instance,merchant,id,terms,state) VALUES (?,?,?,?,?)", s.store.instance, s.merchant, o.InvoiceID, terms, string(state)); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO m_invoice_handling VALUES (?,?,?,?)", s.store.instance, s.merchant, o.InvoiceID, handlingText); e != nil {
			return e
		}
		if e = s.event(tx, "INVOICE_CREATED", o.InvoiceID, 0, map[string]any{"amount_base_units": strconv.FormatInt(o.Amount.Units(), 10), "state": string(state)}, now); e != nil {
			return e
		}
		out, _, e = s.invoice(tx, o.InvoiceID)
		return e
	})
	return
}

// CanonicalRecord returns an exact public representation for portable reporting.
// Original amounts are decimal strings; revisions/timestamps are exact integers.
func (i Invoice) CanonicalRecord() (map[string]any, error) {
	if e := validInvoice(i); e != nil {
		return nil, e
	}
	return cloneRecord(map[string]any{"invoice_id": i.id, "merchant_id": i.merchant, "wallet_id": i.wallet, "order_reference": i.order, "genesis_hash": i.GenesisHash(), "address": i.address.String(), "address_scheme": i.AddressScheme(), "amount_base_units": strconv.FormatInt(i.amount.Units(), 10), "created_at": json.Number(strconv.FormatInt(i.created, 10)), "expires_at": i.expires, "required_confirmations": i.confirmations, "state": string(i.state), "revision": i.revision})
}
