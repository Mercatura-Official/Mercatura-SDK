// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
)

// MerchantDatabase exposes only borrowed public storage to sealed SDK merchant
// controllers. It never exports the custody owner or a key handle.
func (a *AddressManager) MerchantDatabase(p merchantaccess.Permit) (*Database, error) {
	if !p.Valid() || a == nil || a.database == nil || a.database.Closed() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return a.database, nil
}
func (a *GroupAddressManager) MerchantDatabase(p merchantaccess.Permit) (*Database, error) {
	if !p.Valid() || a == nil || a.groups == nil || a.groups.database == nil || a.groups.database.Closed() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return a.groups.database, nil
}
func (a *GroupAddressManager) MerchantGroup(ctx context.Context, p merchantaccess.Permit, g WalletGroup) (WalletGroup, error) {
	if !p.Valid() || a == nil || a.groups == nil {
		return WalletGroup{}, walletError(sdk.INVALID_PARAMETER)
	}
	return a.groups.Inspect(ctx, g)
}

// MerchantBackend shares the existing transaction lifetime and read/write
// controls; no independent connection, schema or native custody is created.
func (d *Database) MerchantBackend(p merchantaccess.Permit) (*merchantaccess.Backend, error) {
	if !p.Valid() || d == nil || d.Closed() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return &merchantaccess.Backend{Atomic: d.atomic}, nil
}
func (d *Database) MerchantIssuanceReady(ctx context.Context, p merchantaccess.Permit) error {
	if !p.Valid() || d == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, false, func(tx *sqlite.Tx) error { return requireIssuance(tx) })
}

// MerchantSource provides only public storage, read-only provider and audit
// state. A Synchronizer retains no private wallet or native signing authority.
func (s *Synchronizer) MerchantSource(p merchantaccess.Permit) (*Database, BlockchainProvider, *StateStore, error) {
	if !p.Valid() || s == nil || s.database == nil || s.provider == nil || s.store == nil {
		return nil, nil, nil, walletError(sdk.INVALID_PARAMETER)
	}
	return s.database, s.provider, s.store, nil
}

// MerchantPublicPlanner reconstructs a public-only planner and selector graph.
// Neither the original GroupManager nor its encrypted wallet/Core owner is
// retained. Native public-key verification borrows only the explicit library.
func (p *GroupConsolidationPlanner) MerchantPublicPlanner(permit merchantaccess.Permit) (*GroupConsolidationPlanner, *Database, map[string]any, error) {
	if !permit.Valid() || p == nil || p.groups == nil || p.selector == nil || p.groups.database == nil {
		return nil, nil, nil, walletError(sdk.INVALID_PARAMETER)
	}
	groups, e := NewGroupManager(p.groups.database, GroupManagerOptions{Native: p.groups.library, Policy: p.groups.policy})
	if e != nil {
		return nil, nil, nil, e
	}
	selection := p.selector.policy
	selection.SelectedGroups = slices.Clone(selection.SelectedGroups)
	copy, e := NewGroupConsolidationPlanner(groups, p.provider, p.policy, selection, p.selector.resources)
	if e != nil {
		return nil, nil, nil, e
	}
	r := p.selector.resources.Options()
	configuration := map[string]any{"policy": map[string]any{"minimum_inputs": p.policy.MinimumInputs, "minimum_input_total": p.policy.MinimumInputTotal.Units(), "minimum_output": p.policy.MinimumOutput.Units(), "allow_external_destinations": p.policy.AllowExternalDestinations}, "selection": map[string]any{"strategy": selection.Strategy, "maximum_candidates": selection.MaximumCandidates, "maximum_inputs": selection.MaximumInputs, "page_size": selection.PageSize, "minimum_confirmations": selection.MinimumConfirmations, "maximum_strategy_trials": selection.MaximumStrategyTrials, "selected_groups": slices.Clone(selection.SelectedGroups)}, "resources": map[string]any{"maximum_bytes": r.MaximumBytes, "maximum_weight": r.MaximumWeight, "maximum_verification_cost": r.MaximumVerificationCost, "maximum_inputs": r.MaximumInputs, "maximum_outputs": r.MaximumOutputs}}
	return copy, p.groups.database, configuration, nil
}
