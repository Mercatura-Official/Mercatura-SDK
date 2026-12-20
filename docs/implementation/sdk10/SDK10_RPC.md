# Go RPC implementation and qualification

Module `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`, package `rpc`.
Go1.27.5/Linux amd64 development qualification; SDK1.0.0-dev, pinned Core1.0.4.
RPC has no external Go modules, native library, Python, Node or cgo dependency.

Construct explicit `network.Parameters`, `rpc.Endpoint`, a credential provider and
`rpc.Client`. `rpc.New` is lazy; the first operation opens and verifies its physical
socket. `Close`/`defer` are mandatory ownership boundaries. A zero client is closed;
a zero endpoint or credentials value cannot connect. A zero `rpc.Config`/`Codec`
selects documented bounded defaults. Caller contexts bound total work; all duration,
connection, queue and codec limits remain explicit validated configuration.

```go
profile, err := network.New(network.Regtest, network.Options{})
if err != nil { return err }
endpoint, err := rpc.NewEndpoint(profile, rpc.EndpointOptions{Port: 27773})
if err != nil { return err }
cookie, err := rpc.NewCookieCredentials("/owned/regtest/.cookie")
if err != nil { return err }
client, err := rpc.New(endpoint, cookie, rpc.Config{DisableRetries: true})
if err != nil { return err }
defer client.Close()
value, err := client.Call(ctx, "getblockcount", nil)
```

The application must explicitly configure activation overrides that match its
owned node. The reused development fixture configures MercaWeave at height zero;
it uses `network.Options{MercaWeave: &network.Activation{Scheduled:true, Height:0}}`.
A default profile is not evidence for an overridden node. Default and custom
signet require the configured challenge in addition to chain and genesis evidence.

Every new TCP/TLS socket performs root-endpoint chain, genesis and Core-version
queries before normal operations. There is no implicit connection replacement,
HTTP agent retry or credential forwarding. Injected `ConnectionDialer` is a trusted
application/test boundary: it must return a new exclusive physical connection,
honor context and never reconnect inside a returned `net.Conn`. The SDK verifies
its returned socket independently and owns its closure. HTTPS always verifies
certificate chain and hostname, supports configured CA roots and minimum TLS1.2.
Non-loopback plain HTTP requires explicit private-tunnel configuration; the SDK
does not attest external tunnel security. Redirects and response compression are
rejected. Headers are bounded to64KiB independently of ordinary64MiB responses;
explicit larger response policies support growing block data up to16GiB.

Defaults are four physical connections/active operations,256 queued operations,
16MiB requests,64MiB responses,64 JSON nesting levels,256-character number tokens
and100 requests per batch. Admission precedes payload encoding, bounding expensive
encoding to active slots. Idle sockets expire after60seconds. Connect/pool defaults
are5seconds, inactivity30seconds and total request60seconds. All retries and delays
fit the original caller deadline. No background reconnect or wallet worker exists.
Caller-supplied parameter containers must remain unchanged until a call returns.

`Call`/`Do` accept only explicitly audited read-only methods. The160-entry immutable
catalogue preserves accepted source/classification/wallet metadata; metadata does
not make all160 commands operational. Unknown, financial, broadcast, address,
wallet creation/import and signing operations are blocked from raw access.
`Administrative` requires explicit authorization and only admits the three existing
nonfinancial administrative methods. Typed financial controllers are a subsequent
SDK10.6 gate; the transport's private execution path is qualified with synthetic
local mocks only and is not public financial authorization. Ordinary batches are
read-only, non-atomic, bounded and correlated by ID into application request order.
Individual Core errors remain identifiable. Dependent operations stay sequential.

`ForWallet` creates an explicit immutable scope. Wallet-required operations cannot
fall back to root; node operations route to root. UTF-8 wallet path components use
canonical percent encoding, including `+` as `%2B`. Closing a child cancels its work;
closing the root cancels all scopes and closes owned physical connections.
Credentials support static, environment, context-aware application callbacks and
Linux-owned private cookie files. Cookie symlinks, nonregular files, other owners,
group/world access, invalid UTF-8 and excessive input are rejected. Rotation is
observed without persisting plaintext SDK credential files. A definitive cookie
rejection can refresh one read-only request within its existing retry budget.
Application credential providers must honor context. Other filesystem platforms
remain unqualified; cookie access fails explicitly there.

JSON numbers remain `json.Number` without floating-point conversion. RPC encoding
supports exact Go integers, exact number tokens and MCA `amounts.Amount` values.
Shared financial JSON uses base-unit strings separately from RPC MCA number tokens.
Duplicate keys, malformed UTF-8/UTF-16, nonfinite values, trailing JSON and invalid
response IDs/envelopes fail explicitly. Null remains distinct from missing result.
Unknown optional fields are retained for explicit access; ordinary diagnostics
redact result/parameter/authentication contents. Remote error text/data is not
exposed in diagnostic messages; numeric Core codes and explicit redaction markers
are preserved.

Only the qualified read-only registry may retry transient transport failures.
Malformed responses, Core errors, general authentication rejection and financial
operations do not automatically retry. Cancellation before dispatch is distinguished
from interruption after possible execution. Native or remote execution cannot be
reversed by cancelling a local wait. Ambiguous financial errors retain mandatory
reconciliation and never authorize a replacement payment. Socket inactivity and
total request deadlines remain distinct even when Go's context timer races I/O.

`Synchronized` describes the last validated chain observation, not guaranteed live
freshness. `Compatibility` reports an observed pinned version match, not proof of
remote source identity, honesty or release qualification. `Capability` queries
actual Core help and distinguishes available/unavailable/unsupported/unknown.
`FinanciallyReady` remains false: connectivity, capability, version and matching
balances do not establish wallet authority, recovery or accounting readiness.

SDK10.5 evidence includes owned HTTP/TLS/auth/cookie/path, replacement socket,
signet, exact JSON, limits, queue, close, retry, batch, deadline and no-replay cases;
Go race detection, codec fuzzing, cgo-disabled copied-module and isolated consumer
contexts; and independent Go read-only pinned-Core execution. The mature owned
chain stays at178, all retained offline outpoints remain unspent and the node is
stopped. No addresses, financial signatures, submissions or blocks were created.
Python's role in live qualification is maintainer-only fixture ownership/lifecycle.

MercaWeave is available in explicit network/address profiles with eligible shared
authorization. Its future typed financial integration must preserve group custody,
distribution, retirement and recovery evidence. Potential size, fee and congestion
savings depend on actual structure; Standard PQ remains the separate-authorization
alternative. RPC readiness or notification delivery never authorizes either scheme.
