# SDK3 implementation checkpoint

SDK2 starting commit: a774a53994a798c2a8c2775647551bc64cd1f732.
Core reference: a2e485bfa85c621a9dbace3e6a587544ac3fafdd (v1.0.4).

SDK3.1 implementation and local gates passed. The containing SDK3.1 commit is
the repository checkpoint; completion requires its verified equality with remote
main. SDK3.2–SDK3.16 not started. SDK3.1 carries 3% SDK3 planning weight.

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

Resume by checking git status/log and remote checkpoint before SDK3.2. Do not
repeat the specification index read; consult PROTOCOL_CONSTANTS.json and
SDK_PROTOCOL_SPECIFICATION.md for SDK3.2.
