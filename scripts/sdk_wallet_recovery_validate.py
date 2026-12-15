#!/usr/bin/env python3
"""Wallet recovery architectural and reference checks."""

import json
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

c = load("specifications/WALLET_RECOVERY_CONSTANTS.json")
v = load("test-vectors/wallet-recovery-v1.json")

ref = (
    ROOT / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()

check("constants reference", c["core_reference"] == ref)
check("vectors reference", v["core_reference"] == ref)

def core_marker(marker):
    result = subprocess.run(
        [
            "git", "-C", str(CORE), "grep", "-q", "-F",
            marker, ref, "--", "src"
        ],
        capture_output=True
    )
    return result.returncode == 0

import re

portable_header = subprocess.check_output(
    [
        "git", "-C", str(CORE), "show",
        f"{ref}:src/wallet/pqportable.h"
    ],
    text=True
)

for symbol, format_name in [
    ("SEED_MAGIC", "seed"),
    ("PRIVATE_KEY_MAGIC", "private_key"),
    ("GROUP_MAGIC", "group")
]:
    match = re.search(
        rf"\b{symbol}\s*\{{([^}}]+)\}}",
        portable_header,
        re.S
    )

    actual = (
        "".join(re.findall(r"'([A-Z])'", match.group(1)))
        if match else None
    )

    expected = c["portable_formats"][format_name]["magic"]

    check(
        "Core portable magic " + symbol,
        actual == expected
    )

for marker in [
    "Mercatura/PQPortable/Seed/v1",
    "Mercatura/PQPortable/PrivateKey/v1",
    "Mercatura/PQGroupMonitoring/v1",
    "Mercatura/PQGroupCWalletRecords/v1"
]:
    check("Core source marker " + marker, core_marker(marker))

check("storage engine", c["storage_engine"] == "SQLite")

for key, expected in {
    "kdf": "Argon2id",
    "aead": "XChaCha20-Poly1305",
    "salt_bytes": 32,
    "key_bytes": 32,
    "nonce_bytes": 24,
    "tag_bytes": 16,
    "parameters_qualified": False
}.items():
    check("encryption " + key, c["encryption"][key] == expected)

formats = c["portable_formats"]

for name in ["seed", "private_key"]:
    fmt = formats[name]

    check(
        name + " total size",
        fmt["payload_bytes"] + fmt["authentication_bytes"]
        == fmt["total_bytes"]
    )

    check(
        name + " authentication offset",
        fmt["offsets"]["authentication"] == fmt["payload_bytes"]
    )

    check(
        name + " private material",
        fmt["contains_private_material"] is True
    )

    check(name + " magic length", len(fmt["magic"]) == 8)

for case in v["portable_sizes"]:
    actual = (
        case["size"]
        == formats[case["format"]]["total_bytes"]
    )
    check("portable size boundary", actual == case["valid"])

def compact_length(n):
    if n < 253:
        return 1
    if n <= 65535:
        return 3
    if n <= 4294967295:
        return 5
    return 9

for case in v["group_record_sizes"]:
    n = case["count"]
    actual = 100 + compact_length(n) + 1997*n
    check("group serialized size", actual == case["bytes"])

for case in v["group_record_bounds"]:
    n = case["count"]
    check("group record bound", (1 <= n <= 4096) == case["valid"])

for case in v["derivation_indexes"]:
    actual = 0 <= case["index"] <= 4294967295
    check("derivation index", actual == case["valid"])

check(
    "exhaustion sentinel",
    c["standard_pq"]["exhaustion_sentinel"]
    == c["standard_pq"]["maximum_index"] + 1
)

def freshness(backup, current):
    if backup is None or backup > current:
        return "UNKNOWN"
    return "CURRENT" if backup == current else "STALE"

for case in v["freshness"]:
    check(
        "backup freshness",
        freshness(case["backup"], case["current"])
        == case["expected"]
    )

def import_action(existing, incoming):
    if existing is None:
        return "INSERT"
    if existing == incoming:
        return "IDENTICAL"
    return "CONFLICT"

for case in v["imports"]:
    check(
        "import conflict handling",
        import_action(case["existing"], case["incoming"])
        == case["expected"]
    )

for case in v["watch_only"]:
    valid = not (
        case["mode"] == "WATCH_ONLY" and case["private"]
    )
    check("watch-only exclusion", valid == case["valid"])

for case in v["issuance"]:
    release = case["persisted"] and case["reconciled"]
    check("issuance release", release == case["release"])

requirements = v["readiness_requirements"]

def ready(state):
    return all(state.get(key) is True for key in requirements)

baseline = dict.fromkeys(requirements, True)

check("complete readiness", ready(baseline))

for key in requirements:
    for value in [False, None]:
        state = dict(baseline)
        state[key] = value
        check("readiness fail closed " + key, not ready(state))

    state = dict(baseline)
    del state[key]
    check("missing readiness " + key, not ready(state))

for name in [
    "wallet-storage.schema.json",
    "wallet-recovery.schema.json"
]:
    schema = load("schemas/" + name)

    check(name + " object", schema["type"] == "object")
    check(name + " strict", schema["additionalProperties"] is False)
    check(
        name + " required fields",
        set(schema["required"]) <= set(schema["properties"])
    )

# Actual SQLite reference transaction tests.
# These do not qualify production wallet durability.

with tempfile.TemporaryDirectory() as directory:
    path = Path(directory) / "reference.sqlite"

    db = sqlite3.connect(path)

    db.execute("""
        CREATE TABLE issuance (
            account INTEGER NOT NULL,
            branch INTEGER NOT NULL,
            position INTEGER NOT NULL,
            PRIMARY KEY(account, branch, position)
        )
    """)

    db.commit()

    db.execute("INSERT INTO issuance VALUES (0, 0, 0)")
    db.commit()

    check(
        "SQLite committed issuance",
        db.execute("SELECT COUNT(*) FROM issuance").fetchone()[0] == 1
    )

    db.execute("INSERT INTO issuance VALUES (0, 0, 1)")
    db.rollback()

    check(
        "SQLite rolled back issuance",
        db.execute("SELECT COUNT(*) FROM issuance").fetchone()[0] == 1
    )

    duplicate_rejected = False

    try:
        db.execute("INSERT INTO issuance VALUES (0, 0, 0)")
        db.commit()
    except sqlite3.IntegrityError:
        duplicate_rejected = True
        db.rollback()

    check("SQLite duplicate rejected", duplicate_rejected)

    db.close()

    db = sqlite3.connect(path)

    check(
        "SQLite committed state reopened",
        db.execute("SELECT COUNT(*) FROM issuance").fetchone()[0] == 1
    )

    check(
        "SQLite integrity check",
        db.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    )

    db.close()

check(
    "no silent overwrite",
    c["filesystem"]["overwrite_allowed"] is False
)

check(
    "no symbolic links",
    c["filesystem"]["symlinks_allowed"] is False
)

check(
    "private file permissions",
    c["filesystem"]["posix_file_mode"] == "0600"
)

check(
    "private directory permissions",
    c["filesystem"]["posix_directory_mode"] == "0700"
)

print("Wallet recovery reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
