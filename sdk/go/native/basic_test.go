// SPDX-License-Identifier: MIT
package native

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testLibrary(t testing.TB, options ...Config) *Library {
	t.Helper()
	path := os.Getenv("SDK10_NATIVE_TEST_LIBRARY")
	if path == "" {
		path = filepath.Join("..", "..", "..", "build", "sdk-native-install", "lib", "libmercatura.so.1.0.1")
	}
	var config Config
	if len(options) != 0 {
		config = options[0]
	}
	config.Path = path
	return testLibraryWithConfig(t, config)
}

func testLibraryWithConfig(t testing.TB, config Config) *Library {
	t.Helper()
	if !Available() {
		t.Skip("native cgo qualification executes separately from RPC-only builds")
	}
	path, e := filepath.Abs(config.Path)
	if e != nil {
		t.Fatal(e)
	}
	config.Path = path
	library, e := Open(context.Background(), config)
	if e != nil {
		t.Fatal("qualified native artifact failed loading", e)
	}
	t.Cleanup(func() {
		if e := library.Close(); e != nil {
			t.Error(e)
		}
		if count := library.Resources().LiveHandles; count != 0 {
			t.Error("native child resources retained", count)
		}
	})
	return library
}
func publicSeed() []byte {
	v := make([]byte, 32)
	for i := range v {
		v[i] = byte(i)
	}
	return v
}
func TestExplicitNativeLoadAndKnownHashAnswers(t *testing.T) {
	library := testLibrary(t)
	info := library.Info()
	if info.ABIVersion != 65536 || info.Version != "1.0.1" || info.Capabilities != 1023 || !info.ReferenceArtifact || info.SHA256 != QualifiedLibrarySHA256 {
		t.Fatal("native ABI/provenance", info)
	}
	ctx := context.Background()
	for _, data := range [][]byte{nil, []byte("abc"), bytes.Repeat([]byte{255}, 4097)} {
		hash, e := library.SHA256(ctx, data)
		expected := sha256.Sum256(data)
		if e != nil || !bytes.Equal(hash, expected[:]) {
			t.Fatal("native SHA256 known answer", e)
		}
		double, e := library.DoubleSHA256(ctx, data)
		expected = sha256.Sum256(expected[:])
		if e != nil || !bytes.Equal(double, expected[:]) {
			t.Fatal("native doubleSHA256", e)
		}
	}
	for _, n := range []int{0, 1, 32, 1048576} {
		random, e := library.RandomBytes(ctx, n)
		if e != nil || len(random) != n {
			t.Fatal("secure native randomness length", e)
		}
	}
	if _, e := library.RandomBytes(ctx, 1048577); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("randomness resource bound", e)
	}
	for _, id := range []uint32{4, 9, 10} {
		domain, e := library.Domain(ctx, id)
		if e != nil || len(domain) == 0 {
			t.Fatal("native domain", e)
		}
		if e = library.ValidateProtocolContext(ctx, id, domain); e != nil {
			t.Fatal(e)
		}
		if e = library.ValidateProtocolContext(ctx, id, append(domain, 0)); e == nil {
			t.Fatal("altered protocol context accepted")
		}
	}
}
func TestOpaqueKeysRandomizedSignaturesAndVerificationDistinctions(t *testing.T) {
	library := testLibrary(t)
	ctx := context.Background()
	seed, e := library.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	secret, public, e := seed.Keypair(ctx, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	if _, e = secret.MemoryLocked(ctx); e != nil {
		t.Fatal("opaque secret memory policy unavailable", e)
	}
	if _, e = secret.ExportSecret(ctx, false); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("implicit expanded secret export", e)
	}
	pub, e := public.Export(ctx)
	if e != nil || len(pub) != 1952 {
		t.Fatal("public export", e)
	}
	again, e := secret.PublicKey(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer again.Close()
	againBytes, e := again.Export(ctx)
	if e != nil || !bytes.Equal(againBytes, pub) {
		t.Fatal("public ownership", e)
	}
	message := []byte("owned Go binding functional qualification")
	sigContext := []byte("Mercatura/PQAuth/v1")
	first, e := secret.Sign(ctx, message, sigContext)
	if e != nil || len(first) != 3309 {
		t.Fatal("native signature", e)
	}
	second, e := secret.Sign(ctx, message, sigContext)
	if e != nil || len(second) != 3309 || bytes.Equal(first, second) {
		t.Fatal("fresh randomized signing", e)
	}
	for _, signature := range [][]byte{first, second} {
		valid, e := public.Verify(ctx, message, signature, sigContext)
		if e != nil || !valid {
			t.Fatal("native verification", e)
		}
	}
	first[1] ^= 1
	if valid, e := public.Verify(ctx, message, first, sigContext); e != nil || valid {
		t.Fatal("invalid signature became inability/success", e)
	}
	if valid, e := public.Verify(ctx, message, second[:3308], sigContext); e == nil || valid {
		t.Fatal("invalid input collapsed to invalid-signature result")
	}
	if _, e = secret.Sign(ctx, message, make([]byte, 256)); e == nil {
		t.Fatal("oversized FIPS context")
	}
	if _, e = seed.ExportSecret(ctx, false); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("implicit seed export", e)
	}
	original, e := seed.ExportSecret(ctx, true)
	if e != nil || !bytes.Equal(original, publicSeed()) {
		t.Fatal("explicit seed export", e)
	}
	expanded, e := secret.ExportSecret(ctx, true)
	if e != nil || len(expanded) != 4032 {
		t.Fatal("explicit expanded secret export", e)
	}
	clear(expanded)
	for _, resource := range []any{library, seed, secret, public} {
		if raw, e := json.Marshal(resource); e == nil {
			t.Fatal("native handle serialized", string(raw))
		}
		text := fmt.Sprintf("%+v %#v", resource, resource)
		if !strings.Contains(text, "opaque") || strings.Contains(text, fmt.Sprintf("%x", original)) {
			t.Fatal("native diagnostic disclosure")
		}
	}
}
func TestNativeDerivationNetworksAndHandleTypeBoundaries(t *testing.T) {
	library := testLibrary(t)
	ctx := context.Background()
	seed, e := library.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	profile, _ := network.New(network.Regtest, network.Options{})
	genesis, e := GenesisFromNetwork(profile)
	if e != nil {
		t.Fatal(e)
	}
	for _, group := range []bool{false, true} {
		var secret *SecretKey
		var public *PublicKey
		if group {
			secret, public, e = seed.DeriveMercaWeave(ctx, genesis, 1, 2, 3, SecretOptions{})
		} else {
			secret, public, e = seed.DeriveStandard(ctx, genesis, 1, 1, 3, SecretOptions{})
		}
		if e != nil {
			t.Fatal(e)
		}
		if group {
			nonce, e := seed.AddressNonce(ctx, genesis, 1, 2, 3, 63)
			if e != nil || len(nonce) != 32 {
				t.Fatal(e)
			}
			commit, e := public.MercaWeaveCommitment(ctx, genesis, nonce)
			if e != nil || len(commit) != 32 {
				t.Fatal(e)
			}
		} else {
			commit, e := public.StandardCommitment(ctx)
			if e != nil || len(commit) != 32 {
				t.Fatal(e)
			}
		}
		secret.Close()
		public.Close()
	}
	if a, b, e := seed.DeriveStandard(ctx, genesis, 0, 2, 0, SecretOptions{}); e == nil {
		a.Close()
		b.Close()
		t.Fatal("unsupported branch")
	}
	if a, b, e := seed.DeriveMercaWeave(ctx, genesis, 0, 3, 0, SecretOptions{}); e == nil {
		a.Close()
		b.Close()
		t.Fatal("unsupported group purpose")
	}
	secret, public, e := seed.Keypair(ctx, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	wrong := &PublicKey{publicState: secret.resource()}
	if _, e = wrong.Export(ctx); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("wrong opaque handle kind entered C", e)
	}
	other := testLibrary(t)
	foreign, e := other.GenerateWalletKey(ctx, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer foreign.Close()
	if _, e = foreign.SealSeed(ctx, seed, make([]byte, 112)); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("cross-library native handle use", e)
	}
}
func TestAliasSafeCloseCapacityAndPredispatchCancellation(t *testing.T) {
	library := testLibrary(t, Config{MaximumHandles: 2})
	ctx := context.Background()
	seed, e := library.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if a, b, e := library.GenerateKeypair(ctx, SecretOptions{}); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		if a != nil {
			a.Close()
		}
		if b != nil {
			b.Close()
		}
		t.Fatal("live-handle budget", e)
	}
	alias := *seed
	alias.Close()
	if _, e = seed.ExportSecret(ctx, true); e == nil {
		t.Fatal("closed copied handle retained private authority")
	}
	secret, public, e := library.GenerateKeypair(ctx, SecretOptions{})
	if e != nil {
		t.Fatal("reclaimed bounded handle capacity", e)
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if value, e := secret.Sign(ctx, []byte("cancelled"), nil); e == nil || len(value) != 0 {
		t.Fatal("pre-dispatch cancellation", e)
	}
	secret.Close()
	public.Close()
	if resources := library.Resources(); resources.LiveHandles != 0 || resources.ReservedHandles != 0 || resources.ActiveOrQueued != 0 {
		t.Fatal("native cleanup accounting", resources)
	}
	copyOwner := *library
	copyOwner.Close()
	if !library.Closed() {
		t.Fatal("library alias did not revoke shared lifetime")
	}
	if _, e = library.GenerateMasterSeed(context.Background(), SecretOptions{}); e == nil {
		t.Fatal("closed library created secret")
	}
	var zeroSeed *MasterSeed
	if e = zeroSeed.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = zeroSeed.ExportSecret(context.Background(), true); e == nil {
		t.Fatal("nil native secret used")
	}
}
