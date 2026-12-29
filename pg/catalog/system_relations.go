package catalog

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"

	nodes "github.com/bytebase/omni/pg/ast"
)

// systemRelationsTSV lists the system catalogs and the views of pg_catalog
// and information_schema: the first release with the line's columns, then
// the schema, relation, relkind, and each column with its type, a domain's
// base type standing for it. This query on postgres:17.12-alpine wrote it,
// and on postgres:18.7-alpine the lines that differ there:
//
//	SELECT n.nspname, c.relname, c.relkind, string_agg(a.attname || ' ' || coalesce(b.typname, t.typname), ',' ORDER BY a.attnum)
//	FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
//	JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0
//	JOIN pg_type t ON t.oid = a.atttypid LEFT JOIN pg_type b ON b.oid = nullif(t.typbasetype, 0)
//	WHERE n.nspname IN ('pg_catalog', 'information_schema') AND c.relkind IN ('r', 'v')
//	GROUP BY 1, 2, 3
//
//go:embed system_relations.tsv
var systemRelationsTSV string

// systemNotNullTSV lists the not-null columns of each system catalog of
// pg_catalog, as CREATE TABLE ... LIKE and INHERITS copy them: on 17 the
// columns that are attnotnull, which these queries on postgres:17.12-alpine
// and postgres:18.7-alpine wrote, and on 18 those of the catalog's not-null
// constraints, which only its primary key's columns have and which are
// named <catalog>_<column>_not_null:
//
//	SELECT c.relname, string_agg(a.attname, ',' ORDER BY a.attnum)
//	FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
//	JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND a.attnotnull
//	WHERE n.nspname = 'pg_catalog' AND c.relkind = 'r' GROUP BY 1 ORDER BY 1
//
//	SELECT c.relname, string_agg(a.attname, ',' ORDER BY a.attnum)
//	FROM pg_constraint k JOIN pg_class c ON c.oid = k.conrelid
//	JOIN pg_namespace n ON n.oid = c.relnamespace
//	JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = k.conkey[1]
//	WHERE n.nspname = 'pg_catalog' AND k.contype = 'n' GROUP BY 1 ORDER BY 1
//
//go:embed system_not_null.tsv
var systemNotNullTSV string

// systemRelations holds the relations PostgreSQL itself defines, which a
// query may read and no statement changes, so they are in no schema of a
// Catalog.
type systemRelations struct {
	byName map[[2]string]*Relation // by schema and name
	byOID  map[uint32]*Relation
}

// firstSystemRelationOID starts the OIDs given to system relations, which
// unlike their types have no fixed ones. They are below FirstNormalObjectId,
// so nothing records a dependency on one.
const firstSystemRelationOID = 13000

var (
	// systemRelations14 is 17's, less the catalogs PostgreSQL 15 added.
	systemRelations14 = sync.OnceValue(func() *systemRelations {
		return readSystemRelations(false, "pg_parameter_acl", "pg_publication_namespace")
	})
	systemRelations17 = sync.OnceValue(func() *systemRelations { return readSystemRelations(false) })
	systemRelations18 = sync.OnceValue(func() *systemRelations { return readSystemRelations(true) })
)

func (c *Catalog) systemRelations() *systemRelations {
	return c.release.systemRelations()
}

// readSystemRelations reads system_relations.tsv as 17 holds it, or as 18
// does, less the catalogs of pg_catalog named in absent.
func readSystemRelations(pg18 bool, absent ...string) *systemRelations {
	types := map[string]*BuiltinType{}
	typesByOID := map[uint32]*BuiltinType{}
	for i := range BuiltinTypes {
		types[BuiltinTypes[i].TypeName] = &BuiltinTypes[i]
		typesByOID[BuiltinTypes[i].OID] = &BuiltinTypes[i]
	}
	schemas := map[string]*Schema{}
	out := &systemRelations{byName: map[[2]string]*Relation{}, byOID: map[uint32]*Relation{}}
	release := "17"
	if pg18 {
		release = "18"
	}
	notNull := map[[2]string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(systemNotNullTSV), "\n") {
		f := strings.Split(line, "\t")
		if f[0] == release {
			for _, col := range strings.Split(f[2], ",") {
				notNull[[2]string{f[1], col}] = true
			}
		}
	}
	for i, line := range strings.Split(strings.TrimSpace(systemRelationsTSV), "\n") {
		f := strings.Split(line, "\t")
		if f[0] == "18" && !pg18 || f[1] == "pg_catalog" && slices.Contains(absent, f[2]) {
			continue
		}
		if schemas[f[1]] == nil {
			schemas[f[1]] = &Schema{Name: f[1]}
		}
		rel := &Relation{OID: firstSystemRelationOID + uint32(i), Name: f[2], Schema: schemas[f[1]], RelKind: f[3][0], Persistence: 'p',
			colByName: map[string]int{}}
		for j, col := range strings.Split(f[4], ",") {
			name, typeName, _ := strings.Cut(col, " ")
			typ := types[typeName]
			if typ == nil {
				typ = types["record"] // _pg_statistic, an array of rows
			}
			// A catalog's collatable column is under "C", as genbki.pl
			// writes it, and so is every collatable column of
			// information_schema, whose domains are under "C".
			// pg: src/backend/catalog/genbki.pl — morph_row_for_pgattr (attcollation)
			// pg: src/backend/catalog/information_schema.sql — CREATE DOMAIN character_data ... COLLATE "C"
			coll, collName := typ.Collation, ""
			if elem := typesByOID[typ.Elem]; coll == 0 && typ.Category == 'A' && elem != nil {
				coll = elem.Collation // an array is collatable as its element is
			}
			if coll != 0 && coll != C_COLLATION_OID && (f[3] == "r" || f[1] == "information_schema") {
				coll, collName = C_COLLATION_OID, "C"
			}
			rel.colByName[name] = len(rel.Columns)
			rel.Columns = append(rel.Columns, &Column{AttNum: int16(j + 1), Name: name, TypeOID: typ.OID, TypeMod: -1, Collation: coll, CollationName: collName,
				NotNull: f[1] == "pg_catalog" && f[3] == "r" && notNull[[2]string{f[2], name}]})
		}
		out.byName[[2]string{f[1], f[2]}] = rel
		out.byOID[rel.OID] = rel
	}
	return out
}

// relationSchema returns the schema that holds the relation, sequence or index
// a query names: the given one, or the first of the search path that has the
// name. It returns "" when none has it.
func (c *Catalog) relationSchema(schema, name string) string {
	if schema != "" {
		return schema
	}
	system := c.systemRelations().byName
	for _, path := range c.searchPathNames(true) {
		if system[[2]string{path, name}] != nil {
			return path
		}
		if s := c.schemaByName[path]; s != nil {
			if _, held := relationNamespaceKind(s, name); held {
				return path
			}
		}
	}
	return ""
}

// relationOrSystem returns the relation of oid, a user's or one PostgreSQL
// itself defines, which a table may inherit from.
func (c *Catalog) relationOrSystem(oid uint32) *Relation {
	if rel := c.relationByOID[oid]; rel != nil {
		return rel
	}
	return c.systemRelations().byOID[oid]
}

// isSystemRelation reports whether rel is one PostgreSQL itself defines.
func (c *Catalog) isSystemRelation(rel *Relation) bool {
	return rel != nil && c.systemRelations().byOID[rel.OID] == rel
}

// isSystemRelationName reports whether schema and name, as a statement
// writes them, name a relation PostgreSQL itself defines.
func (c *Catalog) isSystemRelationName(schema, name string) bool {
	return c.systemRelations().byName[[2]string{c.relationSchema(schema, name), name}] != nil
}

// IsSystemRelation reports whether schema, pg_catalog or information_schema,
// holds a system catalog or a view named name in PostgreSQL 18.
func IsSystemRelation(schema, name string) bool {
	return systemRelations18().byName[[2]string{schema, name}] != nil
}

// protectedSystemCatalog reports whether schema and name, as a statement
// writes them, name a system catalog the session may not change: a table of
// pg_catalog, which the search path holds ahead of its own schemas unless it
// places pg_catalog, while allow_system_table_mods is off. A statement that
// changes one, or hangs an object on one, is refused then.
//
// pg: src/backend/catalog/catalog.c — IsSystemClass
func (c *Catalog) protectedSystemCatalog(schema, name string) bool {
	if c.allowSystemTableMods() {
		return false
	}
	schema = c.relationSchema(schema, name)
	rel := c.systemRelations().byName[[2]string{schema, name}]
	return schema == "pg_catalog" && rel != nil && rel.RelKind == 'r'
}

// checkRelationCreatable refuses a new table, view, materialized view,
// sequence, foreign table or composite type named name in schema when
// schema is pg_catalog or pg_toast and allow_system_table_mods is off: a
// relation may be moved into pg_catalog, but not created there. heap_create
// exempts an index, whose table may be a user's moved there, though not a
// partitioned one, which this check is not made for. A name a system
// relation holds is not checked: PostgreSQL finds it taken (42P07) or
// replaces the view before it would create one, and the catalog keeps no
// such relation to find. A relation a snapshot installs exists already.
//
// pg: src/backend/catalog/heap.c:318 (REL_18_7) — heap_create
// pg: src/backend/catalog/heap.c:326 (REL_12_22) — heap_create
func (c *Catalog) checkRelationCreatable(schema *Schema, name string) error {
	if c.installingSnapshot || c.allowSystemTableMods() || schema == nil {
		return nil
	}
	if schema.Name != "pg_catalog" && schema.Name != "pg_toast" || c.isSystemRelationName(schema.Name, name) {
		return nil
	}
	return &Error{Code: CodeInsufficientPrivilege, Message: fmt.Sprintf("permission denied to create \"%s.%s\"", schema.Name, name)}
}

// allowSystemTableMods reports the session's allow_system_table_mods, which
// a superuser may turn on from PostgreSQL 13.
func (c *Catalog) allowSystemTableMods() bool {
	switch strings.Trim(strings.ToLower(c.sessionSettings["allow_system_table_mods"]), "'\" ") {
	case "on", "true", "1", "yes", "t", "y":
		return true
	}
	return false
}

// errSystemCatalog refuses a statement that changes system catalog name.
func errSystemCatalog(name string) error {
	return &Error{Code: CodeInsufficientPrivilege, Message: fmt.Sprintf("permission denied: %q is a system catalog", name)}
}

// readRelation finds a relation a query names: a table or the like, a
// sequence, or one PostgreSQL itself defines.
func (c *Catalog) readRelation(schema, name string) (*Relation, error) {
	schema = c.relationSchema(schema, name)
	if rel := c.systemRelations().byName[[2]string{schema, name}]; rel != nil {
		return rel, nil
	}
	_, rel, err := c.findRelation(schema, name)
	if err != nil {
		if seq, seqErr := c.findSequence(schema, name); seqErr == nil {
			return seq.relation(), nil
		}
	}
	return rel, err
}

// readRangeVar finds the relation a FROM item or a statement's target names.
func (c *Catalog) readRangeVar(rv *nodes.RangeVar) (*Relation, error) {
	if rv.Catalogname != "" {
		if err := c.checkDatabaseQualifier(rv.Catalogname); err != nil {
			return nil, err
		}
	}
	return c.readRelation(rv.Schemaname, rv.Relname)
}

// rteRelation returns the relation a range table entry reads, or nil.
func (c *Catalog) rteRelation(rte *RangeTableEntry) *Relation {
	if rel := c.relationByOID[rte.RelOID]; rel != nil {
		return rel
	}
	if seq := c.sequenceByOID[rte.RelOID]; seq != nil {
		return seq.relation()
	}
	return c.systemRelations().byOID[rte.RelOID]
}

// rteColumn returns column attNum of the relation a range table entry reads
// as it is now, or nil.
func (c *Catalog) rteColumn(rte *RangeTableEntry, attNum int16) *Column {
	rel := c.rteRelation(rte)
	if rel == nil {
		return nil
	}
	for _, dropped := range rel.droppedAttNums[min(rte.drops, len(rel.droppedAttNums)):] {
		if attNum == dropped {
			return nil
		}
		if attNum > dropped {
			attNum--
		}
	}
	if attNum < 1 || int(attNum) > len(rel.Columns) {
		return nil
	}
	return rel.Columns[attNum-1]
}
