// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// GroupConsolidationPolicy never authorizes spending. Zero selects two inputs,
// one base unit minimum total/output and permanently owned destinations only.
type GroupConsolidationPolicy struct {
	MinimumInputs                    int
	MinimumInputTotal, MinimumOutput amounts.Amount
	AllowExternalDestinations        bool
}
type GroupConsolidationPreview struct {
	Funding          GroupFundingPreview
	Comparison       GroupCostComparison
	OwnedDestination bool
}

func (p GroupConsolidationPreview) FinancialAuthorization() bool { return false }
func (p GroupConsolidationPreview) ReservationCreated() bool     { return false }

type GroupConsolidationPlanner struct {
	groups   *GroupManager
	provider BlockchainProvider
	selector *GroupCoinSelector
	policy   GroupConsolidationPolicy
}

func NewGroupConsolidationPlanner(groups *GroupManager, provider BlockchainProvider, policy GroupConsolidationPolicy, selection GroupSelectionPolicy, resources transactions.TransactionResources) (*GroupConsolidationPlanner, error) {
	if policy.MinimumInputs == 0 {
		policy.MinimumInputs = 2
	}
	if policy.MinimumInputTotal.Units() == 0 {
		policy.MinimumInputTotal, _ = amounts.New(1)
	}
	if policy.MinimumOutput.Units() == 0 {
		policy.MinimumOutput, _ = amounts.New(1)
	}
	if selection.Strategy == "" {
		selection.Strategy = "consolidation"
	}
	if policy.MinimumInputs < 2 || policy.MinimumInputs > 1000 || policy.MinimumOutput.Units() < 1 || selection.Strategy != "consolidation" && selection.Strategy != "manual" {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	s, e := NewGroupCoinSelector(groups, provider, selection, resources)
	if e != nil {
		return nil, e
	}
	if s.policy.MaximumInputs < policy.MinimumInputs {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return &GroupConsolidationPlanner{groups, provider, s, policy}, nil
}

// Preview quotes one exact output from a bounded candidate sample. It creates
// no reservation, signature, broadcast, worker or automatic sweeping authority.
// Manual inputs retain their exact order or fail; external destinations require
// explicit configured policy and still need separate signer approval.
func (p *GroupConsolidationPlanner) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, explicitInputs []id.Outpoint) (GroupConsolidationPreview, error) {
	var zero GroupConsolidationPreview
	if p == nil || p.groups == nil || !destination.Valid() || !destination.Network().Equal(p.groups.database.state.identity.Network()) || !rate.Valid() || !limits.Valid() {
		return zero, walletError(sdk.INVALID_PARAMETER)
	}
	comparison, e := rate.Compare(limits.MaximumRate())
	if e != nil || comparison > 0 {
		return zero, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	owned := false
	e = p.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT sequence FROM wallet_addresses WHERE script=?", destination.ScriptPubKey())
		if e != nil {
			return e
		}
		owned = r != nil
		if owned && destination.Kind() == addresses.MercaWeave {
			sequence, e := rowNumber(r, 0)
			if e != nil {
				return e
			}
			r, e = dbOne(tx, "SELECT 1 FROM wallet_group_issuance WHERE address_sequence=?", sequence)
			if e != nil {
				return e
			}
			owned = r != nil
		}
		return nil
	})
	if e != nil {
		return zero, e
	}
	if !owned && !p.policy.AllowExternalDestinations {
		return zero, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	one, _ := amounts.New(1)
	script := destination.ScriptPubKey()
	base := int64(4 + 1 + 1 + 8 + len(wire.Compact(uint64(len(script)))) + len(script) + 4)
	selection, e := p.selector.Plan(ctx, SelectionRequest{Target: one, FeeRate: rate, BaseSize: base, MaximumFee: limits.MaximumFee(), ExplicitInputs: explicitInputs})
	if e != nil {
		return zero, e
	}
	if len(selection.outputs) < p.policy.MinimumInputs || selection.total.Units() < p.policy.MinimumInputTotal.Units() {
		return zero, walletError(sdk.INSUFFICIENT_FUNDS)
	}
	payout, e := selection.total.Subtract(selection.fee)
	if e != nil || payout.Units() < p.policy.MinimumOutput.Units() {
		return zero, walletError(sdk.INSUFFICIENT_FUNDS)
	}
	selection.target = payout
	spent := make([]wire.SpentOutput, len(selection.outputs))
	for i, row := range selection.outputs {
		old := row.Observation
		previous, e := p.provider.PreviousOutput(ctx, old.point, old.block)
		if e != nil {
			return zero, e
		}
		if previous.Availability != Present || !previous.Transaction.Valid() || previous.Transaction.ID() != old.point.Transaction || uint64(old.point.Index) >= uint64(len(previous.Transaction.Outputs())) || previous.Output.Amount() != old.amount || !previous.Output.Equal(previous.Transaction.Outputs()[old.point.Index]) {
			return zero, walletError(sdk.MISSING_PREVOUT)
		}
		address, found, e := p.groups.database.AddressLookup(ctx, previous.Output.Script())
		if e != nil {
			return zero, e
		}
		if !found || address.Sequence != old.address || !bytes.Equal(address.Script, previous.Output.Script()) {
			return zero, walletError(sdk.MISSING_PREVOUT)
		}
		spent[i], e = wire.NewSpentOutput(old.point, old.amount, previous.Output.Script(), &selection.hash)
		if e != nil {
			return zero, e
		}
	}
	status, e := p.selector.source.synchronizer.status(ctx)
	if e != nil {
		return zero, e
	}
	if !status.Synchronized || status.Height != selection.height || status.BlockHash != selection.hash {
		return zero, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	recipient, e := wire.NewRecipient(destination, payout)
	if e != nil {
		return zero, e
	}
	funding, e := FundGrouped(ctx, p.groups.library, p.groups.database.state.identity.Network(), selection, []wire.Recipient{recipient}, spent, FundingOptions{ChangeAddress: destination, Limits: limits, Resources: p.selector.resources})
	if e != nil {
		return zero, e
	}
	metrics, e := selection.Metrics()
	if e != nil {
		return zero, e
	}
	if funding.change != nil || funding.encodedFee != selection.fee || funding.prepared.EstimatedSignedMetrics() != metrics {
		return zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	quote, e := CompareGroupCosts(funding.prepared, rate, nil, p.selector.resources)
	if e != nil {
		return zero, e
	}
	if e = p.selector.source.synchronizer.anchored(ctx, status); e != nil {
		return zero, e
	}
	return GroupConsolidationPreview{funding, quote, owned}, nil
}
