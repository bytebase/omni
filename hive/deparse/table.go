package deparse

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// ConstraintOptions writes whether Hive enforces a constraint, and whether its
// optimizer relies on it. Hive validates the rows of none.
func ConstraintOptions(enabled, rely bool) string {
	options := "DISABLE NOVALIDATE "
	if enabled {
		options = "ENABLE NOVALIDATE "
	}
	if rely {
		return options + "RELY"
	}
	return options + "NORELY"
}

// partitionedBy starts the clause that partitions a table by columns, which it
// declares. An Iceberg table's, PARTITIONED BY SPEC (...), is of columns the table
// declares.
const partitionedBy = "PARTITIONED BY ("

const (
	rowFormat    = "ROW FORMAT SERDE "
	serdeOptions = "WITH "
	storedAs     = "STORED AS "
	setFormat    = "SET FILEFORMAT "
)

// createClauses returns the clauses a table is created with, and what sets its
// storage once its partitions have theirs. Hive changes no ORC table's partition
// to another format (error 40000), so an ORC table that holds one is created as
// text. Any other table is created as it is, and format is empty.
func createClauses(t table) (clauses, format []string) {
	stated := t.GetClauses()
	own := func(p *metadatapb.TablePartitionMetadata) bool { return hasFormat(p.GetAlters()) }
	if !slices.ContainsFunc(stated, func(c string) bool { return strings.HasPrefix(c, rowFormat) && strings.Contains(c, ".OrcSerde'") }) ||
		!slices.ContainsFunc(t.GetPartitions(), own) {
		return stated, nil
	}
	var serde, options, files string
	for _, clause := range stated {
		switch {
		case strings.HasPrefix(clause, rowFormat):
			serde = strings.TrimPrefix(clause, "ROW FORMAT ")
		case strings.HasPrefix(clause, serdeOptions):
			options = "SET " + strings.TrimPrefix(clause, serdeOptions)
		case strings.HasPrefix(clause, storedAs):
			files = strings.TrimPrefix(clause, storedAs)
			clauses = append(clauses, storedAs+"TEXTFILE")
		default:
			clauses = append(clauses, clause)
		}
	}
	format = []string{setFormat + strings.ReplaceAll(files, "\n", " ") + " " + serde}
	if options != "" {
		format = append(format, options)
	}
	return clauses, format
}

func hasFormat(alters []string) bool {
	return slices.ContainsFunc(alters, func(set string) bool { return strings.HasPrefix(set, setFormat) })
}

// tableStatements returns what creates a table and its constraints. local are
// the statements that follow its partitions, and foreignKeys the ones that wait
// for the tables they reference.
func tableStatements(database string, t table, kind, location string, clauses []string) (create string, local, foreignKeys []string, err error) {
	name := quoteIdentifier(database) + "." + quoteIdentifier(t.GetName())
	for _, index := range t.GetIndexes() {
		kind := "UNIQUE"
		if index.GetPrimary() {
			kind = "PRIMARY KEY"
		}
		local = append(local, "ALTER TABLE "+name+" ADD CONSTRAINT "+quoteIdentifier(index.GetName())+" "+kind+
			" ("+quoteIdentifiers(index.GetExpressions())+") "+ConstraintOptions(false, index.GetRely()))
	}
	for _, column := range t.GetColumns() {
		for i, clause := range column.GetClauses() {
			// A column definition takes one constraint. Any other of the column's
			// follows in an ALTER TABLE.
			if i > 0 {
				local = append(local, "ALTER TABLE "+name+" CHANGE COLUMN "+quoteIdentifier(column.GetName())+" "+columnDefinition(column, clause))
			}
		}
	}
	for _, check := range t.GetCheckConstraints() {
		local = append(local, "ALTER TABLE "+name+" ADD CONSTRAINT "+quoteIdentifier(check.GetName())+
			" CHECK ("+check.GetExpression()+") "+ConstraintOptions(!check.GetNotEnforced(), check.GetRely()))
	}
	for _, key := range t.GetForeignKeys() {
		foreignKeys = append(foreignKeys, "ALTER TABLE "+name+" ADD CONSTRAINT "+quoteIdentifier(key.GetName())+
			" FOREIGN KEY ("+quoteIdentifiers(key.GetColumns())+") REFERENCES "+quoteIdentifier(cmp.Or(key.GetReferencedDatabase(), database))+"."+
			quoteIdentifier(key.GetReferencedTable())+"("+quoteIdentifiers(key.GetReferencedColumns())+") "+ConstraintOptions(false, key.GetRely()))
	}

	by := t.GetPartitionBy()
	own, partitions := t.GetColumns(), []*metadatapb.ColumnMetadata(nil)
	if strings.HasPrefix(by, partitionedBy) {
		if own, partitions = splitColumns(own, by); len(partitions) == 0 {
			return "", nil, nil, fmt.Errorf("its partition columns are not the last of its columns: %s", by)
		}
		by = partitionedBy + columnList(partitions) + ")"
	}
	var b strings.Builder
	b.WriteString("CREATE " + kind + " " + name + " (" + columnList(own) + ")")
	if t.GetComment() != "" {
		b.WriteString("\nCOMMENT " + QuoteString(t.GetComment()))
	}
	if by != "" {
		b.WriteString("\n" + by)
	}
	if location != "" {
		// It goes before the properties, which come last.
		at := len(clauses)
		if at > 0 && strings.HasPrefix(clauses[at-1], "TBLPROPERTIES ") {
			at--
		}
		clauses = slices.Insert(slices.Clone(clauses), at, "LOCATION "+QuoteString(location))
	}
	for _, clause := range clauses {
		b.WriteString("\n" + clause)
	}
	return b.String(), local, foreignKeys, nil
}

// splitColumns splits a table's columns into its own and the ones it is
// partitioned by, which come last. It returns none of those when the last
// columns are not the ones the clause by names.
func splitColumns(columns []*metadatapb.ColumnMetadata, by string) (own, partitioned []*metadatapb.ColumnMetadata) {
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.GetName()
	}
	for at := range columns {
		if partitionedBy+quoteIdentifiers(names[at:])+")" == by {
			return columns[:at], columns[at:]
		}
	}
	return columns, nil
}

func columnList(columns []*metadatapb.ColumnMetadata) string {
	list := make([]string, len(columns))
	for i, column := range columns {
		constraint := ""
		if len(column.GetClauses()) > 0 {
			constraint = column.GetClauses()[0]
		}
		list[i] = "\n  " + columnDefinition(column, constraint)
	}
	return strings.Join(list, ",")
}

func columnDefinition(column *metadatapb.ColumnMetadata, constraint string) string {
	definition := quoteIdentifier(column.GetName()) + " " + quoteType(column.GetType())
	if constraint != "" {
		definition += " " + constraint
	}
	if column.GetComment() != "" {
		definition += " COMMENT " + QuoteString(column.GetComment())
	}
	return definition
}

// quoteType quotes the field names of a struct type, which Hive describes
// without quotes: struct<date:string,n:int>.
func quoteType(stated string) string {
	var b strings.Builder
	// structs holds, for each type that is open, whether it is a struct.
	var structs []bool
	word := 0
	field := func(at int) int {
		// A name runs to its colon.
		if colon := strings.IndexByte(stated[at:], ':'); colon >= 0 {
			b.WriteString(quoteIdentifier(stated[at:at+colon]) + ":")
			return at + colon + 1
		}
		return at
	}
	for i := 0; i < len(stated); {
		c := stated[i]
		b.WriteByte(c)
		i++
		switch c {
		case '<':
			structs = append(structs, strings.EqualFold(strings.TrimSpace(stated[word:i-1]), "struct"))
			if structs[len(structs)-1] {
				i = field(i)
			}
			word = i
		case '>':
			structs = structs[:max(len(structs)-1, 0)]
			word = i
		case '(':
			// The precision and scale of a decimal hold a comma too.
			for i < len(stated) && stated[i-1] != ')' {
				b.WriteByte(stated[i])
				i++
			}
			word = i
		case ',':
			if len(structs) > 0 && structs[len(structs)-1] {
				i = field(i)
			}
			word = i
		}
	}
	return b.String()
}

// viewStatement returns the CREATE VIEW of a view. Hive states the names a
// column list gave as a projection over the query, so a list that states the
// columns' comments takes the query inside it.
func viewStatement(database string, view *metadatapb.ViewMetadata) (string, error) {
	query := view.GetDefinition()
	// An earlier release synced the server's whole statement.
	if query == "" || strings.HasPrefix(query, "CREATE ") {
		return "", errNotStated
	}
	statement := "CREATE VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(view.GetName())
	if slices.ContainsFunc(view.GetColumns(), func(c *metadatapb.ColumnMetadata) bool { return c.GetComment() != "" }) {
		list := make([]string, len(view.GetColumns()))
		for i, column := range view.GetColumns() {
			list[i] = quoteIdentifier(column.GetName())
			if column.GetComment() != "" {
				list[i] += " COMMENT " + QuoteString(column.GetComment())
			}
		}
		statement += " (" + strings.Join(list, ", ") + ")"
		if inner := queryInProjection(query); inner != "" {
			query = inner
		}
	}
	if view.GetComment() != "" {
		statement += " COMMENT " + QuoteString(view.GetComment())
	}
	for _, clause := range view.GetClauses() {
		statement += " " + clause
	}
	return statement + " AS " + query, nil
}

// materializedViewStatement returns the CREATE MATERIALIZED VIEW of a view,
// which takes a table's clauses but for the column list.
//
// Hive refuses the statement without DISABLE REWRITE when a table the view reads
// is not transactional, so it always disables rewriting, and a view that had it
// enabled restores without it.
func materializedViewStatement(database string, view *metadatapb.MaterializedViewMetadata) (string, error) {
	if len(view.GetClauses()) == 0 || view.GetDefinition() == "" {
		return "", errNotStated
	}
	statement := "CREATE MATERIALIZED VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(view.GetName()) + " DISABLE REWRITE"
	if view.GetComment() != "" {
		statement += "\nCOMMENT " + QuoteString(view.GetComment())
	}
	if by := view.GetPartitionBy(); by != "" {
		statement += "\n" + by
	}
	return statement + "\n" + strings.Join(view.GetClauses(), "\n") + "\nAS " + view.GetDefinition(), nil
}

// partitionStatements returns the statements that give a table one partition:
// the ALTER TABLE that adds it at its location, and those that set what it does
// not share with its table. format is the table's own storage where the table
// takes it after its partitions (createClauses). There are none for the partition a null value lives
// in: Hive refuses its name as a literal (error 10111) and a null value (error
// 10248).
func partitionStatements(database, table string, partition *metadatapb.TablePartitionMetadata, format []string) ([]string, error) {
	spec, ok := PartitionSpec(partition.GetName())
	if !ok {
		return nil, nil
	}
	if len(partition.GetClauses()) == 0 {
		return nil, errNotStated
	}
	alter := "ALTER TABLE " + quoteIdentifier(database) + "." + quoteIdentifier(table)
	stmts := []string{alter + " ADD PARTITION (" + spec + ") " + strings.Join(partition.GetClauses(), " ")}
	if hasFormat(partition.GetAlters()) && len(format) > 0 {
		format = format[1:]
	}
	for _, set := range slices.Concat(format, partition.GetAlters()) {
		stmts = append(stmts, alter+" PARTITION ("+spec+") "+set)
	}
	return stmts, nil
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}
