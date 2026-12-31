// Package deparse renders Hive schema metadata back into HiveQL DDL.
package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// object is one object a definition writes: the statements that create it, the
// foreign keys that wait until every table exists, and the relations of the same
// database that creating it resolves.
type object struct {
	kind        string
	name        string
	stmts       []string
	foreignKeys []string
	reads       []string
}

// errNotStated is an object whose metadata does not hold what its statement
// needs: Hive stated something the sync could not read, or an earlier release
// synced it.
var errNotStated = errors.New("the metadata does not state how Hive defines it")

// DatabaseDefinition renders a synced Hive database as the statements that
// create it: tables, their foreign keys, views, each after the views it reads,
// and materialized views. An object whose metadata does not state its definition
// is an error that names it.
//
// Each statement names the database it was read from, so the script restores into
// a database of that name, which the caller creates.
//
// Tables resolve nothing, so they come first in name order. A materialized view
// comes last: Hive refuses a view or a materialized view that reads one (error
// 40000), so every table and view it can read is already there.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var tables, views, materializedViews []*object
	// Hive stores a database's name in lower case, whatever case the sync was
	// asked for it in, and its statements state it that way.
	database := strings.ToLower(metadata.GetName())
	for _, schema := range metadata.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			// Hive states a managed table as a CREATE TABLE with no clause that
			// makes one: with strict managed tables off, Hive 4 stores a CREATE
			// TABLE as an external table, and only the ALTER makes it managed.
			managed := "ALTER TABLE " + quoteIdentifier(database) + "." + quoteIdentifier(table.GetName()) + " SET TBLPROPERTIES('EXTERNAL'='FALSE')"
			o, err := tableObject(database, table, "TABLE", "", managed)
			if err != nil {
				return "", err
			}
			tables = append(tables, o)
		}
		for _, table := range schema.GetExternalTables() {
			if table.GetSkipDump() {
				continue
			}
			o, err := tableObject(database, table, cmp.Or(table.GetKind(), "EXTERNAL TABLE"), table.GetLocation())
			if err != nil {
				return "", err
			}
			tables = append(tables, o)
		}
		for _, view := range schema.GetViews() {
			if view.GetSkipDump() {
				continue
			}
			stmt, err := viewStatement(database, view)
			if err != nil {
				return "", fmt.Errorf("view %q: %w", view.GetName(), err)
			}
			o := &object{kind: "View", name: view.GetName(), stmts: []string{stmt}}
			for _, read := range view.GetDependencyColumns() {
				if strings.EqualFold(read.GetSchema(), database) {
					o.reads = append(o.reads, read.GetTable())
				}
			}
			views = append(views, o)
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetSkipDump() {
				continue
			}
			stmt, err := materializedViewStatement(database, view)
			if err != nil {
				return "", fmt.Errorf("materialized view %q: %w", view.GetName(), err)
			}
			materializedViews = append(materializedViews, &object{kind: "Materialized view", name: view.GetName(), stmts: []string{stmt}})
		}
	}

	var b strings.Builder
	tables = sortObjects(tables)
	for _, o := range tables {
		write(&b, o.kind+" structure", o.name, o.stmts)
	}
	for _, o := range tables {
		if len(o.foreignKeys) > 0 {
			write(&b, "Foreign key constraints", o.name, o.foreignKeys)
		}
	}
	for _, o := range slices.Concat(orderViews(views), sortObjects(materializedViews)) {
		write(&b, o.kind+" structure", o.name, o.stmts)
	}
	return b.String(), nil
}

// table is what a managed and an external table's metadata share.
type table interface {
	GetName() string
	GetComment() string
	GetColumns() []*metadatapb.ColumnMetadata
	GetClauses() []string
	GetPartitionBy() string
	GetPartitions() []*metadatapb.TablePartitionMetadata
	GetIndexes() []*metadatapb.IndexMetadata
	GetForeignKeys() []*metadatapb.ForeignKeyMetadata
	GetCheckConstraints() []*metadatapb.CheckConstraintMetadata
}

// tableObject returns what creates a table: the CREATE of its kind, altered by
// alters, its partitions, and then its constraints, of which its foreign keys wait
// for the tables they reference. location is empty for a managed table, which
// states its own among its clauses.
func tableObject(database string, t table, kind, location string, alters ...string) (*object, error) {
	// Every table states at least how its files are read.
	if len(t.GetClauses()) == 0 {
		return nil, fmt.Errorf("table %q: %w", t.GetName(), errNotStated)
	}
	clauses, format := createClauses(t)
	create, constraints, foreignKeys, err := tableStatements(database, t, kind, location, clauses)
	if err != nil {
		return nil, fmt.Errorf("table %q: %w", t.GetName(), err)
	}
	o := &object{kind: "Table", name: t.GetName(), stmts: append([]string{create}, alters...), foreignKeys: foreignKeys}
	for _, partition := range t.GetPartitions() {
		stmts, err := partitionStatements(database, t.GetName(), partition, format)
		if err != nil {
			return nil, fmt.Errorf("partition %q of table %q: %w", partition.GetName(), t.GetName(), err)
		}
		o.stmts = append(o.stmts, stmts...)
	}
	for _, set := range format {
		o.stmts = append(o.stmts, "ALTER TABLE "+quoteIdentifier(database)+"."+quoteIdentifier(t.GetName())+" "+set)
	}
	o.stmts = append(o.stmts, constraints...)
	return o, nil
}

// write writes statements under a heading that names the object they are of.
func write(b *strings.Builder, heading, name string, stmts []string) {
	fmt.Fprintf(b, "--\n-- %s for %s\n--\n", heading, quoteIdentifier(name))
	for _, stmt := range stmts {
		b.WriteString(stmt + separator)
	}
}

// orderViews orders views so that each follows every view it reads, names
// breaking ties. Hive resolves a view's query when it creates the view. A
// reference cycle cannot exist on the server, which refuses the creation that
// would close it; were one read anyway, the remaining views are written in name
// order so that none is lost.
func orderViews(views []*object) []*object {
	pending := sortObjects(views)
	waiting := make(map[string]bool, len(pending))
	for _, o := range pending {
		waiting[o.name] = true
	}
	ordered := make([]*object, 0, len(pending))
	for len(pending) > 0 {
		var blocked []*object
		for _, o := range pending {
			if slices.ContainsFunc(o.reads, func(name string) bool { return name != o.name && waiting[name] }) {
				blocked = append(blocked, o)
				continue
			}
			ordered = append(ordered, o)
			delete(waiting, o.name)
		}
		if len(blocked) == len(pending) {
			ordered = append(ordered, blocked[0])
			delete(waiting, blocked[0].name)
			blocked = blocked[1:]
		}
		pending = blocked
	}
	return ordered
}

func sortObjects(objects []*object) []*object {
	return slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int { return cmp.Compare(a.name, b.name) })
}
