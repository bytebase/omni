package catalog

import (
	"fmt"
	"strings"
	"sync"

	nodes "github.com/bytebase/omni/pg/ast"
)

// refusePinnedDrop refuses a DROP of a cast, conversion, text search object,
// procedural language or system catalog that initdb made and pinned:
// PostgreSQL finds the object, and findDependentObjects then refuses to
// delete it, with or without CASCADE. A procedural language an extension
// holds is refused as its member is. Only a statement that names one object
// is judged here, because PostgreSQL looks every object up before it
// deletes any, and the catalog does not look these up. Objects the catalog
// does not keep (conversions, text search objects, languages) are judged by
// the names initdb gives them in pg_catalog, so a name the search path could
// find in another schema first is left alone. Routines, operators, operator
// classes and families are judged where their DROP looks them up.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
// pg: src/backend/catalog/catalog.c — IsPinnedObject
func (c *Catalog) refusePinnedDrop(stmt *nodes.DropStmt) error {
	if c.snapshot || stmt.Objects == nil || len(stmt.Objects.Items) != 1 {
		return nil
	}
	obj := stmt.Objects.Items[0]
	var desc string
	switch objType := nodes.ObjectType(stmt.RemoveType); objType {
	case nodes.OBJECT_CAST:
		desc = c.pinnedCast(obj)
	case nodes.OBJECT_CONVERSION, nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSCONFIGURATION:
		desc = c.pinnedCatalogName(objType, obj)
	case nodes.OBJECT_LANGUAGE:
		_, name := extractDropObjectName(obj)
		switch name {
		case "internal", "c", "sql":
			desc = "language " + name
		case "plpgsql":
			// pg: src/bin/initdb/initdb.c — load_plpgsql (CREATE EXTENSION plpgsql)
			if ext := c.extByName["plpgsql"]; ext != nil {
				return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
					"cannot drop language plpgsql because extension %s requires it\nHint: You can drop extension %s instead.", ext.Name, ext.Name)}
			}
		}
	case nodes.OBJECT_TABLE:
		// A system catalog is refused as one until allow_system_table_mods,
		// and then as pinned.
		schemaName, name := extractDropObjectName(obj)
		if schemaName == "pg_catalog" && c.allowSystemTableMods() {
			if rel := c.systemRelations().byName[[2]string{schemaName, name}]; rel != nil && rel.RelKind == 'r' {
				desc = "table " + quoteIdentifier(name)
			}
		}
	}
	if desc == "" {
		return nil
	}
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because it is required by the database system", desc)}
}

// pinnedSearch reports whether looking an object up by schemaName reaches
// pg_catalog, where initdb's object is, before any schema holding a user
// object of the name: held reports whether a schema holds one. An
// unqualified name is looked for along the search path, which puts
// pg_catalog first unless it names it.
//
// pg: src/backend/catalog/namespace.c — recomputeNamespacePath
func (c *Catalog) pinnedSearch(schemaName string, held func(nsOID uint32) bool) bool {
	if schemaName != "" {
		return schemaName == "pg_catalog" && !held(PGCatalogNamespace)
	}
	for _, nsOID := range c.routineSearchPathWithCatalog() {
		if held(nsOID) {
			return false
		}
		if nsOID == PGCatalogNamespace {
			return true
		}
	}
	return false
}

// pinnedRoutine describes the built-in routine a DROP FUNCTION, PROCEDURE,
// ROUTINE or AGGREGATE finds, "" when it finds another or none. Every
// routine of pg_proc.dat is pinned.
//
// pg: src/backend/parser/parse_func.c — LookupFuncWithArgs
func (c *Catalog) pinnedRoutine(objType nodes.ObjectType, owa *nodes.ObjectWithArgs) string {
	schemaName, name := qualifiedName(owa.Objname)
	argOIDs, err := c.routineArgOIDs(owa)
	if err != nil {
		return ""
	}
	matches := func(argTypes []uint32) bool {
		if len(argTypes) != len(argOIDs) {
			return false
		}
		for i, a := range argOIDs {
			if argTypes[i] != a {
				return false
			}
		}
		return true
	}
	var builtin *BuiltinProc
	for _, p := range c.procByName[name] {
		if c.userProcs[p.OID] != nil {
			continue
		}
		if argOIDs == nil {
			// A name without arguments finds the routine only when it is
			// the one of its name.
			if builtin != nil {
				return ""
			}
			builtin = p
		} else if matches(p.ArgTypes) {
			builtin = p
		}
	}
	if builtin == nil || builtin.OID >= FirstUnpinnedObjectId {
		return ""
	}
	switch objType {
	case nodes.OBJECT_FUNCTION:
		if builtin.Kind == 'p' || builtin.Kind == PROKIND_AGGREGATE {
			return ""
		}
	case nodes.OBJECT_PROCEDURE:
		if builtin.Kind != 'p' {
			return ""
		}
	case nodes.OBJECT_AGGREGATE:
		if builtin.Kind != PROKIND_AGGREGATE {
			return ""
		}
	}
	held := func(nsOID uint32) bool {
		for _, up := range c.userProcs {
			if up.Name == name && up.Schema != nil && up.Schema.OID == nsOID && (argOIDs == nil || matches(up.ArgTypes)) {
				return true
			}
		}
		return false
	}
	if argOIDs == nil {
		// Any routine of the name on the search path makes the name
		// ambiguous or names that one.
		for _, up := range c.userProcs {
			if up.Name == name {
				return ""
			}
		}
	}
	if !c.pinnedSearch(schemaName, held) {
		return ""
	}
	args := make([]string, len(builtin.ArgTypes))
	for i, t := range builtin.ArgTypes {
		args[i] = c.formatType(t, -1)
	}
	return fmt.Sprintf("function %s(%s)", quoteIdentifier(name), strings.Join(args, ","))
}

// pinnedCast describes the built-in cast a DROP CAST names, "" when it names
// another or none.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_CAST)
func (c *Catalog) pinnedCast(obj nodes.Node) string {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) != 2 {
		return ""
	}
	var types [2]uint32
	for i, item := range list.Items {
		tn, ok := item.(*nodes.TypeName)
		if !ok {
			return ""
		}
		oid, _, err := c.resolveTypeName(tn)
		if err != nil {
			return ""
		}
		types[i] = oid
	}
	cast := c.castIndex[castKey{source: types[0], target: types[1]}]
	if cast == nil {
		return ""
	}
	for i := range BuiltinCasts {
		if cast == &BuiltinCasts[i] {
			return fmt.Sprintf("cast from %s to %s", c.formatType(types[0], -1), c.formatType(types[1], -1))
		}
	}
	return ""
}

// pinnedCatalogName describes the conversion or text search object of
// pg_catalog a DROP names, "" when it may name another. The catalog keeps
// none of these, so an unqualified name is judged only when pg_catalog
// comes first on the search path.
//
// pg: src/include/catalog/pg_conversion.dat, pg_ts_parser.dat,
// pg_ts_template.dat, pg_ts_dict.dat, pg_ts_config.dat
func (c *Catalog) pinnedCatalogName(objType nodes.ObjectType, obj nodes.Node) string {
	schemaName, name := extractDropObjectName(obj)
	var kind string
	var builtin bool
	switch objType {
	case nodes.OBJECT_CONVERSION:
		kind, builtin = "conversion", builtinConversions()[name]
	case nodes.OBJECT_TSPARSER:
		kind, builtin = "text search parser", name == "default"
	case nodes.OBJECT_TSTEMPLATE:
		kind = "text search template"
		builtin = name == "simple" || name == "synonym" || name == "ispell" || name == "thesaurus"
	case nodes.OBJECT_TSDICTIONARY:
		kind, builtin = "text search dictionary", name == "simple"
	case nodes.OBJECT_TSCONFIGURATION:
		kind, builtin = "text search configuration", name == "simple"
	}
	if !builtin {
		return ""
	}
	if schemaName != "pg_catalog" {
		if path := c.routineSearchPathWithCatalog(); schemaName != "" || len(path) == 0 || path[0] != PGCatalogNamespace {
			return ""
		}
	}
	return kind + " " + quoteIdentifier(name)
}

// builtinConversions are the conversions of pg_catalog in every release from
// 12 to 18: 12 has four more, ascii_to_mic, mic_to_ascii, ascii_to_utf8 and
// utf8_to_ascii, which 13 dropped.
//
// pg: src/include/catalog/pg_conversion.dat
var builtinConversions = sync.OnceValue(func() map[string]bool {
	names := strings.Fields(builtinConversionNames)
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
})

// builtinConversionNames lists builtinConversions, as pg_conversion.dat of
// REL_18_7 orders them.
const builtinConversionNames = `
koi8_r_to_mic mic_to_koi8_r iso_8859_5_to_mic mic_to_iso_8859_5
windows_1251_to_mic mic_to_windows_1251 windows_866_to_mic
mic_to_windows_866 koi8_r_to_windows_1251 windows_1251_to_koi8_r
koi8_r_to_windows_866 windows_866_to_koi8_r windows_866_to_windows_1251
windows_1251_to_windows_866 iso_8859_5_to_koi8_r koi8_r_to_iso_8859_5
iso_8859_5_to_windows_1251 windows_1251_to_iso_8859_5
iso_8859_5_to_windows_866 windows_866_to_iso_8859_5 euc_cn_to_mic
mic_to_euc_cn euc_jp_to_sjis sjis_to_euc_jp euc_jp_to_mic sjis_to_mic
mic_to_euc_jp mic_to_sjis euc_kr_to_mic mic_to_euc_kr euc_tw_to_big5
big5_to_euc_tw euc_tw_to_mic big5_to_mic mic_to_euc_tw mic_to_big5
iso_8859_2_to_mic mic_to_iso_8859_2 windows_1250_to_mic
mic_to_windows_1250 iso_8859_2_to_windows_1250
windows_1250_to_iso_8859_2 iso_8859_1_to_mic mic_to_iso_8859_1
iso_8859_3_to_mic mic_to_iso_8859_3 iso_8859_4_to_mic mic_to_iso_8859_4
big5_to_utf8 utf8_to_big5 utf8_to_koi8_r koi8_r_to_utf8 utf8_to_koi8_u
koi8_u_to_utf8 utf8_to_windows_866 windows_866_to_utf8
utf8_to_windows_874 windows_874_to_utf8 utf8_to_windows_1250
windows_1250_to_utf8 utf8_to_windows_1251 windows_1251_to_utf8
utf8_to_windows_1252 windows_1252_to_utf8 utf8_to_windows_1253
windows_1253_to_utf8 utf8_to_windows_1254 windows_1254_to_utf8
utf8_to_windows_1255 windows_1255_to_utf8 utf8_to_windows_1256
windows_1256_to_utf8 utf8_to_windows_1257 windows_1257_to_utf8
utf8_to_windows_1258 windows_1258_to_utf8 euc_cn_to_utf8 utf8_to_euc_cn
euc_jp_to_utf8 utf8_to_euc_jp euc_kr_to_utf8 utf8_to_euc_kr
euc_tw_to_utf8 utf8_to_euc_tw gb18030_to_utf8 utf8_to_gb18030
gbk_to_utf8 utf8_to_gbk utf8_to_iso_8859_2 iso_8859_2_to_utf8
utf8_to_iso_8859_3 iso_8859_3_to_utf8 utf8_to_iso_8859_4
iso_8859_4_to_utf8 utf8_to_iso_8859_9 iso_8859_9_to_utf8
utf8_to_iso_8859_10 iso_8859_10_to_utf8 utf8_to_iso_8859_13
iso_8859_13_to_utf8 utf8_to_iso_8859_14 iso_8859_14_to_utf8
utf8_to_iso_8859_15 iso_8859_15_to_utf8 utf8_to_iso_8859_16
iso_8859_16_to_utf8 utf8_to_iso_8859_5 iso_8859_5_to_utf8
utf8_to_iso_8859_6 iso_8859_6_to_utf8 utf8_to_iso_8859_7
iso_8859_7_to_utf8 utf8_to_iso_8859_8 iso_8859_8_to_utf8
iso_8859_1_to_utf8 utf8_to_iso_8859_1 johab_to_utf8 utf8_to_johab
sjis_to_utf8 utf8_to_sjis uhc_to_utf8 utf8_to_uhc euc_jis_2004_to_utf8
utf8_to_euc_jis_2004 shift_jis_2004_to_utf8 utf8_to_shift_jis_2004
euc_jis_2004_to_shift_jis_2004 shift_jis_2004_to_euc_jis_2004
`
