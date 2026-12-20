// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
	"testing"
)

func TestMerchantPaymentURIExactEncodingAndRequiredParameters(t *testing.T) {
	profile, _ := network.New(network.Regtest, network.Options{})
	address := testAddress(t, profile, 1)
	value := testAmount(t, 9007199254740993)
	u, e := NewPaymentURI(address, &value, "MCA + €", "注文 😀", []string{"amount", "message"})
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(u.Text(), "req-amount=90071992547409.93") || !strings.Contains(u.Text(), "label=MCA%20%2B%20%E2%82%AC") {
		t.Fatal("exact URI", u.Text())
	}
	decoded, e := ParsePaymentURI(u.Text(), profile)
	if e != nil || decoded.Text() != u.Text() {
		t.Fatal("URI roundtrip", e)
	}
	v, found := decoded.Amount()
	if !found || v.Units() != value.Units() {
		t.Fatal("rounded monetary URI")
	}
	plus, e := ParsePaymentURI("mercatura:"+address.String()+"?label=A+B", profile)
	if e != nil || plus.Label() != "A+B" {
		t.Fatal("plus became space", e)
	}
	zero := testAmount(t, 0)
	present, e := NewPaymentURI(address, &zero, "", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	absent, e := NewPaymentURI(address, nil, "", "", nil)
	if e != nil || present.Text() == absent.Text() {
		t.Fatal("absent amount became zero", e)
	}
}
func TestMerchantPaymentURIRejectsAmbiguousAndUnsafeInputs(t *testing.T) {
	profile, _ := network.New(network.Regtest, network.Options{})
	address := testAddress(t, profile, 2)
	prefix := "mercatura:" + address.String()
	cases := map[string]string{"negative": prefix + "?amount=-1.00", "exponent": prefix + "?amount=1e3", "excess precision": prefix + "?amount=0.001", "duplicate": prefix + "?amount=1&req-amount=2", "unknown required": prefix + "?req-unknown=x", "bad escape": prefix + "?label=%GG", "control": prefix + "?label=%00", "malformed utf8": prefix + "?label=%FF", "fragment": prefix + "#secret", "authority": "mercatura://" + address.String(), "missing equals": prefix + "?amount", "oversize": prefix + "?message=" + strings.Repeat("a", 2049)}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := ParsePaymentURI(input, profile); e == nil {
				t.Fatal("unsafe URI accepted")
			}
		})
	}
	mainnet, _ := network.New(network.Mainnet, network.Options{})
	if _, e := ParsePaymentURI(prefix, mainnet); e == nil {
		t.Fatal("wrong network")
	}
	if _, e := NewPaymentURI(address, nil, "", "", []string{"amount"}); e == nil {
		t.Fatal("required absent amount")
	}
}

type fixtureQRRenderer struct{}

func (fixtureQRRenderer) Render(ctx context.Context, data []byte, options QRRenderOptions) (any, error) {
	if options.ErrorCorrection != "L" || options.Mode != "8" {
		return nil, invalid()
	}
	copy := string(data)
	data[0] = 'X'
	return copy, nil
}
func TestMerchantQRExplicitAdapterAndImmutableBoundedPayload(t *testing.T) {
	payload, e := NewQRPayload([]byte("mercatura:owned-public-test"))
	if e != nil {
		t.Fatal(e)
	}
	original := string(payload.Data())
	got, e := payload.Render(context.Background(), fixtureQRRenderer{})
	if e != nil || got != original || string(payload.Data()) != original {
		t.Fatal("QR adapter changed retained bytes", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = payload.Render(ctx, fixtureQRRenderer{}); e == nil {
		t.Fatal("cancelled QR render")
	}
	if _, e = NewQRPayload([]byte(strings.Repeat("x", 256))); e == nil {
		t.Fatal("QR resource bound")
	}
}
