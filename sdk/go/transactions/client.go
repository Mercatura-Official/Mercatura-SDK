// SPDX-License-Identifier: MIT
package transactions

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpcauthority"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math/big"
	"strconv"
	"time"
)

func bad() error     { return failure.New(sdk.INVALID_TRANSACTION) }
func limited() error { return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED) }
func rpcNumber(value any) (string, error) {
	switch v := value.(type) {
	case json.Number:
		return v.String(), nil
	case string:
		return v, nil
	}
	return "", failure.New(sdk.INVALID_AMOUNT)
}

// Client composes explicitly authorized Core workflows and a concrete permanent
// journal. It borrows both resources and performs no financial action on creation.
// Wire-only users can import transactions/wire without SQLite or native crypto.
type Client struct {
	rpc     *rpc.Client
	journal *Journal
	typed   *rpc.TypedClient
}

func New(client *rpc.Client, journal *Journal) (*Client, error) {
	if client == nil || client.State() == rpc.Closed || journal == nil {
		return nil, failure.New(sdk.OPERATION_JOURNAL_FAILED)
	}
	release, e := journal.retain()
	if e != nil {
		return nil, e
	}
	release()
	typed, e := rpc.NewTyped(client)
	if e != nil {
		return nil, e
	}
	return &Client{client, journal, typed}, nil
}
func (c *Client) check() error {
	if c == nil || c.rpc == nil || c.journal == nil {
		return failure.New(sdk.INVALID_CONFIGURATION)
	}
	return nil
}
func (c *Client) scope() map[string]any {
	p := c.rpc.Endpoint().Network()
	activation := func(name string) any {
		a, e := p.ActivationHeight(name)
		if e != nil || !a.Scheduled {
			return nil
		}
		return a.Height
	}
	var challenge any
	if b := p.ExpectedSignetChallenge(); b != nil {
		challenge = hex.EncodeToString(b)
	}
	var wallet any
	if c.rpc.Endpoint().Wallet() != "" {
		wallet = c.rpc.Endpoint().Wallet()
	}
	return map[string]any{"network": string(p.Name()), "genesis": p.GenesisHash(), "signet_challenge": challenge, "mercahash_v2_height": activation("mercahash_v2"), "mercaweave_height": activation("mercaweave"), "witness_resource_height": activation("witness_resource"), "wallet": wallet}
}
func (c *Client) controlled(ctx context.Context, method string, params any) (any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	operation, e := rpcauthority.New(method, params)
	if e != nil {
		return nil, e
	}
	response, e := c.rpc.ExecuteControlled(ctx, operation)
	if e != nil {
		return nil, e
	}
	return response.Result(), nil
}
func authorize(value bool) error {
	if !value {
		return failure.New(sdk.AMBIGUOUS_BROADCAST)
	}
	return nil
}
func operation[T any](ctx context.Context, c *Client, method string, params any, operationID, kind string, evidence map[string]any, decode func(any) (T, error)) (T, error) {
	var zero T
	if e := c.check(); e != nil {
		return zero, e
	}
	if ctx == nil {
		return zero, failure.New(sdk.INVALID_PARAMETER)
	}
	if ctx.Err() != nil {
		e, _ := sdk.New(sdk.REQUEST_CANCELLED, sdk.Options{Outcome: m.NotSubmitted, Cause: ctx.Err()})
		return zero, e
	}
	release, e := c.journal.retain()
	if e != nil {
		return zero, e
	}
	defer release()
	owned := make(map[string]any, len(evidence)+1)
	owned["scope"] = c.scope()
	for key, value := range evidence {
		owned[key] = value
	}
	if e = c.journal.prepareHeld(ctx, operationID, kind, owned); e != nil {
		return zero, e
	}
	record := func(state string) error {
		persist, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if e := c.journal.recordHeld(persist, operationID, state); e != nil {
			return failure.New(sdk.AMBIGUOUS_PAYMENT)
		}
		return nil
	}
	value, e := c.controlled(ctx, method, params)
	if e != nil {
		state := "AMBIGUOUS"
		var typed *sdk.Error
		if errors.As(e, &typed) {
			switch typed.Outcome() {
			case m.NotSubmitted:
				state = "NOT_SUBMITTED"
			case m.Rejected:
				state = "REJECTED"
			case m.RPCError:
				state = "RPC_ERROR"
			}
		}
		if failure := record(state); failure != nil {
			return zero, failure
		}
		return zero, e
	}
	persist, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	persistError := c.journal.saveResultHeld(persist, operationID, method, value)
	cancel()
	result, e := decode(value)
	if persistError != nil {
		err, _ := sdk.New(sdk.AMBIGUOUS_PAYMENT, sdk.Options{Outcome: m.Ambiguous, FinanciallySensitive: true, Cause: persistError})
		return result, err
	}
	if e != nil {
		if failure := record("AMBIGUOUS"); failure != nil {
			return result, failure
		}
		err, _ := sdk.New(sdk.AMBIGUOUS_PAYMENT, sdk.Options{Outcome: m.Ambiguous, FinanciallySensitive: true, Cause: e})
		return result, err
	}
	if e = record("COMPLETED"); e != nil {
		return result, e
	}
	return result, nil
}
func (c *Client) address(a addresses.Address) (string, error) {
	if !a.Valid() || !a.Network().Equal(c.rpc.Endpoint().Network()) {
		return "", failure.New(sdk.NETWORK_MISMATCH)
	}
	return a.String(), nil
}
func (c *Client) draft(inputs []Input, recipients []Recipient, locktime uint32, replaceable bool) ([]any, error) {
	if len(inputs) > 1000 || len(recipients) < 1 || len(recipients) > 1000 {
		return nil, bad()
	}
	seen := map[Outpoint]bool{}
	incoming := make([]any, len(inputs))
	for i, input := range inputs {
		if seen[input.Outpoint()] {
			return nil, failure.New(sdk.DUPLICATE_INPUT)
		}
		seen[input.Outpoint()] = true
		incoming[i] = input.RPC()
	}
	destinations := map[string]bool{}
	outgoing := make([]any, len(recipients))
	values := make([]amounts.Amount, len(recipients))
	for i, r := range recipients {
		text, e := c.address(r.Address())
		if e != nil {
			return nil, e
		}
		if r.Amount().Units() == 0 {
			return nil, bad()
		}
		if destinations[text] {
			return nil, failure.New(sdk.UNQUALIFIED_COMPATIBILITY)
		}
		destinations[text] = true
		outgoing[i] = map[string]any{text: r.Amount()}
		values[i] = r.Amount()
	}
	if _, e := amounts.CheckedTotal(values, 1000); e != nil {
		return nil, e
	}
	return []any{incoming, outgoing, locktime, replaceable}, nil
}
func (c *Client) Decode(ctx context.Context, raw []byte) (Transaction, error) {
	if e := c.check(); e != nil {
		return Transaction{}, e
	}
	if len(raw) > MaxRawBytes {
		return Transaction{}, limited()
	}
	value, e := c.rpc.Call(ctx, "decoderawtransaction", []any{hex.EncodeToString(raw)})
	if e != nil {
		return Transaction{}, e
	}
	return FromRPC(value, raw)
}
func (c *Client) Construct(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32, replaceable bool) (Transaction, error) {
	if e := c.check(); e != nil {
		return Transaction{}, e
	}
	params, e := c.draft(inputs, outputs, locktime, replaceable)
	if e != nil {
		return Transaction{}, e
	}
	value, e := c.controlled(ctx, "createrawtransaction", params)
	if e != nil {
		return Transaction{}, e
	}
	raw, e := rpc.HexBytes(value, MaxRawBytes)
	if e != nil {
		return Transaction{}, e
	}
	tx, e := c.Decode(ctx, raw)
	if e != nil {
		return Transaction{}, e
	}
	if tx.Locktime() != locktime || !sameInputs(tx.Inputs(), inputs) || !sameRecipients(tx.Outputs(), outputs, -1) {
		return Transaction{}, bad()
	}
	return tx, nil
}
func (c *Client) ConstructOrdered(ctx context.Context, inputs []Input, outputs []Recipient, locktime uint32) (Transaction, error) {
	if e := c.check(); e != nil {
		return Transaction{}, e
	}
	tx, e := Unsigned(c.rpc.Endpoint().Network(), inputs, outputs, locktime)
	if e != nil {
		return Transaction{}, e
	}
	verified, e := c.Decode(ctx, tx.Raw())
	if e != nil {
		return Transaction{}, e
	}
	if verified.Version() != 2 || !sameInputs(verified.Inputs(), inputs) || !sameRecipients(verified.Outputs(), outputs, -1) {
		return Transaction{}, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return verified, nil
}
func sameInputs(a, b []Input) bool {
	if len(a) != len(b) {
		return false
	}
	for i, input := range a {
		if !input.EqualIdentity(b[i]) {
			return false
		}
	}
	return true
}
func sameRecipients(actual []Output, recipients []Recipient, change int64) bool {
	index := 0
	for _, output := range actual {
		if int64(output.Index()) == change {
			continue
		}
		if index >= len(recipients) || output.Amount() != recipients[index].Amount() || !bytes.Equal(output.Script(), recipients[index].Address().ScriptPubKey()) {
			return false
		}
		index++
	}
	return index == len(recipients)
}
func sameOutputs(a, b []Output) bool {
	if len(a) != len(b) {
		return false
	}
	for i, output := range a {
		if !output.Equal(b[i]) {
			return false
		}
	}
	return true
}
func (c *Client) RawTransaction(ctx context.Context, txid TransactionID, block *BlockHash) (Transaction, error) {
	if e := c.check(); e != nil {
		return Transaction{}, e
	}
	params := []any{txid.String(), false}
	if block != nil {
		params = append(params, block.String())
	}
	value, e := c.rpc.Call(ctx, "getrawtransaction", params)
	if e != nil {
		return Transaction{}, e
	}
	raw, e := rpc.HexBytes(value, MaxRawBytes)
	if e != nil {
		return Transaction{}, e
	}
	return c.Decode(ctx, raw)
}
func (c *Client) WalletTransaction(ctx context.Context, txid TransactionID) (rpc.WalletTransaction, error) {
	if e := c.check(); e != nil {
		return rpc.WalletTransaction{}, e
	}
	return c.typed.WalletTransaction(ctx, txid)
}

type Status struct {
	ID            TransactionID
	State         State
	Confirmations *Confirmations
	Block         *BlockHash
	ObservedTip   BlockHash
	Source        string
}

func (c *Client) Status(ctx context.Context, txid TransactionID, required uint32) (Status, error) {
	if e := c.check(); e != nil {
		return Status{}, e
	}
	if required < 1 || required > 1000000 {
		return Status{}, bad()
	}
	value, e := c.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return Status{}, e
	}
	tip, e := rpc.HashIdentifier(value)
	if e != nil {
		return Status{}, e
	}
	status := Status{ID: txid, State: Unknown, ObservedTip: BlockHash(tip), Source: "wallet"}
	wallet, e := c.WalletTransaction(ctx, txid)
	if e != nil {
		var typed *sdk.Error
		if !errors.As(e, &typed) {
			return Status{}, e
		}
		code, ok := typed.CoreRPCCode()
		if !ok || code != -5 && code != -18 && code != -19 {
			return Status{}, e
		}
	} else {
		n := wallet.Confirmations
		status.Confirmations = &n
		if v := wallet.AdditionalFields()["blockhash"]; v != nil {
			hash, e := rpc.HashIdentifier(v)
			if e != nil {
				return Status{}, e
			}
			h := BlockHash(hash)
			status.Block = &h
		}
		if n < 0 {
			status.State = Conflicted
		} else if n >= Confirmations(required) {
			status.State = ConfirmationRequirementMet
		} else if n > 0 {
			status.State = Confirmed
		}
	}
	if status.State == Unknown {
		status.Source = "wallet+mempool"
		value, e := c.rpc.Call(ctx, "getrawmempool", nil)
		if e != nil {
			return Status{}, e
		}
		rows, ok := value.([]any)
		if !ok {
			return Status{}, bad()
		}
		for _, row := range rows {
			if row == txid.String() {
				status.State = MempoolObserved
				break
			}
		}
	}
	after, e := c.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return Status{}, e
	}
	if after != tip.String() {
		return Status{}, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	return status, nil
}
func (c *Client) EstimateRate(ctx context.Context, target uint32) (*amounts.FeeRate, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if target < 1 || target > 1008 {
		return nil, bad()
	}
	value, e := c.rpc.Call(ctx, "estimatesmartfee", []any{target, "CONSERVATIVE"})
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	v, present := o["feerate"]
	if !present {
		return nil, nil
	}
	token, e := rpcNumber(v)
	if e != nil {
		return nil, e
	}
	amount, e := amounts.FromRPC(token)
	if e != nil {
		return nil, e
	}
	rate, e := amounts.NewFeeRate(amount.Units(), 1000)
	if e != nil {
		return nil, e
	}
	return &rate, nil
}
func (c *Client) SpentOutputs(ctx context.Context, tx Transaction) ([]SpentOutput, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if !tx.Valid() || tx.DraftOnly() {
		return nil, bad()
	}
	result := make([]SpentOutput, len(tx.Inputs()))
	for i, input := range tx.Inputs() {
		if input.Coinbase() {
			return nil, bad()
		}
		previous, e := c.typed.TxOut(ctx, input.Outpoint(), true)
		if e != nil {
			return nil, e
		}
		if previous == nil {
			return nil, failure.New(sdk.RECONCILIATION_REQUIRED)
		}
		script, e := rpc.HexBytes(previous.ScriptPubKey()["hex"], MaxRawBytes)
		if e != nil {
			return nil, e
		}
		tip := BlockHash(previous.BestBlock)
		spent, e := NewSpentOutput(input.Outpoint(), previous.Amount, script, &tip)
		if e != nil {
			return nil, e
		}
		result[i] = spent
	}
	return result, nil
}
func balanceFromSpent(tx Transaction, spent []SpentOutput) (amounts.Balance, error) {
	inputs := tx.Inputs()
	if len(inputs) != len(spent) {
		return amounts.Balance{}, failure.New(sdk.MISSING_PREVOUT)
	}
	incoming := make([]amounts.InputAmount, len(spent))
	for i, s := range spent {
		if s.Outpoint() != inputs[i].Outpoint() {
			return amounts.Balance{}, failure.New(sdk.MISSING_PREVOUT)
		}
		incoming[i] = amounts.InputAmount{Outpoint: s.Outpoint().String(), Amount: s.Amount()}
	}
	out := make([]amounts.Amount, len(tx.Outputs()))
	for i, v := range tx.Outputs() {
		out[i] = v.Amount()
	}
	return amounts.TransactionBalance(incoming, out)
}
func usesMercaWeave(tx Transaction, spent []SpentOutput) bool {
	prefix := []byte{0x53, 0x20}
	for _, o := range tx.Outputs() {
		if bytes.HasPrefix(o.Script(), prefix) {
			return true
		}
	}
	for _, s := range spent {
		if bytes.HasPrefix(s.Script(), prefix) {
			return true
		}
	}
	return false
}
func (c *Client) accounting(ctx context.Context, tx Transaction, limits amounts.FeeLimits) (amounts.Balance, []SpentOutput, error) {
	if !limits.Valid() {
		return amounts.Balance{}, nil, failure.New(sdk.INVALID_PARAMETER)
	}
	spent, e := c.SpentOutputs(ctx, tx)
	if e != nil {
		return amounts.Balance{}, nil, e
	}
	balance, e := balanceFromSpent(tx, spent)
	if e != nil {
		return amounts.Balance{}, nil, e
	}
	if e = limits.Validate(balance.Fee(), tx.Metrics().Serialized()); e != nil {
		return amounts.Balance{}, nil, e
	}
	return balance, spent, nil
}

// FinancialOptions requires explicit authority, immutable limits and a permanent
// operation ID. Its zero value cannot sign, fund, process or submit anything.
type FinancialOptions struct {
	Authorize   bool
	OperationID string
	Limits      amounts.FeeLimits
}
type FundingOptions struct {
	FinancialOptions
	Change         addresses.Address
	Rate           amounts.FeeRate
	ChangePosition *uint32
	AddInputs      bool
	SpendingMode   string
}

func walletRateToken(rate amounts.FeeRate) (json.Number, error) {
	if !rate.Valid() || rate.Numerator() == 0 {
		return "", failure.New(sdk.INVALID_FEE_RATE)
	}
	n := new(big.Int).Mul(big.NewInt(rate.Numerator()), big.NewInt(1000))
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(n, big.NewInt(rate.Denominator()), r)
	if r.Sign() != 0 {
		return "", failure.New(sdk.INVALID_FEE_RATE)
	}
	whole, part := new(big.Int), new(big.Int)
	whole.QuoRem(q, big.NewInt(1000), part)
	fraction := strconv.FormatInt(part.Int64(), 10)
	for len(fraction) < 3 {
		fraction = "0" + fraction
	}
	return json.Number(whole.String() + "." + fraction), nil
}
func (c *Client) fundingOptions(o FundingOptions) (map[string]any, error) {
	if !o.Limits.Valid() || !o.Rate.Valid() {
		return nil, failure.New(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	comparison, e := o.Rate.Compare(o.Limits.MaximumRate())
	if e != nil || comparison > 0 {
		return nil, failure.New(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	mode := o.SpendingMode
	if mode == "" {
		mode = "automatic"
	}
	if mode != "automatic" && mode != "v2" && mode != "v3" {
		return nil, bad()
	}
	change, e := c.address(o.Change)
	if e != nil {
		return nil, e
	}
	rate, e := walletRateToken(o.Rate)
	if e != nil {
		return nil, e
	}
	params := map[string]any{"changeAddress": change, "fee_rate": rate, "add_inputs": o.AddInputs, "lockUnspents": false, "replaceable": false, "spending_mode": mode}
	if o.ChangePosition != nil {
		if *o.ChangePosition > 1000 {
			return nil, bad()
		}
		params["changePosition"] = *o.ChangePosition
	}
	return params, nil
}

type FundedTransaction struct {
	Transaction    Transaction
	Fee            amounts.Amount
	ChangePosition int64
}
type SigningResult struct {
	Transaction Transaction
	Complete    bool
}

func (c *Client) Fund(ctx context.Context, raw []byte, o FundingOptions) (FundedTransaction, error) {
	if e := c.check(); e != nil {
		return FundedTransaction{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return FundedTransaction{}, e
	}
	options, e := c.fundingOptions(o)
	if e != nil {
		return FundedTransaction{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, o.SpendingMode == "v3"); e != nil {
		return FundedTransaction{}, e
	}
	original, e := c.Decode(ctx, raw)
	if e != nil {
		return FundedTransaction{}, e
	}
	return operation(ctx, c, "fundrawtransaction", []any{hex.EncodeToString(raw), options}, o.OperationID, "fund", map[string]any{"raw": hex.EncodeToString(raw), "change": o.Change.String()}, func(value any) (FundedTransaction, error) {
		text, e := rpc.StringField(value, "hex")
		if e != nil {
			return FundedTransaction{}, e
		}
		bytes, e := rpc.HexBytes(text, MaxRawBytes)
		if e != nil {
			return FundedTransaction{}, e
		}
		tx, e := Decode(bytes, Limits{MaximumBytes: MaxRawBytes, MaximumInputs: 100000, MaximumOutputs: 100000})
		if e != nil {
			return FundedTransaction{}, e
		}
		feeValue, e := rpc.FieldValue(value, "fee")
		if e != nil {
			return FundedTransaction{}, e
		}
		token, e := rpcNumber(feeValue)
		if e != nil {
			return FundedTransaction{}, e
		}
		fee, e := amounts.FromRPC(token)
		if e != nil {
			return FundedTransaction{}, e
		}
		position, e := rpc.IntegerField(value, "changepos")
		if e != nil || position < -1 || position >= int64(len(tx.Outputs())) {
			return FundedTransaction{}, bad()
		}
		if o.ChangePosition != nil && position != -1 && position != int64(*o.ChangePosition) {
			return FundedTransaction{}, bad()
		}
		if position >= 0 && !bytesEqual(tx.Outputs()[position].Script(), o.Change.ScriptPubKey()) {
			return FundedTransaction{}, bad()
		}
		recipients := make([]Recipient, 0, len(original.Outputs()))
		for _, output := range original.Outputs() {
			script, _ := addresses.NewScriptPubKey(output.Script())
			address, e := script.Address(c.rpc.Endpoint().Network())
			if e != nil {
				return FundedTransaction{}, e
			}
			r, e := NewRecipient(address, output.Amount())
			if e != nil {
				return FundedTransaction{}, e
			}
			recipients = append(recipients, r)
		}
		if !sameRecipients(tx.Outputs(), recipients, position) {
			return FundedTransaction{}, bad()
		}
		for _, before := range original.Inputs() {
			found := false
			for _, after := range tx.Inputs() {
				found = found || before.EqualIdentity(after)
			}
			if !found {
				return FundedTransaction{}, bad()
			}
		}
		if !o.AddInputs && !sameInputs(tx.Inputs(), original.Inputs()) || tx.Version() != original.Version() || tx.Locktime() != original.Locktime() {
			return FundedTransaction{}, bad()
		}
		balance, _, e := c.accounting(ctx, tx, o.Limits)
		if e != nil {
			return FundedTransaction{}, e
		}
		if balance.Fee() != fee {
			return FundedTransaction{}, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
		}
		return FundedTransaction{tx, fee, position}, nil
	})
}
func bytesEqual(a, b []byte) bool { return bytes.Equal(a, b) }
func (c *Client) Sign(ctx context.Context, raw []byte, o FinancialOptions) (SigningResult, error) {
	if e := c.check(); e != nil {
		return SigningResult{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return SigningResult{}, e
	}
	original, e := c.Decode(ctx, raw)
	if e != nil {
		return SigningResult{}, e
	}
	_, spent, e := c.accounting(ctx, original, o.Limits)
	if e != nil {
		return SigningResult{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, usesMercaWeave(original, spent)); e != nil {
		return SigningResult{}, e
	}
	return operation(ctx, c, "signrawtransactionwithwallet", []any{hex.EncodeToString(raw)}, o.OperationID, "sign", map[string]any{"raw": hex.EncodeToString(raw)}, func(value any) (SigningResult, error) {
		text, e := rpc.StringField(value, "hex")
		if e != nil {
			return SigningResult{}, e
		}
		signed, e := rpc.HexBytes(text, MaxRawBytes)
		if e != nil {
			return SigningResult{}, e
		}
		tx, e := Decode(signed, Limits{MaximumBytes: MaxRawBytes, MaximumInputs: 100000, MaximumOutputs: 100000})
		if e != nil {
			return SigningResult{}, e
		}
		complete, e := rpc.BooleanField(value, "complete")
		if e != nil {
			return SigningResult{Transaction: tx}, e
		}
		result := SigningResult{tx, complete}
		if tx.ID() != original.ID() || !sameInputs(tx.Inputs(), original.Inputs()) || !sameOutputs(tx.Outputs(), original.Outputs()) || tx.Version() != original.Version() || tx.Locktime() != original.Locktime() {
			return result, bad()
		}
		balance, e := balanceFromSpent(tx, spent)
		if e != nil {
			return result, e
		}
		if e = o.Limits.Validate(balance.Fee(), tx.Metrics().Serialized()); e != nil {
			return result, e
		}
		return result, nil
	})
}
func (c *Client) TestAcceptance(ctx context.Context, raw []byte, limits amounts.FeeLimits) (map[string]any, error) {
	tx, e := c.Decode(ctx, raw)
	if e != nil {
		return nil, e
	}
	balance, _, e := c.accounting(ctx, tx, limits)
	if e != nil {
		return nil, e
	}
	value, e := c.controlled(ctx, "testmempoolaccept", []any{[]any{hex.EncodeToString(raw)}})
	if e != nil {
		return nil, e
	}
	rows, ok := value.([]any)
	if !ok || len(rows) != 1 {
		return nil, bad()
	}
	item, e := rpc.Object(rows[0])
	if e != nil {
		return nil, e
	}
	hash, e := rpc.HashIdentifier(item["txid"])
	if e != nil || hash != Hash256(tx.ID()) {
		return nil, failure.New(sdk.INVALID_HASH)
	}
	allowed, e := rpc.BooleanField(item, "allowed")
	if e != nil {
		return nil, e
	}
	if allowed {
		hash, e = rpc.HashIdentifier(item["wtxid"])
		if e != nil || hash != Hash256(tx.WitnessID()) {
			return nil, failure.New(sdk.INVALID_HASH)
		}
		fees, e := rpc.Object(item["fees"])
		if e != nil {
			return nil, e
		}
		token, e := rpcNumber(fees["base"])
		if e != nil {
			return nil, e
		}
		fee, e := amounts.FromRPC(token)
		if e != nil {
			return nil, e
		}
		size, e := rpc.IntegerField(item, "fee_size")
		if e != nil || size < tx.Metrics().Serialized() || fee != balance.Fee() {
			return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
		}
		if e = limits.Validate(fee, size); e != nil {
			return nil, e
		}
	}
	return item, nil
}
func (c *Client) Broadcast(ctx context.Context, raw []byte, o FinancialOptions) (TransactionID, error) {
	if e := c.check(); e != nil {
		return TransactionID{}, e
	}
	if e := authorize(o.Authorize); e != nil {
		return TransactionID{}, e
	}
	tx, e := c.Decode(ctx, raw)
	if e != nil {
		return TransactionID{}, e
	}
	spent, e := c.SpentOutputs(ctx, tx)
	if e != nil {
		return TransactionID{}, e
	}
	if _, e = RequireWalletReady(ctx, c.rpc, usesMercaWeave(tx, spent)); e != nil {
		return TransactionID{}, e
	}
	acceptance, e := c.TestAcceptance(ctx, raw, o.Limits)
	if e != nil {
		return TransactionID{}, e
	}
	if acceptance["allowed"] != true {
		return TransactionID{}, failure.New(sdk.TRANSACTION_POLICY_REJECTED)
	}
	outputs := make([]any, len(tx.Outputs()))
	for i, output := range tx.Outputs() {
		outputs[i] = map[string]any{"index": output.Index(), "units": output.Amount().Units(), "script": hex.EncodeToString(output.Script())}
	}
	evidence := map[string]any{"raw": hex.EncodeToString(raw), "txid": tx.ID().String(), "wtxid": tx.WitnessID().String(), "outputs": outputs}
	return operation(ctx, c, "sendrawtransaction", []any{hex.EncodeToString(raw)}, o.OperationID, "broadcast", evidence, func(value any) (TransactionID, error) {
		hash, e := rpc.HashIdentifier(value)
		if e != nil || hash != Hash256(tx.ID()) {
			return TransactionID{}, failure.New(sdk.INVALID_HASH)
		}
		return TransactionID(hash), nil
	})
}
func (c *Client) Reconcile(ctx context.Context, operationID string) (State, error) {
	if e := c.check(); e != nil {
		return Unknown, e
	}
	release, e := c.journal.retain()
	if e != nil {
		return Unknown, e
	}
	defer release()
	record, e := c.journal.evidenceHeld(ctx, operationID)
	if e != nil {
		return Unknown, e
	}
	if record == nil || record.Kind != "broadcast" {
		return Unknown, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	expected, e := canonical.Encode(c.scope(), 1<<20)
	if e != nil {
		return Unknown, e
	}
	actual, e := canonical.Encode(record.payload["scope"], 1<<20)
	if e != nil || !bytes.Equal(actual, expected) {
		return Unknown, failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	hash, e := rpc.HashIdentifier(record.payload["txid"])
	if e != nil {
		return Unknown, e
	}
	txid := TransactionID(hash)
	value, e := c.rpc.Call(ctx, "getrawmempool", nil)
	if e != nil {
		return Unknown, e
	}
	rows, ok := value.([]any)
	if !ok {
		return Unknown, bad()
	}
	for _, v := range rows {
		if v == txid.String() {
			if e = c.journal.reconcileBroadcastHeld(ctx, operationID); e != nil {
				return Unknown, e
			}
			return MempoolObserved, nil
		}
	}
	wallet, e := c.WalletTransaction(ctx, txid)
	if e != nil {
		var typed *sdk.Error
		if errors.As(e, &typed) {
			code, present := typed.CoreRPCCode()
			if present && (code == -5 || code == -18 || code == -19) {
				return Unknown, nil
			}
		}
		return Unknown, e
	}
	if wallet.Confirmations < 0 {
		return Conflicted, nil
	}
	if wallet.Confirmations > 0 {
		if e = c.journal.reconcileBroadcastHeld(ctx, operationID); e != nil {
			return Unknown, e
		}
		return Confirmed, nil
	}
	return Unknown, nil
}
