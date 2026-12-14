package money

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/php"
)

// RoundingMode selects how exact ties (.5) are rounded. Values match PHP's
// Money::ROUND_* / PHP_ROUND_* constants and laravel-go-format's php.RoundingMode.
type RoundingMode int

const (
	// RoundHalfUp rounds ties away from zero (2.5 -> 3, -2.5 -> -3).
	// PHP equivalent: Money::ROUND_HALF_UP / PHP_ROUND_HALF_UP.
	RoundHalfUp RoundingMode = RoundingMode(php.PHP_ROUND_HALF_UP)

	// RoundHalfDown rounds ties toward zero (2.5 -> 2, -2.5 -> -2).
	// PHP equivalent: Money::ROUND_HALF_DOWN / PHP_ROUND_HALF_DOWN.
	RoundHalfDown RoundingMode = RoundingMode(php.PHP_ROUND_HALF_DOWN)

	// RoundHalfEven rounds ties to the nearest even digit (2.5 -> 2, 3.5 -> 4).
	// PHP equivalent: Money::ROUND_HALF_EVEN / PHP_ROUND_HALF_EVEN.
	RoundHalfEven RoundingMode = RoundingMode(php.PHP_ROUND_HALF_EVEN)

	// RoundHalfOdd rounds ties to the nearest odd digit (2.5 -> 3, 1.5 -> 1).
	// PHP equivalent: Money::ROUND_HALF_ODD / PHP_ROUND_HALF_ODD.
	RoundHalfOdd RoundingMode = RoundingMode(php.PHP_ROUND_HALF_ODD)
)

// ParseRoundingMode validates an integer rounding mode matching PHP's 1..4 constants.
// It returns ErrInvalidRoundingMode for any other value.
func ParseRoundingMode(mode int) (RoundingMode, error) {
	m := RoundingMode(mode)
	if !m.Valid() {
		return 0, fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4, got %d", ErrInvalidRoundingMode, mode)
	}
	return m, nil
}

// Valid reports whether m is one of the four supported PHP rounding modes.
func (m RoundingMode) Valid() bool {
	switch m {
	case RoundHalfUp, RoundHalfDown, RoundHalfEven, RoundHalfOdd:
		return true
	default:
		return false
	}
}

// String returns the canonical name of the rounding mode.
func (m RoundingMode) String() string {
	switch m {
	case RoundHalfUp:
		return "ROUND_HALF_UP"
	case RoundHalfDown:
		return "ROUND_HALF_DOWN"
	case RoundHalfEven:
		return "ROUND_HALF_EVEN"
	case RoundHalfOdd:
		return "ROUND_HALF_ODD"
	default:
		return fmt.Sprintf("RoundingMode(%d)", int(m))
	}
}
