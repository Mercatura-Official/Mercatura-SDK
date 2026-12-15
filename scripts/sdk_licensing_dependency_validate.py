#!/usr/bin/env python3
"""Licensing and dependency reference-policy validation.

Not a legal compliance audit or production dependency
qualification engine.
"""

import json
import re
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

c = load("specifications/DEPENDENCY_POLICY_DEFAULTS.json")
v = load("test-vectors/licensing-dependency-v1.json")

spec = read(
    "specifications/SDK_LICENSING_DEPENDENCY_SPECIFICATION.md"
)

ref = read("specifications/CORE_REFERENCE_COMMIT").strip()

license_text = read("LICENSE")
notices = read("THIRD_PARTY_NOTICES.md")

check("defaults version", c["schema_version"] == 1)
check("vectors version", v["schema_version"] == 1)
check("defaults reference", c["core_reference"] == ref)
check("vectors reference", v["core_reference"] == ref)
check("original license", c["original_license"] == "MIT")

copyright_notice = (
    "Copyright (c) 2026 The Mercatura Core developers"
)

check("approved copyright", c["copyright"] == copyright_notice)
check("license copyright", copyright_notice in license_text)
check("specification copyright", copyright_notice in spec)
check("notice copyright", copyright_notice in notices)

for marker in [
    "MIT License",
    "Permission is hereby granted",
    "without restriction",
    "sublicense, and/or sell",
    "The above copyright notice",
    "all copies or substantial portions",
    'THE SOFTWARE IS PROVIDED "AS IS"',
    "NONINFRINGEMENT",
    "AUTHORS OR COPYRIGHT HOLDERS"
]:
    check("MIT marker " + marker, marker in license_text)

for marker in [
    "The Bitcoin Core developers",
    "Bitcoin Developers",
    "mldsa-native",
    "Apache-2.0 OR ISC OR MIT",
    "libsodium",
    "initial SDK2.17 attribution inventory"
]:
    check("attribution marker " + marker, marker in notices)

for key, expected in {
    "preserve_upstream_notices": True,
    "rpc_only_requires_native": False,
    "automatic_dependency_updates": False,
    "runtime_source_downloads": False,
    "unknown_license_adoption_allowed": False,
    "mandatory_sdk_royalties": False,
    "automatic_package_publication": False,
    "github_mirror_authorized": False,
    "joint_release_audit_required": True,
    "sbom_required": True,
    "release_checksums_required": True,
    "authenticated_release_signing_required": True,
    "offline_native_build_target": True,
    "reproducibility_target": True
}.items():
    check("policy " + key, c["policy"][key] is expected)

check("SBOM format", c["sbom_format"] == "SPDX_JSON")
check("artifact checksum", c["artifact_checksum"] == "SHA-256")

check(
    "Python RPC-only dependency target",
    c["runtime_dependency_targets"]
    ["python_rpc_only_external"] == 0
)

check(
    "Go RPC-only dependency target",
    c["runtime_dependency_targets"]
    ["go_rpc_only_external"] == 0
)

check(
    "TypeScript minimal dependency target",
    c["runtime_dependency_targets"]
    ["typescript_minimize_external"] is True
)

expected_states = {
    "PROPOSED", "UNDER_REVIEW", "APPROVED",
    "QUALIFIED", "RESTRICTED", "REJECTED", "RETIRED"
}

expected_roles = {
    "RUNTIME", "NATIVE", "BUILD", "DEVELOPMENT",
    "TESTING", "DOCUMENTATION", "OPTIONAL", "VENDORED"
}

expected_requirements = {
    "adoption_approved",
    "license_reviewed",
    "license_compatible",
    "source_pinned",
    "provenance_verified",
    "attribution_complete",
    "security_acceptable",
    "implementation_qualified",
    "scope_qualified"
}

check(
    "dependency state registry",
    set(c["dependency_states"]) == expected_states
)

check(
    "dependency state uniqueness",
    len(c["dependency_states"]) == len(expected_states)
)

check(
    "dependency role registry",
    set(c["dependency_roles"]) == expected_roles
)

check(
    "dependency role uniqueness",
    len(c["dependency_roles"]) == len(expected_roles)
)

check(
    "production requirements registry",
    set(c["production_requirements"]) == expected_requirements
)

check(
    "production requirements uniqueness",
    len(c["production_requirements"])
    == len(expected_requirements)
)

def classify_license(value):
    if not isinstance(value, str):
        return "BLOCKED"

    return c["license_policy"].get(value, "BLOCKED")

for i, case in enumerate(v["license_classification"]):
    check(
        "license classification " + str(i),
        classify_license(case["license"]) == case["expected"]
    )

check(
    "unreviewed expression blocked",
    classify_license("MIT AND UNKNOWN") == "BLOCKED"
)

check(
    "unknown license blocked",
    classify_license("UNRECOGNIZED") == "BLOCKED"
)

def valid_hex(value, length):
    return (
        isinstance(value, str)
        and re.fullmatch(
            "[0-9a-f]{" + str(length) + "}",
            value
        ) is not None
    )

def source_pinned(commit, checksum):
    if commit is not None and not valid_hex(commit, 40):
        return False

    if checksum is not None and not valid_hex(checksum, 64):
        return False

    return (
        valid_hex(commit, 40)
        or valid_hex(checksum, 64)
    )

for i, case in enumerate(v["source_pinning"]):
    check(
        "source pin reference " + str(i),
        source_pinned(
            case["commit"], case["checksum"]
        ) == case["expected"]
    )

check(
    "valid commit and checksum",
    source_pinned("a" * 40, "b" * 64)
)

check(
    "invalid supplied checksum rejected",
    not source_pinned("a" * 40, "invalid")
)

check(
    "invalid supplied commit rejected",
    not source_pinned("main", "b" * 64)
)

check(
    "version label is not a commit",
    not source_pinned("v2.0.0", None)
)

def eligible(state, requirements, restrictions, within_scope):
    if state not in {"QUALIFIED", "RESTRICTED"}:
        return False

    if set(requirements) != expected_requirements:
        return False

    if not all(
        value is True for value in requirements.values()
    ):
        return False

    if within_scope is not True:
        return False

    if state == "RESTRICTED" and not restrictions:
        return False

    return True

all_true = {
    name: True for name in expected_requirements
}

for i, case in enumerate(v["release_eligibility"]):
    requirements = dict(all_true)

    for name in case["missing"]:
        requirements[name] = False

    check(
        "release eligibility " + str(i),
        eligible(
            case["state"],
            requirements,
            case["restrictions"],
            case["within_scope"]
        ) == case["expected"]
    )

for state in expected_states:
    check(
        "lifecycle release eligibility " + state,
        eligible(
            state, all_true, ["TEST_SCOPE"], True
        ) == (state in {"QUALIFIED", "RESTRICTED"})
    )

for state in ["QUALIFIED", "RESTRICTED"]:
    for name in sorted(expected_requirements):
        for invalid in [False, None, 0, 1, "true"]:
            modified = dict(all_true)
            modified[name] = invalid

            check(
                "fail closed " + state + " " + name,
                not eligible(
                    state, modified, ["TEST_SCOPE"], True
                )
            )

        missing = dict(all_true)
        del missing[name]

        check(
            "missing requirement " + state + " " + name,
            not eligible(
                state, missing, ["TEST_SCOPE"], True
            )
        )

check(
    "unknown state rejected",
    not eligible("UNKNOWN", all_true, [], True)
)

check(
    "unknown scope rejected",
    not eligible("QUALIFIED", all_true, [], None)
)

check(
    "extra unrecognized requirement rejected",
    not eligible(
        "QUALIFIED",
        dict(all_true, unexpected=True),
        [],
        True
    )
)

for i, case in enumerate(v["attribution"]):
    check(
        "attribution reference " + str(i),
        (
            set(case["required"])
            <= set(case["included"])
        ) == case["expected"]
    )

native = c["native_baseline"]

for key, expected in {
    "name": "mldsa-native",
    "version": "2.0.0",
    "commit": "834a90d5e846ffa1e1611bd24e160bb2e9b86d35",
    "observed_license_expression": "Apache-2.0 OR ISC OR MIT",
    "selected_license": "MIT",
    "state": "APPROVED",
    "parameter_set": "ML-DSA-65",
    "core_only": True,
    "vendoring_phase": "SDK5",
    "upstream_verification_complete": False,
    "file_license_review_complete": False
}.items():
    check("native baseline " + key, native[key] == expected)

check(
    "native source pin format",
    source_pinned(native["commit"], None)
)

check(
    "native pin in existing specification",
    native["commit"] in read(
        "specifications/SDK_NATIVE_CRYPTO_SPECIFICATION.md"
    )
)

check(
    "native pin in notices",
    native["commit"] in notices
)

candidate = c["wallet_encryption_candidate"]

check("candidate name", candidate["name"] == "libsodium")
check("candidate state", candidate["state"] == "PROPOSED")

check(
    "candidate observed version",
    candidate["observed_local_version"] == "1.0.18"
)

check(
    "candidate production pin absent",
    candidate["production_version"] is None
)

check(
    "candidate not production approved",
    candidate["production_approved"] is False
)

check(
    "candidate algorithms",
    set(candidate["algorithms"]) == {
        "Argon2id", "XChaCha20-Poly1305"
    }
)

recovery = read(
    "specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md"
)

for algorithm in candidate["algorithms"]:
    check(
        "wallet encryption architecture " + algorithm,
        algorithm in recovery
    )

record = load("schemas/dependency-record.schema.json")
qualification = load(
    "schemas/dependency-qualification.schema.json"
)

for name, schema in [
    ("record", record),
    ("qualification", qualification)
]:
    check(name + " object", schema["type"] == "object")

    check(
        name + " strict",
        schema["additionalProperties"] is False
    )

    check(
        name + " required field consistency",
        set(schema["required"]) <= set(schema["properties"])
    )

    check(
        name + " state registry parity",
        schema["properties"]["state"]["enum"]
        == c["dependency_states"]
    )

    check(
        name + " restricted scope required",
        schema["allOf"][1]["then"]["properties"]
        ["restrictions"]["minItems"] == 1
    )

check(
    "record roles parity",
    record["properties"]["roles"]["items"]["enum"]
    == c["dependency_roles"]
)

check(
    "qualification requirements parity",
    set(
        qualification["properties"]["requirements"]["required"]
    ) == expected_requirements
)

check(
    "qualification requirements strict",
    qualification["properties"]["requirements"]
    ["additionalProperties"] is False
)

for name in expected_requirements:
    check(
        "schema mandatory requirement " + name,
        qualification["allOf"][0]["then"]["properties"]
        ["requirements"]["properties"][name]["const"] is True
    )

check(
    "qualified source pin alternatives",
    len(record["allOf"][0]["then"]["anyOf"]) == 2
)

check(
    "qualified attribution required",
    record["allOf"][0]["then"]["properties"]
    ["license_notices"]["minItems"] == 1
)

check(
    "qualification evidence required",
    qualification["allOf"][0]["then"]["properties"]
    ["evidence"]["minItems"] == 1
)

security = load(
    "specifications/SECURITY_TESTING_DEFAULTS.json"
)

check(
    "dependency license release gate",
    "dependency_license" in security["release_gates"]
)

check(
    "release provenance gate",
    "release_provenance" in security["release_gates"]
)

check(
    "security findings gate",
    "security_findings" in security["release_gates"]
)

check(
    "joint release policy parity",
    security["testing"]["joint_release_audit_required"]
    is True
)

for marker in [
    "Commercial integration",
    "Third-party licensing",
    "RPC-only independence",
    "Exact source pinning",
    "Dependency locking",
    "Provenance",
    "Vendoring",
    "Vulnerability review",
    "Offline builds",
    "Reproducible builds",
    "SPDX JSON",
    "Third-party notices",
    "Release integrity",
    "Distribution independence",
    "Restricted qualification",
    "Qualification boundaries"
]:
    check("specification marker " + marker, marker in spec)

for key, expected in {
    "python": "3.10.12",
    "pip": "22.0.2",
    "node": "20.20.1",
    "npm": "10.8.2",
    "go": None,
    "cmake": "3.31.10",
    "pkg_config": "0.29.2"
}.items():
    check(
        "recorded environment " + key,
        c["observed_environment"][key] == expected
    )

for key, expected in {
    "core_license_files": 11,
    "core_mldsa_related_files": 118,
    "sdk_third_party_placeholders": 1,
    "sdk_imported_native_dependencies": 0
}.items():
    check(
        "recorded inventory " + key,
        c["observed_inventory"][key] == expected
    )

print("Licensing and dependency reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
