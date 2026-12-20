// SPDX-License-Identifier: MIT
// Package rpcauthority seals SDK-internal typed financial requests. External
// applications cannot construct valid operations; zero operations fail closed.
package rpcauthority

import (
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"reflect"
)

type Operation struct {
	method     string
	parameters any
	sealed     bool
}

var allowed = map[string]bool{"createrawtransaction": true, "fundrawtransaction": true, "createpsbt": true, "converttopsbt": true, "walletcreatefundedpsbt": true, "walletprocesspsbt": true, "finalizepsbt": true, "signrawtransactionwithwallet": true, "testmempoolaccept": true, "sendrawtransaction": true, "createwallet": true, "loadwallet": true, "unloadwallet": true, "getnewaddress": true, "getnewmercaweaveaddress": true, "walletlock": true, "walletpassphrase": true, "backupwallet": true, "restorewallet": true, "rescanblockchain": true, "abortrescan": true}

func copyAt(value any, depth int) (any, error) {
	if depth > 64 {
		return nil, failure.New(sdk.JSON_DEPTH_LIMIT_EXCEEDED)
	}
	switch v := value.(type) {
	case nil, string, bool, json.Number, amounts.Amount, amounts.SignedAmount, int, int64, uint32, uint64:
		return v, nil
	case []any:
		result := make([]any, len(v))
		for i, child := range v {
			c, e := copyAt(child, depth+1)
			if e != nil {
				return nil, e
			}
			result[i] = c
		}
		return result, nil
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, child := range v {
			c, e := copyAt(child, depth+1)
			if e != nil {
				return nil, e
			}
			result[key] = c
		}
		return result, nil
	}
	v := reflect.ValueOf(value)
	if v.IsValid() && (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) {
		result := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			c, e := copyAt(v.Index(i).Interface(), depth+1)
			if e != nil {
				return nil, e
			}
			result[i] = c
		}
		return result, nil
	}
	return nil, failure.New(sdk.INVALID_PARAMETER)
}
func New(method string, parameters any) (Operation, error) {
	if !allowed[method] {
		return Operation{}, failure.New(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	value, e := copyAt(parameters, 0)
	if e != nil {
		return Operation{}, e
	}
	return Operation{method, value, true}, nil
}
func (o Operation) Valid() bool      { return o.sealed && allowed[o.method] }
func (o Operation) Method() string   { return o.method }
func (o Operation) Parameters() any  { value, _ := copyAt(o.parameters, 0); return value }
func (o Operation) String() string   { return "ControlledOperation([AUTHORITY AND PARAMETERS REDACTED])" }
func (o Operation) GoString() string { return o.String() }
