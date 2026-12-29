package ddlcorpus

import (
	"cmp"
	"context"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// ReadoutRevision numbers the readout: what is read, and how a row is written.
// Answers of another revision are stale.
const ReadoutRevision = 2

// OwnCollation stands for the collation of the case's database, which a
// target's profile chooses.
const OwnCollation = "(the database's)"

// A relation is a catalog view, read in a case's own session with its
// transaction open, and written with a name for each id it holds.
type relation struct {
	view string
	// query reads the rows where they are not a view's.
	query string
	// keep are the rows read, a condition on x; "" for all.
	keep string
	// name is a row's name, "" for a row that is not the fixture's or a
	// case's.
	name func(n *names, r raw) string
	// only are the columns shown, where the view repeats another's; else all
	// but drop.
	only, drop []string
	// ids are the columns that hold the id of a column or an index, each with
	// the column that holds its object's.
	ids map[string]string
	// facts are columns whose value says nothing but that it changed.
	facts map[string]string
}

type raw map[string]string

func fields(s string) []string { return strings.Fields(s) }

// relations are the views read, those the names come from first.
var relations = []relation{
	{view: "databases", keep: "x.database_id = DB_ID()", name: func(*names, raw) string { return DatabaseName },
		only: databaseColumns},
	{view: "database_principals", keep: "x.principal_id > 4 AND x.is_fixed_role = 0", name: named,
		drop: fields("sid owning_principal_id")},
	{view: "schemas", keep: "x.schema_id NOT IN (2, 3, 4)", name: named},
	{view: "assemblies", keep: "x.is_user_defined = 1", name: named, drop: fields("assembly_id")},
	{view: "data_spaces", name: func(_ *names, r raw) string {
		if r["type"] == "PS" {
			return "" // partition_schemes'
		}
		return r["name"]
	}},
	{view: "types", name: func(n *names, r raw) string {
		if r["is_user_defined"] != "true" {
			return ""
		}
		return n.schemas[r["schema_id"]] + "." + r["name"]
	}},
	{view: "table_types", name: func(n *names, r raw) string { return n.schemas[r["schema_id"]] + "." + r["name"] },
		only: fields("is_memory_optimized")},
	{view: "xml_schema_collections", keep: "x.xml_collection_id > 1", name: inSchema},
	{view: "xml_schema_namespace", query: schemaDocuments, name: func(n *names, r raw) string { return n.collections[r["xml_collection_id"]] },
		only: fields("document")},
	{view: "partition_functions", keep: "x.is_system = 0", name: named, drop: fields("is_system")},
	{view: "partition_parameters", name: func(n *names, r raw) string { return n.functions[r["function_id"]] + "." + r["parameter_id"] },
		drop: fields("parameter_id")},
	{view: "partition_range_values", name: func(n *names, r raw) string {
		return n.functions[r["function_id"]] + "." + r["parameter_id"] + "." + r["boundary_id"]
	}, drop: fields("parameter_id boundary_id")},
	{view: "partition_schemes", keep: "x.is_system = 0", name: named, drop: fields("is_system type type_desc")},
	{view: "destination_data_spaces", name: func(n *names, r raw) string { return n.spaces[r["partition_scheme_id"]] + "." + r["destination_id"] },
		drop: fields("partition_scheme_id destination_id")},

	// What holds a partition's part of an incremental statistics has no type.
	{view: "objects", keep: "x.object_id > 100 AND x.type_desc IS NOT NULL", name: func(n *names, r raw) string {
		if t := r["type"]; t == "TT" || t == "IT" {
			return "" // table_types' and internal_tables'
		}
		return n.object(r["object_id"])
	}, facts: map[string]string{"object_id": "made again: a new object id"}},
	{view: "tables", name: object, drop: append(fields("max_column_id_used"), objectColumns...)},
	{view: "views", keep: "x.object_id > 100", name: object, drop: objectColumns},
	{view: "procedures", keep: "x.object_id > 100", name: object, drop: objectColumns},
	{view: "columns", keep: "x.object_id > 100", name: columnOf("object_id", "column_id"),
		// Its flags for what computed_columns, identity_columns and
		// masked_columns hold a row of are kept: they say that it is one.
		drop: fields("system_type_id")},
	{view: "computed_columns", keep: "x.object_id > 100", name: columnOf("object_id", "column_id"),
		only: fields("definition uses_database_collation is_persisted is_index_column_expression")},
	{view: "identity_columns", keep: "x.object_id > 100", name: columnOf("object_id", "column_id"),
		only: fields("seed_value increment_value is_not_for_replication"), facts: map[string]string{"last_value": "values taken"}},
	{view: "masked_columns", keep: "x.object_id > 100 AND x.is_masked = 1", name: columnOf("object_id", "column_id"),
		only: fields("masking_function")},
	{view: "default_constraints", name: object, drop: objectColumns, ids: map[string]string{"parent_column_id": "parent_object_id"}},
	{view: "check_constraints", name: object, drop: objectColumns, ids: map[string]string{"parent_column_id": "parent_object_id"}},
	{view: "key_constraints", name: object, drop: append(fields("unique_index_id"), objectColumns...)},
	{view: "foreign_keys", name: object, drop: objectColumns, ids: map[string]string{"key_index_id": "referenced_object_id"}},
	{view: "foreign_key_columns", name: func(n *names, r raw) string {
		return n.object(r["constraint_object_id"]) + "." + r["constraint_column_id"]
	},
		drop: fields("constraint_object_id constraint_column_id parent_object_id referenced_object_id"),
		ids:  map[string]string{"parent_column_id": "parent_object_id", "referenced_column_id": "referenced_object_id"}},
	{view: "indexes", keep: "x.object_id > 100", name: indexOf, drop: fields("index_id is_hypothetical is_ignored_in_optimization")},
	{view: "index_columns", keep: "x.object_id > 100", name: func(n *names, r raw) string {
		return n.under(indexOf(n, r), n.columns[r["object_id"]+"."+r["column_id"]])
	}, drop: fields("index_id column_id index_column_id")},
	{view: "xml_indexes", name: indexOf, only: fields("using_xml_index_id secondary_type_desc xml_index_type_description path_id"),
		ids: map[string]string{"using_xml_index_id": "object_id"}},
	{view: "selective_xml_index_paths", name: func(n *names, r raw) string { return n.under(indexOf(n, r), r["name"]) },
		drop: fields("index_id path_id name xml_component_id")},
	{view: "selective_xml_index_namespaces", name: func(n *names, r raw) string { return n.under(indexOf(n, r), r["prefix"]) },
		drop: fields("index_id prefix")},
	{view: "spatial_indexes", name: indexOf, only: fields("spatial_index_type_desc tessellation_scheme")},
	{view: "spatial_index_tessellations", name: indexOf, drop: fields("index_id")},
	{view: "hash_indexes", name: indexOf, only: fields("bucket_count")},
	{view: "json_indexes", name: indexOf, only: fields("optimize_for_array_search")},
	{view: "json_index_paths", name: func(n *names, r raw) string { return n.under(indexOf(n, r), r["path"]) }, drop: fields("index_id path")},
	{view: "vector_indexes", name: indexOf, only: fields("vector_index_type distance_metric build_parameters")},
	{view: "stats", keep: "x.object_id > 100", name: statOf, drop: fields("stats_id name stats_generation_method stats_generation_method_desc replica_role_id replica_role_desc replica_name")},
	{view: "stats_columns", keep: "x.object_id > 100", name: func(n *names, r raw) string {
		if n.indexes[r["object_id"]+"."+r["stats_id"]] != "" {
			return "" // an index's statistics are on the index's columns
		}
		return n.under(statOf(n, r), n.columns[r["object_id"]+"."+r["column_id"]])
	}, drop: fields("stats_id column_id")},
	{view: "partitions", keep: "x.object_id > 100", name: func(n *names, r raw) string { return n.under(indexOf(n, r), r["partition_number"]) },
		drop:  fields("partition_id index_id partition_number filestream_filegroup_id"),
		facts: map[string]string{"hobt_id": "new storage"}},
	{view: "sql_modules", keep: "x.object_id > 100", name: func(n *names, r raw) string { return n.module(r["object_id"]) }},
	{view: "parameters", keep: "x.object_id > 100", name: func(n *names, r raw) string {
		p := r["name"]
		if p == "" {
			p = "(returns)"
		}
		return n.under(n.object(r["object_id"]), p)
	}, drop: fields("system_type_id")},
	{view: "function_order_columns", name: columnOf("object_id", "column_id"), drop: fields("column_id")},
	{view: "triggers", name: func(n *names, r raw) string {
		if r["parent_class"] == "0" {
			return r["name"] // the database's own
		}
		return n.object(r["object_id"])
	}, ids: nil},
	{view: "trigger_events", name: func(n *names, r raw) string {
		return n.under(n.module(r["object_id"]), r["type_desc"])
	}, drop: fields("type_desc")},
	{view: "sequences", name: object, drop: append(fields("system_type_id"), objectColumns...),
		facts: map[string]string{"current_value": "values taken", "last_used_value": "values taken", "is_exhausted": "values taken"}},
	{view: "synonyms", name: object, drop: objectColumns},
	{view: "edge_constraints", name: object, drop: objectColumns},
	{view: "edge_constraint_clauses", name: func(n *names, r raw) string { return n.under(n.object(r["object_id"]), r["clause_number"]) },
		drop: fields("clause_number")},
	{view: "periods", name: func(n *names, r raw) string { return n.under(n.object(r["object_id"]), r["name"]) }, drop: fields("name"),
		ids: map[string]string{"start_column_id": "object_id", "end_column_id": "object_id"}},
	{view: "internal_tables", name: func(n *names, r raw) string {
		if n.objects[r["parent_id"]] == nil {
			return "" // the server's own
		}
		return n.object(r["object_id"])
	}, drop: append(fields("parent_minor_id lob_data_space_id filestream_data_space_id"), objectColumns...)},
	{view: "numbered_procedures", name: func(n *names, r raw) string { return n.object(r["object_id"]) + ";" + r["procedure_number"] },
		drop: fields("procedure_number")},
	{view: "numbered_procedure_parameters", name: func(n *names, r raw) string {
		return n.under(n.object(r["object_id"])+";"+r["procedure_number"], r["name"])
	}, drop: fields("procedure_number system_type_id")},
	{view: "change_tracking_tables", name: object, only: fields("is_track_columns_updated_on")},
	{view: "fulltext_catalogs", name: named, drop: fields("fulltext_catalog_id file_id is_importing path")},
	{view: "fulltext_stoplists", name: named, drop: fields("stoplist_id")},
	{view: "fulltext_indexes", name: object, only: fields("is_enabled change_tracking_state_desc")},
	{view: "fulltext_index_columns", name: columnOf("object_id", "column_id"), only: fields("language_id statistical_semantics")},
	{view: "sql_expression_dependencies", name: func(n *names, r raw) string {
		from := n.module(r["referencing_id"])
		if from == "" {
			return ""
		}
		if r["referencing_minor_id"] != "0" {
			from += "." + n.minor(r["referencing_id"], r["referencing_minor_id"], r["referencing_class_desc"])
		}
		to := unhash(r["referenced_entity_name"])
		for _, c := range fields("referenced_schema_name referenced_database_name referenced_server_name") {
			if r[c] != ddlcorpus.Null && r[c] != "" {
				to = r[c] + "." + to
			}
		}
		if own := n.object(r["referenced_id"]); strings.HasPrefix(own, "type:") && r["referenced_class_desc"] == "OBJECT_OR_COLUMN" {
			to = own // a table type's own table
		}
		if r["referenced_minor_id"] != "0" {
			to += "." + n.minor(r["referenced_id"], r["referenced_minor_id"], r["referenced_class_desc"])
		}
		return from + " on " + to
	}, only: fields("referenced_id is_schema_bound_reference is_caller_dependent is_ambiguous referenced_class_desc")},
	{view: "security_policies", name: object, drop: objectColumns},
	{view: "security_predicates", name: func(n *names, r raw) string { return n.under(n.object(r["object_id"]), r["security_predicate_id"]) },
		drop: fields("security_predicate_id")},
	{view: "extended_properties", name: func(n *names, r raw) string {
		return n.securable(r["class_desc"], r["major_id"], r["minor_id"]) + "." + r["name"]
	}, drop: fields("name major_id minor_id class_desc")},
	{view: "sensitivity_classifications", name: func(n *names, r raw) string {
		return n.securable(r["class_desc"], r["major_id"], r["minor_id"])
	}, drop: fields("major_id minor_id class_desc label_id information_type_id")},
	{view: "database_permissions", keep: "x.major_id > 0 OR x.class > 1", name: func(n *names, r raw) string {
		on := n.securable(r["class_desc"], r["major_id"], r["minor_id"])
		if on == "" {
			return ""
		}
		return on + "." + r["permission_name"] + "." + n.principals[r["grantee_principal_id"]]
	}, only: fields("state_desc grantor_principal_id")},
	{view: "event_notifications", name: named, only: fields("parent_class_desc service_name")},
	{view: "plan_guides", name: named, drop: fields("plan_guide_id")},
	{view: "index_resumable_operations", name: indexOf, only: fields("state_desc")},
}

// schemaDocuments writes out what each XML schema collection holds. The
// function that does takes a collection's name in a literal alone.
const schemaDocuments = `DECLARE @x NVARCHAR(MAX) = N'SELECT 0 AS xml_collection_id, CAST(N'''' AS NVARCHAR(MAX)) AS document WHERE 1 = 0';
SELECT @x = @x + N' UNION ALL SELECT ' + CAST(x.xml_collection_id AS NVARCHAR(10)) + N', CAST(XML_SCHEMA_NAMESPACE(N'''
	+ REPLACE(SCHEMA_NAME(x.schema_id), N'''', N'''''') + N''', N''' + REPLACE(x.name, N'''', N'''''') + N''') AS NVARCHAR(MAX))'
FROM sys.xml_schema_collections x WHERE x.xml_collection_id > 1;
EXEC (@x)`

// databaseColumns are the options of the database shown, those a setup may
// alter among them.
var databaseColumns = append(fields("collation_name is_change_tracking_on is_auto_create_stats_on is_query_store_on"), func() []string {
	var out []string
	for col := range databaseOptions {
		out = append(out, col)
	}
	slices.Sort(out)
	return out
}()...)

// objectColumns are what a view of one kind of object repeats of
// sys.objects.
var objectColumns = fields("type type_desc parent_object_id principal_id")

// noise are the columns no relation shows: ids and dates that differ from run
// to run, what the object's name holds, and what replication, change data
// capture and mirrored or stretched tables set, which no case touches.
var noise = func() map[string]bool {
	m := map[string]bool{}
	for _, c := range fields(`object_id schema_id create_date modify_date is_ms_shipped name
		is_published is_schema_published is_replicated has_replication_filter is_merge_published is_sync_tran_subscribed
		is_non_sql_subscribed is_dts_replicated is_auto_executed is_execution_replicated is_repl_serializable_only skips_repl_constraints
		is_tracked_by_cdc has_unchecked_assembly_data is_date_correlation_view has_snapshot is_remote_data_archive_enabled
		is_filetable is_external column_encryption_key_id column_encryption_key_database_name encryption_algorithm_name
		function_id constraint_object_id auto_created`) {
		m[c] = true
	}
	return m
}()

// unset are the values, of columns that belong to a feature few cases or none
// are about (ledger and graph tables, FILESTREAM, encrypted columns) or that
// the oldest release does not have, that say an object does not use it. A row
// shows such a column only when it does.
var unset = map[string]string{
	"encryption_type_desc": ddlcorpus.Null, "graph_type_desc": ddlcorpus.Null, "ledger_view_column_type_desc": ddlcorpus.Null,
	"is_dropped_ledger_column": "false", "is_data_deletion_filter_column": "false", "is_filestream": "false",
	"filestream_data_space_id": ddlcorpus.Null, "ledger_type_desc": "NON_LEDGER_TABLE", "ledger_view_id": ddlcorpus.Null,
	"is_dropped_ledger_table": "false", "is_node": "false", "is_edge": "false", "ledger_view_type_desc": "NON_LEDGER_VIEW",
	"is_dropped_ledger_view": "false", "data_retention_period": "-1", "data_retention_period_unit_desc": "INFINITE",
	"suppress_dup_key_messages": "false",                                             // of an index that ignores duplicates
	"auto_drop":                 "false",                                             // statistics, from 2022
	"xml_compression_desc":      "OFF",                                               // a partition, from 2022
	"vector_base_type_desc":     ddlcorpus.Null, "vector_dimensions": ddlcorpus.Null, // columns, from 2025
	"data_clustering_ordinal": "0", "is_index_column_expression": "false", // an index's columns, and a computed one, from 2025
}

func named(_ *names, r raw) string    { return r["name"] }
func object(n *names, r raw) string   { return n.object(r["object_id"]) }
func inSchema(n *names, r raw) string { return n.schemas[r["schema_id"]] + "." + r["name"] }

func columnOf(obj, col string) func(n *names, r raw) string {
	return func(n *names, r raw) string { return n.under(n.object(r[obj]), n.columns[r[obj]+"."+r[col]]) }
}

func indexOf(n *names, r raw) string {
	return n.under(n.object(r["object_id"]), n.indexes[r["object_id"]+"."+r["index_id"]])
}

func statOf(n *names, r raw) string {
	return n.under(n.object(r["object_id"]), n.stats[r["object_id"]+"."+r["stats_id"]])
}

// names are what the ids of a database stand for.
type names struct {
	schemas, principals, types, spaces, collections, functions map[string]string

	typeTables map[string]string // a table type's id -> its own table's
	parameters map[string]string // object id "." parameter id

	objects  map[string]*objectName
	columns  map[string]string // object id "." column id
	indexes  map[string]string // object id "." index id
	stats    map[string]string // object id "." statistics id
	triggers map[string]string // the database's own
	made     map[string]string // a name the server made -> what stands in for it
}

type objectName struct{ schema, name string }

func (n *names) object(id string) string {
	o := n.objects[id]
	if o == nil {
		return ""
	}
	if o.schema == "" {
		return o.name
	}
	return o.schema + "." + o.name
}

// module is an object's name, or that of a trigger of the database, which is
// none of its objects.
func (n *names) module(id string) string {
	return cmp.Or(n.object(id), n.triggers[id])
}

// under is a part's name under its owner's, "" when either is unknown.
func (n *names) under(owner, part string) string {
	if owner == "" || part == "" {
		return ""
	}
	return owner + "." + part
}

// stand is a name as an answer writes it.
func (n *names) stand(name string) string {
	if s, ok := n.made[name]; ok {
		return s
	}
	return unhash(name)
}

func (n *names) minor(object, id, class string) string {
	switch class {
	case "INDEX":
		return n.indexes[object+"."+id]
	case "STATISTICS":
		return n.stats[object+"."+id]
	}
	if c := n.columns[object+"."+id]; c != "" {
		return c
	}
	return id
}

// securable names what a comment, a permission or a classification is on.
func (n *names) securable(class, major, minor string) string {
	switch class {
	case "DATABASE":
		return DatabaseName
	case "SCHEMA":
		return n.schemas[major]
	case "TYPE":
		return "type:" + n.types[major]
	case "TYPE_COLUMN":
		return n.under("type:"+n.types[major], n.columns[n.typeTables[major]+"."+minor])
	case "DATABASE_FILE":
		return "file " + major
	case "XML_SCHEMA_COLLECTION":
		return n.collections[major]
	case "PARTITION_FUNCTION":
		return n.functions[major]
	case "DATASPACE":
		return n.spaces[major]
	case "DATABASE_PRINCIPAL":
		return n.principals[major]
	}
	o := n.module(major)
	if minor == "0" || o == "" {
		return o
	}
	if class == "PARAMETER" {
		return n.under(o, n.parameters[major+"."+minor])
	}
	return o + "." + n.minor(major, minor, class)
}

// resolve writes a column that holds an id with the name it stands for. It
// returns the column's name as shown.
func (n *names) resolve(rel *relation, r raw, col string) (string, string) {
	v := r[col]
	if v == ddlcorpus.Null {
		return strings.TrimSuffix(col, "_id"), v
	}
	if obj, ok := rel.ids[col]; ok {
		id := r[obj] + "." + v
		name := n.columns[id]
		if strings.Contains(col, "index_id") {
			name = n.indexes[id]
		}
		if v == "0" || name == "" {
			name = ddlcorpus.Null
		}
		return strings.TrimSuffix(col, "_id"), name
	}
	var m map[string]string
	switch col {
	case "user_type_id":
		return "type", n.types[v]
	case "system_type_id":
		return "system_type", n.types[v]
	case "principal_id", "execute_as_principal_id", "grantor_principal_id":
		if v == "-2" {
			return strings.TrimSuffix(col, "_id"), "OWNER"
		}
		m = n.principals
	case "data_space_id", "lob_data_space_id", "filestream_data_space_id":
		m = n.spaces
	case "xml_collection_id":
		m = n.collections
	case "referenced_id":
		var name string
		switch r["referenced_class_desc"] {
		case "TYPE":
			name = n.types[v]
		case "XML_SCHEMA_COLLECTION":
			name = n.collections[v]
		case "PARTITION_FUNCTION":
			name = n.functions[v]
		default:
			name = n.object(v)
		}
		if name == "" {
			name = "(another)"
		}
		return "referenced", name
	case "parent_object_id", "referenced_object_id", "default_object_id", "rule_object_id", "history_table_id",
		"parent_id", "target_object_id", "from_object_id", "to_object_id", "type_table_object_id", "scope_object_id", "ledger_view_id":
		if o := n.object(v); o != "" {
			return strings.TrimSuffix(col, "_id"), o
		}
		if v == "0" {
			return strings.TrimSuffix(col, "_id"), ddlcorpus.Null
		}
		return strings.TrimSuffix(col, "_id"), "(another)"
	default:
		return col, v
	}
	if v == "0" {
		return strings.TrimSuffix(col, "_id"), ddlcorpus.Null
	}
	if name, ok := m[v]; ok {
		return strings.TrimSuffix(col, "_id"), name
	}
	return strings.TrimSuffix(col, "_id"), v
}

// generated stands in an answer for what differs from run to run in a name
// the server made: the digits of the id of its object, or of a GUID.
const generated = "<generated>"

var (
	madeConstraint = regexp.MustCompile(`\b((?:PK|UQ|DF|CK|FK|EC)__[^'"\[\]]*?__)[0-9A-F]{8}(?:[0-9A-F]{8})?\b`)
	madeTableType  = regexp.MustCompile(`\b(TT_[^'"\[\]]*?_)[0-9A-F]{8}\b`)
	// The key of a table a function returns, whose name is made of its id.
	madeReturned = regexp.MustCompile(`\b((?:PK|UQ|DF|CK)__)#[0-9A-F]{7}(__)`)
	madeTypeKey  = regexp.MustCompile(`\b((?:PK|UQ|DF|CK)__TT_[^'"\[\]<]*?_)[0-9A-F]{1,8}(__)`)
	madeHistory  = regexp.MustCompile(`\b((?:ix_)?MSSQL_(?:Temporal|Ledger)HistoryFor_)[0-9]+(?:_[0-9A-F]{8})?\b`)
	// The tables of a vector index, and their indexes.
	madeVector   = regexp.MustCompile(`\b((?:vector_index_Graph_Edge|diskanngraph|quantization)_table_)[0-9]+(_\w+)?\b`)
	madeInternal = regexp.MustCompile(`\b((?:[a-z]+_)+)[1-9][0-9]{6,}(_[0-9]+)?\b`)
	madeTemp     = regexp.MustCompile(`(#[^'"\[\]]*?)_{5,}[0-9A-F]{12}\b`)
	// A graph table's columns and index, and what is left of a dropped ledger
	// table.
	madeGUID    = regexp.MustCompile(`_[0-9A-F]{32}\b`)
	madeDropped = regexp.MustCompile(`\b(MSSQL_DroppedLedger\w+?__)[0-9A-F]{8}(?:[0-9A-F]{8})?(_[0-9A-F]{32})\b`)
)

// unhash writes a name the server made, or a text that holds one, as an
// answer does: DF__plain__z__4AB81AF0 is DF__plain__z__<generated>. The rest of
// such a name is of its table and column. A table type's own table has a made
// name too, TT_tt_35BCFE0A, of which the name of its key holds the start.
func unhash(s string) string {
	s = madeDropped.ReplaceAllString(s, "${1}"+generated+"${2}")
	s = madeGUID.ReplaceAllString(s, "_"+generated)
	s = madeReturned.ReplaceAllString(s, "${1}#"+generated+"${2}")
	s = madeConstraint.ReplaceAllString(s, "${1}"+generated)
	s = madeTableType.ReplaceAllString(s, "${1}"+generated)
	s = madeTypeKey.ReplaceAllString(s, "${1}"+generated+"${2}")
	s = madeHistory.ReplaceAllString(s, "${1}"+generated)
	s = madeVector.ReplaceAllString(s, "${1}"+generated+"${2}")
	s = madeInternal.ReplaceAllString(s, "${1}"+generated+"${2}")
	return madeTemp.ReplaceAllString(s, "${1}_"+generated)
}

// value writes a column's value.
func value(v any) string {
	switch v := v.(type) {
	case nil:
		return ddlcorpus.Null
	case []byte:
		if utf8.Valid(v) && strings.IndexFunc(string(v), func(r rune) bool { return unicode.IsControl(r) && !unicode.IsSpace(r) }) < 0 {
			return string(v)
		}
		return "0x" + strings.ToUpper(hex.EncodeToString(v))
	case time.Time:
		return v.Format("2006-01-02T15:04:05.9999999Z07:00")
	}
	return fmt.Sprint(v)
}

// waiting are the views that read in a transaction of their own, which waits
// for the case's where that has altered what they read.
var waiting = []string{"json_index_paths", "selective_xml_index_paths", "selective_xml_index_namespaces"}

// factViews are the views Facts reads: the relations that hold what a rollback
// does not put back, and the names their rows need.
var factViews = map[string]bool{"schemas": true, "types": true, "table_types": true, "objects": true, "identity_columns": true, "sequences": true}

// readout reads the database's catalog.
func (c *session) readout(ctx context.Context, facts bool, less ...string) (*ddlcorpus.Snapshot, error) {
	have := c.views
	if have == nil {
		have = map[string]bool{}
		_, err := c.batch(ctx, "SELECT name FROM sys.all_views WHERE schema_id = SCHEMA_ID('sys')", func(_ int, _ []string, vals []any) error {
			have[value(vals[0])] = true
			return nil
		})
		if err != nil {
			return nil, err
		}
		c.views = have
	}
	var query strings.Builder
	// In sp_executesql, so that these end with the readout and the case's own
	// settings hold after it.
	query.WriteString("SET NOCOUNT ON; SET ROWCOUNT 0;\n")
	var read []*relation
	for i := range relations {
		rel := &relations[i]
		if !have[rel.view] && rel.query == "" || facts && !factViews[rel.view] || slices.Contains(less, rel.view) {
			continue
		}
		read = append(read, rel)
		if rel.query != "" {
			query.WriteString(rel.query + ";\n")
			continue
		}
		query.WriteString("SELECT x.* FROM sys." + rel.view + " x")
		if rel.keep != "" {
			query.WriteString(" WHERE " + rel.keep)
		}
		query.WriteString(";\n")
	}
	sets := make([][]raw, len(read))
	ms, err := c.batch(ctx, query.String(), func(set int, cols []string, vals []any) error {
		r := make(raw, len(cols))
		for i, col := range cols {
			r[col] = c.in(value(vals[i]))
		}
		sets[set] = append(sets[set], r)
		return nil
	}, 1)
	if err != nil {
		return nil, fmt.Errorf("read the catalog: %w", err)
	}
	for _, m := range ms {
		if m.kind == errorMessage {
			return nil, fmt.Errorf("read the catalog: %w", &serverError{m.number, m.text})
		}
	}
	rows := map[string][]raw{}
	for i, rel := range read {
		rows[rel.view] = sets[i]
	}
	numbers := c.numbers
	if facts {
		numbers = maps.Clone(numbers) // it reads no definitions to number by
	}
	n := namesOf(rows, numbers)
	collation := "" // facts reads no databases, and shows no collation
	for _, r := range rows["databases"] {
		collation = r["collation_name"]
	}
	snap := ddlcorpus.NewSnapshot()
	for i, rel := range read {
		if facts && len(rel.facts) == 0 {
			continue
		}
		for _, r := range sets[i] {
			name := rel.name(n, r)
			if name == "" || name == "." {
				continue
			}
			row := &ddlcorpus.Row{Name: name, Cols: map[string]string{}, Facts: map[string]string{}}
			for col, v := range r {
				if fact, ok := rel.facts[col]; ok {
					row.Facts[fact] += col + "=" + v + ";"
					continue
				}
				if !rel.shows(r, col) {
					continue
				}
				shown, v := n.resolve(rel, r, col)
				if shown == "collation_name" && rel.view != "databases" && v == collation {
					v = OwnCollation
				}
				if shown == "definition" { // of a ledger table's view, and a dropped one's
					v = madeGUID.ReplaceAllString(v, "_"+generated)
					v = madeHistory.ReplaceAllString(v, "${1}"+generated)
				}
				row.Cols[shown] = v
			}
			for f, v := range row.Facts {
				// A map gives its columns in any order.
				p := strings.Split(v, ";")
				slices.Sort(p)
				row.Facts[f] = strings.Join(p, ";")
			}
			if err := snap.Add(rel.view, name, row); err != nil {
				return nil, err
			}
		}
	}
	return snap, nil
}

// shows reports whether an answer shows a column of a row.
func (rel *relation) shows(r raw, col string) bool {
	if v, ok := unset[col]; ok && r[col] == v {
		return false
	}
	if rel.only != nil {
		return slices.Contains(rel.only, col)
	}
	if noise[col] || slices.Contains(rel.drop, col) {
		return false
	}
	_, described := r[col+"_desc"]
	return !described
}

// fixedPrincipals are those every database has.
var fixedPrincipals = map[string]string{"0": "public", "1": "dbo", "2": "guest", "3": "INFORMATION_SCHEMA", "4": "sys",
	"16384": "db_owner", "16385": "db_accessadmin", "16386": "db_securityadmin", "16387": "db_ddladmin", "16389": "db_backupoperator",
	"16390": "db_datareader", "16391": "db_datawriter", "16392": "db_denydatareader", "16393": "db_denydatawriter"}

// namesOf reads the names the rows of a readout give.
func namesOf(rows map[string][]raw, numbers map[string]int) *names {
	n := &names{schemas: map[string]string{"2": "guest", "3": "INFORMATION_SCHEMA", "4": "sys"}, principals: maps.Clone(fixedPrincipals),
		types: map[string]string{}, spaces: map[string]string{}, collections: map[string]string{"1": "sys"}, functions: map[string]string{},
		objects: map[string]*objectName{}, columns: map[string]string{}, indexes: map[string]string{}, stats: map[string]string{},
		triggers: map[string]string{}, made: map[string]string{}, typeTables: map[string]string{}, parameters: map[string]string{}}
	byID := func(m map[string]string, view, id string) {
		for _, r := range rows[view] {
			m[r[id]] = r["name"]
		}
	}
	byID(n.schemas, "schemas", "schema_id")
	byID(n.principals, "database_principals", "principal_id")
	byID(n.spaces, "data_spaces", "data_space_id")
	byID(n.functions, "partition_functions", "function_id")
	for _, r := range rows["xml_schema_collections"] {
		n.collections[r["xml_collection_id"]] = n.schemas[r["schema_id"]] + "." + r["name"]
	}
	for _, r := range rows["types"] {
		n.types[r["user_type_id"]] = r["name"]
		if r["is_user_defined"] == "true" {
			n.types[r["user_type_id"]] = n.schemas[r["schema_id"]] + "." + r["name"]
		}
	}
	tableTypes := map[string]string{}
	for _, r := range rows["table_types"] {
		tableTypes[r["type_table_object_id"]] = "type:" + n.schemas[r["schema_id"]] + "." + r["name"]
		n.typeTables[r["user_type_id"]] = r["type_table_object_id"]
	}
	n.nameMade(rows, numbers)
	for _, r := range rows["objects"] {
		id := r["object_id"]
		switch {
		case tableTypes[id] != "":
			n.objects[id] = &objectName{name: tableTypes[id]}
		case r["type"] == "IT", r["is_ms_shipped"] == "true" && tableTypes[r["parent_object_id"]] == "":
		default:
			n.objects[id] = &objectName{schema: n.schemas[r["schema_id"]], name: n.stand(r["name"])}
		}
	}
	for _, r := range rows["internal_tables"] {
		if n.objects[r["parent_id"]] != nil {
			n.objects[r["object_id"]] = &objectName{schema: "sys", name: unhash(r["name"]) + " of " + n.object(r["parent_id"])}
		}
	}
	for _, r := range rows["triggers"] {
		if r["parent_class"] == "0" {
			n.triggers[r["object_id"]] = r["name"]
		}
	}
	for _, r := range rows["parameters"] {
		n.parameters[r["object_id"]+"."+r["parameter_id"]] = r["name"]
	}
	for _, r := range rows["columns"] {
		n.columns[r["object_id"]+"."+r["column_id"]] = unhash(r["name"])
	}
	for _, r := range rows["identity_columns"] {
		n.columns[r["object_id"]+"."+r["column_id"]] = r["name"] // for Facts, which reads no columns
	}
	for _, r := range rows["indexes"] {
		name := n.stand(r["name"])
		if r["name"] == ddlcorpus.Null {
			name = "<heap>"
		}
		n.indexes[r["object_id"]+"."+r["index_id"]] = name
	}
	for _, r := range rows["stats"] {
		n.stats[r["object_id"]+"."+r["stats_id"]] = n.stand(r["name"])
	}
	return n
}

// nameMade names each constraint the server named. Where two of a kind belong
// to one column, or to one table, what stands in for their names is one, and
// all but one get a number. numbers holds those the case's earlier readouts
// gave, which stay; the others go by their definitions, since two that one
// statement made may or may not have the same date.
func (n *names) nameMade(rows map[string][]raw, numbers map[string]int) {
	definitions := map[string]string{}
	for _, view := range []string{"default_constraints", "check_constraints"} {
		for _, r := range rows[view] {
			definitions[r["object_id"]] = r["definition"]
		}
	}
	keyOf := map[string]string{} // object id "." index id -> the key constraint's id
	for _, r := range rows["key_constraints"] {
		keyOf[r["parent_object_id"]+"."+r["unique_index_id"]] = r["object_id"]
	}
	for _, r := range rows["index_columns"] {
		if k := keyOf[r["object_id"]+"."+r["index_id"]]; k != "" {
			definitions[k] += r["index_column_id"] + ":" + r["column_id"] + " "
		}
	}
	for _, r := range rows["foreign_key_columns"] {
		definitions[r["constraint_object_id"]] += r["parent_column_id"] + ">" + r["referenced_object_id"] + "." + r["referenced_column_id"] + " "
	}
	type made struct{ name, stand, in, definition string }
	var others []made
	used := map[string]map[int]bool{} // schema "." what stands in -> its numbers
	for _, r := range rows["objects"] {
		stand := unhash(r["name"])
		if stand == r["name"] {
			continue
		}
		m := made{r["name"], stand, r["schema_id"] + "." + stand, definitions[r["object_id"]]}
		if used[m.in] == nil {
			used[m.in] = map[int]bool{}
		}
		if i := numbers[m.name]; i > 0 {
			used[m.in][i] = true
			n.made[m.name] = numbered(stand, i)
			continue
		}
		others = append(others, m)
	}
	slices.SortFunc(others, func(a, b made) int {
		return cmp.Or(strings.Compare(a.in, b.in), strings.Compare(a.definition, b.definition), strings.Compare(a.name, b.name))
	})
	for _, m := range others {
		i := 1
		for used[m.in][i] {
			i++
		}
		used[m.in][i] = true
		numbers[m.name] = i
		n.made[m.name] = numbered(m.stand, i)
	}
}

func numbered(stand string, i int) string {
	if i == 1 {
		return stand
	}
	return fmt.Sprintf("%s#%d", stand, i)
}
