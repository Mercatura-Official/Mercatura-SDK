# Package events

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events`.

[Capability guide](../EVENTS_AND_WEBHOOKS.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="checkpointstore"></a>

## CheckpointStore

CheckpointStore is the existing replaceable event durability contract. The
bundled qualified implementation is Store (SQLite); no alternative backend is
provided. Implementations must honor context, atomic revision/sequence checks,
permanent event identity, consumer isolation and bounded processing. A custom
implementation requires its own durability qualification. Poller borrows it.

```go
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
```

[Source](../../../sdk/go/events/contracts.go)

<a id="notificationtransport"></a>

## NotificationTransport

NotificationTransport is the accepted optional hint-provider contract only.
No ZeroMQ implementation/dependency is bundled. Hints never prove acceptance
or financial readiness: reconcile authoritative RPC state after any hint.
An integrator owns the provider and must qualify its context/Close behavior.

```go
type NotificationTransport interface {
	WaitHint(context.Context, time.Duration) error
	Close() error
}
```

[Source](../../../sdk/go/events/contracts.go)

<a id="identity"></a>

## Identity

Identity permanently binds a noncredential stream to endpoint, wallet and full
network/challenge/activation identity. Zero is invalid.

```go
type Identity struct{ record string }
```

[Source](../../../sdk/go/events/models.go)

<a id="streamidentity"></a>

## StreamIdentity

```go
func StreamIdentity(endpoint rpc.Endpoint, sourceID, streamID string) (Identity, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="localidentity"></a>

## LocalIdentity

LocalIdentity binds a public durable outbox to its full network/challenge and
activation profile, explicit kind and bounded immutable application scope.
It creates no store, network connection or worker and grants no financial right.

```go
// LocalIdentity binds a public durable outbox to its full network/challenge and
// activation profile, explicit kind and bounded immutable application scope.
// It creates no store, network connection or worker and grants no financial right.
func LocalIdentity(profile network.Parameters, sourceID, streamID, kind string, scope map[string]string) (Identity, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="identity-valid"></a>

## Identity.Valid

```go
func (i Identity) Valid() bool
```

[Source](../../../sdk/go/events/models.go)

<a id="identity-equal"></a>

## Identity.Equal

```go
func (i Identity) Equal(other Identity) bool
```

[Source](../../../sdk/go/events/models.go)

<a id="identity-record"></a>

## Identity.Record

```go
func (i Identity) Record() (map[string]any, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="identity-string"></a>

## Identity.String

```go
func (i Identity) String() string
```

[Source](../../../sdk/go/events/models.go)

<a id="identity-gostring"></a>

## Identity.GoString

```go
func (i Identity) GoString() string
```

[Source](../../../sdk/go/events/models.go)

<a id="event"></a>

## Event

Event is immutable original wire evidence plus a local replay observation.
ExactBody returns original bytes, independent of subsequent delivery retries.

```go
type Event struct {
	ID, Type, Sequence string
	Replay             bool
	record             string
}
```

[Source](../../../sdk/go/events/models.go)

<a id="event-record"></a>

## Event.Record

```go
func (e Event) Record() (map[string]any, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="event-exactbody"></a>

## Event.ExactBody

```go
func (e Event) ExactBody() []byte
```

[Source](../../../sdk/go/events/models.go)

<a id="event-payload"></a>

## Event.Payload

```go
func (e Event) Payload() (map[string]any, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="event-string"></a>

## Event.String

```go
func (e Event) String() string
```

[Source](../../../sdk/go/events/models.go)

<a id="event-gostring"></a>

## Event.GoString

```go
func (e Event) GoString() string
```

[Source](../../../sdk/go/events/models.go)

<a id="pendingevent"></a>

## PendingEvent

```go
type PendingEvent struct {
	Type    string
	Payload map[string]any
}
```

[Source](../../../sdk/go/events/models.go)

<a id="snapshot"></a>

## Snapshot

Snapshot is a copied local optimistic state. Commit validates both revision
and previous event sequence. It grants no financial readiness or authority.

```go
type Snapshot struct {
	Revision int64
	State    map[string]any
}
```

[Source](../../../sdk/go/events/models.go)

<a id="checkpoint"></a>

## Checkpoint

```go
type Checkpoint struct{ record string }
```

[Source](../../../sdk/go/events/models.go)

<a id="checkpoint-record"></a>

## Checkpoint.Record

```go
func (c Checkpoint) Record() (map[string]any, error)
```

[Source](../../../sdk/go/events/models.go)

<a id="checkpoint-ready"></a>

## Checkpoint.Ready

```go
func (c Checkpoint) Ready() bool
```

[Source](../../../sdk/go/events/models.go)

<a id="checkpoint-string"></a>

## Checkpoint.String

```go
func (c Checkpoint) String() string
```

[Source](../../../sdk/go/events/models.go)

<a id="checkpoint-gostring"></a>

## Checkpoint.GoString

```go
func (c Checkpoint) GoString() string
```

[Source](../../../sdk/go/events/models.go)

<a id="polleroptions"></a>

## PollerOptions

```go
type PollerOptions struct {
	SourceID, StreamID                  string
	StartHeight, RequiredConfirmations  int64
	RecentHistory, MaximumBlocksPerPoll int
	Interval, OperationTimeout          time.Duration
	WalletJournal                       *transactions.Journal
	ChainOnly                           bool
}
```

[Source](../../../sdk/go/events/poller.go)

<a id="poller"></a>

## Poller

Poller borrows RPC, Store and optional wallet journal. Construction starts no
workers. Poll is nonoverlapping; Run is an explicit blocking loop. Close cancels
accepted read-only polling and drains it, without closing borrowed resources.
ChainOnly omits the finite legacy wallet map and claims no wallet accounting
completeness; exchange monitoring separately normalizes permanent wallet history.

```go
type Poller struct {
	rpc     *rpc.Client
	store   CheckpointStore
	options PollerOptions
	gate    sync.Mutex
	stop    context.Context
	cancel  context.CancelFunc
}
```

[Source](../../../sdk/go/events/poller.go)

<a id="newpoller"></a>

## NewPoller

```go
func NewPoller(client *rpc.Client, store CheckpointStore, options PollerOptions) (*Poller, error)
```

[Source](../../../sdk/go/events/poller.go)

Construction: follow the [capability guide](../EVENTS_AND_WEBHOOKS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="poller-poll"></a>

## *Poller.Poll

```go
func (p *Poller) Poll(ctx context.Context) (out Checkpoint, err error)
```

[Source](../../../sdk/go/events/poller.go)

<a id="poller-run"></a>

## *Poller.Run

Run blocks until caller cancellation or Close. It creates no worker and retries
only read-only polling, with bounded backoff; consumers retain independent ack.

```go
// Run blocks until caller cancellation or Close. It creates no worker and retries
// only read-only polling, with bounded backoff; consumers retain independent ack.
func (p *Poller) Run(ctx context.Context) error
```

[Source](../../../sdk/go/events/poller.go)

<a id="poller-consume"></a>

## *Poller.Consume

```go
func (p *Poller) Consume(ctx context.Context, subscription string, callback func(Event) error, limit int) error
```

[Source](../../../sdk/go/events/poller.go)

<a id="poller-zmqcapability"></a>

## *Poller.ZMQCapability

```go
func (p *Poller) ZMQCapability(ctx context.Context) (rpc.CapabilityState, error)
```

[Source](../../../sdk/go/events/poller.go)

<a id="poller-close"></a>

## *Poller.Close

```go
func (p *Poller) Close() error
```

[Source](../../../sdk/go/events/poller.go)

<a id="storagepolicy"></a>

## StoragePolicy

```go
type StoragePolicy struct {
	MaximumPending       int
	MaximumDatabaseBytes int64
	MinimumFreeBytes     *uint64
	BusyTimeout          *time.Duration
	OperationTimeout     time.Duration
	CacheKiB             int
}
```

[Source](../../../sdk/go/events/store.go)

<a id="store"></a>

## Store

Store owns a dedicated trusted private local SQLite event database. Zero is
closed; aliases share ownership. Close drains operations. The Go-specific
application identity/schema does not claim direct live Python/TypeScript DB
interchange; exact portable event and checkpoint representations are shared.

```go
type Store struct{ state *storeState }
```

[Source](../../../sdk/go/events/store.go)

<a id="openstore"></a>

## OpenStore

```go
func OpenStore(ctx context.Context, path string, identity Identity, policy StoragePolicy) (*Store, error)
```

[Source](../../../sdk/go/events/store.go)

Construction: follow the [capability guide](../EVENTS_AND_WEBHOOKS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="store-identity"></a>

## *Store.Identity

```go
func (s *Store) Identity() Identity
```

[Source](../../../sdk/go/events/store.go)

<a id="store-snapshot"></a>

## *Store.Snapshot

```go
func (s *Store) Snapshot(ctx context.Context) (out Snapshot, err error)
```

[Source](../../../sdk/go/events/store.go)

<a id="store-checkpoint"></a>

## *Store.Checkpoint

```go
func (s *Store) Checkpoint(ctx context.Context) (Checkpoint, bool, error)
```

[Source](../../../sdk/go/events/store.go)

<a id="store-commit"></a>

## *Store.Commit

```go
func (s *Store) Commit(ctx context.Context, previous Snapshot, events []PendingEvent) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-markrequired"></a>

## *Store.MarkRequired

```go
func (s *Store) MarkRequired(ctx context.Context) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-subscribe"></a>

## *Store.Subscribe

```go
func (s *Store) Subscribe(ctx context.Context, subscription string) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-read"></a>

## *Store.Read

```go
func (s *Store) Read(ctx context.Context, subscription string, limit int) (out []Event, err error)
```

[Source](../../../sdk/go/events/store.go)

<a id="store-acknowledge"></a>

## *Store.Acknowledge

```go
func (s *Store) Acknowledge(ctx context.Context, subscription, sequence string) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-deliveryfailed"></a>

## *Store.DeliveryFailed

```go
func (s *Store) DeliveryFailed(ctx context.Context, subscription, sequence string) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-closesubscription"></a>

## *Store.CloseSubscription

```go
func (s *Store) CloseSubscription(ctx context.Context, subscription string) error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-pruneacknowledged"></a>

## *Store.PruneAcknowledged

PruneAcknowledged removes at most limit entries older than thirty days and
acknowledged by every retained subscriber. Sequence identities never restart.
A new consumer requesting pruned history fails closed on the resulting gap.

```go
// PruneAcknowledged removes at most limit entries older than thirty days and
// acknowledged by every retained subscriber. Sequence identities never restart.
// A new consumer requesting pruned history fails closed on the resulting gap.
func (s *Store) PruneAcknowledged(ctx context.Context, limit int) (out int, err error)
```

[Source](../../../sdk/go/events/store.go)

<a id="store-close"></a>

## *Store.Close

```go
func (s *Store) Close() error
```

[Source](../../../sdk/go/events/store.go)

<a id="store-string"></a>

## *Store.String

```go
func (s *Store) String() string
```

[Source](../../../sdk/go/events/store.go)

<a id="store-gostring"></a>

## *Store.GoString

```go
func (s *Store) GoString() string
```

[Source](../../../sdk/go/events/store.go)
