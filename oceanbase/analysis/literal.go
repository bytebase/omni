package analysis

import (
	"encoding/hex"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// stringEscaper writes backslash escapes for NUL, line breaks and Ctrl-Z, as
// mysqldump does, which assumes a sql_mode without NO_BACKSLASH_ESCAPES.
var stringEscaper = strings.NewReplacer(`\`, `\\`, "'", "''", "\x00", `\0`, "\n", `\n`, "\r", `\r`, "\x1a", `\Z`)

// QuoteIdentifier quotes name in backticks, doubling any backtick in it.
func (engine) QuoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// StringLiteral writes s as an OceanBase MySQL-mode string literal.
func (engine) StringLiteral(s string) (string, error) {
	return "'" + stringEscaper.Replace(s) + "'", nil
}

// BytesLiteral writes b as a hexadecimal literal, which, unlike 0x, can be empty.
func (engine) BytesLiteral(b []byte) string {
	return "X'" + hex.EncodeToString(b) + "'"
}
