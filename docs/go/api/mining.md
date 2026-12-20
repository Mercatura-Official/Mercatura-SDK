# Package mining

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mining`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="client"></a>

## Client

Client borrows a root RPC scope and starts no workers. Zero is invalid.

```go
type Client struct{ chain *blockchain.Client }
```

[Source](../../../sdk/go/mining/mining.go)

<a id="new"></a>

## New

New performs no network operation or mining and retains no wallet authority.

```go
// New performs no network operation or mining and retains no wallet authority.
func New(client *rpc.Client) (*Client, error)
```

[Source](../../../sdk/go/mining/mining.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-info"></a>

## *Client.Info

```go
func (c *Client) Info(ctx context.Context) (map[string]any, error)
```

[Source](../../../sdk/go/mining/mining.go)

<a id="client-capacity"></a>

## *Client.Capacity

```go
func (c *Client) Capacity(height int64) (int64, error)
```

[Source](../../../sdk/go/mining/mining.go)

<a id="client-emission"></a>

## *Client.Emission

```go
func (c *Client) Emission(ctx context.Context) (blockchain.EmissionInfo, error)
```

[Source](../../../sdk/go/mining/mining.go)
