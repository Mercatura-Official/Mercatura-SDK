# Mercatura SDK Monetary Arithmetic Specification

Version: 1.0
Status: Approved design
Core reference: v1.0.4
Core commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

## 1. Purpose

This specification defines the authoritative monetary arithmetic,
decimal representation, fee calculation and financial safety
requirements for the Mercatura SDK.

It applies to the native library, Python SDK, TypeScript SDK,
Go SDK and all wallet, exchange and merchant integrations.

Mercatura Core remains authoritative for consensus and live
network policy.

## 2. Monetary constants

- Currency: Mercatura (MCA).
- Base units per MCA: 100.
- Decimal places: 2.
- Smallest payment unit: 0.01 MCA.
- Protocol monetary representation: signed 64-bit integer.
- MAX_MONEY: 999999999999999999 base units.
- Maximum protocol amount: 9999999999999999.99 MCA.
- Fixed aggregate supply cap: none.

MAX_MONEY is a monetary validation boundary, not an aggregate
currency supply cap.

Shared constants are maintained in PROTOCOL_CONSTANTS.json.

## 3. Monetary types

The SDK defines distinct monetary concepts:

- Amount: nonnegative monetary value.
- SignedAmount: signed monetary adjustment.
- FeeRate: exact rational transaction fee rate.
- FeeSize: effective transaction fee size.
- Balance: checked monetary aggregation.
- FeeQuote: estimated fee and calculation metadata.

Transaction fees are nonnegative monetary amounts.

Historical accounting aggregates are distinct from individual
protocol monetary amounts and may use arbitrary precision.

Implicit conversion between monetary units is prohibited.

## 4. Language representations

- Native C/C++: checked int64_t.
- Python: integer with explicit range validation.
- TypeScript: bigint with explicit range validation.
- Go: checked int64.
- Shared JSON monetary integers: decimal strings.

Intermediate arithmetic may use wider representations.

Floating-point monetary arithmetic is prohibited.

Application monetary APIs reject floating-point values,
booleans, null and implicit numerical coercion.

## 5. Monetary ranges

Amount and transaction fees:
    0 <= value <= MAX_MONEY

SignedAmount:
    -MAX_MONEY <= value <= MAX_MONEY

Transaction input and output totals:
    0 <= total <= MAX_MONEY

Historical accounting totals are not restricted by MAX_MONEY,
but must use exact arithmetic and explicit resource limits.

Conversion into a protocol-facing monetary type requires
destination range validation.

## 6. Strict application decimal parsing

Application amount parsers accept ASCII decimal strings with:

- At least one whole-number digit.
- No unnecessary leading zeros.
- An optional decimal point followed by one or two digits.
- No whitespace.
- No thousands separators.
- No scientific notation.
- No leading plus sign.
- No fractional base units.

Negative values are rejected by Amount.

SignedAmount additionally permits a leading minus sign.

Negative zero is normalized to zero in signed parsing.

Examples:

    1       -> 100 base units
    1.2     -> 120 base units
    1.23    -> 123 base units
    0.01    -> 1 base unit

The strict parser rejects 1.2300, 0.001, 01.00, .50 and 1e2.

Input lengths must be bounded before numerical conversion.

## 7. Canonical monetary formatting

Canonical monetary formatting always produces exactly two
decimal places.

Examples:

    0       -> 0.00
    1       -> 0.01
    100     -> 1.00
    12550   -> 125.50
    -12550  -> -125.50

Formatting does not use localization, thousands separators
or scientific notation.

Negative zero is never emitted.

## 8. RPC monetary decoding

RPC monetary decoding is separate from strict application
decimal parsing.

Core-compatible RPC decoding supports exact decimal values
and scientific notation where permitted by the RPC schema.

Additional trailing fractional zeros may be accepted when
the value remains exactly representable in base units.

Fractional base units must be rejected.

RPC field-specific signedness, precision and monetary ranges
must be enforced.

The implementation must preserve the original numeric value
without passing through binary floating point.

Recommended decoding mechanisms:

- Python: Decimal or original numeric tokens.
- TypeScript: lossless JSON numeric-token parsing.
- Go: json.Number or original numeric tokens.
- Native: checked decimal-text conversion.

Outgoing RPC requests use exact decimal strings where
supported or exact JSON numeric tokens where required.

Input length and exponent processing must be bounded.

RPC parser resource limits must be documented and tested.

## 9. Exact rational fee rates

FeeRate consists of:

- Numerator: fee in base units.
- Denominator: effective fee size in bytes.

Numerator range:
    0 <= numerator <= MAX_MONEY

Denominator range:
    1 <= denominator <= INT32_MAX

A zero numerator represents a valid zero fee rate.

Negative fee rates are not supported by the public
transaction fee calculation API.

Signed internal Core policy values are handled separately.

Fee rates must preserve exact fractional precision.

Equivalent rational rates compare by mathematical value,
not by the structural equality of their representations.

## 10. Fee-rate units

Supported fee-rate units include:

- MCA per 1000 effective fee bytes.
- Base units per 1000 effective fee bytes.
- Base units per effective fee byte.

One fee kilobyte equals 1000 bytes.

Examples:

    0.01 MCA/kvB = 1 cent/kvB = 0.001 cent/vB
    1.00 MCA/kvB = 100 cents/kvB = 0.100 cent/vB

Conversions must preserve exact values unless an explicit
and appropriate rounding policy is authorized.

## 11. Fee calculation

For a nonnegative rational fee rate N/D and effective
fee size S:

    fee = ceil(N * S / D)

The calculation must use exact integer arithmetic.

The final result must satisfy the transaction monetary range.

Zero fee size produces zero calculated fee, but does not
establish that a transaction is valid.

At a rate of 1 base unit per 1000 bytes:

    1 byte     -> 1 base unit
    999 bytes  -> 1 base unit
    1000 bytes -> 1 base unit
    1001 bytes -> 2 base units
    2000 bytes -> 2 base units
    2001 bytes -> 3 base units

Positive fractional fees are rounded upward.

## 12. RPC-specific fee-rate handling

RPC fee-rate parameters must use method-specific conversion.

The audited ParseFeeRate helper accepts MCA/kvB and rejects
values greater than or equal to 1 MCA/kvB.

This restriction applies to its audited maxfeerate call
sites and is not a universal SDK fee-rate limit.

Wallet fee_rate uses base units/vB with three-decimal
precision through its separate parsing path.

Parameter conversion does not establish complete RPC
acceptance or wallet policy compliance.

Zero-value semantics must be handled individually for
each RPC method.

Live fee estimates, minimum relay fees and mempool minimum
fees must be obtained from Core where applicable.

## 13. Transaction measurements

The SDK distinguishes:

- Complete serialized size.
- Stripped serialized size.
- Transaction weight.
- Virtual size.
- Effective fee size.
- Verification cost.

These measurements are not interchangeable.

Conventional transaction weight is:

    weight = 3 * stripped_size + serialized_size

Conventional virtual size and policy-adjusted virtual size
must be explicitly distinguished where applicable.

## 14. Mercatura effective fee size

Mercatura does not discount witness bytes for fee accounting.

The audited fee-weight calculation is:

    fee_weight = max(
        4 * serialized_size,
        sigop_cost * bytes_per_sigop
    )

Effective fee size is:

    fee_size = ceil(fee_weight / 4)

The current default bytes_per_sigop is 20.

Applicable live policy values must be respected.

Sigop cost and authorization verification accounting must
not be assumed interchangeable without Core parity checks.

## 15. Authorization size estimation

Standard PQ witness stack:

    5268 serialized bytes per input

MercaWeave anchor witness stack:

    5301 serialized bytes per group

MercaWeave member witness stack:

    39 serialized bytes per non-anchor member

For P Standard PQ inputs, G MercaWeave groups and
M total MercaWeave inputs:

    witness_size =
        5268 * P
        + 5301 * G
        + 39 * (M - G)

The formula excludes the transaction body and shared
serialization overhead.

Actual transaction estimation must account for CompactSize
boundaries, inputs, outputs, scripts, change and all
applicable serialization overhead.

MercaWeave grouping must reflect actual key ownership and
group eligibility.

## 16. Authorization verification accounting

Standard PQ verification cost:

    4 * standard_pq_inputs

MercaWeave verification cost:

    4 * groups + grouped_inputs

Mixed native authorization cost is the sum of the
applicable Standard PQ and MercaWeave costs.

These are verification accounting units, not execution
time measurements.

Actual consensus and policy integration must be validated
against the pinned Core implementation.

## 17. Fee estimation lifecycle

The SDK distinguishes:

1. Preliminary estimation before funding.
2. Updated estimation after input and change selection.
3. Actual measurement after signing.
4. Final policy and financial validation before broadcast.

Estimated fees must never be presented as actual fees.

Actual fees are calculated using verified previous-output
amounts and final transaction output amounts.

Missing or unverified previous-output information prevents
final financial validation.

## 18. Transaction financial invariants

For ordinary funded transactions:

    0 <= output_total <= input_total <= MAX_MONEY

    actual_fee = input_total - output_total

    input_total = output_total + actual_fee

The SDK rejects:

- Duplicate input outpoints.
- Missing previous-output information.
- Negative transaction amounts.
- Excessive monetary values.
- Excessive input or output totals.
- Outputs exceeding available input value.

Coinbase transactions are handled separately using
authoritative Core emission rules.

## 19. Checked arithmetic

All monetary arithmetic must validate its operands and
results before returning them.

Addition and subtraction require range checks.

Multiplication and fee evaluation require sufficiently
wide intermediate arithmetic.

Division by zero is prohibited.

Implicit truncation and silent precision loss are prohibited.

Implementation requirements:

- Python: arbitrary precision with explicit final bounds.
- TypeScript: bigint with explicit final bounds.
- Go: checked integers and math/big where necessary.
- Native: checked integers and portable wide arithmetic.

Native correctness must not depend exclusively on
compiler-specific 128-bit integer support.

## 20. Financial safety policy

Spending operations require an effective financial policy.

Mandatory configured protections:

- Maximum absolute transaction fee.
- Maximum transaction fee rate.

Application-configurable protections:

- Maximum individual payment amount.
- Maximum batch withdrawal total.
- Other application-specific spending limits.

Automatic fee escalation is disabled unless authorized.

Authorized limits must be enforced before signing and
again against the final signed transaction.

No automatic operation may bypass financial safety limits.

## 21. Spending safety gates

The normal spending workflow is:

1. Validate the payment request.
2. Validate funding and previous outputs.
3. Validate estimated fees and spending limits.
4. Sign the authorized transaction.
5. Validate final transaction contents and actual fees.
6. Check network identity and applicable Core policy.
7. Broadcast and reconcile the submission result.

Offline construction and signing may be performed without
a live Core connection, but must not claim network or
mempool acceptance.

Failed safety gates prevent automatic progression.

Mempool acceptance does not guarantee later confirmation.

Ambiguous financial submissions must not be automatically
retried as new payments.

## 22. Financial error categories

Shared financial error categories include:

- INVALID_AMOUNT
- AMOUNT_OUT_OF_RANGE
- PRECISION_LOSS
- ARITHMETIC_OVERFLOW
- INVALID_FEE_RATE
- FEE_LIMIT_EXCEEDED
- INSUFFICIENT_FUNDS
- MISSING_PREVOUT
- DUPLICATE_INPUT
- INVALID_TRANSACTION_BALANCE
- SPENDING_LIMIT_EXCEEDED
- AMBIGUOUS_BROADCAST

Numeric error identifiers and detailed error structures
are assigned by the shared SDK error specification.

Financial operations fail closed.

An error must not silently become a zero amount, zero fee,
successful payment or partially validated transaction.

## 23. Permanent regression vectors

Shared monetary vectors:

    test-vectors/monetary-v1.json

Independent mathematical reference validator:

    scripts/sdk_monetary_validate.py

Initial qualification:

- Vector schema version: 1.
- Categories: 23.
- Total vectors: 183.
- Passed: 183.
- Failed: 0.

Every supported SDK language must eventually execute
the applicable shared monetary regression vectors.

Additional vectors must be added when new monetary bugs,
boundary conditions or compatibility differences are found.

## 24. Qualification limitations

The initial reference validator establishes mathematical
consistency for the supplied monetary vectors.

It does not establish:

- Complete executable Core parser parity.
- Complete RPC parameter acceptance.
- Production SDK implementation correctness.
- Exact signed transaction serialization parity.
- Complete consensus verification accounting parity.
- Cross-language compatibility.
- Complete financial security enforcement.

The bounded reference RPC parser is not a complete
reimplementation of the Core RPC parser.

The initial vectors are not exhaustive security tests.

These outstanding qualifications must be addressed during
implementation and release compatibility testing.

## 25. Release compatibility

Every applicable Core and SDK release must include the
mandatory joint compatibility audit.

Changes affecting monetary representation, fee policy,
transaction serialization, authorization accounting,
RPC parameters or financial safety must be reviewed.

Shared constants, specifications and vectors must remain
consistent with the pinned compatible Core version.

No untested implementation may be described as qualified.

See CORE_SDK_RELEASE_POLICY.md and COMPATIBILITY_MATRIX.md.
