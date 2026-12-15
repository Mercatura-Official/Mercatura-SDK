#!/usr/bin/env python3
"""Security architecture reference validation.

This validates policy models and schema structure.
It does not execute production security qualification.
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

def load(path):
    return json.loads((ROOT / path).read_text())

def read(path):
    return (ROOT / path).read_text()

c = load(
    "specifications/SECURITY_TESTING_DEFAULTS.json"
)

v = load(
    "test-vectors/security-testing-v1.json"
)

spec = read(
    "specifications/SDK_SECURITY_TESTING_SPECIFICATION.md"
)

ref = read(
    "specifications/CORE_REFERENCE_COMMIT"
).strip()

check("constants schema version", c["schema_version"] == 1)
check("vectors schema version", v["schema_version"] == 1)
check("constants Core reference", c["core_reference"] == ref)
check("vectors Core reference", v["core_reference"] == ref)

for key, expected in {
    "fail_closed": True,
    "least_privilege": True,
    "secure_randomness_required": True,
    "production_test_randomness_allowed": False,
    "automatic_ambiguous_mutation_retry": False,
    "automatic_mainnet_fallback": False,
    "mainnet_financial_testing_allowed": False,
    "ordinary_secret_logging_allowed": False,
    "independent_external_review_recommended": True
}.items():
    check(
        "security default " + key,
        c["security"][key] is expected
    )

for key, expected in {
    "authorization": "ML-DSA-65",
    "authorization_hash": "SHA3-384",
    "key_derivation": "HKDF-SHA3-384",
    "public_key_commitment": "TAGGED-SHA-256",
    "password_derivation": "Argon2id",
    "wallet_encryption": "XChaCha20-Poly1305",
    "webhook_authentication": "HMAC-SHA3-384"
}.items():
    check(
        "cryptographic default " + key,
        c["cryptography"][key] == expected
    )

for marker in [
    "ML-DSA-65",
    "SHA3-384",
    "HKDF-SHA3-384",
    "Argon2id",
    "XChaCha20-Poly1305",
    "HMAC-SHA3-384",
    "AddressSanitizer",
    "UndefinedBehaviorSanitizer",
    "ThreadSanitizer",
    "LeakSanitizer",
    "Least privilege",
    "Fail-closed",
    "Crash recovery",
    "Vulnerability disclosure",
    "Cross-language parity",
    "Release qualification gates",
    "Qualification boundaries"
]:
    check(
        "specification marker " + marker,
        marker in spec
    )

for key, expected in {
    "phase_security_review_required": True,
    "positive_negative_invariant_tests_required": True,
    "permanent_defect_regression_required": True,
    "actual_file_crash_tests_required": True,
    "skipped_tests_count_as_passed": False,
    "source_inventory_proves_qualification": False,
    "compilation_proves_qualification": False,
    "joint_release_audit_required": True
}.items():
    check(
        "testing default " + key,
        c["testing"][key] is expected
    )

for key, expected in {
    "specification": "PYTHON_STDLIB",
    "python": "pytest",
    "typescript": "NODE_TEST_RUNNER",
    "go": "testing",
    "native": "CTest",
    "integration": "ISOLATED_REGTEST",
    "parity": "SHARED_VECTORS",
    "native_fuzz": "libFuzzer"
}.items():
    check(
        "framework " + key,
        c["frameworks"][key] == expected
    )

check(
    "severity registry",
    set(c["severity"]) == {
        "CRITICAL", "HIGH", "MEDIUM",
        "LOW", "INFORMATIONAL", "UNKNOWN"
    }
)

check(
    "release blocking severity",
    set(c["release_blocking_unresolved_severity"]) == {
        "CRITICAL", "HIGH", "UNKNOWN"
    }
)

check(
    "sanitizer registry",
    set(c["sanitizers"]) == {
        "AddressSanitizer",
        "UndefinedBehaviorSanitizer",
        "ThreadSanitizer",
        "LeakSanitizer"
    }
)

check(
    "release gate count",
    len(c["release_gates"]) == 11
)

check(
    "release gate uniqueness",
    len(set(c["release_gates"])) == 11
)

check(
    "security invariant count",
    len(c["security_invariants"]) == 12
)

check(
    "security invariant uniqueness",
    len(set(c["security_invariants"])) == 12
)

binding = load(
    "specifications/LANGUAGE_BINDING_DEFAULTS.json"
)

check(
    "qualification registry parity",
    c["qualification_states"]
    == binding["qualification_states"]
)

def blocks_finding(case):
    severity = case["severity"]
    state = case["state"]

    if severity not in c["severity"]:
        return True

    if state not in c["finding_states"]:
        return True

    if severity == "UNKNOWN":
        return True

    if state == "RESOLVED":
        return not (
            case["verified"] is True
            and case["reviewed"] is True
        )

    if severity in {"CRITICAL", "HIGH"}:
        return True

    if severity == "MEDIUM":
        return not (
            state == "ACCEPTED_RISK"
            and case["reviewed"] is True
        )

    if state == "ACCEPTED_RISK":
        return case["reviewed"] is not True

    return False

for i, case in enumerate(v["finding_disposition"]):
    check(
        "finding disposition " + str(i),
        blocks_finding(case) == case["blocks"]
    )

for severity in ["CRITICAL", "HIGH", "UNKNOWN"]:
    for state in [
        "OPEN",
        "INVESTIGATING",
        "FIX_PENDING",
        "VERIFICATION_PENDING",
        "ACCEPTED_RISK"
    ]:
        check(
            "blocking finding " + severity + " " + state,
            blocks_finding({
                "severity": severity,
                "state": state,
                "verified": False,
                "reviewed": True
            })
        )

def gate_satisfied(case):
    status = case["status"]

    if status not in c["test_states"]:
        return False

    if status == "PASSED":
        return case["evidence"] is True

    if status == "NOT_APPLICABLE":
        return (
            case["reviewed"] is True
            and case["justified"] is True
        )

    return case["mandatory"] is False

for i, case in enumerate(v["gate_results"]):
    check(
        "gate reference " + str(i),
        gate_satisfied(case) == case["satisfied"]
    )

def release_ready(results):
    if set(results) != set(c["release_gates"]):
        return False

    for case in results.values():
        if case["mandatory"] is not True:
            return False

        if not gate_satisfied(case):
            return False

    return True

def passing_gate():
    return {
        "status": "PASSED",
        "mandatory": True,
        "evidence": True,
        "reviewed": True,
        "justified": False
    }

all_pass = {
    name: passing_gate()
    for name in c["release_gates"]
}

check(
    "complete passing gate inventory",
    release_ready(all_pass)
)

for name in c["release_gates"]:
    missing = dict(all_pass)
    del missing[name]

    check(
        "missing gate blocks " + name,
        not release_ready(missing)
    )

    for status in [
        "FAILED", "SKIPPED", "NOT_RUN", "UNKNOWN"
    ]:
        modified = {
            k: dict(value)
            for k, value in all_pass.items()
        }

        modified[name]["status"] = status

        check(
            "unsatisfied gate " + name + " " + status,
            not release_ready(modified)
        )

    modified = {
        k: dict(value)
        for k, value in all_pass.items()
    }

    modified[name]["mandatory"] = False

    check(
        "mandatory gate cannot be downgraded " + name,
        not release_ready(modified)
    )

def test_counts(results):
    if any(status not in c["test_states"] for status in results):
        return None

    return {
        status.lower(): results.count(status)
        for status in c["test_states"]
    }

for i, case in enumerate(v["test_accounting"]):
    counts = test_counts(case["results"])

    for key, count in counts.items():
        check(
            "test accounting " + str(i) + " " + key,
            count == case[key]
        )

    check(
        "test accounting conservation " + str(i),
        sum(counts.values()) == len(case["results"])
    )

check(
    "unknown test state rejected",
    test_counts(["PASSED", "UNKNOWN"]) is None
)

def qualified(case):
    if case["evidence"] is not True:
        return False

    if case["gates_satisfied"] is not True:
        return False

    if case["executed_tests"] <= 0:
        return False

    if case["state"] == "QUALIFIED":
        return True

    if case["state"] == "QUALIFIED_WITH_RESTRICTIONS":
        return bool(case["restrictions"])

    return False

for i, case in enumerate(v["qualification"]):
    check(
        "qualification reference " + str(i),
        qualified(case) == case["qualified"]
    )

def ready(requirements):
    return (
        bool(requirements)
        and all(value is True for value in requirements)
    )

for i, case in enumerate(v["readiness"]):
    check(
        "fail-closed reference " + str(i),
        ready(case["requirements"]) == case["ready"]
    )

requirements = [True] * len(c["security_invariants"])

check("all security requirements satisfied", ready(requirements))

for i, name in enumerate(c["security_invariants"]):
    for invalid in [False, None, 0, 1, "true"]:
        modified = list(requirements)
        modified[i] = invalid

        check(
            "fail-closed invariant " + name,
            not ready(modified)
        )

for i, case in enumerate(v["operation_uncertainty"]):
    reconciliation = (
        case["submitted"] is True
        and case["outcome_known"] is not True
    )

    check(
        "operation uncertainty " + str(i),
        reconciliation == case["reconciliation_required"]
    )

finding = load("schemas/security-finding.schema.json")
qualification = load("schemas/test-qualification.schema.json")

for name, schema in [
    ("finding", finding),
    ("qualification", qualification)
]:
    check(name + " object", schema["type"] == "object")

    check(
        name + " strict",
        schema["additionalProperties"] is False
    )

    check(
        name + " required fields",
        set(schema["required"]) <= set(schema["properties"])
    )

check(
    "finding severity registry parity",
    finding["properties"]["severity"]["enum"]
    == c["severity"]
)

check(
    "finding state registry parity",
    finding["properties"]["state"]["enum"]
    == c["finding_states"]
)

check(
    "qualification schema registry parity",
    qualification["properties"]["qualification_state"]["enum"]
    == c["qualification_states"]
)

check(
    "test result registry parity",
    qualification["properties"]["results"]["items"]
    ["properties"]["status"]["enum"]
    == c["test_states"]
)

check(
    "finding resolution requires verification evidence",
    finding["allOf"][0]["then"]["properties"]
    ["verification_evidence"]["minItems"] == 1
)

check(
    "finding resolution requires regression evidence",
    finding["allOf"][0]["then"]["properties"]
    ["regression_evidence"]["minItems"] == 1
)

check(
    "critical and high risk acceptance prohibited",
    set(
        finding["allOf"][1]["then"]["properties"]
        ["severity"]["enum"]
    ) == {"MEDIUM", "LOW", "INFORMATIONAL"}
)

check(
    "risk acceptance requires reviewer and disposition",
    set(finding["allOf"][1]["then"]["required"])
    == {"reviewer", "disposition"}
)

check(
    "qualification evidence required",
    qualification["allOf"][0]["then"]["properties"]
    ["evidence"]["minItems"] == 1
)

check(
    "qualification results required",
    qualification["allOf"][0]["then"]["properties"]
    ["results"]["minItems"] == 1
)

check(
    "restricted qualification requires restrictions",
    qualification["allOf"][1]["then"]["properties"]
    ["restrictions"]["minItems"] == 1
)

check(
    "Core commit format",
    bool(re.fullmatch(
        qualification["properties"]["core_commit"]["pattern"],
        ref
    ))
)

for path, markers in {
    "specifications/SDK_ARCHITECTURE.md": [
        "Secret handling",
        "Fail closed",
        "cryptographically secure randomness"
    ],
    "specifications/SDK_NATIVE_CRYPTO_SPECIFICATION.md": [
        "ML-DSA-65",
        "SHA3-384",
        "opaque"
    ],
    "specifications/SDK_EVENT_SPECIFICATION.md": [
        "reconciliation",
        "fail closed"
    ],
    "specifications/CORE_SDK_RELEASE_POLICY.md": [
        "Mandatory joint release audit",
        "Mandatory regression coverage",
        "Security-sensitive changes"
    ]
}.items():
    content = read(path)

    for marker in markers:
        check(
            "existing architecture " + marker,
            marker.lower() in content.lower()
        )

for path, expected in {
    "src/test/": 643,
    "test/functional/": 462,
    "src/test/fuzz/": 151,
    "src/wallet/test/": 38,
    "ci/": 48
}.items():
    check(
        "recorded source inventory " + path,
        c["observed_core_source_inventory"][path]
        == expected
    )

for name in [
    "pytest",
    "pytest_cov",
    "hypothesis",
    "jsonschema",
    "coverage",
    "valgrind",
    "llvm_cov"
]:
    check(
        "recorded deferred tool " + name,
        c["observed_environment"][name] is None
    )

print("Security and testing reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
