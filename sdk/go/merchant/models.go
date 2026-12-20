// SPDX-License-Identifier: MIT
// Package merchant provides scoped invoices, payment recognition and explicit
// financial controllers over the qualified wallet, exchange and event engines.
// Imports perform no action. Amounts use integer base units; no financial action
// follows from an invoice, payment discrepancy, notification or read-only view.
package merchant

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math"
	"math/big"
	"regexp"
	"slices"
	"time"
)

func invalid() error                { return failure.New(sdk.INVALID_RESPONSE_FIELD) }
func financial(code sdk.Code) error { return failure.New(code) }

var idPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func identifiers(values ...string) error {
	for _, v := range values {
		if !idPattern.MatchString(v) {
			return invalid()
		}
	}
	return nil
}
func canonical(value any) (string, error) { return exchange.Canonical(value) }
func recordHash(value any) (string, error) {
	text, e := canonical(value)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:]), nil
}
func object(text string) (map[string]any, error) {
	v, e := (rpc.Codec{ResponseLimit: 262144, DepthLimit: 17, NumericLimit: 20}).Decode([]byte(text))
	if e != nil {
		return nil, e
	}
	m, e := rpc.Object(v)
	if e != nil {
		return nil, e
	}
	encoded, e := canonical(m)
	if e != nil || encoded != text {
		return nil, invalid()
	}
	return m, nil
}
func number(v any) (int64, error) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, invalid()
	}
	value, e := n.Int64()
	if e != nil {
		return 0, invalid()
	}
	return value, nil
}
func integer(v any) (int64, error) {
	if n, ok := v.(int64); ok {
		return n, nil
	}
	return number(v)
}
func cloneRecord(v map[string]any) (map[string]any, error) {
	text, e := canonical(v)
	if e != nil {
		return nil, e
	}
	return object(text)
}
func token() (string, error) {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		return "", financial(sdk.SECURE_RANDOMNESS_UNAVAILABLE)
	}
	return hex.EncodeToString(b[:]), nil
}
func one(tx *sqlite.Tx, sql string, args ...any) ([]any, error) {
	p, e := tx.Query(sql, 1, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if len(p.Rows) == 0 {
		return nil, nil
	}
	return p.Rows[0], nil
}
func counter(tx *sqlite.Tx, sql string, args ...any) (int64, error) {
	r, e := one(tx, sql, args...)
	if e != nil {
		return 0, e
	}
	if len(r) != 1 {
		return 0, invalid()
	}
	return integer(r[0])
}
func amount(v any) (amounts.Amount, error) {
	n, e := number(v)
	if e != nil {
		return amounts.Amount{}, e
	}
	return amounts.New(n)
}
func total(text string) (*big.Int, error) {
	if len(text) < 1 || len(text) > 128 || len(text) > 1 && text[0] == '0' {
		return nil, invalid()
	}
	for _, c := range text {
		if c < '0' || c > '9' {
			return nil, invalid()
		}
	}
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, invalid()
	}
	return n, nil
}
func totalAdd(text string, delta *big.Int) (string, error) {
	n, e := total(text)
	if e != nil {
		return "", e
	}
	n.Add(n, delta)
	if n.Sign() < 0 || len(n.String()) > 128 {
		return "", financial(sdk.ARITHMETIC_OVERFLOW)
	}
	return n.String(), nil
}
func utc(value int64) error {
	if value < 0 {
		return invalid()
	}
	return nil
}
func currentUTC(value *int64) (int64, error) {
	v := time.Now().Unix()
	if value != nil {
		v = *value
	}
	return v, utc(v)
}

type WalletMode string

const (
	RPCBacked       WalletMode = "RPC_BACKED"
	PrivateWallet   WalletMode = "PRIVATE"
	WatchOnlyWallet WalletMode = "WATCH_ONLY"
	OfflineSigner   WalletMode = "OFFLINE_SIGNER"
)

// WalletBinding is immutable public identity/capabilities. It carries no wallet
// handle or private authority. Zero is invalid; accessors return independent data.
type WalletBinding struct {
	wallet, source, sourceKey, record string
	network                           network.Parameters
	mode                              WalletMode
	capabilities                      []string
}

func NewWalletBinding(wallet string, profile network.Parameters, mode WalletMode, source string, capabilities []string) (WalletBinding, error) {
	if identifiers(wallet) != nil || !profile.Valid() || len(source) < 1 || len(source) > 4096 || len(capabilities) < 1 || len(capabilities) > 4 {
		return WalletBinding{}, invalid()
	}
	if mode != RPCBacked && mode != PrivateWallet && mode != WatchOnlyWallet && mode != OfflineSigner {
		return WalletBinding{}, invalid()
	}
	caps := []string{}
	for _, value := range capabilities {
		if !slices.Contains([]string{"monitor", "issue", "spend", "offline_sign"}, value) || slices.Contains(caps, value) {
			return WalletBinding{}, invalid()
		}
		if mode == WatchOnlyWallet && (value == "spend" || value == "offline_sign") {
			return WalletBinding{}, invalid()
		}
		caps = append(caps, value)
	}
	slices.SortFunc(caps, func(a, b string) int {
		return slices.Index([]string{"monitor", "issue", "spend", "offline_sign"}, a) - slices.Index([]string{"monitor", "issue", "spend", "offline_sign"}, b)
	})
	scope, e := exchange.NetworkScope(profile)
	if e != nil {
		return WalletBinding{}, e
	}
	text, e := canonical(map[string]any{"wallet_id": wallet, "network": scope, "mode": string(mode), "source_identity": source, "capabilities": caps})
	if e != nil {
		return WalletBinding{}, e
	}
	key, e := recordHash([]any{profile.GenesisHash(), source})
	if e != nil {
		return WalletBinding{}, e
	}
	return WalletBinding{wallet, source, key, text, profile, mode, caps}, nil
}
func (b WalletBinding) WalletID() string                { return b.wallet }
func (b WalletBinding) Network() network.Parameters     { return b.network }
func (b WalletBinding) Mode() WalletMode                { return b.mode }
func (b WalletBinding) SourceIdentity() string          { return b.source }
func (b WalletBinding) SourceKey() string               { return b.sourceKey }
func (b WalletBinding) Capabilities() []string          { return slices.Clone(b.capabilities) }
func (b WalletBinding) Record() (map[string]any, error) { return object(b.record) }
func (b WalletBinding) Valid() bool                     { return b.record != "" && b.network.Valid() }
func (WalletBinding) String() string                    { return "MerchantWalletBinding([CONTENTS REDACTED])" }
func (b WalletBinding) GoString() string                { return b.String() }

type InvoiceState string

const (
	Created                InvoiceState = "CREATED"
	AwaitingPayment        InvoiceState = "AWAITING_PAYMENT"
	PaymentDetected        InvoiceState = "PAYMENT_DETECTED"
	PartiallyPaid          InvoiceState = "PARTIALLY_PAID"
	Confirming             InvoiceState = "CONFIRMING"
	Paid                   InvoiceState = "PAID"
	Completed              InvoiceState = "COMPLETED"
	Expired                InvoiceState = "EXPIRED"
	Cancelled              InvoiceState = "CANCELLED"
	Reorganized            InvoiceState = "REORGANIZED"
	ReconciliationRequired InvoiceState = "RECONCILIATION_REQUIRED"
)

func (s InvoiceState) valid() bool {
	return slices.Contains([]InvoiceState{Created, AwaitingPayment, PaymentDetected, PartiallyPaid, Confirming, Paid, Completed, Expired, Cancelled, Reorganized, ReconciliationRequired}, s)
}

type InvoicePolicy struct{ LifetimeSeconds, RequiredConfirmations int64 }

func (p InvoicePolicy) normalized() (InvoicePolicy, error) {
	if p.LifetimeSeconds == 0 {
		p.LifetimeSeconds = 1800
	}
	if p.RequiredConfirmations == 0 {
		p.RequiredConfirmations = 6
	}
	if p.LifetimeSeconds < 1 || p.RequiredConfirmations < 1 || p.RequiredConfirmations > 1000000 {
		return p, invalid()
	}
	return p, nil
}
func (p InvoicePolicy) SettlementPolicy() (exchange.ConfirmationPolicy, error) {
	p, e := p.normalized()
	return exchange.ConfirmationPolicy{Confirmations: p.RequiredConfirmations}, e
}

type HandlingPolicy struct {
	LatePayments, ExcessPayments string
	Version                      int64
}

func (p HandlingPolicy) normalized() (HandlingPolicy, error) {
	if p.Version == 0 {
		p.Version = 1
	}
	if p.LatePayments == "" {
		p.LatePayments = "REVIEW"
	}
	if p.ExcessPayments == "" {
		p.ExcessPayments = "REVIEW"
	}
	if p.Version != 1 || !slices.Contains([]string{"REVIEW", "ACCEPT"}, p.LatePayments) || !slices.Contains([]string{"REVIEW", "ACCEPT"}, p.ExcessPayments) {
		return p, invalid()
	}
	return p, nil
}
func (p HandlingPolicy) Record() (map[string]any, error) {
	p, e := p.normalized()
	if e != nil {
		return nil, e
	}
	return map[string]any{"version": int64(1), "late_payments": p.LatePayments, "excess_payments": p.ExcessPayments}, nil
}

// Invoice is an immutable original obligation and current local observation.
// It never grants signing, refund, fulfillment or financial readiness authority.
type Invoice struct {
	id, merchant, wallet, order               string
	address                                   addresses.Address
	amount                                    amounts.Amount
	created, expires, confirmations, revision int64
	state                                     InvoiceState
}

func (i Invoice) ID() string                   { return i.id }
func (i Invoice) MerchantID() string           { return i.merchant }
func (i Invoice) WalletID() string             { return i.wallet }
func (i Invoice) OrderReference() string       { return i.order }
func (i Invoice) Address() addresses.Address   { return i.address }
func (i Invoice) Amount() amounts.Amount       { return i.amount }
func (i Invoice) CreatedAt() int64             { return i.created }
func (i Invoice) ExpiresAt() int64             { return i.expires }
func (i Invoice) RequiredConfirmations() int64 { return i.confirmations }
func (i Invoice) Revision() int64              { return i.revision }
func (i Invoice) State() InvoiceState          { return i.state }
func (i Invoice) GenesisHash() string          { return i.address.Network().GenesisHash() }
func (i Invoice) AddressScheme() string {
	if i.address.WitnessVersion() == 3 {
		return "MERCAWEAVE"
	}
	return "STANDARD_PQ"
}
func (i Invoice) ExpiredAt(timestamp int64) (bool, error) {
	if utc(timestamp) != nil {
		return false, invalid()
	}
	return timestamp >= i.expires, nil
}
func (i Invoice) PaymentRequest(label, message string) (PaymentURI, error) {
	return NewPaymentURI(i.address, &i.amount, label, message, nil)
}
func (Invoice) String() string     { return "MerchantInvoice([CONTENTS REDACTED])" }
func (i Invoice) GoString() string { return i.String() }
func validInvoice(i Invoice) error {
	if identifiers(i.id, i.merchant, i.wallet, i.order) != nil || !i.address.Valid() || i.amount.Units() == 0 || i.created < 0 || i.expires <= i.created || i.confirmations < 1 || i.confirmations > 1000000 || i.revision < 0 || !i.state.valid() {
		return invalid()
	}
	return nil
}

func cancelled(ctx context.Context) error {
	if ctx == nil {
		return invalid()
	}
	if ctx.Err() != nil {
		code := sdk.REQUEST_CANCELLED
		if ctx.Err() == context.DeadlineExceeded {
			code = sdk.REQUEST_DEADLINE_EXCEEDED
		}
		e, _ := sdk.New(code, sdk.Options{Cause: ctx.Err()})
		return e
	}
	return nil
}
func addTime(start, delta int64) (int64, error) {
	if start < 0 || delta < 1 || start > math.MaxInt64-delta {
		return 0, invalid()
	}
	return start + delta, nil
}
