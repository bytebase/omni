// Package deparse renders synced Cassandra metadata back into CQL.
package deparse

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bytebase/omni/cassandra/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// DatabaseDefinition renders a synced keyspace as the statements that create its
// types, tables, indexes, materialized views, functions and aggregates. A name is
// written without the keyspace, which the caller creates, with the replication of
// its own cluster, and runs the script in.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var stmts []string
	for _, schema := range metadata.GetSchemas() {
		stmts = append(stmts, typeStatements(schema.GetCompositeTypes())...)
		for _, table := range schema.GetTables() {
			stmts = append(stmts, tableStatement(table))
			for _, index := range table.GetIndexes() {
				if !index.GetPrimary() {
					stmts = append(stmts, indexStatement(table.GetName(), index))
				}
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetDefinition() == "" {
				return "", fmt.Errorf("the metadata of materialized view %s does not state its definition", view.GetName())
			}
			key, order := primaryKey(view.GetColumns(), view.GetIndexes())
			stmts = append(stmts, "CREATE MATERIALIZED VIEW "+QuoteIdentifier(view.GetName())+" AS\n"+view.GetDefinition()+"\n"+key+
				properties(order, view.GetComment(), view.GetClauses()))
		}
		for _, function := range schema.GetFunctions() {
			stmts = append(stmts, function.GetDefinition())
		}
	}
	var b strings.Builder
	for _, stmt := range stmts {
		b.WriteString(stmt + ";\n\n")
	}
	return b.String(), nil
}

// typeWord is a word of a type. One that holds others, such as list<, is no type
// that the keyspace defines.
var typeWord = regexp.MustCompile(`"(?:[^"]|"")+"|\w+<?`)

var nativeTypes = strings.Fields("ascii bigint blob boolean counter date decimal double duration float inet int smallint text time timestamp timeuuid tinyint uuid varchar varint")

// typeStatements writes each type after the ones its fields have.
func typeStatements(types []*metadatapb.CompositeTypeMetadata) []string {
	byName := make(map[string]*metadatapb.CompositeTypeMetadata)
	for _, t := range types {
		byName[t.GetName()] = t
	}
	var stmts []string
	var visit func(name string)
	visit = func(name string) {
		t, ok := byName[name]
		if !ok {
			return
		}
		delete(byName, name)
		var fields []string
		for _, field := range t.GetAttributes() {
			for _, word := range typeWord.FindAllString(field.GetType(), -1) {
				if !slices.Contains(nativeTypes, word) {
					visit(unquote(word))
				}
			}
			fields = append(fields, "  "+QuoteIdentifier(field.GetName())+" "+field.GetType())
		}
		stmts = append(stmts, "CREATE TYPE "+QuoteIdentifier(name)+" (\n"+strings.Join(fields, ",\n")+"\n)")
	}
	for _, t := range types {
		visit(t.GetName())
	}
	return stmts
}

// unquote returns the name a word of a type states.
func unquote(word string) string {
	if quoted, ok := strings.CutPrefix(word, `"`); ok {
		return strings.ReplaceAll(strings.TrimSuffix(quoted, `"`), `""`, `"`)
	}
	return word
}

func tableStatement(table *metadatapb.TableMetadata) string {
	var elements []string
	for _, column := range table.GetColumns() {
		elements = append(elements, strings.Join(append([]string{QuoteIdentifier(column.GetName()), column.GetType()}, column.GetClauses()...), " "))
	}
	key, order := primaryKey(table.GetColumns(), table.GetIndexes())
	return "CREATE TABLE " + QuoteIdentifier(table.GetName()) + " (\n  " + strings.Join(append(elements, key), ",\n  ") + "\n)" +
		properties(order, table.GetComment(), table.GetClauses())
}

// primaryKey writes the primary key, and the order of its clustering columns. The
// first key is a column, or the list of the columns of a composite partition key.
func primaryKey(columns []*metadatapb.ColumnMetadata, indexes []*metadatapb.IndexMetadata) (key, order string) {
	i := slices.IndexFunc(indexes, func(index *metadatapb.IndexMetadata) bool { return index.GetPrimary() })
	if i < 0 {
		return "", ""
	}
	var keys, orders []string
	for j, expression := range indexes[i].GetExpressions() {
		isColumn := slices.ContainsFunc(columns, func(column *metadatapb.ColumnMetadata) bool { return column.GetName() == expression })
		if isColumn || !strings.HasPrefix(expression, "(") {
			expression = QuoteIdentifier(expression)
		}
		keys = append(keys, expression)
		if j > 0 {
			direction := " ASC"
			if j < len(indexes[i].GetDescending()) && indexes[i].GetDescending()[j] {
				direction = " DESC"
			}
			orders = append(orders, expression+direction)
		}
	}
	if len(orders) > 0 {
		order = "CLUSTERING ORDER BY (" + strings.Join(orders, ", ") + ")"
	}
	return "PRIMARY KEY (" + strings.Join(keys, ", ") + ")", order
}

func properties(order, comment string, clauses []string) string {
	var all []string
	if order != "" {
		all = append(all, order)
	}
	if comment != "" {
		all = append(all, "comment = "+QuoteString(comment))
	}
	if all = append(all, clauses...); len(all) == 0 {
		return ""
	}
	return " WITH " + strings.Join(all, "\n  AND ")
}

func indexStatement(table string, index *metadatapb.IndexMetadata) string {
	var class string
	var options []string
	for _, option := range index.GetOptions() {
		name, value, _ := strings.Cut(option, "=")
		if name == "class_name" {
			class = value
		} else {
			options = append(options, QuoteString(name)+": "+QuoteString(value))
		}
	}
	on := fmt.Sprintf("INDEX %s ON %s (%s)", QuoteIdentifier(index.GetName()), QuoteIdentifier(table), strings.Join(index.GetExpressions(), ", "))
	if class == "" {
		return "CREATE " + on
	}
	stmt := "CREATE CUSTOM " + on + " USING " + QuoteString(class)
	if len(options) > 0 {
		stmt += " WITH OPTIONS = {" + strings.Join(options, ", ") + "}"
	}
	return stmt
}

var bareIdentifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// QuoteIdentifier returns a name as CQL takes it, in double quotes when a bare
// word would be another name or a keyword. CQL takes some keywords as the name of a
// column but not of a type or a function.
func QuoteIdentifier(name string) string {
	if bareIdentifier.MatchString(name) && !parser.IsKeyword(name) {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// QuoteString returns a text as a CQL string literal.
func QuoteString(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}
