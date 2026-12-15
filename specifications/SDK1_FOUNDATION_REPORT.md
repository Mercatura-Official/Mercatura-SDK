# SDK1 - Foundation and Core Source Audit

## Reference implementation

- Core version: v1.0.4
- Core branch: v1.0.4
- Core commit:
  a2e485bfa85c621a9dbace3e6a587544ac3fafdd
- SDK development version: 0.1.0-dev

## Completed work

- Local development environment.
- Independent SDK repository.
- Initial repository structure.
- Pinned Core source reference.
- Core source inventory.
- Production interface extraction.
- Production implementation extraction.
- Static RPC catalogue.
- Runtime RPC catalogue.
- Complete runtime RPC documentation.
- Cryptographic dependency discovery.
- Primary licensing discovery.
- Standalone native library discovery.
- Standard PQ authorization source audit.
- MercaWeave authorization source audit.
- MercaWeave PSBT integration audit.
- Wallet derivation and recovery source audit.
- Portable wallet format source audit.
- Reproducible compatibility baseline.
- Permanent joint Core and SDK release policy.
- Initial compatibility matrix.

## RPC discovery results

- Static registered handlers: 180.
- Public static handlers: 160.
- Hidden handlers: 20.
- Runtime public methods: 159.
- Runtime documentation coverage: 159 of 159.
- Unavailable public static method: getzmqnotifications.
- Reason: ZMQ disabled in the tested Core build.

## Development infrastructure

An isolated local regtest node was established using
Mercatura Core v1.0.4.

The SDK regtest data directory is excluded from Git.

No production Core source files were modified.

## Compatibility management

Every future Core and SDK release must undergo a
mandatory joint compatibility audit once the SDK
is operational.

See:

- CORE_SDK_RELEASE_POLICY.md
- COMPATIBILITY_MATRIX.md
- CORE_COMPATIBILITY_BASELINE.json

## Outstanding qualification

The following remain required before applicable
production SDK functionality can be qualified:

- Final SDK licensing approval.
- File-level dependency licensing verification.
- Independent cryptographic upstream provenance.
- Native library dependency boundary qualification.
- Native library portability testing.
- SDK implementation and regression testing.
- Cross-language compatibility testing.
- Wallet and recovery interoperability testing.
- Exchange and merchant integration qualification.
- Release compatibility certification.

## Scope limitation

SDK1 establishes the development foundation and
initial source compatibility baseline.

SDK1 does not certify a production SDK release,
independently reproduce the Core binaries, or
establish complete cryptographic security.

## Next phase

SDK2 - Architecture and Technical Specifications.
