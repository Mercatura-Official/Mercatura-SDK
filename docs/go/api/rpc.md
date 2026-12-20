# Package rpc

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="connectionstate"></a>

## ConnectionState

ConnectionState describes transport evidence; Ready does not establish wallet
financial readiness, recovery, synchronization or authorization.

```go
type ConnectionState uint32
```

[Source](../../../sdk/go/rpc/client.go)

<a id="disconnected"></a>

## Disconnected

```go
const Disconnected ConnectionState = iota
```

[Source](../../../sdk/go/rpc/client.go)

<a id="connecting"></a>

## Connecting

```go
const Connecting
```

[Source](../../../sdk/go/rpc/client.go)

<a id="verifying"></a>

## Verifying

```go
const Verifying
```

[Source](../../../sdk/go/rpc/client.go)

<a id="ready"></a>

## Ready

```go
const Ready
```

[Source](../../../sdk/go/rpc/client.go)

<a id="degraded"></a>

## Degraded

```go
const Degraded
```

[Source](../../../sdk/go/rpc/client.go)

<a id="closed"></a>

## Closed

```go
const Closed
```

[Source](../../../sdk/go/rpc/client.go)

<a id="connectionstate-string"></a>

## ConnectionState.String

```go
func (s ConnectionState) String() string
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client"></a>

## Client

Client owns a bounded pool of explicitly verified physical connections. New is
lazy; Close is explicit and idempotent. Wallet children share their root pool;
closing a child cancels only its work, while closing the root cancels all scopes.

```go
type Client struct {
	root     *rootClient
	endpoint Endpoint
	life     context.Context
	cancel   context.CancelFunc
	closed   atomic.Bool
}
```

[Source](../../../sdk/go/rpc/client.go)

<a id="new"></a>

## New

```go
func New(endpoint Endpoint, credentials CredentialProvider, config Config) (*Client, error)
```

[Source](../../../sdk/go/rpc/client.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-endpoint"></a>

## *Client.Endpoint

```go
func (c *Client) Endpoint() Endpoint
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-state"></a>

## *Client.State

```go
func (c *Client) State() ConnectionState
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-responselimit"></a>

## *Client.ResponseLimit

ResponseLimit reports the immutable configured per-response byte ceiling.
A zero client reports zero and remains unusable.

```go
// ResponseLimit reports the immutable configured per-response byte ceiling.
// A zero client reports zero and remains unusable.
func (c *Client) ResponseLimit() int64
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-financiallyready"></a>

## *Client.FinanciallyReady

```go
func (c *Client) FinanciallyReady() bool
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-synchronized"></a>

## *Client.Synchronized

```go
func (c *Client) Synchronized() bool
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-forwallet"></a>

## *Client.ForWallet

```go
func (c *Client) ForWallet(name string) (*Client, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-string"></a>

## *Client.String

```go
func (c *Client) String() string
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-gostring"></a>

## *Client.GoString

```go
func (c *Client) GoString() string
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-close"></a>

## *Client.Close

```go
func (c *Client) Close() error
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-do"></a>

## *Client.Do

Do executes only explicitly classified read-only methods. Generic financial,
address-issuance, wallet-mutation and unknown calls cannot bypass typed authority.

```go
// Do executes only explicitly classified read-only methods. Generic financial,
// address-issuance, wallet-mutation and unknown calls cannot bypass typed authority.
func (c *Client) Do(ctx context.Context, request Request) (Response, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-call"></a>

## *Client.Call

```go
func (c *Client) Call(ctx context.Context, method string, params any) (any, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-batch"></a>

## *Client.Batch

Batch is read-only, bounded and correlated by ID, returning application order.
Individual Core errors remain in each Response; batches are not atomic.

```go
// Batch is read-only, bounded and correlated by ID, returning application order.
// Individual Core errors remain in each Response; batches are not atomic.
func (c *Client) Batch(ctx context.Context, requests []Request) ([]Response, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-administrative"></a>

## *Client.Administrative

Administrative requires explicit mutation authority for the three accepted
nonfinancial administrative operations. It never enables arbitrary financial RPC.

```go
// Administrative requires explicit mutation authority for the three accepted
// nonfinancial administrative operations. It never enables arbitrary financial RPC.
func (c *Client) Administrative(ctx context.Context, request Request, authorize bool) (any, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="capabilitystate"></a>

## CapabilityState

CapabilityState distinguishes unknown methods from recognized unavailable RPCs.

```go
type CapabilityState string
```

[Source](../../../sdk/go/rpc/client.go)

<a id="capabilityavailable"></a>

## CapabilityAvailable

```go
const CapabilityAvailable CapabilityState = "AVAILABLE"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="capabilityunavailable"></a>

## CapabilityUnavailable

```go
const CapabilityUnavailable CapabilityState = "UNAVAILABLE"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="capabilityunsupported"></a>

## CapabilityUnsupported

```go
const CapabilityUnsupported CapabilityState = "UNSUPPORTED"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="capabilityunknown"></a>

## CapabilityUnknown

```go
const CapabilityUnknown CapabilityState = "UNKNOWN"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-capability"></a>

## *Client.Capability

Capability queries the complete Core help catalogue. Registration alone does
not prove optional runtime availability or any wallet financial readiness.

```go
// Capability queries the complete Core help catalogue. Registration alone does
// not prove optional runtime availability or any wallet financial readiness.
func (c *Client) Capability(ctx context.Context, method string) (CapabilityState, error)
```

[Source](../../../sdk/go/rpc/client.go)

<a id="corecompatibility"></a>

## CoreCompatibility

CoreCompatibility describes observed pinned-version compatibility, separately
from wallet readiness and release/security qualification. A version match is
not proof of the remote node's source identity or honesty.

```go
type CoreCompatibility string
```

[Source](../../../sdk/go/rpc/client.go)

<a id="compatibilityunknown"></a>

## CompatibilityUnknown

```go
const CompatibilityUnknown CoreCompatibility = "UNKNOWN"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="compatibilityreferencematch"></a>

## CompatibilityReferenceMatch

```go
const CompatibilityReferenceMatch CoreCompatibility = "PINNED_VERSION_MATCH"
```

[Source](../../../sdk/go/rpc/client.go)

<a id="client-compatibility"></a>

## *Client.Compatibility

```go
func (c *Client) Compatibility() CoreCompatibility
```

[Source](../../../sdk/go/rpc/client.go)

<a id="codec"></a>

## Codec

Codec's zero value selects approved ordinary limits. Larger responses require
explicit AllowLargeResponses and a positive configured maximum, not a new
lifetime or block-capacity ceiling. Limits apply before allocating JSON trees.

```go
type Codec struct {
	RequestLimit, ResponseLimit          int64
	DepthLimit, NumericLimit, BatchLimit int
	AllowLargeResponses                  bool
}
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="codec-decode"></a>

## Codec.Decode

Decode preserves every exact number as json.Number, rejects duplicate keys,
invalid UTF-8/UTF-16, trailing JSON, nonfinite values and excessive nesting.

```go
// Decode preserves every exact number as json.Number, rejects duplicate keys,
// invalid UTF-8/UTF-16, trailing JSON, nonfinite values and excessive nesting.
func (c Codec) Decode(raw []byte) (any, error)
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="codec-encode"></a>

## Codec.Encode

Encode accepts exact integer values, json.Number, Amount/SignedAmount, strings,
booleans, nil, slices/arrays and string-keyed maps. Floating point, arbitrary
marshalers and structs are rejected. Amounts become exact MCA number tokens.

```go
// Encode accepts exact integer values, json.Number, Amount/SignedAmount, strings,
// booleans, nil, slices/arrays and string-keyed maps. Floating point, arbitrary
// marshalers and structs are rejected. Amounts become exact MCA number tokens.
func (c Codec) Encode(value any) ([]byte, error)
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="request"></a>

## Request

Request is a public request description. It has no financial authorization.
Parameters are encoded after bounded admission. Callers must not mutate supplied
parameters until the call returns. Diagnostics omit parameters.

```go
type Request struct {
	Method     string
	Parameters any
}
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="request-string"></a>

## Request.String

```go
func (r Request) String() string
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="request-gostring"></a>

## Request.GoString

```go
func (r Request) GoString() string
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="request-marshaljson"></a>

## Request.MarshalJSON

```go
func (r Request) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response"></a>

## Response

Response retains exact successful results and explicit safe error metadata.
Result and AdditionalFields return independent copies of parsed JSON values.

```go
type Response struct {
	valid            bool
	id               string
	result           any
	rpcError         *sdk.Error
	additional       map[string]any
	errorDataPresent bool
}
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-id"></a>

## Response.ID

```go
func (r Response) ID() string
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-successful"></a>

## Response.Successful

```go
func (r Response) Successful() bool
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-error"></a>

## Response.Error

```go
func (r Response) Error() error
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-result"></a>

## Response.Result

```go
func (r Response) Result() any
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-additionalfields"></a>

## Response.AdditionalFields

```go
func (r Response) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-errordatapresent"></a>

## Response.ErrorDataPresent

```go
func (r Response) ErrorDataPresent() bool
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-errordata"></a>

## Response.ErrorData

```go
func (r Response) ErrorData() any
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-string"></a>

## Response.String

```go
func (r Response) String() string
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="response-gostring"></a>

## Response.GoString

```go
func (r Response) GoString() string
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="codec-decoderesponse"></a>

## Codec.DecodeResponse

DecodeResponse validates an ordinary envelope and distinguishes null from absent.

```go
// DecodeResponse validates an ordinary envelope and distinguishes null from absent.
func (c Codec) DecodeResponse(raw []byte, id string) (Response, error)
```

[Source](../../../sdk/go/rpc/codec.go)

<a id="credentials"></a>

## Credentials

Credentials are opaque, immutable and redacted in all ordinary diagnostics.
Their zero value is invalid. Managed-language erasure is not guaranteed.

```go
type Credentials struct{ username, password string }
```

[Source](../../../sdk/go/rpc/config.go)

<a id="newcredentials"></a>

## NewCredentials

```go
func NewCredentials(username, password string) (Credentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="credentials-string"></a>

## Credentials.String

```go
func (c Credentials) String() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="credentials-gostring"></a>

## Credentials.GoString

```go
func (c Credentials) GoString() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="credentials-format"></a>

## Credentials.Format

```go
func (c Credentials) Format(s fmt.State, v rune)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="credentials-marshaljson"></a>

## Credentials.MarshalJSON

```go
func (c Credentials) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="credentialprovider"></a>

## CredentialProvider

CredentialProvider supplies explicit credentials within the operation context.
Implementations must respect cancellation and never log credential contents.

```go
type CredentialProvider interface {
	Credentials(context.Context, bool) (Credentials, error)
}
```

[Source](../../../sdk/go/rpc/config.go)

<a id="staticcredentials"></a>

## StaticCredentials

```go
func StaticCredentials(value Credentials) (CredentialProvider, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="environmentcredentials"></a>

## EnvironmentCredentials

EnvironmentCredentials reads the named environment variables only when called.

```go
type EnvironmentCredentials struct{ UsernameVariable, PasswordVariable string }
```

[Source](../../../sdk/go/rpc/config.go)

<a id="environmentcredentials-credentials"></a>

## EnvironmentCredentials.Credentials

```go
func (e EnvironmentCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="applicationcredentials"></a>

## ApplicationCredentials

ApplicationCredentials adapts a context-aware callback. Callback errors are
replaced with sanitized SDK errors rather than exposing arbitrary error text.

```go
type ApplicationCredentials func(context.Context) (Credentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="applicationcredentials-credentials"></a>

## ApplicationCredentials.Credentials

```go
func (a ApplicationCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="cookiecredentials"></a>

## CookieCredentials

CookieCredentials reopens and validates a bounded owned private cookie for each
request, so rotation is observed without persisting plaintext credentials.
Cookie filesystem qualification is currently Linux only.

```go
type CookieCredentials struct{ path string }
```

[Source](../../../sdk/go/rpc/config.go)

<a id="newcookiecredentials"></a>

## NewCookieCredentials

```go
func NewCookieCredentials(path string) (CookieCredentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="cookiecredentials-string"></a>

## CookieCredentials.String

```go
func (c CookieCredentials) String() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="cookiecredentials-gostring"></a>

## CookieCredentials.GoString

```go
func (c CookieCredentials) GoString() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="cookiecredentials-marshaljson"></a>

## CookieCredentials.MarshalJSON

```go
func (c CookieCredentials) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="cookiecredentials-credentials"></a>

## CookieCredentials.Credentials

```go
func (c CookieCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpointoptions"></a>

## EndpointOptions

EndpointOptions configures one explicit immutable RPC authority. Remote plain
HTTP requires an explicitly established private tunnel; the SDK cannot verify
the external tunnel's security. HTTPS always validates certificate and hostname.

```go
type EndpointOptions struct {
	Host          string
	Port          uint16
	HTTPS         bool
	PrivateTunnel bool
	TLSRoots      *x509.CertPool
}
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint"></a>

## Endpoint

```go
type Endpoint struct {
	network       network.Parameters
	host          string
	port          uint16
	https, tunnel bool
	wallet        string
	roots         *x509.CertPool
}
```

[Source](../../../sdk/go/rpc/config.go)

<a id="newendpoint"></a>

## NewEndpoint

```go
func NewEndpoint(params network.Parameters, options EndpointOptions) (Endpoint, error)
```

[Source](../../../sdk/go/rpc/config.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="endpoint-valid"></a>

## Endpoint.Valid

```go
func (e Endpoint) Valid() bool
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-network"></a>

## Endpoint.Network

```go
func (e Endpoint) Network() network.Parameters
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-host"></a>

## Endpoint.Host

```go
func (e Endpoint) Host() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-port"></a>

## Endpoint.Port

```go
func (e Endpoint) Port() uint16
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-wallet"></a>

## Endpoint.Wallet

```go
func (e Endpoint) Wallet() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-scheme"></a>

## Endpoint.Scheme

Scheme exposes noncredential transport identity for permanent application
bindings. Invalid zero endpoints return an empty string.

```go
// Scheme exposes noncredential transport identity for permanent application
// bindings. Invalid zero endpoints return an empty string.
func (e Endpoint) Scheme() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-forwallet"></a>

## Endpoint.ForWallet

```go
func (e Endpoint) ForWallet(name string) (Endpoint, error)
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-path"></a>

## Endpoint.Path

```go
func (e Endpoint) Path() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-string"></a>

## Endpoint.String

```go
func (e Endpoint) String() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="endpoint-gostring"></a>

## Endpoint.GoString

```go
func (e Endpoint) GoString() string
```

[Source](../../../sdk/go/rpc/config.go)

<a id="connectiondialer"></a>

## ConnectionDialer

Config's zero fields select frozen transport defaults. Explicit DisableRetries
distinguishes zero retries from the default two read-only retries.
ConnectionDialer is an optional trusted application/test injection boundary.
Each return must be a new exclusively owned physical connection; implementations
must honor context and must never reconnect within an existing net.Conn. The
SDK independently verifies every returned connection and owns its Close.

```go
type ConnectionDialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}
```

[Source](../../../sdk/go/rpc/config.go)

<a id="config"></a>

## Config

```go
type Config struct {
	Dialer                                                                ConnectionDialer
	Codec                                                                 Codec
	Timeout, ConnectTimeout, InactivityTimeout, IdleLifetime, PoolTimeout time.Duration
	Connections, Queued, Retries                                          int
	DisableRetries                                                        bool
	RequiredMethods                                                       []string
}
```

[Source](../../../sdk/go/rpc/config.go)

<a id="client-executecontrolled"></a>

## *Client.ExecuteControlled

ExecuteControlled is a sealed SDK-controller boundary. Applications cannot
construct its internal authority type. A zero value cannot authorize anything;
arbitrary method strings are never accepted here. Typed controllers enforce
spending policy, readiness and permanent journals before constructing authority.

```go
// ExecuteControlled is a sealed SDK-controller boundary. Applications cannot
// construct its internal authority type. A zero value cannot authorize anything;
// arbitrary method strings are never accepted here. Typed controllers enforce
// spending policy, readiness and permanent journals before constructing authority.
func (c *Client) ExecuteControlled(ctx context.Context, operation rpcauthority.Operation) (Response, error)
```

[Source](../../../sdk/go/rpc/controlled.go)

<a id="exactnumber"></a>

## ExactNumber

ExactNumber preserves bounded nonmonetary RPC decimals without binary floats.
Its zero value is zero. Rat returns a copy; callers cannot mutate this value.

```go
type ExactNumber struct{ token string }
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="newexactnumber"></a>

## NewExactNumber

```go
func NewExactNumber(token string) (ExactNumber, error)
```

[Source](../../../sdk/go/rpc/exact.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="exactnumber-string"></a>

## ExactNumber.String

```go
func (n ExactNumber) String() string
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="exactnumber-rat"></a>

## ExactNumber.Rat

```go
func (n ExactNumber) Rat() *big.Rat
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="exactnumber-sign"></a>

## ExactNumber.Sign

```go
func (n ExactNumber) Sign() int
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="exactnumber-compare"></a>

## ExactNumber.Compare

```go
func (n ExactNumber) Compare(other ExactNumber) int
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="exactnumber-marshaljson"></a>

## ExactNumber.MarshalJSON

```go
func (n ExactNumber) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/rpc/exact.go)

<a id="method"></a>

## Method

Method describes audited availability/classification, never financial authority.
Unknown, financial and broadcast methods cannot use ordinary raw Call or Batch.

```go
type Method struct {
	Name, Category, WalletScope, ExecutionClass, Source string
	SourceLine                                          int
	TypedResult                                         bool
}
```

[Source](../../../sdk/go/rpc/methods.go)

<a id="method-domain"></a>

## Method.Domain

```go
func (m Method) Domain() string
```

[Source](../../../sdk/go/rpc/methods.go)

<a id="method-operational"></a>

## Method.Operational

```go
func (m Method) Operational() bool
```

[Source](../../../sdk/go/rpc/methods.go)

<a id="methodinfo"></a>

## MethodInfo

```go
func MethodInfo(name string) (Method, bool)
```

[Source](../../../sdk/go/rpc/methods.go)

<a id="catalogue"></a>

## Catalogue

```go
func Catalogue() []Method
```

[Source](../../../sdk/go/rpc/methods.go)

<a id="field"></a>

## Field

Field preserves absence and null independently from a value's zero value.

```go
type Field[T any] struct {
	Present, Null bool
	Value         T
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="object"></a>

## Object

```go
func Object(value any) (map[string]any, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="fieldvalue"></a>

## FieldValue

```go
func FieldValue(value any, name string) (any, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="stringfield"></a>

## StringField

```go
func StringField(value any, name string) (string, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="integerfield"></a>

## IntegerField

```go
func IntegerField(value any, name string) (int64, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="unsignedfield"></a>

## UnsignedField

```go
func UnsignedField(value any, name string) (uint64, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="booleanfield"></a>

## BooleanField

```go
func BooleanField(value any, name string) (bool, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="arrayfield"></a>

## ArrayField

```go
func ArrayField(value any, name string) ([]any, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="hashidentifier"></a>

## HashIdentifier

HashIdentifier explicitly normalizes RPC hexadecimal input to canonical display
order. Strict identifier constructors remain separate at public interchange boundaries.

```go
// HashIdentifier explicitly normalizes RPC hexadecimal input to canonical display
// order. Strict identifier constructors remain separate at public interchange boundaries.
func HashIdentifier(value any) (id.Hash256, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="hexbytes"></a>

## HexBytes

```go
func HexBytes(value any, maximum int64) ([]byte, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="chaininfo"></a>

## ChainInfo

ChainInfo is a caller-owned observation, not wallet financial authorization.

```go
type ChainInfo struct {
	Chain                        string
	Blocks, Headers              int64
	BestBlockHash                id.BlockHash
	InitialBlockDownload, Pruned bool
	additional                   map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="chaininfo-additionalfields"></a>

## ChainInfo.AdditionalFields

```go
func (c ChainInfo) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parsechaininfo"></a>

## ParseChainInfo

```go
func ParseChainInfo(value any) (ChainInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="networkinfo"></a>

## NetworkInfo

```go
type NetworkInfo struct {
	Version         int64
	Subversion      string
	ProtocolVersion int64
	NetworkActive   bool
	Connections     int64
	additional      map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="networkinfo-additionalfields"></a>

## NetworkInfo.AdditionalFields

```go
func (n NetworkInfo) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parsenetworkinfo"></a>

## ParseNetworkInfo

```go
func ParseNetworkInfo(value any) (NetworkInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="blockheader"></a>

## BlockHeader

```go
type BlockHeader struct {
	Hash           id.BlockHash
	Confirmations  id.Confirmations
	Height         int64
	Previous, Next *id.BlockHash
	additional     map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="blockheader-additionalfields"></a>

## BlockHeader.AdditionalFields

```go
func (h BlockHeader) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parseblockheader"></a>

## ParseBlockHeader

```go
func ParseBlockHeader(value any) (BlockHeader, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="utxoinfo"></a>

## UTXOInfo

```go
type UTXOInfo struct {
	BestBlock     id.BlockHash
	Confirmations int64
	Amount        amounts.Amount
	Coinbase      bool
	script        map[string]any
	additional    map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="utxoinfo-scriptpubkey"></a>

## UTXOInfo.ScriptPubKey

```go
func (u UTXOInfo) ScriptPubKey() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="utxoinfo-additionalfields"></a>

## UTXOInfo.AdditionalFields

```go
func (u UTXOInfo) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parseutxoinfo"></a>

## ParseUTXOInfo

```go
func ParseUTXOInfo(value any) (*UTXOInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="walletinfo"></a>

## WalletInfo

```go
type WalletInfo struct {
	WalletName    string
	WalletVersion int64
	scanning      Field[any]
	additional    map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="walletinfo-scanning"></a>

## WalletInfo.Scanning

```go
func (w WalletInfo) Scanning() Field[any]
```

[Source](../../../sdk/go/rpc/models.go)

<a id="walletinfo-additionalfields"></a>

## WalletInfo.AdditionalFields

```go
func (w WalletInfo) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parsewalletinfo"></a>

## ParseWalletInfo

```go
func ParseWalletInfo(value any) (WalletInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="wallettransaction"></a>

## WalletTransaction

```go
type WalletTransaction struct {
	ID            id.TransactionID
	Amount        amounts.SignedAmount
	Fee           *amounts.SignedAmount
	Confirmations id.Confirmations
	additional    map[string]any
}
```

[Source](../../../sdk/go/rpc/models.go)

<a id="wallettransaction-additionalfields"></a>

## WalletTransaction.AdditionalFields

```go
func (w WalletTransaction) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/rpc/models.go)

<a id="parsewallettransaction"></a>

## ParseWalletTransaction

```go
func ParseWalletTransaction(value any) (WalletTransaction, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient"></a>

## TypedClient

TypedClient validates accepted method-specific response fields after envelopes.
It retains only the RPC scope and never independent private wallet handles.

```go
type TypedClient struct{ client *Client }
```

[Source](../../../sdk/go/rpc/models.go)

<a id="newtyped"></a>

## NewTyped

```go
func NewTyped(client *Client) (*TypedClient, error)
```

[Source](../../../sdk/go/rpc/models.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="execute"></a>

## Execute

Execute is a typed read-only extension boundary. Application decoders establish
no SDK qualification or financial authority; execution still uses the safety gate.

```go
// Execute is a typed read-only extension boundary. Application decoders establish
// no SDK qualification or financial authority; execution still uses the safety gate.
func Execute[T any](ctx context.Context, client *Client, request Request, decode func(any) (T, error)) (T, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-chaininfo"></a>

## *TypedClient.ChainInfo

```go
func (t *TypedClient) ChainInfo(ctx context.Context) (ChainInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-networkinfo"></a>

## *TypedClient.NetworkInfo

```go
func (t *TypedClient) NetworkInfo(ctx context.Context) (NetworkInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-blockhash"></a>

## *TypedClient.BlockHash

```go
func (t *TypedClient) BlockHash(ctx context.Context, height int64) (id.BlockHash, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-blockheader"></a>

## *TypedClient.BlockHeader

```go
func (t *TypedClient) BlockHeader(ctx context.Context, hash id.BlockHash) (BlockHeader, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-txout"></a>

## *TypedClient.TxOut

```go
func (t *TypedClient) TxOut(ctx context.Context, outpoint id.Outpoint, includeMempool bool) (*UTXOInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-walletinfo"></a>

## *TypedClient.WalletInfo

```go
func (t *TypedClient) WalletInfo(ctx context.Context) (WalletInfo, error)
```

[Source](../../../sdk/go/rpc/models.go)

<a id="typedclient-wallettransaction"></a>

## *TypedClient.WalletTransaction

```go
func (t *TypedClient) WalletTransaction(ctx context.Context, txid id.TransactionID) (WalletTransaction, error)
```

[Source](../../../sdk/go/rpc/models.go)
