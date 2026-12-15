#!/usr/bin/env python3
"""Language binding architecture reference validation."""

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
    "specifications/LANGUAGE_BINDING_DEFAULTS.json"
)

v = load(
    "test-vectors/language-binding-v1.json"
)

ref = read(
    "specifications/CORE_REFERENCE_COMMIT"
).strip()

check("constants Core reference", c["core_reference"] == ref)
check("vectors Core reference", v["core_reference"] == ref)

repo = read(
    "specifications/SDK_REPOSITORY_ARCHITECTURE.md"
)

native = read(
    "specifications/SDK_NATIVE_CRYPTO_SPECIFICATION.md"
)

spec = read(
    "specifications/SDK_LANGUAGE_BINDING_SPECIFICATION.md"
)

for marker in [
    "mercatura-sdk",
    "@mercatura/sdk",
    "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
]:
    check("repository identity " + marker, marker in repo)
    check("binding identity " + marker, marker in spec)

for marker in [
    "libmercatura",
    "C++20",
    "ctypes",
    "Node-API",
    "cgo",
    "mca_get_abi_version",
    "mca_get_capabilities"
]:
    check("native architecture marker " + marker, marker in native)

for directory in [
    "sdk/python/src/mercatura",
    "sdk/python/tests",
    "sdk/typescript",
    "sdk/go",
    "native/include/mercatura",
    "native/src/abi",
    "native/src/crypto",
    "native/src/encoding",
    "native/src/network",
    "native/src/transaction",
    "native/src/standard_pq",
    "native/src/mercaweave",
    "native/src/psbt",
    "native/src/recovery",
    "native/src/support",
    "native/tests",
    "native/third_party",
    "native/cmake"
]:
    check(
        "directory " + directory,
        (ROOT / directory).is_dir()
    )

check(
    "three supported languages",
    set(c["languages"]) == {
        "python", "typescript", "go"
    }
)

check(
    "implementation order",
    c["implementation_order"] == [
        "python", "typescript", "go"
    ]
)

check(
    "stable release target",
    c["sdk_release_target"] == "1.0.0"
)

expected_bindings = {
    "python": "ctypes",
    "typescript": "Node-API",
    "go": "cgo"
}

for language, binding in expected_bindings.items():
    check(
        "binding technology " + language,
        c["languages"][language]["native_binding"]
        == binding
    )

    check(
        "RPC-only support " + language,
        c["languages"][language]["rpc_only_supported"]
        is True
    )

check(
    "Go RPC-only disables cgo",
    c["languages"]["go"]["rpc_only_cgo_enabled"]
    is False
)

check(
    "TypeScript strict compilation",
    c["languages"]["typescript"]["strict_compilation"]
    is True
)

check(
    "browser native deferred",
    c["languages"]["typescript"]["browser_native_supported"]
    is False
)

for key, expected in {
    "library": "libmercatura",
    "language": "C++20",
    "abi_prefix": "mca_",
    "cpp_namespace": "mercatura::sdk",
    "abi_major": 1,
    "abi_minor": 0,
    "opaque_secret_handles": True,
    "explicit_buffer_lengths": True,
    "explicit_destruction": True,
    "exceptions_cross_abi": False,
    "automatic_runtime_download": False,
    "arbitrary_library_search": False,
    "global_network_state": False
}.items():
    check("native default " + key, c["native"][key] == expected)

check(
    "logical module uniqueness",
    len(c["logical_modules"]) == len(set(c["logical_modules"]))
)

check("logical module count", len(c["logical_modules"]) == 18)

for key, expected in {
    "base_units_per_mca": 100,
    "maximum_money": "999999999999999999",
    "monetary_json": "DECIMAL_STRING",
    "uint64_json": "DECIMAL_STRING",
    "maximum_uint64": "18446744073709551615",
    "floating_point_money": False
}.items():
    check(
        "shared representation " + key,
        c["shared_representation"][key] == expected
    )

for key, expected in {
    "automatic_mainnet_fallback": False,
    "automatic_ambiguous_mutation_retry": False,
    "unknown_required_capability_fails_closed": True,
    "cancellation_proves_remote_reversal": False,
    "capability_implies_qualification": False
}.items():
    check(
        "financial safety " + key,
        c["financial_safety"][key] == expected
    )

check(
    "joint release audit",
    c["release"]["joint_core_sdk_audit_required"] is True
)

check(
    "self-hosted repository",
    c["release"]["self_hosted_source_repository"] is True
)

check(
    "no automatic registry publication",
    c["release"]["automatic_public_registry_publication"]
    is False
)

expected_platforms = {
    ("linux", "x86_64"): "PRIMARY",
    ("windows", "x86_64"): "PRIMARY",
    ("macos", "arm64"): "PRIMARY",
    ("linux", "arm64"): "COMPATIBILITY",
    ("macos", "x86_64"): "COMPATIBILITY",
    ("windows", "arm64"): "FUTURE"
}

actual_platforms = {
    (p["os"], p["arch"]): p["priority"]
    for p in c["platforms"]
}

check("platform inventory", len(c["platforms"]) == 6)

for platform, priority in expected_platforms.items():
    check(
        "platform priority " + str(platform),
        actual_platforms.get(platform) == priority
    )

def version_tuple(text):
    if not re.fullmatch(
        r"[0-9]+(?:\.[0-9]+){0,2}", text
    ):
        return None

    parts = [int(part) for part in text.split(".")]

    return tuple(parts + [0] * (3 - len(parts)))

def meets_minimum(language, version):
    entry = c["languages"][language]

    key = (
        "minimum_node_version"
        if language == "typescript"
        else "minimum_version"
    )

    actual = version_tuple(version)
    required = version_tuple(entry[key])

    return actual is not None and actual >= required

for case in v["runtime_versions"]:
    check(
        "runtime minimum " + case["language"],
        meets_minimum(case["language"], case["version"])
        == case["meets_minimum"]
    )

for text in [
    "", "latest", "v22.0.0", "22.0.0-beta",
    "22.0.0.1", "-1.0"
]:
    check(
        "invalid normalized runtime version",
        version_tuple(text) is None
    )

observed = c["observed_development_toolchains"]

check(
    "observed Python meets minimum",
    meets_minimum("python", observed["python"])
)

check(
    "observed Node requires upgrade",
    not meets_minimum("typescript", observed["node"])
)

check("observed Go absent", observed["go"] is None)
check("observed TypeScript absent", observed["typescript"] is None)

def valid_unsigned_decimal(text, maximum):
    return (
        isinstance(text, str)
        and bool(re.fullmatch(r"0|[1-9][0-9]{0,19}", text))
        and int(text) <= maximum
    )

max_money = int(
    c["shared_representation"]["maximum_money"]
)

max_uint64 = int(
    c["shared_representation"]["maximum_uint64"]
)

for case in v["monetary_values"]:
    check(
        "monetary decimal representation",
        valid_unsigned_decimal(case["text"], max_money)
        == case["valid"]
    )

for case in v["uint64_values"]:
    check(
        "uint64 decimal representation",
        valid_unsigned_decimal(case["text"], max_uint64)
        == case["valid"]
    )

for value in [None, True, False, 1, 1.0, [], {}]:
    check(
        "non-string monetary value rejected",
        not valid_unsigned_decimal(value, max_money)
    )

for value in [
    "9007199254740991",
    "9007199254740992",
    "9007199254740993",
    "999999999999999999",
    "18446744073709551615"
]:
    encoded = json.dumps({"value": value})
    decoded = json.loads(encoded)["value"]

    check(
        "wide integer JSON string roundtrip",
        decoded == value and isinstance(decoded, str)
    )

def abi_compatible(required, actual, capabilities):
    if actual is None or capabilities is not True:
        return False

    if len(required) != 2 or len(actual) != 2:
        return False

    if any(
        type(n) is not int or not 0 <= n <= 4294967295
        for n in required + actual
    ):
        return False

    return (
        actual[0] == required[0]
        and actual[1] >= required[1]
    )

for case in v["abi_compatibility"]:
    check(
        "ABI compatibility reference",
        abi_compatible(
            case["required"],
            case["actual"],
            case["capabilities"]
        ) == case["compatible"]
    )

for actual in [
    [-1, 0], [1, -1], [True, 0],
    [1, 4294967296], [1], [1, 0, 0]
]:
    check(
        "invalid ABI version rejected",
        not abi_compatible([1, 0], actual, True)
    )

def available(case):
    if case["mode"] == "RPC_ONLY":
        return case["rpc"] is True

    if case["mode"] == "NATIVE":
        return (
            case["native"] is True
            and case["abi"] is True
        )

    return False

for case in v["operation_availability"]:
    check(
        "operation capability reference",
        available(case) == case["available"]
    )

for case in v["binary_values"]:
    decoded = bytes.fromhex(case["hex"])

    check("binary length", len(decoded) == case["length"])

    check(
        "binary roundtrip",
        decoded.hex() == case["hex"]
    )

def qualified(case):
    if not case["evidence"]:
        return False

    if case["state"] == "QUALIFIED":
        return True

    if case["state"] == "QUALIFIED_WITH_RESTRICTIONS":
        return bool(case["restrictions"])

    return False

for case in v["qualification"]:
    check(
        "qualification reference",
        qualified(case) == case["qualified"]
    )

def cancellation_state(case):
    if not case["submitted"]:
        return "NOT_SUBMITTED"

    if case["remote_result_known"]:
        return "PRESERVE_KNOWN_RESULT"

    return "AMBIGUOUS"

for case in v["cancellation"]:
    check(
        "cancellation reference",
        cancellation_state(case) == case["state"]
    )

# Synthetic wrapper lifecycle model.
# Does not allocate or destroy real native resources.

def lifecycle(actions):
    opened = False
    uses = 0
    destructions = 0
    rejected = 0

    for action in actions:
        if action == "OPEN":
            opened = True

        elif action == "USE":
            if opened:
                uses += 1
            else:
                rejected += 1

        elif action == "CLOSE":
            if opened:
                destructions += 1
                opened = False

    return uses, destructions, rejected

for case in v["resource_lifecycle"]:
    result = lifecycle(case["actions"])

    check(
        "resource lifecycle reference",
        result == (
            case["uses"],
            case["destructions"],
            case["rejected"]
        )
    )

capabilities = load(
    "schemas/sdk-capabilities.schema.json"
)

compatibility = load(
    "schemas/sdk-binding-compatibility.schema.json"
)

for name, schema in [
    ("capabilities", capabilities),
    ("compatibility", compatibility)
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
        name + " language registry",
        schema["properties"]["language"]["enum"]
        == list(c["languages"])
    )

    check(
        name + " qualification registry",
        schema["properties"]["qualification_state"]["enum"]
        == c["qualification_states"]
    )

capability_properties = capabilities[
    "properties"
]["capabilities"]

check(
    "capability registry parity",
    set(capability_properties["properties"])
    == set(c["capability_names"])
)

check(
    "all capability states explicit",
    set(capability_properties["required"])
    == set(c["capability_names"])
)

for name in c["capability_names"]:
    check(
        "capability state registry " + name,
        capability_properties["properties"][name]["enum"]
        == c["capability_states"]
    )

check(
    "compatibility native ABI conditional",
    compatibility["allOf"][0]["then"]["required"]
    == ["native_abi"]
)

check(
    "qualification evidence conditional",
    compatibility["allOf"][1]["then"]["properties"]
    ["evidence"]["minItems"] == 1
)

check(
    "restricted qualification conditional",
    compatibility["allOf"][2]["then"]["properties"]
    ["restrictions"]["minItems"] == 1
)

check(
    "Core commit schema matches pinned reference",
    bool(re.fullmatch(
        compatibility["properties"]["core_reference"]["pattern"],
        ref
    ))
)

for marker in [
    "RPC-only functionality",
    "CGO_ENABLED=0",
    "No C++ exception",
    "opaque native handles",
    "joint Core and SDK compatibility",
    "exactly-once",
    "Production bindings"
]:
    check(
        "specification marker " + marker,
        marker in spec
    )

print("Language binding reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
