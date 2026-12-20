// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"time"
)

// SettlementEngine borrows a monitor and stores its immutable confirmation
// policy. Zero is invalid. Observed eligibility never performs a ledger credit.
type SettlementEngine struct {
	monitor *DepositMonitor
	policy  ConfirmationPolicy
}

func NewSettlementEngine(ctx context.Context, monitor *DepositMonitor, policy ConfirmationPolicy) (*SettlementEngine, error) {
	if monitor == nil {
		return nil, invalid()
	}
	if e := monitor.valid(); e != nil {
		return nil, e
	}
	ctx, release, e := monitor.exchange.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if policy.Confirmations == 0 {
		policy.Confirmations = monitor.exchange.Policy().DepositConfirmations
	}
	policy, e = policy.normalized()
	if e != nil {
		return nil, e
	}
	if e = monitor.store.BindSettlementPolicy(ctx, monitor.instance, monitor.alias, policy); e != nil {
		return nil, e
	}
	return &SettlementEngine{monitor, policy}, nil
}
func (s *SettlementEngine) Advance(ctx context.Context, maximumRows int) (out SettlementWork, err error) {
	if s == nil || s.monitor == nil {
		return out, invalid()
	}
	m := s.monitor
	if e := m.valid(); e != nil {
		return out, e
	}
	ctx, release, err := m.exchange.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if maximumRows < 1 || maximumRows > m.store.Policy().MaximumPageSize() {
		return out, invalid()
	}
	defer func() {
		if err != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			hold := m.store.SuspendSettlements(cleanup, m.instance, m.alias)
			cancel()
			if hold != nil {
				err = errors.Join(err, hold)
			}
		}
	}()
	if err = m.store.BeginSettlementWork(ctx, m.instance, m.alias); err != nil {
		return out, err
	}
	if err = m.store.FlushSettlementNotice(ctx, m.instance, m.alias); err != nil {
		return out, err
	}
	status, err := m.Poll(ctx)
	if err != nil {
		return out, err
	}
	if status.Status != "READY" {
		if err = m.store.SuspendSettlements(ctx, m.instance, m.alias); err != nil {
			return out, err
		}
		out, err = m.store.SettlementWorkState(ctx, m.instance, m.alias)
		out.Complete = false
		out.Processed = 0
		return out, err
	}
	tip, err := callHash(ctx, m.client, "getbestblockhash", nil)
	if err != nil {
		return out, err
	}
	if tip != status.Tip {
		return out, financial(sdk.RECONCILIATION_REQUIRED)
	}
	out, err = m.store.AdvanceSettlementWork(ctx, m.instance, m.alias, status.Tip, maximumRows, s.policy)
	if err != nil {
		return out, err
	}
	tip, err = callHash(ctx, m.client, "getbestblockhash", nil)
	if err != nil {
		return out, err
	}
	if tip != status.Tip {
		return out, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return out, nil
}
func (s *SettlementEngine) Poll(ctx context.Context, maximumRows int) ([]SettlementRecord, error) {
	if s == nil || s.monitor == nil {
		return nil, invalid()
	}
	if _, e := s.Advance(ctx, maximumRows); e != nil {
		return nil, e
	}
	return s.monitor.store.Settlements(ctx, s.monitor.instance, s.monitor.alias)
}
