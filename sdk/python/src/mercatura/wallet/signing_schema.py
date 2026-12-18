# SPDX-License-Identifier: MIT
"""Schema10 permanent original construction and one-time local signer ownership."""
SIGNING_SCHEMA=(
    "CREATE TABLE wallet_constructions (operation_sequence INTEGER PRIMARY KEY REFERENCES wallet_operations(sequence),unsigned_raw BLOB NOT NULL CHECK(typeof(unsigned_raw)='blob' AND length(unsigned_raw) BETWEEN 1 AND 8388608),request BLOB NOT NULL CHECK(typeof(request)='blob' AND length(request) BETWEEN 2 AND 1048576),raw_hash TEXT NOT NULL CHECK(length(raw_hash)=64),request_hash TEXT NOT NULL CHECK(length(request_hash)=64))",
    "CREATE TRIGGER construction_no_update BEFORE UPDATE ON wallet_constructions BEGIN SELECT RAISE(ABORT,'immutable signing approval'); END",
    "CREATE TRIGGER construction_no_delete BEFORE DELETE ON wallet_constructions BEGIN SELECT RAISE(ABORT,'permanent signing approval'); END",
    "CREATE TABLE wallet_signing_claims (operation_sequence INTEGER PRIMARY KEY REFERENCES wallet_constructions(operation_sequence),owner TEXT NOT NULL UNIQUE CHECK(length(owner)=36),phase TEXT NOT NULL CHECK(phase IN ('STARTED','SIGNED')))",
    "CREATE INDEX active_wallet_signing_claim ON wallet_signing_claims(operation_sequence) WHERE phase='STARTED'",
    "CREATE TRIGGER signing_claim_keep BEFORE DELETE ON wallet_signing_claims BEGIN SELECT RAISE(ABORT,'permanent signing claim'); END",
    "CREATE TRIGGER signing_claim_transition BEFORE UPDATE ON wallet_signing_claims WHEN NEW.operation_sequence!=OLD.operation_sequence OR NEW.owner!=OLD.owner OR OLD.phase!='STARTED' OR NEW.phase!='SIGNED' BEGIN SELECT RAISE(ABORT,'immutable signing claim'); END",
)
