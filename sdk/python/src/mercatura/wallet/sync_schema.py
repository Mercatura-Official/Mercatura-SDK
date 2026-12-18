# SPDX-License-Identifier: MIT
"""Schema6 discovery anchors, discovery horizons and bounded work infrastructure."""
SYNC_SCHEMA=(
    'CREATE TABLE wallet_chain_anchors (sequence INTEGER PRIMARY KEY AUTOINCREMENT,height INTEGER NOT NULL CHECK(typeof(height)=\'integer\' AND height>=0),block_hash TEXT NOT NULL UNIQUE CHECK(length(block_hash)=64),previous_hash TEXT CHECK(previous_hash IS NULL OR length(previous_hash)=64),active INTEGER NOT NULL CHECK(active IN (0,1)))',
    'CREATE UNIQUE INDEX active_chain_height ON wallet_chain_anchors(height) WHERE active=1',
    'CREATE INDEX chain_anchor_active_height ON wallet_chain_anchors(active,height)',
    "CREATE TRIGGER chain_anchor_keep BEFORE DELETE ON wallet_chain_anchors BEGIN SELECT RAISE(ABORT,'retained chain evidence'); END",
    "CREATE TABLE wallet_address_scan (address_sequence INTEGER PRIMARY KEY REFERENCES wallet_addresses(sequence),from_height INTEGER NOT NULL CHECK(typeof(from_height)='integer' AND from_height>=0),anchor_hash TEXT CHECK(anchor_hash IS NULL OR length(anchor_hash)=64),scan_required INTEGER NOT NULL CHECK(scan_required IN (0,1)))",
    'CREATE INDEX dirty_address_horizon ON wallet_address_scan(from_height,address_sequence) WHERE scan_required=1',
    'CREATE INDEX output_spending_sequence ON wallet_outputs(spending_txid,sequence)',
    'CREATE INDEX output_transaction_sequence ON wallet_outputs(txid,sequence)',
    'CREATE INDEX output_coinbase_height_sequence ON wallet_outputs(coinbase,height,sequence)',
    'CREATE INDEX history_state_sequence ON wallet_history(state,sequence)',
    "CREATE TABLE wallet_output_buckets (output_sequence INTEGER PRIMARY KEY REFERENCES wallet_outputs(sequence),bucket TEXT NOT NULL CHECK(bucket IN ('CONFIRMED','UNCONFIRMED','IMMATURE','SPENT','UNKNOWN','CONFLICTED')),reserved INTEGER NOT NULL CHECK(reserved IN (0,1)),units INTEGER NOT NULL CHECK(typeof(units)='integer' AND units>=0))",
    "CREATE TABLE wallet_balance_totals (singleton INTEGER PRIMARY KEY CHECK(singleton=1),confirmed TEXT NOT NULL,unconfirmed TEXT NOT NULL,immature TEXT NOT NULL,unknown TEXT NOT NULL,conflicted TEXT NOT NULL,reserved TEXT NOT NULL,reserved_confirmed TEXT NOT NULL,revision INTEGER NOT NULL CHECK(typeof(revision)='integer' AND revision>=0))",
    "CREATE TABLE wallet_mempool_batches (sequence INTEGER PRIMARY KEY AUTOINCREMENT,node_sequence TEXT NOT NULL CHECK(length(node_sequence) BETWEEN 1 AND 20),fingerprint TEXT NOT NULL CHECK(length(fingerprint)=64),tip_hash TEXT NOT NULL CHECK(length(tip_hash)=64),state TEXT NOT NULL CHECK(state IN ('OPEN','COMPLETE')))",
    "CREATE UNIQUE INDEX one_open_mempool_batch ON wallet_mempool_batches(state) WHERE state='OPEN'",
    "CREATE TABLE wallet_mempool_items (sequence INTEGER PRIMARY KEY AUTOINCREMENT,batch_sequence INTEGER NOT NULL REFERENCES wallet_mempool_batches(sequence),txid TEXT NOT NULL CHECK(length(txid)=64),processed INTEGER NOT NULL CHECK(processed IN (0,1)),UNIQUE(batch_sequence,txid))",
    'CREATE INDEX mempool_pending_sequence ON wallet_mempool_items(batch_sequence,processed,sequence)',
    'CREATE TABLE wallet_mempool_membership (txid TEXT PRIMARY KEY CHECK(length(txid)=64),last_batch INTEGER NOT NULL REFERENCES wallet_mempool_batches(sequence))',
    "CREATE TRIGGER mempool_keep_unfinished BEFORE DELETE ON wallet_mempool_items WHEN OLD.processed!=1 OR (SELECT state FROM wallet_mempool_batches WHERE sequence=OLD.batch_sequence)!='COMPLETE' BEGIN SELECT RAISE(ABORT,'unfinished scan work'); END",
)


SYNC_SCHEMA_V7=(
    'CREATE INDEX dirty_address_sequence ON wallet_address_scan(address_sequence) WHERE scan_required=1',
    "CREATE TABLE wallet_cursor_integrity (name TEXT PRIMARY KEY REFERENCES wallet_checkpoints(name),digest TEXT NOT NULL CHECK(length(digest)=64),revision INTEGER NOT NULL CHECK(typeof(revision)='integer' AND revision>=0))",
)
