package parser

import (
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

// splitMultipartIdent splits a multipart identifier string on '.' outside
// backtick-quoted segments (preserving escaped backticks).
func splitMultipartIdent(s string) []string {
	var parts []string
	start := 0
	inBacktick := false
	for i := 0; i < len(s); i++ {
		if s[i] == '`' {
			if inBacktick && i+1 < len(s) && s[i+1] == '`' {
				i++
				continue
			}
			inBacktick = !inBacktick
		} else if s[i] == '.' && !inBacktick {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// isQualifiedIdent reports whether a parsed multipart identifier string
// contains a qualification dot outside backtick-quoted segments.
func isQualifiedIdent(s string) bool {
	return len(splitMultipartIdent(s)) > 1
}

// exactIdentName unquotes a backtick-quoted identifier (unescaping “) while
// preserving case, matching Spark v4.0.5's case-sensitive CTE and property checks.
func exactIdentName(s string) string {
	if len(s) >= 2 && s[0] == '`' && s[len(s)-1] == '`' {
		return strings.ReplaceAll(s[1:len(s)-1], "``", "`")
	}
	return s
}

// StringValue returns the text a string literal stands for.
func StringValue(literal string) string { return unquoteStringLit(literal) }

// unquoteStringLit decodes a Spark single-quoted, double-quoted, or raw string
// literal (R'...' / R"...") into its logical value, matching Spark v4.0.5
// ParserUtils.unescapeSQLString (including \uXXXX, \UXXXXXXXX, and 3-digit
// octal \[0-3][0-7][0-7] escapes).
func unquoteStringLit(s string) string {
	if len(s) >= 3 && (s[0] == 'R' || s[0] == 'r') && (s[1] == '\'' || s[1] == '"') && s[len(s)-1] == s[1] {
		return s[2 : len(s)-1]
	}
	if len(s) < 2 {
		return s
	}
	q := s[0]
	if (q != '\'' && q != '"') || s[len(s)-1] != q {
		return s
	}
	inner := s[1 : len(s)-1]
	if !strings.ContainsRune(inner, '\\') {
		return inner
	}
	var b strings.Builder
	b.Grow(len(inner))
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' && i+1 < len(inner) {
			i++
			switch inner[i] {
			case '0':
				if i+2 < len(inner) && isOctalDigit(inner[i+1]) && isOctalDigit(inner[i+2]) {
					val := (inner[i]-'0')*64 + (inner[i+1]-'0')*8 + (inner[i+2] - '0')
					b.WriteByte(val)
					i += 2
				} else {
					b.WriteByte(0)
				}
			case '1', '2', '3':
				if i+2 < len(inner) && isOctalDigit(inner[i+1]) && isOctalDigit(inner[i+2]) {
					val := (inner[i]-'0')*64 + (inner[i+1]-'0')*8 + (inner[i+2] - '0')
					b.WriteByte(val)
					i += 2
				} else {
					b.WriteByte(inner[i])
				}
			case 'u':
				if i+4 < len(inner) {
					if v, err := strconv.ParseUint(inner[i+1:i+5], 16, 32); err == nil {
						b.WriteRune(rune(v))
						i += 4
						continue
					}
				}
				b.WriteByte('u')
			case 'U':
				if i+8 < len(inner) {
					if v, err := strconv.ParseUint(inner[i+1:i+9], 16, 32); err == nil && v <= 0x10FFFF {
						b.WriteRune(rune(v))
						i += 8
						continue
					}
				}
				b.WriteByte('U')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'Z':
				b.WriteByte(0x1A)
			case '%', '_':
				b.WriteByte('\\')
				b.WriteByte(inner[i])
			default:
				b.WriteByte(inner[i])
			}
			continue
		}
		b.WriteByte(inner[i])
	}
	return b.String()
}

func isOctalDigit(c byte) bool {
	return c >= '0' && c <= '7'
}

// decodePropertyKey returns the decoded key name for a property key token or
// multipart identifier, matching Spark v4.0.5 AstBuilder.visitPropertyKeyValues.
func decodePropertyKey(raw string, isString bool) string {
	if isString {
		return unquoteStringLit(raw)
	}
	return exactIdentName(raw)
}

// validateSQLState checks Spark v4.0.5 AstBuilder.assertSqlState:
// exactly 5 ASCII alphanumeric characters, not starting with "00", "01", or "XX".
func validateSQLState(val string) bool {
	if len(val) != 5 {
		return false
	}
	for i := 0; i < 5; i++ {
		c := val[i]
		isAlphaNum := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		if !isAlphaNum {
			return false
		}
	}
	prefix := val[:2]
	if prefix == "00" || prefix == "01" || prefix == "XX" {
		return false
	}
	return true
}

// isValidHiveSerDeFormat reports whether format matches one of Spark v4.0.5's
// HiveSerDe.serdeMap keys (used by CREATE TABLE LIKE ... STORED AS and
// INSERT OVERWRITE DIRECTORY ... STORED AS).
func isValidHiveSerDeFormat(name string) bool {
	switch strings.ToLower(exactIdentName(name)) {
	case "rcfile", "textfile", "orc", "parquet", "avro", "sequencefile":
		return true
	}
	return false
}

// isValidFunctionResourceType reports whether name is JAR, FILE, or ARCHIVE
// (case-insensitively), matching Spark v4.0.5 SparkSqlParser.visitCreateFunction.
func isValidFunctionResourceType(name string) bool {
	switch strings.ToUpper(exactIdentName(name)) {
	case "JAR", "FILE", "ARCHIVE":
		return true
	}
	return false
}

// isValidManageResourceType reports whether name is a valid resource type for
// Spark's ADD / LIST resource commands.
func isValidManageResourceType(name string) bool {
	switch strings.ToUpper(exactIdentName(name)) {
	case "JAR", "JARS", "FILE", "FILES", "ARCHIVE", "ARCHIVES":
		return true
	}
	return false
}

// isValidShowFunctionsScope reports whether name is USER, SYSTEM, or ALL
// (case-insensitively), matching Spark v4.0.5 visitShowFunctions.
func isValidShowFunctionsScope(name string) bool {
	switch strings.ToUpper(exactIdentName(name)) {
	case "USER", "SYSTEM", "ALL":
		return true
	}
	return false
}

// sparkICULocales holds the exact 143 ICU locale collation bases from Apache Spark
// 4.0.5's CollationFactory.getICULocaleNames() (stored uppercased for matching).
var sparkICULocales = map[string]struct{}{
	"UNICODE": {}, "AF": {}, "AM": {}, "AR": {}, "AR_SAU": {}, "AS": {}, "AZ": {},
	"BE": {}, "BG": {}, "BN": {}, "BO": {}, "BR": {}, "BS": {}, "BS_CYRL": {},
	"CA": {}, "CEB": {}, "CHR": {}, "CS": {}, "CY": {}, "DA": {}, "DE": {},
	"DE_AUT": {}, "DSB": {}, "DZ": {}, "EE": {}, "EL": {}, "EN": {}, "EN_USA": {},
	"EO": {}, "ES": {}, "ET": {}, "FA": {}, "FA_AFG": {}, "FF": {}, "FF_ADLM": {},
	"FI": {}, "FIL": {}, "FO": {}, "FR": {}, "FR_CAN": {}, "FY": {}, "GA": {},
	"GL": {}, "GU": {}, "HA": {}, "HAW": {}, "HE": {}, "HE_ISR": {}, "HI": {},
	"HR": {}, "HSB": {}, "HU": {}, "HY": {}, "ID": {}, "ID_IDN": {}, "IG": {},
	"IS": {}, "IT": {}, "JA": {}, "KA": {}, "KK": {}, "KL": {}, "KM": {},
	"KN": {}, "KO": {}, "KOK": {}, "KU": {}, "KY": {}, "LB": {}, "LIJ": {},
	"LKT": {}, "LN": {}, "LO": {}, "LT": {}, "LV": {}, "MK": {}, "ML": {},
	"MN": {}, "MR": {}, "MS": {}, "MT": {}, "MY": {}, "NB": {}, "NB_NOR": {},
	"NE": {}, "NL": {}, "NN": {}, "NO": {}, "NSO": {}, "OM": {}, "OR": {},
	"PA": {}, "PA_GURU": {}, "PA_GURU_IND": {}, "PL": {}, "PS": {}, "PT": {},
	"RO": {}, "RU": {}, "SA": {}, "SE": {}, "SI": {}, "SK": {}, "SL": {},
	"SMN": {}, "SQ": {}, "SR": {}, "SR_CYRL": {}, "SR_CYRL_BIH": {},
	"SR_CYRL_MNE": {}, "SR_CYRL_SRB": {}, "SR_LATN": {}, "SR_LATN_BIH": {},
	"SR_LATN_SRB": {}, "ST": {}, "SV": {}, "SW": {}, "TA": {}, "TE": {},
	"TH": {}, "TK": {}, "TN": {}, "TO": {}, "TR": {}, "UG": {}, "UK": {},
	"UR": {}, "UZ": {}, "VI": {}, "WAE": {}, "WO": {}, "XH": {}, "YI": {},
	"YO": {}, "ZH": {}, "ZH_HANS": {}, "ZH_HANS_CHN": {}, "ZH_HANS_SGP": {},
	"ZH_HANT": {}, "ZH_HANT_HKG": {}, "ZH_HANT_MAC": {}, "ZH_HANT_TWN": {},
	"ZU": {},
}

// isValidSparkCollation validates a collation name (optionally qualified with
// SYSTEM.BUILTIN.) against Apache Spark's CollationFactory, rejecting unknown
// names. The one trim specifier is RTRIM (sql-ref-collation).
func isValidSparkCollation(raw string) bool {
	parts := splitMultipartIdent(raw)
	for i := range parts {
		parts[i] = strings.ToUpper(exactIdentName(parts[i]))
	}
	var name string
	switch len(parts) {
	case 1:
		name = parts[0]
	case 2:
		if parts[0] != "BUILTIN" {
			return false
		}
		name = parts[1]
	case 3:
		if parts[0] != "SYSTEM" || parts[1] != "BUILTIN" {
			return false
		}
		name = parts[2]
	default:
		return false
	}
	name = strings.TrimSuffix(name, "_RTRIM")
	if name == "UTF8_BINARY" || name == "UTF8_LCASE" {
		return true
	}
	// Strip optional _CI/_CS and _AI/_AS modifiers (at most one case and one accent specifier).
	hasCase, hasAccent := false, false
	for {
		switch {
		case !hasCase && (strings.HasSuffix(name, "_CI") || strings.HasSuffix(name, "_CS")):
			hasCase = true
			name = name[:len(name)-3]
		case !hasAccent && (strings.HasSuffix(name, "_AI") || strings.HasSuffix(name, "_AS")):
			hasAccent = true
			name = name[:len(name)-3]
		default:
			_, ok := sparkICULocales[name]
			return ok
		}
	}
}

// validateNumericLiteral checks Spark v4.0.5's parse-time range and precision
// bounds for numeric literals (Y/S/L/F/D/BD/exponent/large integer).
func validateNumericLiteral(kind TokenKind, text string, negative bool) bool {
	switch kind {
	case tokTinyInt:
		digits := text[:len(text)-1]
		if negative {
			digits = "-" + digits
		}
		v, err := strconv.ParseInt(digits, 10, 8)
		return err == nil && v >= math.MinInt8 && v <= math.MaxInt8
	case tokSmallInt:
		digits := text[:len(text)-1]
		if negative {
			digits = "-" + digits
		}
		v, err := strconv.ParseInt(digits, 10, 16)
		return err == nil && v >= math.MinInt16 && v <= math.MaxInt16
	case tokBigInt:
		digits := text[:len(text)-1]
		if negative {
			digits = "-" + digits
		}
		_, err := strconv.ParseInt(digits, 10, 64)
		return err == nil
	case tokFloat:
		return decimalMagnitudeWithinBound(text[:len(text)-1], sparkMaxFloatRat)
	case tokDouble:
		return decimalMagnitudeWithinBound(text[:len(text)-1], sparkMaxDoubleRat)
	case tokExponent:
		return decimalMagnitudeWithinBound(text, sparkMaxDoubleRat)
	case tokBigDecimal:
		num := text[:len(text)-2]
		return decimalPrecisionWithinLimit(num, 38)
	case tokInt:
		trimmed := strings.TrimLeft(text, "0")
		return len(trimmed) <= 38
	case tokDecimal:
		return decimalPrecisionWithinLimit(text, 38)
	}
	return true
}

// Spark v4.0.5 AstBuilder.numericLiteral compares the exact decimal literal
// against BigDecimal(Float.MaxValue.toDouble) = 3.4028234663852886E38 and
// BigDecimal(Double.MaxValue) = 1.7976931348623157E308 before float conversion.
var (
	sparkMaxFloatRat, _  = new(big.Rat).SetString("3.4028234663852886e38")
	sparkMaxDoubleRat, _ = new(big.Rat).SetString("1.7976931348623157e308")
)

func decimalMagnitudeWithinBound(s string, maxBound *big.Rat) bool {
	mantissa := s
	exp := 0
	if idx := strings.IndexAny(s, "eE"); idx >= 0 {
		mantissa = s[:idx]
		e, err := strconv.Atoi(s[idx+1:])
		if err != nil {
			// Overflowing exponent: only valid if mantissa is zero.
			return isZeroMantissa(mantissa)
		}
		exp = e
	}
	if isZeroMantissa(mantissa) {
		return true
	}
	// Quick exponent guard before arbitrary-precision big.Rat construction.
	if exp > 400 {
		return false
	}
	if exp < -400 {
		return true
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return false
	}
	if r.Sign() < 0 {
		r.Neg(r)
	}
	return r.Cmp(maxBound) <= 0
}

func isZeroMantissa(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '1' && s[i] <= '9' {
			return false
		}
	}
	return true
}

func decimalPrecisionWithinLimit(s string, maxPrec int) bool {
	mantissa := s
	exp := 0
	if idx := strings.IndexAny(s, "eE"); idx >= 0 {
		mantissa = s[:idx]
		e, err := strconv.Atoi(s[idx+1:])
		if err != nil {
			return false
		}
		exp = e
	}
	intPart, fracPart, hasDot := strings.Cut(mantissa, ".")
	if !hasDot {
		fracPart = ""
	}
	digits := strings.TrimLeft(intPart+fracPart, "0")
	scale := len(fracPart) - exp
	if len(digits) == 0 {
		return scale <= maxPrec && -scale <= maxPrec
	}
	// Spark computes BigDecimal precision as max(precision, scale) when scale >= 0,
	// or precision + (-scale) when scale < 0 (unscaled trailing zeros).
	prec := len(digits)
	if scale < 0 {
		prec += -scale
	} else if scale > prec {
		prec = scale
	}
	return prec <= maxPrec && scale <= maxPrec
}

// validateTypedLiteral checks Spark v4.0.5 AstBuilder.visitTypeConstructor
// parse-time validation for X, DATE, TIMESTAMP, TIMESTAMP_LTZ, TIMESTAMP_NTZ,
// and INTERVAL typed literals.
func validateTypedLiteral(kind TokenKind, rawLit string) bool {
	val := unquoteStringLit(rawLit)
	switch kind {
	case kwBINARY_HEX:
		for i := 0; i < len(val); i++ {
			c := val[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
		return true
	case kwDATE:
		return isValidSparkDate(val)
	case kwTIME:
		return isValidTime(val)
	case kwTIMESTAMP, kwTIMESTAMP_LTZ, kwTIMESTAMP_NTZ:
		return isValidSparkTimestamp(val, kind == kwTIMESTAMP_NTZ)
	case kwINTERVAL:
		return isValidSparkIntervalString(val)
	}
	return false
}

// isValidTime checks a TIME literal: [T]h[h]:m[m][:s[s][.fraction]] [AM | PM]
// with at most nine digits of fraction (data-types/time-type).
func isValidTime(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	largest := 23
	if clock, ok := strings.CutSuffix(s, "M"); ok {
		if !strings.HasSuffix(clock, "A") && !strings.HasSuffix(clock, "P") {
			return false
		}
		s, largest = strings.TrimSpace(clock[:len(clock)-1]), 12
	}
	parts := strings.Split(strings.TrimPrefix(s, "T"), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return false
	}
	if len(parts) == 3 {
		seconds, fraction, _ := strings.Cut(parts[2], ".")
		if len(fraction) > 9 || strings.Trim(fraction, "0123456789") != "" {
			return false
		}
		parts[2] = seconds
	}
	for i, part := range parts {
		most := 59
		if i == 0 {
			most = largest
		}
		if n, ok := parseDigits(part, 1, 2); !ok || n > most || i == 0 && largest == 12 && n == 0 {
			return false
		}
	}
	return true
}

// isValidSparkConditionName checks Spark v4.0.5 AstBuilder.assertConditionName:
// decoded condition name must be non-empty ASCII [A-Za-z0-9_]+ regardless of quoting.
func isValidSparkConditionName(raw string) bool {
	if isQualifiedIdent(raw) {
		return false
	}
	decoded := exactIdentName(raw)
	if decoded == "" {
		return false
	}
	for i := 0; i < len(decoded); i++ {
		c := decoded[i]
		ok := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_'
		if !ok {
			return false
		}
	}
	return true
}

// isSpecialSparkDateTime reports whether s is a word for a time, after which a
// time zone may follow, but for now.
func isSpecialSparkDateTime(s string) bool {
	zone := strings.TrimLeft(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	word := strings.ToLower(s[:len(s)-len(zone)])
	switch word {
	case "now":
		return zone == ""
	case "epoch", "today", "tomorrow", "yesterday":
		_, ok := parseSparkTimezoneOffset(strings.TrimSpace(zone), 2000, 1, 1, 0, 0, 0)
		return ok || zone == ""
	}
	return false
}

func isValidSparkDate(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if isSpecialSparkDateTime(s) {
		return true
	}
	// Anything may follow a whole date.
	if date, _, ok := cutSparkDate(s); ok {
		s = date
	}
	return isValidSparkNumericDate(s)
}

// cutSparkDate cuts the date, of a year, a month and a day, from what a blank or
// a T separates from it.
func cutSparkDate(s string) (date, rest string, ok bool) {
	at := strings.IndexAny(s, " T")
	if at < 0 || strings.Count(strings.TrimPrefix(s[:at], "-"), "-") != 2 {
		return s, "", false
	}
	return s[:at], s[at+1:], true
}

func isValidSparkNumericDate(s string) bool {
	year, month, day, ok := parseSparkNumericDate(s)
	if !ok {
		return false
	}
	days := daysFromCivil(year, int64(month), int64(day))
	return days >= math.MinInt32 && days <= math.MaxInt32
}

func parseSparkNumericDate(s string) (year int64, month, day int, ok bool) {
	// Optional leading sign for +/-YYYY.
	sign := int64(1)
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	}
	parts := strings.Split(s, "-")
	if len(parts) < 1 || len(parts) > 3 {
		return 0, 0, 0, false
	}
	y, ok := parseDigits(parts[0], 4, 7)
	if !ok {
		return 0, 0, 0, false
	}
	year = sign * int64(y)
	if len(parts) == 1 {
		return year, 1, 1, true
	}
	month, ok = parseDigits(parts[1], 1, 2)
	if !ok || month < 1 || month > 12 {
		return 0, 0, 0, false
	}
	if len(parts) == 2 {
		return year, month, 1, true
	}
	day, ok = parseDigits(parts[2], 1, 2)
	if !ok || day < 1 || day > daysInMonth(int(year), month) {
		return 0, 0, 0, false
	}
	return year, month, day, true
}

// daysFromCivil returns days since 1970-01-01 in the proleptic Gregorian
// calendar (ISO 8601 astronomical year numbering where year 0 = 1 BCE,
// matching java.time.LocalDate and Spark's DateTimeUtils).
func daysFromCivil(y, m, d int64) int64 {
	if m <= 2 {
		y--
	}
	era := y / 400
	if y < 0 && y%400 != 0 {
		era--
	}
	yoe := y - era*400
	mp := m - 3
	if mp < 0 {
		mp += 12
	}
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// sparkClock is the time of a timestamp literal: a zone can follow the seconds
// alone, and a fraction can have any number of digits, or none.
var sparkClock = regexp.MustCompile(`^(\d{1,2})(?::(\d{1,2})(?::(\d{1,2})(?:\.(\d*))?(.*))?)?$`)

// isValidSparkTimestamp checks a TIMESTAMP literal, or with isNTZ one of
// TIMESTAMP_NTZ, which needs a date.
func isValidSparkTimestamp(s string, isNTZ bool) bool {
	s = strings.TrimSpace(s)
	if isSpecialSparkDateTime(s) {
		return true
	}
	date, clock, hasClock := cutSparkDate(s)
	year, month, day := int64(1970), 1, 1
	if at := strings.IndexByte(s, ':'); !hasClock && !isNTZ && (at == 1 || at == 2 || at > 0 && s[0] == 'T') {
		clock, hasClock = strings.TrimPrefix(s, "T"), true // of today
	} else {
		var ok bool
		if year, month, day, ok = parseSparkNumericDate(date); !ok {
			return false
		}
	}
	var h, m, sec int
	var fracMicros, offsetSec int64
	if hasClock {
		parts := sparkClock.FindStringSubmatch(clock)
		if parts == nil {
			return false
		}
		h, _ = strconv.Atoi(parts[1])
		m, _ = strconv.Atoi(parts[2])
		sec, _ = strconv.Atoi(parts[3])
		if h > 23 || m > 59 || sec > 59 {
			return false
		}
		fracMicros = parseFracToMicros(parts[4])
		if zone := strings.TrimSpace(parts[5]); zone != "" {
			var ok bool
			if offsetSec, ok = parseSparkTimezoneOffset(zone, year, month, day, h, m, sec); !ok {
				return false
			}
		}
	}
	days := daysFromCivil(year, int64(month), int64(day))
	totalSec := new(big.Int).Mul(big.NewInt(days), big.NewInt(86400))
	totalSec.Add(totalSec, big.NewInt(int64(h*3600+m*60+sec)-offsetSec))
	totalUS := new(big.Int).Mul(totalSec, big.NewInt(1_000_000))
	totalUS.Add(totalUS, big.NewInt(fracMicros))
	_, valid := checkedInt64(totalUS)
	return valid
}

// sparkShortZoneIDs mirrors Java's java.time.ZoneId.SHORT_IDS accepted by
// Apache Spark's SparkDateTimeUtils.getZoneId.
var sparkShortZoneIDs = map[string]string{
	"ACT": "Australia/Darwin",
	"AET": "Australia/Sydney",
	"AGT": "America/Argentina/Buenos_Aires",
	"ART": "Africa/Cairo",
	"AST": "America/Anchorage",
	"BET": "America/Sao_Paulo",
	"BST": "Asia/Dhaka",
	"CAT": "Africa/Harare",
	"CNT": "America/St_Johns",
	"CST": "America/Chicago",
	"CTT": "Asia/Shanghai",
	"EAT": "Africa/Addis_Ababa",
	"ECT": "Europe/Paris",
	"EST": "-05:00",
	"HST": "-10:00",
	"IET": "America/Indiana/Indianapolis",
	"IST": "Asia/Kolkata",
	"JST": "Asia/Tokyo",
	"MIT": "Pacific/Apia",
	"MST": "-07:00",
	"NET": "Asia/Yerevan",
	"NST": "Pacific/Auckland",
	"PLT": "Asia/Karachi",
	"PNT": "America/Phoenix",
	"PRT": "America/Puerto_Rico",
	"PST": "America/Los_Angeles",
	"SST": "Pacific/Guadalcanal",
	"VST": "Asia/Ho_Chi_Minh",
}

func parseSparkTimezoneOffset(tz string, year int64, month, day, h, m, sec int) (int64, bool) {
	if tz == "" {
		return 0, false
	}
	if tz == "Z" {
		return 0, true
	}
	// Prefix UTC / GMT / UT with optional offset (e.g. `UTC`, `UTC+08:00`, `GMT-5`).
	for _, prefix := range []string{"UTC", "GMT", "UT"} {
		if strings.HasPrefix(tz, prefix) {
			rest := tz[len(prefix):]
			if rest == "" {
				return 0, true
			}
			return parseSparkZoneOffsetSeconds(rest)
		}
	}
	if tz[0] == '+' || tz[0] == '-' {
		return parseSparkZoneOffsetSeconds(tz)
	}
	if mapped, ok := sparkShortZoneIDs[tz]; ok {
		if mapped[0] == '+' || mapped[0] == '-' {
			return parseSparkZoneOffsetSeconds(mapped)
		}
		tz = mapped
	}
	// Reject Go's special "Local" sentinel and check IANA zone names.
	if strings.EqualFold(tz, "Local") {
		return 0, false
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return 0, false
	}
	_, off := time.Date(int(year), time.Month(month), day, h, m, sec, 0, loc).Zone()
	return int64(off), true
}

// parseSparkZoneOffsetSeconds validates Java ZoneOffset / Spark timezone
// offsets (±H, ±HH, ±H:MM, ±HH:MM, ±HHMM, ±HH:MM:SS, ±HHMMSS within
// [-18:00:00, +18:00:00]) and returns the signed offset in seconds.
func parseSparkZoneOffsetSeconds(s string) (int64, bool) {
	if len(s) < 2 || (s[0] != '+' && s[0] != '-') {
		return 0, false
	}
	sign := int64(1)
	if s[0] == '-' {
		sign = -1
	}
	body := s[1:]
	var h, m, sec int
	var ok bool
	if strings.ContainsRune(body, ':') {
		parts := strings.Split(body, ":")
		if len(parts) < 2 || len(parts) > 3 {
			return 0, false
		}
		h, ok = parseDigits(parts[0], 1, 2)
		if !ok {
			return 0, false
		}
		m, ok = parseDigits(parts[1], 2, 2)
		if !ok || m > 59 {
			return 0, false
		}
		if len(parts) == 3 {
			sec, ok = parseDigits(parts[2], 2, 2)
			if !ok || sec > 59 {
				return 0, false
			}
		}
	} else {
		switch len(body) {
		case 1, 2:
			h, ok = parseDigits(body, 1, 2)
			if !ok {
				return 0, false
			}
		case 4:
			h, ok = parseDigits(body[:2], 2, 2)
			if !ok {
				return 0, false
			}
			m, ok = parseDigits(body[2:], 2, 2)
			if !ok || m > 59 {
				return 0, false
			}
		case 6:
			h, ok = parseDigits(body[:2], 2, 2)
			if !ok {
				return 0, false
			}
			m, ok = parseDigits(body[2:4], 2, 2)
			if !ok || m > 59 {
				return 0, false
			}
			sec, ok = parseDigits(body[4:], 2, 2)
			if !ok || sec > 59 {
				return 0, false
			}
		default:
			return 0, false
		}
	}
	total := int64(h*3600 + m*60 + sec)
	if total > 18*3600 {
		return 0, false
	}
	return sign * total, true
}

func parseDigits(s string, minLen, maxLen int) (int, bool) {
	if len(s) < minLen || len(s) > maxLen {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			return 29
		}
		return 28
	}
	return 0
}

var (
	bigMinInt32 = big.NewInt(math.MinInt32)
	bigMaxInt32 = big.NewInt(math.MaxInt32)
	bigMinInt64 = big.NewInt(math.MinInt64)
	bigMaxInt64 = big.NewInt(math.MaxInt64)
)

func checkedInt32(v *big.Int) (int64, bool) {
	if v.Cmp(bigMinInt32) < 0 || v.Cmp(bigMaxInt32) > 0 {
		return 0, false
	}
	return v.Int64(), true
}

func checkedInt64(v *big.Int) (int64, bool) {
	if v.Cmp(bigMinInt64) < 0 || v.Cmp(bigMaxInt64) > 0 {
		return 0, false
	}
	return v.Int64(), true
}

func checkedAddInt32(a, b int64) (int64, bool) {
	sum := a + b
	if sum < math.MinInt32 || sum > math.MaxInt32 {
		return 0, false
	}
	return sum, true
}

func checkedAddInt64(a, b int64) (int64, bool) {
	sum := new(big.Int).Add(big.NewInt(a), big.NewInt(b))
	return checkedInt64(sum)
}

func parseUnsignedBigInt(s string) (*big.Int, bool) {
	if s == "" {
		return nil, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, false
		}
	}
	v, ok := new(big.Int).SetString(s, 10)
	return v, ok
}

// intervalUnitDuration computes the checked (months, microseconds) duration of
// a single multi-unit interval term, matching Spark v4.0.5's int32 month and
// int64 microsecond bounds.
func intervalUnitDuration(sign int64, numStr string, unit TokenKind) (months int64, micros int64, ok bool) {
	s := numStr
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		sign = -sign
		s = s[1:]
	}
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	v := new(big.Int)
	if intPart != "" {
		parsed, valid := parseUnsignedBigInt(intPart)
		if !valid {
			return 0, 0, false
		}
		v = parsed
	}
	const secUS int64 = 1_000_000
	applySign := func(mag *big.Int) *big.Int {
		if sign < 0 {
			return new(big.Int).Neg(mag)
		}
		return mag
	}
	switch unit {
	case kwYEAR, kwYEARS:
		m, valid := checkedInt32(applySign(new(big.Int).Mul(v, big.NewInt(12))))
		return m, 0, valid
	case kwMONTH, kwMONTHS:
		m, valid := checkedInt32(applySign(v))
		return m, 0, valid
	case kwMICROSECOND, kwMICROSECONDS:
		// Spark parses microsecond magnitude before applying sign, rejecting
		// -9223372036854775808 MICROSECOND as well as positive overflow.
		if v.Cmp(bigMaxInt64) > 0 {
			return 0, 0, false
		}
		us, valid := checkedInt64(applySign(v))
		return 0, us, valid
	case kwMILLISECOND, kwMILLISECONDS:
		us, valid := checkedInt64(applySign(new(big.Int).Mul(v, big.NewInt(1_000))))
		return 0, us, valid
	case kwSECOND, kwSECONDS:
		mag := new(big.Int).Mul(v, big.NewInt(secUS))
		if hasDot && fracPart != "" {
			mag.Add(mag, big.NewInt(parseFracToMicros(fracPart)))
		}
		us, valid := checkedInt64(applySign(mag))
		return 0, us, valid
	case kwMINUTE, kwMINUTES:
		us, valid := checkedInt64(applySign(new(big.Int).Mul(v, big.NewInt(60*secUS))))
		return 0, us, valid
	case kwHOUR, kwHOURS:
		us, valid := checkedInt64(applySign(new(big.Int).Mul(v, big.NewInt(3600*secUS))))
		return 0, us, valid
	case kwDAY, kwDAYS:
		us, valid := checkedInt64(applySign(new(big.Int).Mul(v, big.NewInt(86400*secUS))))
		return 0, us, valid
	case kwWEEK, kwWEEKS:
		us, valid := checkedInt64(applySign(new(big.Int).Mul(v, big.NewInt(7*86400*secUS))))
		return 0, us, valid
	}
	return 0, 0, false
}

func isValidSparkIntervalString(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	// Strip optional leading "interval " prefix (Spark allows INTERVAL 'interval 1 day').
	fields := strings.Fields(s)
	if len(fields) > 0 && strings.EqualFold(fields[0], "interval") {
		fields = fields[1:]
	}
	// Blanks may follow a sign.
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "-" || fields[i] == "+" {
			fields = slices.Replace(fields, i, i+2, fields[i]+fields[i+1])
		}
	}
	if len(fields) == 0 || len(fields)%2 != 0 {
		return false
	}
	var totalMonths, totalMicros int64
	hasYearMonth := false
	hasDayTime := false
	for i := 0; i < len(fields); i += 2 {
		numStr, unitStr := fields[i], strings.ToUpper(fields[i+1])
		unitKind := lookupKeyword(unitStr)
		if !isSupportedMultiUnit(unitKind) {
			return false
		}
		switch unitKind {
		case kwYEAR, kwYEARS, kwMONTH, kwMONTHS:
			hasYearMonth = true
		default:
			hasDayTime = true
		}
		if hasYearMonth && hasDayTime {
			return false
		}
		if !isValidMultiUnitNumber(numStr, unitKind) {
			return false
		}
		m, us, ok := intervalUnitDuration(1, numStr, unitKind)
		if !ok {
			return false
		}
		totalMonths, ok = checkedAddInt32(totalMonths, m)
		if !ok {
			return false
		}
		totalMicros, ok = checkedAddInt64(totalMicros, us)
		if !ok {
			return false
		}
	}
	return true
}

func isSupportedMultiUnit(k TokenKind) bool {
	switch k {
	case kwMICROSECOND, kwMICROSECONDS,
		kwMILLISECOND, kwMILLISECONDS,
		kwSECOND, kwSECONDS,
		kwMINUTE, kwMINUTES,
		kwHOUR, kwHOURS,
		kwDAY, kwDAYS,
		kwWEEK, kwWEEKS,
		kwMONTH, kwMONTHS,
		kwYEAR, kwYEARS:
		return true
	}
	return false
}

func isValidMultiUnitNumber(s string, unit TokenKind) bool {
	if s == "" {
		return false
	}
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		if unit != kwSECOND && unit != kwSECONDS {
			return false
		}
		left, right := s[:dot], s[dot+1:]
		if left == "" && right == "" {
			return false
		}
		for i := 0; i < len(left); i++ {
			if left[i] < '0' || left[i] > '9' {
				return false
			}
		}
		for i := 0; i < len(right); i++ {
			if right[i] < '0' || right[i] > '9' {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	_, ok := new(big.Int).SetString(s, 10)
	return ok
}

// parseUnitToUnitIntervalValue validates Spark's from-to interval string literal
// and returns its checked duration in (months, microseconds).
func parseUnitToUnitIntervalValue(val string, fromUnit, toUnit TokenKind, outerSign int64) (months int64, micros int64, ok bool) {
	s := strings.TrimSpace(val)
	if s == "" {
		return 0, 0, false
	}
	sign := outerSign
	if s[0] == '+' {
		s = s[1:]
	} else if s[0] == '-' {
		sign = -sign
		s = s[1:]
	}
	const secUS int64 = 1_000_000
	applySign := func(mag *big.Int) *big.Int {
		if sign < 0 {
			return new(big.Int).Neg(mag)
		}
		return mag
	}
	switch {
	case fromUnit == kwYEAR && toUnit == kwMONTH:
		parts := strings.Split(s, "-")
		if len(parts) != 2 {
			return 0, 0, false
		}
		y, ok1 := parseUnsignedBigInt(parts[0])
		m, ok2 := parseDigits(parts[1], 1, 2)
		if !ok1 || !ok2 || m < 0 || m > 11 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(y, big.NewInt(12))
		total.Add(total, big.NewInt(int64(m)))
		res, valid := checkedInt32(applySign(total))
		return res, 0, valid

	case fromUnit == kwDAY && toUnit == kwHOUR:
		parts := strings.Split(s, " ")
		if len(parts) != 2 {
			return 0, 0, false
		}
		d, ok1 := parseUnsignedBigInt(parts[0])
		h, ok2 := parseDigits(parts[1], 1, 2)
		if !ok1 || !ok2 || h < 0 || h > 23 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(d, big.NewInt(86400*secUS))
		total.Add(total, big.NewInt(int64(h)*3600*secUS))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid

	case fromUnit == kwDAY && toUnit == kwMINUTE:
		parts := strings.Split(s, " ")
		if len(parts) != 2 {
			return 0, 0, false
		}
		d, ok1 := parseUnsignedBigInt(parts[0])
		hm := strings.Split(parts[1], ":")
		if !ok1 || len(hm) != 2 {
			return 0, 0, false
		}
		h, ok2 := parseDigits(hm[0], 1, 2)
		m, ok3 := parseDigits(hm[1], 1, 2)
		if !ok2 || !ok3 || h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(d, big.NewInt(86400*secUS))
		total.Add(total, big.NewInt((int64(h)*3600+int64(m)*60)*secUS))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid

	case fromUnit == kwDAY && toUnit == kwSECOND:
		parts := strings.Split(s, " ")
		if len(parts) != 2 {
			return 0, 0, false
		}
		d, ok1 := parseUnsignedBigInt(parts[0])
		hms := strings.Split(parts[1], ":")
		if !ok1 || len(hms) != 3 {
			return 0, 0, false
		}
		h, ok2 := parseDigits(hms[0], 1, 2)
		m, ok3 := parseDigits(hms[1], 1, 2)
		secMicros, ok4 := parseSecondsMicros(hms[2])
		if !ok2 || !ok3 || !ok4 || h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(d, big.NewInt(86400*secUS))
		total.Add(total, big.NewInt((int64(h)*3600+int64(m)*60)*secUS+secMicros))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid

	case fromUnit == kwHOUR && toUnit == kwMINUTE:
		hm := strings.Split(s, ":")
		if len(hm) != 2 {
			return 0, 0, false
		}
		h, ok1 := parseUnsignedBigInt(hm[0])
		m, ok2 := parseDigits(hm[1], 1, 2)
		if !ok1 || !ok2 || m < 0 || m > 59 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(h, big.NewInt(3600*secUS))
		total.Add(total, big.NewInt(int64(m)*60*secUS))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid

	case fromUnit == kwHOUR && toUnit == kwSECOND:
		hms := strings.Split(s, ":")
		if len(hms) != 3 {
			return 0, 0, false
		}
		h, ok1 := parseUnsignedBigInt(hms[0])
		m, ok2 := parseDigits(hms[1], 1, 2)
		secMicros, ok3 := parseSecondsMicros(hms[2])
		if !ok1 || !ok2 || !ok3 || m < 0 || m > 59 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(h, big.NewInt(3600*secUS))
		total.Add(total, big.NewInt(int64(m)*60*secUS+secMicros))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid

	case fromUnit == kwMINUTE && toUnit == kwSECOND:
		ms := strings.Split(s, ":")
		if len(ms) != 2 {
			return 0, 0, false
		}
		m, ok1 := parseUnsignedBigInt(ms[0])
		secMicros, ok2 := parseSecondsMicros(ms[1])
		if !ok1 || !ok2 {
			return 0, 0, false
		}
		total := new(big.Int).Mul(m, big.NewInt(60*secUS))
		total.Add(total, big.NewInt(secMicros))
		res, valid := checkedInt64(applySign(total))
		return 0, res, valid
	}
	return 0, 0, false
}

// parseSecondsMicros parses SS[.fffffffff] (0 <= SS <= 59) and returns total microseconds.
func parseSecondsMicros(s string) (int64, bool) {
	secPart, fracPart, hasDot := strings.Cut(s, ".")
	sec, ok := parseDigits(secPart, 1, 2)
	if !ok || sec < 0 || sec > 59 {
		return 0, false
	}
	var fracMicros int64
	if hasDot {
		if len(fracPart) == 0 || len(fracPart) > 9 {
			return 0, false
		}
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] < '0' || fracPart[i] > '9' {
				return 0, false
			}
		}
		fracMicros = parseFracToMicros(fracPart)
	}
	return int64(sec)*1_000_000 + fracMicros, true
}

// parseFracToMicros converts a decimal fraction string (digits after '.') to
// microseconds (truncated/padded to 6 digits, matching Spark's microsecond precision).
func parseFracToMicros(frac string) int64 {
	var us int64
	for i := 0; i < 6; i++ {
		us *= 10
		if i < len(frac) {
			us += int64(frac[i] - '0')
		}
	}
	return us
}
