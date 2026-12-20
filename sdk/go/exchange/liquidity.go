// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

type LiquidityPolicy struct{ Minimum, Target, Maximum amounts.Amount }

func (p LiquidityPolicy) valid() error {
	if p.Minimum.Compare(p.Target) > 0 || p.Target.Compare(p.Maximum) > 0 {
		return invalid()
	}
	return nil
}

type LiquidityObservation struct {
	WalletAlias, Status string
	Available           *amounts.Amount
	Target              amounts.Amount
	Complete            bool
}

func (LiquidityObservation) AutomaticExecutionAuthorized() bool { return false }
func (o LiquidityObservation) String() string {
	return "ExchangeLiquidityObservation([CONTENTS REDACTED])"
}
func (o LiquidityObservation) GoString() string { return o.String() }

// LiquidityMonitor is read-only. Alerts never authorize replenishment or transfer.
type LiquidityMonitor struct {
	registry *WalletRegistry
	alias    string
	policy   LiquidityPolicy
}

func NewLiquidityMonitor(ctx context.Context, registry *WalletRegistry, alias string, policy LiquidityPolicy) (*LiquidityMonitor, error) {
	ctx, release, e := registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if e = policy.valid(); e != nil {
		return nil, e
	}
	if _, e = registry.Select(ctx, "hot", alias); e != nil {
		return nil, e
	}
	return &LiquidityMonitor{registry, alias, policy}, nil
}
func (l *LiquidityMonitor) Observe(ctx context.Context) (LiquidityObservation, error) {
	if l == nil || l.registry == nil {
		return LiquidityObservation{}, invalid()
	}
	ctx, release, e := l.registry.lease(ctx)
	if e != nil {
		return LiquidityObservation{}, e
	}
	defer release()
	_, _, client, close, e := l.registry.binding(ctx, l.alias)
	if e != nil {
		return LiquidityObservation{}, e
	}
	defer close()
	health, e := l.registry.Health(ctx, l.alias, HealthOptions{})
	if e != nil {
		return LiquidityObservation{}, e
	}
	if !health.MonitoringReady || !health.WithdrawalReady {
		return LiquidityObservation{WalletAlias: l.alias, Status: "READINESS_REQUIRED", Target: l.policy.Target}, nil
	}
	tip, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return LiquidityObservation{}, e
	}
	utxo, e := blockchain.NewUTXO(client)
	if e != nil {
		return LiquidityObservation{}, e
	}
	minimum := int64(1)
	page, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, MaximumOutputs: 1000, EligibleOnly: true})
	if e != nil {
		return LiquidityObservation{}, e
	}
	candidates := make([]InputCandidate, 0, len(page.Outputs))
	for _, output := range page.Outputs {
		candidates = append(candidates, InputCandidate{TxID: output.Outpoint.Transaction.String(), Vout: output.Outpoint.Index, Amount: output.Amount, Script: hex.EncodeToString(output.Script.Raw())})
	}
	candidates, e = l.registry.exchange.state.store.UnreservedCandidates(ctx, l.registry.exchange.Identity().Network().GenesisHash(), candidates)
	if e != nil {
		return LiquidityObservation{}, e
	}
	available := amounts.Amount{}
	for _, candidate := range candidates {
		available, e = available.Add(candidate.Amount)
		if e != nil {
			return LiquidityObservation{}, e
		}
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return LiquidityObservation{}, e
	}
	if current != tip {
		return LiquidityObservation{}, financial(sdk.REORGANIZATION_DETECTED)
	}
	status := "WITHIN_TARGET_RANGE"
	switch {
	case available.Compare(l.policy.Maximum) > 0:
		status = "EXCESS_BALANCE"
	case !page.Complete:
		status = "CANDIDATE_LOWER_BOUND"
	case available.Compare(l.policy.Minimum) < 0:
		status = "REPLENISHMENT_REQUIRED"
	}
	return LiquidityObservation{WalletAlias: l.alias, Status: status, Available: &available, Target: l.policy.Target, Complete: page.Complete}, nil
}
