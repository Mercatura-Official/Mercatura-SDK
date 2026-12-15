#!/usr/bin/env python3
"""SDK specification baseline reference validation."""

import hashlib
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

passed = 0
failed = 0

def check(name, condition):
    global passed, failed

    if condition:
        passed += 1
    else:
        failed += 1
        print("FAIL:", name)

def read(path):
    return (ROOT / path).read_text(encoding="utf-8")

def load(path):
    return json.loads(read(path))

def valid_reference(value, reference):
    if isinstance(value, str):
        return value == reference

    if isinstance(value, dict):
        return (
            value.get("commit") == reference
            and value.get("version") == "1.0.4"
        )

    return False

ref = read(
    "specifications/CORE_REFERENCE_COMMIT"
).strip()

index = load(
    "specifications/SDK_SPECIFICATION_INDEX.json"
)

trace = load(
    "specifications/SDK_REQUIREMENTS_TRACEABILITY.json"
)

deferred = load(
    "specifications/SDK_DEFERRED_REQUIREMENTS.json"
)

vectors = load(
    "test-vectors/specification-baseline-v1.json"
)

check("reference format", bool(
    re.fullmatch("[0-9a-f]{40}", ref)
))

for name, data in [
    ("index", index),
    ("traceability", trace),
    ("deferred", deferred),
    ("vectors", vectors)
]:
    check(name + " schema version",
          data["schema_version"] == 1)

    check(name + " Core reference",
          data["core_reference"] == ref)

check("Core version", index["core_version"] == "1.0.4")
check("SDK version", index["sdk_version"] == "1.0.0-dev")
check("release target", index["target_release"] == "1.0.0")

check(
    "SDK version file",
    read("VERSION").strip() == index["sdk_version"]
)

check(
    "preconsolidation commit",
    index["sdk_preconsolidation_commit"].startswith("a0981b7")
)

check(
    "authority hierarchy",
    index["authority_hierarchy"] == [
        "EXPLICIT_APPROVED_DECISIONS",
        "PINNED_CORE_CONSENSUS_AND_COMPATIBILITY",
        "FORMAL_SDK_SPECIFICATIONS",
        "MACHINE_READABLE_CONSTANTS_AND_POLICIES",
        "SCHEMAS_AND_REFERENCE_VECTORS",
        "IMPLEMENTATION_AND_EXAMPLES"
    ]
)

check(
    "contradiction investigation",
    index["contradictions_require_investigation"] is True
)

check(
    "stricter SDK safety",
    index["stricter_approved_sdk_safety_policies_allowed"]
    is True
)

inventory = index["preconsolidation_inventory"]
all_paths = []

for group, count in (
    vectors["expected_preconsolidation_counts"].items()
):
    paths = inventory[group]

    check(group + " count", len(paths) == count)
    check(group + " unique", len(set(paths)) == count)
    check(group + " sorted", paths == sorted(paths))

    for path in paths:
        check("artifact exists " + path,
              (ROOT / path).is_file())

    all_paths.extend(paths)

check(
    "inventory uniqueness",
    len(all_paths) == len(set(all_paths))
)

check(
    "inventory count parity",
    index["preconsolidation_counts"]
    == vectors["expected_preconsolidation_counts"]
)

phases = index["specification_phases"]

check(
    "phase count",
    len(phases) == vectors["expected_specification_phases"]
)

check(
    "phase ordering",
    [p["phase"] for p in phases]
    == [f"SDK2.{i}" for i in range(1, 18)]
)

valid_targets = {
    f"SDK{i}" for i in range(3, 13)
}

mapped_validators = []
mapped_vectors = []

for phase in phases:
    name = phase["phase"]

    check(
        name + " approved status",
        phase["status"] == "APPROVED_SPECIFICATION"
    )

    check(
        name + " specification inventoried",
        phase["specification"] in inventory["specifications"]
    )

    targets = phase["implementation_phases"]

    check(
        name + " implementation targets",
        bool(targets) and set(targets) <= valid_targets
    )

    if phase["validator"]:
        mapped_validators.append(phase["validator"])

        check(
            name + " validator inventoried",
            phase["validator"] in inventory["validators"]
        )

    if phase["reference_vector"]:
        mapped_vectors.append(phase["reference_vector"])

        check(
            name + " vector inventoried",
            phase["reference_vector"]
            in inventory["reference_vectors"]
        )

check(
    "validator mapping coverage",
    sorted(mapped_validators) == inventory["validators"]
)

check(
    "reference vector mapping coverage",
    sorted(mapped_vectors) == inventory["reference_vectors"]
)

baseline = index["validator_baseline"]

check(
    "validator baseline count",
    len(baseline) == vectors["expected_validator_count"]
)

check(
    "validator baseline coverage",
    set(baseline) == set(inventory["validators"])
)

check(
    "baseline check total",
    sum(baseline.values()) == vectors["expected_passed_checks"]
)

check(
    "baseline failure count",
    index["baseline_checks_failed"]
    == vectors["expected_failed_checks"]
)

check(
    "baseline passed count",
    index["baseline_checks_passed"]
    == vectors["expected_passed_checks"]
)

for i, case in enumerate(vectors["reference_cases"]):
    check(
        f"reference representation case {i}",
        valid_reference(case["value"], ref)
        == case["expected"]
    )

reference_count = 0
json_count = 0

for path in all_paths:
    if not path.endswith(".json"):
        continue

    data = load(path)
    json_count += 1

    if not isinstance(data, dict):
        continue

    if "core_reference" not in data:
        continue

    reference_count += 1

    check(
        "Core reference " + path,
        valid_reference(data["core_reference"], ref)
    )

check(
    "explicit reference count",
    reference_count == vectors["expected_core_references"]
)

check(
    "JSON artifact count",
    json_count == index["json_artifacts_valid"]
)

records = trace["requirements"]

check(
    "traceability record count",
    len(records) == vectors["expected_traceability_records"]
)

check(
    "traceability ID uniqueness",
    len({r["id"] for r in records}) == len(records)
)

phase_sources = {
    p["phase"]: p["specification"] for p in phases
}

covered_phases = set()
covered_targets = set()

for record in records:
    rid = record["id"]
    origin = record["origin_phase"]
    targets = record["implementation_phases"]

    covered_phases.add(origin)
    covered_targets.update(targets)

    check(
        rid + " origin",
        phase_sources.get(origin) == record["source"]
    )

    check(
        rid + " targets",
        bool(targets) and set(targets) <= valid_targets
    )

    check(
        rid + " completion criteria",
        bool(record["completion_criteria"].strip())
    )

    check(
        rid + " implementation status",
        record["implementation_status"] == "NOT_IMPLEMENTED"
    )

check(
    "all specification phases traced",
    covered_phases == set(phase_sources)
)

check(
    "all implementation phases traced",
    covered_targets == valid_targets
)

items = deferred["requirements"]

check(
    "deferred record count",
    len(items) == vectors["expected_deferred_records"]
)

check(
    "deferred ID uniqueness",
    len({r["id"] for r in items}) == len(items)
)

check(
    "register qualification boundary",
    deferred["exhaustive"] is False
)

for record in items:
    rid = record["id"]
    target = record["responsible_phase"]
    origin = record["origin_phase"]

    check(
        rid + " origin",
        phase_sources.get(origin) == record["source"]
    )

    check(
        rid + " target",
        target in valid_targets | {"FUTURE"}
    )

    check(
        rid + " dependencies",
        bool(record["dependencies"])
        and set(record["dependencies"])
        <= valid_targets | {"SDK2"}
    )

    check(
        rid + " approval field",
        type(record["explicit_approval_required"]) is bool
    )

    check(
        rid + " completion criteria",
        bool(record["completion_criteria"].strip())
    )

    if target == "FUTURE":
        check(
            rid + " future status",
            record["status"] == "DEFERRED_OUT_OF_SCOPE"
        )

        check(
            rid + " future nonblocking",
            record["blocks_responsible_phase_completion"]
            is False
        )
    else:
        check(rid + " open status", record["status"] == "OPEN")

        check(
            rid + " completion gate",
            record["blocks_responsible_phase_completion"]
            is True
        )

weights = vectors["roadmap_weights"]

check(
    "roadmap phase coverage",
    set(weights) == {f"SDK{i}" for i in range(1, 13)}
)

check(
    "roadmap weight total",
    sum(weights.values()) == vectors["expected_roadmap_weight"]
)

check(
    "roadmap positive integer weights",
    all(type(w) is int and w > 0 for w in weights.values())
)

roadmap = read(
    "specifications/SDK_IMPLEMENTATION_ROADMAP.md"
)

for phase, weight in weights.items():
    check(
        phase + " roadmap weight",
        bool(re.search(
            rf"^\| {phase} \| .* \| {weight}% \|$",
            roadmap,
            re.M
        ))
    )

check(
    "schema qualification not overstated",
    index["full_schema_qualification"] == "NOT_TESTED"
)

check(
    "production qualification not overstated",
    index["production_qualification"] == "NOT_TESTED"
)

report = read(
    "specifications/SDK2_COMPLETION_REPORT.md"
)

check(
    "completion approval boundary",
    "APPROVED_FOR_IMPLEMENTATION" in report
)

check(
    "report baseline",
    "Passed checks: 2764." in report
)

check(
    "report failure count",
    "Failed checks: 0." in report
)

new_paths = {
    "specifications/SDK2_COMPLETION_REPORT.md",
    "specifications/SDK_SPECIFICATION_INDEX.json",
    "specifications/SDK_IMPLEMENTATION_ROADMAP.md",
    "specifications/SDK_REQUIREMENTS_TRACEABILITY.json",
    "specifications/SDK_DEFERRED_REQUIREMENTS.json",
    "test-vectors/specification-baseline-v1.json",
    "scripts/sdk_specification_validate.py"
}

manifest_path = (
    "specifications/SDK_SPECIFICATION_BASELINE.sha256"
)

expected_manifest = (
    set(all_paths)
    | set(index["additional_baseline_files"])
    | new_paths
)

seen = set()

for line in read(manifest_path).splitlines():
    match = re.fullmatch(
        r"([0-9a-f]{64})  (.+)", line
    )

    check("manifest entry format", match is not None)

    if match is None:
        continue

    digest, path = match.groups()

    check("manifest unique " + path, path not in seen)
    seen.add(path)

    check(
        "manifest expected path " + path,
        path in expected_manifest
    )

    if path not in expected_manifest:
        continue

    actual = hashlib.sha256(
        (ROOT / path).read_bytes()
    ).hexdigest()

    check("manifest digest " + path, actual == digest)

check("manifest complete", seen == expected_manifest)

check(
    "manifest excludes itself",
    manifest_path not in seen
)

print("Specification consolidation reference validation")
print("Manifest artifacts:", len(seen))
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
