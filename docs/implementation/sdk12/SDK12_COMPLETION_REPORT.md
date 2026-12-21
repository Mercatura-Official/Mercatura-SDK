# SDK12 independent qualification report

The SDK development candidate for Mercatura Core 1.0.4 passed joint
qualification within the [approved platform scope](SDK12_COMPATIBILITY.md).
The [developer entry point](../../../README.md) and curated guides are in
place. Installed examples passed in all four interfaces. Five scoped
artifacts reproduced byte for byte across two isolated builds. The
[provenance record](SDK12_5_QUALIFICATION.json) binds the checksums, SPDX SBOM
and notices to the candidate.

| Gate | Result |
| --- | --- |
| SDK12.1 Baseline | Qualified |
| SDK12.2 Developer documentation | Qualified |
| SDK12.3 Public APIs and installed examples | Qualified |
| SDK12.4 Offline packaging | Qualified for the development candidate |
| SDK12.5 Provenance and signing | Provenance and checksums verified. DEF-024 remains open. |
| SDK12.6 Qualification automation | Local tier executed. External workflows remain pending. |
| SDK12.7 Joint Core and SDK qualification | Qualified with documented restrictions for the development candidate. |
| SDK12.8 Final release | Independent audit performed. Stable promotion and authenticated signature remain pending. |

Subject to authoritative Git synchronization, the qualified weights total
80% of SDK12 and 99.2% of overall accepted development. The SDK remains
at 1.0.0-dev. There are no stable SDK tags, published SDK artifacts, external
package uploads or SDK mirror from this work. The
[signing handoff](SDK12_SIGNING_HANDOFF.md) records the public verification
review and the remaining owner-controlled gate.

The [SDK11 finding register](../sdk11/SDK11_FINDINGS_REGISTER.json) retains
the eight inherited matters and the two SDK11 corrections. SDK12 did not
change Core or runtime functionality. Installed qualification corrected
two TypeScript example imports and documented how to pin the explicit Go
example library digest. Raw unsuccessful build and test attempts remain in
local qualification storage. See the [release notes](SDK12_CANDIDATE_RELEASE_NOTES.md)
for capability and adoption details.
