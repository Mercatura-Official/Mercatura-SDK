# Mercatura Core and SDK Compatibility Matrix

## Current development baseline

| Core version | SDK version | Qualification | Scope |
|---|---|---|---|
| v1.0.4 | v0.1.0-dev | IN_PROGRESS | Source audit and RPC discovery |

## Reference Core revision

a2e485bfa85c621a9dbace3e6a587544ac3fafdd

## Observed runtime profile

- Platform: WSL2 Ubuntu, x86-64.
- Network: isolated regtest.
- Core version: v1.0.4.
- Public runtime RPC methods: 159.
- ZMQ: disabled.
- RPC documentation coverage: 159 of 159.

## Qualification details

| Area | Status |
|---|---|
| Core source discovery | Completed |
| RPC source discovery | Completed |
| Runtime RPC discovery | Completed |
| Cryptographic source discovery | Completed |
| Standard PQ source audit | Completed |
| MercaWeave source audit | Completed |
| Wallet recovery source audit | Completed |
| Portable format source audit | Completed |
| Independent binary provenance | Not qualified |
| Native SDK library | Not implemented |
| Python SDK | Not implemented |
| TypeScript SDK | Not implemented |
| Go SDK | Not implemented |
| Exchange integration | Not implemented |
| Merchant integration | Not implemented |
| Cross-language compatibility | Not tested |
| Release compatibility | Not qualified |

## Qualification rules

The current entry is a development baseline only.

It does not certify production compatibility or authorize
an SDK release.

Future entries must follow CORE_SDK_RELEASE_POLICY.md.
