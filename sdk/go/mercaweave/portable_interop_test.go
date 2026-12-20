// SPDX-License-Identifier: MIT
package mercaweave_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypt "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// Maintainer-only qualified historical artifacts are opt-in, never an
// application dependency. Exact hashes originate in accepted SDK9.10 receipts.
func TestAcceptedPortableGroupFormatsThreeLanguage(t *testing.T) {
	root := os.Getenv("SDK10_GROUP_FORMAT_ROOT")
	if root == "" {
		t.Skip("maintainer-owned accepted portable artifact directory not configured")
	}
	output := os.Getenv("SDK10_GROUP_FORMAT_OUTPUT")
	if output != "" {
		if e := os.MkdirAll(output, 0700); e != nil {
			t.Fatal(e)
		}
	}
	files := map[string]string{"NODE-cjs-PUBLIC.json": "5bebba3fd9b2ea4c28682d5eddd5097d288a6565f5f4e8b59f2f186a65ccb212", "NODE-esm-PUBLIC.json": "84eebbe609cfa5f45afe5ea105136ca19f6f9e5f76abe94ecec5a4e9c99ce223", "PYTHON-cjs-PUBLIC.json": "d27d49c3c8605765f4c37214a9a15e16501d77c5c9fa2b0537ddcdcb6204f588", "PYTHON-esm-PUBLIC.json": "139fb4bc7ee5aecc99cc737a7313d9ae3b051cca6bcfd06a0b0f2d78328cd707"}
	for name, expectedHash := range files {
		t.Run(name, func(t *testing.T) {
			library := nativeLibrary(t)
			ctx := context.Background()
			profile := activeRegtest(t)
			encoded, e := os.ReadFile(filepath.Join(root, name))
			if e != nil {
				t.Fatal(e)
			}
			hash := sha256.Sum256(encoded)
			if hex.EncodeToString(hash[:]) != expectedHash {
				t.Fatal("accepted portable vector hash changed")
			}
			var value struct {
				Records     string `json:"group_records"`
				Certificate string `json:"monitoring_certificate"`
				Trusted     string `json:"trusted_monitoring_commitment"`
				PSBT        string `json:"signed_psbt"`
				Raw         string `json:"raw"`
			}
			if e = json.Unmarshal(encoded, &value); e != nil {
				t.Fatal(e)
			}
			records, e := mercaweave.ParseRecords(unhex(t, value.Records), profile)
			if e != nil {
				t.Fatal(e)
			}
			certificate, e := mercaweave.ParseMonitoringCertificate(unhex(t, value.Certificate))
			if e != nil {
				t.Fatal(e)
			}
			if e = certificate.Verify(ctx, records, library, unhex(t, value.Trusted)); e != nil {
				t.Fatal(e)
			}
			master, e := library.ImportMasterSeed(ctx, bytes.Repeat([]byte{119}, 32), native.SecretOptions{})
			if e != nil {
				t.Fatal(e)
			}
			defer master.Close()
			if e = records.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{}); e != nil {
				t.Fatal(e)
			}
			if len(records.Entries()) != 128 {
				t.Fatal("portable ownership incomplete")
			}
			container, e := psbt.Parse(value.PSBT)
			if e != nil {
				t.Fatal(e)
			}
			maximum, _ := amounts.New(2000)
			rate, _ := amounts.NewFeeRate(1, 1)
			limits, _ := amounts.NewFeeLimits(maximum, rate)
			raw, e := container.FinalizeGrouped(ctx, library, profile, 201, psbt.FinalizeOptions{Limits: limits})
			if e != nil || !bytes.Equal(raw, unhex(t, value.Raw)) {
				t.Fatal("accepted randomized signatures/full previous transactions incompatible", e)
			}
			// Re-sign the same public synthetic construction with the existing native
			// engine. Randomized signatures need verification, not byte equality.
			inputs := container.Inputs()
			for i, entries := range inputs {
				var retained []psbt.Entry
				for _, entry := range entries {
					if bytes.Equal(entry.Key, psbt.GroupSignatureField()) || bytes.Equal(entry.Key, psbt.StandardSignatureField()) || bytes.Equal(entry.Key, []byte{8}) {
						continue
					}
					retained = append(retained, entry)
				}
				inputs[i] = retained
			}
			unsigned, e := psbt.New(container.Global(), inputs, container.Outputs())
			if e != nil {
				t.Fatal(e)
			}
			prepared, e := unsigned.PreparedGrouped(ctx, library, profile, 201, wire.TransactionResources{})
			if e != nil {
				t.Fatal(e)
			}
			digests, e := crypt.GroupedDigests(ctx, library, prepared)
			if e != nil {
				t.Fatal(e)
			}
			genesis, e := native.GenesisFromNetwork(profile)
			if e != nil {
				t.Fatal(e)
			}
			for i, group := range prepared.Groups() {
				index := uint32(0)
				if group.Anchor() != 0 {
					index = 1
				}
				secret, public, e := master.DeriveMercaWeave(ctx, genesis, 0, 0, index, native.SecretOptions{})
				if e != nil {
					t.Fatal(e)
				}
				actual, e := public.Export(ctx)
				if e != nil || !bytes.Equal(actual, group.PublicKey()) {
					secret.Close()
					public.Close()
					t.Fatal("group derivation mismatch", e)
				}
				signature, e := secret.Sign(ctx, digests.Authorization()[i], []byte(crypt.GroupSignatureContext))
				secret.Close()
				public.Close()
				if e != nil {
					t.Fatal(e)
				}
				unsigned, e = unsigned.WithGroupSignature(int(group.Anchor()), signature)
				if e != nil {
					t.Fatal(e)
				}
			}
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
			authority, e := crypt.NewStandardAuthorization(ctx, library, profile, prepared.Transaction(), prepared.PreviousOutputs())
			if e != nil {
				t.Fatal(e)
			}
			digest, e := authority.Digest(ctx, 3)
			if e != nil {
				t.Fatal(e)
			}
			signature, e := secret.Sign(ctx, digest, []byte(crypt.StandardSignatureContext))
			if e != nil {
				t.Fatal(e)
			}
			unsigned, e = unsigned.WithGroupedStandardSignature(3, publicBytes, signature)
			if e != nil {
				t.Fatal(e)
			}
			reverseRaw, e := unsigned.FinalizeGrouped(ctx, library, profile, 201, psbt.FinalizeOptions{Limits: limits})
			if e != nil {
				t.Fatal(e)
			}
			message, e := records.Serialized()
			if e != nil {
				t.Fatal(e)
			}
			monitoring, e := secret.Sign(ctx, message, []byte("Mercatura/PQGroupMonitoring/v1"))
			if e != nil {
				t.Fatal(e)
			}
			reverseCertificate, e := mercaweave.NewMonitoringCertificate(publicBytes, monitoring)
			if e != nil {
				t.Fatal(e)
			}
			certificateBytes, e := reverseCertificate.Encode()
			if e != nil {
				t.Fatal(e)
			}
			if e = reverseCertificate.Verify(ctx, records, library, unhex(t, value.Trusted)); e != nil {
				t.Fatal(e)
			}
			if output != "" {
				text, e := unsigned.Encoded()
				if e != nil {
					t.Fatal(e)
				}
				result := map[string]any{"schema_version": 1, "source_name": name, "source_sha256": expectedHash, "group_records": value.Records, "monitoring_certificate": hex.EncodeToString(certificateBytes), "trusted_monitoring_commitment": value.Trusted, "signed_psbt": text, "raw": hex.EncodeToString(reverseRaw), "txid": unsigned.Unsigned().ID().String(), "financial_authorization": false, "synthetic_public_seed_fixture_byte": 119}
				data, e := json.MarshalIndent(result, "", "  ")
				if e != nil {
					t.Fatal(e)
				}
				path := filepath.Join(output, "GO-"+name)
				file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
				if e != nil {
					t.Fatal(e)
				}
				_, writeError := file.Write(append(data, '\n'))
				syncError := file.Sync()
				closeError := file.Close()
				if writeError != nil || syncError != nil || closeError != nil {
					t.Fatal("portable reverse artifact publication failed", writeError, syncError, closeError)
				}
			}
		})
	}
}
