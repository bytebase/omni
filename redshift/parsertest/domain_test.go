package parsertest

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// TestCreateDomainBasic tests: CREATE DOMAIN d AS integer
func TestCreateDomainBasic(t *testing.T) {
	input := "CREATE DOMAIN d AS integer"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if result == nil || len(result.Items) != 1 {
		t.Fatal("expected 1 statement")
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Domainname == nil || len(stmt.Domainname.Items) != 1 {
		t.Fatal("expected 1 name component")
	}
	if stmt.Domainname.Items[0].(*nodes.String).Str != "d" {
		t.Errorf("expected domain name 'd', got %q", stmt.Domainname.Items[0].(*nodes.String).Str)
	}
	if stmt.Typname == nil {
		t.Fatal("expected type name to be set")
	}
}

// TestCreateDomainSchemaQualified tests: CREATE DOMAIN myschema.d AS text
func TestCreateDomainSchemaQualified(t *testing.T) {
	input := "CREATE DOMAIN myschema.d AS text"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Domainname == nil || len(stmt.Domainname.Items) != 2 {
		t.Fatalf("expected 2 name components, got %d", stmt.Domainname.Len())
	}
	if stmt.Domainname.Items[0].(*nodes.String).Str != "myschema" {
		t.Errorf("expected 'myschema', got %q", stmt.Domainname.Items[0].(*nodes.String).Str)
	}
	if stmt.Domainname.Items[1].(*nodes.String).Str != "d" {
		t.Errorf("expected 'd', got %q", stmt.Domainname.Items[1].(*nodes.String).Str)
	}
}

// TestCreateDomainNotNull tests: CREATE DOMAIN d AS integer NOT NULL
func TestCreateDomainNotNull(t *testing.T) {
	input := "CREATE DOMAIN d AS integer NOT NULL"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Constraints == nil || len(stmt.Constraints.Items) != 1 {
		t.Fatalf("expected 1 constraint, got %d", stmt.Constraints.Len())
	}
	c := stmt.Constraints.Items[0].(*nodes.Constraint)
	if c.Contype != nodes.CONSTR_NOTNULL {
		t.Errorf("expected CONSTR_NOTNULL, got %d", c.Contype)
	}
}

// TestCreateDomainDefault tests: CREATE DOMAIN d AS text DEFAULT 'hello'
func TestCreateDomainDefault(t *testing.T) {
	input := "CREATE DOMAIN d AS text DEFAULT 'hello'"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Constraints == nil || len(stmt.Constraints.Items) != 1 {
		t.Fatalf("expected 1 constraint, got %d", stmt.Constraints.Len())
	}
	c := stmt.Constraints.Items[0].(*nodes.Constraint)
	if c.Contype != nodes.CONSTR_DEFAULT {
		t.Errorf("expected CONSTR_DEFAULT, got %d", c.Contype)
	}
}

// TestCreateDomainCheck tests: CREATE DOMAIN d AS integer CHECK (VALUE > 0)
func TestCreateDomainCheck(t *testing.T) {
	input := "CREATE DOMAIN d AS integer CHECK (VALUE > 0)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Constraints == nil || len(stmt.Constraints.Items) != 1 {
		t.Fatalf("expected 1 constraint, got %d", stmt.Constraints.Len())
	}
	c := stmt.Constraints.Items[0].(*nodes.Constraint)
	if c.Contype != nodes.CONSTR_CHECK {
		t.Errorf("expected CONSTR_CHECK, got %d", c.Contype)
	}
}

// TestCreateDomainWithoutAs tests: CREATE DOMAIN d integer
func TestCreateDomainWithoutAs(t *testing.T) {
	input := "CREATE DOMAIN d integer"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.CreateDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.CreateDomainStmt, got %T", result.Items[0])
	}

	if stmt.Typname == nil {
		t.Fatal("expected type name to be set")
	}
}

// TestAlterDomainSetDefault tests: ALTER DOMAIN d SET DEFAULT 5
func TestAlterDomainSetDefault(t *testing.T) {
	input := "ALTER DOMAIN d SET DEFAULT 5"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'T' {
		t.Errorf("expected subtype 'T', got %c", stmt.Subtype)
	}
	if stmt.Def == nil {
		t.Fatal("expected Def to be set")
	}
}

// TestAlterDomainDropDefault tests: ALTER DOMAIN d DROP DEFAULT
func TestAlterDomainDropDefault(t *testing.T) {
	input := "ALTER DOMAIN d DROP DEFAULT"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'T' {
		t.Errorf("expected subtype 'T', got %c", stmt.Subtype)
	}
	if stmt.Def != nil {
		t.Error("expected Def to be nil for DROP DEFAULT")
	}
}

// TestAlterDomainSetNotNull tests: ALTER DOMAIN d SET NOT NULL
func TestAlterDomainSetNotNull(t *testing.T) {
	input := "ALTER DOMAIN d SET NOT NULL"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'O' {
		t.Errorf("expected subtype 'O', got %c", stmt.Subtype)
	}
}

// TestAlterDomainDropNotNull tests: ALTER DOMAIN d DROP NOT NULL
func TestAlterDomainDropNotNull(t *testing.T) {
	input := "ALTER DOMAIN d DROP NOT NULL"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'N' {
		t.Errorf("expected subtype 'N', got %c", stmt.Subtype)
	}
}

// TestAlterDomainAddConstraint tests: ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0)
func TestAlterDomainAddConstraint(t *testing.T) {
	input := "ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0)"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'C' {
		t.Errorf("expected subtype 'C', got %c", stmt.Subtype)
	}
	if stmt.Def == nil {
		t.Fatal("expected Def to be set")
	}
}

// TestAlterDomainDropConstraint tests: ALTER DOMAIN d DROP CONSTRAINT c
func TestAlterDomainDropConstraint(t *testing.T) {
	input := "ALTER DOMAIN d DROP CONSTRAINT c"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'X' {
		t.Errorf("expected subtype 'X', got %c", stmt.Subtype)
	}
	if stmt.Name != "c" {
		t.Errorf("expected name 'c', got %q", stmt.Name)
	}
}

// TestAlterDomainDropConstraintIfExistsCascade tests: ALTER DOMAIN d DROP CONSTRAINT IF EXISTS c CASCADE
func TestAlterDomainDropConstraintIfExistsCascade(t *testing.T) {
	input := "ALTER DOMAIN d DROP CONSTRAINT IF EXISTS c CASCADE"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'X' {
		t.Errorf("expected subtype 'X', got %c", stmt.Subtype)
	}
	if !stmt.MissingOk {
		t.Error("expected MissingOk to be true")
	}
	if stmt.Name != "c" {
		t.Errorf("expected name 'c', got %q", stmt.Name)
	}
	if stmt.Behavior != nodes.DROP_CASCADE {
		t.Errorf("expected DROP_CASCADE, got %d", stmt.Behavior)
	}
}

// TestAlterDomainValidateConstraint tests: ALTER DOMAIN d VALIDATE CONSTRAINT c
func TestAlterDomainValidateConstraint(t *testing.T) {
	input := "ALTER DOMAIN d VALIDATE CONSTRAINT c"

	result, err := parse(input)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	stmt, ok := result.Items[0].(*nodes.AlterDomainStmt)
	if !ok {
		t.Fatalf("expected *nodes.AlterDomainStmt, got %T", result.Items[0])
	}

	if stmt.Subtype != 'V' {
		t.Errorf("expected subtype 'V', got %c", stmt.Subtype)
	}
	if stmt.Name != "c" {
		t.Errorf("expected name 'c', got %q", stmt.Name)
	}
}
