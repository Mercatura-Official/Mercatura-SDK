// SPDX-License-Identifier: MIT
package transactions

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestIdentifiersAndEligibility(t *testing.T) {
	text := strings.Repeat("01", 31) + "fe"
	tx, e := ParseTransactionID(text)
	if e != nil || tx.String() != text || tx.WireBytes()[0] != 0xfe {
		t.Fatal("hash byte order")
	}
	wire := tx.WireBytes()
	wire[0] = 0
	if tx.String() != text {
		t.Fatal("hash alias")
	}
	out, e := ParseOutpoint(text + ":4294967295")
	if e != nil || out.String() != text+":4294967295" {
		t.Fatal("outpoint boundary", e)
	}
	for _, s := range []string{text + ":01", text + ":-1", text + ":4294967296", strings.ToUpper(text) + ":0", text} {
		if _, e := ParseOutpoint(s); e == nil {
			t.Fatal("invalid outpoint", s)
		}
	}
	raw, e := json.Marshal(tx)
	var back TransactionID
	if e != nil || json.Unmarshal(raw, &back) != nil || back != tx {
		t.Fatal("typed JSON")
	}
	if json.Unmarshal([]byte(`"`+strings.ToUpper(text)+`"`), &back) == nil {
		t.Fatal("noncanonical hash")
	}
	if _, e := NewBlockHeight(-1); e == nil {
		t.Fatal("negative height")
	}
	if !Confirmations(100).CandidateEligible(true) || Confirmations(100).WalletEligible(true) || !Confirmations(101).WalletEligible(true) || Confirmations(-1).WalletEligible(false) || !Confirmations(-1).Conflicted() {
		t.Fatal("coinbase wallet/consensus distinction")
	}
	if _, e := hex.DecodeString(Hash256{}.String()); e != nil {
		t.Fatal(e)
	}
}
