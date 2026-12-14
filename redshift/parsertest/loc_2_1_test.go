package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Section 2.1: Type & operator definitions ---

func TestLocDefineStmtOperator(t *testing.T) {
	sql := "CREATE OPERATOR === (LEFTARG=int, RIGHTARG=int, FUNCTION=int4eq)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DefineStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocDefineStmtAggregate(t *testing.T) {
	sql := "CREATE AGGREGATE myagg(int) (SFUNC=int4pl, STYPE=int)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.DefineStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateOpClassStmt(t *testing.T) {
	sql := "CREATE OPERATOR CLASS myclass FOR TYPE int4 USING btree AS OPERATOR 1 <"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateOpClassStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocCreateOpClassItem(t *testing.T) {
	sql := "CREATE OPERATOR CLASS myclass FOR TYPE int4 USING btree AS OPERATOR 1 <"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateOpClassStmt)
	require.NotNil(t, stmt.Items)
	require.True(t, len(stmt.Items.Items) > 0)
	item := stmt.Items.Items[0].(*nodes.CreateOpClassItem)
	got := sql[item.Loc.Start:item.Loc.End]
	assert.Equal(t, "OPERATOR 1 <", got)
}

func TestLocCreateConversionStmt(t *testing.T) {
	sql := "CREATE CONVERSION myconv FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.CreateConversionStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterDefaultPrivilegesStmt(t *testing.T) {
	sql := "ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO public"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterDefaultPrivilegesStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}

func TestLocAlterOperatorStmt(t *testing.T) {
	sql := "ALTER OPERATOR ===(int4,int4) SET (RESTRICT=eqsel)"
	tree, err := parser.Parse(sql)
	require.NoError(t, err)
	raw := tree.Items[0].(*nodes.RawStmt)
	stmt := raw.Stmt.(*nodes.AlterOperatorStmt)
	got := sql[stmt.Loc.Start:stmt.Loc.End]
	assert.Equal(t, sql, got)
}
