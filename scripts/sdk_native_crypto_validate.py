#!/usr/bin/env python3

"""Mercatura SDK native cryptography architecture validator."""

import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SPEC = ROOT / "specifications"
CORE = Path.home() / "projects/mercatura"


def unique_object(pairs):
    result = {}

    for key, value in pairs:
        if key in result:
            raise ValueError(f"Duplicate JSON key: {key}")

        result[key] = value

    return result


def reject_constant(value):
    raise ValueError(f"Invalid JSON constant: {value}")


def load(path):
    return json.loads(
        path.read_text(),
        object_pairs_hook=unique_object,
        parse_constant=reject_constant
    )


CONSTANTS = load(SPEC / "NATIVE_CRYPTO_CONSTANTS.json")
ABI = load(SPEC / "NATIVE_ABI_CONTRACT.json")
DEPENDENCIES = load(SPEC / "NATIVE_DEPENDENCY_BASELINE.json")

VECTORS = load(
    ROOT / "test-vectors/native-crypto-architecture-v1.json"
)

ERRORS = load(SPEC / "SDK_ERROR_CODES.json")

REFERENCE = (
    SPEC / "CORE_REFERENCE_COMMIT"
).read_text().strip()

MLDSA = CONSTANTS["mldsa65"]
DERIVATION = CONSTANTS["wallet_derivation"]

DOMAINS = {
    value
    for section in (
        DERIVATION["standard_pq"],
        DERIVATION["mercaweave"]
    )
    for key, value in section.items()
    if key.endswith("_domain") or key.endswith("_context")
}


def require(condition, message):
    if not condition:
        raise AssertionError(message)


def integer(value):
    return type(value) is int


def fixed_length(value, required):
    return integer(value) and value == required


def bounded_length(value, maximum):
    return integer(value) and 0 <= value <= maximum


def all_true(values):
    return all(value is True for value in values)


def seed_lengths(v):
    return fixed_length(
        v["length"], MLDSA["key_generation_seed_bytes"]
    )


def public_key_lengths(v):
    return fixed_length(
        v["length"], MLDSA["public_key_bytes"]
    )


def secret_key_lengths(v):
    return fixed_length(
        v["length"], MLDSA["expanded_secret_key_bytes"]
    )


def signature_lengths(v):
    return fixed_length(
        v["length"], MLDSA["signature_bytes"]
    )


def randomness_lengths(v):
    return fixed_length(
        v["length"], MLDSA["signing_randomness_bytes"]
    )


def context_lengths(v):
    return bounded_length(
        v["length"], MLDSA["maximum_context_bytes"]
    )


def genesis_lengths(v):
    return fixed_length(
        v["length"], DERIVATION["network_genesis_bytes"]
    )


def hkdf_expand_lengths(v):
    return bounded_length(
        v["length"],
        CONSTANTS["hashes"]["HKDF_SHA3_384"][
            "maximum_expand_bytes"
        ]
    )


def randomness_backends(v):
    if v["platform"] not in {"linux", "windows", "macos"}:
        return False

    return (
        CONSTANTS["randomness"][v["platform"]]
        == v["backend"]
    )


def production_signing(v):
    # Models failure propagation only; does not perform signing.
    if (
        v["rng_ok"] is not True
        or not randomness_lengths(v)
    ):
        return "RNG_FAILURE"

    if v["signing_ok"] is not True:
        return "SIGNING_FAILURE"

    return "SUCCESS"


def deterministic_signing(v):
    return all_true([
        v["test_build"],
        v["test_entrypoint"]
    ])


def verification_outcomes(v):
    if v["structural"] is not True:
        return "INVALID_INPUT"

    if v["completed"] is not True:
        return "INTERNAL_FAILURE"

    if v["valid"] is True:
        return "VALID"

    if v["valid"] is False:
        return "INVALID_SIGNATURE"

    return "INTERNAL_FAILURE"


def domain_registry(v):
    # Checks the registered top-level domains only.
    # Protocol component subdomains are specified separately.
    return v["domain"] in DOMAINS


def domain_equality(v):
    return (
        v["first"].encode("ascii")
        == v["second"].encode("ascii")
    )


def memory_locking(v):
    policy = v["policy"]

    if policy not in {"BEST_EFFORT", "REQUIRED"}:
        return "FAIL"

    if v["locked"] is True:
        return "CONTINUE"

    if policy == "REQUIRED":
        return "FAIL"

    return "CONTINUE_UNLOCKED"


def secret_export(v):
    return all_true([
        v["explicit"],
        v["authorized"]
    ])


def buffer_capacity(v):
    capacity = v["capacity"]
    required = v["required"]

    return (
        integer(capacity)
        and integer(required)
        and capacity >= 0
        and required >= 0
        and capacity >= required
    )


def allocator_ownership(v):
    return (
        v["owner"] in {"CALLER", "LIBRARY"}
        and v["owner"] == v["release"]
    )


def abi_compatibility(v):
    values = [
        v["major"],
        v["minor"],
        v["required_major"],
        v["required_minor"]
    ]

    if not all(integer(x) and x >= 0 for x in values):
        return False

    return (
        v["major"] == v["required_major"]
        and v["minor"] >= v["required_minor"]
        and v["capabilities"] is True
    )


def build_error_index():
    # Read the existing registry without introducing new codes.
    index = {}

    def walk(value):
        if isinstance(value, dict):
            for key, child in value.items():
                if (
                    isinstance(key, str)
                    and key.isdigit()
                    and isinstance(child, str)
                    and re.fullmatch(r"[A-Z][A-Z0-9_]*", child)
                ):
                    code = int(key)

                    if 1000 <= code <= 9999:
                        require(
                            child not in index
                            or index[child] == code,
                            f"Conflicting error code: {child}"
                        )

                        index[child] = code

                walk(child)

        elif isinstance(value, list):
            for child in value:
                walk(child)

    walk(ERRORS)

    require(bool(index), "Unable to read SDK error registry")

    return index


ERROR_INDEX = build_error_index()


def native_error_codes(v):
    return ERROR_INDEX.get(v["name"])


def binding_selection(v):
    language = v["language"]

    if language not in {"python", "typescript", "go"}:
        return False

    return ABI["bindings"][language] == v["binding"]


def platform_priority(v):
    platform = v["platform"]

    for category in ("primary", "compatibility", "future"):
        if platform in ABI["platforms"][category]:
            return category.upper()

    return "UNSPECIFIED"


def dependency_updates(v):
    return all_true([
        v["reviewed"],
        v["parity"],
        v["compatible"],
        v["approved"]
    ])


def qualification_claims(v):
    checks = v["checks"]

    return (
        isinstance(checks, list)
        and len(checks) == 6
        and all_true(checks)
    )


HANDLERS = {
    "seed_lengths": seed_lengths,
    "public_key_lengths": public_key_lengths,
    "secret_key_lengths": secret_key_lengths,
    "signature_lengths": signature_lengths,
    "randomness_lengths": randomness_lengths,
    "context_lengths": context_lengths,
    "genesis_lengths": genesis_lengths,
    "hkdf_expand_lengths": hkdf_expand_lengths,
    "randomness_backends": randomness_backends,
    "production_signing": production_signing,
    "deterministic_signing": deterministic_signing,
    "verification_outcomes": verification_outcomes,
    "domain_registry": domain_registry,
    "domain_equality": domain_equality,
    "memory_locking": memory_locking,
    "secret_export": secret_export,
    "buffer_capacity": buffer_capacity,
    "allocator_ownership": allocator_ownership,
    "abi_compatibility": abi_compatibility,
    "native_error_codes": native_error_codes,
    "binding_selection": binding_selection,
    "platform_priority": platform_priority,
    "dependency_updates": dependency_updates,
    "qualification_claims": qualification_claims
}


def core_git(*args):
    return subprocess.check_output(
        ["git", "-C", str(CORE), *args],
        text=True
    )


def validate_core_source():
    require(
        core_git("rev-parse", "HEAD").strip() == REFERENCE,
        "Core reference mismatch"
    )

    subprocess.run(
        [
            "git", "-C", str(CORE),
            "diff", "--quiet", "HEAD", "--"
        ],
        check=True
    )

    # Inspect tracked files from the pinned commit, not the
    # potentially different contents of the working directory.
    paths = core_git(
        "ls-tree", "-r", "--name-only", REFERENCE
    ).splitlines()

    expected_components = {
        "mercatura_mldsa.c",
        "mercatura_pqderive.cpp",
        "mercatura_pqhash.cpp",
        "mercatura_pqkey.cpp",
        "pqgroup.cpp",
        "sha256.cpp",
        "sha3.cpp",
        "hmac_sha3_384.cpp",
        "hkdf_sha3_384.cpp",
        "cleanse.cpp",
        "mldsa_native.c"
    }

    basenames = {Path(path).name for path in paths}

    missing = expected_components - basenames

    require(
        not missing,
        f"Missing Core source components: {sorted(missing)}"
    )

    source_paths = [
        path for path in paths
        if path.startswith("src/")
        and Path(path).suffix in {
            ".c", ".cpp", ".h", ".hpp"
        }
        and "/test/" not in path
        and (
            "mercatura_" in Path(path).name
            or "pqgroup" in Path(path).name
            or "/wallet/" in path
            or "/script/" in path
            or "mldsa" in path.lower()
        )
    ]

    require(bool(source_paths), "No Core source candidates")

    def source_contains(literal):
        result = subprocess.run(
            [
                "git", "-C", str(CORE),
                "grep", "-F", "-l", "-e", literal,
                REFERENCE, "--", *source_paths
            ],
            capture_output=True,
            text=True
        )

        require(
            result.returncode in {0, 1},
            f"Core source inspection failed: {result.stderr}"
        )

        return result.returncode == 0

    for domain in sorted(DOMAINS):
        require(
            source_contains(domain),
            f"Core domain not found: {domain}"
        )

    # Verify build configuration markers separately.
    for marker in (
        "MLD_CONFIG_PARAMETER_SET",
        "MLD_CONFIG_CORE_API_ONLY"
    ):
        result = subprocess.run(
            [
                "git", "-C", str(CORE),
                "grep", "-F", "-l", "-e", marker,
                REFERENCE, "--", "src"
            ],
            capture_output=True,
            text=True
        )

        require(
            result.returncode == 0,
            f"Core build marker not found: {marker}"
        )

    print("PASS: Pinned Core commit and tracked-file integrity")
    print(
        f"PASS: {len(expected_components)} "
        "expected Core source component names"
    )
    print(f"PASS: {len(DOMAINS)} registered Core domain literals")
    print("PASS: Core ML-DSA configuration marker presence")


def validate_structure():
    for name, document in (
        ("constants", CONSTANTS),
        ("ABI", ABI),
        ("dependencies", DEPENDENCIES),
        ("vectors", VECTORS)
    ):
        require(
            document["schema_version"] == 1,
            f"{name}: schema version"
        )

        require(
            document["core_reference"] == REFERENCE,
            f"{name}: Core reference"
        )

    expected_dimensions = {
        "parameter_set": 65,
        "key_generation_seed_bytes": 32,
        "public_key_bytes": 1952,
        "expanded_secret_key_bytes": 4032,
        "signature_bytes": 3309,
        "signing_randomness_bytes": 32,
        "maximum_context_bytes": 255
    }

    for key, value in expected_dimensions.items():
        require(
            MLDSA[key] == value,
            f"ML-DSA dimension mismatch: {key}"
        )

    require(
        CONSTANTS["hashes"]["SHA3_384"]["digest_bytes"] == 48,
        "SHA3-384 digest length"
    )

    require(
        CONSTANTS["hashes"]["SHA256"]["digest_bytes"] == 32,
        "SHA-256 digest length"
    )

    require(
        CONSTANTS["hashes"]["HKDF_SHA3_384"][
            "maximum_expand_bytes"
        ] == 255 * 48,
        "HKDF expansion bound"
    )

    require(
        DERIVATION["master_seed_bytes"] == 32,
        "Master seed length"
    )

    require(
        DERIVATION["child_seed_bytes"] == 32,
        "Child seed length"
    )

    require(
        DERIVATION["private_only"] is True,
        "Private-only derivation"
    )

    require(
        DERIVATION["bip32_supported"] is False,
        "BIP32 policy"
    )

    require(
        DERIVATION["public_child_derivation_supported"] is False,
        "Public child derivation policy"
    )

    require(
        DERIVATION["standard_pq"]["witness_version"] == 2,
        "Standard PQ witness version"
    )

    require(
        DERIVATION["mercaweave"]["witness_version"] == 3,
        "MercaWeave witness version"
    )

    require(len(DOMAINS) == 10, "Domain registry coverage")

    require(
        MLDSA["production_randomized_signing"] is True,
        "Production randomness policy"
    )

    require(
        MLDSA["production_zero_randomness_fallback"] is False,
        "Deterministic fallback policy"
    )

    require(
        CONSTANTS["randomness"]["insecure_fallback"] is False,
        "Insecure randomness fallback"
    )

    require(
        CONSTANTS["randomness"][
            "external_randombytes_dependency"
        ] is False,
        "External randombytes policy"
    )

    require(
        CONSTANTS["secret_memory"][
            "explicit_cleansing_required"
        ] is True,
        "Secret cleansing policy"
    )

    require(
        CONSTANTS["secret_memory"][
            "managed_language_erasure_guaranteed"
        ] is False,
        "Managed-language erasure limitation"
    )

    require(
        ABI["abi"]["cpp_exceptions_cross_boundary"] is False,
        "C ABI exception boundary"
    )

    require(
        ABI["abi"]["production_test_signing_exports"] is False,
        "Production test signing boundary"
    )

    require(
        ABI["abi"]["final_signatures_approved"] is False,
        "ABI qualification boundary"
    )

    require(
        ABI["ownership"][
            "cross_runtime_allocator_release"
        ] is False,
        "Allocator ownership policy"
    )

    require(
        ABI["bindings"][
            "rpc_only_requires_native_library"
        ] is False,
        "RPC-only independence"
    )

    require(
        ABI["qualification"]["platforms_qualified"] == [],
        "Premature platform qualification"
    )

    functions = ABI["proposed_functions"]

    require(
        len(functions) == len(set(functions)),
        "Duplicate proposed ABI function"
    )

    for function in functions:
        require(
            re.fullmatch(r"mca_[a-z0-9_]+", function) is not None,
            f"Invalid ABI function name: {function}"
        )

    platforms = [
        platform
        for group in ABI["platforms"].values()
        for platform in group
    ]

    require(
        len(platforms) == len(set(platforms)),
        "Duplicate platform classification"
    )

    require(
        len(DEPENDENCIES["dependencies"]) == 1,
        "Unexpected dependency count"
    )

    dependency = DEPENDENCIES["dependencies"][0]

    require(
        dependency["name"] == "mldsa-native",
        "Dependency name"
    )

    require(
        dependency["version"] == "v2.0.0",
        "Dependency version"
    )

    require(
        dependency["upstream_commit"]
        == "834a90d5e846ffa1e1611bd24e160bb2e9b86d35",
        "Dependency commit"
    )

    for field in (
        "vendored_in_sdk",
        "upstream_source_verified",
        "source_manifest_verified",
        "license_review_completed",
        "local_modifications_reviewed",
        "cryptographic_parity_qualified"
    ):
        require(
            dependency[field] is False,
            f"Premature dependency qualification: {field}"
        )

    require(
        DEPENDENCIES["policy"][
            "automatic_dependency_upgrades"
        ] is False,
        "Automatic dependency upgrade policy"
    )

    require(
        DEPENDENCIES["policy"][
            "runtime_dependency_downloads"
        ] is False,
        "Runtime dependency download policy"
    )

    require(
        DEPENDENCIES["qualification_status"] == "NOT_TESTED",
        "Dependency qualification status"
    )

    document = (
        SPEC / "SDK_NATIVE_CRYPTO_SPECIFICATION.md"
    ).read_text()

    sections = [
        int(x)
        for x in re.findall(
            r"^## (\d+)\.", document, re.MULTILINE
        )
    ]

    require(
        sections == list(range(1, 42)),
        "Specification section numbering"
    )

    require(
        REFERENCE in document,
        "Specification Core reference"
    )

    for domain in DOMAINS:
        require(
            domain in document,
            f"Missing documented domain: {domain}"
        )

    for function in functions:
        require(
            function in document,
            f"Missing documented ABI function: {function}"
        )

    require(
        "This specification does not establish production readiness."
        in document,
        "Qualification boundary"
    )


def main():
    print("Mercatura SDK Native Crypto Architecture Validator")
    print("=" * 68)
    print(f"Core reference: {REFERENCE}")

    validate_structure()

    print("PASS: Native specification consistency")
    print("PASS: Cryptographic constants consistency")
    print("PASS: ABI contract consistency")
    print("PASS: Dependency baseline consistency")

    validate_core_source()

    categories = VECTORS["categories"]

    require(
        set(categories) == set(HANDLERS),
        "Reference category coverage"
    )

    passed = 0
    failures = []

    print()

    for category, vectors in categories.items():
        require(bool(vectors), f"Empty category: {category}")

        serialized = [
            json.dumps(vector, sort_keys=True)
            for vector in vectors
        ]

        require(
            len(serialized) == len(set(serialized)),
            f"Duplicate vectors: {category}"
        )

        category_passed = 0
        category_failed = 0

        for index, vector in enumerate(vectors, 1):
            try:
                expected = vector["expected"]
                actual = HANDLERS[category](vector)

                require(
                    type(actual) is type(expected)
                    and actual == expected,
                    f"expected={expected!r}, actual={actual!r}"
                )

                passed += 1
                category_passed += 1

            except Exception as exc:
                category_failed += 1

                failures.append(
                    f"{category}[{index}]: {exc}"
                )

        print(
            f"{category:32} "
            f"passed={category_passed:3} "
            f"failed={category_failed:3}"
        )

    print("=" * 68)
    print(f"Categories covered: {len(categories)}")
    print(f"Total vectors:      {passed + len(failures)}")
    print(f"Passed:             {passed}")
    print(f"Failed:             {len(failures)}")

    if failures:
        print("\nFailure diagnostics:")

        for failure in failures[:20]:
            print(failure)

        return 1

    print("RESULT: ALL NATIVE CRYPTO ARCHITECTURE VECTORS PASSED")

    return 0


if __name__ == "__main__":
    sys.exit(main())
