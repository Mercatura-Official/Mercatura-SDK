// SPDX-License-Identifier: MIT
package mercaweave_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

func TestActualNativePortableGroupRecordsAndIndependentlyPinnedMonitoring(t *testing.T) {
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
	entries := make([]mercaweave.Entry, 0, 128)
	for group := uint32(0); group < 2; group++ {
		secret, public, e := master.DeriveMercaWeave(ctx, genesis, 0, 0, group, native.SecretOptions{})
		if e != nil {
			t.Fatal(e)
		}
		bytes, e := public.Export(ctx)
		secret.Close()
		public.Close()
		if e != nil {
			t.Fatal(e)
		}
		for position := uint32(0); position < 64; position++ {
			nonce, e := master.AddressNonce(ctx, genesis, 0, 0, group, position)
			if e != nil {
				t.Fatal(e)
			}
			entry, e := mercaweave.NewEntry(0, 0, group, position, bytes, nonce)
			if e != nil {
				t.Fatal(e)
			}
			entries = append(entries, entry)
		}
	}
	provisional, e := mercaweave.NewRecords(profile, entries, make([]byte, 48))
	if e != nil {
		t.Fatal(e)
	}
	metadata, e := provisional.Metadata()
	if e != nil {
		t.Fatal(e)
	}
	mac, e := master.GroupRecordsMAC(ctx, genesis, metadata)
	if e != nil {
		t.Fatal(e)
	}
	records, e := mercaweave.NewRecords(profile, entries, mac)
	if e != nil {
		t.Fatal(e)
	}
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	if len(encoded) != 8+4+4+4+32+1+1997*128+48 {
		t.Fatal("portable record framing", len(encoded))
	}
	parsed, e := mercaweave.ParseRecords(encoded, profile)
	if e != nil {
		t.Fatal(e)
	}
	if e = parsed.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{}); e != nil {
		t.Fatal("actual native MAC/derivation", e)
	}
	if e = parsed.VerifyPublic(ctx, library); e != nil {
		t.Fatal(e)
	}
	if e = parsed.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{MaximumGroups: 1}); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("group verification work bound", e)
	}
	other, _ := network.New(network.Mainnet, network.Options{})
	if _, e = mercaweave.ParseRecords(encoded, other); !errors.Is(e, sdk.RECOVERY_NETWORK_MISMATCH) {
		t.Fatal("record genesis binding", e)
	}
	modified := bytes.Clone(encoded)
	modified[len(modified)-1] ^= 1
	bad, e := mercaweave.ParseRecords(modified, profile)
	if e != nil {
		t.Fatal("format is independent from authentication", e)
	}
	if e = bad.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{}); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("record MAC tamper", e)
	}
	if _, e = mercaweave.NewRecords(profile, []mercaweave.Entry{entries[64], entries[0]}, mac); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("incomplete reservation ordering accepted", e)
	}
	secret, public, e := master.DeriveStandard(ctx, genesis, 0, 1, 0, native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	message, e := records.Serialized()
	if e != nil {
		t.Fatal(e)
	}
	signature, e := secret.Sign(ctx, message, []byte(mercaweave.MonitoringSignatureContext))
	if e != nil {
		t.Fatal(e)
	}
	publicBytes, e := public.Export(ctx)
	if e != nil {
		t.Fatal(e)
	}
	certificate, e := mercaweave.NewMonitoringCertificate(publicBytes, signature)
	if e != nil {
		t.Fatal(e)
	}
	proof, e := certificate.Encode()
	if e != nil || len(proof) != 5265 {
		t.Fatal("certificate framing", e)
	}
	copy, e := mercaweave.ParseMonitoringCertificate(proof)
	if e != nil {
		t.Fatal(e)
	}
	trusted, e := public.StandardCommitment(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = copy.Verify(ctx, records, library, trusted); e != nil {
		t.Fatal("independent monitoring pin", e)
	}
	if e = copy.Verify(ctx, records, library, bytes.Repeat([]byte{12}, 32)); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("arbitrary embedded signer trusted", e)
	}
	if e = copy.Verify(ctx, bad, library, trusted); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("certificate changed records", e)
	}
}

func TestPortableGroupRecordStructuralBudgetsAndImmutableAccessors(t *testing.T) {
	profile := activeRegtest(t)
	public := bytes.Repeat([]byte{7}, 1952)
	nonce := bytes.Repeat([]byte{8}, 32)
	entry, e := mercaweave.NewEntry(0, 0, 0, 0, public, nonce)
	if e != nil {
		t.Fatal(e)
	}
	public[0] = 0
	nonce[0] = 0
	records, e := mercaweave.NewRecords(profile, []mercaweave.Entry{entry}, make([]byte, 48))
	if e != nil {
		t.Fatal(e)
	}
	copy := records.Entries()
	copy[0] = mercaweave.Entry{}
	mac := records.MAC()
	mac[0] = 99
	if records.Entries()[0].PublicKey()[0] != 7 || records.Entries()[0].Nonce()[0] != 8 || records.MAC()[0] != 0 {
		t.Fatal("caller invalidates immutable records")
	}
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	if len(encoded) != 2098 {
		t.Fatal("single record minimum", len(encoded))
	}
	for _, raw := range [][]byte{nil, encoded[:2097], append(bytes.Clone(encoded), 0), make([]byte, mercaweave.MaximumRecordFileBytes+1)} {
		if _, e = mercaweave.ParseRecords(raw, profile); e == nil {
			t.Fatal("malformed/bounded file accepted")
		}
	}
	if _, e = mercaweave.NewRecords(profile, make([]mercaweave.Entry, 4097), make([]byte, 48)); e == nil {
		t.Fatal("bounded record count")
	}
	if _, e = mercaweave.NewEntry(0, 3, 0, 0, entry.PublicKey(), entry.Nonce()); e == nil {
		t.Fatal("purpose width")
	}
	if _, e = mercaweave.NewEntry(0, 0, 0, 64, entry.PublicKey(), entry.Nonce()); e == nil {
		t.Fatal("deterministic group width")
	}
	if _, e = mercaweave.ParseMonitoringCertificate(make([]byte, 5264)); e == nil {
		t.Fatal("certificate truncation")
	}
}
