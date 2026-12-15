#!/usr/bin/env python3
"""Merchant architectural and reference validation."""

import hashlib
import hmac
import json
import re
import sqlite3
import subprocess
from pathlib import Path
from urllib.parse import parse_qsl, quote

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

c = load("specifications/MERCHANT_INTERFACE_DEFAULTS.json")
v = load("test-vectors/merchant-v1.json")

ref = (
    ROOT / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()

check("constants reference", c["core_reference"] == ref)
check("vectors reference", v["core_reference"] == ref)

def source(path):
    return subprocess.check_output(
        [
            "git", "-C", str(CORE), "show",
            f"{ref}:{path}"
        ],
        text=True
    )

gui = source("src/qt/guiutil.cpp")
server = source("src/qt/paymentserver.cpp")
uri_tests = source("src/qt/test/uritests.cpp")
qr_header = source("src/qt/qrimagewidget.h")
qr_source = source("src/qt/qrimagewidget.cpp")

for marker in [
    "parseBitcoinURI",
    "formatBitcoinURI",
    "mercatura:%1",
    '"amount"',
    '"label"',
    '"message"',
    '"req-"'
]:
    check("Core URI marker " + marker, marker in gui)

check(
    "Core double slash rejection",
    "'mercatura://' is not a valid URI" in server
)

for marker in [
    "req-dontexist=",
    "?dontexist=",
    "?amount=0.01",
    "?amount=0.001",
    "?amount=1.01",
    "?amount=1,000",
    "?req-message=",
    "?amount=100&amount=200"
]:
    check("Core URI test marker " + marker, marker in uri_tests)

match = re.search(
    r"MAX_URI_LENGTH\s*=\s*(\d+)",
    qr_header
)

check(
    "Core QR limit",
    bool(match) and int(match.group(1)) == 255
)

for marker in [
    "QR_ECLEVEL_L",
    "QR_MODE_8",
    "toUtf8()"
]:
    check("Core QR marker " + marker, marker in qr_source)

for key, expected in {
    "custodial": False,
    "mandatory_sdk_fee": False,
    "default_address_scheme": "STANDARD_PQ",
    "base_units_per_mca": 100,
    "minimum_invoice_base_units": 1,
    "default_invoice_lifetime_seconds": 1800,
    "default_required_confirmations": 6,
    "zero_confirmation_settlement_default": False,
    "coinbase_maturity_blocks": 100,
    "automatic_refunds": False,
    "automatic_pre_settlement_fulfillment": False,
    "dedicated_address_per_invoice": True,
    "address_reassignment_allowed": False
}.items():
    check("default " + key, c[key] == expected)

MAX_AMOUNT = int(c["maximum_amount_base_units"])

def parse_amount(text):
    if not isinstance(text, str):
        return None

    if not re.fullmatch(
        r"(0|[1-9][0-9]*)(\.[0-9]{1,2})?",
        text
    ):
        return None

    if len(text) > 19:
        return None

    whole, _, fraction = text.partition(".")

    value = (
        int(whole) * 100
        + int(fraction.ljust(2, "0") or "0")
    )

    return value if 1 <= value <= MAX_AMOUNT else None

for case in v["amounts"]:
    check(
        "exact amount " + case["text"],
        parse_amount(case["text"]) == case["expected"]
    )

def format_amount(value):
    return f"{value // 100}.{value % 100:02d}"

for value, expected in [
    (1, "0.01"),
    (10, "0.10"),
    (100, "1.00"),
    (12550, "125.50"),
    (999999999999999999, "9999999999999999.99")
]:
    check("canonical amount formatting", format_amount(value) == expected)

for case in v["expiration"]:
    expired = (
        case["now"] >= case["created"]
        + c["default_invoice_lifetime_seconds"]
    )
    check("invoice expiration", expired == case["expired"])

for case in v["totals"]:
    required = case["required"]
    received = case["received"]

    check(
        "remaining payment",
        max(0, required - received) == case["remaining"]
    )

    check(
        "excess payment",
        max(0, received - required) == case["excess"]
    )

    check(
        "payment amount threshold",
        (received >= required) == case["paid"]
    )

def eligible(case):
    threshold = c["default_required_confirmations"]

    if case["coinbase"]:
        threshold = max(
            threshold,
            c["coinbase_maturity_blocks"]
        )

    return (
        case["active"]
        and not case["conflicted"]
        and case["confirmations"] >= threshold
    )

for case in v["settlement"]:
    check(
        "settlement eligibility",
        eligible(case) == case["eligible"]
    )

# Reference reorganization model.
payment = {
    "active": True,
    "conflicted": False,
    "coinbase": False,
    "confirmations": 6
}

check("initial settlement", eligible(payment))

payment["confirmations"] = 2
check("confirmation rollback", not eligible(payment))

payment["active"] = False
payment["confirmations"] = 0
check("active chain removal", not eligible(payment))

payment["active"] = True
payment["confirmations"] = 6
check("settlement restored", eligible(payment))

recognized = set(c["uri"]["recognized_parameters"])

def parse_invoice_query(query):
    if re.search(r"%(?![0-9a-fA-F]{2})", query):
        return None

    # Preserve literal plus signs in URI query text.
    query = query.replace("+", "%2B")

    try:
        pairs = parse_qsl(
            query,
            keep_blank_values=True,
            strict_parsing=True,
            encoding="utf-8",
            errors="strict",
            max_num_fields=32
        )
    except (ValueError, UnicodeError):
        return None

    result = {}

    for name, value in pairs:
        required = name.startswith("req-")

        if required:
            name = name[4:]

        if name not in recognized:
            if required:
                return None
            continue

        if name in result:
            return None

        result[name] = value

    if parse_amount(result.get("amount")) is None:
        return None

    return result

for case in v["uri_queries"]:
    check(
        "invoice query " + case["query"],
        (parse_invoice_query(case["query"]) is not None)
        == case["valid"]
    )

encoded = quote("Order 1001 & Store", safe="")

check(
    "URI text encoding",
    encoded == "Order%201001%20%26%20Store"
)

decoded = parse_invoice_query(
    "amount=1.00&message=" + encoded
)

check(
    "URI text roundtrip",
    decoded is not None
    and decoded["message"] == "Order 1001 & Store"
)

check(
    "URI literal plus",
    parse_invoice_query(
        "amount=1.00&label=A+B"
    )["label"] == "A+B"
)

for case in v["qr_lengths"]:
    check(
        "QR profile boundary",
        (
            case["bytes"]
            <= c["uri"]["sdk_qr_profile_maximum_bytes"]
        ) == case["valid"]
    )

for case in v["refunds"]:
    actual = (
        case["authorized"]
        and 0 < case["amount"] <= case["available"]
    )

    check("refund authorization", actual == case["valid"])

# HMAC primitive known-answer test.
# This does not define the final webhook envelope.

kat = v["hmac_sha3_384"]

actual = hmac.new(
    bytes.fromhex(kat["key_hex"]),
    bytes.fromhex(kat["message_hex"]),
    hashlib.sha3_384
).hexdigest()

check(
    "HMAC-SHA3-384 known answer",
    hmac.compare_digest(actual, kat["expected_hex"])
)

check(
    "HMAC modified message rejected",
    not hmac.compare_digest(
        actual,
        hmac.new(
            bytes.fromhex(kat["key_hex"]),
            b"modified",
            hashlib.sha3_384
        ).hexdigest()
    )
)

check(
    "webhook authentication length",
    len(bytes.fromhex(actual)) == 48
)

# Actual SQLite uniqueness tests for reference accounting.
# Not production durability or multi-tenant qualification.

db = sqlite3.connect(":memory:")

db.executescript("""
CREATE TABLE invoices (
    merchant TEXT NOT NULL,
    invoice TEXT NOT NULL,
    address TEXT NOT NULL UNIQUE,
    PRIMARY KEY (merchant, invoice)
);

CREATE TABLE payments (
    genesis TEXT NOT NULL,
    txid TEXT NOT NULL,
    vout INTEGER NOT NULL,
    amount INTEGER NOT NULL,
    PRIMARY KEY (genesis, txid, vout)
);

CREATE TABLE refunds (
    merchant TEXT NOT NULL,
    operation TEXT NOT NULL,
    amount INTEGER NOT NULL,
    PRIMARY KEY (merchant, operation)
);
""")

def rejects(sql, values):
    try:
        db.execute(sql, values)
    except sqlite3.IntegrityError:
        return True
    return False

db.execute(
    "INSERT INTO invoices VALUES (?, ?, ?)",
    ("merchant-a", "invoice-1", "address-a")
)

check(
    "duplicate invoice rejected",
    rejects(
        "INSERT INTO invoices VALUES (?, ?, ?)",
        ("merchant-a", "invoice-1", "address-b")
    )
)

check(
    "address reassignment rejected",
    rejects(
        "INSERT INTO invoices VALUES (?, ?, ?)",
        ("merchant-a", "invoice-2", "address-a")
    )
)

db.execute(
    "INSERT INTO invoices VALUES (?, ?, ?)",
    ("merchant-b", "invoice-1", "address-b")
)

check(
    "merchant-scoped invoice identity",
    db.execute(
        "SELECT COUNT(*) FROM invoices"
    ).fetchone()[0] == 2
)

db.execute(
    "INSERT INTO payments VALUES (?, ?, ?, ?)",
    ("genesis-a", "tx-a", 0, 100)
)

check(
    "duplicate payment rejected",
    rejects(
        "INSERT INTO payments VALUES (?, ?, ?, ?)",
        ("genesis-a", "tx-a", 0, 100)
    )
)

check(
    "conflicting duplicate amount rejected",
    rejects(
        "INSERT INTO payments VALUES (?, ?, ?, ?)",
        ("genesis-a", "tx-a", 0, 200)
    )
)

db.execute(
    "INSERT INTO payments VALUES (?, ?, ?, ?)",
    ("genesis-a", "tx-a", 1, 50)
)

check(
    "distinct output accounting",
    db.execute(
        "SELECT SUM(amount) FROM payments"
    ).fetchone()[0] == 150
)

db.execute(
    "INSERT INTO refunds VALUES (?, ?, ?)",
    ("merchant-a", "refund-1", 25)
)

check(
    "duplicate refund rejected",
    rejects(
        "INSERT INTO refunds VALUES (?, ?, ?)",
        ("merchant-a", "refund-1", 25)
    )
)

check(
    "conflicting refund rejected",
    rejects(
        "INSERT INTO refunds VALUES (?, ?, ?)",
        ("merchant-a", "refund-1", 50)
    )
)

db.commit()
db.close()

for name in [
    "merchant-invoice.schema.json",
    "merchant-payment.schema.json"
]:
    schema = load("schemas/" + name)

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
    "webhook HTTPS",
    c["webhook"]["transport"] == "HTTPS"
)

check(
    "webhook dedicated secret",
    c["webhook"]["dedicated_secret"] is True
)

check(
    "webhook replay protection required",
    c["webhook"]["replay_protection_required"] is True
)

check(
    "no exactly-once claim",
    c["webhook"]["exactly_once_guaranteed"] is False
)

check(
    "webhook redirects disabled",
    c["webhook"]["automatic_redirects"] is False
)

print("Merchant reference validation")
print(f"Passed: {passed}")
print(f"Failed: {failed}")

raise SystemExit(1 if failed else 0)
