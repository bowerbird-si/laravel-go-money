package money

import "errors"

var (
	// ErrUnexpectedAmount reports an amount input that cannot be parsed as a
	// valid monetary value (PHP: Akaunting\Money\Exceptions\UnexpectedAmountException).
	ErrUnexpectedAmount = errors.New("money: unexpected amount")

	// ErrInvalidCurrency reports an unknown or malformed ISO 4217 currency
	// definition or code (PHP: OutOfBoundsException in Currency::__construct).
	ErrInvalidCurrency = errors.New("money: invalid currency")

	// ErrCurrencyMismatch reports an arithmetic or comparison operation between
	// two Money values with different currencies (PHP: InvalidArgumentException).
	ErrCurrencyMismatch = errors.New("money: different currencies")

	// ErrInvalidRoundingMode reports a rounding mode outside RoundHalfUp..RoundHalfOdd
	// (PHP: OutOfBoundsException in Money::assertRoundingMode).
	ErrInvalidRoundingMode = errors.New("money: invalid rounding mode")

	// ErrDivisionByZero reports division by a zero divisor
	// (PHP: InvalidArgumentException in Money::assertDivisor).
	ErrDivisionByZero = errors.New("money: division by zero")

	// ErrInvalidRatios reports an empty allocation ratio list or ratios whose sum
	// is zero (PHP: InvalidArgumentException in Money::allocate).
	ErrInvalidRatios = errors.New("money: ratios must not be empty and their sum must not be zero")

	// ErrUnexpectedValue reports malformed database or JSON cast payloads
	// (PHP: UnexpectedValueException in MoneyCast / CurrencyCast).
	ErrUnexpectedValue = errors.New("money: unexpected cast value")

	// ErrInvalidLocale reports an unsupported or malformed ICU locale identifier.
	ErrInvalidLocale = errors.New("money: invalid locale")

	// ErrLimitExceeded reports an input or parameter that exceeds safety bounds
	// (such as excessively long numeric strings, exponents, precision, or ratio counts).
	ErrLimitExceeded = errors.New("money: input limit exceeded")
)
