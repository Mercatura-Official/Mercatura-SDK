// SPDX-License-Identifier: MIT
package errors_test

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	std "errors"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"strings"
	"testing"
)

//go:embed testdata/registry.json
var registry []byte

//go:embed testdata/interop.json
var interop []byte

func TestRegistryAndThreeLanguageRecords(t *testing.T) {
	digest := sha256.Sum256(registry)
	if hex.EncodeToString(digest[:]) != sdk.RegistrySHA256 {
		t.Fatal("frozen registry drift")
	}
	var refs struct {
		Categories map[string]struct {
			Errors map[string]string `json:"errors"`
		} `json:"categories"`
	}
	if e := json.Unmarshal(registry, &refs); e != nil {
		t.Fatal(e)
	}
	if len(sdk.Registry()) != 124 {
		t.Fatal("registry count")
	}
	for _, entry := range sdk.Registry() {
		if refs.Categories[string(entry.Category)].Errors[fmt.Sprint(int(entry.Code))] != entry.Name {
			t.Fatal("registry identity", entry)
		}
	}
	sdk.Registry()[0].Name = "MUTATED"
	if sdk.Registry()[0].Name == "MUTATED" {
		t.Fatal("registry alias")
	}
	var cases []struct {
		Code    sdk.Code `json:"code"`
		Options struct {
			CoreCode  *int32 `json:"core_rpc_code"`
			Sensitive bool   `json:"financially_sensitive"`
			State     string `json:"execution_state"`
		} `json:"options"`
		Record sdk.Record `json:"record"`
	}
	if e := json.Unmarshal(interop, &cases); e != nil {
		t.Fatal(e)
	}
	if len(cases) != 141 {
		t.Fatal("error vector count")
	}
	for i, v := range cases {
		t.Run(fmt.Sprintf("%03d/%d", i, v.Code), func(t *testing.T) {
			o := sdk.Options{CoreRPCCode: v.Options.CoreCode, FinanciallySensitive: v.Options.Sensitive, UntrustedMessage: "SECRET-password-and-recovery"}
			for _, s := range []m.ExecutionOutcome{m.NotSubmitted, m.Rejected, m.Completed, m.RPCError, m.Ambiguous} {
				if s.String() == v.Options.State {
					o.Outcome = s
				}
			}
			e, err := sdk.New(v.Code, o)
			if err != nil {
				t.Fatal(err)
			}
			actual, _ := json.Marshal(e)
			expected, _ := json.Marshal(v.Record)
			if string(actual) != string(expected) {
				t.Fatal("wire parity", string(actual), string(expected))
			}
			if strings.Contains(fmt.Sprintf("%s %v %+v %#v %q", e, e, e, e, e), "SECRET") {
				t.Fatal("secret diagnostic leak")
			}
			if !std.Is(e, v.Code) {
				t.Fatal("code Is")
			}
			var typed *sdk.Error
			wrapped := fmt.Errorf("application context: %w", e)
			if !std.As(wrapped, &typed) || typed.Code() != v.Code || !std.Is(wrapped, v.Code) {
				t.Fatal("structured wrapping")
			}
		})
	}
}
func TestExecutionAndRetrySafety(t *testing.T) {
	cases := []struct {
		o     sdk.Options
		code  sdk.Code
		valid bool
	}{
		{sdk.Options{Outcome: m.NotSubmitted, ReadOnly: true, Retryable: true}, sdk.CONNECTION_LOST, true},
		{sdk.Options{Outcome: m.Ambiguous, ReadOnly: true, Retryable: true}, sdk.CONNECTION_LOST, true},
		{sdk.Options{Outcome: m.Completed, ReadOnly: true, Retryable: true}, sdk.CONNECTION_LOST, false},
		{sdk.Options{Outcome: m.Rejected, ReadOnly: true, Retryable: true}, sdk.CONNECTION_LOST, false},
		{sdk.Options{Outcome: m.NotSubmitted, Retryable: true}, sdk.CONNECTION_LOST, false},
		{sdk.Options{Outcome: m.Ambiguous, ReadOnly: true, FinanciallySensitive: true, Retryable: true}, sdk.CONNECTION_LOST, false},
		{sdk.Options{Outcome: m.Ambiguous, ReadOnly: true, ReconciliationRequired: true, Retryable: true}, sdk.CONNECTION_LOST, false},
		{sdk.Options{Outcome: m.ExecutionOutcome(250)}, sdk.CONNECTION_LOST, false},
		{sdk.Options{}, sdk.Code(9999), false},
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			_, e := sdk.New(c.code, c.o)
			if (e == nil) != c.valid {
				t.Fatal("retry metadata", e)
			}
		})
	}
	for _, outcome := range []m.ExecutionOutcome{m.RPCError, m.Ambiguous} {
		e, err := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Outcome: outcome})
		if err != nil || !e.ReconciliationRequired() || e.Retryable() {
			t.Fatal("lost financial uncertainty")
		}
	}
	var zero sdk.Error
	if zero.Outcome() != m.Ambiguous || !zero.ReconciliationRequired() || zero.Retryable() {
		t.Fatal("unsafe zero error")
	}
}
func TestSafeCauseContextAndOwnership(t *testing.T) {
	ctx := sdk.Context{Method: "sendrawtransaction", OperationID: "SECRET-operation-ID", RequestID: "request-one"}
	code := int32(-5)
	status := uint16(401)
	e, err := sdk.New(sdk.CORE_RPC_ERROR, sdk.Options{Outcome: m.RPCError, CoreRPCCode: &code, HTTPStatus: &status, FinanciallySensitive: true, Context: ctx, Compatibility: m.QualifiedWithRestrictions, Cause: fmt.Errorf("SECRET-wrapper: %w", context.Canceled)})
	if err != nil {
		t.Fatal(err)
	}
	code = 0
	status = 200
	if n, _ := e.CoreRPCCode(); n != -5 {
		t.Fatal("core code alias")
	}
	if n, _ := e.HTTPStatus(); n != 401 {
		t.Fatal("http alias")
	}
	r := e.Record()
	*r.CoreRPCCode = 0
	if n, _ := e.CoreRPCCode(); n != -5 {
		t.Fatal("record alias")
	}
	if !std.Is(e, context.Canceled) || e.Unwrap() != context.Canceled {
		t.Fatal("safe cancellation unwrap")
	}
	if e.Context() != ctx || e.Compatibility() != m.QualifiedWithRestrictions {
		t.Fatal("lost context")
	}
	raw, _ := json.Marshal(e)
	if strings.Contains(string(raw), "SECRET") || strings.Contains(fmt.Sprintf("%#v %+v", e, e), "SECRET") {
		t.Fatal("context/cause exposed")
	}
	unknown, _ := sdk.New(sdk.INTERNAL_ERROR, sdk.Options{Cause: std.New("SECRET-unknown-error")})
	if unknown.Unwrap() != nil {
		t.Fatal("unknown diagnostic cause escaped")
	}
	if !sdk.InCategory(fmt.Errorf("outer: %w", e), sdk.Protocol) {
		t.Fatal("category wrapping")
	}
	core, err := sdk.NewCore(-2147483648, true)
	if err != nil || !core.ReconciliationRequired() {
		t.Fatal("Core unknown code")
	}
	for _, bad := range []uint16{0, 99, 600, 65535} {
		if _, err := sdk.New(sdk.HTTP_ERROR, sdk.Options{HTTPStatus: &bad}); err == nil {
			t.Fatal("HTTP status bound")
		}
	}
}
func TestConcurrentImmutableErrors(t *testing.T) {
	e, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{})
	done := make(chan bool, 16)
	for range 16 {
		go func() {
			for range 100 {
				r := e.Record()
				_, _ = json.Marshal(r)
				if !std.Is(e, sdk.RECONCILIATION_REQUIRED) {
					done <- false
					return
				}
			}
			done <- true
		}()
	}
	for range 16 {
		if !<-done {
			t.Fatal("error state changed")
		}
	}
}
