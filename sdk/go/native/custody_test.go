// SPDX-License-Identifier: MIT
package native

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"testing"
)

func custodyBinding(kind uint32) []byte {
	r := make([]byte, 112)
	copy(r, []byte("SDK6CTX1"))
	for i := 8; i < 104; i++ {
		r[i] = byte(i)
	}
	binary.LittleEndian.PutUint32(r[104:108], kind)
	binary.LittleEndian.PutUint32(r[108:], 1)
	return r
}
func backupBinding() []byte {
	r := make([]byte, 112)
	copy(r, []byte("SDK6BAK1"))
	for i := 8; i < len(r); i++ {
		r[i] = byte(i)
	}
	return r
}
func TestAuthenticatedNativeCustodyAndPasswordWrapping(t *testing.T) {
	l := testLibrary(t)
	ctx := context.Background()
	profile, e := l.WalletCryptoProfile(ctx)
	if e != nil || profile.MemoryKiB != 65536 || profile.Passes != 3 || profile.Lanes != 4 || profile.SaltBytes != 32 {
		t.Fatal("fixed password profile", e)
	}
	seed, e := l.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	key, e := l.GenerateWalletKey(ctx, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer key.Close()
	_, e = key.MemoryLocked(ctx)
	if e != nil {
		t.Fatal("actual native memory-lock observation", e)
	}
	password := []byte("owned synthetic native custody password")
	wrapped, e := key.Wrap(ctx, password, custodyBinding(0))
	if e != nil || len(wrapped) != 124 {
		t.Fatal("native key wrapping", e)
	}
	next, e := key.Wrap(ctx, password, custodyBinding(0))
	if e != nil || bytes.Equal(wrapped, next) {
		t.Fatal("fresh salt/nonce", e)
	}
	sealed, e := key.SealSeed(ctx, seed, custodyBinding(1))
	if e != nil || len(sealed) != 88 {
		t.Fatal("opaque seed sealing", e)
	}
	reopened, e := l.UnwrapWalletKey(ctx, password, custodyBinding(0), wrapped, SecretOptions{})
	if e != nil {
		t.Fatal("authenticated unwrap", e)
	}
	defer reopened.Close()
	plain, e := reopened.OpenSeed(ctx, custodyBinding(1), sealed, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer plain.Close()
	bytesOut, e := plain.ExportSecret(ctx, true)
	if e != nil || !bytes.Equal(bytesOut, publicSeed()) {
		t.Fatal("custody roundtrip", e)
	}
	if unexpected, e := l.UnwrapWalletKey(ctx, []byte("wrong"), custodyBinding(0), wrapped, SecretOptions{}); e == nil {
		unexpected.Close()
		t.Fatal("wrong password authenticated")
	}
	bad := bytes.Clone(sealed)
	bad[len(bad)-1] ^= 1
	if unexpected, e := reopened.OpenSeed(ctx, custodyBinding(1), bad, SecretOptions{}); e == nil {
		unexpected.Close()
		t.Fatal("corrupt encrypted seed published a handle")
	}
	wrongContext := custodyBinding(1)
	wrongContext[50] ^= 1
	if unexpected, e := reopened.OpenSeed(ctx, wrongContext, sealed, SecretOptions{}); e == nil {
		unexpected.Close()
		t.Fatal("wrong associated context authenticated")
	}
	if _, e = key.Wrap(ctx, nil, custodyBinding(0)); e == nil {
		t.Fatal("empty password")
	}
	if _, e = key.Wrap(ctx, password, custodyBinding(1)); e == nil {
		t.Fatal("custody kind substitution")
	}
	rewrapped, e := key.Wrap(ctx, []byte("new owned test password"), custodyBinding(0))
	if e != nil {
		t.Fatal(e)
	}
	changed, e := l.UnwrapWalletKey(ctx, []byte("new owned test password"), custodyBinding(0), rewrapped, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer changed.Close()
	same, e := changed.OpenSeed(ctx, custodyBinding(1), sealed, SecretOptions{})
	if e != nil {
		t.Fatal("password wrap changed underlying custody key", e)
	}
	same.Close()
}
func TestAuthenticatedNativeBackupChunksAndPortableRecords(t *testing.T) {
	l := testLibrary(t)
	ctx := context.Background()
	key, e := l.GenerateWalletKey(ctx, SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer key.Close()
	for _, length := range []int{0, 1, 65536, MaximumChunkBytes} {
		t.Run(stringSize(length), func(t *testing.T) {
			plain := bytes.Repeat([]byte{0xa5}, length)
			envelope, e := key.SealChunk(ctx, plain, backupBinding())
			if e != nil || len(envelope) != length+56 {
				t.Fatal("authenticated backup seal", e)
			}
			opened, e := key.OpenChunk(ctx, envelope, backupBinding())
			if e != nil || !bytes.Equal(plain, opened) {
				t.Fatal("authenticated backup open", e)
			}
			envelope[len(envelope)-1] ^= 1
			invalid, e := key.OpenChunk(ctx, envelope, backupBinding())
			if e == nil || len(invalid) != 0 {
				t.Fatal("unauthenticated plaintext escaped", e)
			}
		})
	}
	if _, e = key.SealChunk(ctx, make([]byte, MaximumChunkBytes+1), backupBinding()); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("chunk bound", e)
	}
	seed, e := l.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer seed.Close()
	genesis := Genesis{1, 2, 3}
	for _, format := range []PortableFormat{PortableSeed, PortableKey} {
		var metadata *SeedMetadata
		if format == PortableSeed {
			metadata = &SeedMetadata{4, 15, 23}
		}
		record, e := seed.ExportPortable(ctx, genesis, format, metadata, true)
		if e != nil {
			t.Fatal("existing portable format", e)
		}
		restored, observed, e := l.ImportPortable(ctx, record, genesis, format, SecretOptions{})
		if e != nil {
			t.Fatal(e)
		}
		data, e := restored.ExportSecret(ctx, true)
		restored.Close()
		if e != nil || !bytes.Equal(data, publicSeed()) {
			t.Fatal("portable recovered seed", e)
		}
		if metadata != nil && *metadata != observed {
			t.Fatal("portable issuance metadata changed")
		}
		if metadata == nil && observed != (SeedMetadata{}) {
			t.Fatal("private import metadata fabricated")
		}
		badGenesis := genesis
		badGenesis[0] ^= 1
		if unexpected, _, e := l.ImportPortable(ctx, record, badGenesis, format, SecretOptions{}); e == nil {
			unexpected.Close()
			t.Fatal("foreign recovery identity accepted")
		}
		record[len(record)-1] ^= 1
		if unexpected, _, e := l.ImportPortable(ctx, record, genesis, format, SecretOptions{}); e == nil {
			unexpected.Close()
			t.Fatal("corrupt portable authentication accepted")
		}
	}
}
