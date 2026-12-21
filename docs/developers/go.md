# Go SDK

The module lives at [`sdk/go`](../../sdk/go/go.mod). Use Go 1.27.5. For an isolated local application, set `MCA_GO_MODULE` to the absolute path to the reviewed module directory and run these commands from a new directory:

```sh
go mod init example.local/mercatura-app
go mod edit -require=git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go@v0.0.0
go mod edit "-replace=git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go=$MCA_GO_MODULE"
```

Copy [the first RPC example](../../sdk/go/examples/first-rpc/main.go) to `main.go`. Run `GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 go run .` for a local configuration check. On Linux, add `-read -port "$MCA_REGTEST_PORT" -cookie "$MCA_REGTEST_COOKIE"` to perform the owned regtest read. The Windows RPC profile uses static or application-provided credentials. The example's cookie mode requires Linux.

The examples use `network`, `rpc` and exact amount packages from the SDK module. Pass a `context.Context` to bound caller work and close clients and stores. After dispatch, cancellation can leave a financial outcome ambiguous. Retain the original operation and reconcile it.

With cgo enabled on the qualified Linux profile, independent wallets need the verified native image and SQLite development headers and library. The wallet examples accept `-library-sha256` for a separately qualified native
image. Obtain this digest from verified release provenance. If omitted, the
examples pin the verified Linux binary for the current SDK version. With cgo disabled, use RPC and
supported public formats. Native and SQLite opens report unavailable. On Windows x64, qualification covers the cgo-disabled RPC path and tested public primitives. Windows cookie handling, Go native binding and Windows financial storage are unsupported.

[Public Go API](../go/API_REFERENCE.md) · [Independent wallets](../go/INDEPENDENT_WALLETS.md) · [Exchange](../go/EXCHANGE.md) · [Merchant](../go/MERCHANT.md)

[Developer index](README.md) · [Compatibility](compatibility.md) · [Troubleshooting](troubleshooting.md)
