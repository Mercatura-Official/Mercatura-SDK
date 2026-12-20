// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// WalletReadiness keeps independent evidence gates explicit. A zero value is not
// ready. Missing booleans are unknown, never inferred false or financially ready.
type WalletReadiness struct {
	Ready       bool
	Reasons     []string
	ObservedTip *BlockHash
}

func EvaluateWalletReadiness(chain, wallet map[string]any, mercaweave bool) WalletReadiness {
	if chain == nil || wallet == nil {
		return WalletReadiness{Reasons: []string{"missing_evidence"}}
	}
	result := WalletReadiness{Reasons: []string{}}
	hash, e := rpc.HashIdentifier(chain["bestblockhash"])
	if e == nil {
		h := BlockHash(hash)
		result.ObservedTip = &h
	}
	number := func(v any) (int64, bool) {
		n, ok := v.(json.Number)
		if !ok {
			return 0, false
		}
		i, e := n.Int64()
		return i, e == nil
	}
	height, ok := number(chain["blocks"])
	headers, hk := number(chain["headers"])
	if result.ObservedTip == nil || !ok || height < 0 || !hk || height != headers || chain["initialblockdownload"] != false {
		result.Reasons = append(result.Reasons, "chain_not_synchronized")
	}
	processed, pk := wallet["lastprocessedblock"].(map[string]any)
	processedHeight, ph := number(processed["height"])
	if !pk || !ph || processedHeight != height || result.ObservedTip == nil || processed["hash"] != result.ObservedTip.String() {
		result.Reasons = append(result.Reasons, "wallet_not_synchronized")
	}
	if wallet["private_keys_enabled"] != true || wallet["scanning"] != false {
		result.Reasons = append(result.Reasons, "signer_unavailable")
	}
	if wallet["accounting_complete"] != true {
		result.Reasons = append(result.Reasons, "accounting_incomplete")
	}
	for _, key := range []string{"pq_group_authentication_pending", "pq_group_catchup_pending", "pq_recovery_pending"} {
		if wallet[key] != false {
			result.Reasons = append(result.Reasons, key)
		}
	}
	if wallet["pq_group_catchup_error"] != "" {
		result.Reasons = append(result.Reasons, "recovery_error")
	}
	recovery, rk := wallet["mercaweave_recovery"].(map[string]any)
	recoveryOK := rk && recovery["status"] == "complete" && recovery["error"] == ""
	for _, key := range []string{"authentication_pending", "authentication_failed", "catchup_pending", "catchup_in_progress"} {
		recoveryOK = recoveryOK && recovery[key] == false
	}
	if !recoveryOK {
		result.Reasons = append(result.Reasons, "recovery_incomplete")
	}
	caps, ck := wallet["pq_capabilities"].(map[string]any)
	if !ck || caps["native_wallet_initialized"] != true || caps["locked"] != false || caps["signature_algorithm"] != "ML-DSA-65" || caps["standard_pq_available"] != true || caps["standard_pq_requires_unlock"] != false {
		result.Reasons = append(result.Reasons, "pq_signer_unavailable")
	}
	if mercaweave && (!ck || caps["mercaweave_active"] != true || caps["mercaweave_available"] != true || caps["mercaweave_requires_unlock"] != false) {
		result.Reasons = append(result.Reasons, "mercaweave_unavailable")
	}
	result.Ready = len(result.Reasons) == 0
	return result
}
func RequireWalletReady(ctx context.Context, client *rpc.Client, mercaweave bool) (WalletReadiness, error) {
	if client == nil || client.Endpoint().Wallet() == "" {
		return WalletReadiness{}, failure.New(sdk.FINANCIAL_READINESS_FAILED)
	}
	chainValue, e := client.Call(ctx, "getblockchaininfo", nil)
	if e != nil {
		return WalletReadiness{}, e
	}
	chain, e := rpc.Object(chainValue)
	if e != nil {
		return WalletReadiness{}, e
	}
	walletValue, e := client.Call(ctx, "getwalletinfo", nil)
	if e != nil {
		return WalletReadiness{}, e
	}
	wallet, e := rpc.Object(walletValue)
	if e != nil {
		return WalletReadiness{}, e
	}
	result := EvaluateWalletReadiness(chain, wallet, mercaweave)
	if !result.Ready {
		return result, failure.New(sdk.FINANCIAL_READINESS_FAILED)
	}
	tip, e := client.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		result.Ready = false
		result.Reasons = append(result.Reasons, "chain_observation_unavailable")
		return result, e
	}
	if result.ObservedTip == nil || tip != result.ObservedTip.String() {
		result.Ready = false
		result.Reasons = append(result.Reasons, "chain_changed")
		return result, failure.New(sdk.FINANCIAL_READINESS_FAILED)
	}
	return result, nil
}
