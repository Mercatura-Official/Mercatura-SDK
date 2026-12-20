// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func publicHex(t *testing.T, s string) []byte {
	t.Helper()
	v, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func TestStandardPQAuthorizationAndSignedTransactionPythonInteroperability(t *testing.T) {
	library := walletNative(t)
	ctx := context.Background()
	raw, e := os.ReadFile("testdata/authorization.json")
	if e != nil {
		t.Fatal(e)
	}
	var vectors struct {
		Seed  string
		Cases []struct {
			ID, Network, Raw, Signed string
			Digests                  []string
			Previous                 []struct {
				Txid, Units, Script string
				Index               uint32
			}
		}
	}
	if e = json.Unmarshal(raw, &vectors); e != nil {
		t.Fatal(e)
	}
	master, e := library.ImportMasterSeed(ctx, publicHex(t, vectors.Seed), native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer master.Close()
	exports := []map[string]any{}
	for _, v := range vectors.Cases {
		t.Run(v.ID, func(t *testing.T) {
			profile, e := network.New(network.Name(v.Network), network.Options{})
			if e != nil {
				t.Fatal(e)
			}
			transaction, e := wire.Decode(publicHex(t, v.Raw), wire.Limits{})
			if e != nil {
				t.Fatal(e)
			}
			spent := make([]wire.SpentOutput, len(v.Previous))
			for i, p := range v.Previous {
				txid, e := id.ParseTransactionID(p.Txid)
				if e != nil {
					t.Fatal(e)
				}
				var amount amounts.Amount
				if e = amount.UnmarshalJSON([]byte(`"` + p.Units + `"`)); e != nil {
					t.Fatal(e)
				}
				spent[i], e = wire.NewSpentOutput(id.Outpoint{Transaction: txid, Index: p.Index}, amount, publicHex(t, p.Script), nil)
				if e != nil {
					t.Fatal(e)
				}
			}
			auth, e := crypto.NewStandardAuthorization(ctx, library, profile, transaction, spent)
			if e != nil {
				t.Fatal(e)
			}
			genesis, _ := native.GenesisFromNetwork(profile)
			secret, public, e := master.DeriveStandard(ctx, genesis, 0, 0, 0, native.SecretOptions{})
			if e != nil {
				t.Fatal(e)
			}
			defer secret.Close()
			defer public.Close()
			publicBytes, e := public.Export(ctx)
			if e != nil {
				t.Fatal(e)
			}
			witnesses := make([][][]byte, len(spent))
			for i, want := range v.Digests {
				digest, e := auth.Digest(ctx, i)
				if e != nil || hex.EncodeToString(digest) != want {
					t.Fatalf("digest%d: %x != %s: %v", i, digest, want, e)
				}
				signature, e := secret.Sign(ctx, digest, []byte(crypto.StandardSignatureContext))
				if e != nil {
					t.Fatal(e)
				}
				witnesses[i] = [][]byte{signature, publicBytes}
			}
			signedPython, e := wire.Decode(publicHex(t, v.Signed), wire.Limits{})
			if e != nil {
				t.Fatal(e)
			}
			valid, e := crypto.VerifyStandardTransaction(ctx, library, profile, signedPython, spent)
			if e != nil || !valid {
				t.Fatal("Python signed transaction verification", valid, e)
			}
			signedGo, e := wire.Serialize(transaction, witnesses, 400000)
			if e != nil {
				t.Fatal(e)
			}
			signed, e := wire.Decode(signedGo, wire.Limits{})
			if e != nil {
				t.Fatal(e)
			}
			if signed.ID() != transaction.ID() || len(signed.Outputs()) != 3 || !bytes.Equal(signed.Outputs()[0].Script(), signed.Outputs()[1].Script()) {
				t.Fatal("ordered repeated recipients or unsigned identity changed")
			}
			valid, e = crypto.VerifyStandardTransaction(ctx, library, profile, signed, spent)
			if e != nil || !valid {
				t.Fatal(valid, e)
			}
			if _, e = crypto.StandardAuthDigest(ctx, library, profile, transaction, spent, -1); !errors.Is(e, sdk.INVALID_PARAMETER) {
				t.Fatal(e)
			}
			if _, e = crypto.NewStandardAuthorization(ctx, library, profile, transaction, spent[:len(spent)-1]); !errors.Is(e, sdk.MISSING_PREVOUT) {
				t.Fatal(e)
			}
			other, _ := network.New(network.Name("mainnet"), network.Options{})
			if profile.Name() == network.Mainnet {
				other, _ = network.New(network.Testnet, network.Options{})
			}
			otherDigest, e := crypto.StandardAuthDigest(ctx, library, other, transaction, spent, 0)
			if e != nil || bytes.Equal(otherDigest, publicHex(t, v.Digests[0])) {
				t.Fatal("network domain separation", e)
			}
			tampered := make([]wire.SpentOutput, len(spent))
			copy(tampered, spent)
			newAmount, _ := amounts.New(spent[0].Amount().Units() - 1)
			tampered[0], e = wire.NewSpentOutput(spent[0].Outpoint(), newAmount, spent[0].Script(), nil)
			if e != nil {
				t.Fatal(e)
			}
			valid, e = crypto.VerifyStandardTransaction(ctx, library, profile, signed, tampered)
			if e != nil || valid {
				t.Fatal("changed spent amount", valid, e)
			}
			exports = append(exports, map[string]any{"id": v.ID, "network": v.Network, "signed": hex.EncodeToString(signedGo), "digests": v.Digests})
		})
	}
	if path := os.Getenv("SDK10_WALLET_AUTH_EXPORT"); path != "" {
		if !filepath.IsAbs(path) {
			t.Fatal("absolute owned export path required")
		}
		stat, e := os.Lstat(filepath.Dir(path))
		if e != nil || !stat.IsDir() || stat.Mode().Perm()&0077 != 0 {
			t.Fatal("private owned export directory required", e)
		}
		file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		encoder := json.NewEncoder(file)
		if e = encoder.Encode(map[string]any{"scope": "public synthetic transaction interoperability", "cases": exports}); e == nil {
			e = file.Sync()
		}
		closeError := file.Close()
		if e != nil || closeError != nil {
			t.Fatal(e, closeError)
		}
	}
}

func TestGoVerifiesActualTypeScriptStandardPQTransactionSignatures(t *testing.T) {
	library := walletNative(t)
	ctx := context.Background()
	raw, e := os.ReadFile("testdata/authorization.json")
	if e != nil {
		t.Fatal(e)
	}
	var input struct {
		Cases []struct {
			ID, Network string
			Previous    []struct {
				Txid, Units, Script string
				Index               uint32
			}
		}
	}
	if e = json.Unmarshal(raw, &input); e != nil {
		t.Fatal(e)
	}
	raw, e = os.ReadFile("testdata/authorization-typescript.json")
	if e != nil {
		t.Fatal(e)
	}
	var output struct {
		Cases []struct{ ID, Network, Signed string }
	}
	if e = json.Unmarshal(raw, &output); e != nil {
		t.Fatal(e)
	}
	if len(output.Cases) != 8 {
		t.Fatal("missing accepted TypeScript cases")
	}
	for _, v := range output.Cases {
		t.Run(v.ID, func(t *testing.T) {
			profile, e := network.New(network.Name(v.Network), network.Options{})
			if e != nil {
				t.Fatal(e)
			}
			var spent []wire.SpentOutput
			for _, original := range input.Cases {
				if original.ID != v.ID {
					continue
				}
				for _, p := range original.Previous {
					txid, e := id.ParseTransactionID(p.Txid)
					if e != nil {
						t.Fatal(e)
					}
					var amount amounts.Amount
					if e = amount.UnmarshalJSON([]byte(`"` + p.Units + `"`)); e != nil {
						t.Fatal(e)
					}
					out, e := wire.NewSpentOutput(id.Outpoint{Transaction: txid, Index: p.Index}, amount, publicHex(t, p.Script), nil)
					if e != nil {
						t.Fatal(e)
					}
					spent = append(spent, out)
				}
			}
			transaction, e := wire.Decode(publicHex(t, v.Signed), wire.Limits{})
			if e != nil {
				t.Fatal(e)
			}
			valid, e := crypto.VerifyStandardTransaction(ctx, library, profile, transaction, spent)
			if e != nil || !valid {
				t.Fatal("TypeScript signed transaction", valid, e)
			}
		})
	}
}
