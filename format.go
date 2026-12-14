package money

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
)

// DefaultLocale is the default ICU locale used by FormatLocale and
// FormatForHumans when no locale is provided (PHP: Money::getLocale() -> "en_GB").
const DefaultLocale = "en_GB"

// NormalizeLocale normalizes a locale tag matching PHP Money::setLocale /
// Money::getLocale: trims whitespace, replaces hyphens with underscores, and
// falls back to DefaultLocale ("en_GB") when empty.
func NormalizeLocale(raw string) string {
	tag := strings.TrimSpace(raw)
	if tag == "" {
		return DefaultLocale
	}
	return strings.ReplaceAll(tag, "-", "_")
}

// ValidateLocale verifies that raw resolves to a supported ICU locale in
// laravel-go-format/number within safety bounds. Passing no icu argument
// checks against the default ICU76 snapshot.
func ValidateLocale(raw string, icu ...number.ICUData) error {
	snapshot := number.ICU76
	if len(icu) > 0 {
		snapshot = icu[0]
	}
	_, err := resolveLocale(raw, snapshot)
	return err
}

// FormatOption configures locale-aware formatting in FormatLocale and
// FormatForHumans (type-safe Go equivalent of PHP's NumberFormatter callback).
type FormatOption func(*formatOptions)

type formatOptions struct {
	icu               number.ICUData
	icuSet            bool
	decimalSeparator  *string
	groupingSeparator *string
	maxFractionDigits *int
	minFractionDigits *int
	roundingMode      *RoundingMode
}

// WithICU selects the ICU data snapshot from laravel-go-format (ICU72 or ICU76).
// Defaults to number.ICU76 (matching PHP 8.4 bookworm ICU 76).
func WithICU(icu number.ICUData) FormatOption {
	return func(o *formatOptions) {
		o.icu = icu
		o.icuSet = true
	}
}

// WithDecimalSeparator overrides NumberFormatter::DECIMAL_SEPARATOR_SYMBOL.
func WithDecimalSeparator(sep string) FormatOption {
	return func(o *formatOptions) { o.decimalSeparator = &sep }
}

// WithGroupingSeparator overrides NumberFormatter::GROUPING_SEPARATOR_SYMBOL.
func WithGroupingSeparator(sep string) FormatOption {
	return func(o *formatOptions) { o.groupingSeparator = &sep }
}

// WithMaxFractionDigits overrides NumberFormatter::MAX_FRACTION_DIGITS.
func WithMaxFractionDigits(digits int) FormatOption {
	return func(o *formatOptions) { o.maxFractionDigits = &digits }
}

// WithMinFractionDigits overrides NumberFormatter::MIN_FRACTION_DIGITS.
func WithMinFractionDigits(digits int) FormatOption {
	return func(o *formatOptions) { o.minFractionDigits = &digits }
}

// WithFormatRoundingMode overrides the rounding mode used by FormatLocale and
// FormatForHumans when reducing fractional digits.
func WithFormatRoundingMode(mode RoundingMode) FormatOption {
	return func(o *formatOptions) { o.roundingMode = &mode }
}

// FormatBounded renders m like Format() while returning ErrLimitExceeded if
// the projected output exceeds the 4096-byte safety cap (checked before
// allocating the formatted string).
func (m Money) FormatBounded() (string, error) {
	if err := m.assertValid(); err != nil {
		return "", err
	}
	val, err := m.Value()
	if err != nil {
		return "", err
	}
	neg, whole, frac := val.FixedParts(m.currency.precision)
	sign := ""
	if neg {
		sign = "-"
	}
	prefix := m.currency.Prefix()
	suffix := m.currency.Suffix()
	formatted, err := formatNumberPartsBounded(whole, frac, m.currency.decimalMark, m.currency.thousandsSeparator, len(sign)+len(prefix)+len(suffix))
	if err != nil {
		return "", err
	}
	return sign + prefix + formatted + suffix, nil
}

// Format renders m with its currency symbol, prefix/suffix, decimal mark, and
// thousands separator (PHP equivalent: Money::format).
//
// Tiny negative amounts that round to zero at currency precision are formatted
// as positive zero ("$0.00", not "-$0.00"). Outputs exceeding 4096 bytes return "".
func (m Money) Format() string {
	out, err := m.FormatBounded()
	if err != nil {
		return ""
	}
	return out
}

// FormatSimple renders m's major value without currency prefix or suffix
// (PHP equivalent: Money::formatSimple). Outputs exceeding 4096 bytes return "".
func (m Money) FormatSimple() string {
	val, err := m.Value()
	if err != nil {
		return ""
	}
	neg, whole, frac := val.FixedParts(m.currency.precision)
	sign := ""
	if neg {
		sign = "-"
	}
	formatted, err := formatNumberPartsBounded(whole, frac, m.currency.decimalMark, m.currency.thousandsSeparator, len(sign))
	if err != nil {
		return ""
	}
	return sign + formatted
}

// FormatWithoutZeroes renders m like Format(), omitting the decimal mark and
// trailing zeroes when the major value is a whole number
// (PHP equivalent: Money::formatWithoutZeroes). Outputs exceeding 4096 bytes return "".
func (m Money) FormatWithoutZeroes() string {
	val, err := m.Value()
	if err != nil {
		return ""
	}
	if !val.IsInt() {
		return m.Format()
	}
	neg, whole, _ := val.FixedParts(0)
	sign := ""
	if neg {
		sign = "-"
	}
	prefix := m.currency.Prefix()
	suffix := m.currency.Suffix()
	formatted, err := formatNumberPartsBounded(whole, "", m.currency.decimalMark, m.currency.thousandsSeparator, len(sign)+len(prefix)+len(suffix))
	if err != nil {
		return ""
	}
	return sign + prefix + formatted + suffix
}

// FormatLocale renders m using ICU currency formatting backed by
// github.com/bowerbird-si/laravel-go-format/number (PHP equivalent: Money::formatLocale).
//
// An empty locale defaults to DefaultLocale ("en_GB"). Hyphens in locale tags
// are normalized to underscores ("en-US" -> "en_US"). Currency DecimalMark,
// ThousandsSeparator, and Precision (MAX_FRACTION_DIGITS) are applied by default
// and can be overridden with FormatOption values.
func (m Money) FormatLocale(locale string, opts ...FormatOption) (string, error) {
	if err := m.assertValid(); err != nil {
		return "", err
	}
	o := collectFormatOptions(opts)
	loc, err := resolveLocale(locale, o.icu)
	if err != nil {
		return "", err
	}
	val, err := m.Value()
	if err != nil {
		return "", err
	}

	pat, err := probeCurrencyPattern(loc, m.currency.code)
	if err != nil {
		return "", err
	}

	decSep := pat.defaultDecSep
	if o.decimalSeparator != nil {
		if len(*o.decimalSeparator) > maxSeparatorBytes {
			return "", fmt.Errorf("%w: decimal separator exceeds %d bytes", ErrLimitExceeded, maxSeparatorBytes)
		}
		decSep = *o.decimalSeparator
	}
	groupSep := pat.defaultGroupSep
	if o.groupingSeparator != nil {
		if len(*o.groupingSeparator) > maxSeparatorBytes {
			return "", fmt.Errorf("%w: grouping separator exceeds %d bytes", ErrLimitExceeded, maxSeparatorBytes)
		}
		groupSep = *o.groupingSeparator
	}
	maxFrac := m.currency.precision
	if o.maxFractionDigits != nil {
		if *o.maxFractionDigits < 0 || *o.maxFractionDigits > maxRoundingPlaces {
			return "", fmt.Errorf("%w: max fraction digits %d out of range [0, %d]", ErrLimitExceeded, *o.maxFractionDigits, maxRoundingPlaces)
		}
		maxFrac = *o.maxFractionDigits
	}
	minFrac := min(pat.defaultMinFrac, maxFrac)
	if o.minFractionDigits != nil {
		if *o.minFractionDigits < 0 || *o.minFractionDigits > maxRoundingPlaces {
			return "", fmt.Errorf("%w: min fraction digits %d out of range [0, %d]", ErrLimitExceeded, *o.minFractionDigits, maxRoundingPlaces)
		}
		minFrac = *o.minFractionDigits
		if minFrac > maxFrac {
			maxFrac = minFrac
		}
	}
	mode := RoundHalfEven
	if o.roundingMode != nil {
		if !o.roundingMode.Valid() {
			return "", fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
		}
		mode = *o.roundingMode
	}

	// Preserve sign of the formattable major value before maxFrac truncation,
	// matching ICU NumberFormatter::CURRENCY (e.g. -0.01 with maxFrac=0 -> "-$0",
	// whereas tiny -0.4 minor rounds Value() to 0 -> "$0.00").
	neg := val.IsNegative()
	rounded, err := val.Round(maxFrac, mode)
	if err != nil {
		return "", err
	}
	absVal := rounded.Abs()

	whole, frac := decimalDigitParts(absVal, minFrac, maxFrac)
	grouped, err := formatLocalizedDigits(whole, frac, pat.zero, pat.primary, pat.secondary, decSep, groupSep)
	if err != nil {
		return "", err
	}

	prefix, suffix := pat.posPrefix, pat.posSuffix
	if neg {
		prefix, suffix = pat.negPrefix, pat.negSuffix
	}
	if len(prefix)+len(grouped)+len(suffix) > maxFormattedBytes {
		return "", fmt.Errorf("%w: formatted output exceeds %d bytes", ErrLimitExceeded, maxFormattedBytes)
	}
	return prefix + grouped + suffix, nil
}

// FormatForHumans renders m in compact human-readable notation (such as "$1.55K"
// or "€1,55K") backed by github.com/bowerbird-si/laravel-go-format/number
// (PHP equivalent: Money::formatForHumans).
//
// Uses powers-of-1000 K/M/B/T/Q abbreviations from laravel-go-format rather
// than ICU compact-short decimal tables (which group by 10,000 in East Asian
// myriad locales such as zh_CN and ja_JP).
func (m Money) FormatForHumans(locale string, opts ...FormatOption) (string, error) {
	if err := m.assertValid(); err != nil {
		return "", err
	}
	o := collectFormatOptions(opts)
	loc, err := resolveLocale(locale, o.icu)
	if err != nil {
		return "", err
	}
	val, err := m.Value()
	if err != nil {
		return "", err
	}

	decSep := m.currency.decimalMark
	if o.decimalSeparator != nil {
		if len(*o.decimalSeparator) > maxSeparatorBytes {
			return "", fmt.Errorf("%w: decimal separator exceeds %d bytes", ErrLimitExceeded, maxSeparatorBytes)
		}
		decSep = *o.decimalSeparator
	}
	groupSep := m.currency.thousandsSeparator
	if o.groupingSeparator != nil {
		if len(*o.groupingSeparator) > maxSeparatorBytes {
			return "", fmt.Errorf("%w: grouping separator exceeds %d bytes", ErrLimitExceeded, maxSeparatorBytes)
		}
		groupSep = *o.groupingSeparator
	}
	maxFrac := m.currency.precision
	if o.maxFractionDigits != nil {
		if *o.maxFractionDigits < 0 || *o.maxFractionDigits > maxRoundingPlaces {
			return "", fmt.Errorf("%w: max fraction digits %d out of range [0, %d]", ErrLimitExceeded, *o.maxFractionDigits, maxRoundingPlaces)
		}
		maxFrac = *o.maxFractionDigits
	}
	minFrac := 0
	if o.minFractionDigits != nil {
		if *o.minFractionDigits < 0 || *o.minFractionDigits > maxRoundingPlaces {
			return "", fmt.Errorf("%w: min fraction digits %d out of range [0, %d]", ErrLimitExceeded, *o.minFractionDigits, maxRoundingPlaces)
		}
		minFrac = *o.minFractionDigits
		if minFrac > maxFrac {
			maxFrac = minFrac
		}
	}
	mode := RoundHalfEven
	if o.roundingMode != nil {
		if !o.roundingMode.Valid() {
			return "", fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
		}
		mode = *o.roundingMode
	}

	// Probe decimal digit zero rune and grouping widths from laravel-go-format.
	decPat := probeDecimalPattern(loc)

	neg := val.IsNegative()
	absVal := val.Abs()

	// Scale exact Decimal into compact 10^(3*k) tier matching laravel-go-format/number.
	tier, scaled, err := compactScale(absVal, maxFrac, mode)
	if err != nil {
		return "", err
	}
	if scaled.IsZero() {
		neg = false
	}

	whole, frac := decimalDigitParts(scaled, minFrac, maxFrac)
	body, err := formatLocalizedDigits(whole, frac, decPat.zero, decPat.primary, decPat.secondary, decSep, groupSep)
	if err != nil {
		return "", err
	}

	unitSuffix := ""
	if tier > 0 {
		unitSuffix = compactUnitSuffix(loc, tier)
	}

	sign := ""
	if neg {
		sign = "-"
	}
	prefix := m.currency.Prefix()
	suffix := m.currency.Suffix()
	if len(sign)+len(prefix)+len(body)+len(unitSuffix)+len(suffix) > maxFormattedBytes {
		return "", fmt.Errorf("%w: formatted output exceeds %d bytes", ErrLimitExceeded, maxFormattedBytes)
	}
	return sign + prefix + body + unitSuffix + suffix, nil
}

func collectFormatOptions(opts []FormatOption) formatOptions {
	o := formatOptions{icu: number.ICU76}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// resolveLocale normalizes PHP-style locale tags ("en-US" -> "en_US") and
// resolves them in laravel-go-format/number with bounded language subtag fallback.
func resolveLocale(raw string, icu number.ICUData) (number.Locale, error) {
	if len(raw) > maxLocaleBytes {
		return number.Locale{}, fmt.Errorf("%w: locale tag exceeds %d bytes", ErrLimitExceeded, maxLocaleBytes)
	}
	tag := NormalizeLocale(raw)
	if strings.Count(tag, "_")+1 > maxLocaleSubtags {
		return number.Locale{}, fmt.Errorf("%w: locale tag has too many subtags", ErrInvalidLocale)
	}

	if loc, err := number.NewLocale(tag, icu); err == nil {
		return loc, nil
	}
	// Strip region/variant subtags progressively (e.g. en_GB_POSIX -> en_GB -> en).
	cur := tag
	for {
		idx := strings.LastIndexByte(cur, '_')
		if idx <= 0 {
			break
		}
		cur = cur[:idx]
		if loc, err := number.NewLocale(cur, icu); err == nil {
			return loc, nil
		}
	}
	return number.Locale{}, fmt.Errorf("%w: %q", ErrInvalidLocale, truncateDiag(raw))
}

// formatNumberPartsBounded verifies the full projected byte size (including
// outer affixes) against maxFormattedBytes before allocating or grouping.
func formatNumberPartsBounded(whole, frac, decimalMark, thousandsSep string, affixBytes int) (string, error) {
	if len(decimalMark) > maxSeparatorBytes || len(thousandsSep) > maxSeparatorBytes {
		return "", fmt.Errorf("%w: separator exceeds %d bytes", ErrLimitExceeded, maxSeparatorBytes)
	}
	groups := 0
	if thousandsSep != "" && len(whole) > 3 {
		groups = (len(whole) - 1) / 3
	}
	projected := affixBytes + len(whole) + groups*len(thousandsSep)
	if frac != "" {
		projected += len(decimalMark) + len(frac)
	}
	if projected > maxFormattedBytes {
		return "", fmt.Errorf("%w: formatted output exceeds %d bytes", ErrLimitExceeded, maxFormattedBytes)
	}
	grouped, err := groupWholeDigitsBounded(whole, thousandsSep)
	if err != nil {
		return "", err
	}
	if frac == "" {
		return grouped, nil
	}
	return grouped + decimalMark + frac, nil
}

func groupWholeDigitsBounded(whole, thousandsSep string) (string, error) {
	if thousandsSep == "" || len(whole) <= 3 {
		return whole, nil
	}
	groups := (len(whole) - 1) / 3
	if len(whole)+groups*len(thousandsSep) > maxFormattedBytes {
		return "", fmt.Errorf("%w: grouped number exceeds %d bytes", ErrLimitExceeded, maxFormattedBytes)
	}
	// Delegate standard int64 magnitudes to laravel-go-format/php.NumberFormatWith.
	if len(whole) <= 18 {
		if n, ok := new(big.Int).SetString(whole, 10); ok && n.IsInt64() {
			out, err := php.NumberFormatWith(format.Int(n.Int64()), 0, "", thousandsSep)
			if err != nil {
				return "", fmt.Errorf("%w: %v", ErrLimitExceeded, err)
			}
			return out, nil
		}
	}
	var b strings.Builder
	b.Grow(len(whole) + groups*len(thousandsSep))
	lead := len(whole) - groups*3
	b.WriteString(whole[:lead])
	for i := lead; i < len(whole); i += 3 {
		b.WriteString(thousandsSep)
		b.WriteString(whole[i : i+3])
	}
	return b.String(), nil
}

type localePattern struct {
	zero            rune
	primary         int
	secondary       int
	defaultMinFrac  int
	defaultDecSep   string
	defaultGroupSep string
	posPrefix       string
	posSuffix       string
	negPrefix       string
	negSuffix       string
}

func probeCurrencyPattern(loc number.Locale, code string) (localePattern, error) {
	posSample, ok := loc.Currency(format.Int(1234567), code, number.WithPrecision(2))
	if !ok {
		return localePattern{}, fmt.Errorf("%w: locale currency formatting rejected code %q", ErrInvalidCurrency, code)
	}
	negSample, _ := loc.Currency(format.Int(-1234567), code, number.WithPrecision(2))
	defaultSample, _ := loc.Currency(format.Int(0), code)

	zero := detectZeroRune(posSample, '1')
	posPrefix, posBody, posSuffix := splitAffixes(posSample, zero)
	negPrefix, _, negSuffix := splitAffixes(negSample, zero)
	primary, secondary, decSep, groupSep := detectGroupingAndSeparators(posBody, zero)

	// Detect the locale's default fraction digit count for this currency (e.g. 0 for JPY, 2 for USD, 3 for BHD).
	_, defBody, _ := splitAffixes(defaultSample, zero)
	defaultMinFrac := detectFractionCount(defBody, zero)

	return localePattern{
		zero:            zero,
		primary:         primary,
		secondary:       secondary,
		defaultMinFrac:  defaultMinFrac,
		defaultDecSep:   decSep,
		defaultGroupSep: groupSep,
		posPrefix:       posPrefix,
		posSuffix:       posSuffix,
		negPrefix:       negPrefix,
		negSuffix:       negSuffix,
	}, nil
}

func probeDecimalPattern(loc number.Locale) localePattern {
	sample := loc.Format(format.Int(1234567), number.WithPrecision(2))
	zero := detectZeroRune(sample, '1')
	_, body, _ := splitAffixes(sample, zero)
	primary, secondary, decSep, groupSep := detectGroupingAndSeparators(body, zero)
	return localePattern{
		zero:            zero,
		primary:         primary,
		secondary:       secondary,
		defaultDecSep:   decSep,
		defaultGroupSep: groupSep,
	}
}

// detectZeroRune finds the Unicode zero digit corresponding to the first digit
// in sample (which represents expectedDigit, e.g. '1').
func detectZeroRune(sample string, expectedDigit rune) rune {
	offset := expectedDigit - '0'
	for _, r := range sample {
		if r >= '0' && r <= '9' {
			return '0'
		}
		// Check common Unicode decimal digit blocks (Arabic-Indic, Extended Arabic-Indic, Devanagari, Bengali, etc.).
		if isUnicodeDigit(r) {
			candidate := r - offset
			if candidate >= 0 {
				return candidate
			}
		}
	}
	return '0'
}

func isUnicodeDigit(r rune) bool {
	if r >= '0' && r <= '9' {
		return true
	}
	// Standard Unicode Nd zero-aligned ranges used by ICU locales.
	switch {
	case r >= 0x0660 && r <= 0x0669: // Arabic-Indic
		return true
	case r >= 0x06F0 && r <= 0x06F9: // Extended Arabic-Indic
		return true
	case r >= 0x0966 && r <= 0x096F: // Devanagari
		return true
	case r >= 0x09E6 && r <= 0x09EF: // Bengali
		return true
	case r >= 0x0A66 && r <= 0x0A6F: // Gurmukhi
		return true
	case r >= 0x0AE6 && r <= 0x0AEF: // Gujarati
		return true
	case r >= 0x0B66 && r <= 0x0B6F: // Oriya
		return true
	case r >= 0x0BE6 && r <= 0x0BEF: // Tamil
		return true
	case r >= 0x0C66 && r <= 0x0C6F: // Telugu
		return true
	case r >= 0x0CE6 && r <= 0x0CEF: // Kannada
		return true
	case r >= 0x0D66 && r <= 0x0D6F: // Malayalam
		return true
	case r >= 0x0E50 && r <= 0x0E59: // Thai
		return true
	case r >= 0x0ED0 && r <= 0x0ED9: // Lao
		return true
	case r >= 0x0F20 && r <= 0x0F29: // Tibetan
		return true
	case r >= 0x1040 && r <= 0x1049: // Myanmar
		return true
	case r >= 0x17E0 && r <= 0x17E9: // Khmer
		return true
	default:
		return false
	}
}

func isDigitForZero(r, zero rune) bool {
	return r >= zero && r <= zero+9
}

func splitAffixes(sample string, zero rune) (prefix, body, suffix string) {
	first := -1
	lastEnd := -1
	for i, r := range sample {
		if isDigitForZero(r, zero) {
			if first < 0 {
				first = i
			}
			lastEnd = i + utf8.RuneLen(r)
		}
	}
	if first < 0 {
		return sample, "", ""
	}
	return sample[:first], sample[first:lastEnd], sample[lastEnd:]
}

func detectGroupingAndSeparators(body string, zero rune) (primary, secondary int, decSep, groupSep string) {
	// Body comes from 1234567.00, so the last separator is the decimal point
	// followed by 2 fraction digits; earlier separators are grouping separators.
	var runs []int
	var seps []string
	cur := 0
	var sepBuf strings.Builder
	for _, r := range body {
		if isDigitForZero(r, zero) {
			if sepBuf.Len() > 0 {
				seps = append(seps, sepBuf.String())
				sepBuf.Reset()
			}
			cur++
		} else {
			if cur > 0 {
				runs = append(runs, cur)
				cur = 0
			}
			sepBuf.WriteRune(r)
		}
	}
	if cur > 0 {
		runs = append(runs, cur)
	}
	if len(seps) > 0 {
		decSep = seps[len(seps)-1]
	}
	if len(seps) > 1 {
		groupSep = seps[0]
	}
	// Strip the trailing fractional digit run (length 2 from WithPrecision(2)).
	if len(runs) >= 2 {
		runs = runs[:len(runs)-1]
	}
	if len(runs) < 2 {
		return 0, 0, decSep, groupSep
	}
	primary = runs[len(runs)-1]
	secondary = primary
	if len(runs) >= 3 {
		secondary = runs[len(runs)-2]
	}
	return primary, secondary, decSep, groupSep
}

func detectFractionCount(body string, zero rune) int {
	// Body comes from formatting 0 (either "0" or "0.00" or "0.000").
	seenNonDigit := false
	frac := 0
	for _, r := range body {
		if isDigitForZero(r, zero) {
			if seenNonDigit {
				frac++
			}
		} else {
			seenNonDigit = true
			frac = 0
		}
	}
	return frac
}

func decimalDigitParts(absVal Decimal, minFrac, maxFrac int) (whole, frac string) {
	if absVal.IsZero() {
		whole = "0"
		if minFrac > 0 {
			frac = strings.Repeat("0", minFrac)
		}
		return whole, frac
	}
	s := absVal.String()
	whole, frac, _ = strings.Cut(s, ".")
	if len(frac) > maxFrac {
		frac = frac[:maxFrac]
	}
	frac = strings.TrimRight(frac, "0")
	if len(frac) < minFrac {
		frac += strings.Repeat("0", minFrac-len(frac))
	}
	return whole, frac
}

func formatLocalizedDigits(whole, frac string, zero rune, primary, secondary int, decSep, groupSep string) (string, error) {
	digitWidth := utf8.RuneLen(zero)
	if digitWidth < 1 {
		digitWidth = 1
	}
	sepCount := 0
	if primary > 0 && secondary > 0 && groupSep != "" && len(whole) > primary {
		sepCount = 1 + (len(whole)-primary-1)/secondary
	}
	projected := (len(whole)+len(frac))*digitWidth + sepCount*len(groupSep)
	if frac != "" {
		projected += len(decSep)
	}
	if projected > maxFormattedBytes {
		return "", fmt.Errorf("%w: formatted number exceeds %d bytes", ErrLimitExceeded, maxFormattedBytes)
	}
	var b strings.Builder
	b.Grow(projected)
	for i := 0; i < len(whole); i++ {
		remaining := len(whole) - i
		if i != 0 && primary > 0 && groupSep != "" && remaining >= primary && (remaining-primary)%secondary == 0 {
			b.WriteString(groupSep)
		}
		b.WriteRune(zero + rune(whole[i]-'0'))
	}
	if frac != "" {
		b.WriteString(decSep)
		for i := 0; i < len(frac); i++ {
			b.WriteRune(zero + rune(frac[i]-'0'))
		}
	}
	return b.String(), nil
}

// compactScale scales absVal into powers of 10^(3*k) for k in 0..5 (K, M, B, T, Q)
// using exact Decimal arithmetic and rounds to maxFrac digits using mode.
func compactScale(absVal Decimal, maxFrac int, mode RoundingMode) (int, Decimal, error) {
	if maxFrac < 0 || maxFrac > maxRoundingPlaces {
		return 0, Decimal{}, fmt.Errorf("%w: compact precision %d out of range [0, %d]", ErrLimitExceeded, maxFrac, maxRoundingPlaces)
	}
	if absVal.IsZero() {
		return 0, Decimal{}, nil
	}
	thousand := DecimalFromInt(1000)
	tier := 0
	scaled := absVal
	for tier < 5 && scaled.Cmp(thousand) >= 0 {
		next, err := scaled.DivRound(thousand, maxFrac+6, RoundHalfEven)
		if err != nil {
			return 0, Decimal{}, err
		}
		scaled = next
		tier++
	}
	// Recompute exact quotient from original absVal / 10^(3*tier) so rounding has zero double-rounding error!
	divisor := DecimalFromBigInt(pow10(tier * 3))
	rounded, err := absVal.DivRound(divisor, maxFrac, mode)
	if err != nil {
		return 0, Decimal{}, err
	}
	if tier < 5 && rounded.Cmp(thousand) >= 0 {
		tier++
		divisor = DecimalFromBigInt(pow10(tier * 3))
		rounded, err = absVal.DivRound(divisor, maxFrac, mode)
		if err != nil {
			return 0, Decimal{}, err
		}
	}
	return tier, rounded, nil
}

// compactUnitSuffix extracts the abbreviated unit suffix for tier (1=K, 2=M, 3=B, 4=T, 5=Q)
// directly from laravel-go-format/number's Locale.Abbreviate.
func compactUnitSuffix(loc number.Locale, tier int) string {
	powers := [...]int64{1, 1_000, 1_000_000, 1_000_000_000, 1_000_000_000_000, 1_000_000_000_000_000}
	if tier <= 0 || tier >= len(powers) {
		return ""
	}
	sample := loc.Abbreviate(format.Int(powers[tier]))
	zero := detectZeroRune(sample, '1')
	_, _, suffix := splitAffixes(sample, zero)
	return suffix
}
