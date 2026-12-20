// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"sync"
	"time"
)

// financialEngine keeps dynamic dispatch to the actual qualified specialized
// controller: batch reservations, consolidation receipts and cold handoff gates
// must never be replaced by calls on their embedded base withdrawal controller.
type financialEngine interface {
	MerchantFinance(context.Context, merchantaccess.Permit) (exchange.MerchantFinanceBinding, error)
	Claim(context.Context, string) (exchange.OperationClaim, error)
	Reserve(context.Context, exchange.OperationClaim) (exchange.WithdrawalObservation, error)
	Construct(context.Context, exchange.OperationClaim) (exchange.WithdrawalObservation, error)
	Fund(context.Context, exchange.OperationClaim, amounts.FeeRate, bool) (exchange.WithdrawalObservation, error)
	Sign(context.Context, exchange.OperationClaim, bool) (exchange.WithdrawalObservation, error)
	Validate(context.Context, exchange.OperationClaim) (exchange.WithdrawalObservation, error)
	Broadcast(context.Context, exchange.OperationClaim, bool) (exchange.WithdrawalObservation, error)
	Reconcile(context.Context, exchange.OperationClaim) (exchange.WithdrawalObservation, error)
	Cancel(context.Context, exchange.OperationClaim, bool) (exchange.WithdrawalObservation, error)
	RecoverSubmission(context.Context, string, bool) (exchange.OperationClaim, error)
}
type finance struct {
	store                                    *Store
	merchant, wallet, purpose, configuration string
	engine                                   financialEngine
	rolePurpose                              string
	gate                                     *sync.Mutex
	before                                   func(context.Context, FinancialOperation) error
	extraAuthority                           func(context.Context, bool) error
}

func newFinance(ctx context.Context, store *Store, merchant, purpose, configuration, enginePurpose string, engine financialEngine) (*finance, error) {
	if e := store.valid(); e != nil {
		return nil, e
	}
	if identifiers(merchant, purpose, configuration) != nil || engine == nil {
		return nil, invalid()
	}
	info, e := engine.MerchantFinance(ctx, merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	f := &finance{store: store, merchant: merchant, wallet: info.WalletAlias, purpose: purpose, configuration: configuration, engine: engine, rolePurpose: enginePurpose, gate: &sync.Mutex{}}
	if e = f.authority(ctx, false); e != nil {
		return nil, e
	}
	return f, nil
}
func (f *finance) valid() error {
	if f == nil || f.store == nil || f.engine == nil || f.gate == nil || identifiers(f.merchant, f.wallet, f.purpose, f.configuration) != nil {
		return invalid()
	}
	return f.store.valid()
}
func (f *finance) authority(ctx context.Context, active bool) error {
	if e := f.valid(); e != nil {
		return e
	}
	info, e := f.engine.MerchantFinance(ctx, merchantaccess.Controller())
	if e != nil {
		return e
	}
	if info.Store != f.store.owner || info.Identity.InstanceID() != f.store.instance || !info.Identity.Network().Equal(f.store.identity.Network()) || info.WalletAlias != f.wallet || info.Purpose != f.rolePurpose {
		return financial(sdk.NETWORK_MISMATCH)
	}
	e = f.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := f.store.merchant(tx, f.merchant, active); e != nil {
			return e
		}
		binding, e := f.store.binding(tx, f.merchant, f.wallet, false)
		if e != nil {
			return e
		}
		if binding.mode != RPCBacked || !contains(binding.capabilities, "spend") || binding.source != info.SourceIdentity {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
	if e != nil {
		return e
	}
	if f.extraAuthority != nil {
		return f.extraAuthority(ctx, active)
	}
	return nil
}
func (f *finance) name(kind, local string) (string, error) {
	if identifiers(kind, local) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{f.store.instance, f.merchant, local})
	return "merchant-" + f.purpose + "-" + kind + "-" + digest, e
}
func (f *finance) remember(ctx context.Context, name string, value map[string]any, authorize bool) error {
	return f.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		rev, old, e := f.store.checkpoint(tx, f.merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev >= 0 {
			if !same(old, value) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if !authorize {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
		if _, e = f.store.merchant(tx, f.merchant, true); e != nil {
			return e
		}
		return f.store.saveCheckpoint(tx, f.merchant, name, -1, value)
	})
}
func (f *finance) intent(ctx context.Context, local, kind string, terms map[string]any) (string, error) {
	operation, e := f.name("op", local)
	if e != nil {
		return "", e
	}
	name, e := f.name("intent", local)
	if e != nil {
		return "", e
	}
	value := map[string]any{"merchant": f.merchant, "wallet": f.wallet, "purpose": f.purpose, "local_id": local, "operation_id": operation, "kind": kind, "configuration": f.configuration, "terms": terms}
	e = f.remember(ctx, name, value, true)
	return operation, e
}
func (f *finance) authorize(ctx context.Context, authorize bool) (func(), error) {
	if e := f.valid(); e != nil {
		return nil, e
	}
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if !f.gate.TryLock() {
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if e := f.authority(ctx, true); e != nil {
		f.gate.Unlock()
		return nil, e
	}
	return f.gate.Unlock, nil
}

// FinancialOperation is a copied merchant-local projection of original engine
// evidence. It carries neither claim tokens nor a replacement transaction.
type FinancialOperation struct {
	merchant, local, operation, kind, state, terms, txid string
	fee                                                  *amounts.Amount
}

func (o FinancialOperation) MerchantID() string             { return o.merchant }
func (o FinancialOperation) LocalID() string                { return o.local }
func (o FinancialOperation) OperationID() string            { return o.operation }
func (o FinancialOperation) Kind() string                   { return o.kind }
func (o FinancialOperation) State() string                  { return o.state }
func (o FinancialOperation) TransactionID() string          { return o.txid }
func (o FinancialOperation) Terms() (map[string]any, error) { return object(o.terms) }
func (o FinancialOperation) Fee() (amounts.Amount, bool) {
	if o.fee == nil {
		return amounts.Amount{}, false
	}
	return *o.fee, true
}
func (FinancialOperation) String() string     { return "MerchantFinancialOperation([CONTENTS REDACTED])" }
func (o FinancialOperation) GoString() string { return o.String() }
func (f *finance) get(ctx context.Context, local string) (out FinancialOperation, err error) {
	if e := f.valid(); e != nil {
		return out, e
	}
	name, e := f.name("intent", local)
	if e != nil {
		return out, e
	}
	operation, e := f.name("op", local)
	if e != nil {
		return out, e
	}
	err = f.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		rev, v, e := f.store.checkpoint(tx, f.merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev < 0 {
			return invalid()
		}
		if v["merchant"] != f.merchant || v["wallet"] != f.wallet || v["purpose"] != f.purpose || v["local_id"] != local || v["operation_id"] != operation || v["configuration"] != f.configuration {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		kind, ok := v["kind"].(string)
		if !ok || identifiers(kind) != nil {
			return invalid()
		}
		terms, e := mapAt(v, "terms")
		if e != nil {
			return e
		}
		encoded, e := canonical(terms)
		if e != nil {
			return e
		}
		out = FinancialOperation{merchant: f.merchant, local: local, operation: operation, kind: kind, state: "INTENT_PENDING", terms: encoded}
		row, found, e := f.store.owner.MerchantWithdrawal(merchantaccess.Controller(), tx, f.store.instance, operation)
		if e != nil {
			return e
		}
		if found {
			approved, e := row.Approved()
			if e != nil {
				return e
			}
			if approved["wallet_alias"] != f.wallet {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			out.state = row.State()
			out.txid = row.TxID()
			fee, present, e := row.NetworkFee()
			if e != nil {
				return e
			}
			if present {
				out.fee = &fee
			}
		}
		return nil
	})
	return
}

// after preserves a completed original action across a later cancellation or
// reporting failure. A failed projection can never prove financial rollback.
func (f *finance) after(ctx context.Context, local string) (FinancialOperation, error) {
	if ctx == nil {
		return FinancialOperation{}, invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	result, e := f.get(cleanup, local)
	if e != nil {
		return result, completedProjectionError(e)
	}
	return result, nil
}
func (f *finance) rememberAfter(ctx context.Context, name string, value map[string]any) error {
	if ctx == nil {
		return invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if e := f.remember(cleanup, name, value, true); e != nil {
		return completedProjectionError(e)
	}
	return nil
}

// OperationController is an explicitly obtained owner-side handle for one
// immutable merchant intent. Every stage rechecks ownership and its actual
// specialized financial controller. It owns no resources or background worker.
type OperationController struct {
	owner *finance
	local string
}

func (f *finance) pipeline(ctx context.Context, local string) (*OperationController, error) {
	if _, e := f.get(ctx, local); e != nil {
		return nil, e
	}
	return &OperationController{f, local}, nil
}
func (p *OperationController) valid() error {
	if p == nil || p.owner == nil || identifiers(p.local) != nil {
		return invalid()
	}
	return p.owner.valid()
}
func (p *OperationController) Get(ctx context.Context) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.owner.get(ctx, p.local)
}
func (p *OperationController) Claim(ctx context.Context) (exchange.OperationClaim, error) {
	original, e := p.Get(ctx)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if e = p.owner.authority(ctx, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	return p.owner.engine.Claim(ctx, original.operation)
}
func (p *OperationController) perform(ctx context.Context, claim exchange.OperationClaim, recovery bool, action refundAction) (FinancialOperation, error) {
	original, e := p.Get(ctx)
	if e != nil {
		return FinancialOperation{}, e
	}
	if action == nil || claim.OperationID() != original.operation {
		return original, financial(sdk.DUPLICATE_OPERATION)
	}
	if e = p.owner.authority(ctx, !recovery); e != nil {
		return original, e
	}
	if !recovery && p.owner.before != nil {
		if e = p.owner.before(ctx, original); e != nil {
			return original, e
		}
	}
	_, executionError := action(ctx, claim)
	if ctx == nil {
		return original, errors.Join(executionError, invalid())
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	result, projectionError := p.owner.get(cleanup, p.local)
	if executionError != nil {
		return result, errors.Join(executionError, projectionError)
	}
	if projectionError != nil {
		return original, completedProjectionError(projectionError)
	}
	return result, nil
}
func (p *OperationController) Reserve(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.perform(ctx, claim, false, p.owner.engine.Reserve)
}
func (p *OperationController) Construct(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.perform(ctx, claim, false, p.owner.engine.Construct)
}
func (p *OperationController) Fund(ctx context.Context, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (FinancialOperation, error) {
	return p.perform(ctx, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return p.owner.engine.Fund(ctx, c, rate, authorize)
	})
}
func (p *OperationController) Sign(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	return p.perform(ctx, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return p.owner.engine.Sign(ctx, c, authorize)
	})
}
func (p *OperationController) Validate(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.perform(ctx, claim, false, p.owner.engine.Validate)
}
func (p *OperationController) Broadcast(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	return p.perform(ctx, claim, false, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return p.owner.engine.Broadcast(ctx, c, authorize)
	})
}
func (p *OperationController) Reconcile(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.perform(ctx, claim, true, p.owner.engine.Reconcile)
}
func (p *OperationController) Cancel(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	return p.perform(ctx, claim, true, func(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return p.owner.engine.Cancel(ctx, c, authorize)
	})
}
func (p *OperationController) RecoverSubmission(ctx context.Context, authorize bool) (exchange.OperationClaim, error) {
	original, e := p.Get(ctx)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if e = p.owner.authority(ctx, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	return p.owner.engine.RecoverSubmission(ctx, original.operation, authorize)
}
func (OperationController) String() string {
	return "MerchantOperationController([OWNER PROCESS ONLY])"
}
func (p *OperationController) GoString() string { return p.String() }
