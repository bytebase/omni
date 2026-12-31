package driver

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"

	"github.com/bytebase/omni/databricks/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// errNotListed is why an object's definition is asked of the server instead.
var errNotListed = errors.New("the listing does not state the whole definition")

// listedLayout returns what a listing states of a table or view that only
// Databricks does. With the columns, it holds what SHOW CREATE TABLE states,
// which costs a statement for each object: TestDefinitionsMatchTheServer
// compares the two.
//
// A materialized view and a streaming table are not read here because no listing
// states what they cluster by, nor is an external table that is not Delta, whose
// reader options the pinned workspace cannot show. keys are the table's own, which
// a listing leaves out.
func listedLayout(info *catalogapi.TableInfo, keys tableKeys) (*objectLayout, error) {
	switch info.TableType {
	case catalogapi.TableTypeView, catalogapi.TableTypeMetricView:
		schemaMode := info.Properties["view.schemaMode"]
		if schemaMode == "" && info.TableType == catalogapi.TableTypeView {
			// Spark's default for a view that states none (viewSchemaMode):
			// https://github.com/apache/spark/blob/v4.0.0/sql/catalyst/src/main/scala/org/apache/spark/sql/catalyst/catalog/interface.scala
			schemaMode = "BINDING"
		}
		return &objectLayout{
			collation:  info.Properties["collation"],
			schemaMode: schemaMode,
			metricView: info.TableType == catalogapi.TableTypeMetricView,
			properties: keepPairs(info.Properties, func(name string) (string, bool) {
				return name, name != "collation" && !hasAnyPrefix(name, "view.", "metric_view.", "io.unitycatalog.", "spark.internal.")
			}),
		}, nil
	case catalogapi.TableTypeManaged, catalogapi.TableTypeManagedShallowClone, catalogapi.TableTypeExternal, catalogapi.TableTypeExternalShallowClone:
		if info.DataSourceFormat != catalogapi.DataSourceFormatDelta && !isIceberg(info) {
			return nil, errNotListed
		}
		return tableLayout(info, keys)
	default:
		return nil, errNotListed
	}
}

func tableLayout(info *catalogapi.TableInfo, keys tableKeys) (*objectLayout, error) {
	layout := &objectLayout{
		format:        "DELTA",
		readerOptions: keepPairs(info.Properties, func(name string) (string, bool) { return strings.CutPrefix(name, "option.") }),
		collation:     info.Properties["collation"],
		rowFilter:     rowFilter(info),
		keys:          keys,
	}
	iceberg := isIceberg(info)
	if iceberg {
		layout.format = "ICEBERG"
	}
	clusters, err := clusterColumns(info.Properties["clusteringColumns"])
	if err != nil {
		return nil, err
	}
	if info.Properties["delta.liquid.hierarchicalClusteringColumns"] != "" {
		// How an Iceberg table keeps its partitions.
		var names []string
		for _, path := range clusters {
			if len(path) != 1 {
				return nil, fmt.Errorf("%w: partition column %q", errNotListed, path)
			}
			names = append(names, path[0])
		}
		layout.partitionBy = partitionedBy(names)
	} else {
		layout.partitionBy = partitionedBy(partitionColumns(info.Columns))
		for _, path := range clusters {
			layout.sortingKeys = append(layout.sortingKeys, deparse.QualifiedName(path...))
		}
	}
	// A managed table's files are the service's to place, a shallow clone's too.
	if isExternal(info) {
		if info.StorageLocation == "" {
			return nil, errNotListed
		}
		layout.location = info.StorageLocation
	}
	auto := info.Properties["clusterByAuto"] == "true"
	layout.clusterByAuto = auto && len(layout.sortingKeys) == 0
	clustered := auto || len(layout.sortingKeys) > 0
	layout.properties = keepPairs(info.Properties, func(name string) (string, bool) {
		return name, !isServiceProperty(name) && !(clustered && isProtocolProperty(name)) && !(iceberg && isIcebergProperty(name, info.Properties[name]))
	})
	return layout, nil
}

func isExternal(info *catalogapi.TableInfo) bool {
	return info.TableType == catalogapi.TableTypeExternal || info.TableType == catalogapi.TableTypeExternalShallowClone
}

// partitionColumns returns the names of the columns that partition a table, in
// the partition's order.
func partitionColumns(columns []catalogapi.ColumnInfo) []string {
	var names []string
	for _, column := range slices.SortedStableFunc(slices.Values(columns), func(a, b catalogapi.ColumnInfo) int { return a.PartitionIndex - b.PartitionIndex }) {
		// The first partition's index is the 0 the SDK keeps only here.
		if column.PartitionIndex > 0 || slices.Contains(column.ForceSendFields, "PartitionIndex") {
			names = append(names, column.Name)
		}
	}
	return names
}

// rowFilter returns the clause of the function that filters a table's rows, or
// nothing for none.
func rowFilter(info *catalogapi.TableInfo) string {
	if info.RowFilter == nil {
		return ""
	}
	return rowFilterClause(info.RowFilter.FunctionName, arguments(info.RowFilter.InputColumnNames, info.Columns))
}

func rowFilterClause(function string, reads []string) string {
	return "WITH ROW FILTER " + quoteFullName(function) + " ON (" + strings.Join(reads, ", ") + ")"
}

func maskClause(function string, reads []string) string {
	clause := "MASK " + quoteFullName(function)
	if len(reads) > 0 {
		clause += " USING COLUMNS (" + strings.Join(reads, ", ") + ")"
	}
	return clause
}

// quoteFullName quotes the parts of a full name. Unity Catalog allows no dot in
// one.
func quoteFullName(name string) string { return deparse.QualifiedName(strings.Split(name, ".")...) }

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

// stateColumn adds to a column what the statement that creates its table needs.
func stateColumn(column *metadatapb.ColumnMetadata, info *catalogapi.ColumnInfo, columns []catalogapi.ColumnInfo) error {
	field, err := parseField(info.Name, info.TypeJson)
	if err != nil {
		return err
	}
	columnType, err := field.typeText(true)
	if err != nil {
		return err
	}
	column.DeclaredType = columnType
	if mask := info.Mask; mask != nil {
		column.Clauses = []string{maskClause(mask.FunctionName, arguments(mask.UsingColumnNames, columns))}
	}
	column.Nullable = field.Nullable
	switch {
	case field.Metadata.IdentityStart != nil && field.Metadata.IdentityStep != nil:
		start, err := field.Metadata.IdentityStart.Int64()
		if err != nil {
			return fmt.Errorf("%w: identity of %q: %w", errNotListed, info.Name, err)
		}
		step, err := field.Metadata.IdentityStep.Int64()
		if err != nil {
			return fmt.Errorf("%w: identity of %q: %w", errNotListed, info.Name, err)
		}
		stateIdentity(column, field.Metadata.IdentityInsert, start, step)
	case field.Metadata.Generated != "":
		column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_STORED, Expression: field.Metadata.Generated}
	default:
	}
	return nil
}

func stateIdentity(column *metadatapb.ColumnMetadata, byDefault bool, start, step int64) {
	column.IsIdentity, column.IdentitySeed, column.IdentityIncrement = true, start, step
	column.IdentityGeneration = metadatapb.ColumnMetadata_ALWAYS
	if byDefault {
		column.IdentityGeneration = metadatapb.ColumnMetadata_BY_DEFAULT
	}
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
		return nil, fmt.Errorf("%w: column %q: %w", errNotListed, name, err)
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
		return "", fmt.Errorf("%w: type of %q: %w", errNotListed, path, err)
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
				text += " COMMENT " + deparse.QuoteString(field.Metadata.Comment)
			}
			fields = append(fields, text)
		}
		return "STRUCT<" + strings.Join(fields, ", ") + ">", nil
	default:
		return "", fmt.Errorf("%w: type %q of %q", errNotListed, nested.Type, path)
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
		return "", fmt.Errorf("%w: type %q", errNotListed, name)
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
			return "", fmt.Errorf("%w: type %q", errNotListed, name)
		}
		number = after
	}
	return strings.ToUpper(base) + "(" + number + ")", nil
}

// clusterColumns reads the paths a table clusters by, as [["a"],["s","x"]].
func clusterColumns(text string) ([][]string, error) {
	if text == "" {
		return nil, nil
	}
	var paths [][]string
	if err := json.Unmarshal([]byte(text), &paths); err != nil {
		return nil, fmt.Errorf("%w: clustering columns: %w", errNotListed, err)
	}
	return paths, nil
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

// keepPairs returns the pairs that keep holds, by the name it gives them.
func keepPairs(pairs map[string]string, keep func(name string) (string, bool)) map[string]string {
	kept := map[string]string{}
	for name, value := range pairs {
		if keptName, ok := keep(name); ok {
			kept[keptName] = value
		}
	}
	return kept
}

func hasAnyPrefix(text string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(text, prefix) })
}
