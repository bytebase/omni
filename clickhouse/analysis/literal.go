package analysis

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// QuoteIdentifier quotes name in backticks, in which a backslash escapes the
// character after it.
func (engine) QuoteIdentifier(name string) string {
	return quoteIdentifier(name)
}

// StringLiteral writes s as a ClickHouse string literal. A ClickHouse string
// holds any bytes, so a byte that is not UTF-8 is written as a hexadecimal
// escape.
func (engine) StringLiteral(s string) (string, error) {
	var b strings.Builder
	b.WriteByte('\'')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '\\' || r == '\'':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == 0:
			b.WriteString(`\0`)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	b.WriteByte('\'')
	return b.String(), nil
}

// BytesLiteral writes b as a string literal of hexadecimal escapes, since
// ClickHouse keeps binary data in strings.
func (engine) BytesLiteral(b []byte) string {
	var sb strings.Builder
	sb.WriteByte('\'')
	for _, c := range b {
		fmt.Fprintf(&sb, `\x%02x`, c)
	}
	sb.WriteByte('\'')
	return sb.String()
}
