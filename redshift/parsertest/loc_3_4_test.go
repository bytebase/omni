package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Section 3.4: Publication & subscription nodes ---

func TestLocRuleStmt(t *testing.T) {
	sql := "CREATE RULE myrule AS ON INSERT TO t DO INSTEAD NOTHING"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RuleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocRuleStmtOrReplace(t *testing.T) {
	sql := "CREATE OR REPLACE RULE myrule AS ON INSERT TO t DO INSTEAD NOTHING"
	list, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := list.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.RuleStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}
