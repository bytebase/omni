// Package deparse renders ClickHouse schema metadata back into SQL DDL.
package deparse

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	metadatapb "github.com/bytebase/omni/metadata"
)

// DatabaseDefinition renders a ClickHouse database schema snapshot as DDL
// statements that replay on an empty database: its tables, dictionaries, views
// and materialized views, each after what it reads (orderObjects), and then its
// row policies. A synced object's statement names the database it was read
// from, so the statements restore into a database of that name, which the
// caller creates.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	if metadata == nil {
		return "", nil
	}
	var sb strings.Builder
	for _, o := range orderObjects(metadata) {
		text, err := o.definition()
		if err != nil {
			return "", err
		}
		sb.WriteString(text)
	}
	for _, schema := range metadata.Schemas {
		for _, policy := range schema.GetRowPolicies() {
			if policy != nil {
				sb.WriteString(rowPolicyDefinition(metadata.Name, policy))
			}
		}
	}

	// Trim leading newlines so YAML/block-scalar consumers receive clean DDL.
	return strings.TrimLeft(sb.String(), "\n"), nil
}

// GetTableDefinition renders one ClickHouse table as its section banner and
// CREATE TABLE statement.
func GetTableDefinition(_ string, table *metadatapb.TableMetadata) (string, error) {
	if table == nil {
		return "", nil
	}
	var buf strings.Builder
	tableState := convertToTableState(0, table)

	if _, err := buf.WriteString(announcement(tableKind(table), quoteIdentifier(table.Name))); err != nil {
		return "", err
	}
	if err := tableState.toString(&buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// GetViewDefinition renders one ClickHouse view as its section banner and
// CREATE VIEW statement.
func GetViewDefinition(_ string, view *metadatapb.ViewMetadata) (string, error) {
	if view == nil {
		return "", nil
	}
	var buf strings.Builder
	viewState := convertToViewState(0, view)

	if _, err := buf.WriteString(announcement("View", quoteIdentifier(view.Name))); err != nil {
		return "", err
	}
	if err := viewState.toString(&buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// rowPolicyDefinition renders a row policy of database as its section banner
// and statement. A row policy is an access entity: it outlives the table and
// the database it names, so a restore meets the policy it was read from, and
// the statement replaces it. The users and roles it names are the server's, and
// a restore needs them there.
func rowPolicyDefinition(database string, policy *metadatapb.RowPolicyMetadata) string {
	target := "*"
	if policy.Table != "" {
		target = quoteIdentifier(policy.Table)
	}
	if database != "" {
		target = quoteIdentifier(database) + "." + target
	}
	target = quoteIdentifier(policy.Name) + " ON " + target

	var b strings.Builder
	b.WriteString(announcement("Row policy", target))
	b.WriteString("CREATE ROW POLICY OR REPLACE " + target)
	if policy.Restrictive {
		b.WriteString(" AS RESTRICTIVE")
	}
	if policy.UsingExpression != "" {
		b.WriteString(" FOR SELECT USING " + policy.UsingExpression)
	}
	switch {
	case policy.ApplyToAll && len(policy.ExceptRoles) > 0:
		b.WriteString(" TO ALL EXCEPT " + quoteIdentifiers(policy.ExceptRoles))
	case policy.ApplyToAll:
		b.WriteString(" TO ALL")
	case len(policy.Roles) > 0:
		b.WriteString(" TO " + quoteIdentifiers(policy.Roles))
	}
	b.WriteString(";\n")
	return b.String()
}

// announcement is the banner above an object's statement: its kind, and its
// name as SQL writes it.
func announcement(kind, name string) string {
	return fmt.Sprintf("\n--\n-- %s structure for %s\n--\n", kind, name)
}

// tableKind names what a synced table is for its banner: a sync lists a
// dictionary and a materialized view with the tables.
func tableKind(table *metadatapb.TableMetadata) string {
	switch {
	case isMaterializedView(table):
		return "Materialized view"
	case isDictionary(table):
		return "Dictionary"
	default:
		return "Table"
	}
}

// isDictionary reports whether a synced table is a dictionary, rather than a
// table on the Dictionary engine, which reads one.
func isDictionary(table *metadatapb.TableMetadata) bool {
	return table.Engine == "Dictionary" && strings.HasPrefix(table.CreateOptions, "CREATE DICTIONARY ")
}

func isMaterializedView(table *metadatapb.TableMetadata) bool {
	return table.Engine == "MaterializedView"
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// quoteIdentifier writes name in ClickHouse backquotes, escaping backslashes,
// backquotes, and control characters so identifiers with spaces, keywords,
// punctuation, or line breaks produce valid ClickHouse SQL and safe comments.
func quoteIdentifier(name string) string {
	var b strings.Builder
	b.WriteByte('`')
	for i := 0; i < len(name); i++ {
		switch c := name[i]; c {
		case '\\', '`':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('`')
	return b.String()
}

// quoteStringLiteral writes s as a ClickHouse single-quoted string literal,
// escaping single quotes, backslashes, and control characters.
func quoteStringLiteral(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\', '\'':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

type tableState struct {
	id          int
	name        string
	columns     map[string]*columnState
	indexes     []*indexState
	sortingKeys []string
	primaryKeys []string
	comment     string
	engine      string
	statement   string
}

type indexState struct {
	name        string
	expressions []string
	tp          string
	granularity int64
}

func (idx *indexState) toString(buf *strings.Builder) error {
	expr := strings.Join(idx.expressions, ", ")
	if len(idx.expressions) > 1 {
		expr = "(" + expr + ")"
	}
	if _, err := fmt.Fprintf(buf, "INDEX %s %s TYPE %s", quoteIdentifier(idx.name), expr, idx.tp); err != nil {
		return err
	}
	if idx.granularity > 0 {
		if _, err := fmt.Fprintf(buf, " GRANULARITY %d", idx.granularity); err != nil {
			return err
		}
	}
	return nil
}

func (t *tableState) toString(buf *strings.Builder) error {
	if t.statement != "" {
		_, err := buf.WriteString(trimStatement(t.statement) + ";\n")
		return err
	}
	if strings.EqualFold(t.engine, "MaterializedView") {
		return fmt.Errorf("materialized view %q: its statement is not in the metadata", t.name)
	}
	if _, err := fmt.Fprintf(buf, "CREATE TABLE %s (\n  ", quoteIdentifier(t.name)); err != nil {
		return err
	}
	columns := make([]*columnState, 0, len(t.columns))
	for _, column := range t.columns {
		columns = append(columns, column)
	}
	slices.SortFunc(columns, func(x, y *columnState) int {
		if x.id < y.id {
			return -1
		} else if x.id > y.id {
			return 1
		}
		return 0
	})
	for i, column := range columns {
		if i > 0 {
			if _, err := fmt.Fprint(buf, ",\n  "); err != nil {
				return err
			}
		}
		if err := column.toString(buf); err != nil {
			return err
		}
	}
	for i, idx := range t.indexes {
		if len(columns) > 0 || i > 0 {
			if _, err := fmt.Fprint(buf, ",\n  "); err != nil {
				return err
			}
		}
		if err := idx.toString(buf); err != nil {
			return err
		}
	}
	if _, err := buf.WriteString("\n)"); err != nil {
		return err
	}
	if t.engine != "" {
		if engineRequiresArgs(t.engine) {
			return fmt.Errorf("table %q: ClickHouse engine %q requires engine arguments not present in table metadata", t.name, t.engine)
		}
		if _, err := fmt.Fprintf(buf, "\nENGINE = %s", t.engine); err != nil {
			return err
		}
	}
	if len(t.sortingKeys) == 1 {
		if _, err := fmt.Fprintf(buf, "\nORDER BY %s", t.sortingKeys[0]); err != nil {
			return err
		}
	} else if len(t.sortingKeys) > 1 {
		if _, err := fmt.Fprintf(buf, "\nORDER BY (%s)", strings.Join(t.sortingKeys, ", ")); err != nil {
			return err
		}
	} else if isMergeTreeEngine(t.engine) {
		// MergeTree-family engines require an explicit ORDER BY clause; tuple() matches ClickHouse's empty-order form.
		if _, err := buf.WriteString("\nORDER BY tuple()"); err != nil {
			return err
		}
	}
	if len(t.primaryKeys) == 1 {
		if _, err := fmt.Fprintf(buf, "\nPRIMARY KEY %s", t.primaryKeys[0]); err != nil {
			return err
		}
	} else if len(t.primaryKeys) > 1 {
		if _, err := fmt.Fprintf(buf, "\nPRIMARY KEY (%s)", strings.Join(t.primaryKeys, ", ")); err != nil {
			return err
		}
	}
	if t.comment != "" {
		if _, err := fmt.Fprintf(buf, "\nCOMMENT %s", quoteStringLiteral(t.comment)); err != nil {
			return err
		}
	}
	if _, err := buf.WriteString(";\n"); err != nil {
		return err
	}
	return nil
}

// isMergeTreeEngine reports whether engine is MergeTree or a MergeTree-family
// variant (e.g. ReplacingMergeTree, ReplicatedSummingMergeTree).
func isMergeTreeEngine(engine string) bool {
	base := strings.TrimSpace(engine)
	if idx := strings.IndexByte(base, '('); idx >= 0 {
		base = strings.TrimSpace(base[:idx])
	}
	return strings.HasSuffix(strings.ToLower(base), "mergetree")
}

// engineRequiresArgs reports whether engine names a ClickHouse table engine
// whose CREATE TABLE syntax mandates parenthesized arguments that are missing.
func engineRequiresArgs(engine string) bool {
	trimmed := strings.TrimSpace(engine)
	if trimmed == "" || strings.Contains(trimmed, "(") {
		return false
	}
	switch strings.ToLower(trimmed) {
	case "collapsingmergetree",
		"versionedcollapsingmergetree",
		"graphitemergetree",
		"replicatedcollapsingmergetree",
		"replicatedversionedcollapsingmergetree",
		"replicatedgraphitemergetree",
		"distributed",
		"buffer",
		"merge",
		"dictionary",
		"join",
		"file",
		"url",
		"s3",
		"s3queue",
		"hdfs",
		"azureblobstorage",
		"mysql",
		"postgresql",
		"sqlite",
		"kafka",
		"rabbitmq",
		"nats",
		"mongodb",
		"redis",
		"odbc",
		"jdbc",
		"executable",
		"executablepool",
		"iceberg",
		"icebergs3",
		"deltalake",
		"hudi",
		"hive":
		return true
	default:
		return false
	}
}

func newTableState(id int, name string) *tableState {
	return &tableState{
		id:      id,
		name:    name,
		columns: make(map[string]*columnState),
	}
}

func convertToTableState(id int, table *metadatapb.TableMetadata) *tableState {
	state := newTableState(id, table.Name)
	state.comment = table.Comment
	state.engine = table.Engine
	state.statement = table.CreateOptions
	state.sortingKeys = table.SortingKeys
	for i, column := range table.Columns {
		if column == nil {
			continue
		}
		state.columns[column.Name] = convertToColumnState(i, column)
	}
	for _, index := range table.Indexes {
		if index == nil {
			continue
		}
		if index.Primary {
			if len(state.primaryKeys) == 0 {
				state.primaryKeys = index.Expressions
			}
			continue
		}
		if index.Name != "" && index.Type != "" && len(index.Expressions) > 0 {
			state.indexes = append(state.indexes, &indexState{
				name:        index.Name,
				expressions: index.Expressions,
				tp:          index.Type,
				granularity: index.Granularity,
			})
		}
	}
	return state
}

type columnState struct {
	id         int
	name       string
	tp         string
	defaultSQL string
	comment    string
	nullable   bool
}

func (c *columnState) toString(buf *strings.Builder) error {
	if _, err := fmt.Fprintf(buf, "%s %s", quoteIdentifier(c.name), c.tp); err != nil {
		return err
	}
	if c.defaultSQL != "" {
		if _, err := fmt.Fprintf(buf, " DEFAULT %s", c.defaultSQL); err != nil {
			return err
		}
	}
	if c.comment != "" {
		if _, err := fmt.Fprintf(buf, " COMMENT %s", quoteStringLiteral(c.comment)); err != nil {
			return err
		}
	}
	return nil
}

func convertToColumnState(id int, column *metadatapb.ColumnMetadata) *columnState {
	result := &columnState{
		id:       id,
		name:     column.Name,
		tp:       column.Type,
		nullable: column.Nullable,
		comment:  column.Comment,
	}
	def := strings.TrimSpace(column.Default)
	if strings.EqualFold(def, "NULL") {
		// ClickHouse sync stores "NULL" when information_schema.columns.column_default
		// is empty (even for non-nullable columns); only nullable columns accept DEFAULT NULL.
		if column.Nullable {
			result.defaultSQL = "NULL"
		}
	} else if def != "" {
		// information_schema.columns.column_default holds a ClickHouse SQL expression
		// (already quoted for string/date literals), so emit it verbatim.
		result.defaultSQL = def
	}
	return result
}

type viewState struct {
	id         int
	name       string
	definition string
	comment    string
}

func convertToViewState(id int, view *metadatapb.ViewMetadata) *viewState {
	return &viewState{
		id:         id,
		name:       view.Name,
		definition: view.Definition,
		comment:    view.Comment,
	}
}

func (v *viewState) toString(buf io.StringWriter) error {
	trimmed := trimStatement(v.definition)
	if trimmed == "" {
		return fmt.Errorf("view %q: its definition is not in the metadata", v.name)
	}
	var stmt string
	if isCreateViewStatement(trimmed) {
		// clickhouse/driver.SyncDatabase populates ViewMetadata.Definition from
		// system.tables.create_table_query, which is already a complete CREATE VIEW
		// statement (including any COMMENT clause).
		stmt = trimmed + ";\n"
	} else {
		stmt = fmt.Sprintf("CREATE OR REPLACE VIEW %s AS %s", quoteIdentifier(v.name), trimmed)
		if v.comment != "" {
			stmt += " COMMENT " + quoteStringLiteral(v.comment)
		}
		stmt += ";\n"
	}
	if _, err := buf.WriteString(stmt); err != nil {
		return err
	}
	return nil
}

// isCreateViewStatement reports whether stmt is already a full CREATE ... VIEW
// statement (as returned by ClickHouse's system.tables.create_table_query) rather
// than a bare SELECT query body.
func isCreateViewStatement(stmt string) bool {
	words := strings.Fields(stmt)
	if len(words) < 2 || !strings.EqualFold(words[0], "CREATE") {
		return false
	}
	i := 1
	if i+1 < len(words) && strings.EqualFold(words[i], "OR") && strings.EqualFold(words[i+1], "REPLACE") {
		i += 2
	}
	if i < len(words) && (strings.EqualFold(words[i], "MATERIALIZED") ||
		strings.EqualFold(words[i], "LIVE") ||
		strings.EqualFold(words[i], "WINDOW")) {
		i++
	}
	return i < len(words) && strings.EqualFold(words[i], "VIEW")
}

func trimStatement(statement string) string {
	return strings.TrimLeftFunc(strings.TrimRightFunc(statement, func(r rune) bool {
		return unicode.IsSpace(r) || r == ';'
	}), unicode.IsSpace)
}
