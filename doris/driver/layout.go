package driver

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/doris/ast"
	dorisparser "github.com/bytebase/omni/doris/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// parseStatement parses the one statement a SHOW CREATE form states.
func parseStatement[T ast.Node](stmt string) (T, error) {
	var none T
	file, err := dorisparser.Parse(stmt)
	if err != nil {
		return none, err
	}
	if len(file.Stmts) != 1 {
		return none, fmt.Errorf("%d statements, want one", len(file.Stmts))
	}
	node, ok := file.Stmts[0].(T)
	if !ok {
		return none, fmt.Errorf("unexpected statement %T", file.Stmts[0])
	}
	return node, nil
}

func nodeText(text string, node ast.Node) string {
	loc := ast.NodeLoc(node)
	return text[loc.Start:loc.End]
}

// setTableParts reads from the statement the server states for a table what
// information_schema leaves out or states as something else: a column's
// aggregation, expression and first AUTO_INCREMENT value, its type and its
// default as DDL takes them, the table's clauses, partitions and indexes.
// information_schema.table_options has the key and DISTRIBUTED BY too, but its
// bucket count is the one BUCKETS AUTO came to, and table_properties lists
// properties no statement takes, so the clauses are read from the statement. The
// statement itself is not kept.
func setTableParts(table *metadatapb.TableMetadata, text string) error {
	text = requoteStatedStrings(table, text)
	stmt, err := parseStatement[*ast.CreateTableStmt](text)
	if err != nil {
		return err
	}
	if len(stmt.Columns) != len(table.Columns) {
		return fmt.Errorf("%d columns stated, %d in information_schema", len(stmt.Columns), len(table.Columns))
	}
	for i, def := range stmt.Columns {
		column := table.Columns[i]
		if def.Name != column.Name {
			return fmt.Errorf("column %q stated where information_schema has %q", def.Name, column.Name)
		}
		if err := setColumnParts(column, def, text); err != nil {
			return fmt.Errorf("column %q: %w", column.Name, err)
		}
	}
	if key := stmt.KeyDesc; key != nil {
		table.Clauses = append(table.Clauses, keyClause(key.Type, key.Columns))
		table.SortingKeys = quoteBackticks(key.ClusterBy)
	} else {
		// A table with no key of its own holds its rows elsewhere.
		table.Kind, table.Engine = "EXTERNAL TABLE", stmt.Engine
	}
	table.Clauses = append(table.Clauses, storageClauses(stmt.DistributedBy, propertyMap(stmt.Properties))...)
	for _, index := range stmt.Indexes {
		table.Indexes = append(table.Indexes, &metadatapb.IndexMetadata{
			Name:        index.Name,
			Visible:     true,
			Type:        strings.ToUpper(index.IndexType),
			Expressions: index.Columns,
			Comment:     index.Comment,
			Options:     indexOptions(index.Properties),
		})
	}
	return setPartitions(table, stmt.PartitionBy, text)
}

var (
	statedIndexComment = regexp.MustCompile(`(?m)^(  INDEX .* COMMENT )'(.*)'(,?)$`)
	escapedQuote       = regexp.MustCompile(`(?s)\\.|""`)
)

// requoteStatedStrings writes the strings of a SHOW CREATE TABLE statement that
// the server states with their quotes as they are, so that the statement parses:
// a default's double quotes, and the single quotes of an index's comment. Nothing
// there tells where such a string ends, so a default is found by its value in
// information_schema, and so is the table's comment, which is left out. Doris
// keeps what a default's quotes held as it was written, so that text goes back
// as it is, in single quotes when it cannot be in double ones.
func requoteStatedStrings(table *metadatapb.TableMetadata, text string) string {
	comment := "\nCOMMENT '" + strings.ReplaceAll(table.Comment, `"`, `\"`) + "'\n"
	if at := strings.LastIndex(text, comment); at >= 0 {
		text = text[:at] + text[at+len(comment)-1:]
	}
	from := 0
	for _, column := range table.Columns {
		at := strings.Index(text[from:], "\n  "+quoteBacktick(column.Name)+" ")
		if at < 0 {
			break
		}
		from += at
		stated := ` DEFAULT "` + column.Default + `"`
		if at := strings.Index(text[from:], stated); at >= 0 && strings.Contains(escapedQuote.ReplaceAllString(column.Default, ""), `"`) {
			from += at
			text = text[:from] + " DEFAULT '" + column.Default + "'" + text[from+len(stated):]
		}
	}
	return statedIndexComment.ReplaceAllStringFunc(text, func(line string) string {
		m := statedIndexComment.FindStringSubmatch(line)
		value := strings.ReplaceAll(m[2], `\"`, `"`)
		return m[1] + `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"` + m[3]
	})
}

func setColumnParts(column *metadatapb.ColumnMetadata, def *ast.ColumnDef, text string) error {
	column.Type = nodeText(text, def.Type)
	if def.AggType != "" {
		column.Clauses = []string{def.AggType}
	}
	column.Default = ""
	if column.Nullable {
		column.Default = "NULL"
	}
	switch {
	case def.AutoInc:
		column.Default = autoIncrementSymbol
		// AUTO_INCREMENT(n) starts at n.
		if argument := argumentOf(nodeText(text, def), autoIncrementSymbol); argument != "" {
			start, err := strconv.ParseInt(argument, 10, 64)
			if err != nil {
				return fmt.Errorf("AUTO_INCREMENT(%s): %w", argument, err)
			}
			column.IdentitySeed = start
		}
	case def.Generated != nil:
		column.Default = ""
		column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: nodeText(text, def.Generated)}
	case def.Default != nil:
		column.Default = nodeText(text, def.Default)
	default:
	}
	if def.OnUpdate != "" {
		column.OnUpdate = def.OnUpdate
		if precision := argumentOf(nodeText(text, def), "ON UPDATE "+def.OnUpdate); precision != "" {
			column.OnUpdate += "(" + precision + ")"
		}
	}
	return nil
}

// argumentOf returns what the parentheses after the words clause hold, or ""
// when there are none. The words are matched as tokens, so a string that spells
// them is not one.
func argumentOf(text, clause string) string {
	words := strings.Fields(clause)
	tokens, _ := dorisparser.Tokenize(text)
	at := func(i int) string {
		if i >= len(tokens) {
			return ""
		}
		return text[tokens[i].Loc.Start:tokens[i].Loc.End]
	}
	for i := range tokens {
		matched := true
		for j, word := range words {
			matched = matched && strings.EqualFold(at(i+j), word)
		}
		if next := i + len(words); matched && at(next) == "(" && at(next+2) == ")" {
			return at(next + 1)
		}
	}
	return ""
}

// indexOptions returns what an index type takes, each name=value.
func indexOptions(properties []*ast.Property) []string {
	var options []string
	for _, property := range properties {
		options = append(options, property.Key+"="+property.Value)
	}
	return options
}

func propertyMap(properties []*ast.Property) map[string]string {
	if len(properties) == 0 {
		return nil
	}
	m := make(map[string]string, len(properties))
	for _, property := range properties {
		m[property.Key] = property.Value
	}
	return m
}

// setPartitions reads a table's PARTITION BY. Each partition's value is what
// follows VALUES, as the server states it: a range of its bounds, or IN and its
// list. A list table's default partition states none.
func setPartitions(table *metadatapb.TableMetadata, partition *ast.PartitionDesc, text string) error {
	if partition == nil {
		return nil
	}
	clause := nodeText(text, partition)
	if len(partition.Partitions) > 0 {
		clause = text[partition.Loc.Start:partition.Partitions[0].Loc.Start]
	} else {
		clause = strings.TrimSuffix(clause, ")")
	}
	clause = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(clause), "("))
	by, ok := strings.CutPrefix(strings.TrimPrefix(clause, "AUTO "), "PARTITION BY ")
	if !ok {
		return fmt.Errorf("%q is not a PARTITION BY clause", clause)
	}
	kind := metadatapb.TablePartitionMetadata_RANGE
	if partition.Type == "LIST" {
		kind = metadatapb.TablePartitionMetadata_LIST
	}
	table.PartitionBy = clause
	for _, item := range partition.Partitions {
		_, value, _ := strings.Cut(nodeText(text, item), " VALUES ")
		table.Partitions = append(table.Partitions, &metadatapb.TablePartitionMetadata{
			Name: item.Name, Type: kind, Expression: by, Value: strings.TrimSpace(value),
		})
	}
	return nil
}

// setViewParts reads a view's query from its statement.
func setViewParts(view *metadatapb.ViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateViewStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	return nil
}

// setMaterializedViewParts reads a materialized view's query, clauses and refresh
// from its statement.
func setMaterializedViewParts(view *metadatapb.MaterializedViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateMTMVStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	if len(stmt.Keys) > 0 {
		model := ""
		if stmt.DuplicateKey {
			model = "DUPLICATE"
		}
		view.Clauses = append(view.Clauses, keyClause(model, stmt.Keys))
	}
	view.Clauses = append(view.Clauses, storageClauses(stmt.DistributedBy, propertyMap(stmt.Properties))...)
	if by := stmt.PartitionBy; by != nil {
		view.PartitionBy = "PARTITION BY " + strings.TrimSpace(strings.TrimPrefix(nodeText(text, by), "PARTITION BY"))
	}
	view.Refresh = refreshClause(text)
	return nil
}

// setSyncMaterializedViewParts reads a synchronous materialized view's query
// and properties from its statement.
func setSyncMaterializedViewParts(index *metadatapb.IndexMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateMTMVStmt](text)
	if err != nil {
		return err
	}
	index.Clauses = []string{"AS " + nodeText(text, stmt.Query)}
	index.Options = indexOptions(stmt.Properties)
	return nil
}

// keyClause writes a key. A materialized view can state one without a model.
func keyClause(model string, columns []string) string {
	return strings.TrimSpace(model+" KEY") + "(" + strings.Join(quoteBackticks(columns), ", ") + ")"
}

// storageClauses writes DISTRIBUTED BY and PROPERTIES, each where there is one.
func storageClauses(by *ast.DistributionDesc, properties map[string]string) []string {
	var clauses []string
	if by != nil {
		clause := "DISTRIBUTED BY " + by.Type
		if len(by.Columns) > 0 {
			clause += "(" + strings.Join(quoteBackticks(by.Columns), ", ") + ")"
		}
		buckets := "AUTO"
		if by.Buckets > 0 {
			buckets = strconv.Itoa(by.Buckets)
		}
		clauses = append(clauses, clause+" BUCKETS "+buckets)
	}
	if len(properties) > 0 {
		clauses = append(clauses, propertiesClause(properties))
	}
	return clauses
}

// propertiesClause writes PROPERTIES in the order of the names, since the server
// states them in one of its own.
func propertiesClause(properties map[string]string) string {
	var list []string
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		list = append(list, quoteString(name)+" = "+quoteString(properties[name]))
	}
	return "PROPERTIES (\n  " + strings.Join(list, ",\n  ") + "\n)"
}

// quoteString writes s as a string literal, in which a backslash escapes.
func quoteString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// refreshClause returns the BUILD and REFRESH clauses, up to the clause after
// them.
func refreshClause(text string) string {
	tokens, _ := dorisparser.Tokenize(text)
	depth, start := 0, -1
	for i, token := range tokens {
		word := text[token.Loc.Start:token.Loc.End]
		switch {
		case word == "(":
			depth++
		case word == ")":
			depth--
		case depth > 0:
		case start < 0 && (word == "BUILD" || word == "REFRESH"):
			start = token.Loc.Start
		case slices.Contains(clausesAfterRefresh, word) && start >= 0:
			return strings.TrimSpace(text[start:tokens[i].Loc.Start])
		case word == "AS":
			return ""
		default:
		}
	}
	return ""
}

// clausesAfterRefresh are the words that start a clause after REFRESH.
var clausesAfterRefresh = []string{"DUPLICATE", "KEY", "COMMENT", "PARTITION", "DISTRIBUTED", "PROPERTIES", "AS"}

// quoteBackticks quotes each name.
func quoteBackticks(names []string) []string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteBacktick(name)
	}
	return quoted
}
