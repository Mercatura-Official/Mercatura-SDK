// SPDX-License-Identifier: MIT
package mercaweave_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

func activeProfileForFuzz() (network.Parameters, error) {
	return network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
}

func FuzzPortableGroupRecordStructure(f *testing.F) {
	profile, e := activeProfileForFuzz()
	if e != nil {
		f.Fatal(e)
	}
	entry, e := mercaweave.NewEntry(0, 0, 0, 0, bytes.Repeat([]byte{1}, 1952), bytes.Repeat([]byte{2}, 32))
	if e != nil {
		f.Fatal(e)
	}
	records, e := mercaweave.NewRecords(profile, []mercaweave.Entry{entry}, make([]byte, 48))
	if e != nil {
		f.Fatal(e)
	}
	encoded, e := records.Encode()
	if e != nil {
		f.Fatal(e)
	}
	f.Add(encoded)
	f.Add([]byte("MCAPQGRP"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		r, e := mercaweave.ParseRecords(data, profile)
		if e != nil {
			return
		}
		out, e := r.Encode()
		if e != nil || !bytes.Equal(out, data) {
			t.Fatal("accepted structural record changed on exact roundtrip", e)
		}
		if len(r.Entries()) < 1 || len(r.Entries()) > 4096 {
			t.Fatal("record count escaped bounded grammar")
		}
	})
}
func TestAcceptedMaximumPortableGroupRecordStructure(t *testing.T) {
	root := os.Getenv("SDK10_GROUP_FORMAT_ROOT")
	if root == "" {
		t.Skip("maintainer-owned accepted maximum public format fixture not configured")
	}
	data, e := os.ReadFile(filepath.Join(root, "MAXIMUM_PUBLIC_GROUP_RECORDS.bin"))
	if e != nil {
		t.Fatal(e)
	}
	hash := sha256.Sum256(data)
	if hex.EncodeToString(hash[:]) != "3abe40de22abea06b19b6782c43ef81a23436ab1f9c420e2b46fbccc88bba527" {
		t.Fatal("accepted public boundary fixture changed")
	}
	profile, e := activeProfileForFuzz()
	if e != nil {
		t.Fatal(e)
	}
	r, e := mercaweave.ParseRecords(data, profile)
	if e != nil || len(r.Entries()) != 4096 || len(data) != 8179815 {
		t.Fatal("accepted 4096-record boundary", e)
	}
	encoded, e := r.Encode()
	if e != nil || !bytes.Equal(encoded, data) {
		t.Fatal("maximum format bytes changed", e)
	}
	if _, e = mercaweave.ParseRecords(append(data, 0), profile); e == nil {
		t.Fatal("over-budget record accepted")
	}
}
