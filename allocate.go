package money

import (
	"fmt"
	"math/big"
)

// Allocate splits m across integer ratios without losing a single minor unit
// (PHP equivalent: Money::allocate).
//
// Each share starts at floor(amount * ratio / sum(ratios)) toward -infinity,
// and the exact remainder is distributed left-to-right in increments of at most
// 1 minor unit. The sum of returned Money amounts always equals m.Amount()
// exactly.
func (m Money) Allocate(ratios []int64) ([]Money, error) {
	if len(ratios) > maxAllocationRatios {
		return nil, fmt.Errorf("%w: allocation ratio count %d exceeds %d", ErrLimitExceeded, len(ratios), maxAllocationRatios)
	}
	decs := make([]Decimal, len(ratios))
	for i, r := range ratios {
		decs[i] = DecimalFromInt(r)
	}
	return m.AllocateDecimal(decs)
}

// AllocateDecimal splits m across exact Decimal ratios without losing a cent
// or fractional minor unit (PHP equivalent: Money::allocate with float ratios).
func (m Money) AllocateDecimal(ratios []Decimal) ([]Money, error) {
	if err := m.assertValid(); err != nil {
		return nil, err
	}
	if len(ratios) == 0 {
		return nil, ErrInvalidRatios
	}
	if len(ratios) > maxAllocationRatios {
		return nil, fmt.Errorf("%w: allocation ratio count %d exceeds %d", ErrLimitExceeded, len(ratios), maxAllocationRatios)
	}

	total := Decimal{}
	for _, r := range ratios {
		total = total.Add(r)
	}
	if total.IsZero() {
		return nil, ErrInvalidRatios
	}

	amountRat := m.amount.toRat()
	totalRat := total.toRat()

	results := make([]Money, len(ratios))
	remainder := m.amount.clone()

	for i, ratio := range ratios {
		// Exact share = floor(amount * ratio / total) toward -infinity.
		prod := new(big.Rat).Mul(amountRat, ratio.toRat())
		prod.Quo(prod, totalRat)
		shareInt := floorRat(prod)
		shareDec := DecimalFromBigInt(shareInt)
		results[i] = Money{
			amount:   shareDec,
			currency: m.currency,
		}
		remainder = remainder.Sub(shareDec)
	}

	// Because floor(x_i) <= x_i < floor(x_i) + 1 for every non-zero weight and
	// zero-weight entries contribute 0 to both x_i and floor(x_i), we always have
	// 0 <= remainder < count(non-zero ratios) strictly. Skipping zero-weight
	// recipients ensures a zero-weight entry never receives remainder cents.
	one := DecimalFromInt(1)
	for i := 0; remainder.IsPositive() && i < len(results); i++ {
		if ratios[i].IsZero() {
			continue
		}
		increment := one
		if remainder.Cmp(one) < 0 {
			increment = remainder
		}
		results[i].amount = results[i].amount.Add(increment)
		remainder = remainder.Sub(increment)
	}

	return results, nil
}
