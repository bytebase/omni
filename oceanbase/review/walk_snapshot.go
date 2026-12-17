package review

import (
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/review/walk"
)

// The walk's spaces (docs/specs/2026-10-22-walk-through-mysql.md §2). A
// database is a key of the root; a relation, temporary table, foreign key,
// trigger, routine, or event a key of its database's path; a column, an
// index, or a table's foreign key a key of its table's path. A foreign key
// has two keys: its name is unique in the database (1826), and DROP
// FOREIGN KEY finds it only on its own table (1091).
const (
	spaceDatabase        = "database"
	spaceRelation        = "relation"
	spaceTemporary       = "temporary"
	spaceColumn          = "column"
	spaceIndex           = "index"
	spaceForeignKey      = "foreign key"
	spaceTableForeignKey = "table foreign key"
	spaceTrigger         = "trigger"
	spaceProcedure       = "procedure"
	spaceFunction        = "function"
	spaceEvent           = "event"
)

// Relation kinds: tables and views share one space.
const (
	relTable = "table"
	relView  = "view"
)

// primaryIndex is the key of the primary key in a table's index space.
const primaryIndex = "primary"

// pkIncrement is the hidden column of an OceanBase table without a primary
// key, which information_schema does not list: AFTER it and ALTER COLUMN
// on it succeed, and ADD COLUMN of its name fails (1060, verified on
// 4.3.5).
const pkIncrement = "__pk_increment"

// mvContainer begins the name of the table that stores an OceanBase
// materialized view, one for each, which the sync lists as a table.
const mvContainer = "__mv_container_"

// nonASCII marks the key of a name with a byte outside ASCII. OceanBase
// compares such names by rules the walk does not follow (namesOutsideASCII),
// and may take one for an ASCII name: the Kelvin sign is k as a column,
// and é is e as a routine. Such a name is never known to be absent, and a
// space the sync lists one in has no name known to be absent.
const nonASCII = "\x01"

// nameKey returns the key of a name in a space, false when the walk cannot
// read it. Database, relation, and temporary table names fold to lower
// case when foldTables (lower_case_table_names 1 or 2); every other name
// always folds. Only ASCII letters fold.
func nameKey(space, name string, foldTables bool) (string, bool) {
	if name == "" {
		return "", false
	}
	for i := 0; i < len(name); i++ {
		switch c := name[i]; {
		case c == 0:
			return "", false
		case c >= 0x80:
			return nonASCII + name, true
		}
	}
	switch space {
	case spaceDatabase, spaceRelation, spaceTemporary:
		if !foldTables {
			return name, true
		}
	}
	return strings.ToLower(name), true
}

// oceanBaseSnapshot is a target's synced schema as WalkThrough trusts it: one
// database, the target. It answers Present for what Bytebase's sync lists
// and Absent where that sync is complete (spec §3): the target's relations,
// the columns and indexes of its tables, and its foreign keys, triggers and
// routines. Anything of another database is Unknown, and the session starts
// with no temporary table. It lists external tables and materialized views, of
// no kind and with what they hold Unknown, and trusts no listed event
// (docs/specs/2026-10-27-walk-through-oceanbase.md §3).
type oceanBaseSnapshot struct {
	db          string
	relations   map[string]string
	columns     map[string]map[string]bool
	indexes     map[string]map[string]bool
	foreignKeys map[string]bool
	// tableForeignKeys holds each table's foreign keys.
	tableForeignKeys map[string]map[string]bool
	triggers         map[string]string // key → the spelling the sync lists
	procedures       map[string]bool
	functions        map[string]bool
	events           map[string]bool
	// triggered lists the relation keys of the tables with a trigger.
	triggered map[string]bool
	// materialized lists the relation keys of the snapshot's materialized
	// views, which share the empty kind with its external tables.
	materialized map[string]bool
	// external lists the relation keys of the snapshot's external tables,
	// which DROP TABLE drops where a materialized view stays.
	external map[string]bool
	// partial lists the spaces with no name known to be absent, as the
	// space and its table's key ("" for a space of the database): where the
	// sync lists a name outside ASCII, and the relations when it could not
	// read the materialized views.
	partial map[[2]string]bool
}

func newOceanBaseSnapshot(db *metadata.DatabaseSchemaMetadata, foldTables bool) *oceanBaseSnapshot {
	s := &oceanBaseSnapshot{
		relations:        make(map[string]string),
		columns:          make(map[string]map[string]bool),
		indexes:          make(map[string]map[string]bool),
		foreignKeys:      make(map[string]bool),
		triggers:         make(map[string]string),
		tableForeignKeys: make(map[string]map[string]bool),
		procedures:       make(map[string]bool),
		functions:        make(map[string]bool),
		events:           make(map[string]bool),
		triggered:        make(map[string]bool),
		materialized:     make(map[string]bool),
		external:         make(map[string]bool),
		partial:          make(map[[2]string]bool),
	}
	s.db, _ = nameKey(spaceDatabase, db.GetName(), foldTables)
	// mark notes a key outside ASCII in a space of the database (table
	// "") or of a table.
	mark := func(space, table, k string) {
		if strings.HasPrefix(k, nonASCII) {
			s.partial[[2]string{space, table}] = true
		}
	}
	set := func(m map[string]bool, space, table, name string) {
		if k, ok := nameKey(space, name, foldTables); ok {
			m[k] = true
			mark(space, table, k)
		}
	}
	containers, mviews := 0, 0
	for _, schema := range db.GetSchemas() {
		for _, t := range schema.GetTables() {
			tk, ok := nameKey(spaceRelation, t.GetName(), foldTables)
			if !ok {
				continue
			}
			s.relations[tk] = relTable
			mark(spaceRelation, "", tk)
			if strings.HasPrefix(strings.ToLower(t.GetName()), mvContainer) {
				containers++
			}
			cols := make(map[string]bool)
			for _, c := range t.GetColumns() {
				set(cols, spaceColumn, tk, c.GetName())
			}
			s.columns[tk] = cols
			idx := make(map[string]bool)
			for _, i := range t.GetIndexes() {
				if i.GetPrimary() {
					idx[primaryIndex] = true
				} else {
					set(idx, spaceIndex, tk, i.GetName())
				}
			}
			s.indexes[tk] = idx
			fks := make(map[string]bool)
			for _, fk := range t.GetForeignKeys() {
				set(s.foreignKeys, spaceForeignKey, "", fk.GetName())
				set(fks, spaceTableForeignKey, tk, fk.GetName())
			}
			s.tableForeignKeys[tk] = fks
			for _, tr := range t.GetTriggers() {
				if k, ok := nameKey(spaceTrigger, tr.GetName(), foldTables); ok {
					// A key two triggers share has no one spelling.
					if spelling, seen := s.triggers[k]; seen && spelling != tr.GetName() {
						s.triggers[k] = ""
					} else {
						s.triggers[k] = tr.GetName()
					}
					s.triggered[tk] = true
					mark(spaceTrigger, "", k)
				}
			}
		}
		for _, v := range schema.GetViews() {
			if k, ok := nameKey(spaceRelation, v.GetName(), foldTables); ok {
				s.relations[k] = relView
				mark(spaceRelation, "", k)
			}
		}
		// External tables and materialized views share the tables' namespace
		// (1050 for CREATE TABLE of their name, verified on 4.3.5). The walk
		// follows neither kind: each is a relation of no kind, which no kind a
		// check asks for refutes, and holds what the walk does not know.
		for _, t := range schema.GetExternalTables() {
			if k, ok := nameKey(spaceRelation, t.GetName(), foldTables); ok {
				s.relations[k] = ""
				s.external[k] = true
				mark(spaceRelation, "", k)
			}
		}
		for _, mv := range schema.GetMaterializedViews() {
			if k, ok := nameKey(spaceRelation, mv.GetName(), foldTables); ok {
				s.relations[k] = ""
				s.materialized[k] = true
				mark(spaceRelation, "", k)
				mviews++
			}
		}
		for _, f := range schema.GetFunctions() {
			set(s.functions, spaceFunction, "", f.GetName())
		}
		for _, p := range schema.GetProcedures() {
			set(s.procedures, spaceProcedure, "", p.GetName())
		}
		for _, e := range schema.GetEvents() {
			set(s.events, spaceEvent, "", e.GetName())
		}
	}
	if containers > mviews {
		// A storage table no listed materialized view accounts for: the
		// sync could not read oceanbase.DBA_MVIEWS (1142 without SELECT on
		// it), and a materialized view of any name may be missing.
		s.partial[[2]string{spaceRelation, ""}] = true
	}
	return s
}

// Lookup implements walk.Snapshot.
func (s *oceanBaseSnapshot) Lookup(k walk.Key) (walk.Fact, string) {
	switch k.Space {
	case spaceDatabase:
		if k.Name == s.db {
			return walk.Present, ""
		}
		return walk.Unknown, ""
	case spaceTemporary:
		// The change runs on a connection of its own.
		return walk.Absent, ""
	}
	path := walk.Names(k.Parent)
	if len(path) == 0 || path[0] != s.db {
		return walk.Unknown, ""
	}
	// absent is the answer for a name the sync does not list: Absent,
	// unless the name, or one the sync lists in its space, is one whose
	// comparison the walk does not follow.
	table := ""
	if len(path) == 2 {
		table = path[1]
	}
	absent := func() (walk.Fact, string) {
		if strings.HasPrefix(k.Name, nonASCII) || s.partial[[2]string{k.Space, table}] {
			return walk.Unknown, ""
		}
		return walk.Absent, ""
	}
	in := func(m map[string]bool) (walk.Fact, string) {
		if m[k.Name] {
			return walk.Present, ""
		}
		return absent()
	}
	switch k.Space {
	case spaceRelation:
		if kind, ok := s.relations[k.Name]; ok {
			return walk.Present, kind
		}
		return absent()
	case spaceColumn, spaceIndex, spaceTableForeignKey:
		if len(path) != 2 {
			return walk.Unknown, ""
		}
		// A secondary index may be named PRIMARY, which the sync takes for the
		// primary key, and a table without one has the hidden column
		// __pk_increment, which the sync does not list (verified on 4.3.5).
		if k.Space == spaceIndex && k.Name == primaryIndex && s.indexes[path[1]][primaryIndex] || k.Space == spaceColumn && k.Name == pkIncrement {
			return walk.Unknown, ""
		}
		m, ok := map[string]map[string]map[string]bool{
			spaceColumn:          s.columns,
			spaceIndex:           s.indexes,
			spaceTableForeignKey: s.tableForeignKeys,
		}[k.Space][path[1]]
		if !ok {
			return walk.Unknown, ""
		}
		return in(m)
	case spaceForeignKey:
		return in(s.foreignKeys)
	case spaceTrigger:
		if spelling, ok := s.triggers[k.Name]; ok {
			return walk.Present, spelling
		}
		return absent()
	case spaceProcedure:
		return in(s.procedures)
	case spaceFunction:
		return in(s.functions)
	case spaceEvent:
		if s.events[k.Name] {
			// OceanBase keeps a dropped database's events listed under its
			// name, and a database created again under it lists them, though
			// their names are free there (verified in bytebase/bytebase#21687
			// on 4.3.5).
			return walk.Unknown, ""
		}
		return in(s.events)
	}
	return walk.Unknown, ""
}
