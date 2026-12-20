// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"strings"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type FeeQuote struct {
	Available                                  bool
	Rate                                       *amounts.FeeRate
	MinimumRelayRate                           amounts.FeeRate
	SerializedBytes, VerificationCost, FeeSize int64
	NetworkFee                                 *amounts.Amount
	Source                                     string
}
type AuthorizationMeasurement struct{ PQInputs, MercaWeaveInputs, AuthorizationGroups, Signatures, AuthorizationWitnessBytes, VerificationCost, SerializedBytes int64 }

func (m AuthorizationMeasurement) record() map[string]any {
	return map[string]any{"pq_inputs": m.PQInputs, "mercaweave_inputs": m.MercaWeaveInputs, "authorization_groups": m.AuthorizationGroups, "signatures": m.Signatures, "authorization_witness_bytes": m.AuthorizationWitnessBytes, "verification_cost": m.VerificationCost, "serialized_bytes": m.SerializedBytes, "cryptographic_authority": "Core; structural measurement is not signature verification"}
}

// MeasureAuthorization counts only public witness structure. Core must separately
// verify every authorization and commitment. This creates no spending capability.
func MeasureAuthorization(transaction transactions.Transaction, inputs []InputCandidate) (out AuthorizationMeasurement, err error) {
	if !transaction.Valid() || len(inputs) < 1 || len(inputs) > 1000 {
		return out, invalid()
	}
	if _, e := candidateRecords(inputs); e != nil {
		return out, e
	}
	scripts := map[string]string{}
	for _, input := range inputs {
		scripts[fmtPoint(input.TxID, input.Vout)] = input.Script
	}
	if len(scripts) != len(transaction.Inputs()) {
		return out, financial(sdk.MISSING_PREVOUT)
	}
	anchors := map[uint32]bool{}
	for index, input := range transaction.Inputs() {
		script, exists := scripts[input.Outpoint().String()]
		if !exists {
			return out, financial(sdk.MISSING_PREVOUT)
		}
		witness := input.Witness()
		out.AuthorizationWitnessBytes += int64(len(transactions.Compact(uint64(len(witness)))))
		for _, part := range witness {
			out.AuthorizationWitnessBytes += int64(len(transactions.Compact(uint64(len(part)))) + len(part))
		}
		switch {
		case strings.HasPrefix(script, "5220"):
			if len(witness) != 2 || len(witness[0]) != 3309 || len(witness[1]) != 1952 {
				return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
			}
			out.PQInputs++
		case strings.HasPrefix(script, "5320"):
			out.MercaWeaveInputs++
			if len(witness) == 3 && len(witness[0]) == 3309 && len(witness[1]) == 1952 && len(witness[2]) == 32 {
				anchors[uint32(index)] = true
			} else if len(witness) == 2 && len(witness[0]) == 32 && len(witness[1]) == 4 {
				if !anchors[binary.LittleEndian.Uint32(witness[1])] {
					return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
				}
			} else {
				return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
			}
		default:
			return out, financial(sdk.MISSING_PREVOUT)
		}
	}
	out.AuthorizationGroups = int64(len(anchors))
	out.Signatures = out.PQInputs + out.AuthorizationGroups
	expected, e := amounts.AuthorizationWitnessSize(out.PQInputs, out.AuthorizationGroups, out.MercaWeaveInputs)
	if e != nil {
		return out, e
	}
	if expected != out.AuthorizationWitnessBytes {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	out.VerificationCost, e = amounts.AuthorizationCost(out.PQInputs, out.AuthorizationGroups, out.MercaWeaveInputs)
	if e != nil {
		return out, e
	}
	out.SerializedBytes = transaction.Metrics().Serialized()
	return out, nil
}

type FeeMeasurement struct {
	SerializedBytes, AuthorizationWitnessBytes, VerificationCost, FeeSize, Signatures, AuthorizationGroups int64
	NetworkFee                                                                                             amounts.Amount
	Source                                                                                                 string
}

// FeeManager borrows one verified RPC endpoint and installs no worker or default
// fee fallback. Zero is invalid. Quotes and comparisons never authorize spending.
type FeeManager struct{ client *rpc.Client }

func NewFeeManager(client *rpc.Client) (*FeeManager, error) {
	if client == nil || client.State() == rpc.Closed {
		return nil, invalid()
	}
	return &FeeManager{client}, nil
}

type QuoteOptions struct {
	Limits             amounts.FeeLimits
	ConfirmationTarget uint32
	Rate               *amounts.FeeRate
}

func moneyToken(value any) (string, error) {
	switch v := value.(type) {
	case json.Number:
		return v.String(), nil
	case string:
		return v, nil
	}
	return "", financial(sdk.INVALID_AMOUNT)
}
func rateField(value any) (amounts.FeeRate, error) {
	token, e := moneyToken(value)
	if e != nil {
		return amounts.FeeRate{}, e
	}
	amount, e := amounts.FromRPC(token)
	if e != nil {
		return amounts.FeeRate{}, e
	}
	return amounts.NewFeeRate(amount.Units(), 1000)
}
func (m *FeeManager) Quote(ctx context.Context, serializedBytes, verificationCost int64, options QuoteOptions) (out FeeQuote, err error) {
	if m == nil || m.client == nil || serializedBytes < 1 || serializedBytes > 8<<20 || verificationCost < 0 || verificationCost > 16000 || !options.Limits.Valid() {
		return out, invalid()
	}
	if options.ConfirmationTarget == 0 {
		options.ConfirmationTarget = 6
	}
	if options.ConfirmationTarget > 1008 {
		return out, invalid()
	}
	tip, e := callHash(ctx, m.client, "getbestblockhash", nil)
	if e != nil {
		return out, e
	}
	relay, e := callObject(ctx, m.client, "getnetworkinfo", nil)
	if e != nil {
		return out, e
	}
	pool, e := callObject(ctx, m.client, "getmempoolinfo", nil)
	if e != nil {
		return out, e
	}
	minimum, e := rateField(relay["relayfee"])
	if e != nil {
		return out, e
	}
	poolMinimum, e := rateField(pool["mempoolminfee"])
	if e != nil {
		return out, e
	}
	if comparison, e := minimum.Compare(poolMinimum); e != nil {
		return out, e
	} else if comparison < 0 {
		minimum = poolMinimum
	}
	out = FeeQuote{MinimumRelayRate: minimum, SerializedBytes: serializedBytes, VerificationCost: verificationCost, Source: "explicit rate"}
	var rate *amounts.FeeRate
	if options.Rate == nil {
		estimate, e := callObject(ctx, m.client, "estimatesmartfee", []any{options.ConfirmationTarget, "CONSERVATIVE"})
		if e != nil {
			return out, e
		}
		if value, exists := estimate["feerate"]; exists {
			r, e := rateField(value)
			if e != nil {
				return out, e
			}
			comparison, e := r.Compare(minimum)
			if e != nil {
				return out, e
			}
			if comparison < 0 {
				r = minimum
			}
			rate = &r
			out.Source = "Core estimate; relay/mempool minimum applied"
		} else {
			out.Source = "Core estimate unavailable; no automatic fallback"
		}
	} else {
		r := *options.Rate
		comparison, e := r.Compare(minimum)
		if e != nil || comparison < 0 {
			return out, financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		rate = &r
	}
	size, e := amounts.NewFeeSize(serializedBytes, serializedBytes, verificationCost, 20)
	if e != nil {
		return out, e
	}
	out.FeeSize = size.Effective()
	if rate != nil {
		comparison, e := rate.Compare(options.Limits.MaximumRate())
		if e != nil || comparison > 0 {
			return out, financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		fee, e := rate.Fee(out.FeeSize)
		if e != nil {
			return out, e
		}
		if e = options.Limits.Validate(fee, out.FeeSize); e != nil {
			return out, e
		}
		out.Available = true
		out.Rate = rate
		out.NetworkFee = &fee
	}
	current, e := callHash(ctx, m.client, "getbestblockhash", nil)
	if e != nil {
		return out, e
	}
	if current != tip {
		return FeeQuote{}, financial(sdk.REORGANIZATION_DETECTED)
	}
	return out, nil
}
func (m *FeeManager) MeasureSigned(ctx context.Context, selected *rpc.Client, journal *transactions.Journal, raw []byte, limits amounts.FeeLimits) (out FeeMeasurement, err error) {
	if m == nil || m.client == nil || selected == nil {
		return out, invalid()
	}
	left, right := m.client.Endpoint(), selected.Endpoint()
	if !left.Network().Equal(right.Network()) || left.Host() != right.Host() || left.Port() != right.Port() || left.Scheme() != right.Scheme() {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	tx, e := transactions.New(selected, journal)
	if e != nil {
		return out, e
	}
	transaction, e := tx.Decode(ctx, raw)
	if e != nil {
		return out, e
	}
	if len(transaction.Inputs()) < 1 || len(transaction.Inputs()) > 1000 || len(transaction.Outputs()) < 1 || len(transaction.Outputs()) > 1000 {
		return out, invalid()
	}
	spent, e := tx.SpentOutputs(ctx, transaction)
	if e != nil {
		return out, e
	}
	inputs := make([]InputCandidate, 0, len(spent))
	for _, output := range spent {
		inputs = append(inputs, InputCandidate{TxID: output.Outpoint().Transaction.String(), Vout: output.Outpoint().Index, Amount: output.Amount(), Script: hex.EncodeToString(output.Script())})
	}
	measured, e := MeasureAuthorization(transaction, inputs)
	if e != nil {
		return out, e
	}
	accepted, e := tx.TestAcceptance(ctx, raw, limits)
	if e != nil {
		return out, e
	}
	if accepted["allowed"] != true {
		return out, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	size, e := number(accepted["fee_size"])
	if e != nil {
		return out, e
	}
	fees, ok := accepted["fees"].(map[string]any)
	if !ok {
		return out, invalid()
	}
	token, e := moneyToken(fees["base"])
	if e != nil {
		return out, e
	}
	fee, e := amounts.FromRPC(token)
	if e != nil {
		return out, e
	}
	return FeeMeasurement{SerializedBytes: measured.SerializedBytes, AuthorizationWitnessBytes: measured.AuthorizationWitnessBytes, VerificationCost: measured.VerificationCost, FeeSize: size, Signatures: measured.Signatures, AuthorizationGroups: measured.AuthorizationGroups, NetworkFee: fee, Source: "Core-validated signed candidate; fee encoded, not proof of payment"}, nil
}

type FeeComparison struct {
	Scope                                                                  string
	SerializedByteSavings, VerificationCostSavings, NetworkFeeSavingsUnits int64
}

func CompareFeeQuotes(standard, grouped FeeQuote) (FeeComparison, error) {
	if standard.NetworkFee == nil || grouped.NetworkFee == nil || !standard.Available || !grouped.Available || !validComparisonMetrics(standard.SerializedBytes, standard.VerificationCost) || !validComparisonMetrics(grouped.SerializedBytes, grouped.VerificationCost) {
		return FeeComparison{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return FeeComparison{"estimated", standard.SerializedBytes - grouped.SerializedBytes, standard.VerificationCost - grouped.VerificationCost, standard.NetworkFee.Units() - grouped.NetworkFee.Units()}, nil
}

// Comparison accepts bounded caller-supplied metrics; it does not attest that
// mutable public observations originated with Core. MeasureSigned supplies proof.
func validComparisonMetrics(serialized, cost int64) bool {
	return serialized > 0 && serialized <= transactions.MaxRawBytes && cost >= 0 && cost <= 16000
}
func CompareFeeMeasurements(standard, grouped FeeMeasurement) (FeeComparison, error) {
	if !validComparisonMetrics(standard.SerializedBytes, standard.VerificationCost) || !validComparisonMetrics(grouped.SerializedBytes, grouped.VerificationCost) {
		return FeeComparison{}, invalid()
	}
	return FeeComparison{"measured specific candidates", standard.SerializedBytes - grouped.SerializedBytes, standard.VerificationCost - grouped.VerificationCost, standard.NetworkFee.Units() - grouped.NetworkFee.Units()}, nil
}
