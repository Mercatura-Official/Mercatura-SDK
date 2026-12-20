// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"time"
)

// Store is a merchant-scoped metadata facade over the exact accepted shared
// SQLite exchange schema. It borrows its owner; it never closes shared resources
// or retains a private wallet. Zero is invalid. Every operation names its scope.
type Store struct {
	owner    *exchange.Store
	backend  *merchantaccess.Backend
	identity exchange.Identity
	instance string
}

func NewStore(ctx context.Context, owner *exchange.Store, identity exchange.Identity) (*Store, error) {
	if ctx == nil || owner == nil || owner.Closed() || !identity.Valid() {
		return nil, invalid()
	}
	if e := owner.BindInstance(ctx, identity); e != nil {
		return nil, e
	}
	backend, e := owner.MerchantBackend(merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	return &Store{owner, backend, identity, identity.InstanceID()}, nil
}
func (s *Store) valid() error {
	if s == nil || s.owner == nil || s.backend == nil || s.owner.Closed() || !s.identity.Valid() {
		return financial(sdk.STORAGE_ERROR)
	}
	return nil
}
func (s *Store) atomic(ctx context.Context, write bool, body func(*sqlite.Tx) error) error {
	if e := s.valid(); e != nil {
		return e
	}
	return s.backend.Atomic(ctx, write, body)
}
func (s *Store) Identity() exchange.Identity {
	if s == nil {
		return exchange.Identity{}
	}
	return s.identity
}
func (s *Store) InstanceID() string {
	if s == nil {
		return ""
	}
	return s.instance
}
func (Store) String() string      { return "MerchantStore([CONTENTS REDACTED])" }
func (s *Store) GoString() string { return s.String() }
func (s *Store) merchant(tx *sqlite.Tx, merchant string, active bool) ([]any, error) {
	if identifiers(merchant) != nil {
		return nil, invalid()
	}
	row, e := one(tx, "SELECT identity,retired FROM m_merchants WHERE instance=? AND id=?", s.instance, merchant)
	if e != nil {
		return nil, e
	}
	if row == nil {
		return nil, invalid()
	}
	retired, e := integer(row[1])
	if e != nil || retired < 0 || retired > 1 {
		return nil, invalid()
	}
	if active && retired != 0 {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return row, nil
}
func (s *Store) Register(ctx context.Context, merchant string, details map[string]any, authorize bool) error {
	if e := s.valid(); e != nil {
		return e
	}
	if !authorize {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if identifiers(merchant) != nil {
		return invalid()
	}
	if details == nil {
		details = map[string]any{}
	}
	scope, e := exchange.NetworkScope(s.identity.Network())
	if e != nil {
		return e
	}
	encoded, e := canonical(map[string]any{"merchant": merchant, "network": scope, "details": details})
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT identity FROM m_merchants WHERE instance=? AND id=?", s.instance, merchant)
		if e != nil {
			return e
		}
		if row != nil {
			if row[0] != encoded {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		_, e = tx.Exec("INSERT INTO m_merchants(instance,id,identity) VALUES (?,?,?)", s.instance, merchant, encoded)
		return e
	})
}
func (s *Store) Retire(ctx context.Context, merchant string, authorize bool) error {
	if !authorize {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := s.merchant(tx, merchant, false); e != nil {
			return e
		}
		_, e := tx.Exec("UPDATE m_merchants SET retired=1 WHERE instance=? AND id=?", s.instance, merchant)
		return e
	})
}
func (s *Store) BindWallet(ctx context.Context, merchant string, binding WalletBinding, authorize bool) error {
	if e := s.valid(); e != nil {
		return e
	}
	if !authorize {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if !binding.Valid() || !binding.network.Equal(s.identity.Network()) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := s.merchant(tx, merchant, true); e != nil {
			return e
		}
		row, e := one(tx, "SELECT binding FROM m_wallets WHERE instance=? AND merchant=? AND id=?", s.instance, merchant, binding.wallet)
		if e != nil {
			return e
		}
		if row != nil {
			if row[0] != binding.record {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		row, e = one(tx, "SELECT 1 FROM m_wallets WHERE source=?", binding.sourceKey)
		if e != nil {
			return e
		}
		if row != nil {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		_, e = tx.Exec("INSERT INTO m_wallets VALUES (?,?,?,?,?,?)", s.instance, merchant, binding.wallet, binding.network.GenesisHash(), binding.sourceKey, binding.record)
		return e
	})
}
func bindingFrom(record string, identity exchange.Identity) (WalletBinding, error) {
	m, e := object(record)
	if e != nil {
		return WalletBinding{}, e
	}
	scope, e := exchange.NetworkScope(identity.Network())
	if e != nil {
		return WalletBinding{}, e
	}
	left, e := canonical(scope)
	if e != nil {
		return WalletBinding{}, e
	}
	right, e := canonical(m["network"])
	if e != nil || left != right {
		return WalletBinding{}, financial(sdk.NETWORK_MISMATCH)
	}
	id, ok := m["wallet_id"].(string)
	if !ok {
		return WalletBinding{}, invalid()
	}
	mode, ok := m["mode"].(string)
	if !ok {
		return WalletBinding{}, invalid()
	}
	source, ok := m["source_identity"].(string)
	if !ok {
		return WalletBinding{}, invalid()
	}
	values, ok := m["capabilities"].([]any)
	if !ok {
		return WalletBinding{}, invalid()
	}
	caps := []string{}
	for _, value := range values {
		v, ok := value.(string)
		if !ok {
			return WalletBinding{}, invalid()
		}
		caps = append(caps, v)
	}
	binding, e := NewWalletBinding(id, identity.Network(), WalletMode(mode), source, caps)
	if e != nil || binding.record != record {
		return WalletBinding{}, invalid()
	}
	return binding, nil
}
func (s *Store) binding(tx *sqlite.Tx, merchant, wallet string, issuance bool) (WalletBinding, error) {
	if _, e := s.merchant(tx, merchant, issuance); e != nil {
		return WalletBinding{}, e
	}
	if identifiers(wallet) != nil {
		return WalletBinding{}, invalid()
	}
	row, e := one(tx, "SELECT binding FROM m_wallets WHERE instance=? AND merchant=? AND id=?", s.instance, merchant, wallet)
	if e != nil {
		return WalletBinding{}, e
	}
	if len(row) != 1 {
		return WalletBinding{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	text, ok := row[0].(string)
	if !ok {
		return WalletBinding{}, invalid()
	}
	binding, e := bindingFrom(text, s.identity)
	if e != nil {
		return WalletBinding{}, e
	}
	if issuance && !contains(binding.capabilities, "issue") {
		return WalletBinding{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return binding, nil
}
func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func (s *Store) Wallet(ctx context.Context, merchant, wallet string) (out WalletBinding, err error) {
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = s.binding(tx, merchant, wallet, false); return e })
	return
}

type Allocation struct {
	merchant, invoice, order, wallet, operation, state, request string
	reserved                                                    int64
	address                                                     addresses.Address
	hasAddress                                                  bool
}

func (a Allocation) MerchantID() string                 { return a.merchant }
func (a Allocation) InvoiceID() string                  { return a.invoice }
func (a Allocation) OrderReference() string             { return a.order }
func (a Allocation) WalletID() string                   { return a.wallet }
func (a Allocation) OperationID() string                { return a.operation }
func (a Allocation) State() string                      { return a.state }
func (a Allocation) ReservedAt() int64                  { return a.reserved }
func (a Allocation) Address() (addresses.Address, bool) { return a.address, a.hasAddress }
func (a Allocation) Request() (map[string]any, error)   { return object(a.request) }
func (Allocation) String() string                       { return "MerchantAllocation([CONTENTS REDACTED])" }
func (a Allocation) GoString() string                   { return a.String() }
func (s *Store) allocation(tx *sqlite.Tx, merchant, invoice string) (out Allocation, found bool, err error) {
	row, e := one(tx, "SELECT order_ref,wallet,operation,state,request,reserved_at FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?", s.instance, merchant, invoice)
	if e != nil || row == nil {
		return out, false, e
	}
	values := make([]string, 5)
	for i := range values {
		v, ok := row[i].(string)
		if !ok {
			return out, false, invalid()
		}
		values[i] = v
	}
	stamp, e := integer(row[5])
	if e != nil || stamp < 0 {
		return out, false, invalid()
	}
	if identifiers(merchant, invoice, values[0], values[1], values[2]) != nil || values[3] != "CLAIMED" && values[3] != "READY" {
		return out, false, invalid()
	}
	if _, e = object(values[4]); e != nil {
		return out, false, e
	}
	out = Allocation{merchant: merchant, invoice: invoice, order: values[0], wallet: values[1], operation: values[2], state: values[3], request: values[4], reserved: stamp}
	address, e := one(tx, "SELECT address FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?", s.instance, merchant, invoice)
	if e != nil {
		return out, false, e
	}
	if address != nil {
		v, ok := address[0].(string)
		if !ok {
			return out, false, invalid()
		}
		parsed, e := addresses.Parse(v, s.identity.Network())
		if e != nil {
			return out, false, e
		}
		out.address = parsed
		out.hasAddress = true
	}
	if out.state == "READY" && !out.hasAddress {
		return out, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return out, true, nil
}
func (s *Store) Allocation(ctx context.Context, merchant, invoice string) (out Allocation, found bool, err error) {
	if identifiers(invoice) != nil {
		return out, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := s.merchant(tx, merchant, false); e != nil {
			return e
		}
		var e error
		out, found, e = s.allocation(tx, merchant, invoice)
		return e
	})
	return
}

type AllocationReservation struct {
	allocation Allocation
	token      string
	created    bool
}

func (r AllocationReservation) Allocation() Allocation { return r.allocation }
func (r AllocationReservation) Token() string          { return r.token }
func (r AllocationReservation) Created() bool          { return r.created }
func (AllocationReservation) String() string           { return "MerchantAllocationReservation(opaque)" }
func (r AllocationReservation) GoString() string       { return r.String() }

type AllocationRequest struct {
	InvoiceID, OrderReference, WalletID, Scheme string
	Details                                     map[string]any
	Authorize                                   bool
}

func (s *Store) ReserveAllocation(ctx context.Context, merchant string, request AllocationRequest) (out AllocationReservation, err error) {
	if !request.Authorize {
		return out, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if identifiers(request.InvoiceID, request.OrderReference, request.WalletID) != nil {
		return out, invalid()
	}
	if request.Scheme == "" {
		request.Scheme = "STANDARD_PQ"
	}
	if request.Scheme != "STANDARD_PQ" && request.Scheme != "MERCAWEAVE" {
		return out, invalid()
	}
	if request.Details == nil {
		request.Details = map[string]any{}
	}
	encoded, e := canonical(map[string]any{"wallet": request.WalletID, "scheme": request.Scheme, "details": request.Details})
	if e != nil {
		return out, e
	}
	digest, e := recordHash([]any{s.instance, merchant, request.InvoiceID})
	if e != nil {
		return out, e
	}
	operation := "merchant-issue-" + digest
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := s.binding(tx, merchant, request.WalletID, true); e != nil {
			return e
		}
		row, e := one(tx, "SELECT invoice,order_ref,wallet,request,token FROM m_allocations WHERE instance=? AND merchant=? AND (invoice=? OR order_ref=?)", s.instance, merchant, request.InvoiceID, request.OrderReference)
		if e != nil {
			return e
		}
		if row != nil {
			if row[0] != request.InvoiceID || row[1] != request.OrderReference || row[2] != request.WalletID || row[3] != encoded {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			saved, _, e := s.allocation(tx, merchant, request.InvoiceID)
			if e != nil {
				return e
			}
			t, ok := row[4].(string)
			if !ok || len(t) != 32 {
				return invalid()
			}
			out = AllocationReservation{saved, t, false}
			return nil
		}
		t, e := token()
		if e != nil {
			return e
		}
		now := time.Now().Unix()
		if _, e = tx.Exec("INSERT INTO m_allocations VALUES (?,?,?,?,?,?,?,?,?,'CLAIMED')", s.instance, merchant, request.InvoiceID, request.OrderReference, request.WalletID, encoded, operation, t, now); e != nil {
			return e
		}
		saved, _, e := s.allocation(tx, merchant, request.InvoiceID)
		if e != nil {
			return e
		}
		out = AllocationReservation{saved, t, true}
		return nil
	})
	return
}
func (s *Store) CompleteAllocation(ctx context.Context, merchant, invoice, token string, address addresses.Address, evidence map[string]any) (out Allocation, err error) {
	if e := s.valid(); e != nil {
		return out, e
	}
	if identifiers(invoice) != nil || len(token) != 32 || !address.Valid() || !address.Network().Equal(s.identity.Network()) || evidence == nil {
		return out, invalid()
	}
	if raw, e := hex.DecodeString(token); e != nil || len(raw) != 16 {
		return out, invalid()
	}
	encoded, e := canonical(evidence)
	if e != nil {
		return out, e
	}
	script := hex.EncodeToString(address.ScriptPubKey())
	scheme := "STANDARD_PQ"
	if address.WitnessVersion() == 3 {
		scheme = "MERCAWEAVE"
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, found, e := s.allocation(tx, merchant, invoice)
		if e != nil {
			return e
		}
		if !found {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		binding, e := s.binding(tx, merchant, row.wallet, false)
		if e != nil {
			return e
		}
		if !contains(binding.capabilities, "issue") {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		prior, e := one(tx, "SELECT token FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?", s.instance, merchant, invoice)
		if e != nil {
			return e
		}
		request, e := row.Request()
		if e != nil {
			return e
		}
		if len(prior) != 1 || prior[0] != token || request["scheme"] != scheme {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, table := range []string{"ex_internal_anchors", "ex_custody_addresses"} {
			occupied, e := one(tx, "SELECT 1 FROM "+table+" WHERE genesis=? AND script=?", address.Network().GenesisHash(), script)
			if e != nil {
				return e
			}
			if occupied != nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		old, e := one(tx, "SELECT address,evidence FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?", s.instance, merchant, invoice)
		if e != nil {
			return e
		}
		if old != nil {
			if old[0] != address.String() || old[1] != encoded {
				return financial(sdk.DUPLICATE_OPERATION)
			}
		} else {
			occupied, e := one(tx, "SELECT 1 FROM m_addresses WHERE genesis=? AND script=?", address.Network().GenesisHash(), script)
			if e != nil {
				return e
			}
			if occupied != nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			if _, e = tx.Exec("INSERT INTO m_addresses VALUES (?,?,?,?,?,?,?)", s.instance, merchant, invoice, address.Network().GenesisHash(), script, address.String(), encoded); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("UPDATE m_allocations SET state='READY' WHERE instance=? AND merchant=? AND invoice=?", s.instance, merchant, invoice); e != nil {
			return e
		}
		out, _, e = s.allocation(tx, merchant, invoice)
		return e
	})
	return
}
func (s *Store) Allocations(ctx context.Context, merchant, after string, limit int) (out []Allocation, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	if after != "" && identifiers(after) != nil || limit < 1 || limit > s.owner.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := s.merchant(tx, merchant, false); e != nil {
			return e
		}
		page, e := tx.Query("SELECT invoice FROM m_allocations WHERE instance=? AND merchant=? AND invoice>? ORDER BY invoice LIMIT ?", limit, s.instance, merchant, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			id, ok := row[0].(string)
			if !ok {
				return invalid()
			}
			value, found, e := s.allocation(tx, merchant, id)
			if e != nil {
				return e
			}
			if !found {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			out = append(out, value)
		}
		return nil
	})
	return
}

func (s *Store) checkpoint(tx *sqlite.Tx, merchant, name string, initial map[string]any) (int64, map[string]any, error) {
	if identifiers(name) != nil {
		return 0, nil, invalid()
	}
	row, e := one(tx, "SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", s.instance, merchant, name)
	if e != nil {
		return 0, nil, e
	}
	if row == nil {
		value, e := cloneRecord(initial)
		return -1, value, e
	}
	revision, e := integer(row[0])
	if e != nil || revision < 0 {
		return 0, nil, invalid()
	}
	text, ok := row[1].(string)
	if !ok {
		return 0, nil, invalid()
	}
	value, e := object(text)
	return revision, value, e
}
func (s *Store) saveCheckpoint(tx *sqlite.Tx, merchant, name string, revision int64, value map[string]any) error {
	if identifiers(name) != nil || revision < -1 || revision == math.MaxInt64 {
		return invalid()
	}
	row, e := one(tx, "SELECT revision FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", s.instance, merchant, name)
	if e != nil {
		return e
	}
	if row == nil && revision != -1 || row != nil && (row[0] != revision) {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	encoded, e := canonical(value)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO m_checkpoints VALUES (?,?,?,?,?) ON CONFLICT(instance,merchant,name) DO UPDATE SET revision=excluded.revision,value=excluded.value", s.instance, merchant, name, revision+1, encoded)
	return e
}
