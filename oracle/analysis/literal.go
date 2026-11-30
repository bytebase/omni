package analysis

import (
	"encoding/hex"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// QuoteIdentifier quotes name in double quotes. Oracle names cannot contain
// '"', so doubling one leaves a name the server rejects.
func (engine) QuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// StringLiteral writes s as an Oracle string literal.
func (engine) StringLiteral(s string) (string, error) {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'", nil
}

// BytesLiteral writes b as a RAW value decoded from hexadecimal.
func (engine) BytesLiteral(b []byte) string {
	return "HEXTORAW('" + hex.EncodeToString(b) + "')"
}
