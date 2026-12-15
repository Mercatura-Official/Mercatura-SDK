#!/usr/bin/env python3

"""Mercatura SDK RPC schema reference validator."""

import json
import re
import sys
from pathlib import Path
from decimal import Decimal

ROOT = Path(__file__).resolve().parents[1]
SPEC = ROOT / "specifications"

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
        parse_float=Decimal,
        parse_constant=reject_constant
    )

METHOD = load(ROOT / "schemas/rpc-method.schema.json")
ERROR = load(ROOT / "schemas/rpc-error.schema.json")
REGISTRY = load(SPEC / "SDK_ERROR_CODES.json")
VECTORS = load(ROOT / "test-vectors/rpc-schema-v1.json")

REFERENCE = (SPEC / "CORE_REFERENCE_COMMIT").read_text().strip()

CODES = {}
NAMES = {}

EXECUTION_CLASSES = set(
    METHOD["properties"]["execution_class"]["enum"]
)

EXECUTION_STATES = set(
    ERROR["properties"]["execution_state"]["enum"]
)

QUALIFICATIONS = set(
    METHOD["$defs"]["compatibility"]["properties"]
    ["qualification"]["enum"]
)

def require(condition, message):
    if not condition:
        raise AssertionError(message)

def validate_registry():
    require(REGISTRY["schema_version"] == 1, "Registry version")
    require(REGISTRY["core_reference"] == REFERENCE, "Registry reference")

    categories = REGISTRY["categories"]

    require(
        set(categories) == set(ERROR["properties"]["category"]["enum"]),
        "Registry category parity"
    )

    reserved = set()

    for category, definition in categories.items():
        low = definition["minimum"]
        high = definition["maximum"]

        require(low % 1000 == 0, "Invalid category range")
        require(high == low + 999, "Invalid range size")
        require(1000 <= low <= high <= 9999, "Range outside registry")

        current = set(range(low, high + 1))

        require(not reserved.intersection(current), "Overlapping ranges")
        reserved.update(current)

        for code_text, name in definition["errors"].items():
            code = int(code_text)

            require(str(code) == code_text, "Noncanonical code")
            require(low <= code <= high, "Code outside category")
            require(code not in CODES, "Duplicate code")
            require(name not in NAMES, "Duplicate error name")

            require(
                re.fullmatch(r"[A-Z][A-Z0-9_]*", name) is not None,
                "Invalid symbolic name"
            )

            CODES[code] = (name, category)
            NAMES[name] = code

    require(len(CODES) == 124, "Initial registry count")
    require(len(reserved) == 9000, "Reserved capacity")
    require(NAMES["AMBIGUOUS_BROADCAST"] == 8001, "Broadcast error code")
    require(NAMES["CORE_RPC_ERROR"] == 3010, "Core error code")

    retired = REGISTRY["retired_codes"]

    require(all(type(x) is int for x in retired), "Invalid retired code")
    require(len(retired) == len(set(retired)), "Duplicate retired code")
    require(set(retired).issubset(reserved), "Retired code outside range")
    require(not set(retired).intersection(CODES), "Reused retired code")

    policy = REGISTRY["policy"]

    require(policy["stable_after_public_release"], "Code stability")
    require(not policy["reuse_retired_codes"], "Retired code policy")
    require(policy["preserve_core_rpc_codes_separately"], "Core code policy")
    require(policy["unknown_errors_fail_closed"], "Unknown error policy")

def validate_schema_structure():
    for schema in (METHOD, ERROR):
        require(
            schema["$schema"] ==
            "https://json-schema.org/draft/2020-12/schema",
            "Incorrect schema dialect"
        )

        require(schema["type"] == "object", "Schema root")
        require(schema["additionalProperties"] is False, "Metadata policy")

        require(
            set(schema["required"]).issubset(schema["properties"]),
            "Missing required property definition"
        )

        require(
            schema["properties"]["schema_version"]["const"] == 1,
            "Schema version"
        )

    def walk(value):
        if isinstance(value, dict):
            if "$ref" in value:
                reference = value["$ref"]

                require(
                    reference.startswith("#/$defs/"),
                    "Unexpected external reference"
                )

                require(
                    reference.split("/")[-1] in METHOD["$defs"],
                    "Unresolved schema reference"
                )

            for child in value.values():
                walk(child)

        elif isinstance(value, list):
            for child in value:
                walk(child)

    walk(METHOD)

def is_integer(value):
    return type(value) is int

def primitive_matches(value, expected):
    if expected == "integer":
        return is_integer(value)
    if expected == "boolean":
        return type(value) is bool
    if expected == "string":
        return isinstance(value, str)
    if expected == "array":
        return isinstance(value, list)
    if expected == "object":
        return isinstance(value, dict)
    if expected == "null":
        return value is None
    if expected == "number":
        return type(value) in (int, Decimal)
    return False

def method_names(v):
    value = v["value"]

    return (
        isinstance(value, str)
        and len(value) <= 128
        and re.fullmatch(r"[a-z][a-z0-9_]*", value) is not None
    )

def parameter_layout(v):
    parameters = v["parameters"]

    names = set()
    positions = set()

    for parameter in parameters:
        name = parameter["name"]
        position = parameter["position"]

        if not isinstance(name, str):
            return False

        if re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", name) is None:
            return False

        if not is_integer(position) or position < 0:
            return False

        if name in names or position in positions:
            return False

        names.add(name)
        positions.add(position)

    if positions != set(range(len(parameters))):
        return False

    aliases = set()

    for parameter in parameters:
        for alias in parameter.get("aliases", []):
            if not isinstance(alias, str) or not alias:
                return False

            if alias in names or alias in aliases:
                return False

            aliases.add(alias)

    return True

def parameter_presence(v):
    if not v["present"]:
        return not v["required"]

    if v.get("value") is None:
        return v["nullable"]

    return True

def primitive_types(v):
    return primitive_matches(v["value"], v["type"])

def hash_identifiers(v):
    value = v["value"]

    return (
        isinstance(value, str)
        and re.fullmatch(r"[0-9a-fA-F]{64}", value) is not None
    )

def hex_encoding(v):
    value = v["value"]

    return (
        isinstance(value, str)
        and len(value) % 2 == 0
        and re.fullmatch(r"[0-9a-fA-F]*", value) is not None
    )

def block_heights(v):
    value = v["value"]
    return is_integer(value) and value >= 0

def confirmation_counts(v):
    value = v["value"]
    valid = is_integer(value)

    if valid:
        require(
            (value > 0) == v["confirmed"],
            "Confirmation classification mismatch"
        )

    return valid

def outpoint_indexes(v):
    value = v["value"]
    return is_integer(value) and 0 <= value <= 4294967295

def response_fields(v):
    value = v["value"]

    if not isinstance(value, dict):
        return False

    if not set(v["required"]).issubset(value):
        return False

    for field, content in value.items():
        if field not in v["types"]:
            if not v["allow_unknown"]:
                return False
        elif not primitive_matches(content, v["types"][field]):
            return False

    return True

def error_registry(v):
    code = v["code"]

    if not is_integer(code):
        return False

    return CODES.get(code) == (v["name"], v["category"])

def core_error_preservation(v):
    core_code = v["core_code"]
    sdk_code = v["sdk_code"]

    return (
        is_integer(core_code)
        and is_integer(sdk_code)
        and sdk_code == NAMES["CORE_RPC_ERROR"]
    )

def execution_safety(v):
    classification = v["class"]
    state = v["state"]
    retryable = v["retryable"]
    reconcile = v["reconcile"]

    if classification not in EXECUTION_CLASSES:
        return False

    if state not in EXECUTION_STATES:
        return False

    if reconcile and retryable:
        return False

    if retryable:
        if classification != "read_only":
            return False

        if state not in ("NOT_SUBMITTED", "AMBIGUOUS"):
            return False

    if state == "AMBIGUOUS":
        if classification in ("financial", "broadcast", "unknown"):
            if not reconcile:
                return False

    return True

def compatibility_states(v):
    value = v["value"]
    valid = isinstance(value, str) and value in QUALIFICATIONS

    if valid:
        require(
            (value == "QUALIFIED") == v["qualified"],
            "Unrestricted qualification mismatch"
        )

    return valid

def capability_requirements(v):
    return set(v["required"]).issubset(v["available"])

def wallet_scope(v):
    scope = v["scope"]
    wallet = v["wallet"]

    if wallet is not None and not isinstance(wallet, str):
        return False

    if scope == "node":
        return wallet is None

    if scope == "wallet_required":
        return wallet is not None

    if scope == "wallet_optional":
        return True

    return False

SAFE_DIAGNOSTIC_FIELDS = {
    "sdk_code",
    "core_rpc_code",
    "http_status",
    "execution_state"
}

def diagnostic_policy(v):
    return (
        v["field"] in SAFE_DIAGNOSTIC_FIELDS
        and v["sensitive"] is False
    )

def readiness_separation(v):
    return (
        v["rpc_success"]
        and v["confirmed"]
        and v["reconciled"]
    )

HANDLERS = {
    "method_names": method_names,
    "parameter_layout": parameter_layout,
    "parameter_presence": parameter_presence,
    "primitive_types": primitive_types,
    "hash_identifiers": hash_identifiers,
    "hex_encoding": hex_encoding,
    "block_heights": block_heights,
    "confirmation_counts": confirmation_counts,
    "outpoint_indexes": outpoint_indexes,
    "response_fields": response_fields,
    "error_registry": error_registry,
    "core_error_preservation": core_error_preservation,
    "execution_safety": execution_safety,
    "compatibility_states": compatibility_states,
    "capability_requirements": capability_requirements,
    "wallet_scope": wallet_scope,
    "diagnostic_policy": diagnostic_policy,
    "readiness_separation": readiness_separation
}

EXPECTED_KEYS = {
    "diagnostic_policy": "allow_value",
    "readiness_separation": "financially_complete"
}

def main():
    validate_schema_structure()
    validate_registry()

    require(VECTORS["schema_version"] == 1, "Vector schema version")
    require(VECTORS["core_reference"] == REFERENCE, "Vector Core reference")

    categories = VECTORS["categories"]

    require(set(categories) == set(HANDLERS), "Vector category coverage")

    print("Mercatura SDK RPC Schema Reference Validator")
    print("=" * 64)
    print(f"Core reference: {REFERENCE}")
    print(f"Registered SDK errors: {len(CODES)}")
    print("PASS: Shared schema structural validation")
    print("PASS: Permanent error registry validation")
    print()

    passed = 0
    failed = 0
    failures = []

    for category, vectors in categories.items():
        category_passed = 0
        category_failed = 0

        handler = HANDLERS[category]
        expected_key = EXPECTED_KEYS.get(category, "valid")

        for index, vector in enumerate(vectors, start=1):
            try:
                expected = vector[expected_key]
                actual = handler(vector)

                require(type(expected) is bool, "Invalid expected value")
                require(type(actual) is bool, "Invalid validator result")

                if actual != expected:
                    raise AssertionError(
                        f"expected={expected}, actual={actual}"
                    )

                category_passed += 1
                passed += 1

            except Exception as exc:
                category_failed += 1
                failed += 1
                failures.append(f"{category}[{index}]: {exc}")

        print(
            f"{category:32} "
            f"passed={category_passed:3} "
            f"failed={category_failed:3}"
        )

    total = passed + failed

    print("=" * 64)
    print(f"Categories covered: {len(categories)}")
    print(f"Total vectors:      {total}")
    print(f"Passed:             {passed}")
    print(f"Failed:             {failed}")

    require(total == 192, "Unexpected reference vector count")

    if failures:
        print("\nFailure diagnostics:")

        for failure in failures[:20]:
            print(failure)

        return 1

    print("RESULT: ALL RPC SCHEMA VECTORS PASSED")
    return 0

if __name__ == "__main__":
    sys.exit(main())
