package driver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/deparse"
	"github.com/bytebase/omni/snowflake/parser"
)

// statedTable is a table with clauses that only its CREATE states: the location
// of an external table, the partitions of an Iceberg table, how a dynamic table
// is initialized and what an interactive one refreshes from.
type statedTable struct {
	key   tableKey
	table *metadatapb.TableMetadata
	// external is the external table that table holds the columns and clauses of.
	external *metadatapb.ExternalTableMetadata
	// statement is what GET_DDL states, or nothing when the role may not read it.
	statement string
	// authored is what SHOW states of a table with a query: the CREATE as its author
	// wrote it, with the settings changed since.
	authored string
	// shown are the types of the columns that need SHOW COLUMNS, by name.
	shown map[string]*shownType
	// spelled are the columns of which spell read the type.
	spelled map[string]bool
}

// state has readDefinitions read the clauses of a table from its CREATE.
func (s *databaseSync) state(key tableKey, metadata *metadatapb.TableMetadata, external *metadatapb.ExternalTableMetadata) {
	table := &statedTable{key: key, table: metadata, external: external, shown: map[string]*shownType{}, spelled: map[string]bool{}}
	s.stated[key] = table
	s.defined = append(s.defined, definedObject{kind: "TABLE", name: s.qualified(key.schema, key.table), definition: &table.statement})
}

// readAuthored reads the statements SHOW states of the dynamic tables and of the
// interactive tables with a query. GET_DDL leaves out what they declare of a
// column's type, and REQUIRE USER.
//
// https://docs.snowflake.com/en/sql-reference/sql/show-dynamic-tables
func (s *databaseSync) readAuthored(ctx context.Context) error {
	for _, kind := range []string{"DYNAMIC", "INTERACTIVE"} {
		if !slices.ContainsFunc(slices.Collect(maps.Values(s.stated)), func(table *statedTable) bool { return strings.Contains(table.table.Kind, kind) }) {
			continue
		}
		rows, err := s.show(ctx, kind+" TABLES")
		if err != nil {
			return err
		}
		for _, r := range rows {
			if table := s.stated[r.key()]; table != nil {
				table.authored = r["text"]
			}
		}
	}
	return nil
}

// readStated moves what the CREATE of each stated table states into the table's
// metadata, and drops the statement. A table whose CREATE is not visible, or has a
// clause that no field holds, is left without clauses, which a dump writes as a
// comment.
func (s *databaseSync) readStated(ctx context.Context) {
	for _, stated := range s.stated {
		table := stated.table
		if stated.external != nil {
			table.ForeignKeys = stated.external.ForeignKeys
		}
		if stated.statement == "" {
			table.Clauses, table.SortingKeys = nil, nil
		} else if err := stated.read(); err != nil {
			table.PartitionBy, table.Clauses, table.SortingKeys, table.Query = "", nil, nil, ""
			slog.WarnContext(ctx, "cannot read the statement of a table, no dump can write it", slog.String("table", s.qualified(stated.key.schema, stated.key.table)), slog.String("error", err.Error()))
		}
		if stated.external != nil {
			stated.external.PartitionBy, stated.external.Clauses = table.PartitionBy, table.Clauses
		}
		stated.statement, stated.authored = "", ""
	}
}

// statedTask is a task and its statement, empty when the role may not read it.
type statedTask struct {
	schema    string
	task      *metadatapb.TaskMetadata
	statement string
}

// readTaskParts moves the clauses that only its CREATE states into each task. A
// task whose CREATE is not visible or does not read is left without a body, which
// a dump writes as a comment.
func (s *databaseSync) readTaskParts(ctx context.Context) {
	for _, stated := range s.tasks {
		if stated.statement == "" {
			continue
		}
		if err := readTask(stated.task, stated.statement); err != nil {
			slog.WarnContext(ctx, "cannot read the statement of a task, no dump can write it", slog.String("task", s.qualified(stated.schema, stated.task.Name)), slog.String("error", err.Error()))
		}
	}
}

// readTask reads the body and the options out of a task's statement.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-task
func readTask(task *metadatapb.TaskMetadata, statement string) error {
	c := &clauses{stmt: statement}
	file, err := parser.Parse(c.stmt)
	if err != nil {
		return err
	}
	if len(file.Stmts) != 1 {
		return errors.New("it is not one statement")
	}
	stmt, ok := file.Stmts[0].(*ast.CreateTaskStmt)
	if !ok || stmt.BodyRaw == "" {
		return errors.New("it does not create a task")
	}
	if attached := taskAttachments(c.stmt[stmt.Name.GetLoc().End:]); attached != "" {
		c.list = append(c.list, attached)
	}
	for _, option := range stmt.Options {
		if !slices.Contains([]string{"WAREHOUSE", "SCHEDULE", "COMMENT"}, option.Name) {
			c.list = append(c.list, c.text(option))
		}
	}
	task.Body, task.Clauses = stmt.BodyRaw, c.list
	return nil
}

// taskAttachments returns the WITH TAG (...) and WITH CONTACT (...) that text
// starts with.
func taskAttachments(text string) string {
	tokens, _ := parser.Tokenize(text)
	depth, end := 0, 0
	for _, token := range tokens {
		switch word := strings.ToUpper(text[token.Loc.Start:token.Loc.End]); {
		case word == "(":
			depth++
		case word == ")":
			if depth--; depth == 0 {
				end = token.Loc.End
			}
		case depth == 0 && word != "WITH" && word != "TAG" && word != "CONTACT":
			return strings.TrimSpace(text[:end])
		}
	}
	return strings.TrimSpace(text[:end])
}

// shownOptions are the options readTableOptions reads from SHOW TABLES. GET_DDL
// states no more than some of them.
var shownOptions = []string{"DATA_RETENTION_TIME_IN_DAYS", "CHANGE_TRACKING", "ENABLE_SCHEMA_EVOLUTION", "ROW_TIMESTAMP", "ERROR_LOGGING"}

const requireUser = "REQUIRE USER"

// clauses are those of one CREATE, as the statement writes them.
type clauses struct {
	stmt string
	list []string
	err  error
}

func (c *clauses) text(node ast.Node) string {
	loc := node.GetLoc()
	return c.stmt[loc.Start:loc.End]
}

// refuse fails when the statement has a clause no field holds.
func (c *clauses) refuse(has bool, clause string) {
	if has && c.err == nil {
		c.err = fmt.Errorf("it has the clause %s", clause)
	}
}

// expressions writes a clause that holds a list of expressions, or nothing for
// an empty list.
func (c *clauses) expressions(clause string, list []ast.Node) string {
	if len(list) == 0 {
		return ""
	}
	return clause + " (" + c.stmt[list[0].GetLoc().Start:list[len(list)-1].GetLoc().End] + ")"
}

// options adds the options that no other field holds.
func (c *clauses) options(options []*ast.CopyOption) {
	for _, option := range options {
		if option.Name != "COMMENT" && !slices.Contains(shownOptions, option.Name) {
			c.list = append(c.list, c.text(option))
		}
	}
}

// read reads the table's statement. The columns, the keys, the comment, the
// clustering, and the tags and policies come from the catalog, which states them
// exactly.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-external-table
// https://docs.snowflake.com/en/sql-reference/sql/create-dynamic-table
// https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table
// https://docs.snowflake.com/en/sql-reference/sql/create-interactive-table
func (t *statedTable) read() error {
	c := &clauses{stmt: t.spell()}
	file, err := parser.Parse(c.stmt)
	if err != nil {
		return err
	}
	if len(file.Stmts) != 1 {
		return errors.New("it is not one statement")
	}
	var query ast.Node
	switch stmt := file.Stmts[0].(type) {
	case *ast.CreateExternalTableStmt:
		c.refuse(stmt.UsingTemplate != nil, "USING TEMPLATE")
		c.refuse(stmt.CopyGrants, "COPY GRANTS")
		c.refuse(stmt.Location == nil, "no LOCATION")
		c.refuse(stmt.Indexes != nil, "INDEX")
		c.refuse(checked(stmt.Constraints), "CHECK")
		c.refuse(slices.ContainsFunc(stmt.Columns, func(column *ast.ColumnDef) bool { return !t.computes(column.Name.Normalize()) }), "a column the catalog does not state")
		if c.err != nil {
			return c.err
		}
		t.table.PartitionBy = c.expressions("PARTITION BY", stmt.PartitionBy)
		c.list = append(c.list, "LOCATION="+c.text(stmt.Location))
		c.options(stmt.Options)
	case *ast.CreateDynamicTableStmt:
		c.refuse(stmt.RefreshUsing != nil, "REFRESH USING")
		c.refuse(stmt.Clone != nil, "CLONE")
		c.refuse(stmt.FromBackup != nil, "FROM BACKUP")
		c.refuse(stmt.StartAt != nil, "START AT")
		c.refuse(stmt.Backfill != nil, "BACKFILL FROM")
		c.refuse(stmt.CopyGrants, "COPY GRANTS")
		c.refuse(stmt.AsQuery == nil, "no query")
		c.refuse(stmt.Indexes != nil, "INDEX")
		c.refuse(checked(stmt.Constraints), "CHECK")
		if c.err != nil {
			return c.err
		}
		t.table.PartitionBy = c.expressions("PARTITION BY", stmt.PartitionBy)
		c.options(stmt.Options)
		if stmt.ImmutableWhere != nil {
			c.list = append(c.list, c.expressions(stmt.ImmutableKind+" WHERE", []ast.Node{stmt.ImmutableWhere}))
		}
		if stmt.RequireUser {
			c.list = append(c.list, requireUser)
		}
		if stmt.ExecuteAs != nil {
			c.list = append(c.list, executeAs(stmt.ExecuteAs))
		}
		query = stmt.AsQuery
	case *ast.CreateTableStmt:
		c.refuse(stmt.Like != nil, "LIKE")
		c.refuse(stmt.Clone != nil, "CLONE")
		c.refuse(stmt.UsingTemplate != nil, "USING TEMPLATE")
		c.refuse(stmt.FromArchive != nil, "FROM ARCHIVE")
		c.refuse(stmt.FromBackup != nil, "FROM BACKUP")
		c.refuse(stmt.CopyGrants, "COPY GRANTS")
		c.refuse(stmt.CopyTags, "COPY TAGS")
		c.refuse(stmt.Indexes != nil, "INDEX")
		c.refuse(stmt.Contacts != nil, "WITH CONTACT")
		end := len(c.stmt)
		if stmt.AsSelect != nil {
			end = stmt.AsSelect.GetLoc().Start
		}
		c.refuse(stmt.Interactive && backfills(c.stmt[:end]), "FROZEN WHERE, START AT or BACKFILL FROM")
		if c.err != nil {
			return c.err
		}
		t.table.PartitionBy = c.expressions("PARTITION BY", stmt.PartitionBy)
		c.options(stmt.Options)
		query = stmt.AsSelect
		t.table.CheckConstraints = checksOf(c.stmt, stmt)
		if stmt.Iceberg {
			if err := t.declare(c, stmt.Columns); err != nil {
				return err
			}
		}
	default:
		return errors.New("it does not create a table")
	}
	t.table.Clauses = append(t.table.Clauses, c.list...)
	if query != nil {
		t.table.Query = deparse.QueryAt(c.stmt, query.GetLoc().Start)
		return t.readDeclared()
	}
	return nil
}

// readDeclared reads what only the author's statement of a table with a query
// states.
func (t *statedTable) readDeclared() error {
	file, err := parser.Parse(t.authored)
	if err != nil {
		return fmt.Errorf("as SHOW states it: %w", err)
	}
	if len(file.Stmts) != 1 {
		return errors.New("SHOW states no statement")
	}
	stmt, ok := file.Stmts[0].(*ast.CreateDynamicTableStmt)
	if !ok || stmt.AsQuery == nil {
		return errors.New("SHOW states another statement")
	}
	if stmt.RequireUser && !slices.Contains(t.table.Clauses, requireUser) {
		t.table.Clauses = append(t.table.Clauses, requireUser)
	}
	if stmt.Columns != nil && len(stmt.Columns) != len(t.table.Columns) {
		return fmt.Errorf("SHOW states %d columns and the catalog %d", len(stmt.Columns), len(t.table.Columns))
	}
	for i, column := range stmt.Columns {
		if column.DataType == nil {
			continue
		}
		t.table.Columns[i].DeclaredType = t.table.Columns[i].Type
		if stmt.Iceberg {
			loc := column.DataType.GetLoc()
			t.table.Columns[i].DeclaredType = t.authored[loc.Start:loc.End]
		}
	}
	return nil
}

func checked(constraints []*ast.TableConstraint) bool {
	return slices.ContainsFunc(constraints, func(constraint *ast.TableConstraint) bool { return constraint.Check != nil })
}

func executeAs(as *ast.ExecuteAsUser) string {
	clause := "EXECUTE AS USER " + deparse.QuoteIdentifier(as.User.Normalize())
	roles := make([]string, 0, len(as.Roles))
	for _, role := range as.Roles {
		roles = append(roles, deparse.QuoteIdentifier(role.Normalize()))
	}
	if as.RolesKeyword != "" {
		roles = []string{as.RolesKeyword}
	}
	if len(roles) > 0 {
		clause += " USE SECONDARY ROLES " + strings.Join(roles, ", ")
	}
	return clause
}

// backfills reports whether the statement of an interactive table states where its
// first refresh begins or which rows no refresh changes. The parser reads these
// clauses and keeps none.
func backfills(stmt string) bool {
	tokens, _ := parser.Tokenize(stmt)
	depth := 0
	for _, token := range tokens {
		switch stmt[token.Loc.Start:token.Loc.End] {
		case "(":
			depth++
		case ")":
			depth--
		default:
			if depth == 0 && slices.Contains([]string{"IMMUTABLE", "FROZEN", "START", "BACKFILL"}, strings.ToUpper(stmt[token.Loc.Start:token.Loc.End])) {
				return true
			}
		}
	}
	return false
}

// computes reports whether the catalog states the expression of a column.
func (t *statedTable) computes(name string) bool {
	return slices.ContainsFunc(t.table.Columns, func(column *metadatapb.ColumnMetadata) bool {
		return column.Name == name && column.GetGeneration().GetExpression() != ""
	})
}

// declare gives the columns of an Iceberg table the types its CREATE states. The
// catalog states Snowflake's own, which do not tell an INT from a DECIMAL(10,0).
func (t *statedTable) declare(c *clauses, columns []*ast.ColumnDef) error {
	if len(columns) == 0 {
		t.table.ColumnsOmitted = true
		return nil
	}
	if len(columns) != len(t.table.Columns) {
		return fmt.Errorf("it states %d columns and the catalog %d", len(columns), len(t.table.Columns))
	}
	for i, column := range columns {
		if column.Name.Normalize() != t.table.Columns[i].Name || column.DataType == nil {
			return fmt.Errorf("its column %s is not the catalog's", t.table.Columns[i].Name)
		}
		if name := t.table.Columns[i].Name; t.shown[name] != nil && !t.spelled[name] {
			return fmt.Errorf("the type of its column %s is not the catalog's", name)
		}
	}
	for i, column := range columns {
		t.table.Columns[i].DeclaredType = c.text(column.DataType)
	}
	return nil
}

// spell returns the statement as Snowflake reads it. GET_DDL writes the columns a
// foreign key references, and the keys of an OBJECT, without the quotes they
// need, and leaves out a NOT NULL within a type. A CREATE with a query states no
// types.
func (t *statedTable) spell() string {
	stmt := t.statement
	for _, key := range t.table.ForeignKeys {
		quoted := make([]string, 0, len(key.ReferencedColumns))
		for _, column := range key.ReferencedColumns {
			quoted = append(quoted, deparse.QuoteIdentifier(column))
		}
		// Each constraint is a line of its own.
		table := "." + deparse.QuoteIdentifier(key.ReferencedSchema) + "." + deparse.QuoteIdentifier(key.ReferencedTable) + "("
		lines := strings.SplitAfter(stmt, "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "\tconstraint ") || strings.HasPrefix(line, "\tforeign key ") {
				lines[i] = strings.Replace(line, table+strings.Join(key.ReferencedColumns, ",")+")", table+strings.Join(quoted, ",")+")", 1)
			}
		}
		stmt = strings.Join(lines, "")
	}
	for _, column := range t.table.Columns {
		shown := t.shown[column.Name]
		if shown == nil {
			continue
		}
		head := "\n\t" + deparse.QuoteIdentifier(column.Name) + " "
		i := strings.Index(stmt, head)
		if i < 0 {
			continue
		}
		i += len(head)
		if exact, rest, ok := shown.spell(stmt[i:]); ok {
			stmt = stmt[:i] + exact + rest
			t.spelled[column.Name] = true
		}
	}
	return stmt
}

// scalar matches a type that holds no key.
var scalar = regexp.MustCompile(`^[A-Za-z_]\w*( ?\([^()]*\))?`)

// spell reads the type that stated starts with, which is t as GET_DDL writes it,
// and returns it as a statement writes it and the text after it.
func (t *shownType) spell(stated string) (exact, rest string, ok bool) {
	rest, ok = stated, true
	take := func(text string) {
		var found bool
		rest, found = strings.CutPrefix(rest, text)
		ok = ok && found
	}
	member := func(member *shownType, key bool) string {
		if !ok {
			return ""
		}
		var written string
		written, rest, ok = member.spell(rest)
		rest = strings.TrimPrefix(rest, " NOT NULL")
		if !member.Nullable && !key {
			written += " NOT NULL"
		}
		return written
	}
	switch {
	case t.UserType != "":
		take(t.UserType)
		return t.UserType, rest, ok
	case t.Element != nil:
		take("ARRAY(")
		exact = "ARRAY(" + member(t.Element, false) + ")"
		take(")")
	case t.Key != nil && t.Value != nil:
		take("MAP(")
		exact = "MAP(" + member(t.Key, true)
		take(", ")
		exact += ", " + member(t.Value, false) + ")"
		take(")")
	case t.Fields != nil:
		take("OBJECT(")
		fields := make([]string, 0, len(t.Fields))
		for i, field := range t.Fields {
			if i > 0 {
				take(", ")
			}
			take(field.Name + " ")
			fields = append(fields, deparse.QuoteIdentifier(field.Name)+" "+member(field.Type, false))
		}
		take(")")
		exact = "OBJECT(" + strings.Join(fields, ", ") + ")"
	default:
		exact = scalar.FindString(rest)
		take(exact)
		ok = ok && exact != ""
	}
	return exact, rest, ok
}
