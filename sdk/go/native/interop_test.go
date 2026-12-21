// SPDX-License-Identifier: MIT
package native

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
	"os"
	"path/filepath"
	"testing"
)

type nativeVectors struct {
	Seed, Genesis string
	LibrarySHA256 string `json:"library_sha256"`
	Hashes        []struct{ Data, Key, Tag, SHA256, SHA3, Double, Tagged, HMAC, PQH string }
	HKDF          []struct {
		Length                  int
		IKM, Salt, Info, Output string
	}
	Derivations []struct {
		ID, Network, Genesis, Public, Commitment, Message, Context, Signature string
		Group                                                                 bool
		Account, Purpose, Index                                               uint32
		Nonce                                                                 *string
	}
	Portable []struct {
		Format   uint32
		Metadata []uint32
		Record   string
	}
	Records []struct {
		Count          int
		MetadataSHA256 string `json:"metadata_sha256"`
		MAC            string
	}
	Encryption struct {
		Password                          string
		KeyContext                        string `json:"key_context"`
		SeedContext                       string `json:"seed_context"`
		BackupContext                     string `json:"backup_context"`
		Wrapped, Sealed, Chunk, Plaintext string
	}
}

func vectorData(t testing.TB, text string) []byte {
	t.Helper()
	raw, e := hex.DecodeString(text)
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func recordMetadata(genesis Genesis, count int) []byte {
	raw := make([]byte, 8)
	binary.LittleEndian.PutUint32(raw[:4], 1)
	binary.LittleEndian.PutUint32(raw[4:8], 1)
	raw = append(raw, genesis[:]...)
	raw = append(raw, wire.Compact(uint64(count))...)
	return append(raw, make([]byte, 1997*count)...)
}
func writeOwnedVector(t *testing.T, path string, value any) {
	t.Helper()
	if !filepath.IsAbs(path) {
		t.Fatal("owned vector export requires an absolute path")
	}
	stat, e := os.Lstat(filepath.Dir(path))
	if e != nil || !stat.IsDir() || stat.Mode().Perm()&0077 != 0 {
		t.Fatal("owned vector export requires a private direct parent", e)
	}
	raw, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.Write(append(raw, '\n')); e == nil {
		e = file.Sync()
	}
	file.Close()
	if e != nil {
		t.Fatal(e)
	}
}
func TestThreeLanguageNativePrimitivesAndPortableFormats(t *testing.T) {
	raw, e := os.ReadFile("testdata/interop.json")
	if e != nil {
		t.Fatal(e)
	}
	var vectors nativeVectors
	if e = json.Unmarshal(raw, &vectors); e != nil {
		t.Fatal(e)
	}
	// Reuse the exact artifact that produced the retained vectors. The
	// regular native suite still checks the current release artifact.
	config := Config{ExpectedSHA256: vectors.LibrarySHA256}
	var l *Library
	if path := os.Getenv("SDK10_NATIVE_INTEROP_LIBRARY"); path != "" {
		config.Path = path
		l = testLibraryWithConfig(t, config)
	} else {
		l = testLibrary(t, config)
	}
	if vectors.LibrarySHA256 != l.Info().SHA256 {
		t.Fatal("interop artifact identity differs")
	}
	ctx := context.Background()
	seed, e := l.ImportMasterSeed(ctx, vectorData(t, vectors.Seed), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	genesis := Genesis{}
	copy(genesis[:], vectorData(t, vectors.Genesis))
	signatures := []map[string]any{}
	exports := map[string]any{"source": "Go native binding; owned public synthetic test material", "library_sha256": l.Info().SHA256, "seed": vectors.Seed, "genesis": vectors.Genesis}
	for i, v := range vectors.Hashes {
		t.Run("hashes_"+stringSize(i), func(t *testing.T) {
			data, key, tag := vectorData(t, v.Data), vectorData(t, v.Key), vectorData(t, v.Tag)
			calls := []struct {
				expected string
				call     func() ([]byte, error)
			}{{v.SHA256, func() ([]byte, error) { return l.SHA256(ctx, data) }}, {v.SHA3, func() ([]byte, error) { return l.SHA3_384(ctx, data) }}, {v.Double, func() ([]byte, error) { return l.DoubleSHA256(ctx, data) }}, {v.Tagged, func() ([]byte, error) { return l.TaggedSHA256(ctx, tag, data) }}, {v.HMAC, func() ([]byte, error) { return l.HMACSHA3_384(ctx, key, data) }}, {v.PQH, func() ([]byte, error) { return l.PQH384(ctx, tag, data) }}}
			for _, c := range calls {
				result, e := c.call()
				if e != nil || hex.EncodeToString(result) != c.expected {
					t.Fatal("Python/Go native primitive parity", e)
				}
			}
		})
	}
	for _, v := range vectors.HKDF {
		t.Run("hkdf_"+stringSize(v.Length), func(t *testing.T) {
			result, e := l.HKDFSHA3_384(ctx, vectorData(t, v.IKM), vectorData(t, v.Salt), vectorData(t, v.Info), v.Length)
			if e != nil || hex.EncodeToString(result) != v.Output {
				t.Fatal("Python/Go bounded KDF parity", e)
			}
		})
	}
	for _, v := range vectors.Derivations {
		t.Run(v.ID, func(t *testing.T) {
			g := Genesis{}
			copy(g[:], vectorData(t, v.Genesis))
			var secret *SecretKey
			var public *PublicKey
			var e error
			if v.Group {
				secret, public, e = seed.DeriveMercaWeave(ctx, g, v.Account, v.Purpose, v.Index, SecretOptions{})
			} else {
				secret, public, e = seed.DeriveStandard(ctx, g, v.Account, v.Purpose, v.Index, SecretOptions{})
			}
			if e != nil {
				t.Fatal(e)
			}
			defer secret.Close()
			defer public.Close()
			publicBytes, e := public.Export(ctx)
			if e != nil || hex.EncodeToString(publicBytes) != v.Public {
				t.Fatal("network/coordinate/public-key parity", e)
			}
			var commitment []byte
			if v.Group {
				nonce, e := seed.AddressNonce(ctx, g, v.Account, v.Purpose, v.Index, 63)
				if e != nil || v.Nonce == nil || hex.EncodeToString(nonce) != *v.Nonce {
					t.Fatal("nonce parity", e)
				}
				commitment, e = public.MercaWeaveCommitment(ctx, g, nonce)
			} else {
				commitment, e = public.StandardCommitment(ctx)
			}
			if e != nil || hex.EncodeToString(commitment) != v.Commitment {
				t.Fatal("commitment parity", e)
			}
			message, signatureContext := vectorData(t, v.Message), vectorData(t, v.Context)
			valid, e := public.Verify(ctx, message, vectorData(t, v.Signature), signatureContext)
			if e != nil || !valid {
				t.Fatal("accepted Python randomized signature did not verify in Go", e)
			}
			signature, e := secret.Sign(ctx, message, signatureContext)
			if e != nil {
				t.Fatal(e)
			}
			signatures = append(signatures, map[string]any{"id": v.ID, "public": v.Public, "message": v.Message, "context": v.Context, "signature": hex.EncodeToString(signature)})
		})
	}
	portable := []map[string]any{}
	for _, v := range vectors.Portable {
		t.Run("portable_"+stringSize(int(v.Format)), func(t *testing.T) {
			format := PortableFormat(v.Format)
			var metadata *SeedMetadata
			if format == PortableSeed {
				metadata = &SeedMetadata{v.Metadata[0], v.Metadata[1], v.Metadata[2]}
			}
			record, e := seed.ExportPortable(ctx, genesis, format, metadata, true)
			if e != nil || hex.EncodeToString(record) != v.Record {
				t.Fatal("canonical Go recovery export differs", e)
			}
			restored, actual, e := l.ImportPortable(ctx, vectorData(t, v.Record), genesis, format, SecretOptions{})
			if e != nil {
				t.Fatal(e)
			}
			defer restored.Close()
			contents, e := restored.ExportSecret(ctx, true)
			if e != nil || !bytes.Equal(contents, vectorData(t, vectors.Seed)) {
				t.Fatal("portable seed interchange", e)
			}
			if metadata != nil && *metadata != actual {
				t.Fatal("portable metadata")
			}
			portable = append(portable, map[string]any{"format": v.Format, "metadata": v.Metadata, "record": hex.EncodeToString(record)})
		})
	}
	for _, v := range vectors.Records {
		t.Run("records_"+stringSize(v.Count), func(t *testing.T) {
			metadata := recordMetadata(genesis, v.Count)
			hash := sha256.Sum256(metadata)
			if hex.EncodeToString(hash[:]) != v.MetadataSHA256 {
				t.Fatal("exact record framing differs")
			}
			mac, e := seed.GroupRecordsMAC(ctx, genesis, metadata)
			if e != nil || hex.EncodeToString(mac) != v.MAC {
				t.Fatal("opaque record authentication parity", e)
			}
		})
	}
	t.Run("authenticated_native_envelopes", func(t *testing.T) {
		v := vectors.Encryption
		password, keyContext, seedContext, backupContext := vectorData(t, v.Password), vectorData(t, v.KeyContext), vectorData(t, v.SeedContext), vectorData(t, v.BackupContext)
		key, e := l.UnwrapWalletKey(ctx, password, keyContext, vectorData(t, v.Wrapped), SecretOptions{})
		if e != nil {
			t.Fatal("Python wallet-key envelope in Go", e)
		}
		defer key.Close()
		restored, e := key.OpenSeed(ctx, seedContext, vectorData(t, v.Sealed), SecretOptions{})
		if e != nil {
			t.Fatal(e)
		}
		defer restored.Close()
		contents, e := restored.ExportSecret(ctx, true)
		if e != nil || hex.EncodeToString(contents) != vectors.Seed {
			t.Fatal("Python encrypted seed in Go", e)
		}
		chunk, e := key.OpenChunk(ctx, vectorData(t, v.Chunk), backupContext)
		if e != nil || hex.EncodeToString(chunk) != v.Plaintext {
			t.Fatal("Python authenticated backup chunk in Go", e)
		}
		newKey, e := l.GenerateWalletKey(ctx, SecretOptions{})
		if e != nil {
			t.Fatal(e)
		}
		defer newKey.Close()
		wrapped, e := newKey.Wrap(ctx, password, keyContext)
		if e != nil {
			t.Fatal(e)
		}
		sealed, e := newKey.SealSeed(ctx, seed, seedContext)
		if e != nil {
			t.Fatal(e)
		}
		cipher, e := newKey.SealChunk(ctx, vectorData(t, v.Plaintext), backupContext)
		if e != nil {
			t.Fatal(e)
		}
		exports["encryption"] = map[string]any{"password": v.Password, "key_context": v.KeyContext, "seed_context": v.SeedContext, "backup_context": v.BackupContext, "wrapped": hex.EncodeToString(wrapped), "sealed": hex.EncodeToString(sealed), "chunk": hex.EncodeToString(cipher), "plaintext": v.Plaintext}
	})
	exports["signatures"] = signatures
	exports["portable"] = portable
	if target := os.Getenv("SDK10_NATIVE_GO_EXPORT"); target != "" && !t.Failed() {
		writeOwnedVector(t, target, exports)
	}
}
func TestAcceptedTypeScriptNativeExports(t *testing.T) {
	path := os.Getenv("SDK10_NATIVE_TS_EXPORT")
	if path == "" {
		t.Skip("maintainer-owned reverse TypeScript fixture qualification executes separately")
	}
	l := testLibrary(t)
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var exported struct {
		Seed, Genesis string
		Signatures    []struct{ ID, Public, Message, Context, Signature string }
		Portable      []struct {
			Format uint32
			Record string
		}
		Encryption struct {
			Password                          string
			KeyContext                        string `json:"key_context"`
			SeedContext                       string `json:"seed_context"`
			BackupContext                     string `json:"backup_context"`
			Wrapped, Sealed, Chunk, Plaintext string
		}
	}
	if e = json.Unmarshal(raw, &exported); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	for _, v := range exported.Signatures {
		t.Run(v.ID, func(t *testing.T) {
			key, e := l.ImportPublicKey(ctx, vectorData(t, v.Public))
			if e != nil {
				t.Fatal(e)
			}
			defer key.Close()
			valid, e := key.Verify(ctx, vectorData(t, v.Message), vectorData(t, v.Signature), vectorData(t, v.Context))
			if e != nil || !valid {
				t.Fatal("TypeScript signature did not verify in Go", e)
			}
		})
	}
	genesis := Genesis{}
	copy(genesis[:], vectorData(t, exported.Genesis))
	for _, v := range exported.Portable {
		restored, _, e := l.ImportPortable(ctx, vectorData(t, v.Record), genesis, PortableFormat(v.Format), SecretOptions{})
		if e != nil {
			t.Fatal(e)
		}
		plain, e := restored.ExportSecret(ctx, true)
		restored.Close()
		if e != nil || hex.EncodeToString(plain) != exported.Seed {
			t.Fatal("TypeScript portable recovery in Go", e)
		}
	}
	v := exported.Encryption
	key, e := l.UnwrapWalletKey(ctx, vectorData(t, v.Password), vectorData(t, v.KeyContext), vectorData(t, v.Wrapped), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer key.Close()
	seed, e := key.OpenSeed(ctx, vectorData(t, v.SeedContext), vectorData(t, v.Sealed), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	plain, e := seed.ExportSecret(ctx, true)
	if e != nil || hex.EncodeToString(plain) != exported.Seed {
		t.Fatal("TypeScript encrypted custody in Go", e)
	}
	chunk, e := key.OpenChunk(ctx, vectorData(t, v.Chunk), vectorData(t, v.BackupContext))
	if e != nil || hex.EncodeToString(chunk) != v.Plaintext {
		t.Fatal("TypeScript backup envelope in Go", e)
	}
}
