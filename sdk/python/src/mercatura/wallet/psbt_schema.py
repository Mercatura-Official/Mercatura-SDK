# SPDX-License-Identifier: MIT
PSBT_SCHEMA=(
 "CREATE TABLE wallet_psbt_operations (operation_sequence INTEGER PRIMARY KEY REFERENCES wallet_operations(sequence),original BLOB NOT NULL CHECK(typeof(original)='blob' AND length(original) BETWEEN 5 AND 8388608),approval BLOB NOT NULL CHECK(typeof(approval)='blob' AND length(approval) BETWEEN 2 AND 1048576),original_hash TEXT NOT NULL CHECK(length(original_hash)=64),approval_hash TEXT NOT NULL CHECK(length(approval_hash)=64),exported INTEGER NOT NULL CHECK(exported IN (0,1)),sign_started INTEGER NOT NULL CHECK(sign_started IN (0,1)))",
 "CREATE TRIGGER psbt_approval_immutable BEFORE UPDATE ON wallet_psbt_operations WHEN NEW.operation_sequence!=OLD.operation_sequence OR NEW.original!=OLD.original OR NEW.approval!=OLD.approval OR NEW.original_hash!=OLD.original_hash OR NEW.approval_hash!=OLD.approval_hash OR NEW.exported<OLD.exported OR NEW.sign_started<OLD.sign_started BEGIN SELECT RAISE(ABORT,'immutable PSBT approval'); END",
 "CREATE TRIGGER psbt_approval_keep BEFORE DELETE ON wallet_psbt_operations BEGIN SELECT RAISE(ABORT,'retained PSBT approval'); END",
 "CREATE TABLE wallet_psbt_reservations (sequence INTEGER PRIMARY KEY AUTOINCREMENT,txid TEXT NOT NULL CHECK(length(txid)=64),vout INTEGER NOT NULL CHECK(vout BETWEEN 0 AND 4294967295),operation_sequence INTEGER NOT NULL REFERENCES wallet_operations(sequence),active INTEGER NOT NULL CHECK(active IN (0,1)),UNIQUE(operation_sequence,txid,vout))",
 "CREATE UNIQUE INDEX exclusive_psbt_input ON wallet_psbt_reservations(txid,vout) WHERE active=1",
 "CREATE INDEX psbt_reservation_operation ON wallet_psbt_reservations(operation_sequence,sequence)",
 "CREATE TRIGGER psbt_reservation_keep BEFORE DELETE ON wallet_psbt_reservations BEGIN SELECT RAISE(ABORT,'retained PSBT reservation'); END",
 "CREATE TABLE wallet_psbt_artifacts (sequence INTEGER PRIMARY KEY AUTOINCREMENT,operation_sequence INTEGER NOT NULL REFERENCES wallet_operations(sequence),kind TEXT NOT NULL CHECK(kind IN ('EXPORTED','PARTIAL','SIGNED')),payload BLOB NOT NULL CHECK(typeof(payload)='blob' AND length(payload) BETWEEN 5 AND 8388608),sha256 TEXT NOT NULL CHECK(length(sha256)=64))",
 "CREATE INDEX psbt_artifact_operation ON wallet_psbt_artifacts(operation_sequence,sequence)",
 "CREATE TRIGGER psbt_artifact_keep BEFORE DELETE ON wallet_psbt_artifacts BEGIN SELECT RAISE(ABORT,'retained PSBT artifact'); END",
 "CREATE TRIGGER psbt_artifact_immutable BEFORE UPDATE ON wallet_psbt_artifacts BEGIN SELECT RAISE(ABORT,'immutable PSBT artifact'); END",
)

PSBT_SCHEMA_V12=(
 "CREATE TRIGGER psbt_reservation_identity BEFORE UPDATE ON wallet_psbt_reservations WHEN NEW.sequence!=OLD.sequence OR NEW.txid!=OLD.txid OR NEW.vout!=OLD.vout OR NEW.operation_sequence!=OLD.operation_sequence OR NEW.active>OLD.active BEGIN SELECT RAISE(ABORT,'immutable PSBT reservation'); END",
)
