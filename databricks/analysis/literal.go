package analysis

import (
	"encoding/hex"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/deparse"
)

var _ analysis.LiteralWriter = Engine

// QuoteIdentifier quotes name in backquotes, doubling any in it.
func (engine) QuoteIdentifier(name string) string { return deparse.QuoteIdentifier(name) }

// StringLiteral writes s as a string literal, in which a backslash escapes.
func (engine) StringLiteral(s string) (string, error) { return deparse.QuoteString(s), nil }

// BytesLiteral writes b as a hexadecimal BINARY literal.
func (engine) BytesLiteral(b []byte) string { return "X'" + hex.EncodeToString(b) + "'" }
