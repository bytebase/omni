package analysis

import (
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// maxLiteralBytes keeps each literal of a long string within Oracle's
// 4,000-byte text literal limit, with room for quotes the literal doubles and
// for a database character set that encodes the text in more bytes.
const maxLiteralBytes = 2000

// QuoteIdentifier quotes name in double quotes. Oracle names cannot contain
// '"', so doubling one leaves a name the server rejects.
func (engine) QuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// StringLiteral writes s as an Oracle string literal, or a string too long for
// one as a concatenation of CLOB pieces.
func (engine) StringLiteral(s string) (string, error) {
	if len(s) <= maxLiteralBytes {
		return quoteString(s), nil
	}
	var pieces []string
	for s != "" {
		n := min(len(s), maxLiteralBytes)
		for n > 0 && n < len(s) && !utf8.RuneStart(s[n]) {
			n--
		}
		if n == 0 {
			n = min(len(s), maxLiteralBytes)
		}
		pieces = append(pieces, "TO_CLOB("+quoteString(s[:n])+")")
		s = s[n:]
	}
	return strings.Join(pieces, " || "), nil
}

// BytesLiteral writes b as a RAW value decoded from hexadecimal.
func (engine) BytesLiteral(b []byte) string {
	return "HEXTORAW('" + hex.EncodeToString(b) + "')"
}

func quoteString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
