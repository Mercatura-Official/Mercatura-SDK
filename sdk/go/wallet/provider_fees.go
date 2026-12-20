// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/json"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// FeeQuote preserves estimator unavailability. Source and minimum rates describe
// public observations; the quote independently grants no spending authority.
type FeeQuote struct {
	Available                                  bool
	Rate                                       *amounts.FeeRate
	MinimumRelayRate                           amounts.FeeRate
	SerializedBytes, VerificationCost, FeeSize int64
	NetworkFee                                 *amounts.Amount
	Source                                     string
}
type FeeQuoteRequest struct {
	SerializedBytes, VerificationCost int64
	Limits                            amounts.FeeLimits
	ConfirmationTarget                uint32
	Rate                              *amounts.FeeRate
}

func rpcFeeRate(value any) (amounts.FeeRate, error) {
	token, ok := value.(json.Number)
	if !ok {
		return amounts.FeeRate{}, walletError(sdk.INVALID_RESPONSE_FIELD)
	}
	amount, e := amounts.FromRPC(token.String())
	if e != nil {
		return amounts.FeeRate{}, e
	}
	return amounts.NewFeeRate(amount.Units(), 1000)
}

// FeeQuote verifies a synchronized chain anchor around current Core relay,
// mempool and estimation observations. Missing estimates stay unavailable; an
// explicit rate below observed minimum policy is rejected rather than raised.
func (p *CoreBlockchainProvider) FeeQuote(ctx context.Context, request FeeQuoteRequest) (FeeQuote, error) {
	var quote FeeQuote
	if e := p.check(ctx); e != nil {
		return quote, e
	}
	target := request.ConfirmationTarget
	if target == 0 {
		target = 6
	}
	if request.SerializedBytes < 1 || request.SerializedBytes > 8388608 || request.VerificationCost < 0 || request.VerificationCost > 16000 || !request.Limits.Valid() || target > 1008 || request.Rate != nil && !request.Rate.Valid() {
		return quote, walletError(sdk.INVALID_PARAMETER)
	}
	before, e := p.Status(ctx)
	if e != nil {
		return quote, e
	}
	if !before.Synchronized {
		return quote, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	relayValue, e := p.client.Call(ctx, "getnetworkinfo", nil)
	if e != nil {
		return quote, e
	}
	relay, e := rpc.Object(relayValue)
	if e != nil {
		return quote, e
	}
	mempoolValue, e := p.client.Call(ctx, "getmempoolinfo", nil)
	if e != nil {
		return quote, e
	}
	mempool, e := rpc.Object(mempoolValue)
	if e != nil {
		return quote, e
	}
	minimum, e := rpcFeeRate(relay["relayfee"])
	if e != nil {
		return quote, e
	}
	mempoolMinimum, e := rpcFeeRate(mempool["mempoolminfee"])
	if e != nil {
		return quote, e
	}
	comparison, e := mempoolMinimum.Compare(minimum)
	if e != nil {
		return quote, e
	}
	if comparison > 0 {
		minimum = mempoolMinimum
	}
	var rate *amounts.FeeRate
	source := "explicit rate"
	if request.Rate == nil {
		v, e := p.client.Call(ctx, "estimatesmartfee", []any{target, "CONSERVATIVE"})
		if e != nil {
			return quote, e
		}
		estimate, e := rpc.Object(v)
		if e != nil {
			return quote, e
		}
		if value, ok := estimate["feerate"]; ok {
			r, e := rpcFeeRate(value)
			if e != nil {
				return quote, e
			}
			c, e := r.Compare(minimum)
			if e != nil {
				return quote, e
			}
			if c < 0 {
				r = minimum
			}
			rate = &r
			source = "Core estimate; relay/mempool minimum applied"
		} else {
			source = "Core estimate unavailable; no automatic fallback"
		}
	} else {
		r := *request.Rate
		c, e := r.Compare(minimum)
		if e != nil {
			return quote, e
		}
		if c < 0 {
			return quote, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		rate = &r
	}
	metrics, e := amounts.NewFeeSize(request.SerializedBytes, request.SerializedBytes, request.VerificationCost, 20)
	if e != nil {
		return quote, e
	}
	var fee *amounts.Amount
	if rate != nil {
		c, e := rate.Compare(request.Limits.MaximumRate())
		if e != nil {
			return quote, e
		}
		if c > 0 {
			return quote, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		f, e := rate.Fee(metrics.Effective())
		if e != nil {
			return quote, e
		}
		if e = request.Limits.Validate(f, metrics.Effective()); e != nil {
			return quote, e
		}
		fee = &f
	}
	after, e := p.Status(ctx)
	if e != nil {
		return quote, e
	}
	if !after.Synchronized || after.BlockHash != before.BlockHash {
		return quote, walletError(sdk.REORGANIZATION_DETECTED)
	}
	return FeeQuote{rate != nil, rate, minimum, request.SerializedBytes, request.VerificationCost, metrics.Effective(), fee, source}, nil
}
