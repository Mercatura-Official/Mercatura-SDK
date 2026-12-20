// SPDX-License-Identifier: MIT
package mercatura

import (
	"context"
	"fmt"
	"time"
)

// CapabilityState distinguishes unavailable evidence from a known capability.
// Its zero value is Unknown. Availability does not establish financial readiness.
type CapabilityState uint8

const (
	Unknown CapabilityState = iota
	Available
	Unavailable
)

func (s CapabilityState) String() string {
	switch s {
	case Available:
		return "AVAILABLE"
	case Unavailable:
		return "UNAVAILABLE"
	default:
		return "UNKNOWN"
	}
}

// QualificationState records tested scope independently from capability discovery.
// The zero value is NotTested.
type QualificationState uint8

const (
	NotTested QualificationState = iota
	InProgress
	Qualified
	QualifiedWithRestrictions
	Incompatible
)

func (s QualificationState) String() string {
	switch s {
	case InProgress:
		return "IN_PROGRESS"
	case Qualified:
		return "QUALIFIED"
	case QualifiedWithRestrictions:
		return "QUALIFIED_WITH_RESTRICTIONS"
	case Incompatible:
		return "INCOMPATIBLE"
	default:
		return "NOT_TESTED"
	}
}

// ExecutionOutcome is evidence about execution. Its zero value is UnknownOutcome;
// absent information is never classified as rejection or proof of no dispatch.
type ExecutionOutcome uint8

const (
	UnknownOutcome ExecutionOutcome = iota
	NotSubmitted
	Rejected
	Completed
	RPCError
	Ambiguous
)

func (s ExecutionOutcome) String() string {
	switch s {
	case NotSubmitted:
		return "NOT_SUBMITTED"
	case Rejected:
		return "REJECTED"
	case Completed:
		return "COMPLETED"
	case RPCError:
		return "RPC_ERROR"
	case Ambiguous:
		return "AMBIGUOUS"
	default:
		return "UNKNOWN"
	}
}

// ResourceBudget bounds a single unit of work, not lifetime financial history.
// Its zero value is invalid. Callers must supply all three limits explicitly.
type ResourceBudget struct {
	MaximumRows  uint32
	MaximumBytes uint64
	Timeout      time.Duration
}

// Validate rejects absent or excessive per-operation limits.
func (b ResourceBudget) Validate() error {
	if b.MaximumRows == 0 || b.MaximumRows > 1000000 || b.MaximumBytes == 0 || b.MaximumBytes > 1<<30 || b.Timeout <= 0 || b.Timeout > 24*time.Hour {
		return fmt.Errorf("invalid resource budget")
	}
	return nil
}

// Context bounds work by both the caller context and this budget. The caller owns
// the returned cancel function. Cancellation cannot reverse an already committed
// database transaction, native signature or remote financial operation.
func (b ResourceBudget) Context(parent context.Context) (context.Context, context.CancelFunc, error) {
	if parent == nil {
		return nil, nil, fmt.Errorf("nil parent context")
	}
	if err := b.Validate(); err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(parent, b.Timeout)
	return ctx, cancel, nil
}

// Page is a bounded snapshot with an explicit continuation cursor. Complete must
// be checked independently from record count. The zero value proves no completion.
// Records are owned by the caller; implementations must not expose mutable state.
type Page[T any, Cursor any] struct {
	Records  []T
	Next     *Cursor
	Complete bool
}

// QualificationEvidence describes specific input-bound testing, not authorization.
// The zero value contains no qualification evidence.
type QualificationEvidence struct {
	State              QualificationState
	Scope              string
	SourceCommit       string
	EvidenceReferences []string
}
