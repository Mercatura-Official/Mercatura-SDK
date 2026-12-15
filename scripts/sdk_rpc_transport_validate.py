#!/usr/bin/env python3

"""Independent Mercatura SDK RPC transport reference validator."""

import json
import sys
from decimal import Decimal
from pathlib import Path
from urllib.parse import quote

ROOT = Path(__file__).resolve().parents[1]

DEFAULTS = json.loads(
    (ROOT / "specifications/RPC_TRANSPORT_DEFAULTS.json").read_text()
)

VECTORS = json.loads(
    (ROOT / "test-vectors/rpc-transport-v1.json").read_text()
)

REFERENCE = (
    ROOT / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()

LIMITS = DEFAULTS["resource_limits"]

PASSED = 0
FAILED = 0


def require(condition, message):
    if not condition:
        raise ValueError(message)


def unique_object(pairs):
    result = {}

    for key, value in pairs:
        require(key not in result, "Duplicate JSON key")
        result[key] = value

    return result


def reject_constant(value):
    raise ValueError("Nonfinite JSON number")


def parse_integer(token):
    require(
        len(token) <= LIMITS["maximum_numeric_token_characters"],
        "Integer token exceeds limit"
    )
    return int(token)


def parse_decimal(token):
    require(
        len(token) <= LIMITS["maximum_numeric_token_characters"],
        "Decimal token exceeds limit"
    )

    value = Decimal(token)

    require(value.is_finite(), "Nonfinite decimal")

    return value


def validate_depth(value, depth=0):
    if isinstance(value, (dict, list)):
        depth += 1

        require(
            depth <= LIMITS["maximum_json_nesting_depth"],
            "JSON nesting exceeds limit"
        )

        children = value.values() if isinstance(value, dict) else value

        for child in children:
            validate_depth(child, depth)


def decode_json(body):
    require(
        len(body.encode("utf-8")) <= LIMITS["ordinary_response_bytes"],
        "Response exceeds size limit"
    )

    value = json.loads(
        body,
        object_pairs_hook=unique_object,
        parse_int=parse_integer,
        parse_float=parse_decimal,
        parse_constant=reject_constant
    )

    validate_depth(value)

    return value


def build_request(vector):
    method = vector["method"]
    request_id = vector["id"]
    params = vector["params"]

    require(
        isinstance(method, str) and bool(method),
        "Invalid RPC method"
    )

    require(
        isinstance(request_id, str) and bool(request_id),
        "Invalid request ID"
    )

    require(
        isinstance(params, (list, dict)),
        "Invalid parameters"
    )

    return {
        "jsonrpc": "2.0",
        "id": request_id,
        "method": method,
        "params": params
    }


def validate_response(body, request_id):
    response = decode_json(body)

    require(
        isinstance(response, dict),
        "Response must be an object"
    )

    require(
        response.get("jsonrpc") == "2.0",
        "Invalid JSON-RPC version"
    )

    require(
        isinstance(response.get("id"), str),
        "Invalid response ID"
    )

    require(
        response["id"] == request_id,
        "Mismatched response ID"
    )

    has_result = "result" in response
    has_error = "error" in response

    require(
        has_result != has_error,
        "Result/error exclusivity violation"
    )

    if has_error:
        error = response["error"]

        require(
            isinstance(error, dict),
            "Invalid error object"
        )

        require(
            type(error.get("code")) is int,
            "Invalid error code"
        )

        require(
            isinstance(error.get("message"), str),
            "Invalid error message"
        )

    return response


def correlate_batch(requests, responses):
    require(bool(requests), "Empty batch")

    require(
        len(requests) <= DEFAULTS["concurrency"][
            "maximum_requests_per_batch"
        ],
        "Batch exceeds limit"
    )

    require(
        len(requests) == len(set(requests)),
        "Duplicate request IDs"
    )

    require(
        len(responses) == len(set(responses)),
        "Duplicate response IDs"
    )

    require(
        set(requests) == set(responses),
        "Missing or unexpected response IDs"
    )

    positions = {
        request_id: index
        for index, request_id in enumerate(responses)
    }

    return [positions[request_id] for request_id in requests]


READ_ONLY = {
    "getblockcount",
    "getblockchaininfo",
    "getblockhash",
    "getbalance",
    "getwalletinfo",
    "getrawtransaction",
    "estimatesmartfee"
}

MUTATIONS = {
    "getnewaddress",
    "getnewmercaweaveaddress",
    "getrawchangeaddress",
    "createwallet",
    "loadwallet",
    "walletpassphrase",
    "walletprocesspsbt",
    "importpqseed",
    "importmercaweave"
}

BROADCAST = {
    "sendrawtransaction"
}

FINANCIAL = {
    "sendtoaddress",
    "sendmany"
}


def classify_method(method):
    if method in READ_ONLY:
        return "read_only"

    if method in MUTATIONS:
        return "mutation"

    if method in BROADCAST:
        return "broadcast"

    if method in FINANCIAL:
        return "financial"

    return "unknown"


def retry_allowed(classification, failure, remaining, deadline):
    return (
        DEFAULTS["retry_policy"]["read_only_automatic_retry"]
        and classification == "read_only"
        and failure == "transient_transport"
        and remaining > 0
        and deadline
    )


def financial_outcome(submission, outcome):
    if outcome == "valid_success":
        return "RPC_SUCCESS"

    if outcome == "valid_rpc_error":
        return "RPC_ERROR"

    if outcome == "definitive_auth_rejection":
        return "DEFINITIVE_FAILURE"

    if submission == "not_sent":
        return "DEFINITIVE_FAILURE"

    return "AMBIGUOUS"


def transport_allowed(vector):
    scheme = vector["scheme"]

    if scheme == "http":
        return (
            vector.get("loopback", False)
            or vector.get("private_tunnel", False)
        )

    if scheme == "https":
        return (
            vector.get("certificate_valid", False)
            and vector.get("hostname_valid", False)
            and vector.get("tls_version") in {"1.2", "1.3"}
        )

    return False


def resource_allowed(resource, value):
    if resource == "maximum_requests_per_batch":
        limit = DEFAULTS["concurrency"][resource]
        return type(value) is int and 1 <= value <= limit

    limit = LIMITS[resource]

    return type(value) is int and 0 <= value <= limit


def expect_rejection(function):
    try:
        function()
    except (ValueError, RecursionError):
        return True

    return False


def evaluate(category, vector):
    if category == "request_valid":
        request = build_request(vector)

        encoded = json.dumps(
            request,
            ensure_ascii=False,
            allow_nan=False
        )

        return decode_json(encoded) == request

    if category == "request_invalid":
        return expect_rejection(
            lambda: build_request(vector)
        )

    if category == "response_valid":
        validate_response(vector["body"], vector["id"])
        return True

    if category == "response_invalid":
        return expect_rejection(
            lambda: validate_response(
                vector["body"], vector["id"]
            )
        )

    if category == "numeric_precision":
        value = decode_json(vector["token"])

        if type(value) is int:
            actual = str(value)
        elif isinstance(value, Decimal):
            actual = format(value, "f")
        else:
            return False

        return actual == vector["expected"]

    if category == "wallet_routing":
        endpoint = "/wallet/" + quote(
            vector["wallet"],
            safe="",
            encoding="utf-8",
            errors="strict"
        )

        return endpoint == vector["expected"]

    if category == "batch_valid":
        actual = correlate_batch(
            vector["requests"],
            vector["responses"]
        )

        return actual == vector["expected_indices"]

    if category == "batch_invalid":
        return expect_rejection(
            lambda: correlate_batch(
                vector["requests"],
                vector["responses"]
            )
        )

    if category == "retry_classification":
        classification = classify_method(vector["method"])

        allowed = retry_allowed(
            classification,
            "transient_transport",
            DEFAULTS["retry_policy"]["maximum_retries"],
            True
        )

        return (
            classification == vector["classification"]
            and allowed == vector["retry"]
        )

    if category == "retry_outcomes":
        actual = retry_allowed(
            vector["classification"],
            vector["failure"],
            vector["remaining_retries"],
            vector["deadline_remaining"]
        )

        return actual == vector["retry"]

    if category == "financial_outcomes":
        actual = financial_outcome(
            vector["submission"],
            vector["outcome"]
        )

        return actual == vector["expected"]

    if category == "transport_security":
        return transport_allowed(vector) == vector["allowed"]

    if category == "network_identity":
        ready = all(
            vector[key]
            for key in (
                "chain_matches",
                "genesis_matches",
                "capabilities_match",
                "version_compatible"
            )
        )

        return ready == vector["ready"]

    if category == "resource_boundaries":
        actual = resource_allowed(
            vector["resource"],
            vector["value"]
        )

        return actual == vector["allowed"]

    if category == "readiness_separation":
        ready = all(
            vector[key]
            for key in (
                "rpc_ready",
                "chain_synced",
                "wallet_synced",
                "recovery_complete",
                "accounting_complete"
            )
        )

        return ready == vector["financial_ready"]

    raise ValueError(f"Unknown vector category: {category}")


def run_category(category, vectors):
    global PASSED, FAILED

    category_passed = 0
    category_failed = 0

    for index, vector in enumerate(vectors, start=1):
        try:
            success = evaluate(category, vector)

            if not success:
                raise ValueError("Unexpected result")

            category_passed += 1
            PASSED += 1

        except Exception as error:
            category_failed += 1
            FAILED += 1

            print(
                f"FAIL: {category}[{index}]: "
                f"{type(error).__name__}: {error}"
            )

    print(
        f"{category:32} "
        f"passed={category_passed:3} "
        f"failed={category_failed:3}"
    )


def main():
    require(
        DEFAULTS["schema_version"] == 1,
        "Unexpected defaults schema version"
    )

    require(
        VECTORS["schema_version"] == 1,
        "Unexpected vector schema version"
    )

    require(
        DEFAULTS["core_reference"]["commit"] == REFERENCE,
        "Defaults Core reference mismatch"
    )

    require(
        VECTORS["core_reference"] == REFERENCE,
        "Vector Core reference mismatch"
    )

    require(
        DEFAULTS["specification_version"]
        == VECTORS["specification_version"],
        "Specification version mismatch"
    )

    expected_categories = {
        "request_valid",
        "request_invalid",
        "response_valid",
        "response_invalid",
        "numeric_precision",
        "wallet_routing",
        "batch_valid",
        "batch_invalid",
        "retry_classification",
        "retry_outcomes",
        "financial_outcomes",
        "transport_security",
        "network_identity",
        "resource_boundaries",
        "readiness_separation"
    }

    categories = VECTORS["categories"]

    require(
        set(categories) == expected_categories,
        "Missing or unexpected vector categories"
    )

    require(
        sum(len(vectors) for vectors in categories.values()) == 150,
        "Unexpected total vector count"
    )

    print("Mercatura SDK RPC Transport Reference Validation")
    print("=" * 64)
    print(f"Core reference: {REFERENCE}")
    print()

    for category, vectors in categories.items():
        require(
            isinstance(vectors, list) and bool(vectors),
            f"Empty or invalid category: {category}"
        )

        run_category(category, vectors)

    print("=" * 64)
    print(f"Categories covered: {len(categories)}")
    print(f"Total vectors:      {PASSED + FAILED}")
    print(f"Passed:             {PASSED}")
    print(f"Failed:             {FAILED}")

    if FAILED:
        print("RESULT: RPC TRANSPORT VECTOR VALIDATION FAILED")
        return 1

    print("RESULT: ALL RPC TRANSPORT VECTORS PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
