// SPDX-License-Identifier: MIT
package blockchain

import (
	"bytes"
	"context"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

type UTXOState string

const (
	Unspent      UTXOState = "UNSPENT"
	Spent        UTXOState = "SPENT"
	UnknownUTXO  UTXOState = "UNKNOWN"
	Inconsistent UTXOState = "INCONSISTENT"
)

func ObservationState(found *bool, spentEvidence bool) UTXOState {
	if found != nil && *found {
		if spentEvidence {
			return Inconsistent
		}
		return Unspent
	}
	if spentEvidence {
		return Spent
	}
	return UnknownUTXO
}
func CoinbaseMature(created, candidate int64) (bool, error) {
	if height(created) != nil || height(candidate) != nil {
		return false, failure.New(sdk.INVALID_BLOCK_HEIGHT)
	}
	return id.Confirmations(candidate - created).CandidateEligible(true), nil
}

// UTXOObservation records unknown amount/script separately from a known zero.
// A missing gettxout response does not establish that an output was spent.
type UTXOObservation struct {
	Outpoint      id.Outpoint
	State         UTXOState
	BestBlockHash id.BlockHash
	Amount        *amounts.Amount
	Confirmations *int64
	Coinbase      *bool
	Script        *addresses.ScriptPubKey
	Source        string
}

func (o UTXOObservation) Mature() *bool {
	if o.State != Unspent || o.Coinbase == nil {
		return nil
	}
	mature := false
	if !*o.Coinbase {
		mature = true
	} else if o.Confirmations != nil {
		mature = id.Confirmations(*o.Confirmations).CandidateEligible(true)
	} else {
		return nil
	}
	return &mature
}

type WalletUTXO struct {
	Outpoint                  id.Outpoint
	Amount                    amounts.Amount
	Confirmations             int64
	Script                    addresses.ScriptPubKey
	Spendable, Solvable, Safe bool
	Observation               UTXOObservation
	Locked, WalletEligible    bool
	additional                map[string]any
}

func (w WalletUTXO) Eligible() bool {
	mature := w.Observation.Mature()
	return w.WalletEligible && !w.Locked && w.Spendable && w.Solvable && w.Safe && w.Observation.State == Unspent && mature != nil && *mature
}
func (w WalletUTXO) AdditionalFields() map[string]any {
	if w.additional == nil {
		return nil
	}
	return copied(w.additional).(map[string]any)
}

type WalletCandidates struct {
	Outputs        []WalletUTXO
	Complete       bool
	MaximumOutputs int
}

// UTXOOptions limits a single current observation, not lifetime financial history.
// Zero selects minimum1/maximum9999999 confirmations and100outputs.
type UTXOOptions struct {
	MinimumConfirmations, MaximumConfirmations *int64
	MaximumOutputs                             int
	IncludeImmature, EligibleOnly              bool
	Addresses                                  []addresses.Address
}
type UTXOClient struct {
	rpc   *rpc.Client
	typed *rpc.TypedClient
}

func NewUTXO(client *rpc.Client) (*UTXOClient, error) {
	typed, e := rpc.NewTyped(client)
	if e != nil {
		return nil, e
	}
	return &UTXOClient{client, typed}, nil
}
func (c *UTXOClient) check() error {
	if c == nil || c.rpc == nil || c.typed == nil {
		return failure.New(sdk.INVALID_CONFIGURATION)
	}
	return nil
}
func (c *UTXOClient) Lookup(ctx context.Context, point id.Outpoint, includeMempool bool) (UTXOObservation, error) {
	if e := c.check(); e != nil {
		return UTXOObservation{}, e
	}
	info, e := c.typed.TxOut(ctx, point, includeMempool)
	if e != nil {
		return UTXOObservation{}, e
	}
	if info == nil {
		value, e := c.rpc.Call(ctx, "getbestblockhash", nil)
		if e != nil {
			return UTXOObservation{}, e
		}
		hash, e := rpc.HashIdentifier(value)
		if e != nil {
			return UTXOObservation{}, e
		}
		return UTXOObservation{Outpoint: point, State: UnknownUTXO, BestBlockHash: id.BlockHash(hash), Source: "core_gettxout"}, nil
	}
	raw, e := rpc.HexBytes(info.ScriptPubKey()["hex"], 16777216)
	if e != nil {
		return UTXOObservation{}, e
	}
	script, e := addresses.NewScriptPubKey(raw)
	if e != nil {
		return UTXOObservation{}, e
	}
	amount, confirmations, coinbase := info.Amount, info.Confirmations, info.Coinbase
	return UTXOObservation{point, Unspent, info.BestBlock, &amount, &confirmations, &coinbase, &script, "core_gettxout"}, nil
}
func (c *UTXOClient) WalletLocks(ctx context.Context) ([]id.Outpoint, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if c.rpc.Endpoint().Wallet() == "" {
		return nil, failure.New(sdk.WALLET_REQUIRED)
	}
	value, e := c.rpc.Call(ctx, "listlockunspent", nil)
	if e != nil {
		return nil, e
	}
	rows, ok := value.([]any)
	if !ok || len(rows) > 1000 {
		return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	result := make([]id.Outpoint, 0, len(rows))
	seen := map[id.Outpoint]bool{}
	for _, row := range rows {
		point, e := parsePoint(row)
		if e != nil {
			return nil, e
		}
		if seen[point] {
			return nil, invalid()
		}
		seen[point] = true
		result = append(result, point)
	}
	return result, nil
}
func parsePoint(value any) (id.Outpoint, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return id.Outpoint{}, e
	}
	hash, e := rpc.HashIdentifier(o["txid"])
	if e != nil {
		return id.Outpoint{}, e
	}
	index, e := rpc.UnsignedField(o, "vout")
	if e != nil || index > 4294967295 {
		return id.Outpoint{}, failure.New(sdk.INVALID_OUTPOINT)
	}
	return id.Outpoint{Transaction: id.TransactionID(hash), Index: uint32(index)}, nil
}
func (c *UTXOClient) candidates(ctx context.Context, options UTXOOptions, requireComplete bool) (WalletCandidates, error) {
	if e := c.check(); e != nil {
		return WalletCandidates{}, e
	}
	if c.rpc.Endpoint().Wallet() == "" {
		return WalletCandidates{}, failure.New(sdk.WALLET_REQUIRED)
	}
	minConfirm, maxConfirm := int64(1), int64(9999999)
	if options.MinimumConfirmations != nil {
		minConfirm = *options.MinimumConfirmations
	}
	if options.MaximumConfirmations != nil {
		maxConfirm = *options.MaximumConfirmations
	}
	maximum := options.MaximumOutputs
	if maximum == 0 {
		maximum = 100
	}
	if height(minConfirm) != nil || height(maxConfirm) != nil || maxConfirm < minConfirm || maximum < 1 || maximum > 1000 || len(options.Addresses) > 1000 {
		return WalletCandidates{}, failure.New(sdk.INVALID_PARAMETER)
	}
	texts := []string{}
	seenAddress := map[string]bool{}
	for _, a := range options.Addresses {
		if !a.Valid() || !a.Network().Equal(c.rpc.Endpoint().Network()) || seenAddress[a.String()] {
			return WalletCandidates{}, failure.New(sdk.INVALID_ADDRESS)
		}
		texts = append(texts, a.String())
		seenAddress[a.String()] = true
	}
	value, e := c.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return WalletCandidates{}, e
	}
	before, e := rpc.HashIdentifier(value)
	if e != nil {
		return WalletCandidates{}, e
	}
	locks, e := c.WalletLocks(ctx)
	if e != nil {
		return WalletCandidates{}, e
	}
	locked := map[id.Outpoint]bool{}
	for _, point := range locks {
		locked[point] = true
	}
	query := func(immature bool) ([]any, error) {
		value, e := c.rpc.Call(ctx, "listunspent", []any{minConfirm, maxConfirm, texts, true, map[string]any{"maximumCount": maximum + 1, "include_immature_coinbase": immature}})
		if e != nil {
			return nil, e
		}
		rows, ok := value.([]any)
		if !ok || len(rows) > maximum+1 {
			return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		return rows, nil
	}
	values, e := query(options.IncludeImmature)
	if e != nil {
		return WalletCandidates{}, e
	}
	more := len(values) > maximum
	if more && requireComplete {
		return WalletCandidates{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	values = values[:min(len(values), maximum)]
	selection := values
	if options.IncludeImmature {
		selection, e = query(false)
		if e != nil {
			return WalletCandidates{}, e
		}
		more = more || len(selection) > maximum
		if more && requireComplete {
			return WalletCandidates{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		selection = selection[:min(len(selection), maximum)]
	}
	selected := map[id.Outpoint]bool{}
	for _, row := range selection {
		point, e := parsePoint(row)
		if e != nil {
			return WalletCandidates{}, e
		}
		selected[point] = true
	}
	seen := map[id.Outpoint]bool{}
	result := make([]WalletUTXO, 0, len(values))
	for _, value := range values {
		o, e := rpc.Object(value)
		if e != nil {
			return WalletCandidates{}, e
		}
		point, e := parsePoint(o)
		if e != nil {
			return WalletCandidates{}, e
		}
		if seen[point] {
			return WalletCandidates{}, invalid()
		}
		seen[point] = true
		observation, e := c.Lookup(ctx, point, true)
		if e != nil {
			return WalletCandidates{}, e
		}
		n, ok := o["amount"].(json.Number)
		if !ok {
			return WalletCandidates{}, invalid()
		}
		amount, e := amounts.FromRPC(n.String())
		if e != nil {
			return WalletCandidates{}, e
		}
		confirmations, e := rpc.IntegerField(o, "confirmations")
		if e != nil || confirmations < minConfirm || confirmations > maxConfirm {
			return WalletCandidates{}, invalid()
		}
		raw, e := rpc.HexBytes(o["scriptPubKey"], 16777216)
		if e != nil {
			return WalletCandidates{}, e
		}
		script, e := addresses.NewScriptPubKey(raw)
		if e != nil {
			return WalletCandidates{}, e
		}
		if observation.State == Unspent && (observation.Amount == nil || *observation.Amount != amount || observation.Confirmations == nil || *observation.Confirmations != confirmations || observation.Script == nil || !bytes.Equal(observation.Script.Raw(), raw)) {
			return WalletCandidates{}, invalid()
		}
		spendable, e := rpc.BooleanField(o, "spendable")
		if e != nil {
			return WalletCandidates{}, e
		}
		solvable, e := rpc.BooleanField(o, "solvable")
		if e != nil {
			return WalletCandidates{}, e
		}
		safe, e := rpc.BooleanField(o, "safe")
		if e != nil {
			return WalletCandidates{}, e
		}
		additional := copied(o).(map[string]any)
		for _, key := range []string{"txid", "vout", "amount", "confirmations", "scriptPubKey", "spendable", "solvable", "safe"} {
			delete(additional, key)
		}
		entry := WalletUTXO{point, amount, confirmations, script, spendable, solvable, safe, observation, locked[point], selected[point], additional}
		if !options.EligibleOnly || entry.Eligible() {
			result = append(result, entry)
		}
	}
	value, e = c.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return WalletCandidates{}, e
	}
	after, e := rpc.HashIdentifier(value)
	if e != nil {
		return WalletCandidates{}, e
	}
	if before != after {
		return WalletCandidates{}, failure.New(sdk.REORGANIZATION_DETECTED)
	}
	for _, entry := range result {
		if entry.Observation.BestBlockHash != id.BlockHash(before) {
			return WalletCandidates{}, failure.New(sdk.REORGANIZATION_DETECTED)
		}
	}
	return WalletCandidates{result, !more, maximum}, nil
}
func (c *UTXOClient) WalletCandidates(ctx context.Context, options UTXOOptions) (WalletCandidates, error) {
	return c.candidates(ctx, options, false)
}
func (c *UTXOClient) WalletUnspent(ctx context.Context, options UTXOOptions) ([]WalletUTXO, error) {
	v, e := c.candidates(ctx, options, true)
	return v.Outputs, e
}
func (c *UTXOClient) SetInfo(ctx context.Context) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	value, e := c.rpc.Call(ctx, "gettxoutsetinfo", nil)
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	h, e := rpc.IntegerField(o, "height")
	if e != nil || h < 0 {
		return nil, invalid()
	}
	count, e := rpc.IntegerField(o, "txouts")
	if e != nil || count < 0 {
		return nil, invalid()
	}
	if _, e = rpc.HashIdentifier(o["bestblock"]); e != nil {
		return nil, e
	}
	return copied(o).(map[string]any), nil
}
func (c *UTXOClient) ScanAddresses(ctx context.Context, values []addresses.Address, authorize bool, maximumOutputs int) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if !authorize || len(values) < 1 || len(values) > 1000 || maximumOutputs < 1 || maximumOutputs > 1000 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	descriptors := make([]any, len(values))
	for i, a := range values {
		if !a.Valid() || !a.Network().Equal(c.rpc.Endpoint().Network()) {
			return nil, failure.New(sdk.INVALID_ADDRESS)
		}
		descriptors[i] = map[string]any{"desc": "addr(" + a.String() + ")"}
	}
	value, e := c.rpc.Administrative(ctx, rpc.Request{Method: "scantxoutset", Parameters: []any{"start", descriptors}}, true)
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil || o["success"] != true {
		return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	h, e := rpc.IntegerField(o, "height")
	if e != nil || h < 0 {
		return nil, invalid()
	}
	if _, e = rpc.HashIdentifier(o["bestblock"]); e != nil {
		return nil, e
	}
	rows, e := rpc.ArrayField(o, "unspents")
	if e != nil || len(rows) > maximumOutputs {
		return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for _, row := range rows {
		if _, e = parsePoint(row); e != nil {
			return nil, e
		}
		o, e := rpc.Object(row)
		if e != nil {
			return nil, e
		}
		n, ok := o["amount"].(json.Number)
		if !ok {
			return nil, invalid()
		}
		if _, e = amounts.FromRPC(n.String()); e != nil {
			return nil, e
		}
	}
	return copied(o).(map[string]any), nil
}
func (c *UTXOClient) ScanStatus(ctx context.Context) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	value, e := c.rpc.Administrative(ctx, rpc.Request{Method: "scantxoutset", Parameters: []any{"status"}}, true)
	if e != nil || value == nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	n, e := rpc.IntegerField(o, "progress")
	if e != nil || n < 0 || n > 100 {
		return nil, invalid()
	}
	return copied(o).(map[string]any), nil
}
func (c *UTXOClient) AbortScan(ctx context.Context, authorize bool) (bool, error) {
	if e := c.check(); e != nil {
		return false, e
	}
	if !authorize {
		return false, failure.New(sdk.INVALID_PARAMETER)
	}
	value, e := c.rpc.Administrative(ctx, rpc.Request{Method: "scantxoutset", Parameters: []any{"abort"}}, true)
	if e != nil {
		return false, e
	}
	result, ok := value.(bool)
	if !ok {
		return false, invalid()
	}
	return result, nil
}
func ObservedTotal(values []WalletUTXO) (amounts.Amount, error) {
	if len(values) > 1000 {
		return amounts.Amount{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	amountsList := make([]amounts.Amount, len(values))
	for i, v := range values {
		if v.Observation.State != Unspent {
			return amounts.Amount{}, failure.New(sdk.MISSING_PREVOUT)
		}
		amountsList[i] = v.Amount
	}
	return amounts.CheckedTotal(amountsList, 1000)
}
