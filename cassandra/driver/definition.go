package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/cassandra/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// schemaRow is a row of a system_schema table as JSON, whose columns differ
// between releases.
type schemaRow map[string]any

// readJSON reads the driver's keyspace from a table of system_schema, whose rows
// Cassandra returns in the order of their names.
func (d *Driver) readJSON(ctx context.Context, c client, table string) ([]schemaRow, error) {
	_, rows, _, err := c.Query(ctx, "SELECT JSON * FROM system_schema."+table+" WHERE keyspace_name = "+sqlLiteral(d.config.Database), 0, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to scan %s: %w", table, err)
	}
	decoded := make([]schemaRow, len(rows))
	for i, row := range rows {
		if len(row.Values) != 1 {
			return nil, fmt.Errorf("failed to scan %s: want 1 value, got %d", table, len(row.Values))
		}
		decoder := json.NewDecoder(strings.NewReader(stringValue(row.Values[0])))
		decoder.UseNumber()
		if err := decoder.Decode(&decoded[i]); err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", table, err)
		}
	}
	return decoded, nil
}

func (r schemaRow) text(name string) string {
	text, _ := r[name].(string)
	return text
}

func (r schemaRow) texts(name string) []string {
	values, _ := r[name].([]any)
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i], _ = value.(string)
	}
	return texts
}

// properties returns what WITH sets on a table or a view, each name = value.
// Cassandra keeps them in the columns of the row, beside the ones that identify
// the table and the ones a CREATE no longer takes.
func (r schemaRow) properties() []string {
	var properties []string
	for _, name := range slices.Sorted(maps.Keys(r)) {
		switch name {
		case "keyspace_name", "table_name", "view_name", "id", "flags", "comment", "extensions",
			"base_table_id", "base_table_name", "include_all_columns", "where_clause",
			"read_repair_chance", "dclocal_read_repair_chance":
			continue
		default:
		}
		switch value := r[name].(type) {
		case string:
			properties = append(properties, name+" = "+deparse.QuoteString(value))
		case json.Number:
			properties = append(properties, name+" = "+value.String())
		case bool:
			properties = append(properties, name+" = "+strconv.FormatBool(value))
		case map[string]any:
			var entries []string
			for _, key := range slices.Sorted(maps.Keys(value)) {
				entries = append(entries, deparse.QuoteString(key)+": "+deparse.QuoteString(fmt.Sprint(value[key])))
			}
			properties = append(properties, name+" = {"+strings.Join(entries, ", ")+"}")
		default:
		}
	}
	return properties
}

// argumentType returns the type of an argument or a result. Cassandra states a
// tuple or a user-defined type as frozen, and refuses the word in the CREATE.
func argumentType(stated string) string {
	if inner, ok := strings.CutPrefix(stated, "frozen<"); ok {
		return strings.TrimSuffix(inner, ">")
	}
	return stated
}

func argumentTypes(row schemaRow) []string {
	types := row.texts("argument_types")
	for i, stated := range types {
		types[i] = argumentType(stated)
	}
	return types
}

func functionOf(row schemaRow) *metadatapb.FunctionMetadata {
	name := deparse.QuoteIdentifier(row.text("function_name"))
	types := argumentTypes(row)
	var arguments []string
	for i, argument := range row.texts("argument_names") {
		arguments = append(arguments, deparse.QuoteIdentifier(argument)+" "+types[i])
	}
	onNull := "RETURNS NULL"
	if row["called_on_null_input"] == true {
		onNull = "CALLED"
	}
	body := "$$" + row.text("body") + "$$"
	if strings.Contains(row.text("body"), "$$") {
		body = deparse.QuoteString(row.text("body"))
	}
	return &metadatapb.FunctionMetadata{
		Name:      row.text("function_name"),
		Signature: name + "(" + strings.Join(types, ", ") + ")",
		Definition: fmt.Sprintf("CREATE FUNCTION %s(%s)\n  %s ON NULL INPUT\n  RETURNS %s\n  LANGUAGE %s\n  AS %s",
			name, strings.Join(arguments, ", "), onNull, argumentType(row.text("return_type")), row.text("language"), body),
	}
}

func aggregateOf(row schemaRow) *metadatapb.FunctionMetadata {
	signature := deparse.QuoteIdentifier(row.text("aggregate_name")) + "(" + strings.Join(argumentTypes(row), ", ") + ")"
	definition := fmt.Sprintf("CREATE AGGREGATE %s\n  SFUNC %s\n  STYPE %s", signature, deparse.QuoteIdentifier(row.text("state_func")), argumentType(row.text("state_type")))
	if final := row.text("final_func"); final != "" {
		definition += "\n  FINALFUNC " + deparse.QuoteIdentifier(final)
	}
	if initial := row.text("initcond"); initial != "" {
		definition += "\n  INITCOND " + initial
	}
	return &metadatapb.FunctionMetadata{Name: row.text("aggregate_name"), Signature: signature, Definition: definition}
}
