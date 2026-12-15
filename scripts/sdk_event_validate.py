#!/usr/bin/env python3
"""Event architecture and reference validation."""

import json
import re
import sqlite3
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CORE = Path.home() / "projects/mercatura"

passed = 0
failed = 0

def check(name, condition):
    global passed, failed

    if condition:
        passed += 1
    else:
        failed += 1
        print("FAIL:", name)

def load(path):
    return json.loads((ROOT / path).read_text())

c = load("specifications/EVENT_INTERFACE_DEFAULTS.json")
v = load("test-vectors/events-v1.json")

ref = (
    ROOT / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()

check("constants reference", c["core_reference"] == ref)
check("vectors reference", v["core_reference"] == ref)

def source(path):
    return subprocess.check_output(
        [
            "git", "-C", str(CORE), "show",
            f"{ref}:{path}"
        ],
        text=True
    )

zmq = source("src/zmq/zmqpublishnotifier.cpp")
zmq_header = source("src/zmq/zmqpublishnotifier.h")
wallet = source("src/wallet/rpc/transactions.cpp")
blockchain = source("src/rpc/blockchain.cpp")
mempool = source("src/rpc/mempool.cpp")
zmq_rpc = source("src/zmq/zmqrpc.cpp")

for topic in c["zmq"]["topics"]:
    check("Core topic " + topic, f'"{topic}"' in zmq)

for marker in [
    "WriteLE32(msgseq, nSequence)",
    "nSequence++",
    "WriteLE64(data + sizeof(hash) + sizeof(label)",
    "data[sizeof(hash) - 1 - i] = hash.begin()[i]",
    "NotifyBlockConnect",
    "NotifyBlockDisconnect",
    "NotifyTransactionAcceptance",
    "NotifyTransactionRemoval",
    "TX_WITH_WITNESS(transaction)"
]:
    check("Core ZMQ marker " + marker, marker in zmq)

check(
    "Core uint32 message counter",
    bool(re.search(r"uint32_t\s+nSequence\b", zmq_header))
)

for label in ["C", "D", "A", "R"]:
    check(
        "Core sequence label " + label,
        bool(re.search(
            rf"SendSequenceMsg\([^;\n]*'{label}'",
            zmq
        ))
    )

for name in [
    "getblockchaininfo",
    "getbestblockhash",
    "getblockhash",
    "getblockheader",
    "getblock",
    "getchaintips",
    "waitfornewblock",
    "waitforblock",
    "waitforblockheight"
]:
    check(
        "Core blockchain RPC " + name,
        bool(re.search(
            rf"RPCHelpMan\s+{name}\s*\(",
            blockchain
        ))
    )

for name in ["getrawmempool", "getmempoolentry"]:
    check(
        "Core mempool RPC " + name,
        bool(re.search(
            rf"RPCHelpMan\s+{name}\s*\(",
            mempool
        ))
    )

check(
    "Core optional ZMQ RPC",
    "RPCHelpMan getzmqnotifications()" in zmq_rpc
)

for marker in [
    "listsinceblock",
    "listtransactions",
    "gettransaction",
    "rescanblockchain",
    '"removed"',
    '"include_removed"',
    '"lastblock"',
    '"target_confirmations"'
]:
    check("Core wallet marker " + marker, marker in wallet)

for key, expected in {
    "rpc_polling_required": True,
    "zmq_optional": True,
    "active_poll_seconds": 5,
    "degraded_retry_seconds": 15,
    "maximum_retry_seconds": 60,
    "maximum_reconciliation_per_stream": 1,
    "automatic_historical_recovery": True,
    "automatic_financial_mutations": False,
    "default_required_confirmations": 6,
    "coinbase_maturity_blocks": 100,
    "zero_confirmation_settlement_default": False,
    "recent_block_history": 2048,
    "pending_queue_limit": 4096,
    "default_retrieval_batch": 100,
    "maximum_retrieval_batch": 1000,
    "maximum_payload_bytes": 262144,
    "acknowledged_retention_days": 30,
    "unacknowledged_financial_expiry_allowed": False,
    "exactly_once_guaranteed": False,
    "local_sequence_wrap_allowed": False,
    "default_storage": "SQLITE"
}.items():
    check("default " + key, c[key] == expected)

def confirmations(tip, block, active):
    if not active or not 0 <= block <= tip:
        return None

    return tip - block + 1

for case in v["confirmations"]:
    actual = confirmations(
        case["tip"], case["block"], case["active"]
    )

    check("confirmation arithmetic", actual == case["expected"])

def threshold_event(before, after, threshold):
    if before < threshold <= after:
        return "REACHED"

    if after < threshold <= before:
        return "LOST"

    return None

for case in v["thresholds"]:
    actual = threshold_event(
        case["before"],
        case["after"],
        case["threshold"]
    )

    check("threshold transition", actual == case["event"])

for case in v["maturity"]:
    threshold = case["threshold"]

    if case["coinbase"]:
        threshold = max(
            threshold, c["coinbase_maturity_blocks"]
        )

    actual = case["confirmations"] >= threshold

    check("maturity eligibility", actual == case["eligible"])

# Reference model for contiguous synthetic chain histories.
# Not a production block ancestry implementation.

def reorganization(old, new):
    common = set(old) & set(new)

    if not common:
        return None, None, None

    ancestor = next(
        block for block in reversed(old)
        if block in common
    )

    disconnect = list(
        reversed(old[old.index(ancestor) + 1:])
    )

    connect = new[new.index(ancestor) + 1:]

    return ancestor, disconnect, connect

for case in v["reorganizations"]:
    ancestor, disconnect, connect = reorganization(
        case["old"], case["new"]
    )

    check("common ancestor", ancestor == case["ancestor"])

    check(
        "disconnect order",
        disconnect == case["disconnect"]
    )

    check(
        "connect order",
        connect == case["connect"]
    )

def parse_sequence(body):
    if len(body) not in (33, 41):
        return None

    label = chr(body[32])

    if label not in ("C", "D", "A", "R"):
        return None

    if label in ("C", "D"):
        if len(body) != 33:
            return None

        sequence = None
    else:
        if len(body) != 41:
            return None

        sequence = str(
            int.from_bytes(body[33:], "little")
        )

    return {
        "label": label,
        "hash_hex": body[:32].hex(),
        "mempool_sequence": sequence
    }

for case in v["zmq_sequences"]:
    result = parse_sequence(
        bytes.fromhex(case["body_hex"])
    )

    expected = {
        key: case[key]
        for key in [
            "label",
            "hash_hex",
            "mempool_sequence"
        ]
    }

    check("ZMQ sequence decoding", result == expected)

for body in v["invalid_zmq_sequences"]:
    check(
        "invalid ZMQ sequence rejected",
        parse_sequence(bytes.fromhex(body)) is None
    )

def parse_frames(frames):
    if len(frames) != 3:
        return None

    topic, body, counter = frames

    if topic != b"sequence" or len(counter) != 4:
        return None

    decoded = parse_sequence(body)

    if decoded is None:
        return None

    return decoded, int.from_bytes(counter, "little")

body = bytes.fromhex(
    v["zmq_sequences"][0]["body_hex"]
)

check(
    "valid ZMQ frame structure",
    parse_frames([
        b"sequence", body, b"\x01\x00\x00\x00"
    ])[1] == 1
)

check(
    "ZMQ counter little endian",
    parse_frames([
        b"sequence", body, b"\x04\x03\x02\x01"
    ])[1] == 16909060
)

for frames in [
    [],
    [b"sequence", body],
    [b"sequence", body, b"\x00" * 3],
    [b"sequence", body, b"\x00" * 5],
    [b"unknown", body, b"\x00" * 4],
    [b"sequence", b"", b"\x00" * 4],
    [b"sequence", body, b"\x00" * 4, b"extra"]
]:
    check("invalid frame rejected", parse_frames(frames) is None)

def counter_status(previous, current):
    if current == previous:
        return "REPEATED_COUNTER"

    if current == (previous + 1) % (2 ** 32):
        return "CONTIGUOUS"

    return "DISCONTINUITY"

for case in v["message_counters"]:
    actual = counter_status(
        case["previous"], case["current"]
    )

    check("message counter continuity", actual == case["status"])

def valid_sequence(text):
    return (
        isinstance(text, str)
        and bool(re.fullmatch(
            r"0|[1-9][0-9]{0,19}", text
        ))
        and int(text) <= 2 ** 64 - 1
    )

for case in v["uint64_sequences"]:
    check(
        "uint64 decimal representation",
        valid_sequence(case["text"]) == case["valid"]
    )

for case in v["acknowledgements"]:
    actual = (
        case["previous"]
        <= case["requested"]
        <= case["delivered"]
        and case["contiguous"]
    )

    check("acknowledgement policy", actual == case["valid"])

for case in v["retention"]:
    actual = (
        case["acknowledged"]
        and case["age_days"]
        >= c["acknowledged_retention_days"]
    )

    check("retention policy", actual == case["removable"])

for case in v["payload_sizes"]:
    actual = case["bytes"] <= c["maximum_payload_bytes"]

    check("payload boundary", actual == case["valid"])

for case in v["queue_sizes"]:
    action = (
        "ENQUEUE"
        if case["pending"] < c["pending_queue_limit"]
        else "BACKPRESSURE"
    )

    check("queue policy", action == case["action"])

# Actual SQLite transaction, uniqueness and reopen tests.
# Synthetic journal only; not production durability qualification.

with tempfile.TemporaryDirectory() as directory:
    path = Path(directory) / "events.sqlite"

    db = sqlite3.connect(path)

    db.executescript("""
    CREATE TABLE events (
        event_id TEXT PRIMARY KEY,
        genesis TEXT NOT NULL,
        stream TEXT NOT NULL,
        sequence TEXT NOT NULL,
        payload TEXT NOT NULL,
        UNIQUE (genesis, stream, sequence)
    );

    CREATE TABLE checkpoints (
        genesis TEXT NOT NULL,
        stream TEXT NOT NULL,
        height INTEGER NOT NULL,
        block_hash TEXT NOT NULL,
        PRIMARY KEY (genesis, stream)
    );

    CREATE TABLE subscriptions (
        genesis TEXT NOT NULL,
        stream TEXT NOT NULL,
        subscriber TEXT NOT NULL,
        acknowledged TEXT NOT NULL,
        PRIMARY KEY (genesis, stream, subscriber)
    );
    """)

    def rejects(sql, values):
        try:
            db.execute(sql, values)
        except sqlite3.IntegrityError:
            return True
        return False

    event = (
        "event-1", "genesis-a",
        "stream-1", "1", "{}"
    )

    db.execute(
        "INSERT INTO events VALUES (?, ?, ?, ?, ?)",
        event
    )

    db.execute(
        "INSERT INTO checkpoints VALUES (?, ?, ?, ?)",
        ("genesis-a", "stream-1", 100, "block-a")
    )

    db.commit()

    check(
        "duplicate event identity rejected",
        rejects(
            "INSERT INTO events VALUES (?, ?, ?, ?, ?)",
            event
        )
    )

    check(
        "duplicate stream sequence rejected",
        rejects(
            "INSERT INTO events VALUES (?, ?, ?, ?, ?)",
            ("event-2", "genesis-a", "stream-1", "1", "{}")
        )
    )

    db.execute(
        "INSERT INTO events VALUES (?, ?, ?, ?, ?)",
        ("event-3", "genesis-b", "stream-1", "1", "{}")
    )

    db.commit()

    check(
        "network-scoped sequence identity",
        db.execute(
            "SELECT COUNT(*) FROM events"
        ).fetchone()[0] == 2
    )

    db.execute(
        "INSERT INTO subscriptions VALUES (?, ?, ?, ?)",
        ("genesis-a", "stream-1", "subscriber-a", "1")
    )

    db.commit()

    db.execute(
        "INSERT INTO events VALUES (?, ?, ?, ?, ?)",
        ("event-4", "genesis-a", "stream-1", "2", "{}")
    )

    db.execute(
        "UPDATE checkpoints SET height=101, block_hash=? "
        "WHERE genesis=? AND stream=?",
        ("block-b", "genesis-a", "stream-1")
    )

    db.rollback()

    check(
        "event transaction rollback",
        db.execute(
            "SELECT COUNT(*) FROM events "
            "WHERE event_id='event-4'"
        ).fetchone()[0] == 0
    )

    check(
        "checkpoint transaction rollback",
        db.execute(
            "SELECT height, block_hash FROM checkpoints"
        ).fetchone() == (100, "block-a")
    )

    db.close()
    db = sqlite3.connect(path)

    check(
        "durable event reopen",
        db.execute(
            "SELECT event_id FROM events "
            "WHERE genesis='genesis-a'"
        ).fetchone()[0] == "event-1"
    )

    check(
        "durable acknowledgement reopen",
        db.execute(
            "SELECT acknowledged FROM subscriptions"
        ).fetchone()[0] == "1"
    )

    check(
        "durable checkpoint reopen",
        db.execute(
            "SELECT height, block_hash FROM checkpoints"
        ).fetchone() == (100, "block-a")
    )

    check(
        "SQLite integrity",
        db.execute(
            "PRAGMA integrity_check"
        ).fetchone()[0] == "ok"
    )

    db.close()

events = [
    event
    for group in c["event_categories"].values()
    for event in group
]

check("unique event types", len(events) == len(set(events)))
check("event category count", len(c["event_categories"]) == 6)
check("event type count", len(events) == 44)

for name in [
    "event-envelope.schema.json",
    "event-checkpoint.schema.json"
]:
    schema = load("schemas/" + name)

    check(name + " object", schema["type"] == "object")

    check(
        name + " strict",
        schema["additionalProperties"] is False
    )

    check(
        name + " required fields",
        set(schema["required"]) <= set(schema["properties"])
    )

envelope = load("schemas/event-envelope.schema.json")

check(
    "schema event registry parity",
    envelope["properties"]["event_type"]["enum"] == events
)

check(
    "schema source registry parity",
    envelope["properties"]["source_type"]["enum"]
    == c["event_sources"]
)

check(
    "sequence string representation",
    envelope["properties"]["sequence"]["type"] == "string"
)

checkpoint = load("schemas/event-checkpoint.schema.json")

check(
    "checkpoint requires block identity",
    {"block_height", "block_hash"}
    <= set(checkpoint["required"])
)

check(
    "checkpoint requires network identity",
    "genesis_hash" in checkpoint["required"]
)

check(
    "checkpoint recovery state parity",
    checkpoint["properties"]["recovery_state"]["enum"]
    == c["recovery_states"]
)

readiness_fields = [
    "network_verified",
    "compatibility_qualified",
    "blockchain_synchronized",
    "wallet_synchronized",
    "accounting_complete",
    "chain_reconciled",
    "wallet_recovery_reconciled",
    "journal_available"
]

def ready(state):
    return all(
        state.get(field) is True
        for field in readiness_fields
    )

complete = {
    field: True for field in readiness_fields
}

check("complete readiness", ready(complete))

for field in readiness_fields:
    for value in [False, None]:
        state = dict(complete)
        state[field] = value

        check("readiness fails closed " + field, not ready(state))

    state = dict(complete)
    del state[field]

    check("missing readiness " + field, not ready(state))

print("Event reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
