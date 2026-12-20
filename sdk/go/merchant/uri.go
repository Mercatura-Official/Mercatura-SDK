// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	MaximumURIBytes     = 8192
	MaximumURITextBytes = 2048
	MaximumURIFields    = 32
	MaximumQRBytes      = 255
)

var uriParameters = []string{"amount", "label", "message"}

func text(value string) error {
	if !utf8.ValidString(value) {
		return invalid()
	}
	if len(value) > MaximumURITextBytes {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for _, r := range value {
		if r < 32 || r == 127 {
			return invalid()
		}
	}
	return nil
}
func decodeURI(value string) (string, error) {
	v, e := url.PathUnescape(value)
	if e != nil {
		return "", invalid()
	}
	return v, text(v)
}
func escapeURI(value string) string {
	const digits = "0123456789ABCDEF"
	var b strings.Builder
	for _, c := range []byte(value) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", rune(c)) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(digits[c>>4])
			b.WriteByte(digits[c&15])
		}
	}
	return b.String()
}

// PaymentURI is immutable public payment metadata. Amount absence differs from
// an explicit zero. It is not ownership, custody, settlement or refund authority.
type PaymentURI struct {
	destination    addresses.Address
	amount         amounts.Amount
	hasAmount      bool
	label, message string
	required       []string
	encoded        string
}

func NewPaymentURI(destination addresses.Address, amount *amounts.Amount, label, message string, required []string) (PaymentURI, error) {
	if !destination.Valid() || len(required) > 3 {
		return PaymentURI{}, invalid()
	}
	if e := text(label); e != nil {
		return PaymentURI{}, e
	}
	if e := text(message); e != nil {
		return PaymentURI{}, e
	}
	seen := map[string]bool{}
	for _, field := range required {
		if !slices.Contains(uriParameters, field) || seen[field] {
			return PaymentURI{}, invalid()
		}
		seen[field] = true
	}
	if seen["amount"] && amount == nil {
		return PaymentURI{}, invalid()
	}
	out := PaymentURI{destination: destination, label: label, message: message}
	if amount != nil {
		out.amount = *amount
		out.hasAmount = true
	}
	values := map[string]string{"label": label, "message": message}
	if amount != nil {
		values["amount"] = amount.String()
	}
	parts := []string{}
	for _, field := range uriParameters {
		value, present := values[field]
		if !present || value == "" && !seen[field] {
			continue
		}
		key := field
		if seen[field] {
			key = "req-" + key
			out.required = append(out.required, field)
		}
		parts = append(parts, key+"="+escapeURI(value))
	}
	out.encoded = "mercatura:" + destination.String()
	if len(parts) > 0 {
		out.encoded += "?" + strings.Join(parts, "&")
	}
	if len(out.encoded) > MaximumURIBytes {
		return PaymentURI{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return out, nil
}
func (u PaymentURI) Destination() addresses.Address { return u.destination }
func (u PaymentURI) Amount() (amounts.Amount, bool) { return u.amount, u.hasAmount }
func (u PaymentURI) Label() string                  { return u.label }
func (u PaymentURI) Message() string                { return u.message }
func (u PaymentURI) Required() []string             { return slices.Clone(u.required) }
func (u PaymentURI) Text() string                   { return u.encoded }
func (u PaymentURI) Valid() bool                    { return u.encoded != "" && u.destination.Valid() }
func (PaymentURI) String() string                   { return "MerchantPaymentURI([CONTENTS REDACTED])" }
func (u PaymentURI) GoString() string               { return u.String() }
func (u PaymentURI) QRPayload() (QRPayload, error) {
	if !u.Valid() {
		return QRPayload{}, invalid()
	}
	return NewQRPayload([]byte(u.encoded))
}
func ParsePaymentURI(value string, profile network.Parameters) (PaymentURI, error) {
	if !profile.Valid() {
		return PaymentURI{}, financial(sdk.INVALID_CONFIGURATION)
	}
	if !utf8.ValidString(value) {
		return PaymentURI{}, invalid()
	}
	if len(value) > MaximumURIBytes {
		return PaymentURI{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for _, r := range value {
		if r < 32 || r == 127 || r == '#' {
			return PaymentURI{}, invalid()
		}
	}
	scheme, rest, ok := strings.Cut(value, ":")
	if !ok || strings.ToLower(scheme) != "mercatura" || strings.HasPrefix(rest, "//") {
		return PaymentURI{}, invalid()
	}
	address, query, _ := strings.Cut(rest, "?")
	destination, e := addresses.Parse(address, profile)
	if e != nil {
		return PaymentURI{}, e
	}
	fields := []string{}
	if query != "" {
		fields = strings.Split(query, "&")
	}
	if len(fields) > MaximumURIFields {
		return PaymentURI{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	found := map[string]string{}
	required := []string{}
	for _, field := range fields {
		key, raw, ok := strings.Cut(field, "=")
		if !ok || key == "" {
			return PaymentURI{}, invalid()
		}
		key, e = decodeURI(key)
		if e != nil {
			return PaymentURI{}, e
		}
		content, e := decodeURI(raw)
		if e != nil {
			return PaymentURI{}, e
		}
		must := strings.HasPrefix(key, "req-")
		name := strings.TrimPrefix(key, "req-")
		if !slices.Contains(uriParameters, name) {
			if must {
				return PaymentURI{}, invalid()
			}
			continue
		}
		if _, exists := found[name]; exists {
			return PaymentURI{}, invalid()
		}
		found[name] = content
		if must {
			required = append(required, name)
		}
	}
	var units *amounts.Amount
	if value, present := found["amount"]; present {
		parsed, e := amounts.Parse(value)
		if e != nil {
			return PaymentURI{}, invalid()
		}
		units = &parsed
	}
	return NewPaymentURI(destination, units, found["label"], found["message"], required)
}

type QRRenderOptions struct{ ErrorCorrection, Mode string }

// QRRenderer is a trusted application adapter. It must honor ctx. Actual image
// rendering/scanning requires qualification of that adapter; no backend is added.
type QRRenderer interface {
	Render(context.Context, []byte, QRRenderOptions) (any, error)
}
type QRPayload struct{ data string }

func NewQRPayload(data []byte) (QRPayload, error) {
	if len(data) < 1 || len(data) > MaximumQRBytes || !utf8.Valid(data) {
		return QRPayload{}, invalid()
	}
	return QRPayload{string(data)}, nil
}
func (p QRPayload) Data() []byte { return []byte(p.data) }
func (p QRPayload) Render(ctx context.Context, renderer QRRenderer) (any, error) {
	if e := cancelled(ctx); e != nil {
		return nil, e
	}
	if renderer == nil || p.data == "" {
		return nil, invalid()
	}
	return renderer.Render(ctx, []byte(p.data), QRRenderOptions{"L", "8"})
}
func (QRPayload) String() string     { return "MerchantQRPayload([CONTENTS REDACTED])" }
func (p QRPayload) GoString() string { return p.String() }
