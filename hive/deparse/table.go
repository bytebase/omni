package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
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

// iceberg starts what an Iceberg table partitions by.
const iceberg = "SPEC ("

// tableStatements returns what creates a table and its constraints. local are
// the statements that follow its partitions, and foreignKeys the ones that wait
// for the tables they reference.
func tableStatements(database string, t table, external bool) (create string, local, foreignKeys []string, err error) {
	name := quoteIdentifier(database) + "." + quoteIdentifier(t.GetName())
	// The constraints of a CREATE EXTERNAL TABLE have to be these: Hive refuses any
	// other (error 10326).
	disabledRely := ConstraintOptions(false, true)
	allowed := true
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
			allowed = allowed && strings.HasSuffix(clause, " "+disabledRely)
			// A column definition takes one constraint. Any other of the column's
			// follows in an ALTER TABLE.
			if i > 0 {
				local = append(local, "ALTER TABLE "+name+" CHANGE COLUMN "+quoteIdentifier(column.GetName())+" "+columnDefinition(column, clause))
			}
		}
	}
	for _, check := range t.GetCheckConstraints() {
		options := ConstraintOptions(!check.GetNotEnforced(), check.GetRely())
		allowed = allowed && options == disabledRely
		local = append(local, "ALTER TABLE "+name+" ADD CONSTRAINT "+quoteIdentifier(check.GetName())+" CHECK ("+check.GetExpression()+") "+options)
	}
	for _, key := range t.GetForeignKeys() {
		foreignKeys = append(foreignKeys, "ALTER TABLE "+name+" ADD CONSTRAINT "+quoteIdentifier(key.GetName())+
			" FOREIGN KEY ("+quoteIdentifiers(key.GetColumns())+") REFERENCES "+quoteIdentifier(cmp.Or(key.GetReferencedDatabase(), database))+"."+
			quoteIdentifier(key.GetReferencedTable())+"("+quoteIdentifiers(key.GetReferencedColumns())+") "+ConstraintOptions(false, key.GetRely()))
	}

	// Hive 4 stores a CREATE TABLE as an external table and marks it so. Only
	// that statement takes a constraint that it enforces.
	if t.GetLayout().GetProperties()["TRANSLATED_TO_EXTERNAL"] == "TRUE" {
		external = external && allowed
	}
	var b strings.Builder
	b.WriteString("CREATE ")
	if external {
		b.WriteString("EXTERNAL ")
	}
	by := t.GetLayout().GetPartitionBy()
	own, partitions := t.GetColumns(), []*metadatapb.ColumnMetadata(nil)
	if by != "" && !strings.HasPrefix(by, iceberg) {
		if own, partitions = splitColumns(own, by); len(partitions) == 0 {
			return "", nil, nil, fmt.Errorf("its partition columns %s are not the last of its columns", by)
		}
	}
	b.WriteString("TABLE " + name + " (" + columnList(own) + ")")
	if t.GetComment() != "" {
		b.WriteString("\nCOMMENT " + quoteString(t.GetComment()))
	}
	switch {
	case len(partitions) > 0:
		b.WriteString("\nPARTITIONED BY (" + columnList(partitions) + ")")
	case by != "":
		b.WriteString("\nPARTITIONED BY " + by)
	default:
	}
	b.WriteString(storageClauses(t))
	return b.String(), local, foreignKeys, nil
}

// splitColumns splits a table's columns into its own and the ones it is
// partitioned by, which come last. It returns none of those when the last
// columns are not the ones by names.
func splitColumns(columns []*metadatapb.ColumnMetadata, by string) (own, partitioned []*metadatapb.ColumnMetadata) {
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.GetName()
	}
	for at := range columns {
		if quoteIdentifiers(names[at:]) == by {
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
		definition += " COMMENT " + quoteString(column.GetComment())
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

// storageClauses writes the clauses after the partitions, which a table and a
// materialized view share.
func storageClauses(t stored) string {
	hive, layout := t.GetHive(), t.GetLayout()
	var b strings.Builder
	if by := layout.GetDistribution(); by != nil {
		b.WriteString("\nCLUSTERED BY (" + quoteIdentifiers(by.GetColumns()) + ")")
		if len(t.GetSortingKeys()) > 0 {
			b.WriteString(" SORTED BY (" + strings.Join(t.GetSortingKeys(), ", ") + ")")
		}
		b.WriteString(" INTO " + strconv.Itoa(int(by.GetBuckets())) + " BUCKETS")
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
	if t.GetLocation() != "" {
		b.WriteString("\nLOCATION " + quoteString(t.GetLocation()))
	}
	if len(layout.GetProperties()) > 0 {
		b.WriteString("\nTBLPROPERTIES (" + properties(layout.GetProperties()) + ")")
	}
	return b.String()
}

// viewStatement returns the CREATE VIEW of a view. Hive states the names a
// column list gave as a projection over the query, so a list that states the
// columns' comments takes the query inside it.
func viewStatement(database string, view *metadatapb.ViewMetadata) (string, error) {
	layout, query := view.GetLayout(), view.GetDefinition()
	if layout == nil || query == "" {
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
	if by := layout.GetPartitionBy(); by != "" {
		statement += " PARTITIONED ON (" + by + ")"
	}
	if len(layout.GetProperties()) > 0 {
		statement += " TBLPROPERTIES (" + properties(layout.GetProperties()) + ")"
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
	if view.GetHive() == nil || view.GetDefinition() == "" {
		return "", errNotStated
	}
	statement := "CREATE MATERIALIZED VIEW " + quoteIdentifier(database) + "." + quoteIdentifier(view.GetName()) + " DISABLE REWRITE"
	if view.GetComment() != "" {
		statement += "\nCOMMENT " + quoteString(view.GetComment())
	}
	if by := view.GetLayout().GetPartitionBy(); by != "" {
		statement += "\nPARTITIONED ON (" + by + ")"
	}
	return statement + storageClauses(view) + "\nAS " + view.GetDefinition(), nil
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
