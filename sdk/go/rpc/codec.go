// SPDX-License-Identifier: MIT
// Package rpc implements authenticated, verified JSON-RPC with bounded resources.
// Import and construction perform no network or financial action. Zero Client,
// Endpoint and Credentials values are invalid; constructors fail closed.
package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"io"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

func failure(code sdk.Code, outcome m.ExecutionOutcome) *sdk.Error {
	e, _ := sdk.New(code, sdk.Options{Outcome: outcome})
	return e
}

// Codec's zero value selects approved ordinary limits. Larger responses require
// explicit AllowLargeResponses and a positive configured maximum, not a new
// lifetime or block-capacity ceiling. Limits apply before allocating JSON trees.
type Codec struct {
	RequestLimit, ResponseLimit          int64
	DepthLimit, NumericLimit, BatchLimit int
	AllowLargeResponses                  bool
}

func (c Codec) limits() (Codec, error) {
	if c.RequestLimit == 0 {
		c.RequestLimit = 16777216
	}
	if c.ResponseLimit == 0 {
		c.ResponseLimit = 67108864
	}
	if c.DepthLimit == 0 {
		c.DepthLimit = 64
	}
	if c.NumericLimit == 0 {
		c.NumericLimit = 256
	}
	if c.BatchLimit == 0 {
		c.BatchLimit = 100
	}
	if c.RequestLimit < 1 || c.RequestLimit > 16777216 || c.ResponseLimit < 1 || c.ResponseLimit > 67108864 && !c.AllowLargeResponses || c.ResponseLimit > 2147483647 || c.DepthLimit < 1 || c.DepthLimit > 64 || c.NumericLimit < 1 || c.NumericLimit > 256 || c.BatchLimit < 1 || c.BatchLimit > 100 {
		return c, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	return c, nil
}

var numberPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
var methodPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,127}$`)

func (c Codec) scan(raw []byte) error {
	if !utf8.Valid(raw) {
		return failure(sdk.INVALID_JSON, m.Ambiguous)
	}
	depth, numeric := 0, 0
	quoted, escaped := false, false
	for i := 0; i < len(raw); i++ {
		v := raw[i]
		if quoted {
			if escaped {
				escaped = false
				if v == 'u' {
					if i+4 >= len(raw) {
						return failure(sdk.INVALID_JSON, m.Ambiguous)
					}
					n, e := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
					if e != nil {
						return failure(sdk.INVALID_JSON, m.Ambiguous)
					}
					i += 4
					if n >= 0xd800 && n <= 0xdbff {
						if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
							return failure(sdk.INVALID_JSON, m.Ambiguous)
						}
						low, e := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
						if e != nil || low < 0xdc00 || low > 0xdfff {
							return failure(sdk.INVALID_JSON, m.Ambiguous)
						}
						i += 6
					} else if n >= 0xdc00 && n <= 0xdfff {
						return failure(sdk.INVALID_JSON, m.Ambiguous)
					}
				}
			} else if v == '\\' {
				escaped = true
			} else if v == '"' {
				quoted = false
			}
			continue
		}
		switch v {
		case '"':
			quoted = true
			numeric = 0
		case '{', '[':
			depth++
			numeric = 0
			if depth > c.DepthLimit {
				return failure(sdk.JSON_DEPTH_LIMIT_EXCEEDED, m.Ambiguous)
			}
		case '}', ']':
			depth--
			numeric = 0
		default:
			if strings.ContainsRune("-+0123456789.eE", rune(v)) {
				numeric++
				if numeric > c.NumericLimit {
					return failure(sdk.NUMERIC_TOKEN_LIMIT_EXCEEDED, m.Ambiguous)
				}
			} else {
				numeric = 0
			}
		}
	}
	return nil
}

// Decode preserves every exact number as json.Number, rejects duplicate keys,
// invalid UTF-8/UTF-16, trailing JSON, nonfinite values and excessive nesting.
func (c Codec) Decode(raw []byte) (any, error) {
	c, e := c.limits()
	if e != nil {
		return nil, e
	}
	if int64(len(raw)) > c.ResponseLimit {
		return nil, failure(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED, m.Ambiguous)
	}
	if e = c.scan(raw); e != nil {
		return nil, e
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var decode func(int) (any, error)
	decode = func(depth int) (any, error) {
		if depth > c.DepthLimit {
			return nil, failure(sdk.JSON_DEPTH_LIMIT_EXCEEDED, m.Ambiguous)
		}
		token, e := d.Token()
		if e != nil {
			return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
		}
		delim, container := token.(json.Delim)
		if !container {
			return token, nil
		}
		switch delim {
		case '{':
			obj := map[string]any{}
			for d.More() {
				key, e := d.Token()
				if e != nil {
					return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
				}
				name, ok := key.(string)
				if !ok {
					return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
				}
				if _, exists := obj[name]; exists {
					return nil, failure(sdk.DUPLICATE_JSON_KEY, m.Ambiguous)
				}
				v, e := decode(depth + 1)
				if e != nil {
					return nil, e
				}
				obj[name] = v
			}
			close, e := d.Token()
			if e != nil || close != json.Delim('}') {
				return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
			}
			return obj, nil
		case '[':
			items := []any{}
			for d.More() {
				v, e := decode(depth + 1)
				if e != nil {
					return nil, e
				}
				items = append(items, v)
			}
			close, e := d.Token()
			if e != nil || close != json.Delim(']') {
				return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
			}
			return items, nil
		}
		return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
	}
	value, e := decode(0)
	if e != nil {
		return nil, e
	}
	if _, e = d.Token(); e != io.EOF {
		return nil, failure(sdk.INVALID_JSON, m.Ambiguous)
	}
	return value, nil
}

// Encode accepts exact integer values, json.Number, Amount/SignedAmount, strings,
// booleans, nil, slices/arrays and string-keyed maps. Floating point, arbitrary
// marshalers and structs are rejected. Amounts become exact MCA number tokens.
func (c Codec) Encode(value any) ([]byte, error) {
	c, e := c.limits()
	if e != nil {
		return nil, e
	}
	var out bytes.Buffer
	emit := func(s string) error {
		if int64(out.Len())+int64(len(s)) > c.RequestLimit {
			return failure(sdk.REQUEST_SIZE_LIMIT_EXCEEDED, m.NotSubmitted)
		}
		out.WriteString(s)
		return nil
	}
	var write func(any, int) error
	write = func(value any, depth int) error {
		if depth > c.DepthLimit {
			return failure(sdk.JSON_DEPTH_LIMIT_EXCEEDED, m.NotSubmitted)
		}
		if value == nil {
			return emit("null")
		}
		switch v := value.(type) {
		case json.Number:
			s := v.String()
			if len(s) > c.NumericLimit {
				return failure(sdk.NUMERIC_TOKEN_LIMIT_EXCEEDED, m.NotSubmitted)
			}
			if !numberPattern.MatchString(s) {
				return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
			}
			return emit(s)
		case amounts.Amount:
			return emit(v.String())
		case amounts.SignedAmount:
			return emit(v.String())
		case string:
			if !utf8.ValidString(v) {
				return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
			}
			if int64(len(v)) > c.RequestLimit {
				return failure(sdk.REQUEST_SIZE_LIMIT_EXCEEDED, m.NotSubmitted)
			}
			raw, _ := json.Marshal(v)
			return emit(string(raw))
		case bool:
			return emit(strconv.FormatBool(v))
		}
		v := reflect.ValueOf(value)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return emit(strconv.FormatInt(v.Int(), 10))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return emit(strconv.FormatUint(v.Uint(), 10))
		case reflect.Slice, reflect.Array:
			if depth >= c.DepthLimit {
				return failure(sdk.JSON_DEPTH_LIMIT_EXCEEDED, m.NotSubmitted)
			}
			if e := emit("["); e != nil {
				return e
			}
			for i := 0; i < v.Len(); i++ {
				if i != 0 {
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
			if depth >= c.DepthLimit {
				return failure(sdk.JSON_DEPTH_LIMIT_EXCEEDED, m.NotSubmitted)
			}
			if v.Type().Key().Kind() != reflect.String {
				return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
			}
			if e := emit("{"); e != nil {
				return e
			}
			it := v.MapRange()
			first := true
			for it.Next() {
				if !first {
					if e := emit(","); e != nil {
						return e
					}
				}
				first = false
				if e := write(it.Key().String(), depth+1); e != nil {
					return e
				}
				if e := emit(":"); e != nil {
					return e
				}
				if e := write(it.Value().Interface(), depth+1); e != nil {
					return e
				}
			}
			return emit("}")
		}
		return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
	}
	if e = write(value, 0); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}

// Request is a public request description. It has no financial authorization.
// Parameters are encoded after bounded admission. Callers must not mutate supplied
// parameters until the call returns. Diagnostics omit parameters.
type Request struct {
	Method     string
	Parameters any
}

func (r Request) String() string               { return "RPCRequest([PARAMETERS REDACTED])" }
func (r Request) GoString() string             { return r.String() }
func (r Request) MarshalJSON() ([]byte, error) { return json.Marshal("[REDACTED]") }

// Response retains exact successful results and explicit safe error metadata.
// Result and AdditionalFields return independent copies of parsed JSON values.
type Response struct {
	valid            bool
	id               string
	result           any
	rpcError         *sdk.Error
	additional       map[string]any
	errorDataPresent bool
}

func (r Response) ID() string       { return r.id }
func (r Response) Successful() bool { return r.valid && r.rpcError == nil }
func (r Response) Error() error {
	if !r.valid {
		return failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
	}
	if r.rpcError == nil {
		return nil
	}
	return r.rpcError
}
func clone(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, v := range x {
			m[k] = clone(v)
		}
		return m
	case []any:
		a := make([]any, len(x))
		for i, v := range x {
			a[i] = clone(v)
		}
		return a
	default:
		return v
	}
}
func (r Response) Result() any { return clone(r.result) }
func (r Response) AdditionalFields() map[string]any {
	if r.additional == nil {
		return nil
	}
	return clone(r.additional).(map[string]any)
}
func (r Response) ErrorDataPresent() bool { return r.errorDataPresent }
func (r Response) ErrorData() any {
	if r.errorDataPresent {
		return "[REDACTED]"
	}
	return nil
}
func (r Response) String() string   { return "RPCResponse([CONTENTS REDACTED])" }
func (r Response) GoString() string { return r.String() }
func (c Codec) response(value any, id string, sensitive bool) (Response, error) {
	o, ok := value.(map[string]any)
	if !ok {
		return Response{}, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
	}
	if o["jsonrpc"] != "2.0" {
		return Response{}, failure(sdk.INVALID_JSONRPC_VERSION, m.Ambiguous)
	}
	if o["id"] != id {
		return Response{}, failure(sdk.RESPONSE_ID_MISMATCH, m.Ambiguous)
	}
	result, hasResult := o["result"]
	errValue, hasError := o["error"]
	if hasResult == hasError {
		return Response{}, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
	}
	r := Response{valid: true, id: id, result: result, additional: map[string]any{}}
	for k, v := range o {
		if k != "jsonrpc" && k != "id" && k != "result" && k != "error" {
			r.additional[k] = v
		}
	}
	if hasError {
		errObj, ok := errValue.(map[string]any)
		if !ok {
			return Response{}, failure(sdk.INVALID_RPC_ERROR, m.Ambiguous)
		}
		number, ok := errObj["code"].(json.Number)
		if !ok {
			return Response{}, failure(sdk.INVALID_RPC_ERROR, m.Ambiguous)
		}
		code, e := strconv.ParseInt(number.String(), 10, 32)
		if e != nil {
			return Response{}, failure(sdk.INVALID_RPC_ERROR, m.Ambiguous)
		}
		if _, ok := errObj["message"].(string); !ok {
			return Response{}, failure(sdk.INVALID_RPC_ERROR, m.Ambiguous)
		}
		r.rpcError, _ = sdk.NewCore(int32(code), sensitive)
		_, r.errorDataPresent = errObj["data"]
	}
	return r, nil
}

// DecodeResponse validates an ordinary envelope and distinguishes null from absent.
func (c Codec) DecodeResponse(raw []byte, id string) (Response, error) {
	v, e := c.Decode(raw)
	if e != nil {
		return Response{}, e
	}
	return c.response(v, id, false)
}
func validateRequest(r Request) error {
	if !methodPattern.MatchString(r.Method) {
		return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
	}
	if r.Parameters == nil {
		return nil
	}
	k := reflect.TypeOf(r.Parameters).Kind()
	if k != reflect.Map && k != reflect.Slice && k != reflect.Array {
		return failure(sdk.INVALID_RPC_REQUEST, m.NotSubmitted)
	}
	return nil
}
func requestObject(r Request, id string) map[string]any {
	params := r.Parameters
	if params == nil {
		params = []any{}
	}
	return map[string]any{"jsonrpc": "2.0", "method": r.Method, "params": params, "id": id}
}
func (c Codec) batch(raw []byte, ids []string) ([]Response, error) {
	v, e := c.Decode(raw)
	if e != nil {
		return nil, e
	}
	a, ok := v.([]any)
	if !ok || len(a) == 0 || len(a) > 100 {
		return nil, failure(sdk.INVALID_BATCH_RESPONSE, m.Ambiguous)
	}
	positions := map[string]int{}
	for i, id := range ids {
		if _, ok := positions[id]; ok {
			return nil, failure(sdk.DUPLICATE_RESPONSE_ID, m.Ambiguous)
		}
		positions[id] = i
	}
	seen := map[string]bool{}
	responses := make([]Response, len(ids))
	for _, v := range a {
		o, ok := v.(map[string]any)
		if !ok {
			return nil, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
		}
		id, ok := o["id"].(string)
		if !ok {
			return nil, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
		}
		i, ok := positions[id]
		if !ok {
			return nil, failure(sdk.UNEXPECTED_RESPONSE_ID, m.Ambiguous)
		}
		if seen[id] {
			return nil, failure(sdk.DUPLICATE_RESPONSE_ID, m.Ambiguous)
		}
		seen[id] = true
		r, e := c.response(o, id, false)
		if e != nil {
			return nil, e
		}
		responses[i] = r
	}
	if len(seen) != len(ids) {
		return nil, failure(sdk.MISSING_BATCH_RESPONSE, m.Ambiguous)
	}
	return responses, nil
}

var _ fmt.Stringer = Request{}
