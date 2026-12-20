// SPDX-License-Identifier: MIT
package transactions

import (
	"bytes"
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// PSBTResult retains its exact portable encoding privately. Encoded is an explicit
// sensitive-data export. Zero is invalid and grants no signing authority.
type PSBTResult struct {
	encoded        string
	Complete       *bool
	Transaction    *Transaction
	Fee            *amounts.Amount
	ChangePosition *int64
}

func (p PSBTResult) Encoded() string  { return p.encoded }
func (p PSBTResult) String() string   { return "PSBTResult([CONTENTS REDACTED])" }
func (p PSBTResult) GoString() string { return p.String() }
func (p PSBTResult) Valid() bool      { _, e := psbt.DecodeEncoding(p.encoded); return e == nil }
func (c *Client) PSBTCreate(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32) (PSBTResult, error) {
	if e := c.check(); e != nil {
		return PSBTResult{}, e
	}
	params, e := c.draft(inputs, outputs, locktime, false)
	if e != nil {
		return PSBTResult{}, e
	}
	value, e := c.controlled(ctx, "createpsbt", params)
	if e != nil {
		return PSBTResult{}, e
	}
	text, ok := value.(string)
	if !ok {
		return PSBTResult{}, bad()
	}
	if _, e = psbt.DecodeEncoding(text); e != nil {
		return PSBTResult{}, e
	}
	return PSBTResult{encoded: text}, nil
}
func (c *Client) PSBTInspect(ctx context.Context, text string, analyze bool) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if _, e := psbt.DecodeEncoding(text); e != nil {
		return nil, e
	}
	method := "decodepsbt"
	if analyze {
		method = "analyzepsbt"
	}
	v, e := c.rpc.Call(ctx, method, []any{text})
	if e != nil {
		return nil, e
	}
	return rpc.Object(v)
}
func comparePrevious(a, b []SpentOutput) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Outpoint() != b[i].Outpoint() || a[i].Amount() != b[i].Amount() || !bytes.Equal(a[i].Script(), b[i].Script()) {
			return false
		}
	}
	return true
}
func (c *Client) psbtAccounting(ctx context.Context, text string, limits amounts.FeeLimits) (psbt.Container, amounts.Balance, []SpentOutput, error) {
	container, e := psbt.Parse(text)
	if e != nil {
		return psbt.Container{}, amounts.Balance{}, nil, e
	}
	tx := container.Unsigned()
	supplied, e := container.PreviousOutputs(false)
	if e != nil {
		return psbt.Container{}, amounts.Balance{}, nil, e
	}
	balance, spent, e := c.accounting(ctx, tx, limits)
	if e != nil {
		return psbt.Container{}, amounts.Balance{}, nil, e
	}
	if !comparePrevious(supplied, spent) {
		return psbt.Container{}, amounts.Balance{}, nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	decoded, e := c.PSBTInspect(ctx, text, false)
	if e != nil {
		return psbt.Container{}, amounts.Balance{}, nil, e
	}
	actual, e := FromRPC(decoded["tx"], tx.Raw())
	if e != nil || actual.ID() != tx.ID() {
		return psbt.Container{}, amounts.Balance{}, nil, bad()
	}
	token, e := rpcNumber(decoded["fee"])
	if e != nil {
		return psbt.Container{}, amounts.Balance{}, nil, e
	}
	fee, e := amounts.FromRPC(token)
	if e != nil || fee != balance.Fee() {
		return psbt.Container{}, amounts.Balance{}, nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return container, balance, spent, nil
}
func validateProcessed(value any, before psbt.Container, spent []SpentOutput, fee amounts.Amount) (PSBTResult, error) {
	text, e := rpc.StringField(value, "psbt")
	if e != nil {
		return PSBTResult{}, e
	}
	result := PSBTResult{encoded: text, Fee: &fee}
	complete, e := rpc.BooleanField(value, "complete")
	if e != nil {
		return result, e
	}
	result.Complete = &complete
	after, e := psbt.Parse(text)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(before.Unsigned().Raw(), after.Unsigned().Raw()) {
		return result, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	provided, e := after.PreviousOutputs(false)
	if e != nil {
		return result, e
	}
	if !comparePrevious(provided, spent) {
		return result, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return result, nil
}

// PSBTConvert enriches an already funded unsigned transaction without signing.
// Core conversion and metadata processing never imply offline ownership proof.
func (c *Client) PSBTConvert(ctx context.Context, raw []byte, o FinancialOptions) (PSBTResult, error) {
	if e := c.check(); e != nil {
		return PSBTResult{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return PSBTResult{}, e
	}
	original, e := c.Decode(ctx, raw)
	if e != nil {
		return PSBTResult{}, e
	}
	if len(original.Inputs()) < 1 || len(original.Inputs()) > 1000 || len(original.Outputs()) > 1000 {
		return PSBTResult{}, bad()
	}
	for _, i := range original.Inputs() {
		if i.Coinbase() || len(i.ScriptSig()) != 0 || len(i.Witness()) != 0 {
			return PSBTResult{}, bad()
		}
	}
	balance, spent, e := c.accounting(ctx, original, o.Limits)
	if e != nil {
		return PSBTResult{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, usesMercaWeave(original, spent)); e != nil {
		return PSBTResult{}, e
	}
	value, e := c.controlled(ctx, "converttopsbt", []any{hex.EncodeToString(raw), false, false})
	if e != nil {
		return PSBTResult{}, e
	}
	text, ok := value.(string)
	if !ok {
		return PSBTResult{}, bad()
	}
	before, e := psbt.Parse(text)
	if e != nil {
		return PSBTResult{}, e
	}
	if !bytes.Equal(before.Unsigned().Raw(), original.Raw()) {
		return PSBTResult{}, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return operation(ctx, c, "walletprocesspsbt", []any{text, false, "DEFAULT", true, false}, o.OperationID, "psbt_sign", map[string]any{"psbt": text, "sign": false, "raw": hex.EncodeToString(raw)}, func(v any) (PSBTResult, error) { return validateProcessed(v, before, spent, balance.Fee()) })
}
func (c *Client) PSBTProcess(ctx context.Context, text string, o FinancialOptions) (PSBTResult, error) {
	if e := c.check(); e != nil {
		return PSBTResult{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return PSBTResult{}, e
	}
	before, balance, spent, e := c.psbtAccounting(ctx, text, o.Limits)
	if e != nil {
		return PSBTResult{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, usesMercaWeave(before.Unsigned(), spent)); e != nil {
		return PSBTResult{}, e
	}
	return operation(ctx, c, "walletprocesspsbt", []any{text, true, "DEFAULT", true, false}, o.OperationID, "psbt_sign", map[string]any{"psbt": text}, func(v any) (PSBTResult, error) { return validateProcessed(v, before, spent, balance.Fee()) })
}
func (c *Client) PSBTFund(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32, o FundingOptions) (PSBTResult, error) {
	if e := c.check(); e != nil {
		return PSBTResult{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return PSBTResult{}, e
	}
	params, e := c.draft(inputs, outputs, locktime, false)
	if e != nil {
		return PSBTResult{}, e
	}
	options, e := c.fundingOptions(o)
	if e != nil {
		return PSBTResult{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, o.SpendingMode == "v3"); e != nil {
		return PSBTResult{}, e
	}
	evidence := make([]any, len(outputs))
	for i, r := range outputs {
		evidence[i] = map[string]any{"address": r.Address().String(), "units": r.Amount().Units()}
	}
	return operation(ctx, c, "walletcreatefundedpsbt", []any{params[0], params[1], locktime, options, true}, o.OperationID, "psbt_fund", map[string]any{"outputs": evidence}, func(v any) (PSBTResult, error) {
		text, e := rpc.StringField(v, "psbt")
		if e != nil {
			return PSBTResult{}, e
		}
		result := PSBTResult{encoded: text}
		container, balance, _, e := c.psbtAccounting(ctx, text, o.Limits)
		if e != nil {
			return result, e
		}
		feeToken, e := rpcNumber(v.(map[string]any)["fee"])
		if e != nil {
			return result, e
		}
		fee, e := amounts.FromRPC(feeToken)
		if e != nil || fee != balance.Fee() {
			return result, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
		}
		result.Fee = &fee
		position, e := rpc.IntegerField(v, "changepos")
		if e != nil {
			return result, e
		}
		tx := container.Unsigned()
		if position < -1 || position >= int64(len(tx.Outputs())) || o.ChangePosition != nil && position != -1 && position != int64(*o.ChangePosition) {
			return result, bad()
		}
		result.ChangePosition = &position
		if position >= 0 && !bytes.Equal(tx.Outputs()[position].Script(), o.Change.ScriptPubKey()) {
			return result, bad()
		}
		if !sameRecipients(tx.Outputs(), outputs, position) {
			return result, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
		}
		for _, input := range inputs {
			found := false
			for _, after := range tx.Inputs() {
				found = found || input.EqualIdentity(after)
			}
			if !found {
				return result, bad()
			}
		}
		if !o.AddInputs && !sameInputs(tx.Inputs(), inputs) || tx.Locktime() != locktime {
			return result, bad()
		}
		return result, nil
	})
}

// PSBTFinalize extracts bytes only. It performs no submission; applications must
// apply their independent authorization, fee and current-chain gates afterwards.
func (c *Client) PSBTFinalize(ctx context.Context, text string) (PSBTResult, error) {
	if e := c.check(); e != nil {
		return PSBTResult{}, e
	}
	before, e := psbt.Parse(text)
	if e != nil {
		return PSBTResult{}, e
	}
	value, e := c.controlled(ctx, "finalizepsbt", []any{text, true})
	if e != nil {
		return PSBTResult{}, e
	}
	complete, e := rpc.BooleanField(value, "complete")
	if e != nil {
		return PSBTResult{}, e
	}
	result := PSBTResult{encoded: text, Complete: &complete}
	if !complete {
		updated, e := rpc.StringField(value, "psbt")
		if e != nil {
			return result, e
		}
		after, e := psbt.Parse(updated)
		if e != nil {
			return result, e
		}
		if !bytes.Equal(after.Unsigned().Raw(), before.Unsigned().Raw()) {
			return result, bad()
		}
		result.encoded = updated
		return result, nil
	}
	rawText, e := rpc.StringField(value, "hex")
	if e != nil {
		return result, e
	}
	raw, e := rpc.HexBytes(rawText, MaxRawBytes)
	if e != nil {
		return result, e
	}
	tx, e := Decode(raw, Limits{MaximumBytes: MaxRawBytes, MaximumInputs: 1000, MaximumOutputs: 1000})
	if e != nil {
		return result, e
	}
	result.Transaction = &tx
	if tx.ID() != before.Unsigned().ID() || !sameInputs(tx.Inputs(), before.Unsigned().Inputs()) || !sameOutputs(tx.Outputs(), before.Unsigned().Outputs()) || tx.Version() != before.Unsigned().Version() || tx.Locktime() != before.Unsigned().Locktime() {
		return result, bad()
	}
	return result, nil
}
