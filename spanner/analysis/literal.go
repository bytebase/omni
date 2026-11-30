package analysis

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// QuoteIdentifier quotes name in backticks, escaping it as a string literal.
func (engine) QuoteIdentifier(name string) string {
	return "`" + escape(name, '`') + "`"
}

// StringLiteral writes s as a GoogleSQL string literal, which takes no doubled
// quote and no raw line break.
func (engine) StringLiteral(s string) (string, error) {
	return "'" + escape(s, '\'') + "'", nil
}

// BytesLiteral writes b as a bytes literal of hexadecimal escapes.
func (engine) BytesLiteral(b []byte) string {
	var sb strings.Builder
	sb.WriteString("B'")
	for _, c := range b {
		fmt.Fprintf(&sb, `\x%02x`, c)
	}
	sb.WriteByte('\'')
	return sb.String()
}

// escape writes the GoogleSQL escape of a backslash, of quote, of a line break
// and of NUL.
func escape(s string, quote byte) string {
	return strings.NewReplacer(`\`, `\\`, string(quote), `\`+string(quote), "\n", `\n`, "\r", `\r`, "\x00", `\x00`).Replace(s)
}
