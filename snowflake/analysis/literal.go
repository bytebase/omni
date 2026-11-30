package analysis

import (
	"encoding/hex"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// stringEscaper escapes a backslash, which Snowflake reads as an escape, and
// writes NUL as a hexadecimal escape.
var stringEscaper = strings.NewReplacer(`\`, `\\`, "'", "''", "\x00", `\x00`)

// QuoteIdentifier quotes name in double quotes, doubling any '"' in it.
func (engine) QuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// StringLiteral writes s as a Snowflake string literal.
func (engine) StringLiteral(s string) (string, error) {
	return "'" + stringEscaper.Replace(s) + "'", nil
}

// BytesLiteral writes b as a BINARY value decoded from hexadecimal.
func (engine) BytesLiteral(b []byte) string {
	return "TO_BINARY('" + hex.EncodeToString(b) + "', 'HEX')"
}
