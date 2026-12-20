// SPDX-License-Identifier: MIT
package native

import (
	"bytes"
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"testing"
)

func FuzzPortableRecordAuthenticationAndOwnership(f *testing.F) {
	l := testLibrary(f)
	profile, err := network.New(network.Regtest, network.Options{})
	if err != nil {
		f.Fatal(err)
	}
	genesis, err := GenesisFromNetwork(profile)
	if err != nil {
		f.Fatal(err)
	}
	seed, err := l.ImportMasterSeed(context.Background(), publicSeed(), SecretOptions{})
	if err != nil {
		f.Fatal(err)
	}
	for _, format := range []PortableFormat{PortableSeed, PortableKey} {
		var metadata *SeedMetadata
		if format == PortableSeed {
			metadata = &SeedMetadata{}
		}
		record, err := seed.ExportPortable(context.Background(), genesis, format, metadata, true)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(uint8(format), record)
	}
	seed.Close()
	f.Add(uint8(1), []byte("owned malformed portable record"))
	f.Fuzz(func(t *testing.T, form uint8, record []byte) {
		if len(record) > 160 {
			return
		}
		format := PortableFormat(form)
		seed, metadata, err := l.ImportPortable(context.Background(), record, genesis, format, SecretOptions{})
		if err == nil {
			var fields *SeedMetadata
			if format == PortableSeed {
				fields = &metadata
			}
			again, err := seed.ExportPortable(context.Background(), genesis, format, fields, true)
			seed.Close()
			if err != nil || !bytes.Equal(record, again) {
				t.Fatal("accepted noncanonical portable record", err)
			}
		}
		if l.Resources().LiveHandles != 0 || l.Resources().ReservedHandles != 0 {
			t.Fatal("portable import leaked native authority")
		}
	})
}
