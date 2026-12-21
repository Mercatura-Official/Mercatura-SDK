# Mercatura Maintenance Batch 1

The Core working branch is `v1.0.5` from audited `v1.0.4` commit
`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. The published Core 1.0.4
commit is `f5c5801267baa733ca28bc02b4091e37418e1d3e`. Only README and
macOS release workflow paths differ between the release tag and the audit HEAD.

The SDK working branch is `v1.0.1` from the completed SDK12.8 development
and signed qualification commit `8270e2ea3e733aeeeac32ea9185083487fc9b0ba`.
The stable 1.0.0 build source is `886e247b438a650e50d9bf189a04725da40d4baa`.
See [SDK12 final qualification](../sdk12/SDK12_FINAL_QUALIFICATION.md)
and [the inherited findings register](../sdk11/SDK11_FINDINGS_REGISTER.json).

Core originally tracked `project/v1.0.4`; SDK originally tracked `origin/main`.
Both had zero staged or unstaged changes. Core had 6,404 untracked paths.
SDK had zero untracked paths. Both new branches were created without tracking.

| Matter | Evidence at intake |
| --- | --- |
| SDK3-BUILD-001 | SDK11 dependency inventory and SDK12 restricted offline wheel build |
| COINBASE-MATURITY-POLICY | SDK11.7 and Core maturity, mempool and wallet callers |
| REPEATED-DESTINATION-CORE-RPC | SDK11.8 and Core transaction output parser |
| SDK4-HISTORY-001 | SDK4.17 Core history finding and SDK11.6/11.7 |
| SDK9-NATIVE-003 | SDK9 native integration and SDK11.5 |
| SDK9-GROUP-001-PYTHON | SDK9.10 and SDK11.6 |
| RETIREMENT-ATTESTATION-GRAMMAR | SDK11.9 and original authenticated archives |
| SDK10-EVIDENCE-001 | SDK10.15/10.16 and SDK11.1 |

BP-015 and BP-034 are investigation-only. Native macOS ARM64 runtime
qualification requires a local Apple Silicon runtime.

| Matter | Maintenance disposition |
| --- | --- |
| SDK3-BUILD-001 | Curated input staging for the existing restricted wheel builder. General upstream setuptools risk remains outside this builder. |
| COINBASE-MATURITY-POLICY | Core next-block wallet selection at 100 confirmations. Retain SDK independent financial eligibility at 101 and use observed Core eligibility for Core-backed wallets. |
| REPEATED-DESTINATION-CORE-RPC | Allow repeated payments in ordered arrays. Preserve positional outputs and require index selection for ambiguous fee subtraction. |
| SDK4-HISTORY-001 | Bound Core response construction to the requested page. Deep offset and `listsinceblock` traversal remain open. BP-015 stays separate. |
| SDK9-NATIVE-003 | External Node 24/OpenSSL exit allocation. Keep the original independent runtime evidence and avoid process-wide cleanup. |
| SDK9-GROUP-001-PYTHON | Canonically order the bounded export before existing portable record validation. |
| RETIREMENT-ATTESTATION-GRAMMAR | Explicit source grammar support in Python and TypeScript, using the Go compatibility model. |
| SDK10-EVIDENCE-001 | [Rehashed and documented historical exclusions](HISTORICAL_EVIDENCE.md). New results use a separate manifest. |

See the [candidate changelog](CHANGELOG.md) and
[compatibility guidance](../../developers/compatibility.md).
