// SPDX-License-Identifier: MIT
package mercaweave_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func nativeLibrary(t *testing.T) *native.Library {
	t.Helper()
	if !native.Available() {
		t.Skip("actual native group qualification requires cgo")
	}
	path := os.Getenv("SDK10_MERCAWEAVE_NATIVE_LIBRARY")
	if path == "" {
		path = filepath.Join("..", "..", "..", "build", "sdk7-native-install", "lib", "libmercatura.so")
	}
	absolute, e := filepath.Abs(path)
	if e != nil {
		t.Fatal(e)
	}
	l, e := native.Open(context.Background(), native.Config{Path: absolute})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		l.Close()
		if l.Resources().LiveHandles != 0 {
			t.Error("group qualification leaked native resources")
		}
	})
	return l
}
func unhex(t *testing.T, s string) []byte {
	t.Helper()
	v, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func activeRegtest(t *testing.T) network.Parameters {
	t.Helper()
	p, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	return p
}

func TestAcceptedTypeScriptPythonMixedGroupManifestDigestsAndSignatures(t *testing.T) {
	library := nativeLibrary(t)
	ctx := context.Background()
	profile := activeRegtest(t)
	var data struct {
		Vectors []struct {
			Value struct {
				Candidate                  string `json:"candidate_height"`
				Unsigned, Signed, Manifest string
				Components                 []string
				Transaction                string `json:"transaction_digest"`
				ManifestDigest             string `json:"manifest_digest"`
				Authorization              []string
				Spent                      []struct {
					Txid          string
					Index         string
					Units, Script string
				}
				Members []struct {
					Index  uint32
					Public string `json:"public_key"`
					Nonce  string
				}
			}
		}
	}
	raw, e := os.ReadFile("testdata/accepted-protocol.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &data); e != nil {
		t.Fatal(e)
	}
	for _, item := range data.Vectors {
		v := item.Value
		unsigned, e := wire.Decode(unhex(t, v.Unsigned), wire.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		spent := make([]wire.SpentOutput, len(v.Spent))
		for i, s := range v.Spent {
			txid, e := id.ParseTransactionID(s.Txid)
			if e != nil {
				t.Fatal(e)
			}
			units, e := strconv.ParseInt(s.Units, 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			amount, e := amounts.New(units)
			if e != nil {
				t.Fatal(e)
			}
			index, e := strconv.ParseUint(s.Index, 10, 32)
			if e != nil {
				t.Fatal(e)
			}
			spent[i], e = wire.NewSpentOutput(id.Outpoint{Transaction: txid, Index: uint32(index)}, amount, unhex(t, s.Script), nil)
			if e != nil {
				t.Fatal(e)
			}
		}
		members := make([]mercaweave.Member, len(v.Members))
		for i, m := range v.Members {
			members[i], e = mercaweave.NewMember(m.Index, unhex(t, m.Public), unhex(t, m.Nonce))
			if e != nil {
				t.Fatal(e)
			}
		}
		recipients := make([]wire.Recipient, len(unsigned.Outputs()))
		for i, o := range unsigned.Outputs() {
			script, e := addresses.NewScriptPubKey(o.Script())
			if e != nil {
				t.Fatal(e)
			}
			address, e := script.Address(profile)
			if e != nil {
				t.Fatal(e)
			}
			recipients[i], e = wire.NewRecipient(address, o.Amount())
			if e != nil {
				t.Fatal(e)
			}
		}
		height, e := strconv.ParseInt(v.Candidate, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		prepared, e := mercaweave.Construct(ctx, library, profile, unsigned.Inputs(), recipients, spent, members, mercaweave.ConstructOptions{CandidateHeight: height, Locktime: unsigned.Locktime()})
		if e != nil {
			t.Fatal(e)
		}
		manifest, e := mercaweave.Manifest(prepared.Groups())
		if e != nil || hex.EncodeToString(manifest) != v.Manifest {
			t.Fatal("canonical manifest", e)
		}
		digests, e := crypto.GroupedDigests(ctx, library, prepared)
		if e != nil {
			t.Fatal(e)
		}
		for i, c := range digests.Components() {
			if hex.EncodeToString(c) != v.Components[i] {
				t.Fatal("native component", i)
			}
		}
		if hex.EncodeToString(digests.Transaction()) != v.Transaction || hex.EncodeToString(digests.Manifest()) != v.ManifestDigest {
			t.Fatal("public group commitments differ")
		}
		for i, c := range digests.Authorization() {
			if hex.EncodeToString(c) != v.Authorization[i] {
				t.Fatal("native authorization", i)
			}
		}
		signed := unhex(t, v.Signed)
		valid, e := crypto.VerifyGrouped(ctx, library, prepared, signed)
		if e != nil || !valid {
			t.Fatal("accepted actual mixed signatures", e)
		}
		transaction, e := wire.Decode(signed, wire.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		witnesses := make([][][]byte, len(transaction.Inputs()))
		for i, in := range transaction.Inputs() {
			witnesses[i] = in.Witness()
		}
		for _, g := range prepared.Groups() {
			for _, m := range g.Members() {
				witnesses[m.InputIndex()] = nil
			}
		}
		signatures := make([][]byte, len(prepared.Groups()))
		for i, g := range prepared.Groups() {
			signatures[i] = transaction.Inputs()[g.Anchor()].Witness()[0]
		}
		reassembled, e := mercaweave.AttachSignatures(prepared, signatures, witnesses)
		if e != nil || !bytes.Equal(reassembled, signed) {
			t.Fatal("immutable grouped/mixed witness assembly", e)
		}
		signed[len(signed)-8] ^= 1
		if valid, e = crypto.VerifyGrouped(ctx, library, prepared, signed); e == nil && valid {
			t.Fatal("modified signed context accepted")
		}
	}
}

func TestGroupManifestRejectsNoncanonicalMembershipAndCopiesPublicData(t *testing.T) {
	pub := bytes.Repeat([]byte{1}, 1952)
	nonce := bytes.Repeat([]byte{2}, 32)
	first, e := mercaweave.NewMember(0, pub, nonce)
	if e != nil {
		t.Fatal(e)
	}
	second, e := mercaweave.NewMember(2, pub, nonce)
	if e != nil {
		t.Fatal(e)
	}
	pub[0] = 0
	nonce[0] = 0
	if first.PublicKey()[0] != 1 || first.Nonce()[0] != 2 {
		t.Fatal("caller mutation changed immutable assignment")
	}
	group, e := mercaweave.NewAuthorizationGroup(0, first.PublicKey(), []mercaweave.Member{first, second})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = mercaweave.NewAuthorizationGroup(0, first.PublicKey(), []mercaweave.Member{second, first}); e == nil {
		t.Fatal("member order accepted")
	}
	if _, e = mercaweave.Manifest([]mercaweave.AuthorizationGroup{group, group}); e == nil {
		t.Fatal("duplicate anchor/key accepted")
	}
	if _, e = mercaweave.NewMember(4096, first.PublicKey(), first.Nonce()); e == nil {
		t.Fatal("consensus member bound")
	}
	if _, e = mercaweave.NewAuthorizationGroup(0, first.PublicKey(), make([]mercaweave.Member, 1025)); e == nil {
		t.Fatal("group member resource bound")
	}
	copy := group.Members()
	copy[0] = mercaweave.Member{}
	if group.Members()[0].InputIndex() != 0 || len(group.Members()[0].PublicKey()) != 1952 {
		t.Fatal("member slice mutates group")
	}
	if _, e = mercaweave.Manifest([]mercaweave.AuthorizationGroup{{}}); e == nil {
		t.Fatal("zero group accepted")
	}
}

func TestActualNativeGroupAndMixedSignaturesRequireEveryInputAuthorization(t *testing.T) {
	library := nativeLibrary(t)
	ctx := context.Background()
	profile := activeRegtest(t)
	genesis, _ := native.GenesisFromNetwork(profile)
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}
	master, e := library.ImportMasterSeed(ctx, seed, native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer master.Close()
	groupSecret, groupPublic, e := master.DeriveMercaWeave(ctx, genesis, 0, 0, 0, native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer groupSecret.Close()
	defer groupPublic.Close()
	public, e := groupPublic.Export(ctx)
	if e != nil {
		t.Fatal(e)
	}
	standardSecret, standardPublic, e := master.DeriveStandard(ctx, genesis, 0, 0, 0, native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer standardSecret.Close()
	defer standardPublic.Close()
	standardBytes, e := standardPublic.Export(ctx)
	if e != nil {
		t.Fatal(e)
	}
	standardProgram, e := standardPublic.StandardCommitment(ctx)
	if e != nil {
		t.Fatal(e)
	}
	inputs := make([]wire.Input, 3)
	spent := make([]wire.SpentOutput, 3)
	members := []mercaweave.Member{}
	for i := range inputs {
		txid, _ := id.ParseTransactionID(fmt.Sprintf("%064x", i+1))
		point := id.Outpoint{Transaction: txid}
		inputs[i], _ = wire.NewInput(point, 0xffffffff, nil, nil)
		script := append([]byte{0x52, 32}, standardProgram...)
		if i != 1 {
			nonce, e := master.AddressNonce(ctx, genesis, 0, 0, 0, uint32(i))
			if e != nil {
				t.Fatal(e)
			}
			program, e := groupPublic.MercaWeaveCommitment(ctx, genesis, nonce)
			if e != nil {
				t.Fatal(e)
			}
			script = append([]byte{0x53, 32}, program...)
			member, e := mercaweave.NewMember(uint32(i), public, nonce)
			if e != nil {
				t.Fatal(e)
			}
			members = append(members, member)
		}
		amount, _ := amounts.New(10000)
		spent[i], e = wire.NewSpentOutput(point, amount, script, nil)
		if e != nil {
			t.Fatal(e)
		}
	}
	destination, _ := addresses.New(profile, 2, standardProgram)
	amount, _ := amounts.New(14994)
	recipient, _ := wire.NewRecipient(destination, amount)
	prepared, e := mercaweave.Construct(ctx, library, profile, inputs, []wire.Recipient{recipient, recipient}, spent, []mercaweave.Member{members[1], members[0]}, mercaweave.ConstructOptions{CandidateHeight: 1})
	if e != nil {
		t.Fatal(e)
	}
	if len(prepared.Groups()) != 1 || prepared.Groups()[0].Anchor() != 0 || prepared.VerificationCost() != 10 {
		t.Fatal("actual grouping/cost")
	}
	digests, e := crypto.GroupedDigests(ctx, library, prepared)
	if e != nil {
		t.Fatal(e)
	}
	signature, e := groupSecret.Sign(ctx, digests.Authorization()[0], []byte(crypto.GroupSignatureContext))
	if e != nil {
		t.Fatal(e)
	}
	standardDigest, e := crypto.StandardAuthDigest(ctx, library, profile, prepared.Transaction(), spent, 1)
	if e != nil {
		t.Fatal(e)
	}
	standardSignature, e := standardSecret.Sign(ctx, standardDigest, []byte(crypto.StandardSignatureContext))
	if e != nil {
		t.Fatal(e)
	}
	standard := make([][][]byte, 3)
	standard[1] = [][]byte{standardSignature, standardBytes}
	raw, e := mercaweave.AttachSignatures(prepared, [][]byte{signature}, standard)
	if e != nil {
		t.Fatal(e)
	}
	valid, e := crypto.VerifyGrouped(ctx, library, prepared, raw)
	if e != nil || !valid {
		t.Fatal("new native grouped/mixed signature", e)
	}
	standard[1][0][0] ^= 1
	bad, e := mercaweave.AttachSignatures(prepared, [][]byte{signature}, standard)
	if e != nil {
		t.Fatal(e)
	}
	if valid, e = crypto.VerifyGrouped(ctx, library, prepared, bad); e != nil || valid {
		t.Fatal("non-grouped authority bypass", e)
	}
	if _, e = mercaweave.AttachSignatures(prepared, [][]byte{signature}, nil); !errors.Is(e, sdk.CAPABILITY_UNAVAILABLE) {
		t.Fatal("missing Standard PQ authority", e)
	}
	if _, e = mercaweave.Construct(ctx, library, profile, inputs, []wire.Recipient{recipient}, spent, []mercaweave.Member{members[0], members[0]}, mercaweave.ConstructOptions{}); !errors.Is(e, sdk.MISSING_PREVOUT) {
		t.Fatal("duplicate membership", e)
	}
	inactive, _ := network.New(network.Regtest, network.Options{})
	if _, e = mercaweave.Construct(ctx, library, inactive, inputs, []wire.Recipient{recipient}, spent, members, mercaweave.ConstructOptions{CandidateHeight: 0}); !errors.Is(e, sdk.CAPABILITY_UNAVAILABLE) {
		t.Fatal("activation bypass", e)
	}
}
