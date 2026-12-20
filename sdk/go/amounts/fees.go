// SPDX-License-Identifier: MIT
package amounts

import (
	sdkerrors "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"math/big"
)

func count(n int64) error {
	if n < 0 || n > maxCount {
		return rangeError()
	}
	return nil
}

// FeeRate is an exact reduced fraction of base units per fee-accounting byte.
// Its zero value is invalid: use NewFeeRate, including for a zero fee rate.
type FeeRate struct{ numerator, denominator int64 }

func NewFeeRate(numerator, denominator int64) (FeeRate, error) {
	if checked(numerator, false) != nil || denominator < 1 || denominator > maxCount {
		return FeeRate{}, rangeError()
	}
	g := new(big.Int).GCD(nil, nil, big.NewInt(numerator), big.NewInt(denominator)).Int64()
	return FeeRate{numerator / g, denominator / g}, nil
}
func (r FeeRate) Valid() bool {
	return r.numerator >= 0 && r.numerator <= MaxMoney && r.denominator > 0 && r.denominator <= maxCount
}
func (r FeeRate) Numerator() int64   { return r.numerator }
func (r FeeRate) Denominator() int64 { return r.denominator }
func (r FeeRate) Compare(b FeeRate) (int, error) {
	if !r.Valid() || !b.Valid() {
		return 0, rangeError()
	}
	a := new(big.Int).Mul(big.NewInt(r.numerator), big.NewInt(b.denominator))
	v := new(big.Int).Mul(big.NewInt(b.numerator), big.NewInt(r.denominator))
	return a.Cmp(v), nil
}

// Fee rounds positive fractional base units upward using a wide intermediate.
func (r FeeRate) Fee(size int64) (Amount, error) {
	if !r.Valid() || count(size) != nil {
		return Amount{}, rangeError()
	}
	n := new(big.Int).Mul(big.NewInt(r.numerator), big.NewInt(size))
	n.Add(n, big.NewInt(r.denominator-1))
	n.Quo(n, big.NewInt(r.denominator))
	if !n.IsInt64() {
		return Amount{}, rangeError()
	}
	return New(n.Int64())
}
func MaxFeeRateFromRPC(token string) (FeeRate, error) {
	n, e := RPCUnits(token, 2, false)
	if e != nil {
		return FeeRate{}, e
	}
	if n >= 100 {
		return FeeRate{}, failure.New(sdkerrors.INVALID_FEE_RATE)
	}
	return NewFeeRate(n, 1000)
}
func WalletFeeRateFromRPC(token string) (FeeRate, error) {
	n, e := RPCUnits(token, 3, false)
	if e != nil {
		return FeeRate{}, e
	}
	return NewFeeRate(n, 1000)
}

// FeeSize preserves distinct serialized, stripped, weight and policy fee sizes.
// Zero is a valid empty measurement, not proof of transaction validity.
type FeeSize struct{ serialized, stripped, sigopCost, bytesPerSigop int64 }

func NewFeeSize(serialized, stripped, sigopCost, bytesPerSigop int64) (FeeSize, error) {
	for _, n := range []int64{serialized, stripped, sigopCost, bytesPerSigop} {
		if count(n) != nil {
			return FeeSize{}, rangeError()
		}
	}
	if stripped > serialized {
		return FeeSize{}, rangeError()
	}
	return FeeSize{serialized, stripped, sigopCost, bytesPerSigop}, nil
}
func (s FeeSize) Serialized() int64    { return s.serialized }
func (s FeeSize) Stripped() int64      { return s.stripped }
func (s FeeSize) SigopCost() int64     { return s.sigopCost }
func (s FeeSize) BytesPerSigop() int64 { return s.bytesPerSigop }
func (s FeeSize) Weight() int64        { return 3*s.stripped + s.serialized }
func (s FeeSize) Virtual() int64       { return (s.Weight() + 3) / 4 }
func (s FeeSize) Effective() int64     { return (max(4*s.serialized, s.sigopCost*s.bytesPerSigop) + 3) / 4 }
func AuthorizationWitnessSize(pq, groups, grouped int64) (int64, error) {
	if count(pq) != nil || groups < 0 || groups > 256 || grouped < groups || grouped > 4096 || grouped > groups*1024 {
		return 0, rangeError()
	}
	return 5268*pq + 5301*groups + 39*(grouped-groups), nil
}
func AuthorizationCost(pq, groups, grouped int64) (int64, error) {
	if _, e := AuthorizationWitnessSize(pq, groups, grouped); e != nil {
		return 0, e
	}
	return 4*pq + 4*groups + grouped, nil
}

// InputAmount associates verified previous-output value with a permanent input ID.
type InputAmount struct {
	Outpoint string
	Amount   Amount
}

// Balance's private fields ensure input = output + fee. Its zero value is zero.
type Balance struct{ inputTotal, outputTotal, fee Amount }

func (b Balance) InputTotal() Amount  { return b.inputTotal }
func (b Balance) OutputTotal() Amount { return b.outputTotal }
func (b Balance) Fee() Amount         { return b.fee }
func NewBalance(input, output, fee Amount) (Balance, error) {
	if input.units != output.units+fee.units {
		return Balance{}, failure.New(sdkerrors.INVALID_TRANSACTION_BALANCE)
	}
	return Balance{input, output, fee}, nil
}
func TransactionBalance(inputs []InputAmount, outputs []Amount) (Balance, error) {
	if len(inputs) < 1 || len(outputs) < 1 || len(inputs) > 100000 || len(outputs) > 100000 {
		return Balance{}, rangeError()
	}
	seen := make(map[string]struct{}, len(inputs))
	var total Amount
	for _, v := range inputs {
		if len(v.Outpoint) < 1 || len(v.Outpoint) > 128 {
			return Balance{}, failure.New(sdkerrors.INVALID_OUTPOINT)
		}
		if _, ok := seen[v.Outpoint]; ok {
			return Balance{}, failure.New(sdkerrors.DUPLICATE_INPUT)
		}
		seen[v.Outpoint] = struct{}{}
		var e error
		total, e = total.Add(v.Amount)
		if e != nil {
			return Balance{}, e
		}
	}
	out, e := CheckedTotal(outputs, 100000)
	if e != nil {
		return Balance{}, e
	}
	fee, e := total.Subtract(out)
	if e != nil {
		return Balance{}, e
	}
	return NewBalance(total, out, fee)
}

// FeeQuote explicitly separates preliminary estimates from measured final fees.
type FeeQuote struct {
	rate      FeeRate
	size      FeeSize
	estimated bool
}

func NewFeeQuote(rate FeeRate, size FeeSize, estimated bool) (FeeQuote, error) {
	if !rate.Valid() {
		return FeeQuote{}, rangeError()
	}
	return FeeQuote{rate, size, estimated}, nil
}
func (q FeeQuote) Fee() (Amount, error) { return q.rate.Fee(q.size.Effective()) }
func (q FeeQuote) Estimated() bool      { return q.estimated }
func (q FeeQuote) Rate() FeeRate        { return q.rate }
func (q FeeQuote) Size() FeeSize        { return q.size }

// FeeLimits requires explicit maximum absolute fee and maximum exact fee rate.
// Its zero value fails closed. Limits never authorize spending on their own.
type FeeLimits struct {
	maximumFee  Amount
	maximumRate FeeRate
}

func NewFeeLimits(maximumFee Amount, maximumRate FeeRate) (FeeLimits, error) {
	if !maximumRate.Valid() {
		return FeeLimits{}, rangeError()
	}
	return FeeLimits{maximumFee, maximumRate}, nil
}
func (l FeeLimits) Validate(fee Amount, size int64) error {
	if !l.maximumRate.Valid() || size < 1 || count(size) != nil || fee.Compare(l.maximumFee) > 0 {
		return failure.New(sdkerrors.FEE_LIMIT_EXCEEDED)
	}
	r, e := NewFeeRate(fee.units, size)
	if e != nil {
		return e
	}
	c, e := r.Compare(l.maximumRate)
	if e != nil || c > 0 {
		return failure.New(sdkerrors.FEE_LIMIT_EXCEEDED)
	}
	return nil
}

// MaximumFee and MaximumRate return immutable copies of explicit spending limits.
func (l FeeLimits) MaximumFee() Amount   { return l.maximumFee }
func (l FeeLimits) MaximumRate() FeeRate { return l.maximumRate }
func (l FeeLimits) Valid() bool          { return l.maximumRate.Valid() }
