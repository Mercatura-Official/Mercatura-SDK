// SPDX-License-Identifier: MIT
package network_test

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strconv"
	"strings"
	"testing"
)

//go:embed testdata/interop.json
var interop []byte

func decode(s string) []byte {
	v, e := hex.DecodeString(s)
	if e != nil {
		panic(e)
	}
	return v
}

type vector struct {
	Network      network.Name `json:"network"`
	Challenge    *string      `json:"challenge"`
	Genesis      string       `json:"genesis"`
	GenesisBytes string       `json:"genesis_bytes"`
	RPCChain     string       `json:"rpc_chain"`
	RPCPort      int          `json:"rpc_port"`
	P2PPort      int          `json:"p2p_port"`
	HRP          string       `json:"hrp"`
	Magic        string       `json:"message_start"`
	Expected     string       `json:"expected_challenge"`
	Capacity     []struct {
		Height     string          `json:"height"`
		Capacity   string          `json:"capacity"`
		Activation map[string]bool `json:"activation"`
	} `json:"capacity"`
	Addresses []struct {
		Version byte   `json:"version"`
		Program string `json:"program"`
		Text    string `json:"text"`
		Script  string `json:"script"`
	} `json:"addresses"`
}

func TestThreeLanguagePrimitives(t *testing.T) {
	var cases []vector
	if e := json.Unmarshal(interop, &cases); e != nil {
		t.Fatal(e)
	}
	if len(cases) != 8 {
		t.Fatal("reference configuration count")
	}
	for index, v := range cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			options := network.Options{}
			if v.Challenge != nil {
				options.SignetChallenge = decode(*v.Challenge)
			}
			p, e := network.New(v.Network, options)
			if e != nil {
				t.Fatal(e)
			}
			if p.GenesisHash() != v.Genesis || hex.EncodeToString(p.GenesisBytes()) != v.GenesisBytes || p.RPCChain() != v.RPCChain || p.RPCPort() != v.RPCPort || p.P2PPort() != v.P2PPort || p.Bech32HRP() != v.HRP || hex.EncodeToString(p.MessageStart()) != v.Magic || hex.EncodeToString(p.ExpectedSignetChallenge()) != v.Expected {
				t.Fatal("reference metadata mismatch")
			}
			if e = p.VerifyIdentity(v.RPCChain, v.Genesis, decode(v.Expected)); e != nil {
				t.Fatal(e)
			}
			for index, c := range v.Capacity {
				t.Run(fmt.Sprintf("capacity/%02d", index), func(t *testing.T) {
					height, e := strconv.ParseInt(c.Height, 10, 64)
					if e != nil {
						t.Fatal(e)
					}
					got, e := p.CapacityBytes(height)
					if e != nil || strconv.FormatInt(got, 10) != c.Capacity {
						t.Fatal(got, e, c.Capacity)
					}
					for key, want := range c.Activation {
						got, e := p.Activation(key, height)
						if e != nil || got != want {
							t.Fatal(key, got, e)
						}
					}
				})
			}
			for index, a := range v.Addresses {
				t.Run(fmt.Sprintf("address/%02d", index), func(t *testing.T) {
					program := decode(a.Program)
					address, e := addresses.New(p, a.Version, program)
					if e != nil || address.String() != a.Text || hex.EncodeToString(address.ScriptPubKey()) != a.Script {
						t.Fatal("address mismatch", address.String(), e)
					}
					for _, text := range []string{a.Text, strings.ToUpper(a.Text)} {
						parsed, e := addresses.Parse(text, p)
						if e != nil || !parsed.Equal(address) {
							t.Fatal("parse mismatch", e)
						}
					}
					program[0] ^= 1
					address.Program()[0] ^= 1
					if address.String() != a.Text {
						t.Fatal("caller mutated immutable address")
					}
					script, e := addresses.NewScriptPubKey(decode(a.Script))
					if e != nil {
						t.Fatal(e)
					}
					back, e := script.Address(p)
					if e != nil || !back.Equal(address) {
						t.Fatal("script roundtrip")
					}
				})
			}
		})
	}
}
func TestFailClosedNetworkAndAliasing(t *testing.T) {
	p, _ := network.New(network.Signet, network.Options{})
	if p.VerifyIdentity(p.RPCChain(), p.GenesisHash(), nil) == nil {
		t.Fatal("signet missing challenge accepted")
	}
	if p.VerifyIdentity(p.RPCChain(), p.GenesisHash(), []byte{0x51}) == nil {
		t.Fatal("wrong challenge accepted")
	}
	if p.VerifyIdentity("main", p.GenesisHash(), p.ExpectedSignetChallenge()) == nil {
		t.Fatal("wrong chain")
	}
	for _, name := range []network.Name{"", "unknown", "testnet4"} {
		if _, e := network.New(name, network.Options{}); e == nil {
			t.Fatal("implicit profile", name)
		}
	}
	if _, e := (network.Parameters{}).CapacityBytes(0); e == nil {
		t.Fatal("zero profile accepted")
	}
	if _, e := p.CapacityBytes(-1); e == nil {
		t.Fatal("negative height")
	}
	if _, e := p.Activation("unknown", 0); e == nil {
		t.Fatal("unknown activation")
	}
	if _, e := network.New(network.Mainnet, network.Options{MercaWeave: &network.Activation{}}); e == nil {
		t.Fatal("public override")
	}
	if _, e := network.New(network.Regtest, network.Options{MercahashV2: &network.Activation{Scheduled: true, Height: 0}}); e == nil {
		t.Fatal("genesis/activation mismatch")
	}
	if _, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Height: 1}}); e == nil {
		t.Fatal("unscheduled nonzero")
	}
	if _, e := network.New(network.Signet, network.Options{SignetChallenge: []byte{}}); e == nil {
		t.Fatal("empty custom challenge")
	}
	challenge := []byte{0x51}
	custom, e := network.New(network.Signet, network.Options{SignetChallenge: challenge})
	if e != nil {
		t.Fatal(e)
	}
	expected := custom.MessageStart()
	challenge[0] = 0
	custom.SignetChallenge()[0] = 0
	if !bytes.Equal(custom.MessageStart(), expected) {
		t.Fatal("challenge alias")
	}
	defaultChallenge := p.ExpectedSignetChallenge()
	defaultChallenge[0] = 0
	if bytes.Equal(p.ExpectedSignetChallenge(), defaultChallenge) {
		t.Fatal("default challenge alias")
	}
	raw := network.ReferenceJSON()
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != network.ReferenceSHA256() {
		t.Fatal("reference drift")
	}
	raw[0] = 0
	if network.ReferenceJSON()[0] != '{' {
		t.Fatal("reference alias")
	}
}
