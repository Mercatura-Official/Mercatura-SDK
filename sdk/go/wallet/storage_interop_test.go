// SPDX-License-Identifier: MIT
package wallet

import (
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
	"path/filepath"
	"testing"
)

func TestAcceptedPublicWalletIdentityVectors(t *testing.T) {
	raw, e := os.ReadFile("testdata/storage.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Identities []struct{ Network, Challenge, Kind, Root, Encoded string }
	}
	if e = json.Unmarshal(raw, &fixture); e != nil || len(fixture.Identities) != 17 {
		t.Fatal("public identity fixture", e)
	}
	results := []map[string]string{}
	for _, v := range fixture.Identities {
		t.Run(v.Network+"/"+v.Kind+"/"+v.Challenge, func(t *testing.T) {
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
			identity, e := NewIdentity("40000000-0000-4000-8000-000000000008", Kind(v.Kind), profile, v.Root)
			if e != nil {
				t.Fatal(e)
			}
			encoded, e := identity.Encode()
			if e != nil || encoded != v.Encoded {
				t.Fatal("Python/Go public identity bytes differ", e)
			}
			decoded, e := DecodeIdentity(v.Encoded)
			if e != nil || !decoded.Equal(identity) {
				t.Fatal("Python public identity cannot open in Go", e)
			}
			results = append(results, map[string]string{"network": v.Network, "kind": v.Kind, "challenge": v.Challenge, "encoded": encoded})
		})
	}
	if path := os.Getenv("SDK10_STORAGE_GO_IDENTITY_EXPORT"); path != "" && !t.Failed() {
		if !filepath.IsAbs(path) {
			t.Fatal("owned export path must be absolute")
		}
		file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		defer file.Close()
		if e = json.NewEncoder(file).Encode(map[string]any{"identities": results, "scopes": []any{}, "canonical": []any{}}); e != nil {
			t.Fatal(e)
		}
		if e = file.Sync(); e != nil {
			t.Fatal(e)
		}
	}
}
