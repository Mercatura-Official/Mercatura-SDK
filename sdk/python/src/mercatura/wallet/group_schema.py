# SPDX-License-Identifier: MIT
"""SDK7 extension of the existing wallet database; no independent storage engine."""
from mercatura.errors import WalletError

ADDRESS_TABLE = "CREATE TABLE wallet_addresses (sequence INTEGER PRIMARY KEY AUTOINCREMENT,record_id TEXT NOT NULL UNIQUE CHECK(length(record_id)=36),operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),key_sequence INTEGER UNIQUE REFERENCES wallet_keys(sequence),address TEXT NOT NULL UNIQUE CHECK(length(address) BETWEEN 8 AND 90),script BLOB NOT NULL UNIQUE CHECK(typeof(script)='blob' AND length(script)=34),origin TEXT NOT NULL CHECK(origin IN ('DERIVED','IMPORTED','WATCH_ONLY','MERCAWEAVE')),CHECK((origin IN ('WATCH_ONLY','MERCAWEAVE') AND key_sequence IS NULL) OR (origin IN ('DERIVED','IMPORTED') AND key_sequence IS NOT NULL)))"

GROUP_SCHEMA = (
    "CREATE TABLE wallet_groups (sequence INTEGER PRIMARY KEY AUTOINCREMENT,record_id TEXT NOT NULL UNIQUE CHECK(length(record_id)=36),operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),account INTEGER NOT NULL CHECK(typeof(account)='integer' AND account BETWEEN 0 AND 4294967295),purpose INTEGER NOT NULL CHECK(typeof(purpose)='integer' AND purpose BETWEEN 0 AND 2),group_index INTEGER NOT NULL CHECK(typeof(group_index)='integer' AND group_index BETWEEN 0 AND 4294967295),public_key BLOB NOT NULL UNIQUE CHECK(typeof(public_key)='blob' AND length(public_key)=1952),origin TEXT NOT NULL CHECK(origin IN ('DERIVED','RECOVERED','WATCH_ONLY','CORE_BACKED')),vault_record_id TEXT REFERENCES encrypted_vault(record_id),state TEXT NOT NULL CHECK(state IN ('PREPARING','READY')),label TEXT NOT NULL CHECK(length(label)<=256),retired INTEGER NOT NULL CHECK(retired IN (0,1)),version INTEGER NOT NULL CHECK(typeof(version)='integer' AND version>=0),UNIQUE(account,purpose,group_index),CHECK((origin IN ('DERIVED','RECOVERED') AND vault_record_id IS NOT NULL) OR (origin IN ('WATCH_ONLY','CORE_BACKED') AND vault_record_id IS NULL)))",
    'CREATE INDEX group_account_purpose_sequence ON wallet_groups(account,purpose,sequence)',
    "CREATE INDEX active_group_sequence ON wallet_groups(sequence) WHERE retired=0 AND state='READY'",
    "CREATE INDEX active_group_account_purpose_sequence ON wallet_groups(account,purpose,sequence) WHERE retired=0 AND state='READY'",
    "CREATE TRIGGER group_no_delete BEFORE DELETE ON wallet_groups BEGIN SELECT RAISE(ABORT,'permanent group ownership'); END",
    "CREATE TRIGGER group_identity BEFORE UPDATE ON wallet_groups WHEN NEW.sequence!=OLD.sequence OR NEW.record_id!=OLD.record_id OR NEW.operation!=OLD.operation OR NEW.account!=OLD.account OR NEW.purpose!=OLD.purpose OR NEW.group_index!=OLD.group_index OR NEW.public_key!=OLD.public_key OR NEW.origin!=OLD.origin OR NEW.vault_record_id IS NOT OLD.vault_record_id OR NEW.version!=OLD.version+1 OR NEW.retired<OLD.retired OR (OLD.state='READY' AND NEW.state!='READY') BEGIN SELECT RAISE(ABORT,'immutable group identity'); END",
    "CREATE TRIGGER group_ready BEFORE UPDATE ON wallet_groups WHEN NEW.state='READY' AND ((SELECT count(*) FROM wallet_group_members WHERE group_sequence=NEW.sequence)=0 OR (NEW.origin IN ('DERIVED','RECOVERED') AND (SELECT count(*) FROM wallet_group_members WHERE group_sequence=NEW.sequence)!=64)) BEGIN SELECT RAISE(ABORT,'incomplete group membership'); END",
    'CREATE TABLE wallet_group_counters (account INTEGER NOT NULL CHECK(typeof(account)=\'integer\' AND account BETWEEN 0 AND 4294967295),purpose INTEGER NOT NULL CHECK(typeof(purpose)=\'integer\' AND purpose BETWEEN 0 AND 2),next_group INTEGER NOT NULL CHECK(typeof(next_group)=\'integer\' AND next_group BETWEEN 0 AND 4294967296),PRIMARY KEY(account,purpose))',
    "CREATE TRIGGER group_counter_keep BEFORE DELETE ON wallet_group_counters BEGIN SELECT RAISE(ABORT,'permanent group issuance'); END",
    "CREATE TRIGGER group_counter_forward BEFORE UPDATE ON wallet_group_counters WHEN NEW.account!=OLD.account OR NEW.purpose!=OLD.purpose OR NEW.next_group!=OLD.next_group+1 BEGIN SELECT RAISE(ABORT,'group issuance rollback'); END",
    'CREATE TABLE wallet_group_members (address_sequence INTEGER PRIMARY KEY REFERENCES wallet_addresses(sequence),group_sequence INTEGER NOT NULL REFERENCES wallet_groups(sequence),address_index INTEGER NOT NULL CHECK(typeof(address_index)=\'integer\' AND address_index BETWEEN 0 AND 63),nonce BLOB NOT NULL CHECK(typeof(nonce)=\'blob\' AND length(nonce)=32),UNIQUE(group_sequence,address_index))',
    "CREATE TRIGGER group_member_address BEFORE INSERT ON wallet_group_members WHEN NOT EXISTS(SELECT 1 FROM wallet_addresses WHERE sequence=NEW.address_sequence AND origin='MERCAWEAVE' AND substr(script,1,2)=x'5320') BEGIN SELECT RAISE(ABORT,'group address mismatch'); END",
    "CREATE TRIGGER group_member_keep BEFORE DELETE ON wallet_group_members BEGIN SELECT RAISE(ABORT,'permanent group membership'); END",
    "CREATE TRIGGER group_member_identity BEFORE UPDATE ON wallet_group_members BEGIN SELECT RAISE(ABORT,'immutable group membership'); END",
    'CREATE TABLE wallet_group_issuance (sequence INTEGER PRIMARY KEY AUTOINCREMENT,operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),group_sequence INTEGER NOT NULL REFERENCES wallet_groups(sequence),address_sequence INTEGER NOT NULL UNIQUE REFERENCES wallet_group_members(address_sequence))',
    'CREATE INDEX group_issuance_group_sequence ON wallet_group_issuance(group_sequence,sequence)',
    "CREATE TRIGGER group_issuance_member BEFORE INSERT ON wallet_group_issuance WHEN NOT EXISTS(SELECT 1 FROM wallet_group_members WHERE address_sequence=NEW.address_sequence AND group_sequence=NEW.group_sequence) BEGIN SELECT RAISE(ABORT,'issuance group mismatch'); END",
    "CREATE TRIGGER group_issuance_keep BEFORE DELETE ON wallet_group_issuance BEGIN SELECT RAISE(ABORT,'permanent group distribution'); END",
    "CREATE TRIGGER group_issuance_identity BEFORE UPDATE ON wallet_group_issuance BEGIN SELECT RAISE(ABORT,'immutable group distribution'); END",
    "CREATE TABLE wallet_group_actions (sequence INTEGER PRIMARY KEY AUTOINCREMENT,operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),group_sequence INTEGER NOT NULL REFERENCES wallet_groups(sequence),kind TEXT NOT NULL CHECK(kind IN ('LABEL','RETIRE')),label TEXT CHECK(label IS NULL OR length(label)<=256))",
    'CREATE INDEX group_action_group_sequence ON wallet_group_actions(group_sequence,sequence)',
    "CREATE TRIGGER group_action_keep BEFORE DELETE ON wallet_group_actions BEGIN SELECT RAISE(ABORT,'permanent group actions'); END",
    "CREATE TRIGGER group_action_identity BEFORE UPDATE ON wallet_group_actions BEGIN SELECT RAISE(ABORT,'immutable group action'); END",
)

GROUP_PROOF_SCHEMA = (
    "CREATE TABLE wallet_group_proofs (sequence INTEGER PRIMARY KEY AUTOINCREMENT,operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),fingerprint TEXT NOT NULL CHECK(length(fingerprint)=64),records BLOB NOT NULL CHECK(typeof(records)='blob' AND length(records) BETWEEN 2098 AND 8179815),certificate BLOB CHECK(certificate IS NULL OR (typeof(certificate)='blob' AND length(certificate)=5265)),trusted_commitment BLOB CHECK(trusted_commitment IS NULL OR (typeof(trusted_commitment)='blob' AND length(trusted_commitment)=32)),authentication TEXT NOT NULL CHECK(authentication IN ('PRIVATE_DERIVATION','MONITORING_CERTIFICATE')),CHECK((authentication='PRIVATE_DERIVATION' AND certificate IS NULL AND trusted_commitment IS NULL) OR (authentication='MONITORING_CERTIFICATE' AND certificate IS NOT NULL AND trusted_commitment IS NOT NULL)))",
    "CREATE TRIGGER group_proof_keep BEFORE DELETE ON wallet_group_proofs BEGIN SELECT RAISE(ABORT,'permanent group authentication evidence'); END",
    "CREATE TRIGGER group_proof_identity BEFORE UPDATE ON wallet_group_proofs BEGIN SELECT RAISE(ABORT,'immutable group authentication evidence'); END",
    'CREATE TABLE wallet_group_proof_links (group_sequence INTEGER NOT NULL REFERENCES wallet_groups(sequence),proof_sequence INTEGER NOT NULL REFERENCES wallet_group_proofs(sequence),PRIMARY KEY(group_sequence,proof_sequence))',
    'CREATE INDEX group_proof_link_source ON wallet_group_proof_links(proof_sequence,group_sequence)',
    "CREATE TRIGGER group_proof_link_keep BEFORE DELETE ON wallet_group_proof_links BEGIN SELECT RAISE(ABORT,'permanent group provenance'); END",
    "CREATE TRIGGER group_proof_link_identity BEFORE UPDATE ON wallet_group_proof_links BEGIN SELECT RAISE(ABORT,'immutable group provenance'); END",
)


def migrate_addresses(db, previous_schema):
    """Standard SQLite transactional rebuild; called only by the unopened constructor.

    Foreign keys are disabled on this connection BEFORE BEGIN, with legacy rename
    semantics, then fully checked before COMMIT and reenabled before exposure.
    Other connections keep enforcement; BEGIN IMMEDIATE excludes other writers.
    SQLite copies rows without allocating the historical table in Python memory.
    """
    highwater = db.execute("SELECT seq FROM sqlite_sequence WHERE name='wallet_addresses'").fetchone()
    maximum = db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0]
    if (maximum and highwater is None) or (highwater is not None and (type(highwater[0]) is not int or highwater[0] < maximum)):
        raise WalletError(6008)
    db.execute('DROP TRIGGER address_no_update'); db.execute('DROP TRIGGER address_no_delete')
    db.execute('ALTER TABLE wallet_addresses RENAME TO __sdk7_previous_addresses')
    db.execute(ADDRESS_TABLE)
    db.execute('INSERT INTO wallet_addresses SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM __sdk7_previous_addresses ORDER BY sequence')
    db.execute('DROP TABLE __sdk7_previous_addresses')
    for statement in previous_schema:
        if statement.startswith('CREATE TRIGGER address_no_'):
            db.execute(statement)
    if highwater is not None:
        changed = db.execute("UPDATE sqlite_sequence SET seq=? WHERE name='wallet_addresses'", highwater).rowcount
        if not changed:
            db.execute("INSERT INTO sqlite_sequence(name,seq) VALUES('wallet_addresses',?)", highwater)
