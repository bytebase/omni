package driver

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"

	"github.com/bytebase/omni/databricks/deparse"
)

// errNotRendered is why a definition is asked of the server instead.
var errNotRendered = errors.New("the listing does not state the whole definition")

// definition writes the statement that creates a table or view, from what a
// listing states of it. It holds what SHOW CREATE TABLE states, which costs a
// statement for each object: TestDefinitionsMatchTheServer compares the two.
//
// A materialized view and a streaming table are not written here because no
// listing states what they cluster by, nor is an external table that is not
// Delta, whose reader options the pinned workspace cannot show. constraints are
// the table's own, which a listing leaves out, and query is a view's.
func definition(info *catalogapi.TableInfo, constraints []string, query string) (string, error) {
	name := deparse.QualifiedName(info.CatalogName, info.SchemaName, info.Name)
	switch info.TableType {
	case catalogapi.TableTypeView, catalogapi.TableTypeMetricView:
		return viewDefinition(name, info, query)
	case catalogapi.TableTypeManaged, catalogapi.TableTypeManagedShallowClone, catalogapi.TableTypeExternal, catalogapi.TableTypeExternalShallowClone:
		if info.DataSourceFormat != catalogapi.DataSourceFormatDelta && !isIceberg(info) {
			return "", errNotRendered
		}
		return tableDefinition(name, info, constraints)
	default:
		return "", errNotRendered
	}
}

func viewDefinition(name string, info *catalogapi.TableInfo, query string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE VIEW %s", name)
	if len(info.Columns) > 0 {
		columns := make([]string, 0, len(info.Columns))
		for _, column := range sortedColumns(info.Columns) {
			text := deparse.QuoteIdentifier(column.Name)
			if column.Comment != "" {
				text += " COMMENT " + quoteString(column.Comment)
			}
			columns = append(columns, text)
		}
		fmt.Fprintf(&b, " (\n  %s)", strings.Join(columns, ",\n  "))
	}
	writeComment(&b, info)
	if collation := info.Properties["collation"]; collation != "" {
		fmt.Fprintf(&b, "\nDEFAULT COLLATION %s", collation)
	}
	writeProperties(&b, info, func(name string) bool {
		return name == "collation" || hasAnyPrefix(name, "view.", "metric_view.", "io.unitycatalog.", "spark.internal.")
	})
	if info.TableType == catalogapi.TableTypeMetricView {
		if strings.Contains(query, "$$") {
			return "", errNotRendered
		}
		// Whole, where SHOW CREATE TABLE adds a line at each end.
		fmt.Fprintf(&b, "\nWITH METRICS\nLANGUAGE YAML\nAS $$%s$$", query)
		return b.String(), nil
	}
	if mode := info.Properties["view.schemaMode"]; mode != "" {
		fmt.Fprintf(&b, "\nWITH SCHEMA %s", mode)
	}
	fmt.Fprintf(&b, "\nAS %s", query)
	return b.String(), nil
}

func tableDefinition(name string, info *catalogapi.TableInfo, constraints []string) (string, error) {
	var elements, partitions []string
	columns := sortedColumns(info.Columns)
	for _, column := range columns {
		text, err := columnDefinition(&column, columns)
		if err != nil {
			return "", err
		}
		elements = append(elements, text)
	}
	for _, column := range slices.SortedStableFunc(slices.Values(columns), func(a, b catalogapi.ColumnInfo) int { return a.PartitionIndex - b.PartitionIndex }) {
		// The first partition's index is the 0 the SDK keeps only here.
		if column.PartitionIndex > 0 || slices.Contains(column.ForceSendFields, "PartitionIndex") {
			partitions = append(partitions, deparse.QuoteIdentifier(column.Name))
		}
	}
	elements = append(elements, constraints...)

	var b strings.Builder
	fmt.Fprintf(&b, "CREATE TABLE %s", name)
	if len(elements) > 0 {
		fmt.Fprintf(&b, " (\n  %s)", strings.Join(elements, ",\n  "))
	}
	iceberg := isIceberg(info)
	if iceberg {
		b.WriteString("\nUSING ICEBERG")
	} else {
		b.WriteString("\nUSING DELTA")
	}
	writePairs(&b, "OPTIONS", info.Properties, func(name string) (string, bool) { return strings.CutPrefix(name, "option.") })

	clusters, err := clusterColumns(info.Properties["clusteringColumns"])
	if err != nil {
		return "", err
	}
	if info.Properties["delta.liquid.hierarchicalClusteringColumns"] != "" {
		// How an Iceberg table keeps its partitions.
		partitions, clusters = clusters, nil
	}
	if len(partitions) > 0 {
		fmt.Fprintf(&b, "\nPARTITIONED BY (%s)", strings.Join(partitions, ", "))
	}
	writeComment(&b, info)
	// A managed table's files are the service's to place, a shallow clone's too.
	if info.TableType == catalogapi.TableTypeExternal || info.TableType == catalogapi.TableTypeExternalShallowClone {
		if info.StorageLocation == "" {
			return "", errNotRendered
		}
		fmt.Fprintf(&b, "\nLOCATION %s", quoteString(info.StorageLocation))
	}
	if collation := info.Properties["collation"]; collation != "" {
		fmt.Fprintf(&b, "\nDEFAULT COLLATION %s", collation)
	}
	if filter := info.RowFilter; filter != nil {
		fmt.Fprintf(&b, "\nWITH ROW FILTER %s ON (%s)", quoteFullName(filter.FunctionName), strings.Join(arguments(filter.InputColumnNames, columns), ", "))
	}
	auto := info.Properties["clusterByAuto"] == "true"
	switch {
	case len(clusters) > 0:
		fmt.Fprintf(&b, "\nCLUSTER BY (%s)", strings.Join(clusters, ", "))
	case auto:
		b.WriteString("\nCLUSTER BY AUTO")
	default:
	}
	clustered := auto || len(clusters) > 0
	writeProperties(&b, info, func(name string) bool {
		return isServiceProperty(name) || clustered && isProtocolProperty(name) || iceberg && isIcebergProperty(name, info.Properties[name])
	})
	return b.String(), nil
}

// isServiceProperty reports whether a table's property is the service's own
// record, which SHOW CREATE TABLE leaves out or states as a clause.
func isServiceProperty(name string) bool {
	switch name {
	case "clusterByAuto", "clusteringColumns", "collation",
		"delta.columnMapping.maxColumnId", "delta.feature.clustering",
		"delta.lastCommitTimestamp", "delta.lastUpdateVersion",
		"delta.rowTracking.materializedRowCommitVersionColumnName", "delta.rowTracking.materializedRowIdColumnName":
		return true
	default:
		return hasAnyPrefix(name, "option.", "io.unitycatalog.", "databricks.internal.", "spark.sql.statistics.")
	}
}

// isProtocolProperty reports whether a property is part of the protocol that
// clustering a table raises, which SHOW CREATE TABLE leaves to the clause.
func isProtocolProperty(name string) bool {
	return name == "delta.feature.domainMetadata" || name == "delta.minReaderVersion" || name == "delta.minWriterVersion"
}

// icebergDefaults are the properties the service gives every Iceberg table.
var icebergDefaults = map[string]string{
	"gc.enabled":                           "false",
	"history.expire.max-snapshot-age-ms":   "0",
	"history.expire.min-snapshots-to-keep": "100",
	"write.metadata.compression-codec":     "gzip",
	"write.object-storage.enabled":         "true",
	"write.parquet.compression-codec":      "zstd",
	"write.summary.partition-limit":        "100",
	"write.wap.enabled":                    "false",
}

// isIcebergProperty reports whether a managed Iceberg table's property is the
// service's: where its files are, a default, or how Delta keeps it. The two
// settings that clustering an Iceberg table requires stay.
func isIcebergProperty(name, value string) bool {
	switch name {
	case "delta.enableDeletionVectors", "delta.enableRowTracking":
		return false
	case "write.data.path", "write.metadata.path":
		return true
	default:
		standard, ok := icebergDefaults[name]
		return ok && standard == value || hasAnyPrefix(name, "delta.", "databricks.")
	}
}

// isIceberg reports whether a table was created USING ICEBERG. The service
// keeps one as a Delta table that Iceberg clients may write.
func isIceberg(info *catalogapi.TableInfo) bool {
	if info.DataSourceFormat == catalogapi.DataSourceFormatIceberg {
		return true
	}
	for name := range info.Properties {
		if strings.HasPrefix(name, "delta.feature.icebergWriterCompat") {
			return true
		}
	}
	return false
}

// columnDefinition writes one column of a table.
func columnDefinition(column *catalogapi.ColumnInfo, columns []catalogapi.ColumnInfo) (string, error) {
	field, err := parseField(column.Name, column.TypeJson)
	if err != nil {
		return "", err
	}
	columnType, err := field.typeText(true)
	if err != nil {
		return "", err
	}
	text := deparse.QuoteIdentifier(column.Name) + " " + columnType
	if !field.Nullable {
		text += " NOT NULL"
	}
	switch {
	case field.Metadata.IdentityStart != nil && field.Metadata.IdentityStep != nil:
		kind := "ALWAYS"
		if field.Metadata.IdentityInsert {
			kind = "BY DEFAULT"
		}
		text += fmt.Sprintf(" GENERATED %s AS IDENTITY (START WITH %s INCREMENT BY %s)", kind, *field.Metadata.IdentityStart, *field.Metadata.IdentityStep)
	case field.Metadata.Generated != "":
		text += " GENERATED ALWAYS AS ( " + field.Metadata.Generated + " )"
	case field.Metadata.Default != "":
		text += " DEFAULT " + field.Metadata.Default
	default:
	}
	if column.Comment != "" {
		text += " COMMENT " + quoteString(column.Comment)
	}
	if mask := column.Mask; mask != nil {
		text += " MASK " + quoteFullName(mask.FunctionName)
		if len(mask.UsingColumnNames) > 0 {
			text += " USING COLUMNS (" + strings.Join(arguments(mask.UsingColumnNames, columns), ", ") + ")"
		}
	}
	return text, nil
}

// dataField is a column or a field of a struct in the JSON Spark keeps a schema
// as, which states more than the SQL text beside it: nested comments, NOT NULL,
// and what a column is generated from.
type dataField struct {
	Name     string          `json:"name"`
	Type     json.RawMessage `json:"type"`
	Nullable bool            `json:"nullable"`
	Metadata struct {
		Comment        string            `json:"comment"`
		Default        string            `json:"CURRENT_DEFAULT"`
		Generated      string            `json:"delta.generationExpression"`
		IdentityStart  *json.Number      `json:"delta.identity.start"`
		IdentityStep   *json.Number      `json:"delta.identity.step"`
		IdentityInsert bool              `json:"delta.identity.allowExplicitInsert"`
		Collations     map[string]string `json:"__COLLATIONS"`
		Mode           string            `json:"mode"`
	} `json:"metadata"`
}

// parseField reads a column or parameter from the JSON the service states it in.
func parseField(name, typeJSON string) (*dataField, error) {
	field := &dataField{}
	if err := json.Unmarshal([]byte(typeJSON), field); err != nil {
		return nil, fmt.Errorf("%w: column %q: %w", errNotRendered, name, err)
	}
	return field, nil
}

// typeText writes the field's type as SQL. whole adds what a CREATE TABLE
// needs and a reader does not: the default collation and nested comments.
func (f *dataField) typeText(whole bool) (string, error) {
	return f.writeType(f.Type, f.Name, whole)
}

// writeType writes the type at path, which is how the field's metadata names
// the collations within it: the field, then element, key or value.
func (f *dataField) writeType(raw json.RawMessage, path string, whole bool) (string, error) {
	var name string
	if json.Unmarshal(raw, &name) == nil {
		return f.scalarType(name, path, whole)
	}
	var nested struct {
		Type    string          `json:"type"`
		Element json.RawMessage `json:"elementType"`
		Key     json.RawMessage `json:"keyType"`
		Value   json.RawMessage `json:"valueType"`
		Fields  []dataField     `json:"fields"`
	}
	if err := json.Unmarshal(raw, &nested); err != nil {
		return "", fmt.Errorf("%w: type of %q: %w", errNotRendered, path, err)
	}
	switch nested.Type {
	case "array":
		element, err := f.writeType(nested.Element, path+".element", whole)
		return "ARRAY<" + element + ">", err
	case "map":
		key, err := f.writeType(nested.Key, path+".key", whole)
		if err != nil {
			return "", err
		}
		value, err := f.writeType(nested.Value, path+".value", whole)
		return "MAP<" + key + ", " + value + ">", err
	case "struct":
		fields := make([]string, 0, len(nested.Fields))
		for _, field := range nested.Fields {
			fieldType, err := field.typeText(whole)
			if err != nil {
				return "", err
			}
			if !whole {
				fields = append(fields, field.Name+": "+fieldType)
				continue
			}
			text := deparse.QuoteIdentifier(field.Name) + ": " + fieldType
			if !field.Nullable {
				text += " NOT NULL"
			}
			if field.Metadata.Comment != "" {
				text += " COMMENT " + quoteString(field.Metadata.Comment)
			}
			fields = append(fields, text)
		}
		return "STRUCT<" + strings.Join(fields, ", ") + ">", nil
	default:
		return "", fmt.Errorf("%w: type %q of %q", errNotRendered, nested.Type, path)
	}
}

func (f *dataField) scalarType(name, path string, whole bool) (string, error) {
	base, _, _ := strings.Cut(name, "(")
	switch base {
	case "byte":
		return "TINYINT", nil
	case "short":
		return "SMALLINT", nil
	case "integer":
		return "INT", nil
	case "long":
		return "BIGINT", nil
	case "string", "varchar", "char":
		text := strings.ToUpper(name)
		// A collation is stated with the library it is from, as icu.UNICODE.
		collation := f.Metadata.Collations[path]
		if _, after, ok := strings.Cut(collation, "."); ok {
			collation = after
		}
		if collation == "" && whole {
			collation = "UTF8_BINARY"
		}
		if collation != "" {
			text += " COLLATE " + collation
		}
		return text, nil
	case "geography", "geometry":
		return geospatialType(base, name)
	case "float", "double", "decimal", "boolean", "binary", "date", "timestamp", "timestamp_ntz", "variant", "void",
		"interval year", "interval month", "interval year to month",
		"interval day", "interval hour", "interval minute", "interval second",
		"interval day to hour", "interval day to minute", "interval day to second",
		"interval hour to minute", "interval hour to second", "interval minute to second":
		return strings.ToUpper(name), nil
	default:
		return "", fmt.Errorf("%w: type %q", errNotRendered, name)
	}
}

// geospatialType writes a geospatial type by the number of its reference
// system, which Spark's JSON states by authority: OGC:CRS84, EPSG:3857, SRID:0.
func geospatialType(base, name string) (string, error) {
	system := strings.TrimSuffix(strings.TrimPrefix(name, base+"("), ")")
	system, _, _ = strings.Cut(system, ",")
	number := "4326"
	if system != "OGC:CRS84" {
		_, after, ok := strings.Cut(system, ":")
		if !ok || after == "" || strings.Trim(after, "0123456789") != "" {
			return "", fmt.Errorf("%w: type %q", errNotRendered, name)
		}
		number = after
	}
	return strings.ToUpper(base) + "(" + number + ")", nil
}

// clusterColumns reads the paths a table clusters by, as [["a"],["s","x"]].
func clusterColumns(text string) ([]string, error) {
	if text == "" {
		return nil, nil
	}
	var paths [][]string
	if err := json.Unmarshal([]byte(text), &paths); err != nil {
		return nil, fmt.Errorf("%w: clustering columns: %w", errNotRendered, err)
	}
	columns := make([]string, len(paths))
	for i, path := range paths {
		columns[i] = deparse.QualifiedName(path...)
	}
	return columns, nil
}

// arguments writes what a mask or a row filter reads: a column by its quoted name, and a
// literal as it was written.
func arguments(names []string, columns []catalogapi.ColumnInfo) []string {
	written := make([]string, len(names))
	for i, name := range names {
		written[i] = name
		if slices.ContainsFunc(columns, func(column catalogapi.ColumnInfo) bool { return strings.EqualFold(column.Name, name) }) {
			written[i] = deparse.QuoteIdentifier(name)
		}
	}
	return written
}

func sortedColumns(columns []catalogapi.ColumnInfo) []catalogapi.ColumnInfo {
	return slices.SortedStableFunc(slices.Values(columns), func(a, b catalogapi.ColumnInfo) int { return a.Position - b.Position })
}

func writeComment(b *strings.Builder, info *catalogapi.TableInfo) {
	if info.Comment != "" {
		fmt.Fprintf(b, "\nCOMMENT %s", quoteString(info.Comment))
	}
}

func writeProperties(b *strings.Builder, info *catalogapi.TableInfo, skip func(name string) bool) {
	writePairs(b, "TBLPROPERTIES", info.Properties, func(name string) (string, bool) { return name, !skip(name) })
}

// writePairs writes a clause of the pairs that keep holds, in name order.
func writePairs(b *strings.Builder, clause string, pairs map[string]string, keep func(name string) (string, bool)) {
	var written []string
	for _, name := range slices.Sorted(maps.Keys(pairs)) {
		if kept, ok := keep(name); ok {
			written = append(written, quoteString(kept)+" = "+quoteString(pairs[name]))
		}
	}
	if len(written) > 0 {
		fmt.Fprintf(b, "\n%s (\n  %s)", clause, strings.Join(written, ",\n  "))
	}
}

// quoteFullName quotes the parts of a full name. Unity Catalog allows no dot in
// one.
func quoteFullName(name string) string { return deparse.QualifiedName(strings.Split(name, ".")...) }

var stringEscapes = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

func quoteString(text string) string { return "'" + stringEscapes.Replace(text) + "'" }

func hasAnyPrefix(text string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(text, prefix) })
}
