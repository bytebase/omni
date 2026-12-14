package catalog

import (
	"fmt"
	"strings"
)

// formatType returns the SQL-standard type name for a type OID.
//
// pg: src/backend/utils/adt/format_type.c — format_type_with_typemod
func (c *Catalog) formatType(typeOID uint32, typmod int32) string {
	switch typeOID {
	case BOOLOID:
		return "boolean"
	case INT2OID:
		return "smallint"
	case INT4OID:
		return "integer"
	case INT8OID:
		return "bigint"
	case FLOAT4OID:
		return "real"
	case FLOAT8OID:
		return "double precision"
	case NUMERICOID:
		if typmod >= 0 {
			precision := ((typmod - 4) >> 16) & 0xFFFF
			scale := (typmod - 4) & 0xFFFF
			if scale > 0 {
				return fmt.Sprintf("numeric(%d,%d)", precision, scale)
			}
			return fmt.Sprintf("numeric(%d)", precision)
		}
		return "numeric"
	case TEXTOID:
		return "text"
	case VARCHAROID:
		if typmod >= 0 {
			return fmt.Sprintf("character varying(%d)", typmod-4)
		}
		return "character varying"
	case BPCHAROID:
		if typmod >= 0 {
			return fmt.Sprintf("character(%d)", typmod-4)
		}
		return "character"
	case DATEOID:
		return "date"
	case TIMEOID:
		return "time without time zone"
	case TIMETZOID:
		return "time with time zone"
	case TIMESTAMPOID:
		return "timestamp without time zone"
	case TIMESTAMPTZOID:
		return "timestamp with time zone"
	case INTERVALOID:
		return "interval"
	case BYTEAOID:
		return "bytea"
	case UUIDOID:
		return "uuid"
	case JSONOID:
		return "json"
	case JSONBOID:
		return "jsonb"
	case XMLOID:
		return "xml"
	case INETOID:
		return "inet"
	case CIDROID:
		return "cidr"
	case MACADDROID:
		return "macaddr"
	case MONEYOID:
		return "money"
	case BITOID:
		if typmod >= 0 {
			return fmt.Sprintf("bit(%d)", typmod)
		}
		return "bit"
	case VARBITOID:
		if typmod >= 0 {
			return fmt.Sprintf("bit varying(%d)", typmod)
		}
		return "bit varying"
	case UNKNOWNOID:
		return "unknown"
	case NAMEOID:
		return "name"
	case OIDOID:
		return "oid"
	case REGCLASSOID:
		return "regclass"
	case REGTYPEOID:
		return "regtype"
	case TSVECTOROID:
		return "tsvector"
	case TSQUERYOID:
		return "tsquery"
	}

	// For array types, check elem type.
	if t := c.typeByOID[typeOID]; t != nil {
		if t.Category == 'A' && t.Elem != 0 {
			return c.formatType(t.Elem, -1) + "[]"
		}
		// pg: format_type_with_typemod — schema-qualify if not visible
		if !c.TypeIsVisible(typeOID) {
			for _, s := range c.schemaByName {
				if s.OID == t.Namespace {
					return quoteIdentifier(s.Name) + "." + quoteIdentifier(t.TypeName)
				}
			}
		}
		return t.TypeName
	}

	return fmt.Sprintf("oid(%d)", typeOID)
}

// quoteIdentifier quotes an identifier if needed.
//
// pg: src/backend/utils/adt/ruleutils.c — quote_identifier
func quoteIdentifier(name string) string {
	if name == "" {
		return name
	}
	if needsQuoting(name) {
		return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
	}
	return name
}

// needsQuoting checks if an identifier needs quoting.
func needsQuoting(name string) bool {
	if len(name) == 0 {
		return true
	}
	if !isIdentStart(name[0]) {
		return true
	}
	for i := 1; i < len(name); i++ {
		if !isIdentCont(name[i]) {
			return true
		}
	}
	if isReservedWord(name) {
		return true
	}
	for _, c := range name {
		if c >= 'A' && c <= 'Z' {
			return true
		}
	}
	return false
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '$'
}

// isReservedWord checks if an identifier needs quoting per PG's quote_identifier.
// PG quotes everything that is not UNRESERVED_KEYWORD. This includes
// RESERVED_KEYWORD, COL_NAME_KEYWORD, and TYPE_FUNC_NAME_KEYWORD.
//
// pg: src/include/parser/kwlist.h
func isReservedWord(name string) bool {
	switch strings.ToLower(name) {
	// RESERVED_KEYWORD
	case "all", "analyse", "analyze", "and", "any", "array", "as", "asc",
		"asymmetric", "both", "case", "cast", "check", "collate",
		"column", "constraint", "create", "current_catalog",
		"current_date", "current_role", "current_time",
		"current_timestamp", "current_user", "default", "deferrable",
		"desc", "distinct", "do", "else", "end", "except", "false",
		"fetch", "for", "foreign", "from", "grant", "group",
		"having", "in", "initially", "intersect", "into",
		"lateral", "leading", "limit",
		"localtime", "localtimestamp", "not", "null",
		"offset", "on", "only", "or", "order",
		"placing", "primary", "references", "returning",
		"select", "session_user", "some", "symmetric",
		"table", "then", "to", "trailing", "true",
		"union", "unique", "user", "using", "variadic",
		"when", "where", "window", "with":
		return true
	// COL_NAME_KEYWORD
	case "between", "bigint", "bit", "boolean", "char", "character",
		"coalesce", "dec", "decimal", "exists", "extract",
		"float", "greatest", "grouping", "inout", "int", "integer",
		"interval", "json",
		"json_array", "json_arrayagg", "json_exists",
		"json_object", "json_objectagg", "json_query",
		"json_scalar", "json_serialize", "json_table", "json_value",
		"least", "national", "nchar", "none", "normalize", "nullif",
		"numeric", "out", "overlay", "position", "precision",
		"real", "row", "setof", "smallint", "substring", "time",
		"timestamp", "treat", "trim", "values", "varchar",
		"xmlattributes", "xmlconcat", "xmlelement", "xmlexists",
		"xmlforest", "xmlnamespaces", "xmlparse", "xmlpi",
		"xmlroot", "xmlserialize", "xmltable":
		return true
	// TYPE_FUNC_NAME_KEYWORD
	case "authorization", "binary", "collation", "concurrently",
		"cross", "current_schema", "freeze", "full", "ilike",
		"inner", "is", "isnull", "join", "left", "like",
		"natural", "notnull", "outer", "overlaps", "right",
		"similar", "tablesample", "verbose":
		return true
	}
	return false
}

// quoteIdentAlways unconditionally double-quotes an identifier.
func quoteIdentAlways(name string) string {
	return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
}
