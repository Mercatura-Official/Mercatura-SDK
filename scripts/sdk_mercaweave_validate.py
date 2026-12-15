#!/usr/bin/env python3
"""MercaWeave specification and reference validation."""

import hashlib
import json
import subprocess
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

c = load("specifications/MERCAWEAVE_CONSTANTS.json")
v = load("test-vectors/mercaweave-v1.json")

ref = (
    ROOT / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()

def source(path):
    return subprocess.check_output(
        ["git", "-C", str(CORE), "show", f"{ref}:{path}"]
    )

check("constants reference", c["core_reference"] == ref)
check("vectors reference", v["core_reference"] == ref)

for path, expected in v["reference_sources"].items():
    check(
        "source fingerprint " + path,
        hashlib.sha256(source(path)).hexdigest() == expected
    )

def compact_size_length(n):
    if n < 253:
        return 1
    if n <= 65535:
        return 3
    if n <= 4294967295:
        return 5
    return 9

def witness_size(items):
    return compact_size_length(len(items)) + sum(
        compact_size_length(n) + n for n in items
    )

anchor = witness_size([3309, 1952, 32])
member = witness_size([32, 4])
standard = witness_size([3309, 1952])

check("anchor witness", anchor == 5301)
check("member witness", member == 39)
check("standard witness", standard == 5268)

check(
    "anchor constant",
    c["serialization"]["anchor_witness_bytes"] == anchor
)
check(
    "member constant",
    c["serialization"]["member_witness_bytes"] == member
)

for case in v["witness_sizes"]:
    n = case["inputs"]
    check(
        f"standard witness count {n}",
        case["standard_pq_bytes"] == n * standard
    )
    check(
        f"group witness count {n}",
        case["mercaweave_bytes"] == anchor + (n-1)*member
    )

for case in v["allocation"]:
    group, address = divmod(case["sequence"], 64)
    check("allocation group", group == case["group"])
    check("allocation address", address == case["address_index"])

for case in v["verification_cost"]:
    actual = (
        4 * case["standard_inputs"]
        + case["grouped_inputs"]
        + 4 * case["groups"]
    )
    check("verification cost", actual == case["expected"])

for name, cases in v["bounds"].items():
    for case in cases:
        actual = 1 <= case["value"] <= c["limits"][name]
        check("bound " + name, actual == case["valid"])

check("body size", 4+4+8+8+32+5*48 == 296)
check("final size", 1+32+48+48+4+1952 == 2085)
check("script size", 2+32 == c["script_bytes"])
check("script prefix", c["script_prefix"] == "5320")

for name, size in [
    ("1", 32), ("2", 4), ("3", 1952), ("4", 3309)
]:
    check(
        "PSBT subtype " + name,
        c["psbt"]["subtypes"][name]["bytes"] == size
    )

for filename in [
    "mercaweave-wallet.schema.json",
    "mercaweave-transaction.schema.json"
]:
    schema = load("schemas/" + filename)
    check("schema object " + filename, schema["type"] == "object")
    check(
        "schema strict properties " + filename,
        schema["additionalProperties"] is False
    )
    check(
        "schema required fields " + filename,
        set(schema["required"]) <= set(schema["properties"])
    )

result = subprocess.run(
    ["python3", "-"],
    input=source("src/test/mercaweave/reference.py"),
    capture_output=True,
    timeout=60
)

check("Core oracle exit status", result.returncode == 0)

if result.returncode == 0:
    oracle = json.loads(result.stdout)

    check("Core oracle failures", oracle["failures"] == [])

    for name, expected in v["reference_lengths"].items():
        check(
            "Core oracle length " + name,
            oracle["lengths"][name] == expected
        )

    for name, expected in v["reference_known_answers"].items():
        check(
            "Core oracle known answer " + name,
            oracle["actual"][name] == expected
        )
else:
    print("Core oracle execution failed")

print("MercaWeave reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
