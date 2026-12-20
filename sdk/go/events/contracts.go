// SPDX-License-Identifier: MIT
package events

import (
	"context"
	"time"
)

// CheckpointStore is the existing replaceable event durability contract. The
// bundled qualified implementation is Store (SQLite); no alternative backend is
// provided. Implementations must honor context, atomic revision/sequence checks,
// permanent event identity, consumer isolation and bounded processing. A custom
// implementation requires its own durability qualification. Poller borrows it.
type CheckpointStore interface {
	Identity() Identity
	Checkpoint(context.Context) (Checkpoint, bool, error)
	Snapshot(context.Context) (Snapshot, error)
	Commit(context.Context, Snapshot, []PendingEvent) error
	MarkRequired(context.Context) error
	Subscribe(context.Context, string) error
	Read(context.Context, string, int) ([]Event, error)
	Acknowledge(context.Context, string, string) error
	CloseSubscription(context.Context, string) error
	DeliveryFailed(context.Context, string, string) error
}

// NotificationTransport is the accepted optional hint-provider contract only.
// No ZeroMQ implementation/dependency is bundled. Hints never prove acceptance
// or financial readiness: reconcile authoritative RPC state after any hint.
// An integrator owns the provider and must qualify its context/Close behavior.
type NotificationTransport interface {
	WaitHint(context.Context, time.Duration) error
	Close() error
}

var _ CheckpointStore = (*Store)(nil)
