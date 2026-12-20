// SPDX-License-Identifier: MIT
package canonical

import (
	"encoding/json"
	"testing"
)

func TestAcceptedASCIIRecordFormat(t *testing.T) {
	v := map[string]any{"é": "日本語😀\x7f", "a": []any{int64(178), true, nil, "<>&", json.Number("18446744073709551615")}}
	raw, e := Encode(v, 4096)
	want := `{"a":[178,true,null,"<>&",18446744073709551615],"\u00e9":"\u65e5\u672c\u8a9e\ud83d\ude00\u007f"}`
	if e != nil || string(raw) != want {
		t.Fatal(string(raw), want, e)
	}
	for _, v := range []any{float64(1), json.Number("-0"), json.Number("1.0"), json.Number("1e2"), "\xed\xa0\x80"} {
		if _, e = Encode(v, 4096); e == nil {
			t.Fatal("noncanonical record accepted")
		}
	}
}
