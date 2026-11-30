package analysis

import (
	"encoding/hex"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// stringEscaper doubles a quote, and repeats the line break after a backslash
// that ends a line: SQL Server drops a backslash and the line break after it
// as a line continuation.
var stringEscaper = strings.NewReplacer("'", "''", "\\\r\n", "\\\\\r\n\r\n", "\\\n", "\\\\\n\n")

// QuoteIdentifier quotes name in double quotes, doubling any '"' in it.
func (engine) QuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// StringLiteral writes s as a Unicode string literal, which keeps characters
// outside the database's code page.
func (engine) StringLiteral(s string) (string, error) {
	return "N'" + stringEscaper.Replace(s) + "'", nil
}

// BytesLiteral writes b as a binary constant.
func (engine) BytesLiteral(b []byte) string {
	return "0x" + hex.EncodeToString(b)
}
