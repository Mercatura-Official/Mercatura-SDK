# Package amounts

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="rpcunits"></a>

## RPCUnits

RPCUnits decodes an exact JSON number token, including bounded exponents. It
rejects fractional base units, NaN, infinity and binary floating-point inputs.

```go
// RPCUnits decodes an exact JSON number token, including bounded exponents. It
// rejects fractional base units, NaN, infinity and binary floating-point inputs.
func RPCUnits(token string, decimals uint8, signed bool) (int64, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount"></a>

## Amount

Amount is an immutable nonnegative base-unit amount. Its zero value is zero.

```go
type Amount struct{ units int64 }
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="new"></a>

## New

New constructs an individual amount from exact base units.

```go
// New constructs an individual amount from exact base units.
func New(units int64) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="parse"></a>

## Parse

Parse interprets canonical MCA text with at most two decimal places.

```go
// Parse interprets canonical MCA text with at most two decimal places.
func Parse(text string) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="fromrpc"></a>

## FromRPC

FromRPC interprets an exact MCA JSON number token without floating point.

```go
// FromRPC interprets an exact MCA JSON number token without floating point.
func FromRPC(token string) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-units"></a>

## Amount.Units

```go
func (a Amount) Units() int64
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-string"></a>

## Amount.String

```go
func (a Amount) String() string
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-marshaljson"></a>

## Amount.MarshalJSON

MarshalJSON emits a canonical base-unit decimal string, not an MCA number.

```go
// MarshalJSON emits a canonical base-unit decimal string, not an MCA number.
func (a Amount) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-unmarshaljson"></a>

## *Amount.UnmarshalJSON

```go
func (a *Amount) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-add"></a>

## Amount.Add

```go
func (a Amount) Add(b Amount) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-subtract"></a>

## Amount.Subtract

```go
func (a Amount) Subtract(b Amount) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-multiply"></a>

## Amount.Multiply

```go
func (a Amount) Multiply(n int64) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="amount-compare"></a>

## Amount.Compare

```go
func (a Amount) Compare(b Amount) int
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount"></a>

## SignedAmount

SignedAmount represents explicitly signed accounting changes, bounded by MaxMoney.
It cannot be passed to APIs requiring a nonnegative payment Amount.

```go
type SignedAmount struct{ units int64 }
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="newsigned"></a>

## NewSigned

```go
func NewSigned(units int64) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="parsesigned"></a>

## ParseSigned

```go
func ParseSigned(text string) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedfromrpc"></a>

## SignedFromRPC

```go
func SignedFromRPC(token string) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-units"></a>

## SignedAmount.Units

```go
func (a SignedAmount) Units() int64
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-string"></a>

## SignedAmount.String

```go
func (a SignedAmount) String() string
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-marshaljson"></a>

## SignedAmount.MarshalJSON

```go
func (a SignedAmount) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-unmarshaljson"></a>

## *SignedAmount.UnmarshalJSON

```go
func (a *SignedAmount) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-add"></a>

## SignedAmount.Add

```go
func (a SignedAmount) Add(b SignedAmount) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-subtract"></a>

## SignedAmount.Subtract

```go
func (a SignedAmount) Subtract(b SignedAmount) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-multiply"></a>

## SignedAmount.Multiply

```go
func (a SignedAmount) Multiply(n int64) (SignedAmount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="signedamount-compare"></a>

## SignedAmount.Compare

```go
func (a SignedAmount) Compare(b SignedAmount) int
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="checkedtotal"></a>

## CheckedTotal

CheckedTotal bounds processing for one operation, retaining individual validity.

```go
// CheckedTotal bounds processing for one operation, retaining individual validity.
func CheckedTotal(values []Amount, limit int) (Amount, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="aggregate"></a>

## Aggregate

Aggregate is an immutable bounded historical aggregate that may exceed MaxMoney.
Its zero value is zero; String and BigInt never expose mutable internal state.

```go
type Aggregate struct{ decimal string }
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="aggregate-string"></a>

## Aggregate.String

```go
func (a Aggregate) String() string
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="aggregate-bigint"></a>

## Aggregate.BigInt

```go
func (a Aggregate) BigInt() *big.Int
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="aggregate-marshaljson"></a>

## Aggregate.MarshalJSON

```go
func (a Aggregate) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="historicaltotal"></a>

## HistoricalTotal

HistoricalTotal bounds each batch and its exact digit size, not lifetime history.

```go
// HistoricalTotal bounds each batch and its exact digit size, not lifetime history.
func HistoricalTotal(values []string, maxEntries, maxDigits int) (Aggregate, error)
```

[Source](../../../sdk/go/amounts/amounts.go)

<a id="maxmoney"></a>

## MaxMoney

MaxMoney bounds individual amounts and transaction totals, not lifetime supply.

```go
const MaxMoney int64 = 999999999999999999
```

[Source](../../../sdk/go/amounts/constants.go)

<a id="feerate"></a>

## FeeRate

FeeRate is an exact reduced fraction of base units per fee-accounting byte.
Its zero value is invalid: use NewFeeRate, including for a zero fee rate.

```go
type FeeRate struct{ numerator, denominator int64 }
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="newfeerate"></a>

## NewFeeRate

```go
func NewFeeRate(numerator, denominator int64) (FeeRate, error)
```

[Source](../../../sdk/go/amounts/fees.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="feerate-valid"></a>

## FeeRate.Valid

```go
func (r FeeRate) Valid() bool
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feerate-numerator"></a>

## FeeRate.Numerator

```go
func (r FeeRate) Numerator() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feerate-denominator"></a>

## FeeRate.Denominator

```go
func (r FeeRate) Denominator() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feerate-compare"></a>

## FeeRate.Compare

```go
func (r FeeRate) Compare(b FeeRate) (int, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feerate-fee"></a>

## FeeRate.Fee

Fee rounds positive fractional base units upward using a wide intermediate.

```go
// Fee rounds positive fractional base units upward using a wide intermediate.
func (r FeeRate) Fee(size int64) (Amount, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="maxfeeratefromrpc"></a>

## MaxFeeRateFromRPC

```go
func MaxFeeRateFromRPC(token string) (FeeRate, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="walletfeeratefromrpc"></a>

## WalletFeeRateFromRPC

```go
func WalletFeeRateFromRPC(token string) (FeeRate, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize"></a>

## FeeSize

FeeSize preserves distinct serialized, stripped, weight and policy fee sizes.
Zero is a valid empty measurement, not proof of transaction validity.

```go
type FeeSize struct{ serialized, stripped, sigopCost, bytesPerSigop int64 }
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="newfeesize"></a>

## NewFeeSize

```go
func NewFeeSize(serialized, stripped, sigopCost, bytesPerSigop int64) (FeeSize, error)
```

[Source](../../../sdk/go/amounts/fees.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="feesize-serialized"></a>

## FeeSize.Serialized

```go
func (s FeeSize) Serialized() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-stripped"></a>

## FeeSize.Stripped

```go
func (s FeeSize) Stripped() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-sigopcost"></a>

## FeeSize.SigopCost

```go
func (s FeeSize) SigopCost() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-bytespersigop"></a>

## FeeSize.BytesPerSigop

```go
func (s FeeSize) BytesPerSigop() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-weight"></a>

## FeeSize.Weight

```go
func (s FeeSize) Weight() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-virtual"></a>

## FeeSize.Virtual

```go
func (s FeeSize) Virtual() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feesize-effective"></a>

## FeeSize.Effective

```go
func (s FeeSize) Effective() int64
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="authorizationwitnesssize"></a>

## AuthorizationWitnessSize

```go
func AuthorizationWitnessSize(pq, groups, grouped int64) (int64, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="authorizationcost"></a>

## AuthorizationCost

```go
func AuthorizationCost(pq, groups, grouped int64) (int64, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="inputamount"></a>

## InputAmount

InputAmount associates verified previous-output value with a permanent input ID.

```go
type InputAmount struct {
	Outpoint string
	Amount   Amount
}
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="balance"></a>

## Balance

Balance's private fields ensure input = output + fee. Its zero value is zero.

```go
type Balance struct{ inputTotal, outputTotal, fee Amount }
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="balance-inputtotal"></a>

## Balance.InputTotal

```go
func (b Balance) InputTotal() Amount
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="balance-outputtotal"></a>

## Balance.OutputTotal

```go
func (b Balance) OutputTotal() Amount
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="balance-fee"></a>

## Balance.Fee

```go
func (b Balance) Fee() Amount
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="newbalance"></a>

## NewBalance

```go
func NewBalance(input, output, fee Amount) (Balance, error)
```

[Source](../../../sdk/go/amounts/fees.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="transactionbalance"></a>

## TransactionBalance

```go
func TransactionBalance(inputs []InputAmount, outputs []Amount) (Balance, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feequote"></a>

## FeeQuote

FeeQuote explicitly separates preliminary estimates from measured final fees.

```go
type FeeQuote struct {
	rate      FeeRate
	size      FeeSize
	estimated bool
}
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="newfeequote"></a>

## NewFeeQuote

```go
func NewFeeQuote(rate FeeRate, size FeeSize, estimated bool) (FeeQuote, error)
```

[Source](../../../sdk/go/amounts/fees.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="feequote-fee"></a>

## FeeQuote.Fee

```go
func (q FeeQuote) Fee() (Amount, error)
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feequote-estimated"></a>

## FeeQuote.Estimated

```go
func (q FeeQuote) Estimated() bool
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feequote-rate"></a>

## FeeQuote.Rate

```go
func (q FeeQuote) Rate() FeeRate
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feequote-size"></a>

## FeeQuote.Size

```go
func (q FeeQuote) Size() FeeSize
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feelimits"></a>

## FeeLimits

FeeLimits requires explicit maximum absolute fee and maximum exact fee rate.
Its zero value fails closed. Limits never authorize spending on their own.

```go
type FeeLimits struct {
	maximumFee  Amount
	maximumRate FeeRate
}
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="newfeelimits"></a>

## NewFeeLimits

```go
func NewFeeLimits(maximumFee Amount, maximumRate FeeRate) (FeeLimits, error)
```

[Source](../../../sdk/go/amounts/fees.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="feelimits-validate"></a>

## FeeLimits.Validate

```go
func (l FeeLimits) Validate(fee Amount, size int64) error
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feelimits-maximumfee"></a>

## FeeLimits.MaximumFee

MaximumFee and MaximumRate return immutable copies of explicit spending limits.

```go
// MaximumFee and MaximumRate return immutable copies of explicit spending limits.
func (l FeeLimits) MaximumFee() Amount
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feelimits-maximumrate"></a>

## FeeLimits.MaximumRate

```go
func (l FeeLimits) MaximumRate() FeeRate
```

[Source](../../../sdk/go/amounts/fees.go)

<a id="feelimits-valid"></a>

## FeeLimits.Valid

```go
func (l FeeLimits) Valid() bool
```

[Source](../../../sdk/go/amounts/fees.go)
