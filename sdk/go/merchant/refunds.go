// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
	"strconv"
	"sync"
	"time"
)

// Refund preserves an invoice-linked immutable destination authorization and
// the original qualified financial engine operation. Zero is invalid.
type Refund struct {
	id, invoice, operation, state, terms, txid string
	submitted                                  bool
}

func (r Refund) ID() string                     { return r.id }
func (r Refund) InvoiceID() string              { return r.invoice }
func (r Refund) OperationID() string            { return r.operation }
func (r Refund) State() string                  { return r.state }
func (r Refund) Terms() (map[string]any, error) { return object(r.terms) }
func (r Refund) TransactionID() string          { return r.txid }
func (r Refund) Submitted() bool                { return r.submitted }
func (Refund) String() string                   { return "MerchantRefund([CONTENTS REDACTED])" }
func (r Refund) GoString() string               { return r.String() }

// RefundBalance reports aggregate invoice budget, never an inferred destination
// or instruction to refund a discrepancy. Optional values mean unavailable.
type RefundBalance struct {
	Eligible, Available    *string
	Reserved, Submitted    string
	ReconciliationRequired bool
}

func (RefundBalance) String() string     { return "MerchantRefundBalance([CONTENTS REDACTED])" }
func (b RefundBalance) GoString() string { return b.String() }

type RefundPreview struct {
	InvoiceID   string
	Destination addresses.Address
	Amount      amounts.Amount
	Balance     RefundBalance
	Fee         amounts.FeeQuote
	ObservedTip string
}

func (RefundPreview) FinancialAuthorization() bool { return false }
func (RefundPreview) ReservationCreated() bool     { return false }
func (RefundPreview) String() string               { return "MerchantRefundPreview([CONTENTS REDACTED])" }
func (p RefundPreview) GoString() string           { return p.String() }

// RefundService is an owner-side invoice budget facade over the existing
// qualified WithdrawalService. It never infers a destination from inputs and
// never automatically refunds a partial, late or excess payment. It borrows all
// resources. Read-only gateways must not retain this financial controller.
type RefundService struct {
	*InvoiceReader
	settlement    *SettlementEngine
	engine        refundEngine
	financeWallet string
	gate          *sync.Mutex
}

// The constructor accepts only the qualified concrete SDK engine. This private
// interface lets owned tests exercise merchant durability and scope failures
// without substituting an application runtime financial implementation.
type refundEngine interface {
	financialEngine
	MerchantRequireReady(context.Context, merchantaccess.Permit) error
	MerchantFeePreview(context.Context, merchantaccess.Permit, addresses.Address, amounts.Amount, amounts.FeeLimits, amounts.FeeRate) (amounts.FeeQuote, string, error)
	Authorize(context.Context, exchange.WithdrawalAuthorization) (exchange.WithdrawalObservation, error)
}

func NewRefundService(ctx context.Context, settlement *SettlementEngine, engine *exchange.WithdrawalService, financeWallet string) (*RefundService, error) {
	if e := settlement.valid(); e != nil {
		return nil, e
	}
	if engine == nil || identifiers(financeWallet) != nil {
		return nil, invalid()
	}
	m := settlement.monitor
	reader, e := NewInvoiceReader(ctx, m.store, m.merchant)
	if e != nil {
		return nil, e
	}
	s := &RefundService{reader, settlement, engine, financeWallet, &sync.Mutex{}}
	if e = s.authority(ctx, false); e != nil {
		return nil, e
	}
	return s, nil
}
func (s *RefundService) validRefund() error {
	if s == nil || s.InvoiceReader == nil || s.engine == nil || s.settlement == nil || s.gate == nil || identifiers(s.financeWallet) != nil {
		return invalid()
	}
	return s.valid()
}
func (s *RefundService) authority(ctx context.Context, active bool) error {
	if e := s.validRefund(); e != nil {
		return e
	}
	info, e := s.engine.MerchantFinance(ctx, merchantaccess.Controller())
	if e != nil {
		return e
	}
	if info.Store != s.store.owner || info.Identity.InstanceID() != s.store.instance || !info.Identity.Network().Equal(s.store.identity.Network()) || info.WalletAlias != s.financeWallet || info.Purpose != "" {
		return financial(sdk.NETWORK_MISMATCH)
	}
	return s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := s.store.merchant(tx, s.merchant, active); e != nil {
			return e
		}
		b, e := s.store.binding(tx, s.merchant, s.financeWallet, false)
		if e != nil {
			return e
		}
		if b.mode != RPCBacked || !contains(b.capabilities, "spend") || b.source != info.SourceIdentity {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
}
func (s *RefundService) name(kind, key string) (string, error) {
	if identifiers(kind, key) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{s.merchant, key})
	return "refund-" + kind + "-" + digest, e
}
func (s *RefundService) budget(tx *sqlite.Tx, invoice string) (int64, map[string]any, error) {
	name, e := s.name("budget", invoice)
	if e != nil {
		return 0, nil, e
	}
	rev, v, e := s.store.checkpoint(tx, s.merchant, name, map[string]any{"reserved": "0", "submitted": "0", "holds": int64(0)})
	if e != nil {
		return 0, nil, e
	}
	if len(v) != 3 {
		return 0, nil, invalid()
	}
	for _, key := range []string{"reserved", "submitted"} {
		text, ok := v[key].(string)
		if !ok {
			return 0, nil, invalid()
		}
		if _, e := total(text); e != nil {
			return 0, nil, e
		}
	}
	holds, e := integer(v["holds"])
	if e != nil || holds < 0 {
		return 0, nil, invalid()
	}
	return rev, v, nil
}
func (s *RefundService) row(tx *sqlite.Tx, id string) (Refund, bool, error) {
	if identifiers(id) != nil {
		return Refund{}, false, invalid()
	}
	row, e := one(tx, "SELECT invoice,details,state,engine_operation FROM m_refunds WHERE instance=? AND merchant=? AND id=?", s.store.instance, s.merchant, id)
	if e != nil {
		return Refund{}, false, e
	}
	if row == nil {
		return Refund{}, false, nil
	}
	strings := make([]string, 4)
	for i, v := range row {
		text, ok := v.(string)
		if !ok {
			return Refund{}, false, invalid()
		}
		strings[i] = text
	}
	if identifiers(strings[0], strings[2], strings[3]) != nil {
		return Refund{}, false, invalid()
	}
	terms, e := object(strings[1])
	if e != nil {
		return Refund{}, false, e
	}
	digest, e := recordHash([]any{s.store.instance, s.merchant, id})
	if e != nil {
		return Refund{}, false, e
	}
	if strings[3] != "merchant-refund-"+digest || terms["invoice_id"] != strings[0] || terms["wallet_id"] != s.financeWallet {
		return Refund{}, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	destination, ok := terms["destination"].(string)
	if !ok {
		return Refund{}, false, invalid()
	}
	address, e := addresses.Parse(destination, s.store.identity.Network())
	if e != nil {
		return Refund{}, false, e
	}
	if terms["script"] != hexScript(address.ScriptPubKey()) {
		return Refund{}, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	for _, key := range []string{"amount_base_units", "maximum_fee_base_units"} {
		value, ok := terms[key].(string)
		if !ok {
			return Refund{}, false, invalid()
		}
		n, e := total(value)
		if e != nil || !n.IsInt64() {
			return Refund{}, false, invalid()
		}
		if _, e = amounts.New(n.Int64()); e != nil || key == "amount_base_units" && n.Sign() == 0 {
			return Refund{}, false, invalid()
		}
	}
	rate, ok := terms["maximum_rate"].([]any)
	if !ok || len(rate) != 2 {
		return Refund{}, false, invalid()
	}
	numerator, e := integer(rate[0])
	if e != nil {
		return Refund{}, false, e
	}
	denominator, e := integer(rate[1])
	if e != nil {
		return Refund{}, false, e
	}
	if _, e = amounts.NewFeeRate(numerator, denominator); e != nil {
		return Refund{}, false, e
	}
	name, e := s.name("operation", id)
	if e != nil {
		return Refund{}, false, e
	}
	_, projection, e := s.store.checkpoint(tx, s.merchant, name, map[string]any{"txid": nil, "submitted": false})
	if e != nil {
		return Refund{}, false, e
	}
	submitted, ok := projection["submitted"].(bool)
	if !ok {
		return Refund{}, false, invalid()
	}
	txid := ""
	if projection["txid"] != nil {
		txid, ok = projection["txid"].(string)
		if !ok {
			return Refund{}, false, invalid()
		}
	}
	return Refund{id, strings[0], strings[3], strings[2], strings[1], txid, submitted}, true, nil
}
func (s *RefundService) Get(ctx context.Context, id string) (out Refund, err error) {
	if e := s.validRefund(); e != nil {
		return out, e
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var found bool
		var e error
		out, found, e = s.row(tx, id)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		return nil
	})
	return
}
func (s *RefundService) Refunds(ctx context.Context, invoice, after string, limit int) (out []Refund, err error) {
	if e := s.validRefund(); e != nil {
		return nil, e
	}
	if after != "" && identifiers(after) != nil || limit < 1 || limit > 128 || limit > s.store.owner.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		_, found, e := s.invoice(tx, invoice)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		page, e := tx.Query("SELECT id FROM m_refunds WHERE instance=? AND merchant=? AND invoice=? AND id>? ORDER BY id LIMIT ?", limit, s.store.instance, s.merchant, invoice, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			id, ok := row[0].(string)
			if !ok {
				return invalid()
			}
			r, found, e := s.row(tx, id)
			if e != nil {
				return e
			}
			if !found {
				return invalid()
			}
			out = append(out, r)
		}
		return nil
	})
	return
}
func (s *RefundService) Balance(ctx context.Context, invoice string) (out RefundBalance, err error) {
	if e := s.validRefund(); e != nil {
		return out, e
	}
	settlement, e := s.settlement.Settlement(ctx, invoice)
	if e != nil {
		return out, e
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		_, budget, e := s.budget(tx, invoice)
		if e != nil {
			return e
		}
		reserved, e := total(budget["reserved"].(string))
		if e != nil {
			return e
		}
		holds, e := integer(budget["holds"])
		if e != nil {
			return e
		}
		out = RefundBalance{Eligible: settlement.CurrentEligible, Reserved: reserved.String(), Submitted: budget["submitted"].(string), ReconciliationRequired: holds > 0}
		if settlement.Current && settlement.CurrentEligible != nil {
			eligible, e := total(*settlement.CurrentEligible)
			if e != nil {
				return e
			}
			if reserved.Cmp(eligible) > 0 {
				out.ReconciliationRequired = true
			}
			if !out.ReconciliationRequired {
				available := new(big.Int).Sub(eligible, reserved).String()
				out.Available = &available
			}
		}
		return nil
	})
	return
}
func (s *RefundService) terms(invoice string, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits) (map[string]any, error) {
	if identifiers(invoice) != nil || !destination.Valid() || !destination.Network().Equal(s.store.identity.Network()) || value.Units() == 0 || !limits.Valid() {
		return nil, invalid()
	}
	return map[string]any{"invoice_id": invoice, "wallet_id": s.financeWallet, "destination": destination.String(), "script": hexScript(destination.ScriptPubKey()), "amount_base_units": strconv.FormatInt(value.Units(), 10), "maximum_fee_base_units": strconv.FormatInt(limits.MaximumFee().Units(), 10), "maximum_rate": []any{limits.MaximumRate().Numerator(), limits.MaximumRate().Denominator()}}, nil
}
func (s *RefundService) Preview(ctx context.Context, invoice string, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (RefundPreview, error) {
	if e := s.validRefund(); e != nil {
		return RefundPreview{}, e
	}
	if _, e := s.terms(invoice, destination, value, limits); e != nil {
		return RefundPreview{}, e
	}
	if e := s.authority(ctx, true); e != nil {
		return RefundPreview{}, e
	}
	balance, e := s.Balance(ctx, invoice)
	if e != nil {
		return RefundPreview{}, e
	}
	if balance.Available == nil {
		return RefundPreview{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	available, e := total(*balance.Available)
	if e != nil {
		return RefundPreview{}, e
	}
	if available.Cmp(big.NewInt(value.Units())) < 0 {
		return RefundPreview{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	quote, tip, e := s.engine.MerchantFeePreview(ctx, merchantaccess.Controller(), destination, value, limits, rate)
	if e != nil {
		return RefundPreview{}, e
	}
	return RefundPreview{invoice, destination, value, balance, quote, tip}, nil
}

type RefundAuthorization struct {
	RefundID, InvoiceID string
	Destination         addresses.Address
	Amount              amounts.Amount
	FeeLimits           amounts.FeeLimits
	ApprovalEvidence    any
	Authorize           bool
}

func (s *RefundService) reserveBudget(tx *sqlite.Tx, id, invoice, encoded string, value amounts.Amount, snapshot ReceiptSourceSnapshot) (Refund, error) {
	if _, e := s.store.merchant(tx, s.merchant, true); e != nil {
		return Refund{}, e
	}
	prior, found, e := s.row(tx, id)
	if e != nil {
		return Refund{}, e
	}
	if found {
		if prior.terms != encoded {
			return Refund{}, financial(sdk.DUPLICATE_OPERATION)
		}
		return prior, nil
	}
	record, found, e := s.invoice(tx, invoice)
	if e != nil {
		return Refund{}, e
	}
	if !found || record.wallet != s.settlement.monitor.source.WalletID() {
		return Refund{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	current, _, e := s.settlement.current(tx, snapshot)
	if e != nil {
		return Refund{}, e
	}
	if !current {
		return Refund{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	row, e := one(tx, "SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?", s.store.instance, s.merchant, invoice)
	if e != nil {
		return Refund{}, e
	}
	eligible := new(big.Int)
	if row != nil {
		text, ok := row[0].(string)
		if !ok {
			return Refund{}, invalid()
		}
		eligible, e = total(text)
		if e != nil {
			return Refund{}, e
		}
	}
	revision, budget, e := s.budget(tx, invoice)
	if e != nil {
		return Refund{}, e
	}
	reserved, e := total(budget["reserved"].(string))
	if e != nil {
		return Refund{}, e
	}
	holds, e := integer(budget["holds"])
	if e != nil {
		return Refund{}, e
	}
	reserved.Add(reserved, big.NewInt(value.Units()))
	if holds > 0 || reserved.Cmp(eligible) > 0 {
		return Refund{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	digest, e := recordHash([]any{s.store.instance, s.merchant, id})
	if e != nil {
		return Refund{}, e
	}
	operation := "merchant-refund-" + digest
	if _, e = tx.Exec("INSERT INTO m_refunds VALUES (?,?,?,?,?,'RESERVED',?)", s.store.instance, s.merchant, id, invoice, encoded, operation); e != nil {
		return Refund{}, e
	}
	budget["reserved"] = reserved.String()
	name, e := s.name("budget", invoice)
	if e != nil {
		return Refund{}, e
	}
	if e = s.store.saveCheckpoint(tx, s.merchant, name, revision, budget); e != nil {
		return Refund{}, e
	}
	result, found, e := s.row(tx, id)
	if e != nil {
		return Refund{}, e
	}
	if !found {
		return Refund{}, invalid()
	}
	return result, nil
}
func (s *RefundService) Authorize(ctx context.Context, o RefundAuthorization) (Refund, error) {
	if e := s.validRefund(); e != nil {
		return Refund{}, e
	}
	if !o.Authorize {
		return Refund{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(o.RefundID) != nil {
		return Refund{}, invalid()
	}
	if !s.gate.TryLock() {
		return Refund{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer s.gate.Unlock()
	terms, e := s.terms(o.InvoiceID, o.Destination, o.Amount, o.FeeLimits)
	if e != nil {
		return Refund{}, e
	}
	digest, e := recordHash(o.ApprovalEvidence)
	if e != nil {
		return Refund{}, e
	}
	terms["approval_digest"] = digest
	encoded, e := canonical(terms)
	if e != nil {
		return Refund{}, e
	}
	var original Refund
	var found bool
	e = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; original, found, e = s.row(tx, o.RefundID); return e })
	if e != nil {
		return Refund{}, e
	}
	if found {
		if original.terms != encoded {
			return Refund{}, financial(sdk.DUPLICATE_OPERATION)
		}
		if original.state != "RESERVED" {
			return original, nil
		}
	} else {
		if e = s.authority(ctx, true); e != nil {
			return Refund{}, e
		}
		if e = s.engine.MerchantRequireReady(ctx, merchantaccess.Controller()); e != nil {
			return Refund{}, e
		}
		snapshot, e := s.settlement.monitor.source.Snapshot(ctx)
		if e != nil {
			return Refund{}, e
		}
		e = s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
			var e error
			original, e = s.reserveBudget(tx, o.RefundID, o.InvoiceID, encoded, o.Amount, snapshot)
			return e
		})
		if e != nil {
			return Refund{}, e
		}
	}
	if _, exists, e := s.store.owner.Withdrawal(ctx, s.store.instance, original.operation); e != nil {
		return Refund{}, e
	} else if exists {
		return s.refresh(ctx, o.RefundID)
	}
	if e = s.authority(ctx, true); e != nil {
		return original, e
	}
	_, e = s.engine.Authorize(ctx, exchange.WithdrawalAuthorization{OperationID: original.operation, WalletAlias: s.financeWallet, Destination: o.Destination, Amount: o.Amount, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true})
	if e != nil {
		return original, e
	}
	result, e := s.refreshAfter(ctx, o.RefundID)
	if e != nil {
		return original, completedProjectionError(e)
	}
	return result, nil
}
func (s *RefundService) eventRefund(tx *sqlite.Tx, id, invoice, kind string, payload map[string]any) error {
	current, found, e := s.invoice(tx, invoice)
	if e != nil {
		return e
	}
	if !found || current.revision == math.MaxInt64 {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	data := map[string]any{"refund_id": id}
	for k, v := range payload {
		if k == "refund_id" {
			return invalid()
		}
		data[k] = v
	}
	revision := current.revision + 1
	if e = s.event(tx, kind, invoice, revision, data, time.Now().Unix()); e != nil {
		return e
	}
	_, e = tx.Exec("UPDATE m_invoices SET revision=? WHERE instance=? AND merchant=? AND id=?", revision, s.store.instance, s.merchant, invoice)
	return e
}
func completedProjectionError(cause error) error {
	e, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Outcome: m.Completed, ReconciliationRequired: true, FinanciallySensitive: true, Cause: cause})
	return e
}
func (s *RefundService) refreshAfter(ctx context.Context, id string) (Refund, error) {
	if ctx == nil {
		return Refund{}, invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.refresh(cleanup, id)
}
func (s *RefundService) refresh(ctx context.Context, id string) (out Refund, err error) {
	if e := s.validRefund(); e != nil {
		return out, e
	}
	err = s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		original, found, e := s.row(tx, id)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		engine, found, e := s.store.owner.MerchantWithdrawal(merchantaccess.Controller(), tx, s.store.instance, original.operation)
		if e != nil {
			return e
		}
		if !found {
			out = original
			return nil
		}
		approved, e := engine.Approved()
		if e != nil {
			return e
		}
		terms, e := original.Terms()
		if e != nil {
			return e
		}
		units, e := number(approved["units"])
		if e != nil {
			return e
		}
		maximum, e := number(approved["maximum_network_fee"])
		if e != nil {
			return e
		}
		if approved["wallet_alias"] != s.financeWallet || approved["destination"] != terms["destination"] || approved["script"] != terms["script"] || strconv.FormatInt(units, 10) != terms["amount_base_units"] || strconv.FormatInt(maximum, 10) != terms["maximum_fee_base_units"] || !same(approved["maximum_rate"], terms["maximum_rate"]) {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		name, e := s.name("operation", id)
		if e != nil {
			return e
		}
		revision, projection, e := s.store.checkpoint(tx, s.merchant, name, map[string]any{"state": "RESERVED", "authorized": false, "submitted": false, "txid": nil, "hold": false, "cancelled": false})
		if e != nil {
			return e
		}
		for _, key := range []string{"authorized", "submitted", "hold", "cancelled"} {
			if _, ok := projection[key].(bool); !ok {
				return invalid()
			}
		}
		budgetRevision, budget, e := s.budget(tx, original.invoice)
		if e != nil {
			return e
		}
		wasSubmitted := projection["submitted"] == true
		submitted := wasSubmitted || engine.State() == "SUBMITTED" || engine.State() == "CONFIRMED"
		hold := engine.State() == "RECONCILIATION_REQUIRED" || engine.State() == "SUBMISSION_PREPARED"
		if submitted && !wasSubmitted {
			value, e := totalAdd(budget["submitted"].(string), big.NewInt(units))
			if e != nil {
				return e
			}
			budget["submitted"] = value
		}
		if engine.State() == "CANCELLED" && projection["cancelled"] != true {
			if submitted {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			value, e := totalAdd(budget["reserved"].(string), big.NewInt(-units))
			if e != nil {
				return e
			}
			budget["reserved"] = value
			projection["cancelled"] = true
		}
		holds, e := integer(budget["holds"])
		if e != nil {
			return e
		}
		if hold && projection["hold"] != true {
			if holds == math.MaxInt64 {
				return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			holds++
		} else if !hold && projection["hold"] == true {
			if holds < 1 {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			holds--
		}
		budget["holds"] = holds
		if projection["authorized"] != true {
			if e = s.eventRefund(tx, id, original.invoice, "REFUND_AUTHORIZED", map[string]any{"amount_base_units": strconv.FormatInt(units, 10), "destination": terms["destination"]}); e != nil {
				return e
			}
			projection["authorized"] = true
		}
		if submitted && !wasSubmitted {
			if e = s.eventRefund(tx, id, original.invoice, "REFUND_SUBMITTED", map[string]any{"txid": engine.TxID(), "amount_base_units": strconv.FormatInt(units, 10)}); e != nil {
				return e
			}
		}
		if engine.State() == "CONFIRMED" && projection["state"] != "CONFIRMED" {
			if e = s.eventRefund(tx, id, original.invoice, "REFUND_CONFIRMED", map[string]any{"txid": engine.TxID(), "confirmations_minimum": int64(1), "finality_guaranteed": false}); e != nil {
				return e
			}
		}
		if hold && projection["hold"] != true {
			if e = s.eventRefund(tx, id, original.invoice, "RECONCILIATION_REQUIRED", map[string]any{"operation_id": original.operation, "reason": "REFUND_ENGINE_HOLD"}); e != nil {
				return e
			}
		}
		projection["state"] = engine.State()
		projection["submitted"] = submitted
		projection["hold"] = hold
		var txid any
		if engine.TxID() != "" {
			txid = engine.TxID()
		}
		projection["txid"] = txid
		if e = s.store.saveCheckpoint(tx, s.merchant, name, revision, projection); e != nil {
			return e
		}
		budgetName, e := s.name("budget", original.invoice)
		if e != nil {
			return e
		}
		if e = s.store.saveCheckpoint(tx, s.merchant, budgetName, budgetRevision, budget); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE m_refunds SET state=? WHERE instance=? AND merchant=? AND id=?", engine.State(), s.store.instance, s.merchant, id); e != nil {
			return e
		}
		out, found, e = s.row(tx, id)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		return nil
	})
	return
}
func (s *RefundService) Claim(ctx context.Context, id string) (exchange.OperationClaim, error) {
	original, e := s.Get(ctx, id)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if e = s.authority(ctx, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	balance, e := s.Balance(ctx, original.invoice)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if balance.Available == nil {
		return exchange.OperationClaim{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	claim, e := s.engine.Claim(ctx, original.operation)
	if e != nil {
		return claim, e
	}
	if _, e = s.refreshAfter(ctx, id); e != nil {
		return claim, completedProjectionError(e)
	}
	return claim, nil
}

type refundAction func(context.Context, exchange.OperationClaim) (exchange.WithdrawalObservation, error)

func (s *RefundService) perform(ctx context.Context, id string, claim exchange.OperationClaim, recovery bool, action refundAction) (Refund, error) {
	original, e := s.Get(ctx, id)
	if e != nil {
		return Refund{}, e
	}
	if action == nil || claim.OperationID() != original.operation {
		return Refund{}, financial(sdk.DUPLICATE_OPERATION)
	}
	if e = s.authority(ctx, !recovery); e != nil {
		return original, e
	}
	if !recovery {
		balance, e := s.Balance(ctx, original.invoice)
		if e != nil {
			return original, e
		}
		if balance.Available == nil {
			return original, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	_, executionError := action(ctx, claim)
	result, refreshError := s.refreshAfter(ctx, id)
	if executionError != nil {
		return result, errors.Join(executionError, refreshError)
	}
	if refreshError != nil {
		return original, completedProjectionError(refreshError)
	}
	return result, nil
}
func (s *RefundService) Reserve(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if s == nil || s.engine == nil {
		return Refund{}, invalid()
	}
	return s.perform(ctx, id, claim, false, s.engine.Reserve)
}
func (s *RefundService) Construct(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if s == nil || s.engine == nil {
		return Refund{}, invalid()
	}
	return s.perform(ctx, id, claim, false, s.engine.Construct)
}
func (s *RefundService) Fund(ctx context.Context, id string, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (Refund, error) {
	return s.perform(ctx, id, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return s.engine.Fund(ctx, c, rate, authorize)
	})
}
func (s *RefundService) Sign(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	return s.perform(ctx, id, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return s.engine.Sign(ctx, c, authorize)
	})
}
func (s *RefundService) Validate(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if s == nil || s.engine == nil {
		return Refund{}, invalid()
	}
	return s.perform(ctx, id, claim, false, s.engine.Validate)
}
func (s *RefundService) Broadcast(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	return s.perform(ctx, id, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return s.engine.Broadcast(ctx, c, authorize)
	})
}
func (s *RefundService) Reconcile(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if s == nil || s.engine == nil {
		return Refund{}, invalid()
	}
	return s.perform(ctx, id, claim, true, s.engine.Reconcile)
}
func (s *RefundService) Cancel(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	return s.perform(ctx, id, claim, true, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return s.engine.Cancel(ctx, c, authorize)
	})
}
func (s *RefundService) RecoverSubmission(ctx context.Context, id string, authorize bool) (exchange.OperationClaim, error) {
	original, e := s.Get(ctx, id)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if e = s.authority(ctx, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	claim, e := s.engine.RecoverSubmission(ctx, original.operation, authorize)
	if e != nil {
		return claim, e
	}
	if _, e = s.refreshAfter(ctx, id); e != nil {
		return claim, completedProjectionError(e)
	}
	return claim, nil
}
func (s *RefundService) Totals(ctx context.Context, invoice string) (PaymentTotals, error) {
	if e := s.validRefund(); e != nil {
		return PaymentTotals{}, e
	}
	value, e := s.settlement.Totals(ctx, invoice)
	if e != nil {
		return PaymentTotals{}, e
	}
	balance, e := s.Balance(ctx, invoice)
	if e != nil {
		return PaymentTotals{}, e
	}
	copy := balance.Submitted
	value.Refunded = &copy
	return value, nil
}
func (RefundService) String() string      { return "MerchantRefundService([OWNER PROCESS ONLY])" }
func (s *RefundService) GoString() string { return s.String() }
