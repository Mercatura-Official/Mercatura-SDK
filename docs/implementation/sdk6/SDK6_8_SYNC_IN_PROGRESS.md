# SDK6.8 implementation and evidence map

This record supersedes the initial planning checklist. Acceptance is recorded in
SDK6_8_QUALIFICATION.json and SDK6_CHECKPOINT.md only after final synchronization.

Implemented: bounded per-input/output events and durable atomic cursor/checksum;
constant-work exact balance ledger; parent-ordered persisted mempool snapshots;
partial-transaction evidence; retained chain anchors; bounded common-ancestor,
transaction/input restoration, maturity and address-horizon rollback; permanent
reservations; unknown-evidence financial holds; fresh derivation horizons and
conservative existing/watch/imported replay; schema5->8 bounded backfill.

Live evidence: SDK6_8_LIVE_QUALIFICATION.json reuses the owned101-block fixture,
without mining or Core wallets;100/101 maturity, rollback restart, reconsider,
fresh-address horizon and indexed operational plans. Earlier partial records are
retained as provenance and explicitly do not claim acceptance.

Source and isolated-wheel results, input hashes and test exclusions/limitations
are consolidated in SDK6_8_QUALIFICATION.json. No million-record benchmark repeated.
Wallet balances do not themselves authorize construction/signing/broadcast.
Continue9-18 for selection, independent transactions/fees/signing/PSBT/submission,
backup/recovery, documentation, integration and final owner acceptance.
