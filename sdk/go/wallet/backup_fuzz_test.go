// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

// Structural parsing only: no authentication, algorithm analysis or private work.
func FuzzBoundedAuthenticatedBackupHeader(f *testing.F) {
	profile, _ := network.New(network.Regtest, network.Options{})
	identity, _ := NewIdentity("40000000-0000-4000-8000-000000000009", Private, profile, strings.Repeat("01", 32))
	encoded, _ := identity.Encode()
	header, _ := walletJSON(map[string]any{"version": 1, "backup_id": "40000000-0000-4000-8000-000000000009", "category": "FULL_ENCRYPTED_WALLET", "identity": encoded, "chunk_bytes": 65536, "files": []any{map[string]any{"name": "wallet.sqlite", "size": 4096, "sha256": strings.Repeat("01", 32)}}, "fingerprint": []int{1, 2, 3, 4, 5}, "wrapped_key": strings.Repeat("02", 124)}, 8192)
	valid := binary.LittleEndian.AppendUint32([]byte(backupMagic), uint32(len(header)))
	valid = append(valid, header...)
	f.Add(valid)
	f.Add([]byte(backupMagic))
	f.Add([]byte("MCA6BKP1\xff\xff\xff\xff"))
	policy, _ := (BackupPolicy{}).normalized()
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 65536 {
			return
		}
		h, e := parseBackupHeader(bytes.NewReader(raw), policy, profile)
		if e != nil {
			return
		}
		if !h.identity.Network().Equal(profile) || h.chunk < 4096 || h.chunk > 1048576 || len(h.wrapped) != 124 || len(h.files) < 1 || len(h.files) > 2 {
			t.Fatal("accepted header violates structural bounds")
		}
		total := int64(0)
		for i, file := range h.files {
			expected := "wallet.sqlite"
			if i == 1 {
				expected = "journal.sqlite"
			}
			if file.name != expected || file.size < 4096 || file.size > policy.maximum-total {
				t.Fatal("accepted file exceeds canonical budget")
			}
			total += file.size
		}
	})
}
