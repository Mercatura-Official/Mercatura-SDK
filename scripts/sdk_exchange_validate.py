#!/usr/bin/env python3

"""Mercatura SDK exchange reference contract validator."""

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


DEFAULTS = load(SPEC / "EXCHANGE_INTERFACE_DEFAULTS.json")

DEPOSIT_SCHEMA = load(
    ROOT / "schemas/exchange-deposit.schema.json"
)

WITHDRAWAL_SCHEMA = load(
    ROOT / "schemas/exchange-withdrawal.schema.json"
)

VECTORS = load(ROOT / "test-vectors/exchange-v1.json")

REFERENCE = (
    SPEC / "CORE_REFERENCE_COMMIT"
).read_text().strip()

MAX_MONEY = int(
    DEFAULTS["monetary"]["maximum_money_base_units"]
)

IDENTIFIER_PATTERN = DEFAULTS["withdrawals"][
    "operation_identifier_pattern"
]


def require(condition, message):
    if not condition:
        raise AssertionError(message)


def integer(value):
    return type(value) is int


def identifier(value):
    return (
        isinstance(value, str)
        and re.fullmatch(IDENTIFIER_PATTERN, value) is not None
    )


def amount(value, positive=False):
    if not isinstance(value, str):
        return False

    if not 1 <= len(value) <= 18:
        return False

    if re.fullmatch(r"0|[1-9][0-9]*", value) is None:
        return False

    number = int(value)

    return (
        0 <= number <= MAX_MONEY
        and (not positive or number > 0)
    )


def all_checks(checks, count):
    return (
        isinstance(checks, list)
        and len(checks) == count
        and all(value is True for value in checks)
    )


def operation_identifiers(v):
    return identifier(v["value"])


def deposit_identity(v):
    # Symbolic identities model equality only.
    # Actual hashes require canonical hash validation.
    return tuple(v["first"]) == tuple(v["second"])


def deposit_deduplication(v):
    if v["existing"] is False:
        return "CREATE"

    if (
        v["existing"] is True
        and v["immutable_match"] is True
    ):
        return "UPDATE_OBSERVATION"

    return "RECONCILE"


def address_assignment(v):
    if (
        v["persisted"] is not True
        or v["ready"] is not True
    ):
        return "HOLD"

    if v["existing"] is True:
        if v["same_assignment"] is True:
            return "RETURN_EXISTING"

        return "CONFLICT"

    if v["existing"] is False:
        return "ISSUE"

    return "HOLD"


def address_types(v):
    if v["ready"] is not True:
        return False

    if v["type"] == "STANDARD_PQ":
        return True

    if v["type"] == "MERCAWEAVE":
        return v["mercaweave_enabled"] is True

    return False


def deposit_confirmations(v):
    count = v["count"]
    required = v["required"]

    return (
        integer(count)
        and integer(required)
        and required >= 1
        and count >= required
        and v["active"] is True
    )


def amount_confirmation_policy(v):
    if not amount(v["amount"]):
        return None

    base = v["base"]

    if not integer(base) or base < 1:
        return None

    deposit_amount = int(v["amount"])

    previous_threshold = -1
    previous_requirement = base
    result = base

    for threshold, requirement in v["tiers"]:
        if not amount(threshold):
            return None

        threshold = int(threshold)

        if threshold <= previous_threshold:
            return None

        if not integer(requirement):
            return None

        if requirement < previous_requirement:
            return None

        if deposit_amount >= threshold:
            result = requirement

        previous_threshold = threshold
        previous_requirement = requirement

    return result


def credit_eligibility(v):
    return all_checks(v["checks"], 9)


def credit_idempotency(v):
    if v["ledger_known"] is not True:
        return "RECONCILE"

    if v["credited"] is True:
        if v["eligible"] is True:
            return "ALREADY_CREDITED"

        return "RECONCILE"

    if v["credited"] is False:
        if v["eligible"] is True:
            return "REQUEST_CREDIT"

        return "HOLD"

    return "RECONCILE"


def withdrawal_idempotency(v):
    if v["existing"] is False:
        return "CREATE"

    if v["existing"] is not True:
        return "RECONCILE"

    if v["same_details"] is not True:
        return "OPERATION_ID_CONFLICT"

    if v["state"] in {
        "AMBIGUOUS",
        "SUBMISSION_PENDING",
        "RECONCILIATION_REQUIRED"
    }:
        return "RECONCILE"

    return "RETURN_EXISTING"


def withdrawal_amounts(v):
    return amount(v["amount"], positive=True)


def batch_membership(v):
    operations = v["operations"]

    return (
        bool(operations)
        and all(identifier(x) for x in operations)
        and len(operations) == len(set(operations))
    )


def batch_totals(v):
    amounts = v["amounts"]

    if not amounts:
        return None

    if not all(amount(x, positive=True) for x in amounts):
        return None

    total = sum(map(int, amounts))

    if total > MAX_MONEY:
        return None

    return str(total)


def fee_allocation(v):
    if not amount(v["fee"]):
        return None

    method = v["method"]

    if method not in {"EQUAL", "PROPORTIONAL"}:
        return None

    items = v["items"]

    if not items:
        return None

    weights = {}
    recipient_total = 0

    for operation_id, recipient_amount in items:
        if not identifier(operation_id):
            return None

        if operation_id in weights:
            return None

        if not amount(recipient_amount, positive=True):
            return None

        recipient_amount = int(recipient_amount)

        recipient_total += recipient_amount

        if recipient_total > MAX_MONEY:
            return None

        weights[operation_id] = (
            1 if method == "EQUAL"
            else recipient_amount
        )

    fee = int(v["fee"])
    total_weight = sum(weights.values())

    allocations = {}
    remainders = {}

    for operation_id, weight in weights.items():
        quotient, remainder = divmod(
            fee * weight,
            total_weight
        )

        allocations[operation_id] = quotient
        remainders[operation_id] = remainder

    remaining = fee - sum(allocations.values())

    order = sorted(
        weights,
        key=lambda key: (-remainders[key], key)
    )

    require(
        0 <= remaining < len(order),
        "Invalid allocation remainder"
    )

    for operation_id in order[:remaining]:
        allocations[operation_id] += 1

    require(
        sum(allocations.values()) == fee,
        "Fee allocation conservation failure"
    )

    require(
        all(value >= 0 for value in allocations.values()),
        "Negative allocated fee"
    )

    return {
        key: str(value)
        for key, value in allocations.items()
    }


def customer_charges(v):
    if not amount(v["network_fee"]):
        return None

    policy = v["policy"]

    if policy == "EXCHANGE_PAYS":
        return "0"

    if policy == "CUSTOMER_PAYS_NETWORK_FEE":
        return v["network_fee"]

    if policy == "FIXED_CUSTOMER_CHARGE":
        if amount(v["fixed"]):
            return v["fixed"]

    return None


def hot_wallet_thresholds(v):
    if not amount(v["minimum"]):
        return "INVALID"

    if not amount(v["maximum"]):
        return "INVALID"

    minimum = int(v["minimum"])
    maximum = int(v["maximum"])

    if minimum > maximum:
        return "INVALID"

    if not amount(v["balance"]):
        return "UNKNOWN"

    balance = int(v["balance"])

    if balance < minimum:
        return "LOW"

    if balance > maximum:
        return "HIGH"

    return "NORMAL"


def operational_readiness(v):
    count = len(DEFAULTS["readiness"]["required_checks"])

    return all_checks(v["checks"], count)


def submission_prerequisites(v):
    # Authorization, readiness, signed bytes, local identifier,
    # final output mapping, and durable journal persistence.
    return all_checks(v["checks"], 6)


def submission_outcomes(v):
    outcome = v["outcome"]

    if outcome == "success":
        return "BROADCAST_SUBMITTED"

    if outcome == "definitive_preexecution_rejection":
        return "FAILED"

    if outcome == "core_rpc_error":
        return "RECONCILIATION_REQUIRED"

    return "AMBIGUOUS"


def reorganizations(v):
    if v["previously_active"] is not True:
        return "UNCHANGED"

    if v["currently_active"] is True:
        return "UNCHANGED"

    if v["credited"] is True:
        return "RECONCILIATION_REQUIRED"

    if v["currently_active"] is False:
        return "REORGANIZED"

    return "RECONCILIATION_REQUIRED"


def worker_claims(v):
    if v["uncertain"] is not False:
        return "RECONCILE"

    if v["revision_matches"] is not True:
        return "CONFLICT"

    if v["claimed"] is True:
        return "BUSY"

    if v["claimed"] is False:
        return "CLAIM"

    return "RECONCILE"


TRANSITIONS = {
    "REQUESTED": {
        "APPROVED",
        "CANCELLED",
        "FAILED"
    },
    "APPROVED": {
        "QUEUED",
        "CANCELLED",
        "FAILED"
    },
    "QUEUED": {
        "FUNDED",
        "CANCELLED",
        "FAILED"
    },
    "FUNDED": {
        "SIGNED",
        "RECONCILIATION_REQUIRED"
    },
    "SIGNED": {
        "SUBMISSION_PENDING",
        "RECONCILIATION_REQUIRED"
    },
    "SUBMISSION_PENDING": {
        "BROADCAST_SUBMITTED",
        "AMBIGUOUS",
        "RECONCILIATION_REQUIRED",
        "FAILED"
    },
    "BROADCAST_SUBMITTED": {
        "MEMPOOL_OBSERVED",
        "CONFIRMED",
        "RECONCILIATION_REQUIRED"
    },
    "MEMPOOL_OBSERVED": {
        "CONFIRMED",
        "RECONCILIATION_REQUIRED"
    },
    "CONFIRMED": {
        "COMPLETED",
        "RECONCILIATION_REQUIRED"
    },
    "COMPLETED": {
        "RECONCILIATION_REQUIRED"
    },
    "AMBIGUOUS": {
        "RECONCILIATION_REQUIRED"
    },
    "RECONCILIATION_REQUIRED": {
        "BROADCAST_SUBMITTED",
        "MEMPOOL_OBSERVED",
        "CONFIRMED",
        "COMPLETED",
        "FAILED"
    },
    "FAILED": set(),
    "CANCELLED": set()
}


def journal_transitions(v):
    return v["to"] in TRANSITIONS.get(v["from"], set())


def crash_recovery(v):
    state = v["state"]

    if v["submission_uncertain"] is not False:
        return "RECONCILE"

    if state in {
        "SUBMISSION_PENDING",
        "AMBIGUOUS",
        "RECONCILIATION_REQUIRED"
    }:
        return "RECONCILE"

    if state in {
        "COMPLETED",
        "FAILED",
        "CANCELLED"
    }:
        return "NO_NEW_PAYMENT"

    if state in {
        "BROADCAST_SUBMITTED",
        "MEMPOOL_OBSERVED",
        "CONFIRMED"
    }:
        if v["signed"] is True:
            return "OBSERVE_EXISTING"

        return "RECONCILE"

    if state == "SIGNED":
        if v["signed"] is True:
            return "REVIEW_SIGNED"

        return "RECONCILE"

    if state in {
        "REQUESTED",
        "APPROVED",
        "QUEUED"
    }:
        if v["signed"] is False:
            return "RESUME_PREPARATION"

    return "RECONCILE"


HANDLERS = {
    "operation_identifiers": operation_identifiers,
    "deposit_identity": deposit_identity,
    "deposit_deduplication": deposit_deduplication,
    "address_assignment": address_assignment,
    "address_types": address_types,
    "deposit_confirmations": deposit_confirmations,
    "amount_confirmation_policy": amount_confirmation_policy,
    "credit_eligibility": credit_eligibility,
    "credit_idempotency": credit_idempotency,
    "withdrawal_idempotency": withdrawal_idempotency,
    "withdrawal_amounts": withdrawal_amounts,
    "batch_membership": batch_membership,
    "batch_totals": batch_totals,
    "fee_allocation": fee_allocation,
    "customer_charges": customer_charges,
    "hot_wallet_thresholds": hot_wallet_thresholds,
    "operational_readiness": operational_readiness,
    "submission_prerequisites": submission_prerequisites,
    "submission_outcomes": submission_outcomes,
    "reorganizations": reorganizations,
    "worker_claims": worker_claims,
    "journal_transitions": journal_transitions,
    "crash_recovery": crash_recovery
}


def validate_schema(schema, expected_states):
    require(
        schema["$schema"] ==
        "https://json-schema.org/draft/2020-12/schema",
        "Schema dialect"
    )

    require(
        schema["additionalProperties"] is False,
        "Unknown root property policy"
    )

    require(
        schema["properties"]["schema_version"]["const"] == 1,
        "Schema version"
    )

    require(
        set(schema["properties"]["state"]["enum"]) ==
        set(expected_states),
        "Lifecycle state parity"
    )

    require(
        schema["$defs"]["hash"]["minLength"] == 64,
        "Hash length"
    )

    require(
        schema["$defs"]["amount"]["maxLength"] ==
        len(str(MAX_MONEY)),
        "Monetary range"
    )

    require(
        schema["$defs"]["identifier"]["pattern"] ==
        IDENTIFIER_PATTERN,
        "Identifier pattern parity"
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
                    ref.split("/")[-1] in schema["$defs"],
                    f"Unresolved reference: {ref}"
                )

            if value.get("type") == "object":
                properties = value.get("properties", {})

                require(
                    set(value.get("required", [])).issubset(
                        properties
                    ),
                    "Undefined required property"
                )

            for child in value.values():
                walk(child)

        elif isinstance(value, list):
            for child in value:
                walk(child)

    walk(schema)


def validate_structure():
    require(
        DEFAULTS["schema_version"] == 1,
        "Defaults version"
    )

    require(
        VECTORS["schema_version"] == 1,
        "Vector version"
    )

    require(
        DEFAULTS["core_reference"] == REFERENCE,
        "Defaults Core reference"
    )

    require(
        VECTORS["core_reference"] == REFERENCE,
        "Vector Core reference"
    )

    validate_schema(
        DEPOSIT_SCHEMA,
        DEFAULTS["deposits"]["states"]
    )

    validate_schema(
        WITHDRAWAL_SCHEMA,
        DEFAULTS["withdrawals"]["states"]
    )

    require(
        set(TRANSITIONS) ==
        set(DEFAULTS["withdrawals"]["states"]),
        "Withdrawal transition state coverage"
    )

    for destinations in TRANSITIONS.values():
        require(
            destinations.issubset(TRANSITIONS),
            "Unknown transition destination"
        )

    require(
        DEFAULTS["addresses"]["default_type"] ==
        "STANDARD_PQ",
        "Default address type"
    )

    require(
        DEFAULTS["deposits"]["default_confirmations"] == 6,
        "Default confirmation policy"
    )

    require(
        DEFAULTS["deposits"]["coinbase_maturity"] == 100,
        "Coinbase maturity"
    )

    require(
        DEFAULTS["deposits"]["identity_fields"] ==
        ["genesis_hash", "txid", "vout"],
        "Deposit identity contract"
    )

    require(
        DEFAULTS["deposits"]["zero_confirmation_crediting"]
        is False,
        "Zero-confirmation policy"
    )

    require(
        DEFAULTS["deposits"]["automatic_ledger_credit"]
        is False,
        "Ledger authority"
    )

    require(
        DEFAULTS["deposits"]["automatic_ledger_reversal"]
        is False,
        "Ledger reversal authority"
    )

    require(
        DEFAULTS["withdrawals"]["automatic_replacement_payment"]
        is False,
        "Replacement payment policy"
    )

    require(
        DEFAULTS["fees"]["allocated_total_must_equal_network_fee"]
        is True,
        "Fee conservation"
    )

    require(
        DEFAULTS["fees"]["allocation_algorithm"] ==
        "largest_remainder",
        "Fee allocation algorithm"
    )

    require(
        DEFAULTS["fees"]["remainder_tie_break"] ==
        "ascending_ascii_operation_identifier",
        "Fee allocation tie-break"
    )

    require(
        set(
            WITHDRAWAL_SCHEMA["properties"]["fee_policy"]["enum"]
        ) == set(DEFAULTS["fees"]["customer_policies"]),
        "Fee policy parity"
    )

    for key in (
        "automatic_deposit_sweeping",
        "automatic_cold_storage_transfer",
        "automatic_hot_wallet_replenishment"
    ):
        require(
            DEFAULTS["treasury"][key] is False,
            f"Automatic transfer policy: {key}"
        )

    require(
        DEFAULTS["journal"]["atomic_persistence_required"],
        "Journal atomicity"
    )

    require(
        DEFAULTS["journal"]["durable_uniqueness_required"],
        "Journal uniqueness"
    )

    require(
        DEFAULTS["journal"]["persist_signed_transaction_before_submission"],
        "Signed transaction persistence"
    )

    require(
        DEFAULTS["concurrency"]["expired_claim_proves_nonexecution"]
        is False,
        "Expired worker claim policy"
    )

    require(
        DEFAULTS["reconciliation"]["mempool_absence_proves_nonexecution"]
        is False,
        "Mempool uncertainty policy"
    )

    require(
        DEFAULTS["security"]["secret_logging_allowed"] is False,
        "Secret logging policy"
    )

    document = (
        SPEC / "SDK_EXCHANGE_SPECIFICATION.md"
    ).read_text()

    sections = [
        int(x) for x in re.findall(
            r"^## (\d+)\.", document, re.MULTILINE
        )
    ]

    require(
        sections == list(range(1, 43)),
        "Specification section numbering"
    )

    require(
        REFERENCE in document,
        "Specification Core reference"
    )

    for state in (
        DEFAULTS["deposits"]["states"]
        + DEFAULTS["withdrawals"]["states"]
    ):
        require(
            state in document,
            f"Missing lifecycle state: {state}"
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

    print("Mercatura SDK Exchange Reference Validator")
    print("=" * 64)
    print(f"Core reference: {REFERENCE}")
    print("PASS: Exchange specification consistency")
    print("PASS: Deposit schema structural validation")
    print("PASS: Withdrawal schema structural validation")
    print("PASS: Interface defaults consistency")
    print()

    passed = 0
    failures = []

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

    print("RESULT: ALL EXCHANGE VECTORS PASSED")

    return 0


if __name__ == "__main__":
    sys.exit(main())
