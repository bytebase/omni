package analysis

import (
	"encoding/hex"
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// stringEscaper escapes a backslash, which Redshift reads as an escape even in
// a plain string literal.
var stringEscaper = strings.NewReplacer(`\`, `\\`, "'", "''")

// QuoteIdentifier quotes name in double quotes, doubling any '"' in it.
func (engine) QuoteIdentifier(name string) string {
	return quoteDatabaseIdentifier(name)
}

// StringLiteral writes s as a Redshift string literal.
func (engine) StringLiteral(s string) (string, error) {
	if strings.ContainsRune(s, 0) {
		return "", errors.New("a Redshift string cannot contain the NUL character")
	}
	return "'" + stringEscaper.Replace(s) + "'", nil
}

// BytesLiteral writes b as a VARBYTE value decoded from hexadecimal.
func (engine) BytesLiteral(b []byte) string {
	return "from_hex('" + hex.EncodeToString(b) + "')"
}
