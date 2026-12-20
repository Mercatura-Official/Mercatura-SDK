// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"math/big"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// SelectionPolicy bounds each search, not lifetime output history. Strategies are
// largest_first (default) and oldest_first. Zero budgets select 4096/128/128.
type SelectionPolicy struct {
	Strategy                                   string
	MaximumCandidates, MaximumInputs, PageSize int
}

func (p SelectionPolicy) normalized() (SelectionPolicy, error) {
	if p.Strategy == "" {
		p.Strategy = "largest_first"
	}
	if p.MaximumCandidates == 0 {
		p.MaximumCandidates = 4096
	}
	if p.MaximumInputs == 0 {
		p.MaximumInputs = 128
	}
	if p.PageSize == 0 {
		p.PageSize = 128
	}
	if p.Strategy != "largest_first" && p.Strategy != "oldest_first" || p.MaximumCandidates < 1 || p.MaximumCandidates > 65536 || p.MaximumInputs < 1 || p.MaximumInputs > 16384 || p.PageSize < 1 || p.PageSize > 4096 {
		return p, walletError(sdk.INVALID_PARAMETER)
	}
	return p, nil
}

// SelectionPlan is an immutable estimate. It grants no signing or broadcast
// authority. Its private provenance is rechecked during explicit reservation.
type SelectionPlan struct {
	walletID, genesis              string
	outputs                        []StoredOutput
	target, fee, maximumFee, total amounts.Amount
	size, base, height, revision   int64
	rate                           amounts.FeeRate
	hash                           id.BlockHash
	strategy                       string
}

func (p SelectionPlan) Outputs() []StoredOutput      { return append([]StoredOutput(nil), p.outputs...) }
func (p SelectionPlan) Target() amounts.Amount       { return p.target }
func (p SelectionPlan) Total() amounts.Amount        { return p.total }
func (p SelectionPlan) EstimatedFee() amounts.Amount { return p.fee }
func (p SelectionPlan) EstimatedSignedSize() int64   { return p.size }
func (p SelectionPlan) Approval() map[string]any {
	inputs := make([]any, len(p.outputs))
	for i, row := range p.outputs {
		v := row.Observation
		inputs[i] = map[string]any{"txid": v.point.Transaction.String(), "vout": v.point.Index, "units": v.amount.Units(), "version": row.Version}
	}
	return map[string]any{"wallet_id": p.walletID, "genesis_hash": p.genesis, "target": p.target.Units(), "estimated_fee": p.fee.Units(), "estimated_signed_size": p.size, "base_size": p.base, "rate": []any{p.rate.Numerator(), p.rate.Denominator()}, "maximum_fee": p.maximumFee.Units(), "height": p.height, "block_hash": p.hash.String(), "revision": p.revision, "strategy": p.strategy, "inputs": inputs}
}

// SelectionRequest requires explicit exact fee policy. BaseSize is the planned
// unsigned overhead excluding input bytes, usually including a change output.
// ExplicitInputs nil selects automatically; a nonnil empty list is invalid.
type SelectionRequest struct {
	Target         amounts.Amount
	FeeRate        amounts.FeeRate
	BaseSize       int64
	MaximumFee     amounts.Amount
	ExplicitInputs []id.Outpoint
}

// CoinSelector borrows a wallet database and public blockchain provider. Plans
// are read-only; Reserve requires an unlocked independent wallet and explicit
// authorization. The selector starts no workers and has an invalid zero value.
type CoinSelector struct {
	database     *Database
	provider     BlockchainProvider
	store        *StateStore
	synchronizer *Synchronizer
	policy       SelectionPolicy
}

func NewCoinSelector(database *Database, provider BlockchainProvider, policy SelectionPolicy) (*CoinSelector, error) {
	p, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	sync, e := NewSynchronizer(database, provider, SyncPolicy{})
	if e != nil {
		return nil, e
	}
	if p.MaximumInputs > database.Policy().MutationBatch() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return &CoinSelector{database, provider, sync.store, sync, p}, nil
}
func standardSelectionEstimate(base int64, count int, rate amounts.FeeRate) (int64, amounts.Amount, error) {
	witness, e := amounts.AuthorizationWitnessSize(int64(count), 0, 0)
	if e != nil {
		return 0, amounts.Amount{}, e
	}
	size := base + 41*int64(count) + witness + int64(len(wire.Compact(uint64(count)))) - 1
	if count > 0 {
		size += 2
	}
	fee, e := rate.Fee(size)
	return size, fee, e
}
func (s *CoinSelector) candidatePage(tx *sqlite.Tx, cursor *[2]int64, limit int) ([]StoredOutput, error) {
	var rows [][]any
	if s.policy.Strategy == "largest_first" {
		prefix := "SELECT " + outputColumns + " FROM wallet_outputs INDEXED BY selection_largest WHERE state='CONFIRMED'"
		order := " ORDER BY amount DESC,sequence LIMIT ?"
		if cursor == nil {
			p, e := tx.Query(prefix+order, limit, limit)
			if e != nil {
				return nil, e
			}
			rows = p.Rows
		} else {
			p, e := tx.Query(prefix+" AND amount=? AND sequence>?"+order, limit, cursor[0], cursor[1], limit)
			if e != nil {
				return nil, e
			}
			rows = p.Rows
			if len(rows) < limit {
				p, e = tx.Query(prefix+" AND amount<?"+order, limit-len(rows), cursor[0], limit-len(rows))
				if e != nil {
					return nil, e
				}
				rows = append(rows, p.Rows...)
			}
		}
	} else {
		query := "SELECT " + outputColumns + " FROM wallet_outputs INDEXED BY selection_oldest WHERE state='CONFIRMED'"
		args := []any{}
		if cursor != nil {
			query += " AND (height,sequence)>(?,?)"
			args = append(args, cursor[0], cursor[1])
		}
		query += " ORDER BY height,sequence LIMIT ?"
		args = append(args, limit)
		p, e := tx.Query(query, limit, args...)
		if e != nil {
			return nil, e
		}
		rows = p.Rows
	}
	result := make([]StoredOutput, 0, len(rows))
	for _, row := range rows {
		v, e := storedOutput(row)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, nil
}
func (s *CoinSelector) Plan(ctx context.Context, request SelectionRequest) (SelectionPlan, error) {
	var result SelectionPlan
	if s == nil || s.database == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	if request.Target.Units() <= 0 || !request.FeeRate.Valid() || request.BaseSize < 10 || request.BaseSize > 400000 {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	explicit := append([]id.Outpoint(nil), request.ExplicitInputs...)
	if request.ExplicitInputs != nil && (len(explicit) < 1 || len(explicit) > s.policy.MaximumInputs) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	seen := map[id.Outpoint]bool{}
	for _, point := range explicit {
		if seen[point] {
			return result, walletError(sdk.DUPLICATE_INPUT)
		}
		seen[point] = true
	}
	balance, e := s.synchronizer.Balances(ctx)
	if e != nil {
		return result, e
	}
	if !balance.CompleteAtAnchor {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		sync, e := dbOne(tx, "SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(sync) != 4 || sync[0] != "READY" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		height, e := rowNumber(sync, 1)
		if e != nil {
			return e
		}
		revision, e := rowNumber(sync, 3)
		if e != nil {
			return e
		}
		text, ok := sync[2].(string)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		hash, e := id.ParseBlockHash(text)
		if e != nil {
			return e
		}
		chosen := make([]StoredOutput, 0, s.policy.MaximumInputs)
		var total amounts.Amount
		examined := 0
		more := false
		var cursor *[2]int64
		for examined < s.policy.MaximumCandidates {
			var page []StoredOutput
			if explicit != nil {
				if examined > 0 {
					break
				}
				for _, point := range explicit {
					row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", point.Transaction.String(), point.Index)
					if e != nil {
						return e
					}
					if row == nil {
						return walletError(sdk.MISSING_PREVOUT)
					}
					v, e := storedOutput(row)
					if e != nil {
						return e
					}
					page = append(page, v)
				}
			} else {
				limit := s.policy.PageSize
				if remaining := s.policy.MaximumCandidates - examined; limit > remaining {
					limit = remaining
				}
				page, e = s.candidatePage(tx, cursor, limit)
				if e != nil {
					return e
				}
				more = len(page) == limit
			}
			if len(page) == 0 {
				break
			}
			for _, row := range page {
				examined++
				old := row.Observation
				if explicit == nil {
					coordinate := old.amount.Units()
					if s.policy.Strategy == "oldest_first" {
						if old.height == nil {
							return walletError(sdk.INVALID_RECOVERY_RECORD)
						}
						coordinate = *old.height
					}
					next := [2]int64{coordinate, row.Sequence}
					cursor = &next
				}
				eligible := old.state == OutputConfirmed && old.height != nil && *old.height <= height && (!old.coinbase || height-*old.height+1 >= 101)
				reservation, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1) OR EXISTS(SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1)", row.Sequence, old.point.Transaction.String(), old.point.Index)
				if e != nil {
					return e
				}
				script, e := dbOne(tx, "SELECT CASE WHEN typeof(script)='blob' AND length(script)=34 THEN script ELSE NULL END FROM wallet_addresses WHERE sequence=?", old.address)
				if e != nil {
					return e
				}
				var raw []byte
				if len(script) == 1 {
					raw, _ = script[0].([]byte)
				}
				eligible = eligible && reservation == nil && len(raw) == 34 && raw[0] == 0x52 && raw[1] == 32
				if !eligible {
					if explicit != nil {
						return walletError(sdk.ACCOUNTING_INCOMPLETE)
					}
					continue
				}
				// Compare the exact marginal fraction; per-input upward rounding would
				// incorrectly discard economically useful inputs in a combined transaction.
				left := new(big.Int).Mul(big.NewInt(old.amount.Units()), big.NewInt(request.FeeRate.Denominator()))
				right := new(big.Int).Mul(big.NewInt(41+5268), big.NewInt(request.FeeRate.Numerator()))
				if left.Cmp(right) <= 0 {
					if explicit != nil {
						return walletError(sdk.INSUFFICIENT_FUNDS)
					}
					continue
				}
				chosen = append(chosen, row)
				total, e = total.Add(old.amount)
				if e != nil {
					return walletError(sdk.INVALID_TRANSACTION_BALANCE)
				}
				size, fee, e := standardSelectionEstimate(request.BaseSize, len(chosen), request.FeeRate)
				if e != nil {
					return e
				}
				if size > int64(s.database.Policy().MaximumTransactionBytes()) {
					return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
				if fee.Units() > request.MaximumFee.Units() {
					return walletError(sdk.FEE_LIMIT_EXCEEDED)
				}
				required, e := request.Target.Add(fee)
				if e != nil {
					return walletError(sdk.INVALID_TRANSACTION_BALANCE)
				}
				if total.Units() >= required.Units() && (explicit == nil || len(chosen) == len(explicit)) {
					identity := s.database.state.identity
					result = SelectionPlan{identity.WalletID(), identity.Network().GenesisHash(), append([]StoredOutput(nil), chosen...), request.Target, fee, request.MaximumFee, total, size, request.BaseSize, height, revision, request.FeeRate, hash, s.policy.Strategy}
					return nil
				}
				if len(chosen) >= s.policy.MaximumInputs {
					return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
			}
			if explicit != nil || !more {
				break
			}
		}
		if explicit == nil && more && examined >= s.policy.MaximumCandidates {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		return walletError(sdk.INSUFFICIENT_FUNDS)
	})
	return result, e
}

// InputReservation is a durable one-time claim; it does not authorize signing.
// Claim tokens are explicit access values and are never recovered from expiry.
type InputReservation struct {
	Operation, Claim string
	OperationVersion int64
	InputSequences   []int64
	State            string
}

func (s *CoinSelector) Reserve(ctx context.Context, operation string, plan SelectionPlan, wallet *Encrypted, intent map[string]any, authorize bool) (InputReservation, error) {
	var result InputReservation
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.database == nil || wallet == nil || wallet.state == nil || wallet.state.database.state != s.database.state || !operationPattern.MatchString(operation) || intent == nil || plan.walletID != s.database.state.identity.WalletID() || plan.genesis != s.database.state.identity.Network().GenesisHash() || len(plan.outputs) < 1 || len(plan.outputs) > s.policy.MaximumInputs {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	size, fee, e := standardSelectionEstimate(plan.base, len(plan.outputs), plan.rate)
	if e != nil {
		return result, e
	}
	required, e := plan.target.Add(fee)
	if e != nil || size != plan.size || fee != plan.fee || fee.Units() > plan.maximumFee.Units() || plan.total.Units() < required.Units() {
		return result, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return s.reservePlan(ctx, operation, plan, wallet, intent, plan.Approval(), nil)
}

// reservePlan is shared only by independently validated typed selectors. The
// caller has already checked exact scheme-specific fees, metadata and limits.
func (s *CoinSelector) reservePlan(ctx context.Context, operation string, plan SelectionPlan, wallet *Encrypted, intent, approval map[string]any, preflight func(context.Context, custodyUse) error) (InputReservation, error) {
	var result InputReservation
	e := wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		if preflight != nil {
			if e := preflight(ctx, use); e != nil {
				return e
			}
		}
		status, e := s.synchronizer.status(ctx)
		if e != nil {
			return e
		}
		if !status.Synchronized || status.Height != plan.height || status.BlockHash != plan.hash {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		for _, row := range plan.outputs {
			old := row.Observation
			var script []byte
			e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				if e := syncRevision(tx, plan.revision); e != nil {
					return e
				}
				r, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", old.address)
				if e != nil {
					return e
				}
				if len(r) != 1 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				var ok bool
				script, ok = r[0].([]byte)
				if !ok {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				return nil
			})
			if e != nil {
				return e
			}
			observed, e := s.provider.Unspent(ctx, old.point)
			if e != nil {
				return e
			}
			minimum := int64(1)
			if old.coinbase {
				minimum = 101
			}
			if observed.State != blockchain.Unspent || observed.BestBlockHash != plan.hash || observed.Amount == nil || *observed.Amount != old.amount || observed.Coinbase == nil || *observed.Coinbase != old.coinbase || observed.Script == nil || !bytes.Equal(observed.Script.Raw(), script) || observed.Confirmations == nil || *observed.Confirmations < minimum || old.height == nil || plan.height-*observed.Confirmations+1 != *old.height {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		if e = s.synchronizer.anchored(ctx, status); e != nil {
			return e
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		op, e := s.store.RecordOperation(ctx, operation, "PAYMENT", map[string]any{"intent": intent, "selection": approval})
		if e != nil {
			return e
		}
		claim, e := s.store.claimOnce(ctx, operation, op.Version)
		if e != nil {
			return e
		}
		if e = s.store.reserveInputs(ctx, operation, plan.outputs, use.generation, claim, &plan.revision); e != nil {
			return e
		}
		result, e = s.Reservation(ctx, operation, claim)
		return e
	})
	return result, e
}
func (s *CoinSelector) Reservation(ctx context.Context, operation, claim string) (InputReservation, error) {
	var result InputReservation
	if s == nil || s.database == nil || !operationPattern.MatchString(operation) || !uuidPattern.MatchString(claim) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.store.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim != claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		page, e := tx.Query("SELECT output_sequence FROM wallet_reservations WHERE operation_sequence=? AND active=1 ORDER BY sequence LIMIT ?", s.policy.MaximumInputs, op.Sequence, s.policy.MaximumInputs+1)
		if e != nil {
			return e
		}
		if page.More {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		sequences := make([]int64, 0, len(page.Rows))
		for _, row := range page.Rows {
			n, e := rowNumber(row, 0)
			if e != nil {
				return e
			}
			sequences = append(sequences, n)
		}
		result = InputReservation{operation, claim, op.Version, sequences, op.State}
		return nil
	})
	return result, e
}
func (s *CoinSelector) CancelUnsigned(ctx context.Context, reservation InputReservation, authorize bool) error {
	if !authorize {
		return walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.store == nil {
		return walletError(sdk.INVALID_CONFIGURATION)
	}
	return s.store.cancelUnsigned(ctx, reservation.Operation, reservation.Claim)
}
