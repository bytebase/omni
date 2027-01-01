package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	gomysql "github.com/go-sql-driver/mysql"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/starrocks/ast"
	srparser "github.com/bytebase/omni/starrocks/parser"
)

// errUnknownTable is the code of a table that is not there, information_schema's
// included.
const errUnknownTable = 5502

const storageQuery = `
		SELECT
			TABLE_NAME,
			IFNULL(TABLE_ENGINE, ''),
			IFNULL(TABLE_MODEL, ''),
			IFNULL(DISTRIBUTE_TYPE, ''),
			IFNULL(DISTRIBUTE_KEY, ''),
			IFNULL(DISTRIBUTE_BUCKET, 0),
			IFNULL(PROPERTIES, '')
		FROM information_schema.tables_config
		WHERE TABLE_SCHEMA = '%s'
		ORDER BY TABLE_NAME`

// getStorageClauses reads the clauses that say how a table is stored,
// DISTRIBUTED BY and PROPERTIES, of every table that information_schema states
// them of.
func (d *Driver) getStorageClauses(ctx context.Context) (map[string][]string, error) {
	query := fmt.Sprintf(storageQuery, d.databaseName)
	rows, err := d.db.QueryContext(ctx, query)
	if mysqlErr := (*gomysql.MySQLError)(nil); errors.As(err, &mysqlErr) && mysqlErr.Number == errUnknownTable {
		// A server older than tables_config states them in SHOW CREATE TABLE alone.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()
	clauses := make(map[string][]string)
	for rows.Next() {
		var name, engine, model, distributeType, columns, properties string
		var buckets int
		if err := rows.Scan(&name, &engine, &model, &distributeType, &columns, &buckets, &properties); err != nil {
			return nil, err
		}
		var distribution *ast.DistributionDesc
		if distributeType != "" {
			names, err := splitNames(columns)
			if err != nil {
				return nil, fmt.Errorf("DISTRIBUTE_KEY of %q: %w", name, err)
			}
			distribution = &ast.DistributionDesc{Type: distributeType, Columns: names, Buckets: buckets}
		}
		var stated map[string]string
		if properties != "" {
			if err := json.Unmarshal([]byte(properties), &stated); err != nil {
				return nil, fmt.Errorf("PROPERTIES of %q: %w", name, err)
			}
		}
		clauses[name] = storageClauses(distribution, stated)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return clauses, nil
}

// splitNames reads a list of names tables_config states, each in backquotes.
func splitNames(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}
	var names []string
	for rest := list; ; {
		if !strings.HasPrefix(rest, "`") {
			return nil, fmt.Errorf("%q is not a list of quoted names", list)
		}
		var name strings.Builder
		i := 1
		for ; i < len(rest); i++ {
			if rest[i] == '`' {
				if i+1 == len(rest) || rest[i+1] != '`' {
					break
				}
				i++
			}
			name.WriteByte(rest[i])
		}
		if i >= len(rest) {
			return nil, fmt.Errorf("%q is not a list of quoted names", list)
		}
		names = append(names, name.String())
		if rest = rest[i+1:]; rest == "" {
			return names, nil
		}
		var ok bool
		if rest, ok = strings.CutPrefix(rest, ", "); !ok {
			return nil, fmt.Errorf("%q is not a list of quoted names", list)
		}
	}
}

// parseStatement parses the one statement a SHOW CREATE form states.
func parseStatement[T ast.Node](stmt string) (T, error) {
	var none T
	file, err := srparser.Parse(stmt)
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
// aggregation, AUTO_INCREMENT and expression; its type, since a LARGEINT is a
// bigint(20) unsigned there and a BOOLEAN a tinyint(1); its default, since the
// text 'uuid()' and the function uuid() are one value there; the key; the
// partitions; and the indexes. The statement itself is not kept.
func setTableParts(table *metadatapb.TableMetadata, storage []string, text string) error {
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
		setColumnParts(column, def, text)
	}
	if storage == nil || stmt.External {
		// information_schema states no property of an external table, and nothing
		// at all on a server older than tables_config.
		storage = storageClauses(stmt.DistributedBy, propertyMap(stmt.Properties))
	}
	if stmt.External {
		table.Kind, table.Engine = "EXTERNAL TABLE", stmt.Engine
	}
	if key := stmt.KeyDesc; key != nil {
		table.Clauses = append(table.Clauses, keyClause(key.Type, key.Columns))
	}
	table.Clauses = append(table.Clauses, storage...)
	table.SortingKeys = quoteBackticks(stmt.OrderBy)
	table.Indexes = append(table.Indexes, indexes(stmt.Indexes)...)
	return setPartitions(table, stmt.PartitionBy, text)
}

func indexes(defs []*ast.IndexDef) []*metadatapb.IndexMetadata {
	var list []*metadatapb.IndexMetadata
	for _, index := range defs {
		list = append(list, &metadatapb.IndexMetadata{
			Name:        index.Name,
			Visible:     true,
			Type:        strings.ToUpper(index.IndexType),
			Expressions: index.Columns,
			Comment:     index.Comment,
			Options:     indexOptions(index.Properties),
		})
	}
	return list
}

func setColumnParts(column *metadatapb.ColumnMetadata, def *ast.ColumnDef, text string) {
	column.Type = nodeText(text, def.Type)
	if def.AggType != "" {
		column.Clauses = []string{def.AggType}
	}
	// information_schema gives an HLL or a BITMAP column a default of its own, a
	// zero byte, that no statement states.
	column.Default = ""
	if column.Nullable {
		column.Default = "NULL"
	}
	switch {
	case def.AutoInc:
		column.Default = autoIncrementSymbol
	case def.Generated != nil:
		column.Default = ""
		column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: nodeText(text, def.Generated)}
	case def.Default != nil:
		column.Default = nodeText(text, def.Default)
		if _, call := def.Default.(*ast.FuncCallExpr); call && !isCurrentTimestampLike(column.Default) {
			column.Default = "(" + column.Default + ")"
		}
	default:
	}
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
// list.
func setPartitions(table *metadatapb.TableMetadata, partition *ast.PartitionDesc, text string) error {
	if partition == nil {
		return nil
	}
	clause := nodeText(text, partition)
	if len(partition.Partitions) > 0 {
		clause = text[partition.Loc.Start:partition.Partitions[0].Loc.Start]
		clause = strings.TrimSuffix(strings.TrimSpace(clause), "(")
	} else if partition.HasDefinitions {
		clause = strings.TrimSpace(strings.TrimSuffix(clause, ")"))
		clause = strings.TrimSuffix(clause, "(")
	}
	clause = strings.TrimSpace(clause)
	if len(clause) < len("PARTITION BY") || !strings.EqualFold(clause[:len("PARTITION BY")], "PARTITION BY") {
		return fmt.Errorf("%q is not a PARTITION BY clause", clause)
	}
	clause = strings.TrimSpace(clause[len("PARTITION BY"):])
	kind := metadatapb.TablePartitionMetadata_RANGE
	if partition.Type == "LIST" {
		kind = metadatapb.TablePartitionMetadata_LIST
	}
	table.PartitionBy = "PARTITION BY " + clause
	for _, item := range partition.Partitions {
		stated := nodeText(text, item)
		_, value, ok := strings.Cut(stated, " VALUES ")
		if !ok {
			return fmt.Errorf("partition %q states no VALUES: %s", item.Name, stated)
		}
		table.Partitions = append(table.Partitions, &metadatapb.TablePartitionMetadata{
			Name: item.Name, Type: kind, Expression: clause, Value: strings.TrimSpace(value),
		})
	}
	return nil
}

// setViewParts reads a view's query and SECURITY from its statement.
func setViewParts(view *metadatapb.ViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateViewStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	view.SqlSecurity = stmt.Security
	return nil
}

// setMaterializedViewParts reads a materialized view's query, indexes, clauses and
// refresh from its statement. tables_config leaves out some of its properties.
func setMaterializedViewParts(view *metadatapb.MaterializedViewMetadata, text string) error {
	stmt, err := parseStatement[*ast.CreateMTMVStmt](text)
	if err != nil {
		return err
	}
	view.Definition = nodeText(text, stmt.Query)
	view.Indexes = indexes(stmt.Indexes)
	view.SortingKeys = quoteBackticks(stmt.OrderBy)
	view.Clauses = storageClauses(stmt.DistributedBy, propertyMap(stmt.Properties))
	if by := stmt.PartitionBy; by != nil {
		view.PartitionBy = "PARTITION BY " + strings.TrimSpace(strings.TrimPrefix(nodeText(text, by), "PARTITION BY"))
	}
	view.Refresh = refreshClause(text)
	return nil
}

func keyClause(model string, columns []string) string {
	return model + " KEY(" + strings.Join(quoteBackticks(columns), ", ") + ")"
}

// storageClauses writes DISTRIBUTED BY and PROPERTIES, each where there is one.
func storageClauses(by *ast.DistributionDesc, properties map[string]string) []string {
	var clauses []string
	if by != nil {
		clause := "DISTRIBUTED BY " + by.Type
		if len(by.Columns) > 0 {
			clause += "(" + strings.Join(quoteBackticks(by.Columns), ", ") + ")"
		}
		if by.Buckets > 0 {
			clause += fmt.Sprintf(" BUCKETS %d", by.Buckets)
		}
		clauses = append(clauses, clause)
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

// refreshClause returns the REFRESH clause, up to the PROPERTIES or the AS
// after it.
func refreshClause(text string) string {
	tokens, _ := srparser.Tokenize(text)
	depth, start := 0, -1
	for _, token := range tokens {
		word := text[token.Loc.Start:token.Loc.End]
		switch {
		case word == "(":
			depth++
		case word == ")":
			depth--
		case depth > 0:
		case start < 0 && word == "REFRESH":
			start = token.Loc.Start
		case word == "PROPERTIES" || word == "AS":
			if start < 0 {
				return ""
			}
			return strings.TrimSpace(text[start:token.Loc.Start])
		default:
		}
	}
	return ""
}

// quoteBackticks quotes each name.
func quoteBackticks(names []string) []string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteBacktick(name)
	}
	return quoted
}
