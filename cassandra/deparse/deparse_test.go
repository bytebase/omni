package deparse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestTypeOrder holds that a type comes after the ones it has, and that int and
// list< are none of them, though a type can have the name "int" or "list".
func TestTypeOrder(t *testing.T) {
	composite := func(name, field string) *metadatapb.CompositeTypeMetadata {
		return &metadatapb.CompositeTypeMetadata{Name: name, Attributes: []*metadatapb.CompositeTypeAttribute{{Name: "v", Type: field}}}
	}
	var order []string
	for _, stmt := range typeStatements([]*metadatapb.CompositeTypeMetadata{
		composite("a_base", "list<int>"), composite("a_top", `frozen<"Mixed">`),
		composite("int", "frozen<a_base>"), composite("list", "frozen<a_base>"), composite("Mixed", "text"),
	}) {
		order = append(order, strings.Fields(stmt)[2])
	}
	require.Equal(t, []string{"a_base", `"Mixed"`, "a_top", `"int"`, `"list"`}, order)
}
