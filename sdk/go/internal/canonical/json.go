// SPDX-License-Identifier: MIT
// Package canonical encodes the accepted sorted ASCII exact JSON record format.
package canonical

import (
	"bytes"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"math/big"
	"reflect"
	"slices"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

func quote(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", failure.New(sdk.INVALID_ENCODING)
	}
	var b bytes.Buffer
	b.WriteByte('"')
	escape := func(n rune) {
		b.WriteString(`\u`)
		s := strconv.FormatInt(int64(n), 16)
		for range 4 - len(s) {
			b.WriteByte('0')
		}
		b.WriteString(s)
	}
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 32 || r >= 127 {
				if r > 65535 {
					a, z := utf16.EncodeRune(r)
					escape(a)
					escape(z)
				} else {
					escape(r)
				}
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String(), nil
}
func Encode(value any, maximum int) ([]byte, error) {
	if maximum < 1 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	var out bytes.Buffer
	emit := func(s string) error {
		if len(s) > maximum-out.Len() {
			return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		out.WriteString(s)
		return nil
	}
	var write func(any, int) error
	write = func(value any, depth int) error {
		if depth > 64 {
			return failure.New(sdk.JSON_DEPTH_LIMIT_EXCEEDED)
		}
		switch v := value.(type) {
		case nil:
			return emit("null")
		case bool:
			return emit(strconv.FormatBool(v))
		case string:
			if len(v) > maximum {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			s, e := quote(v)
			if e != nil {
				return e
			}
			return emit(s)
		case json.Number:
			n, ok := new(big.Int).SetString(v.String(), 10)
			if !ok || len(v.String()) > 256 || n.String() != v.String() {
				return failure.New(sdk.INVALID_PARAMETER)
			}
			return emit(v.String())
		}
		v := reflect.ValueOf(value)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return emit(strconv.FormatInt(v.Int(), 10))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return emit(strconv.FormatUint(v.Uint(), 10))
		case reflect.Slice, reflect.Array:
			if depth >= 64 {
				return failure.New(sdk.JSON_DEPTH_LIMIT_EXCEEDED)
			}
			if e := emit("["); e != nil {
				return e
			}
			for i := 0; i < v.Len(); i++ {
				if i > 0 {
					if e := emit(","); e != nil {
						return e
					}
				}
				if e := write(v.Index(i).Interface(), depth+1); e != nil {
					return e
				}
			}
			return emit("]")
		case reflect.Map:
			if depth >= 64 || v.Type().Key().Kind() != reflect.String {
				return failure.New(sdk.INVALID_PARAMETER)
			}
			if v.Len() > (maximum-out.Len())/5 {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			keys := v.MapKeys()
			slices.SortFunc(keys, func(a, b reflect.Value) int {
				if a.String() < b.String() {
					return -1
				}
				if a.String() > b.String() {
					return 1
				}
				return 0
			})
			if e := emit("{"); e != nil {
				return e
			}
			for i, key := range keys {
				if i > 0 {
					if e := emit(","); e != nil {
						return e
					}
				}
				s, e := quote(key.String())
				if e != nil {
					return e
				}
				if e = emit(s + ":"); e != nil {
					return e
				}
				if e = write(v.MapIndex(key).Interface(), depth+1); e != nil {
					return e
				}
			}
			return emit("}")
		}
		return failure.New(sdk.INVALID_PARAMETER)
	}
	if e := write(value, 0); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
