#!/usr/bin/env python3

import json
import re
from decimal import Decimal, localcontext
from fractions import Fraction
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = json.loads(
    (ROOT / "test-vectors/monetary-v1.json").read_text()
)

MAX_MONEY = 999999999999999999
INT32_MAX = 2147483647

passed = 0
failed = 0
covered = set()

STRICT = re.compile(
    r"(?:0|[1-9][0-9]*)(?:\.[0-9]{1,2})?"
)

RPC = re.compile(
    r"-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?"
    r"(?:[eE][+-]?[0-9]+)?"
)


def require(condition):
    if not condition:
        raise ValueError("Validation rejected")


def money(value, signed=False):
    lower = -MAX_MONEY if signed else 0
    require(lower <= value <= MAX_MONEY)
    return value


def strict_amount(value, signed=False):
    require(isinstance(value, str))
    require(len(value) <= 20)

    negative = value.startswith("-")

    if negative:
        require(signed)
        value = value[1:]

    require(STRICT.fullmatch(value) is not None)

    whole, _, fraction = value.partition(".")
    units = int(whole) * 100
    units += int(fraction.ljust(2, "0"))

    if negative:
        units = -units

    return money(units, signed)


def rpc_amount(value, decimals=2, signed=False):
    require(isinstance(value, str))
    require(len(value) <= 256)
    require(RPC.fullmatch(value) is not None)

    with localcontext() as ctx:
        ctx.prec = 512

        amount = Decimal(value)
        require(amount.is_finite())

        exponent = amount.as_tuple().exponent
        require(-512 <= exponent <= 512)

        scaled = amount.scaleb(decimals)

        require(scaled == scaled.to_integral_value())

        lower = -MAX_MONEY if signed else 0
        require(lower <= scaled <= MAX_MONEY)

        return int(scaled)


def canonical_format(value):
    value = money(int(value), signed=True)
    whole, fraction = divmod(abs(value), 100)
    sign = "-" if value < 0 else ""
    return f"{sign}{whole}.{fraction:02d}"


def fee_calculation(numerator, denominator, size):
    numerator = money(int(numerator))

    require(1 <= denominator <= INT32_MAX)
    require(0 <= size <= INT32_MAX)

    exact = Fraction(numerator * size, denominator)

    result = -(-exact.numerator // exact.denominator)

    return money(result)


def compare_rates(n1, d1, n2, d2):
    money(int(n1))
    money(int(n2))

    require(1 <= d1 <= INT32_MAX)
    require(1 <= d2 <= INT32_MAX)

    first = Fraction(int(n1), d1)
    second = Fraction(int(n2), d2)

    return (first > second) - (first < second)


def effective_fee_size(size, cost, bytes_per_sigop):
    require(size >= 0)
    require(cost >= 0)
    require(bytes_per_sigop >= 0)

    weight = max(
        4 * size,
        cost * bytes_per_sigop
    )

    return (weight + 3) // 4


def authorization_witness_size(pq, groups, grouped):
    require(pq >= 0)
    require(0 <= groups <= 256)
    require(0 <= grouped <= 4096)
    require(groups <= grouped)
    require(grouped <= groups * 1024)

    return (
        pq * 5268
        + groups * 5301
        + (grouped - groups) * 39
    )


def authorization_cost(pq, groups, grouped):
    authorization_witness_size(pq, groups, grouped)
    return 4 * pq + 4 * groups + grouped


def checked_total(values):
    total = 0

    for value in values:
        total = money(total + money(int(value)))

    return total


def transaction_balance(inputs, outputs):
    require(bool(inputs))
    require(bool(outputs))

    input_total = checked_total(inputs)
    output_total = checked_total(outputs)

    return money(input_total - output_total)


def checked_addition(a, b):
    return money(money(int(a)) + money(int(b)))


def checked_subtraction(a, b):
    return money(money(int(a)) - money(int(b)))


def rpc_maxfeerate(value):
    units = rpc_amount(value)
    require(units < 100)
    return units


def rpc_wallet_fee_rate(value):
    return rpc_amount(value, decimals=3)


def record(name, index, success, detail=""):
    global passed, failed

    if success:
        passed += 1
    else:
        failed += 1
        print(f"FAIL: {name}[{index}] {detail}")


def valid_cases(name, function):
    covered.add(name)
    start = passed

    for index, row in enumerate(DATA[name]):
        args = row[:-1]
        expected = str(row[-1])

        try:
            actual = str(function(*args))

            record(
                name,
                index,
                actual == expected,
                f"expected={expected} actual={actual}"
            )

        except Exception as exc:
            record(name, index, False, repr(exc))

    print(f"{name:38s} {passed-start}/{len(DATA[name])}")


def invalid_cases(name, function):
    covered.add(name)
    start = passed

    for index, row in enumerate(DATA[name]):
        args = row if isinstance(row, list) else [row]

        try:
            result = function(*args)

        except ValueError:
            record(name, index, True)

        except Exception as exc:
            record(name, index, False, repr(exc))

        else:
            record(
                name,
                index,
                False,
                f"unexpected acceptance: {result}"
            )

    print(f"{name:38s} {passed-start}/{len(DATA[name])}")


def main():
    assert DATA["schema_version"] == 1
    assert int(DATA["constants"]["max_money"]) == MAX_MONEY
    assert DATA["constants"]["base_units_per_mca"] == 100
    assert DATA["constants"]["decimal_places"] == 2
    assert DATA["constants"]["int32_max"] == INT32_MAX

    protocol = json.loads(
        (ROOT / "specifications/PROTOCOL_CONSTANTS.json").read_text()
    )

    assert int(
        protocol["currency"]["max_money_base_units"]
    ) == MAX_MONEY

    reference = (
        ROOT / "specifications/CORE_REFERENCE_COMMIT"
    ).read_text().strip()

    assert DATA["core_commit"] == reference

    print("Mercatura SDK Monetary Reference Validator")
    print("=" * 52)

    valid_cases("strict_amount_valid", strict_amount)
    invalid_cases("strict_amount_invalid", strict_amount)

    valid_cases(
        "signed_amount_valid",
        lambda value: strict_amount(value, signed=True)
    )

    invalid_cases(
        "signed_amount_invalid",
        lambda value: strict_amount(value, signed=True)
    )

    valid_cases("canonical_format", canonical_format)

    valid_cases("rpc_payment_amount_valid", rpc_amount)
    invalid_cases("rpc_payment_amount_invalid", rpc_amount)

    valid_cases("fee_calculation", fee_calculation)
    invalid_cases("fee_calculation_invalid", fee_calculation)

    valid_cases("fee_rate_comparison", compare_rates)
    valid_cases("effective_fee_size", effective_fee_size)

    valid_cases(
        "authorization_witness_size",
        authorization_witness_size
    )

    valid_cases(
        "authorization_verification_cost",
        authorization_cost
    )

    valid_cases(
        "transaction_balance_valid",
        transaction_balance
    )

    invalid_cases(
        "transaction_balance_invalid",
        transaction_balance
    )

    valid_cases("checked_addition_valid", checked_addition)
    invalid_cases("checked_addition_invalid", checked_addition)

    valid_cases("checked_subtraction_valid", checked_subtraction)
    invalid_cases("checked_subtraction_invalid", checked_subtraction)

    valid_cases("rpc_maxfeerate_valid", rpc_maxfeerate)
    invalid_cases("rpc_maxfeerate_invalid", rpc_maxfeerate)

    valid_cases("rpc_wallet_fee_rate_valid", rpc_wallet_fee_rate)
    invalid_cases("rpc_wallet_fee_rate_invalid", rpc_wallet_fee_rate)

    expected_categories = {
        key for key, value in DATA.items()
        if isinstance(value, list)
    }

    assert covered == expected_categories

    expected_total = sum(
        len(DATA[key]) for key in expected_categories
    )

    assert passed + failed == expected_total

    print("=" * 52)
    print(f"Categories covered: {len(covered)}")
    print(f"Total vectors:      {expected_total}")
    print(f"Passed:             {passed}")
    print(f"Failed:             {failed}")

    if failed:
        print("RESULT: FAILED")
        return 1

    print("RESULT: ALL MONETARY VECTORS PASSED")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
