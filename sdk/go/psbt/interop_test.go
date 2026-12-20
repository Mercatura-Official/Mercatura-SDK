// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestThreeLanguagePSBTVectors(t *testing.T) {
	raw, e := os.ReadFile("../transactions/wire/testdata/interop.json")
	if e != nil {
		t.Fatal(e)
	}
	var vectors struct {
		PSBT []struct{ ID, Encoded, Unsigned, Canonical, Units, Script string }
	}
	if e = json.Unmarshal(raw, &vectors); e != nil {
		t.Fatal(e)
	}
	for _, v := range vectors.PSBT {
		t.Run(v.ID, func(t *testing.T) {
			p, e := Parse(v.Encoded)
			if e != nil {
				t.Fatal(e)
			}
			spent, e := p.PreviousOutputs(true)
			if e != nil || len(spent) != 1 || strconv.FormatInt(spent[0].Amount().Units(), 10) != v.Units || hex.EncodeToString(spent[0].Script()) != v.Script {
				t.Fatal("three-language previous evidence", e)
			}
			unsigned, e := hex.DecodeString(v.Unsigned)
			if e != nil || !bytes.Equal(p.Unsigned().Raw(), unsigned) {
				t.Fatal("unsigned bytes", e)
			}
			constructed, e := New(p.Global(), p.Inputs(), p.Outputs())
			if e != nil {
				t.Fatal(e)
			}
			encoded, e := constructed.Encoded()
			if e != nil || encoded != v.Canonical {
				t.Fatal("Go canonical export differs from accepted Python/TypeScript", e)
			}
		})
	}
}
