// SPDX-License-Identifier: MIT
// Package errors implements all shared error identities with sanitized diagnostics.
// Use standard errors.Is(err, errors.ERROR_CODE) and errors.As(err, &sdkError).
// Default execution is ambiguous. An error is never proof of financial rollback.
package errors

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"regexp"
	"sort"
	"strings"
)

// Code is a stable machine identifier and an errors.Is target. Unknown values
// cannot construct an SDK Error and never acquire a valid category implicitly.
type Code int

func (c Code) Error() string {
	if entry, ok := registry[c]; ok {
		return display(entry.Name)
	}
	return "Unknown SDK error"
}

// Category identifies the frozen shared error families. Category inspection
// replaces language-specific inheritance while preserving all original families.
type Category string

const (
	Transport          Category = "transport"
	HTTPAuthentication Category = "http_authentication"
	Protocol           Category = "protocol"
	Validation         Category = "validation"
	Compatibility      Category = "compatibility"
	WalletRecovery     Category = "wallet_recovery"
	Cryptography       Category = "cryptography"
	FinancialSafety    Category = "financial_safety"
	ResourceInternal   Category = "resource_internal"
)

type Entry struct {
	Code     Code
	Name     string
	Category Category
}

// Lookup returns a copy, preventing external registry modification.
func Lookup(code Code) (Entry, bool) { entry, ok := registry[code]; return entry, ok }

// Registry returns an independent sorted inventory of all 124 identifiers.
func Registry() []Entry {
	items := make([]Entry, 0, len(registry))
	for _, v := range registry {
		items = append(items, v)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	return items
}
func display(name string) string {
	value := strings.ToLower(strings.ReplaceAll(name, "_", " "))
	if value == "" {
		return "Unknown SDK error"
	}
	return strings.ToUpper(value[:1]) + value[1:]
}

// Context retains bounded identifiers for explicit programmatic inspection. It
// is excluded from all ordinary error formatting and wire records. Applications
// must treat their own operation identifiers as potentially sensitive.
type Context struct{ Method, RequestID, OperationID, Field, Network, TransactionID string }

var methodPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,127}$`)

func (c Context) validate() error {
	if c.Method != "" && !methodPattern.MatchString(c.Method) || len(c.RequestID) > 256 || len(c.OperationID) > 256 || len(c.Field) > 128 {
		return fmt.Errorf("invalid bounded error context")
	}
	if c.Network != "" && c.Network != "mainnet" && c.Network != "testnet" && c.Network != "signet" && c.Network != "regtest" {
		return fmt.Errorf("invalid error network")
	}
	if c.TransactionID != "" {
		if len(c.TransactionID) != 64 {
			return fmt.Errorf("invalid error transaction ID")
		}
		for _, v := range c.TransactionID {
			if !(v >= '0' && v <= '9' || v >= 'a' && v <= 'f') {
				return fmt.Errorf("invalid error transaction ID")
			}
		}
	}
	return nil
}

// Options supplies explicit outcome and reconciliation evidence. The zero value
// means ambiguous execution, with retries disabled. UntrustedMessage is discarded.
// Causes retain only SDK errors or canonical context cancellation/deadline
// sentinels; arbitrary messages, URLs, credentials and remote objects are dropped.
type Options struct {
	Outcome                                                           m.ExecutionOutcome
	Retryable, ReconciliationRequired, ReadOnly, FinanciallySensitive bool
	CoreRPCCode                                                       *int32
	HTTPStatus                                                        *uint16
	Context                                                           Context
	Compatibility                                                     m.QualificationState
	Cause                                                             error
	UntrustedMessage                                                  string
}

// Error is immutable after construction. Its zero value is an invalid SDK error,
// displayed safely and classified conservatively as ambiguous execution.
type Error struct {
	entry            Entry
	outcome          m.ExecutionOutcome
	retry, reconcile bool
	core             *int32
	status           *uint16
	context          Context
	compatibility    m.QualificationState
	cause            error
}

// New validates metadata and derives mandatory reconciliation holds. It never
// retains arbitrary remote text and does not initiate retries or recovery.
func New(code Code, options Options) (*Error, error) {
	entry, ok := registry[code]
	if !ok {
		return nil, fmt.Errorf("unknown SDK error code")
	}
	outcome := options.Outcome
	if outcome == m.UnknownOutcome {
		outcome = m.Ambiguous
	}
	if outcome < m.NotSubmitted || outcome > m.Ambiguous {
		return nil, fmt.Errorf("invalid execution outcome")
	}
	if options.Compatibility > m.Incompatible {
		return nil, fmt.Errorf("invalid compatibility state")
	}
	if e := options.Context.validate(); e != nil {
		return nil, e
	}
	sensitive := options.FinanciallySensitive || entry.Category == FinancialSafety
	reconcile := options.ReconciliationRequired || sensitive && (outcome == m.Ambiguous || outcome == m.RPCError)
	if options.Retryable && (!options.ReadOnly || sensitive || reconcile || outcome == m.Completed || outcome == m.Rejected) {
		return nil, fmt.Errorf("inconsistent retry metadata")
	}
	result := &Error{entry: entry, outcome: outcome, retry: options.Retryable, reconcile: reconcile, context: options.Context, compatibility: options.Compatibility}
	if options.CoreRPCCode != nil {
		n := *options.CoreRPCCode
		result.core = &n
	}
	if options.HTTPStatus != nil {
		n := *options.HTTPStatus
		if n < 100 || n > 599 {
			return nil, fmt.Errorf("invalid HTTP status")
		}
		result.status = &n
	}
	result.cause = safeCause(options.Cause)
	return result, nil
}
func safeCause(cause error) error {
	if cause == nil {
		return nil
	}
	var sdk *Error
	if stderrors.As(cause, &sdk) {
		return sdk
	}
	if stderrors.Is(cause, context.Canceled) {
		return context.Canceled
	}
	if stderrors.Is(cause, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return nil
}

// NewCore preserves the signed Core RPC code, never the remote error message.
func NewCore(coreCode int32, sensitive bool) (*Error, error) {
	return New(CORE_RPC_ERROR, Options{Outcome: m.RPCError, CoreRPCCode: &coreCode, FinanciallySensitive: sensitive})
}
func (e *Error) Error() string {
	if e == nil || e.entry.Code == 0 {
		return "Invalid SDK error"
	}
	return display(e.entry.Name)
}
func (e *Error) GoString() string { return e.Error() }
func (e *Error) Format(s fmt.State, verb rune) {
	if verb == 'q' {
		fmt.Fprintf(s, "%q", e.Error())
	} else {
		fmt.Fprint(s, e.Error())
	}
}
func (e *Error) Code() Code {
	if e == nil {
		return 0
	}
	return e.entry.Code
}
func (e *Error) Name() string {
	if e == nil {
		return ""
	}
	return e.entry.Name
}
func (e *Error) Category() Category {
	if e == nil {
		return ""
	}
	return e.entry.Category
}
func (e *Error) Outcome() m.ExecutionOutcome {
	if e == nil || e.outcome == m.UnknownOutcome {
		return m.Ambiguous
	}
	return e.outcome
}
func (e *Error) Retryable() bool              { return e != nil && e.retry }
func (e *Error) ReconciliationRequired() bool { return e == nil || e.entry.Code == 0 || e.reconcile }
func (e *Error) CoreRPCCode() (int32, bool) {
	if e == nil || e.core == nil {
		return 0, false
	}
	return *e.core, true
}
func (e *Error) HTTPStatus() (uint16, bool) {
	if e == nil || e.status == nil {
		return 0, false
	}
	return *e.status, true
}
func (e *Error) Context() Context {
	if e == nil {
		return Context{}
	}
	return e.context
}
func (e *Error) Compatibility() m.QualificationState {
	if e == nil {
		return m.NotTested
	}
	return e.compatibility
}
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Is matches stable identifiers through arbitrary standard Go wrapping.
func (e *Error) Is(target error) bool {
	if e == nil || e.entry.Code == 0 {
		return false
	}
	if c, ok := target.(Code); ok {
		return e.entry.Code == c
	}
	if other, ok := target.(*Error); ok {
		return other != nil && other.entry.Code != 0 && e.entry.Code == other.entry.Code
	}
	return false
}

// Record is the shared allowlisted, sanitized wire representation. Optional codes
// are copies; modifying a returned Record cannot change the originating Error.
type Record struct {
	SchemaVersion          int      `json:"schema_version"`
	SDKCode                Code     `json:"sdk_code"`
	Name                   string   `json:"name"`
	Category               Category `json:"category"`
	Message                string   `json:"message"`
	Retryable              bool     `json:"retryable"`
	ExecutionState         string   `json:"execution_state"`
	ReconciliationRequired bool     `json:"reconciliation_required"`
	CoreRPCCode            *int32   `json:"core_rpc_code,omitempty"`
	HTTPStatus             *uint16  `json:"http_status,omitempty"`
}

func (e *Error) Record() Record {
	r := Record{SchemaVersion: 1, SDKCode: e.Code(), Name: e.Name(), Category: e.Category(), Message: e.Error(), Retryable: e.Retryable(), ExecutionState: e.Outcome().String(), ReconciliationRequired: e.ReconciliationRequired()}
	if n, ok := e.CoreRPCCode(); ok {
		r.CoreRPCCode = &n
	}
	if n, ok := e.HTTPStatus(); ok {
		r.HTTPStatus = &n
	}
	return r
}
func (e *Error) MarshalJSON() ([]byte, error) {
	if e == nil || e.entry.Code == 0 {
		return nil, fmt.Errorf("invalid SDK error")
	}
	return json.Marshal(e.Record())
}

// InCategory inspects through wrappers; unknown errors match no SDK category.
func InCategory(err error, category Category) bool {
	var sdk *Error
	return stderrors.As(err, &sdk) && sdk != nil && sdk.Category() == category
}
