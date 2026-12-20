// SPDX-License-Identifier: MIT
package transactions

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// ResourceOptions and TransactionResources use the shared immutable wire budget.
type ResourceOptions = wire.ResourceOptions
type TransactionResources = wire.TransactionResources

func NewTransactionResources(options ResourceOptions) (TransactionResources, error) {
	return wire.NewTransactionResources(options)
}

// PreparedStandard is an immutable ordered container and exact signed-size
// estimate. It contains no signature or permission to spend. Repeated recipient
// addresses remain distinct, with independently mapped output positions.
type PreparedStandard struct {
	profile     network.Parameters
	transaction wire.Transaction
	recipients  []int
	change      *int
	metrics     amounts.FeeSize
	cost        int64
}

func (p PreparedStandard) Network() network.Parameters   { return p.profile }
func (p PreparedStandard) Transaction() wire.Transaction { return p.transaction }
func (p PreparedStandard) RecipientIndexes() []int       { return append([]int(nil), p.recipients...) }
func (p PreparedStandard) ChangeIndex() *int {
	if p.change == nil {
		return nil
	}
	i := *p.change
	return &i
}
func (p PreparedStandard) EstimatedSignedMetrics() amounts.FeeSize { return p.metrics }
func (p PreparedStandard) VerificationCost() int64                 { return p.cost }

// ConstructStandardOptions contains only copied public transaction parameters.
// ChangePosition nil appends change. A position without change is invalid.
type ConstructStandardOptions struct {
	Change         *wire.Recipient
	ChangePosition *int
	Locktime       uint32
	Resources      TransactionResources
}

func ConstructStandard(profile network.Parameters, inputs []wire.Input, recipients []wire.Recipient, options ConstructStandardOptions) (PreparedStandard, error) {
	var result PreparedStandard
	o := options.Resources.Options()
	if !profile.Valid() || len(inputs) < 1 || int64(len(inputs)) > o.MaximumInputs || len(recipients) < 1 || options.Change == nil && options.ChangePosition != nil {
		return result, failure.New(sdk.INVALID_PARAMETER)
	}
	for _, input := range inputs {
		if input.Coinbase() || len(input.ScriptSig()) != 0 || len(input.Witness()) != 0 {
			return result, failure.New(sdk.INVALID_TRANSACTION)
		}
	}
	outputs := append([]wire.Recipient(nil), recipients...)
	var change *int
	if options.Change != nil {
		index := len(outputs)
		if options.ChangePosition != nil {
			index = *options.ChangePosition
		}
		if index < 0 || index > len(outputs) {
			return result, failure.New(sdk.INVALID_PARAMETER)
		}
		outputs = append(outputs, wire.Recipient{})
		copy(outputs[index+1:], outputs[index:])
		outputs[index] = *options.Change
		change = &index
	}
	if int64(len(outputs)) > o.MaximumOutputs {
		return result, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	transaction, e := wire.Unsigned(profile, inputs, outputs, options.Locktime)
	if e != nil {
		return result, e
	}
	if e = options.Resources.Validate(transaction.Metrics(), 0); e != nil {
		return result, e
	}
	cost, e := amounts.AuthorizationCost(int64(len(inputs)), 0, 0)
	if e != nil {
		return result, e
	}
	witness, e := amounts.AuthorizationWitnessSize(int64(len(inputs)), 0, 0)
	if e != nil {
		return result, e
	}
	base := transaction.Metrics().Serialized()
	metrics, e := amounts.NewFeeSize(base+2+witness, base, cost, 20)
	if e != nil {
		return result, e
	}
	if e = options.Resources.Validate(metrics, cost); e != nil {
		return result, e
	}
	indexes := make([]int, 0, len(recipients))
	for i := range outputs {
		if change == nil || i != *change {
			indexes = append(indexes, i)
		}
	}
	return PreparedStandard{profile, transaction, indexes, change, metrics, cost}, nil
}
