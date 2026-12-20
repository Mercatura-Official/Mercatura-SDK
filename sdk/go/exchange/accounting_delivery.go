// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

// IdempotentLedgerConsumer is an application-owned integration contract. Persist
// event/operation identity before external effects and reconcile after crashes.
// The SDK never invokes this financial interface or promises distributed exactly
// once effects between an exchange database and an independent trading ledger.
type IdempotentLedgerConsumer interface {
	Accept(context.Context, AccountingEvent) error
}
type ChargeSummary struct{ record string }

func (c ChargeSummary) Record() (map[string]any, error) { return asMap(c.record) }
func (c ChargeSummary) String() string                  { return "ExchangeChargeSummary([CONTENTS REDACTED])" }
func (c ChargeSummary) GoString() string                { return c.String() }
func (a *AccountingService) Fees(ctx context.Context, operation string) (ChargeSummary, error) {
	if e := a.valid(); e != nil {
		return ChargeSummary{}, e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return ChargeSummary{}, e
	}
	defer release()
	if identifiers(operation) != nil {
		return ChargeSummary{}, invalid()
	}
	row, found, e := a.store.Withdrawal(ctx, a.instance, operation)
	if e != nil {
		return ChargeSummary{}, e
	}
	if !found {
		return ChargeSummary{}, invalid()
	}
	approved, e := row.Approved()
	if e != nil {
		return ChargeSummary{}, e
	}
	if _, exists := approved["members"]; exists {
		return ChargeSummary{}, invalid()
	}
	financialRecord, found, e := a.store.FinancialOperation(ctx, a.instance, operation)
	if e != nil {
		return ChargeSummary{}, e
	}
	if !found {
		return ChargeSummary{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	if financialRecord.alias != a.alias || financialRecord.kind != "WITHDRAWAL" {
		return ChargeSummary{}, financial(sdk.NETWORK_MISMATCH)
	}
	estimate := row.fee
	if estimate == nil {
		batch, exists, e := a.store.MemberBatch(ctx, a.instance, operation)
		if e != nil {
			return ChargeSummary{}, e
		}
		if exists {
			parent, found, e := a.store.Withdrawal(ctx, a.instance, batch)
			if e != nil {
				return ChargeSummary{}, e
			}
			if !found {
				return ChargeSummary{}, financial(sdk.RECONCILIATION_REQUIRED)
			}
			if parent.fee != nil {
				p, e := parent.Approved()
				if e != nil {
					return ChargeSummary{}, e
				}
				members, e := approvedMembers(p)
				if e != nil {
					return ChargeSummary{}, e
				}
				weights := make([]FeeMember, 0, len(members))
				for _, m := range members {
					units, e := validatedAmount(m["units"])
					if e != nil {
						return ChargeSummary{}, e
					}
					amount, _ := amounts.New(units)
					weights = append(weights, FeeMember{m["operation_id"].(string), amount})
				}
				fee, e := amounts.New(*parent.fee)
				if e != nil {
					return ChargeSummary{}, e
				}
				method := "proportional"
				if v, ok := p["fee_allocation"].(string); ok {
					method = v
				}
				shares, e := AllocateNetworkFee(fee, weights, method)
				if e != nil {
					return ChargeSummary{}, e
				}
				value, exists := shares[operation]
				if !exists {
					return ChargeSummary{}, financial(sdk.DUPLICATE_OPERATION)
				}
				units := value.Units()
				estimate = &units
			}
		}
	}
	policy, e := approvedFeePolicy(approved)
	if e != nil {
		return ChargeSummary{}, e
	}
	payout, e := validatedAmount(approved["units"])
	if e != nil {
		return ChargeSummary{}, e
	}
	maximum, e := validatedAmount(approved["maximum_network_fee"])
	if e != nil {
		return ChargeSummary{}, e
	}
	payoutAmount, _ := amounts.New(payout)
	maximumFee, _ := amounts.New(maximum)
	limit, e := policy.CustomerDebitLimit(payoutAmount, maximumFee)
	if e != nil {
		return ChargeSummary{}, e
	}
	var actual, charged, total, estimated any
	if estimate != nil {
		estimated = *estimate
	}
	if financialRecord.txid != "" {
		if financialRecord.fee.Units() > maximum {
			return ChargeSummary{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		actual = financialRecord.fee.Units()
		networkCharge := amounts.Amount{}
		if policy.Payer == "customer" {
			networkCharge = financialRecord.fee
		}
		charged = networkCharge.Units()
		if financialRecord.state != "RECONCILIATION_REQUIRED" {
			n, e := payoutAmount.Add(policy.FixedCharge)
			if e != nil {
				return ChargeSummary{}, e
			}
			n, e = n.Add(networkCharge)
			if e != nil {
				return ChargeSummary{}, e
			}
			total = n.Units()
		}
	}
	record, e := Canonical(map[string]any{"operation_id": operation, "state": financialRecord.state, "payer": policy.Payer, "allocation": policy.Allocation, "payout_units": payout, "service_charge_units": policy.FixedCharge.Units(), "estimated_network_fee_units": estimated, "actual_network_fee_units": actual, "customer_network_fee_units": charged, "maximum_customer_debit_units": limit.Units(), "total_customer_debit_units": total, "reconciliation_required": financialRecord.state == "RECONCILIATION_REQUIRED", "deduct_from_payout": false})
	return ChargeSummary{record}, e
}
func (a *AccountingService) Subscribe(ctx context.Context, consumer string) error {
	if e := a.valid(); e != nil {
		return e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	return a.store.SubscribeAccounting(ctx, a.instance, consumer)
}
func (a *AccountingService) Events(ctx context.Context, consumer string, limit int) ([]AccountingEvent, error) {
	if e := a.valid(); e != nil {
		return nil, e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	return a.store.AccountingEvents(ctx, a.instance, consumer, limit)
}
func (a *AccountingService) Acknowledge(ctx context.Context, consumer, event string) error {
	return a.AcknowledgeBatch(ctx, consumer, []string{event})
}
func (a *AccountingService) AcknowledgeBatch(ctx context.Context, consumer string, events []string) error {
	if e := a.valid(); e != nil {
		return e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	return a.store.AcknowledgeAccountingBatch(ctx, a.instance, consumer, events)
}
