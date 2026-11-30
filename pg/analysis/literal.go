package analysis

import (
	"encoding/hex"
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
)

var _ analysis.LiteralWriter = Engine

// QuoteIdentifier quotes name in double quotes, doubling any '"' in it.
func (engine) QuoteIdentifier(name string) string {
	return quoteIdentifier(name)
}

// StringLiteral writes s as a string literal, an escape string when s holds a
// backslash, so that standard_conforming_strings does not change its value.
func (engine) StringLiteral(s string) (string, error) {
	if strings.ContainsRune(s, 0) {
		return "", errors.New("a PostgreSQL string cannot contain the NUL character")
	}
	s = strings.ReplaceAll(s, "'", "''")
	if strings.Contains(s, `\`) {
		return `E'` + strings.ReplaceAll(s, `\`, `\\`) + "'", nil
	}
	return "'" + s + "'", nil
}

// BytesLiteral writes b as a bytea value decoded from hexadecimal.
func (engine) BytesLiteral(b []byte) string {
	return "decode('" + hex.EncodeToString(b) + "', 'hex')"
}
