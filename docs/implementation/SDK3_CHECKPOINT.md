# SDK3 implementation checkpoint

SDK2 starting commit: a774a53994a798c2a8c2775647551bc64cd1f732.
Core reference: a2e485bfa85c621a9dbace3e6a587544ac3fafdd (v1.0.4).

SDK3.1 completed: b15ede8a71e60e6640b5dff3fbaaa81b51c97295. Push succeeded
and remote main equality was verified both before and after server restart.
SDK3.2 local acceptance gates passed; the containing SDK3.2 commit becomes the
completed checkpoint after verified remote main equality. SDK3.3–SDK3.16 remain
unimplemented. Cumulative SDK3 weight after synchronization: 7% (overall 15.7%).

SDK3.1 evidence (2026-12-15):

- Added root pyproject.toml; source initializer, version mirror and py.typed;
  Python README; four standard-library foundation tests; exact build requirements
  and component-level build qualification record.
- Editable install passed; wheel build and isolated installation passed. Four
  tests passed against each installation, including outside-tree isolated imports.
  These are four unique unit tests, repeated for two installation modes.
- Wheel contains exactly eight allowed files, including MIT license and typing
  marker. No runtime requirements or unimplemented namespace packages included.
- All 16 historical validators passed: 3,840 checks, zero failures.
- All 110 historical SHA-256 entries matched. Pinned Core HEAD and both binary
  hashes matched; no tracked Core changes (including staging).
- Existing untracked Core resources were present before work and remain untouched.
- Origin URL verified; remote main equals initial local HEAD. Initial sandbox DNS
  failure resolved using authorized network execution.
- Qualified build scope and medium finding disposition are recorded in
  packaging/python-build-qualification.json. No platform qualification beyond
  Linux CPython 3.10.12; no stable release qualification.
- Temporary logs and build tools: /tmp/mercatura-sdk3-audit and
  /tmp/mercatura-sdk3-build. No daemon started; .regtest untouched.

## SDK3.2 evidence

Immutable Network and NetworkParameters profiles, recursively immutable generated
protocol reference, explicit identity verification, canonical genesis bytes,
custom signet challenge verification/message-start derivation, supported regtest
profiles, activation predicates and bounded capacity calculations implemented.
Consensus and policy namespaces remain distinct. No consensus engine implemented.

Eight new network unit tests; full suite 12 passed. Generation drift check passed.
All 16 historical validators passed (3,840 checks, zero failures); all 110 baseline
hashes, pinned Core HEAD, tracked-file integrity and binary hashes passed.
Wheel inventory expanded to ten files and checked; build qualification disposition
updated for the explicit package inventory. No runtime dependency additions.

Next: SDK3.3, consult SDK_MONETARY_SPECIFICATION.md, monetary-v1.json and the
monetary reference validator. Preserve historical artifacts; do not reread index.

Section 28 execution checkpoint: remaining execution budget is insufficient to
implement and qualify SDK3.3 safely in this run. No design, Core or security
blocker is asserted. Resume at SDK3.3; no acceptance gates are waived.
