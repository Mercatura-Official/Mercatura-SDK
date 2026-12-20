// SPDX-License-Identifier: MIT
package wire

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
)

// ResourceOptions bounds a single independent transaction. Zero selects approved
// defaults: 400000 bytes/weight, 16000 verification cost and 1000 inputs/outputs.
type ResourceOptions struct{ MaximumBytes, MaximumWeight, MaximumVerificationCost, MaximumInputs, MaximumOutputs int64 }

// TransactionResources is immutable. Zero uses the ordinary defaults; financial
// callers may narrow limits but cannot exceed the qualified protocol ceilings.
type TransactionResources struct{ limits ResourceOptions }

func NewTransactionResources(o ResourceOptions) (TransactionResources, error) {
	if o.MaximumBytes == 0 {
		o.MaximumBytes = 400000
	}
	if o.MaximumWeight == 0 {
		o.MaximumWeight = 400000
	}
	if o.MaximumVerificationCost == 0 {
		o.MaximumVerificationCost = 16000
	}
	if o.MaximumInputs == 0 {
		o.MaximumInputs = 1000
	}
	if o.MaximumOutputs == 0 {
		o.MaximumOutputs = 1000
	}
	if o.MaximumBytes < 1 || o.MaximumBytes > 8388608 || o.MaximumWeight < 1 || o.MaximumWeight > 400000 || o.MaximumVerificationCost < 1 || o.MaximumVerificationCost > 16000 || o.MaximumInputs < 1 || o.MaximumInputs > 1000 || o.MaximumOutputs < 1 || o.MaximumOutputs > 1000 {
		return TransactionResources{}, failure.New(sdk.INVALID_PARAMETER)
	}
	return TransactionResources{o}, nil
}
func (r TransactionResources) Options() ResourceOptions {
	if r.limits.MaximumBytes == 0 {
		r, _ = NewTransactionResources(ResourceOptions{})
	}
	return r.limits
}
func (r TransactionResources) Validate(metrics amounts.FeeSize, cost int64) error {
	o := r.Options()
	if cost < 0 {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	if metrics.Serialized() > o.MaximumBytes || metrics.Weight() > o.MaximumWeight || cost > o.MaximumVerificationCost {
		return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return nil
}
