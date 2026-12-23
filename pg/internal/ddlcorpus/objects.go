package ddlcorpus

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// An Object is one object of the fixture, as the generator resolves markers
// against it: a kind (schema, relation, column, constraint, trigger, rule,
// policy, type, function, statistics, collation, conversion, the text search
// objects, and the unqualified extension, fdw, server, publication,
// language, access_method and event_trigger), its path (rel.t_plain,
// rel.t_plain.a, fn.f_plain, srv_plain), and what the generator needs to
// know of it (a relation's relkind and form, a column's type, a function's
// signature).
type Object struct {
	Kind   string
	Path   string
	Detail string
}

// Objects is the fixture's objects on one release, read from the server
// when it records and committed beside the answers, so that the cases can
// be generated again with no server.
type Objects struct {
	List   []Object
	byPath map[string][]Object
}

func newObjects(list []Object) *Objects {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Path != list[j].Path {
			return list[i].Path < list[j].Path
		}
		if list[i].Kind != list[j].Kind {
			return list[i].Kind < list[j].Kind
		}
		// overloaded functions share a path and a kind
		return list[i].Detail < list[j].Detail
	})
	o := &Objects{List: list, byPath: map[string][]Object{}}
	for _, x := range list {
		o.byPath[x.Path] = append(o.byPath[x.Path], x)
	}
	return o
}

// childKinds are the kinds a three-part path names.
var childKinds = setOf("column", "constraint", "trigger", "rule", "policy")

// Top finds the top-level object at path: a relation, a type that is not a
// relation's row type, a function, or a schema.
func (o *Objects) Top(path string) (Object, error) {
	var found []Object
	for _, x := range o.byPath[path] {
		if childKinds[x.Kind] || (x.Kind == "type" && strings.HasSuffix(x.Detail, " rowtype")) {
			continue
		}
		found = append(found, x)
	}
	if len(found) > 1 {
		// A range type's constructors share its name: the marker names
		// the one object that is not a function.
		var other []Object
		for _, x := range found {
			if x.Kind != "function" {
				other = append(other, x)
			}
		}
		if len(other) == 1 {
			found = other
		}
	}
	switch len(found) {
	case 0:
		return Object{}, fmt.Errorf("the fixture has no object %s", path)
	case 1:
		return found[0], nil
	default:
		return Object{}, fmt.Errorf("%s names %d objects (%s and %s)", path, len(found), found[0].Kind, found[1].Kind)
	}
}

// Child finds the child object at path.
func (o *Objects) Child(path string) (Object, error) {
	var found []Object
	for _, x := range o.byPath[path] {
		if childKinds[x.Kind] {
			found = append(found, x)
		}
	}
	switch len(found) {
	case 0:
		return Object{}, fmt.Errorf("the fixture has no column, constraint, trigger, rule or policy %s", path)
	case 1:
		return found[0], nil
	default:
		return Object{}, fmt.Errorf("%s names two kinds of child: %s and %s", path, found[0].Kind, found[1].Kind)
	}
}

// Has reports whether path names an object of kind.
func (o *Objects) Has(kind, path string) bool {
	for _, x := range o.byPath[path] {
		if x.Kind == kind {
			return true
		}
	}
	return false
}

const objectsQuery = `
SELECT 'schema', n.nspname, '' FROM pg_catalog.pg_namespace n
 WHERE n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
UNION ALL
SELECT 'relation', n.nspname || '.' || c.relname,
       c.relkind::text
       || CASE WHEN c.relispartition THEN ' partition' ELSE '' END
       || CASE WHEN NOT c.relispartition AND EXISTS (SELECT 1 FROM pg_catalog.pg_inherits i WHERE i.inhrelid = c.oid) THEN ' child' ELSE '' END
       || CASE WHEN EXISTS (SELECT 1 FROM pg_catalog.pg_inherits i WHERE i.inhparent = c.oid) THEN ' parent' ELSE '' END
       || CASE WHEN c.reloftype <> 0 THEN ' typed' ELSE '' END
  FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
 WHERE c.oid >= 16384 AND n.nspname <> 'pg_toast' AND c.relkind <> 't'
UNION ALL
SELECT 'column', n.nspname || '.' || c.relname || '.' || a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod)
  FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
 WHERE c.oid >= 16384 AND n.nspname <> 'pg_toast' AND a.attnum > 0 AND NOT a.attisdropped
UNION ALL
SELECT 'constraint', n.nspname || '.' || coalesce(c.relname, t.typname) || '.' || k.conname, k.contype::text
  FROM pg_catalog.pg_constraint k
  LEFT JOIN pg_catalog.pg_class c ON c.oid = k.conrelid
  LEFT JOIN pg_catalog.pg_type t ON t.oid = k.contypid
  JOIN pg_catalog.pg_namespace n ON n.oid = k.connamespace
 WHERE k.oid >= 16384
UNION ALL
SELECT 'trigger', n.nspname || '.' || c.relname || '.' || g.tgname, ''
  FROM pg_catalog.pg_trigger g JOIN pg_catalog.pg_class c ON c.oid = g.tgrelid JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
 WHERE g.oid >= 16384 AND NOT g.tgisinternal
UNION ALL
SELECT 'rule', n.nspname || '.' || c.relname || '.' || r.rulename, ''
  FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
 WHERE r.oid >= 16384 AND r.rulename <> '_RETURN'
UNION ALL
SELECT 'policy', n.nspname || '.' || c.relname || '.' || p.polname, ''
  FROM pg_catalog.pg_policy p JOIN pg_catalog.pg_class c ON c.oid = p.polrelid JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
UNION ALL
SELECT 'type', n.nspname || '.' || t.typname,
       t.typtype::text || CASE WHEN t.typrelid <> 0 THEN ' rowtype' ELSE '' END
  FROM pg_catalog.pg_type t JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace
 WHERE t.oid >= 16384 AND n.nspname <> 'pg_toast'
   AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_type e WHERE e.typarray = t.oid)
UNION ALL
SELECT 'function', n.nspname || '.' || p.proname, p.prokind::text || ' ' || p.oid::regprocedure::text
  FROM pg_catalog.pg_proc p JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
 WHERE p.oid >= 16384
UNION ALL
SELECT 'statistics', n.nspname || '.' || x.stxname, ''
  FROM pg_catalog.pg_statistic_ext x JOIN pg_catalog.pg_namespace n ON n.oid = x.stxnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'collation', n.nspname || '.' || x.collname, x.collprovider::text
  FROM pg_catalog.pg_collation x JOIN pg_catalog.pg_namespace n ON n.oid = x.collnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'conversion', n.nspname || '.' || x.conname, ''
  FROM pg_catalog.pg_conversion x JOIN pg_catalog.pg_namespace n ON n.oid = x.connamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'ts_parser', n.nspname || '.' || x.prsname, ''
  FROM pg_catalog.pg_ts_parser x JOIN pg_catalog.pg_namespace n ON n.oid = x.prsnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'ts_dictionary', n.nspname || '.' || x.dictname, ''
  FROM pg_catalog.pg_ts_dict x JOIN pg_catalog.pg_namespace n ON n.oid = x.dictnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'ts_template', n.nspname || '.' || x.tmplname, ''
  FROM pg_catalog.pg_ts_template x JOIN pg_catalog.pg_namespace n ON n.oid = x.tmplnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'ts_config', n.nspname || '.' || x.cfgname, ''
  FROM pg_catalog.pg_ts_config x JOIN pg_catalog.pg_namespace n ON n.oid = x.cfgnamespace WHERE x.oid >= 16384
UNION ALL
SELECT 'extension', x.extname, '' FROM pg_catalog.pg_extension x WHERE x.oid >= 16384
UNION ALL
SELECT 'fdw', x.fdwname, '' FROM pg_catalog.pg_foreign_data_wrapper x WHERE x.oid >= 16384
UNION ALL
SELECT 'server', x.srvname, '' FROM pg_catalog.pg_foreign_server x WHERE x.oid >= 16384
UNION ALL
SELECT 'publication', x.pubname, '' FROM pg_catalog.pg_publication x WHERE x.oid >= 16384
UNION ALL
SELECT 'language', x.lanname, '' FROM pg_catalog.pg_language x WHERE x.oid >= 16384
UNION ALL
SELECT 'access_method', x.amname, x.amtype::text FROM pg_catalog.pg_am x WHERE x.oid >= 16384
UNION ALL
SELECT 'event_trigger', x.evtname, '' FROM pg_catalog.pg_event_trigger x WHERE x.oid >= 16384`

func readObjects(ctx context.Context, pc *pgconn.PgConn) (*Objects, error) {
	res, err := run(ctx, pc, objectsQuery)
	if err != nil {
		return nil, fmt.Errorf("read the fixture's objects: %w", err)
	}
	var list []Object
	for _, r := range res[0].Rows {
		list = append(list, Object{Kind: string(r[0]), Path: string(r[1]), Detail: string(r[2])})
	}
	return newObjects(list), nil
}

// Text is the objects as their file holds them.
func (o *Objects) Text() string {
	var b strings.Builder
	b.WriteString("# The fixture's objects on this release, which cases are generated against.\n# columns: kind, path, detail\n")
	for _, x := range o.List {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", x.Kind, x.Path, x.Detail)
	}
	return b.String()
}

// ReadObjects reads an objects file.
func ReadObjects(path string) (*Objects, error) {
	var list []Object
	err := ddlcorpus.ReadTSV(path, 3, func(_ int, cells []string) error {
		list = append(list, Object{Kind: cells[0], Path: cells[1], Detail: cells[2]})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return newObjects(list), nil
}
