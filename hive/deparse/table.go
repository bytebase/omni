package deparse

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// disabledRely is what the constraints of a CREATE EXTERNAL TABLE have to be:
// Hive refuses any other (error 10326).
const disabledRely = "DISABLE NOVALIDATE RELY"

// tableStatements returns what creates a table and its constraints. local are
// the statements that follow its partitions, and foreignKeys the ones that wait
// for the tables they reference.
func tableStatements(database, name, comment string, external bool, columns []*metadatapb.ColumnMetadata, hive *metadatapb.HiveTableMetadata) (create string, local, foreignKeys []string, err error) {
	table := quoteIdentifier(database) + "." + quoteIdentifier(name)
	// A column definition takes one constraint. Any other of the column's
	// follows in an ALTER TABLE.
	inline := map[string]*metadatapb.HiveConstraintMetadata{}
	for _, c := range hive.GetConstraints() {
		var clause string
		switch c.GetKind() {
		case "PRIMARY KEY", "UNIQUE":
			clause = c.GetKind() + " (" + quoteIdentifiers(c.GetColumns()) + ")"
		case "FOREIGN KEY":
			foreignKeys = append(foreignKeys, "ALTER TABLE "+table+" ADD CONSTRAINT "+quoteIdentifier(c.GetName())+
				" FOREIGN KEY ("+quoteIdentifiers(c.GetColumns())+") REFERENCES "+quoteIdentifier(c.GetReferencedDatabase())+"."+
				quoteIdentifier(c.GetReferencedTable())+"("+quoteIdentifiers(c.GetReferencedColumns())+") "+strings.Join(c.GetClauses(), " "))
			continue
		case "NOT NULL", "DEFAULT", "CHECK":
			if len(c.GetColumns()) == 0 {
				clause = constraintClause(c)
				break
			}
			column := c.GetColumns()[0]
			i := slices.IndexFunc(columns, func(m *metadatapb.ColumnMetadata) bool { return m.GetName() == column })
			if i < 0 {
				return "", nil, nil, fmt.Errorf("constraint %q is on column %q, which the table does not have", c.GetName(), column)
			}
			if inline[column] == nil {
				inline[column] = c
				continue
			}
			local = append(local, "ALTER TABLE "+table+" CHANGE COLUMN "+quoteIdentifier(column)+" "+columnDefinition(columns[i], c))
			continue
		default:
			return "", nil, nil, fmt.Errorf("constraint %q is of an unknown kind %q", c.GetName(), c.GetKind())
		}
		local = append(local, "ALTER TABLE "+table+" ADD CONSTRAINT "+quoteIdentifier(c.GetName())+" "+clause+" "+strings.Join(c.GetClauses(), " "))
	}

	// Hive 4 stores a CREATE TABLE as an external table and marks it so. Only
	// that statement takes a constraint that it enforces.
	if external && hive.GetProperties()["TRANSLATED_TO_EXTERNAL"] == "TRUE" {
		for _, c := range inline {
			external = external && strings.Join(c.GetClauses(), " ") == disabledRely
		}
	}
	var b strings.Builder
	b.WriteString("CREATE ")
	if external {
		b.WriteString("EXTERNAL ")
	}
	own, partitions, err := splitColumns(columns, hive.GetPartitionColumns())
	if err != nil {
		return "", nil, nil, err
	}
	b.WriteString("TABLE " + table + " (" + columnList(own, inline) + ")")
	if comment != "" {
		b.WriteString("\nCOMMENT " + quoteString(comment))
	}
	switch {
	case hive.GetPartitionSpec() != "":
		b.WriteString("\nPARTITIONED BY SPEC (" + hive.GetPartitionSpec() + ")")
	case len(partitions) > 0:
		b.WriteString("\nPARTITIONED BY (" + columnList(partitions, nil) + ")")
	}
	b.WriteString(storageClauses(hive))
	return b.String(), local, foreignKeys, nil
}

// splitColumns splits a table's columns into its own and the ones it is
// partitioned by, which come last.
func splitColumns(columns []*metadatapb.ColumnMetadata, partitions []string) (own, partitioned []*metadatapb.ColumnMetadata, err error) {
	at := len(columns) - len(partitions)
	if at < 0 || !slices.EqualFunc(columns[max(at, 0):], partitions, func(c *metadatapb.ColumnMetadata, name string) bool { return c.GetName() == name }) {
		return nil, nil, fmt.Errorf("its partition columns %q are not the last of its columns", partitions)
	}
	return columns[:at], columns[at:], nil
}

func columnList(columns []*metadatapb.ColumnMetadata, constraints map[string]*metadatapb.HiveConstraintMetadata) string {
	list := make([]string, len(columns))
	for i, column := range columns {
		list[i] = "\n  " + columnDefinition(column, constraints[column.GetName()])
	}
	return strings.Join(list, ",")
}

func columnDefinition(column *metadatapb.ColumnMetadata, constraint *metadatapb.HiveConstraintMetadata) string {
	definition := quoteIdentifier(column.GetName()) + " " + quoteType(column.GetType())
	if constraint != nil {
		definition += " CONSTRAINT " + quoteIdentifier(constraint.GetName()) + " " + constraintClause(constraint) + " " + strings.Join(constraint.GetClauses(), " ")
	}
	if column.GetComment() != "" {
		definition += " COMMENT " + quoteString(column.GetComment())
	}
	return definition
}

// constraintClause writes a NOT NULL, a DEFAULT or a CHECK.
func constraintClause(c *metadatapb.HiveConstraintMetadata) string {
	switch c.GetKind() {
	case "DEFAULT":
		return "DEFAULT " + c.GetExpression()
	case "CHECK":
		return "CHECK (" + c.GetExpression() + ")"
	default:
		return c.GetKind()
	}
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

// storageClauses writes the clauses after the partitions, which a table and a
// materialized view share.
func storageClauses(hive *metadatapb.HiveTableMetadata) string {
	var b strings.Builder
	if len(hive.GetBucketColumns()) > 0 {
		b.WriteString("\nCLUSTERED BY (" + quoteIdentifiers(hive.GetBucketColumns()) + ")")
		if len(hive.GetSortColumns()) > 0 {
			sorts := make([]string, len(hive.GetSortColumns()))
			for i, column := range hive.GetSortColumns() {
				sorts[i] = quoteIdentifier(column.GetName()) + " ASC"
				if column.GetDescending() {
					sorts[i] = quoteIdentifier(column.GetName()) + " DESC"
				}
			}
			b.WriteString(" SORTED BY (" + strings.Join(sorts, ", ") + ")")
		}
		b.WriteString(" INTO " + strconv.Itoa(int(hive.GetBuckets())) + " BUCKETS")
	}
	if len(hive.GetSkewedColumns()) > 0 {
		values := make([]string, len(hive.GetSkewedValues()))
		for i, list := range hive.GetSkewedValues() {
			quoted := make([]string, len(list.GetValues()))
			for j, value := range list.GetValues() {
				quoted[j] = quoteString(value)
			}
			values[i] = "(" + strings.Join(quoted, ", ") + ")"
		}
		b.WriteString("\nSKEWED BY (" + quoteIdentifiers(hive.GetSkewedColumns()) + ") ON (" + strings.Join(values, ", ") + ")")
		if hive.GetSkewedAsDirectories() {
			b.WriteString(" STORED AS DIRECTORIES")
		}
	}
	if hive.GetSerde() != "" {
		b.WriteString("\nROW FORMAT SERDE " + quoteString(hive.GetSerde()))
	}
	serdeProperties := ""
	if len(hive.GetSerdeProperties()) > 0 {
		serdeProperties = "\nWITH SERDEPROPERTIES (" + properties(hive.GetSerdeProperties()) + ")"
	}
	if hive.GetStorageHandler() != "" {
		b.WriteString("\nSTORED BY " + quoteString(hive.GetStorageHandler()) + serdeProperties)
	} else {
		b.WriteString(serdeProperties)
		if hive.GetInputFormat() != "" {
			b.WriteString("\nSTORED AS INPUTFORMAT " + quoteString(hive.GetInputFormat()) + "\nOUTPUTFORMAT " + quoteString(hive.GetOutputFormat()))
		}
	}
	if hive.GetLocation() != "" {
		b.WriteString("\nLOCATION " + quoteString(hive.GetLocation()))
	}
	if len(hive.GetProperties()) > 0 {
		b.WriteString("\nTBLPROPERTIES (" + properties(hive.GetProperties()) + ")")
	}
	return b.String()
}

// viewStatement returns the CREATE VIEW of a view. Hive states the names a
// column list gave as a projection over the query, so a list that states the
// columns' comments takes the query inside it.
func viewStatement(database string, view *metadatapb.ViewMetadata) (string, error) {
	hive, query := view.GetHive(), view.GetDefinition()
	if hive == nil || query == "" {
		return "", errNotStated
	}
	statement := "CREATE VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(view.GetName())
	if slices.ContainsFunc(view.GetColumns(), func(c *metadatapb.ColumnMetadata) bool { return c.GetComment() != "" }) {
		list := make([]string, len(view.GetColumns()))
		for i, column := range view.GetColumns() {
			list[i] = quoteIdentifier(column.GetName())
			if column.GetComment() != "" {
				list[i] += " COMMENT " + quoteString(column.GetComment())
			}
		}
		statement += " (" + strings.Join(list, ", ") + ")"
		if inner := queryInProjection(query); inner != "" {
			query = inner
		}
	}
	if view.GetComment() != "" {
		statement += " COMMENT " + quoteString(view.GetComment())
	}
	if len(hive.GetPartitionColumns()) > 0 {
		statement += " PARTITIONED ON (" + quoteIdentifiers(hive.GetPartitionColumns()) + ")"
	}
	if len(hive.GetProperties()) > 0 {
		statement += " TBLPROPERTIES (" + properties(hive.GetProperties()) + ")"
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
	hive := view.GetHive()
	if hive == nil || view.GetDefinition() == "" {
		return "", errNotStated
	}
	statement := "CREATE MATERIALIZED VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(view.GetName()) + " DISABLE REWRITE"
	if view.GetComment() != "" {
		statement += "\nCOMMENT " + quoteString(view.GetComment())
	}
	if len(hive.GetPartitionColumns()) > 0 {
		statement += "\nPARTITIONED ON (" + quoteIdentifiers(hive.GetPartitionColumns()) + ")"
	}
	return statement + storageClauses(hive) + "\nAS " + view.GetDefinition(), nil
}

// partitionStatements returns the statements that give a table one partition:
// the ALTER TABLE that adds it at its location, and those that set what it does
// not share with its table. There are none for the partition a null value lives
// in: Hive refuses its name as a literal (error 10111) and a null value (error
// 10248).
func partitionStatements(database, table string, partition *metadatapb.TablePartitionMetadata) ([]string, error) {
	spec, ok := PartitionSpec(partition.GetName())
	if !ok {
		return nil, nil
	}
	hive := partition.GetHive()
	if hive.GetLocation() == "" {
		return nil, errNotStated
	}
	if hive.GetOwnLayout() != "" {
		return nil, fmt.Errorf("it states its own %s, which ADD PARTITION does not carry", hive.GetOwnLayout())
	}
	alter := "ALTER TABLE " + quoteIdentifier(database) + "." + quoteIdentifier(table)
	stmts := []string{alter + " ADD PARTITION (" + spec + ") LOCATION " + quoteString(hive.GetLocation())}
	alter += " PARTITION (" + spec + ")"
	if hive.GetSerde() != "" || hive.GetInputFormat() != "" || hive.GetOutputFormat() != "" {
		if hive.GetInputFormat() == "" || hive.GetOutputFormat() == "" {
			return nil, errors.New("its file format is incomplete")
		}
		format := alter + " SET FILEFORMAT INPUTFORMAT " + quoteString(hive.GetInputFormat()) + " OUTPUTFORMAT " + quoteString(hive.GetOutputFormat())
		if hive.GetSerde() != "" {
			format += " SERDE " + quoteString(hive.GetSerde())
		}
		stmts = append(stmts, format)
	}
	if unset := hive.GetUnsetSerdeProperties(); len(unset) > 0 {
		keys := make([]string, len(unset))
		for i, key := range unset {
			keys[i] = quoteString(key)
		}
		stmts = append(stmts, alter+" UNSET SERDEPROPERTIES ("+strings.Join(keys, ", ")+")")
	}
	if set := hive.GetSerdeProperties(); len(set) > 0 {
		stmts = append(stmts, alter+" SET SERDEPROPERTIES ("+properties(set)+")")
	}
	return stmts, nil
}

func properties(properties map[string]string) string {
	list := make([]string, 0, len(properties))
	for _, key := range slices.Sorted(maps.Keys(properties)) {
		list = append(list, quoteString(key)+"="+quoteString(properties[key]))
	}
	return strings.Join(list, ", ")
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}
