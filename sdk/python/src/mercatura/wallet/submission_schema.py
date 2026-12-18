# SPDX-License-Identifier: MIT
"""Permanent one-time submission intent; no timeout or claim recycling."""
SUBMISSION_SCHEMA=(
 "CREATE TABLE wallet_submissions (operation_sequence INTEGER PRIMARY KEY REFERENCES wallet_operations(sequence),journal_id TEXT NOT NULL UNIQUE CHECK(length(journal_id)=69),raw_hash TEXT NOT NULL CHECK(length(raw_hash)=64),anchor TEXT NOT NULL CHECK(length(anchor)=64))",
 "CREATE TRIGGER submission_intent_keep BEFORE DELETE ON wallet_submissions BEGIN SELECT RAISE(ABORT,'retained submission intent'); END",
 "CREATE TRIGGER submission_intent_immutable BEFORE UPDATE ON wallet_submissions BEGIN SELECT RAISE(ABORT,'immutable submission intent'); END",
)
