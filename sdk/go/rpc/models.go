// SPDX-License-Identifier: MIT
package rpc

import (
	"context"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"strconv"
	"strings"
)

// Field preserves absence and null independently from a value's zero value.
type Field[T any] struct {
	Present, Null bool
	Value         T
}

func Object(value any) (map[string]any, error) {
	v, ok := value.(map[string]any)
	if !ok {
		return nil, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return v, nil
}
func FieldValue(value any, name string) (any, error) {
	v, e := Object(value)
	if e != nil {
		return nil, e
	}
	field, ok := v[name]
	if !ok {
		return nil, failure(sdk.MISSING_RESPONSE_FIELD, m.Ambiguous)
	}
	return field, nil
}
func StringField(value any, name string) (string, error) {
	v, e := FieldValue(value, name)
	if e != nil {
		return "", e
	}
	s, ok := v.(string)
	if !ok {
		return "", failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return s, nil
}
func IntegerField(value any, name string) (int64, error) {
	v, e := FieldValue(value, name)
	if e != nil {
		return 0, e
	}
	n, ok := integer(v)
	if !ok {
		return 0, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return n, nil
}
func UnsignedField(value any, name string) (uint64, error) {
	v, e := FieldValue(value, name)
	if e != nil {
		return 0, e
	}
	n, ok := v.(json.Number)
	if !ok {
		return 0, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	number, err := strconv.ParseUint(n.String(), 10, 64)
	if err != nil {
		return 0, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return number, nil
}
func BooleanField(value any, name string) (bool, error) {
	v, e := FieldValue(value, name)
	if e != nil {
		return false, e
	}
	n, ok := v.(bool)
	if !ok {
		return false, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return n, nil
}
func ArrayField(value any, name string) ([]any, error) {
	v, e := FieldValue(value, name)
	if e != nil {
		return nil, e
	}
	n, ok := v.([]any)
	if !ok {
		return nil, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return n, nil
}

// HashIdentifier explicitly normalizes RPC hexadecimal input to canonical display
// order. Strict identifier constructors remain separate at public interchange boundaries.
func HashIdentifier(value any) (id.Hash256, error) {
	s, ok := value.(string)
	if !ok {
		return id.Hash256{}, failure(sdk.INVALID_HASH, m.Ambiguous)
	}
	return id.ParseHash256(strings.ToLower(s))
}
func HexBytes(value any, maximum int64) ([]byte, error) {
	s, ok := value.(string)
	if !ok || maximum < 0 || maximum > 1073741824 || int64(len(s)) > 2*maximum || len(s)%2 != 0 {
		return nil, failure(sdk.INVALID_ENCODING, m.Ambiguous)
	}
	raw, e := hex.DecodeString(s)
	if e != nil {
		return nil, failure(sdk.INVALID_ENCODING, m.Ambiguous)
	}
	return raw, nil
}
func amountValue(v any) (amounts.Amount, error) {
	switch n := v.(type) {
	case json.Number:
		return amounts.FromRPC(n.String())
	case string:
		return amounts.FromRPC(n)
	}
	return amounts.Amount{}, failure(sdk.INVALID_AMOUNT, m.Ambiguous)
}
func signedValue(v any) (amounts.SignedAmount, error) {
	switch n := v.(type) {
	case json.Number:
		return amounts.SignedFromRPC(n.String())
	case string:
		return amounts.SignedFromRPC(n)
	}
	return amounts.SignedAmount{}, failure(sdk.INVALID_AMOUNT, m.Ambiguous)
}
func extras(o map[string]any, known ...string) map[string]any {
	v := clone(o).(map[string]any)
	for _, name := range known {
		delete(v, name)
	}
	return v
}

// ChainInfo is a caller-owned observation, not wallet financial authorization.
type ChainInfo struct {
	Chain                        string
	Blocks, Headers              int64
	BestBlockHash                id.BlockHash
	InitialBlockDownload, Pruned bool
	additional                   map[string]any
}

func (c ChainInfo) AdditionalFields() map[string]any {
	if c.additional == nil {
		return nil
	}
	return clone(c.additional).(map[string]any)
}
func ParseChainInfo(value any) (ChainInfo, error) {
	o, e := Object(value)
	if e != nil {
		return ChainInfo{}, e
	}
	chain, e := StringField(o, "chain")
	if e != nil {
		return ChainInfo{}, e
	}
	if chain != "main" && chain != "test" && chain != "signet" && chain != "regtest" {
		return ChainInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	blocks, e := IntegerField(o, "blocks")
	if e != nil {
		return ChainInfo{}, e
	}
	if blocks < 0 {
		return ChainInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	headers, e := IntegerField(o, "headers")
	if e != nil {
		return ChainInfo{}, e
	}
	if headers < 0 {
		return ChainInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	hashValue, e := FieldValue(o, "bestblockhash")
	if e != nil {
		return ChainInfo{}, e
	}
	hash, e := HashIdentifier(hashValue)
	if e != nil {
		return ChainInfo{}, e
	}
	ibd, e := BooleanField(o, "initialblockdownload")
	if e != nil {
		return ChainInfo{}, e
	}
	pruned, e := BooleanField(o, "pruned")
	if e != nil {
		return ChainInfo{}, e
	}
	return ChainInfo{chain, blocks, headers, id.BlockHash(hash), ibd, pruned, extras(o, "chain", "blocks", "headers", "bestblockhash", "initialblockdownload", "pruned")}, nil
}

type NetworkInfo struct {
	Version         int64
	Subversion      string
	ProtocolVersion int64
	NetworkActive   bool
	Connections     int64
	additional      map[string]any
}

func (n NetworkInfo) AdditionalFields() map[string]any {
	if n.additional == nil {
		return nil
	}
	return clone(n.additional).(map[string]any)
}
func ParseNetworkInfo(value any) (NetworkInfo, error) {
	o, e := Object(value)
	if e != nil {
		return NetworkInfo{}, e
	}
	version, e := IntegerField(o, "version")
	if e != nil {
		return NetworkInfo{}, e
	}
	if version < 0 {
		return NetworkInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	sub, e := StringField(o, "subversion")
	if e != nil {
		return NetworkInfo{}, e
	}
	protocol, e := IntegerField(o, "protocolversion")
	if e != nil {
		return NetworkInfo{}, e
	}
	if protocol < 0 {
		return NetworkInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	active, e := BooleanField(o, "networkactive")
	if e != nil {
		return NetworkInfo{}, e
	}
	connections, e := IntegerField(o, "connections")
	if e != nil {
		return NetworkInfo{}, e
	}
	if connections < 0 {
		return NetworkInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	return NetworkInfo{version, sub, protocol, active, connections, extras(o, "version", "subversion", "protocolversion", "networkactive", "connections")}, nil
}

type BlockHeader struct {
	Hash           id.BlockHash
	Confirmations  id.Confirmations
	Height         int64
	Previous, Next *id.BlockHash
	additional     map[string]any
}

func (h BlockHeader) AdditionalFields() map[string]any {
	if h.additional == nil {
		return nil
	}
	return clone(h.additional).(map[string]any)
}
func ParseBlockHeader(value any) (BlockHeader, error) {
	o, e := Object(value)
	if e != nil {
		return BlockHeader{}, e
	}
	hash, e := requiredHash(o, "hash")
	if e != nil {
		return BlockHeader{}, e
	}
	confirmations, e := IntegerField(o, "confirmations")
	if e != nil {
		return BlockHeader{}, e
	}
	if confirmations < -1 {
		return BlockHeader{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	height, e := IntegerField(o, "height")
	if e != nil {
		return BlockHeader{}, e
	}
	if height < 0 {
		return BlockHeader{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	optional := func(name string) (*id.BlockHash, error) {
		v, ok := o[name]
		if !ok {
			return nil, nil
		}
		hash, e := HashIdentifier(v)
		if e != nil {
			return nil, e
		}
		h := id.BlockHash(hash)
		return &h, nil
	}
	previous, e := optional("previousblockhash")
	if e != nil {
		return BlockHeader{}, e
	}
	next, e := optional("nextblockhash")
	if e != nil {
		return BlockHeader{}, e
	}
	return BlockHeader{id.BlockHash(hash), id.Confirmations(confirmations), height, previous, next, extras(o, "hash", "confirmations", "height", "previousblockhash", "nextblockhash")}, nil
}

type UTXOInfo struct {
	BestBlock     id.BlockHash
	Confirmations int64
	Amount        amounts.Amount
	Coinbase      bool
	script        map[string]any
	additional    map[string]any
}

func (u UTXOInfo) ScriptPubKey() map[string]any {
	if u.script == nil {
		return nil
	}
	return clone(u.script).(map[string]any)
}
func (u UTXOInfo) AdditionalFields() map[string]any {
	if u.additional == nil {
		return nil
	}
	return clone(u.additional).(map[string]any)
}
func ParseUTXOInfo(value any) (*UTXOInfo, error) {
	if value == nil {
		return nil, nil
	}
	o, e := Object(value)
	if e != nil {
		return nil, e
	}
	hash, e := requiredHash(o, "bestblock")
	if e != nil {
		return nil, e
	}
	confirmations, e := IntegerField(o, "confirmations")
	if e != nil {
		return nil, e
	}
	if confirmations < 0 {
		return nil, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	rawScript, e := FieldValue(o, "scriptPubKey")
	if e != nil {
		return nil, e
	}
	script, e := Object(rawScript)
	if e != nil {
		return nil, e
	}
	if _, e = HexBytes(script["hex"], 16777216); e != nil {
		return nil, e
	}
	v, e := FieldValue(o, "value")
	if e != nil {
		return nil, e
	}
	amount, e := amountValue(v)
	if e != nil {
		return nil, e
	}
	coinbase, e := BooleanField(o, "coinbase")
	if e != nil {
		return nil, e
	}
	return &UTXOInfo{id.BlockHash(hash), confirmations, amount, coinbase, clone(script).(map[string]any), extras(o, "bestblock", "confirmations", "value", "coinbase", "scriptPubKey")}, nil
}

type WalletInfo struct {
	WalletName    string
	WalletVersion int64
	scanning      Field[any]
	additional    map[string]any
}

func (w WalletInfo) Scanning() Field[any] { v := w.scanning; v.Value = clone(v.Value); return v }
func (w WalletInfo) AdditionalFields() map[string]any {
	if w.additional == nil {
		return nil
	}
	return clone(w.additional).(map[string]any)
}
func ParseWalletInfo(value any) (WalletInfo, error) {
	o, e := Object(value)
	if e != nil {
		return WalletInfo{}, e
	}
	name, e := StringField(o, "walletname")
	if e != nil {
		return WalletInfo{}, e
	}
	version, e := IntegerField(o, "walletversion")
	if e != nil {
		return WalletInfo{}, e
	}
	scan, present := o["scanning"]
	if present && scan != false {
		object, e := Object(scan)
		if e != nil {
			return WalletInfo{}, e
		}
		if _, e = IntegerField(object, "duration"); e != nil {
			return WalletInfo{}, e
		}
		n, ok := object["progress"].(json.Number)
		if !ok || !numberPattern.MatchString(n.String()) {
			return WalletInfo{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
		}
	}
	return WalletInfo{name, version, Field[any]{Present: present, Null: scan == nil && present, Value: clone(scan)}, extras(o, "walletname", "walletversion", "scanning")}, nil
}

type WalletTransaction struct {
	ID            id.TransactionID
	Amount        amounts.SignedAmount
	Fee           *amounts.SignedAmount
	Confirmations id.Confirmations
	additional    map[string]any
}

func (w WalletTransaction) AdditionalFields() map[string]any {
	if w.additional == nil {
		return nil
	}
	return clone(w.additional).(map[string]any)
}
func ParseWalletTransaction(value any) (WalletTransaction, error) {
	o, e := Object(value)
	if e != nil {
		return WalletTransaction{}, e
	}
	hash, e := requiredHash(o, "txid")
	if e != nil {
		return WalletTransaction{}, e
	}
	v, e := FieldValue(o, "amount")
	if e != nil {
		return WalletTransaction{}, e
	}
	amount, e := signedValue(v)
	if e != nil {
		return WalletTransaction{}, e
	}
	var fee *amounts.SignedAmount
	if v, ok := o["fee"]; ok {
		n, e := signedValue(v)
		if e != nil {
			return WalletTransaction{}, e
		}
		fee = &n
	}
	confirmations, e := IntegerField(o, "confirmations")
	if e != nil {
		return WalletTransaction{}, e
	}
	return WalletTransaction{id.TransactionID(hash), amount, fee, id.Confirmations(confirmations), extras(o, "txid", "amount", "fee", "confirmations")}, nil
}

// TypedClient validates accepted method-specific response fields after envelopes.
// It retains only the RPC scope and never independent private wallet handles.
type TypedClient struct{ client *Client }

func NewTyped(client *Client) (*TypedClient, error) {
	if client == nil || client.State() == Closed {
		return nil, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	return &TypedClient{client}, nil
}
func typedError(err error) error {
	if err == nil {
		return nil
	}
	var e *sdk.Error
	if !stderrors.As(err, &e) {
		return failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	if code, ok := e.CoreRPCCode(); ok {
		mapped := sdk.Code(0)
		switch code {
		case -32601:
			mapped = sdk.UNSUPPORTED_RPC_METHOD
		case -18:
			mapped = sdk.WALLET_NOT_FOUND
		case -19:
			mapped = sdk.WALLET_REQUIRED
		}
		if mapped != 0 {
			result, _ := sdk.New(mapped, sdk.Options{Outcome: m.RPCError, CoreRPCCode: &code})
			return result
		}
	}
	return err
}

// Execute is a typed read-only extension boundary. Application decoders establish
// no SDK qualification or financial authority; execution still uses the safety gate.
func Execute[T any](ctx context.Context, client *Client, request Request, decode func(any) (T, error)) (T, error) {
	var zero T
	if client == nil || decode == nil {
		return zero, failure(sdk.INVALID_PARAMETER, m.NotSubmitted)
	}
	value, e := client.Call(ctx, request.Method, request.Parameters)
	if e != nil {
		return zero, typedError(e)
	}
	result, e := decode(value)
	if e != nil {
		return zero, typedError(e)
	}
	return result, nil
}
func (t *TypedClient) ChainInfo(ctx context.Context) (ChainInfo, error) {
	return Execute(ctx, t.connection(), Request{Method: "getblockchaininfo"}, ParseChainInfo)
}
func (t *TypedClient) NetworkInfo(ctx context.Context) (NetworkInfo, error) {
	return Execute(ctx, t.connection(), Request{Method: "getnetworkinfo"}, ParseNetworkInfo)
}
func (t *TypedClient) BlockHash(ctx context.Context, height int64) (id.BlockHash, error) {
	if height < 0 || height > 2147483647 {
		return id.BlockHash{}, failure(sdk.INVALID_BLOCK_HEIGHT, m.NotSubmitted)
	}
	return Execute(ctx, t.connection(), Request{"getblockhash", map[string]any{"height": height}}, func(value any) (id.BlockHash, error) { h, e := HashIdentifier(value); return id.BlockHash(h), e })
}
func (t *TypedClient) BlockHeader(ctx context.Context, hash id.BlockHash) (BlockHeader, error) {
	return Execute(ctx, t.connection(), Request{"getblockheader", map[string]any{"blockhash": hash.String(), "verbose": true}}, ParseBlockHeader)
}
func (t *TypedClient) TxOut(ctx context.Context, outpoint id.Outpoint, includeMempool bool) (*UTXOInfo, error) {
	return Execute(ctx, t.connection(), Request{"gettxout", map[string]any{"txid": outpoint.Transaction.String(), "n": outpoint.Index, "include_mempool": includeMempool}}, ParseUTXOInfo)
}
func (t *TypedClient) WalletInfo(ctx context.Context) (WalletInfo, error) {
	return Execute(ctx, t.connection(), Request{Method: "getwalletinfo"}, ParseWalletInfo)
}
func (t *TypedClient) WalletTransaction(ctx context.Context, txid id.TransactionID) (WalletTransaction, error) {
	return Execute(ctx, t.connection(), Request{"gettransaction", map[string]any{"txid": txid.String()}}, ParseWalletTransaction)
}

func (t *TypedClient) connection() *Client {
	if t == nil {
		return nil
	}
	return t.client
}
func requiredHash(o map[string]any, name string) (id.Hash256, error) {
	v, e := FieldValue(o, name)
	if e != nil {
		return id.Hash256{}, e
	}
	return HashIdentifier(v)
}
