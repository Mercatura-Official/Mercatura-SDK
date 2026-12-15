#!/usr/bin/env python3

"""Mercatura SDK blockchain reference contract validator."""

import json
import re
import sys
from pathlib import Path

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
        parse_constant=reject_constant
    )

DEFAULTS = load(SPEC / "BLOCKCHAIN_INTERFACE_DEFAULTS.json")
SCHEMA = load(ROOT / "schemas/transaction.schema.json")
VECTORS = load(ROOT / "test-vectors/blockchain-v1.json")

REFERENCE = (SPEC / "CORE_REFERENCE_COMMIT").read_text().strip()

MAX_MONEY = int(DEFAULTS["monetary"]["maximum_money_base_units"])
UINT32_MAX = DEFAULTS["transaction"]["outpoint_index_maximum"]
MATURITY = DEFAULTS["transaction"]["coinbase_maturity"]
MEASUREMENTS = DEFAULTS["measurements"]
AUTH = DEFAULTS["authorization"]

def require(condition, message):
    if not condition:
        raise AssertionError(message)

def integer(value):
    return type(value) is int

def nonnegative(value):
    return integer(value) and value >= 0

def valid_amount(value):
    return (
        isinstance(value, str)
        and len(value) <= 18
        and re.fullmatch(r"0|[1-9][0-9]*", value) is not None
        and int(value) <= MAX_MONEY
    )

def hashes(v):
    value = v["value"]
    return (
        isinstance(value, str)
        and re.fullmatch(r"[0-9a-f]{64}", value) is not None
    )

def uint32(v):
    value = v["value"]
    return integer(value) and 0 <= value <= UINT32_MAX

def amounts(v):
    return valid_amount(v["value"])

def fees(v):
    inputs = v["inputs"]
    outputs = v["outputs"]

    if not inputs:
        return None

    if not all(valid_amount(x) for x in inputs + outputs):
        return None

    total_in = sum(map(int, inputs))
    total_out = sum(map(int, outputs))

    if total_in > MAX_MONEY or total_out > MAX_MONEY:
        return None

    if total_out > total_in:
        return None

    return str(total_in - total_out)

def duplicate_inputs(v):
    outpoints = [tuple(x) for x in v["outpoints"]]
    return len(outpoints) != len(set(outpoints))

def output_indexes(v):
    indexes = v["indexes"]

    return (
        all(nonnegative(x) for x in indexes)
        and indexes == list(range(len(indexes)))
    )

def measurements(v):
    total = v["total"]
    stripped = v["stripped"]
    cost = v["cost"]

    if not all(nonnegative(x) for x in (total, stripped, cost)):
        return None

    if stripped > total:
        return None

    scale = MEASUREMENTS["witness_scale_factor"]
    weight = total * scale
    virtual_size = (weight + scale - 1) // scale

    fee_weight = max(
        weight,
        cost * MEASUREMENTS["bytes_per_sigop"]
    )

    effective_size = (fee_weight + scale - 1) // scale

    return [weight, virtual_size, effective_size]

def verification_cost(v):
    standard = v["standard_inputs"]
    grouped = v["grouped_inputs"]
    groups = v["groups"]

    if not all(nonnegative(x) for x in (standard, grouped, groups)):
        return None

    limits = AUTH["mercaweave"]

    if grouped > limits["maximum_inputs"]:
        return None

    if groups > limits["maximum_groups"]:
        return None

    if groups > grouped:
        return None

    if grouped and not groups:
        return None

    if grouped > groups * limits["maximum_members_per_group"]:
        return None

    return (
        standard * MEASUREMENTS["standard_pq_sigops_cost"]
        + groups * MEASUREMENTS["mercaweave_group_sigops_cost"]
        + grouped * MEASUREMENTS["mercaweave_input_sigops_cost"]
    )

def authorization_recognition(v):
    for name, result in (
        ("standard_pq", "STANDARD_PQ"),
        ("mercaweave", "MERCAWEAVE")
    ):
        definition = AUTH[name]

        if (
            v["version"] == definition["witness_version"]
            and v["program_bytes"] == definition["program_bytes"]
        ):
            return result

    return "UNKNOWN"

def coinbase_maturity(v):
    created = v["created"]
    candidate = v["candidate"]

    return (
        nonnegative(created)
        and nonnegative(candidate)
        and candidate - created >= MATURITY
    )

def confirmations(v):
    height = v["height"]
    tip = v["tip"]

    if v["active"] is not True:
        return None

    if not nonnegative(height) or not nonnegative(tip):
        return None

    if height > tip:
        return None

    return tip - height + 1

def confirmation_requirements(v):
    count = v["confirmations"]
    required = v["required"]

    return (
        v["active"] is True
        and nonnegative(count)
        and integer(required)
        and required >= 1
        and count >= required
    )

def utxo_observations(v):
    if v["found"] is True:
        if v["spent_evidence"] is True:
            return "INCONSISTENT"
        return "UNSPENT"

    if v["spent_evidence"] is True:
        return "SPENT"

    return "UNKNOWN"

def historical_availability(v):
    if v["found"] is True:
        return "FOUND"

    if v["history_available"] is False:
        return "UNAVAILABLE"

    if v["history_available"] is True:
        return "NOT_FOUND"

    return "UNKNOWN"

def reorganization(v):
    return (
        v["was_confirmed"] is True
        and v["active_now"] is False
    )

def broadcast_readiness(v):
    checks = v["checks"]

    return (
        len(checks) ==
        len(DEFAULTS["broadcast"]["high_level_required_checks"])
        and all(x is True for x in checks)
    )

def broadcast_outcomes(v):
    response = v["response"]

    if response == "success":
        return "BROADCAST_SUBMITTED"

    if response == "definitive_preexecution_rejection":
        return "REJECTED"

    return "AMBIGUOUS"

def resource_limits(v):
    size = v["size"]
    limit = v["limit"]

    return (
        nonnegative(size)
        and integer(limit)
        and limit > 0
        and size <= limit
    )

def pagination(v):
    remaining = v["remaining"]
    page_size = v["page_size"]

    maximum = DEFAULTS["historical_queries"][
        "maximum_default_client_page_size"
    ]

    if not nonnegative(remaining):
        return None

    if not integer(page_size) or not 1 <= page_size <= maximum:
        return None

    return min(remaining, page_size)

def readiness(v):
    return all(
        v[field] is True
        for field in ("connected", "chain", "wallet", "accounting")
    )

HANDLERS = {
    "hashes": hashes,
    "uint32": uint32,
    "amounts": amounts,
    "fees": fees,
    "duplicate_inputs": duplicate_inputs,
    "output_indexes": output_indexes,
    "measurements": measurements,
    "verification_cost": verification_cost,
    "authorization_recognition": authorization_recognition,
    "coinbase_maturity": coinbase_maturity,
    "confirmations": confirmations,
    "confirmation_requirements": confirmation_requirements,
    "utxo_observations": utxo_observations,
    "historical_availability": historical_availability,
    "reorganization": reorganization,
    "broadcast_readiness": broadcast_readiness,
    "broadcast_outcomes": broadcast_outcomes,
    "resource_limits": resource_limits,
    "pagination": pagination,
    "readiness": readiness
}

def validate_structure():
    require(DEFAULTS["schema_version"] == 1, "Defaults version")
    require(VECTORS["schema_version"] == 1, "Vectors version")

    require(
        DEFAULTS["core_reference"] == REFERENCE,
        "Defaults Core reference"
    )

    require(
        VECTORS["core_reference"] == REFERENCE,
        "Vectors Core reference"
    )

    require(
        SCHEMA["$schema"] ==
        "https://json-schema.org/draft/2020-12/schema",
        "Schema dialect"
    )

    require(
        SCHEMA["additionalProperties"] is False,
        "Unknown root metadata policy"
    )

    require(
        SCHEMA["properties"]["schema_version"]["const"] == 1,
        "Transaction schema version"
    )

    def walk(value):
        if isinstance(value, dict):
            if "$ref" in value:
                ref = value["$ref"]

                require(
                    ref.startswith("#/$defs/"),
                    "Unexpected external reference"
                )

                require(
                    ref.split("/")[-1] in SCHEMA["$defs"],
                    f"Unresolved reference: {ref}"
                )

            if value.get("type") == "object":
                properties = value.get("properties", {})

                require(
                    set(value.get("required", [])).issubset(properties),
                    "Missing property definition"
                )

            for child in value.values():
                walk(child)

        elif isinstance(value, list):
            for child in value:
                walk(child)

    walk(SCHEMA)

    definitions = SCHEMA["$defs"]

    require(
        definitions["uint32"]["maximum"] == UINT32_MAX,
        "Outpoint range parity"
    )

    require(
        definitions["hash"]["minLength"] ==
        DEFAULTS["identifiers"]["canonical_hex_characters"],
        "Hash length parity"
    )

    require(
        definitions["amount"]["maxLength"] == len(str(MAX_MONEY)),
        "Amount range parity"
    )

    require(
        set(definitions["status"]["properties"]["state"]["enum"]) ==
        set(DEFAULTS["lifecycle"]["states"]),
        "Lifecycle state parity"
    )

    require(
        set(MEASUREMENTS["fields"]).issubset(
            definitions["metrics"]["properties"]
        ),
        "Measurement field parity"
    )

    require(MEASUREMENTS["witness_discount"] is False, "Witness discount")
    require(DEFAULTS["lifecycle"]["irreversible"] is False, "Finality policy")

    require(
        DEFAULTS["utxo"]["missing_result_proves_spent"] is False,
        "UTXO uncertainty policy"
    )

    require(
        DEFAULTS["broadcast"]["ambiguous_requires_reconciliation"],
        "Reconciliation policy"
    )

    require(
        not DEFAULTS["broadcast"]["automatic_replacement_payment_allowed"],
        "Replacement payment policy"
    )

    require(
        not DEFAULTS["historical_queries"]["silent_truncation_allowed"],
        "Truncation policy"
    )

    for name in ("standard_pq", "mercaweave"):
        definition = AUTH[name]

        expected_prefix = bytes([
            0x50 + definition["witness_version"],
            definition["program_bytes"]
        ]).hex()

        require(
            definition["script_prefix"] == expected_prefix,
            f"Authorization prefix parity: {name}"
        )

    document = (
        SPEC / "SDK_BLOCKCHAIN_SPECIFICATION.md"
    ).read_text()

    sections = [
        int(x) for x in re.findall(
            r"^## (\d+)\.", document, re.MULTILINE
        )
    ]

    require(
        sections == list(range(1, 37)),
        "Specification section numbering"
    )

    require(REFERENCE in document, "Specification Core reference")

    require(
        all(state in document for state in DEFAULTS["lifecycle"]["states"]),
        "Specification lifecycle coverage"
    )

    require(
        "This specification does not establish production readiness."
        in document,
        "Qualification boundary"
    )

def main():
    validate_structure()

    categories = VECTORS["categories"]

    require(
        set(categories) == set(HANDLERS),
        "Reference category coverage"
    )

    print("Mercatura SDK Blockchain Reference Validator")
    print("=" * 64)
    print(f"Core reference: {REFERENCE}")
    print("PASS: Specification consistency")
    print("PASS: Transaction schema structural validation")
    print("PASS: Interface defaults consistency")
    print()

    passed = 0
    failures = []

    for category, vectors in categories.items():
        category_passed = 0
        category_failed = 0

        require(bool(vectors), f"Empty category: {category}")

        serialized = [
            json.dumps(vector, sort_keys=True)
            for vector in vectors
        ]

        require(
            len(serialized) == len(set(serialized)),
            f"Duplicate vectors: {category}"
        )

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
                failures.append(f"{category}[{index}]: {exc}")

        print(
            f"{category:32} "
            f"passed={category_passed:3} "
            f"failed={category_failed:3}"
        )

    print("=" * 64)
    print(f"Categories covered: {len(categories)}")
    print(f"Total vectors:      {passed + len(failures)}")
    print(f"Passed:             {passed}")
    print(f"Failed:             {len(failures)}")

    if failures:
        print("\nFailure diagnostics:")

        for failure in failures[:20]:
            print(failure)

        return 1

    print("RESULT: ALL BLOCKCHAIN VECTORS PASSED")
    return 0

if __name__ == "__main__":
    sys.exit(main())
