# Mercatura SDK Implementation Roadmap

Development version: 1.0.0-dev
Target initial release: 1.0.0

## 1. Development principles

Preserve approved SDK2 specifications.

Implement RPC functionality before independent
native wallet functionality.

Maximize appropriate Mercatura Core source reuse.

Keep the shared native library independent of the
Core node engine.

Perform security testing continuously.

Do not postpone all security work until SDK11.

## 2. Weighted development roadmap

| Phase | Scope | Weight |
|---|---|---:|
| SDK1 | Foundation and Core audit | 5% |
| SDK2 | Technical specifications | 10% |
| SDK3 | Python RPC and blockchain | 10% |
| SDK4 | Exchange integration | 8% |
| SDK5 | Native PQ cryptography | 12% |
| SDK6 | Independent wallet and transactions | 12% |
| SDK7 | MercaWeave integration | 10% |
| SDK8 | Merchant integration | 5% |
| SDK9 | TypeScript implementation | 8% |
| SDK10 | Go implementation | 8% |
| SDK11 | Security and qualification | 8% |
| SDK12 | Documentation and release | 4% |

Weights are planning estimates, not measured
engineering effort or release readiness.

## 3. SDK3: Python RPC and blockchain

Primary prerequisite: approved SDK2 baseline.

Implement Python package foundation, network
identity, monetary types, structured errors,
authenticated RPC transport, typed RPC interfaces,
blockchain interfaces and applicable transaction
and event primitives.

Use the existing isolated regtest environment.

RPC-only functionality must not require native
cryptography or independent wallet encryption.

Qualify transport and financial execution semantics
before enabling applicable mutation interfaces.

Detailed SDK3 subphase designs require approval.

## 4. SDK4: Exchange integration

Primary prerequisite: qualified SDK3 interfaces.

Implement durable deposit and withdrawal accounting,
batching, fee allocation, operation journaling,
reconciliation and exchange readiness controls.

Use existing Core wallet capabilities through RPC.

Do not require independent SDK wallet functionality.

## 5. SDK5: Native PQ cryptography

Primary prerequisite: approved native architecture.

Implement the shared C++20 native library and C ABI.

Verify and pin mldsa-native source.

Reuse applicable Core cryptographic implementations.

Qualify native randomness, memory ownership,
cryptographic parity and Python native integration.

## 6. SDK6: Independent wallet and transactions

Prerequisites: SDK3 and SDK5.

Implement Standard PQ wallet functionality,
independent transaction authorization, PSBT,
authenticated wallet storage and recovery.

Qualify wallet encryption and recovery before
enabling production financial operations.

## 7. SDK7: MercaWeave integration

Prerequisites: SDK5 and SDK6.

Implement grouped authorization, address issuance,
MercaWeave PSBT and authenticated group recovery.

Preserve Standard PQ compatibility.

## 8. SDK8: Merchant integration

Prerequisites: SDK3 and applicable SDK4 primitives.

Implement invoices, direct payment accounting,
settlement, authorized refunds and applicable events.

Use qualified native wallet functionality only
where required by the selected integration mode.

## 9. SDK9: TypeScript

Reuse approved shared interfaces and native ABI.

Qualify Node.js runtime, RPC-only installation,
bigint monetary arithmetic and Node-API integration.

## 10. SDK10: Go

Reuse approved shared interfaces and native ABI.

Qualify Go runtime, RPC-only builds, cgo integration,
exact monetary arithmetic and resource ownership.

## 11. SDK11: Comprehensive qualification

Consolidate continuous implementation test evidence.

Perform applicable cross-platform, cross-language,
cryptographic, recovery, persistence, security,
sanitizer and interoperability qualification.

Resolve blocking findings.

## 12. SDK12: Documentation and release

Complete production documentation and examples.

Qualify release packages, dependency inventory,
third-party notices, authenticated signing,
checksums and release provenance.

Perform the mandatory joint Core and SDK audit.

Do not publish production releases automatically.

## 13. Implementation phase controls

Approve each numbered subphase design before
implementing its production functionality.

Maintain auditable commits and permanent
regression coverage.

Record specification corrections explicitly.

Do not silently alter permanent reference vectors.

## 14. Qualification boundaries

Completion of SDK2 does not establish production
implementation correctness or release readiness.

Each implementation phase requires its own
applicable completion and qualification evidence.
