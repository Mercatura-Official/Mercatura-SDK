// SPDX-License-Identifier: MIT
// Package blockchain provides source-aware Core observations. Connectivity,
// confirmations and syntax never independently establish spending authorization.
package blockchain

import (
	"context"
	"encoding/json"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/jsonvalue"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math/big"
)

func invalid() error { return failure.New(sdk.INVALID_RESPONSE_FIELD) }
func height(n int64) error {
	if n < 0 || n > 2147483647 {
		return failure.New(sdk.INVALID_BLOCK_HEIGHT)
	}
	return nil
}
func copied(value any) any { return jsonvalue.Copy(value) }

// ChainObservation is a caller-owned bounded snapshot, not an atomic node view.
type ChainObservation struct {
	observed                         bool
	BestBlockHash                    id.BlockHash
	Height, Headers                  int64
	InitialBlockDownload             bool
	VerificationProgress, Difficulty rpc.ExactNumber
	Chainwork                        id.Hash256
	Pruned                           bool
	PruneHeight                      *int64
}

func (o ChainObservation) Synchronized() bool {
	return o.observed && !o.InitialBlockDownload && o.Height == o.Headers
}

// ConfirmationObservation explicitly records multi-call chain anchoring; Atomic
// remains false. Ordinary confirmation policy is not a guarantee of finality.
type ConfirmationObservation struct {
	BlockHash     id.BlockHash
	BlockHeight   int64
	TipHash       id.BlockHash
	TipHeight     int64
	Active        bool
	Confirmations int64
	Source        string
	Atomic        bool
}
type HistoricalAvailability string

const (
	Pruned        HistoricalAvailability = "PRUNED"
	NotDownloaded HistoricalAvailability = "NOT_DOWNLOADED"
	Unknown       HistoricalAvailability = "UNKNOWN"
	BodyExpected  HistoricalAvailability = "BODY_EXPECTED"
)

type DecodedBlock struct {
	Hash                  id.BlockHash
	Height, Confirmations int64
	transactions          []any
	additional            map[string]any
}

func (b DecodedBlock) Transactions() []any {
	if b.transactions == nil {
		return nil
	}
	return copied(b.transactions).([]any)
}
func (b DecodedBlock) AdditionalFields() map[string]any {
	if b.additional == nil {
		return nil
	}
	return copied(b.additional).(map[string]any)
}
func ParseDecodedBlock(value any) (DecodedBlock, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return DecodedBlock{}, e
	}
	hash, e := rpc.HashIdentifier(o["hash"])
	if e != nil {
		return DecodedBlock{}, e
	}
	h, e := rpc.IntegerField(o, "height")
	if e != nil {
		return DecodedBlock{}, e
	}
	if e = height(h); e != nil {
		return DecodedBlock{}, e
	}
	confirmations, e := rpc.IntegerField(o, "confirmations")
	if e != nil {
		return DecodedBlock{}, e
	}
	transactions, e := rpc.ArrayField(o, "tx")
	if e != nil {
		return DecodedBlock{}, e
	}
	for _, tx := range transactions {
		switch v := tx.(type) {
		case string:
			if _, e := rpc.HashIdentifier(v); e != nil {
				return DecodedBlock{}, e
			}
		case map[string]any:
			if _, e := rpc.HashIdentifier(v["txid"]); e != nil {
				return DecodedBlock{}, e
			}
		default:
			return DecodedBlock{}, invalid()
		}
	}
	additional := copied(o).(map[string]any)
	for _, k := range []string{"hash", "height", "confirmations", "tx"} {
		delete(additional, k)
	}
	return DecodedBlock{id.BlockHash(hash), h, confirmations, copied(transactions).([]any), additional}, nil
}

type EmissionInfo struct {
	Height         int64
	BestBlockHash  id.BlockHash
	Phase          string
	CurrentSubsidy *amounts.Amount
	NextHeight     int64
	NextSubsidy    amounts.Amount
	additional     map[string]any
}

func (e EmissionInfo) AdditionalFields() map[string]any {
	if e.additional == nil {
		return nil
	}
	return copied(e.additional).(map[string]any)
}
func ParseEmissionInfo(value any) (EmissionInfo, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return EmissionInfo{}, e
	}
	h, e := rpc.IntegerField(o, "height")
	if e != nil {
		return EmissionInfo{}, e
	}
	if e = height(h); e != nil {
		return EmissionInfo{}, e
	}
	current, e := rpc.Object(o["current"])
	if e != nil {
		return EmissionInfo{}, e
	}
	next, e := rpc.Object(o["next"])
	if e != nil {
		return EmissionInfo{}, e
	}
	phase, e := rpc.StringField(o, "phase")
	if e != nil || phase != "genesis" && phase != "bootstrap" && phase != "adaptive" {
		return EmissionInfo{}, invalid()
	}
	nh, e := rpc.IntegerField(next, "height")
	if e != nil || nh != h+1 || height(nh) != nil {
		return EmissionInfo{}, invalid()
	}
	hash, e := rpc.HashIdentifier(o["bestblockhash"])
	if e != nil {
		return EmissionInfo{}, e
	}
	var subsidy *amounts.Amount
	if _, ok := current["subsidy"]; ok {
		n, e := rpc.IntegerField(current, "subsidy")
		if e != nil {
			return EmissionInfo{}, e
		}
		a, e := amounts.New(n)
		if e != nil {
			return EmissionInfo{}, e
		}
		subsidy = &a
	}
	n, e := rpc.IntegerField(next, "subsidy")
	if e != nil {
		return EmissionInfo{}, e
	}
	amount, e := amounts.New(n)
	if e != nil {
		return EmissionInfo{}, e
	}
	return EmissionInfo{h, id.BlockHash(hash), phase, subsidy, nh, amount, copied(o).(map[string]any)}, nil
}

// Client requires an explicitly selected root RPC client and starts no workers.
// Its zero value is invalid. It borrows the RPC client; Close belongs to its owner.
type Client struct {
	rpc   *rpc.Client
	typed *rpc.TypedClient
}

func New(client *rpc.Client) (*Client, error) {
	if client == nil || client.Endpoint().Wallet() != "" || client.State() == rpc.Closed {
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	typed, e := rpc.NewTyped(client)
	if e != nil {
		return nil, e
	}
	return &Client{client, typed}, nil
}
func (c *Client) check() error {
	if c == nil || c.rpc == nil {
		return failure.New(sdk.INVALID_CONFIGURATION)
	}
	return nil
}
func (c *Client) Info(ctx context.Context) (rpc.ChainInfo, error) {
	if e := c.check(); e != nil {
		return rpc.ChainInfo{}, e
	}
	return c.typed.ChainInfo(ctx)
}
func (c *Client) Height(ctx context.Context) (int64, error) {
	if e := c.check(); e != nil {
		return 0, e
	}
	v, e := c.rpc.Call(ctx, "getblockcount", nil)
	if e != nil {
		return 0, e
	}
	n, ok := v.(json.Number)
	if !ok {
		return 0, invalid()
	}
	heightValue, e := n.Int64()
	if e != nil {
		return 0, invalid()
	}
	return heightValue, height(heightValue)
}
func (c *Client) BestBlockHash(ctx context.Context) (id.BlockHash, error) {
	if e := c.check(); e != nil {
		return id.BlockHash{}, e
	}
	v, e := c.rpc.Call(ctx, "getbestblockhash", nil)
	if e != nil {
		return id.BlockHash{}, e
	}
	h, e := rpc.HashIdentifier(v)
	return id.BlockHash(h), e
}
func (c *Client) BlockHash(ctx context.Context, h int64) (id.BlockHash, error) {
	if e := c.check(); e != nil {
		return id.BlockHash{}, e
	}
	return c.typed.BlockHash(ctx, h)
}
func (c *Client) Header(ctx context.Context, hash id.BlockHash) (rpc.BlockHeader, error) {
	if e := c.check(); e != nil {
		return rpc.BlockHeader{}, e
	}
	return c.typed.BlockHeader(ctx, hash)
}
func (c *Client) NetworkInfo(ctx context.Context) (rpc.NetworkInfo, error) {
	if e := c.check(); e != nil {
		return rpc.NetworkInfo{}, e
	}
	return c.typed.NetworkInfo(ctx)
}
func (c *Client) Observation(ctx context.Context) (ChainObservation, error) {
	info, e := c.Info(ctx)
	if e != nil {
		return ChainObservation{}, e
	}
	extra := info.AdditionalFields()
	exact := func(name string) (rpc.ExactNumber, error) {
		v, ok := extra[name].(json.Number)
		if !ok {
			return rpc.ExactNumber{}, invalid()
		}
		return rpc.NewExactNumber(v.String())
	}
	progress, e := exact("verificationprogress")
	if e != nil {
		return ChainObservation{}, e
	}
	one, _ := rpc.NewExactNumber("1")
	if progress.Sign() < 0 || progress.Compare(one) > 0 {
		return ChainObservation{}, invalid()
	}
	difficulty, e := exact("difficulty")
	if e != nil || difficulty.Sign() < 0 {
		return ChainObservation{}, invalid()
	}
	work, e := rpc.HashIdentifier(extra["chainwork"])
	if e != nil {
		return ChainObservation{}, e
	}
	var prune *int64
	if v, ok := extra["pruneheight"]; ok && v != nil {
		if !info.Pruned {
			return ChainObservation{}, invalid()
		}
		n, e := rpc.IntegerField(extra, "pruneheight")
		if e != nil || height(n) != nil {
			return ChainObservation{}, invalid()
		}
		prune = &n
	}
	return ChainObservation{true, info.BestBlockHash, info.Blocks, info.Headers, info.InitialBlockDownload, progress, difficulty, work, info.Pruned, prune}, nil
}
func (c *Client) HistoricalAvailability(ctx context.Context, h int64) (HistoricalAvailability, ChainObservation, error) {
	if e := height(h); e != nil {
		return Unknown, ChainObservation{}, e
	}
	o, e := c.Observation(ctx)
	if e != nil {
		return Unknown, o, e
	}
	state := BodyExpected
	if h > o.Height {
		state = NotDownloaded
	} else if o.Pruned && o.PruneHeight == nil {
		state = Unknown
	} else if o.Pruned && h < *o.PruneHeight {
		state = Pruned
	}
	return state, o, nil
}
func (c *Client) RawBlock(ctx context.Context, hash id.BlockHash) ([]byte, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	value, e := c.rpc.Call(ctx, "getblock", []any{hash.String(), 0})
	if e != nil {
		return nil, e
	}
	header, e := c.Header(ctx, hash)
	if e != nil {
		return nil, e
	}
	capacity, e := c.Capacity(header.Height)
	if e != nil {
		return nil, e
	}
	return rpc.HexBytes(value, capacity)
}
func (c *Client) Block(ctx context.Context, hash id.BlockHash, verbosity int) (DecodedBlock, error) {
	if e := c.check(); e != nil {
		return DecodedBlock{}, e
	}
	if verbosity < 1 || verbosity > 3 {
		return DecodedBlock{}, failure.New(sdk.INVALID_PARAMETER)
	}
	value, e := c.rpc.Call(ctx, "getblock", []any{hash.String(), verbosity})
	if e != nil {
		return DecodedBlock{}, e
	}
	block, e := ParseDecodedBlock(value)
	if e != nil {
		return DecodedBlock{}, e
	}
	if block.Hash != hash {
		return DecodedBlock{}, invalid()
	}
	return block, nil
}
func (c *Client) BlockStatistics(ctx context.Context, hash id.BlockHash, fields []string) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if len(fields) > 100 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	for _, f := range fields {
		if len(f) < 1 || len(f) > 64 {
			return nil, failure.New(sdk.INVALID_PARAMETER)
		}
	}
	value, e := c.rpc.Call(ctx, "getblockstats", []any{hash.String(), fields})
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	if _, ok := o["subsidy"]; ok {
		n, e := rpc.IntegerField(o, "subsidy")
		if e != nil {
			return nil, e
		}
		if _, e = amounts.New(n); e != nil {
			return nil, e
		}
	}
	for _, name := range []string{"totalfee", "total_out"} {
		if _, ok := o[name]; ok {
			n, e := rpc.IntegerField(o, name)
			if e != nil || n < 0 {
				return nil, invalid()
			}
		}
	}
	return copied(o).(map[string]any), nil
}
func (c *Client) Confirmations(ctx context.Context, hash id.BlockHash) (ConfirmationObservation, error) {
	before, e := c.BestBlockHash(ctx)
	if e != nil {
		return ConfirmationObservation{}, e
	}
	tip, e := c.Header(ctx, before)
	if e != nil {
		return ConfirmationObservation{}, e
	}
	block, e := c.Header(ctx, hash)
	if e != nil {
		return ConfirmationObservation{}, e
	}
	active := false
	if block.Height <= tip.Height {
		current, e := c.BlockHash(ctx, block.Height)
		if e != nil {
			return ConfirmationObservation{}, e
		}
		active = current == hash
	}
	after, e := c.BestBlockHash(ctx)
	if e != nil {
		return ConfirmationObservation{}, e
	}
	if before != after {
		return ConfirmationObservation{}, failure.New(sdk.REORGANIZATION_DETECTED)
	}
	count := int64(0)
	if active {
		count = tip.Height - block.Height + 1
	}
	return ConfirmationObservation{hash, block.Height, before, tip.Height, active, count, "core_rpc_multi_call_checked", false}, nil
}
func (c *Client) IsActive(ctx context.Context, hash id.BlockHash) (bool, error) {
	o, e := c.Confirmations(ctx, hash)
	return o.Active, e
}
func (c *Client) Difficulty(ctx context.Context) (rpc.ExactNumber, error) {
	o, e := c.Observation(ctx)
	return o.Difficulty, e
}
func (c *Client) Chainwork(ctx context.Context) (*big.Int, error) {
	o, e := c.Observation(ctx)
	if e != nil {
		return nil, e
	}
	return new(big.Int).SetBytes(o.Chainwork[:]), nil
}
func (c *Client) object(ctx context.Context, method string) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	value, e := c.rpc.Call(ctx, method, nil)
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	return copied(o).(map[string]any), nil
}
func (c *Client) Mempool(ctx context.Context) (map[string]any, error) {
	return c.object(ctx, "getmempoolinfo")
}
func (c *Client) Mining(ctx context.Context) (map[string]any, error) {
	return c.object(ctx, "getmininginfo")
}
func (c *Client) Activations(ctx context.Context) (map[string]any, error) {
	return c.object(ctx, "getdeploymentinfo")
}
func (c *Client) Emission(ctx context.Context) (EmissionInfo, error) {
	v, e := c.object(ctx, "getemissioninfo")
	if e != nil {
		return EmissionInfo{}, e
	}
	return ParseEmissionInfo(v)
}
func (c *Client) Peers(ctx context.Context) ([]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	v, e := c.rpc.Call(ctx, "getpeerinfo", nil)
	if e != nil {
		return nil, e
	}
	a, ok := v.([]any)
	if !ok {
		return nil, invalid()
	}
	for _, v := range a {
		if _, e = rpc.Object(v); e != nil {
			return nil, e
		}
	}
	return copied(a).([]any), nil
}
func (c *Client) Capacity(h int64) (int64, error) {
	if e := c.check(); e != nil {
		return 0, e
	}
	if e := height(h); e != nil {
		return 0, e
	}
	return c.rpc.Endpoint().Network().CapacityBytes(h)
}
func (c *Client) NativeActivations(h int64) (map[string]any, error) {
	if e := c.check(); e != nil {
		return nil, e
	}
	if e := height(h); e != nil {
		return nil, e
	}
	value := map[string]any{"height": json.Number(big.NewInt(h).String()), "source": "configured_network_profile"}
	for _, name := range []string{"mercahash_v2", "mercaweave", "witness_resource"} {
		active, e := c.rpc.Endpoint().Network().Activation(name, h)
		if e != nil {
			return nil, e
		}
		value[name] = active
	}
	return value, nil
}

// BlockHashes performs bounded client-side iteration with a checked anchor. It
// invents no server pagination and stops on cancellation or changed chain context.
func (c *Client) BlockHashes(ctx context.Context, start, stop int64, maximum int) ([]struct {
	Height int64
	Hash   id.BlockHash
}, error) {
	result := []struct {
		Height int64
		Hash   id.BlockHash
	}{}
	if height(start) != nil || height(stop) != nil || stop < start || maximum < 1 || maximum > 1000 || stop-start > int64(maximum) {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if start == stop {
		return result, nil
	}
	anchor, e := c.BestBlockHash(ctx)
	if e != nil {
		return nil, e
	}
	for h := start; h < stop; h++ {
		if ctx.Err() != nil {
			error, _ := sdk.New(sdk.REQUEST_CANCELLED, sdk.Options{Outcome: m.NotSubmitted, Cause: ctx.Err()})
			return nil, error
		}
		hash, e := c.BlockHash(ctx, h)
		if e != nil {
			return nil, e
		}
		tip, e := c.BestBlockHash(ctx)
		if e != nil {
			return nil, e
		}
		if tip != anchor {
			return nil, failure.New(sdk.REORGANIZATION_DETECTED)
		}
		result = append(result, struct {
			Height int64
			Hash   id.BlockHash
		}{h, hash})
	}
	return result, nil
}
