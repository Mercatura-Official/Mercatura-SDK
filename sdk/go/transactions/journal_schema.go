// SPDX-License-Identifier: MIT
// Code generated from accepted Python journal schema3; DO NOT EDIT.
package transactions

var journalSchema = []string{
	"CREATE TABLE operations (id TEXT PRIMARY KEY, kind TEXT NOT NULL, evidence TEXT NOT NULL, digest TEXT NOT NULL, state TEXT NOT NULL)",
	"CREATE TABLE wallet_recovery (scope TEXT PRIMARY KEY)",
	"CREATE TABLE journal_capacity (id INTEGER PRIMARY KEY CHECK(id=1), operations INTEGER NOT NULL CHECK(operations>=0))",
	"CREATE INDEX journal_unresolved ON operations(state) WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR')",
	"CREATE TRIGGER journal_keep_capacity BEFORE DELETE ON journal_capacity BEGIN SELECT RAISE(ABORT,'retained capacity metadata'); END",
	"CREATE TRIGGER journal_count_insert AFTER INSERT ON operations BEGIN UPDATE journal_capacity SET operations=operations+1 WHERE id=1; END",
	"CREATE TRIGGER journal_keep_evidence BEFORE DELETE ON operations BEGIN SELECT RAISE(ABORT,'retained submission evidence'); END",
	"CREATE TRIGGER journal_immutable_evidence BEFORE UPDATE OF id,kind,evidence,digest ON operations BEGIN SELECT RAISE(ABORT,'immutable submission evidence'); END",
}

const journalSchemaSourceSHA256 = "68549575207951bd8c11e8ec3dcd20e64d095a8b7c569d09279a2d08f60b0551"
