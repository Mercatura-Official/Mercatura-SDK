// SPDX-License-Identifier: MIT
package exchange

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"os"
	"path/filepath"
	"testing"
)

func TestAcceptedExchangeScopeAndCanonicalVectors(t *testing.T) {
	raw, e := os.ReadFile("testdata/storage.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Scopes    []struct{ Network, Challenge, Encoded string }
		Canonical []struct{ Input, Expected string }
	}
	if e = json.Unmarshal(raw, &fixture); e != nil || len(fixture.Scopes) != 5 || len(fixture.Canonical) != 10 {
		t.Fatal("public exchange fixture", e)
	}
	scopes := []map[string]string{}
	records := []map[string]string{}
	for _, v := range fixture.Scopes {
		t.Run("scope/"+v.Network+"/"+v.Challenge, func(t *testing.T) {
			options := network.Options{}
			if v.Challenge != "" {
				options.SignetChallenge, e = hex.DecodeString(v.Challenge)
				if e != nil {
					t.Fatal(e)
				}
			}
			profile, e := network.New(network.Name(v.Network), options)
			if e != nil {
				t.Fatal(e)
			}
			scope, e := NetworkScope(profile)
			if e != nil {
				t.Fatal(e)
			}
			encoded, e := Canonical(scope)
			if e != nil || encoded != v.Encoded {
				t.Fatal("Python/Go network scope bytes differ", e)
			}
			scopes = append(scopes, map[string]string{"network": v.Network, "challenge": v.Challenge, "encoded": encoded})
		})
	}
	for i, v := range fixture.Canonical {
		t.Run(fmt.Sprintf("canonical/%d", i), func(t *testing.T) {
			value, e := (rpc.Codec{ResponseLimit: 262144}).Decode([]byte(v.Input))
			if e != nil {
				t.Fatal(e)
			}
			encoded, e := Canonical(value)
			if e != nil || encoded != v.Expected {
				t.Fatal("Python/Go exact canonical bytes differ", e)
			}
			records = append(records, map[string]string{"input": v.Input, "expected": encoded})
		})
	}
	if path := os.Getenv("SDK10_STORAGE_GO_EXCHANGE_EXPORT"); path != "" && !t.Failed() {
		if !filepath.IsAbs(path) {
			t.Fatal("owned export path must be absolute")
		}
		file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		defer file.Close()
		if e = json.NewEncoder(file).Encode(map[string]any{"identities": []any{}, "scopes": scopes, "canonical": records}); e != nil {
			t.Fatal(e)
		}
		if e = file.Sync(); e != nil {
			t.Fatal(e)
		}
	}
}
