package catalog

import (
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// builtinPinnedSQL is a condition true of an object initdb pinned, written
// for an object o of catalog cat: on 12 to 14 a 'p' row of pg_depend names
// it, and from 15 its OID is below FirstUnpinnedObjectId (12000).
//
// pg: src/backend/catalog/catalog.c — IsPinnedObject
// pg: src/backend/catalog/dependency.c:2410 (REL_14_25) — isObjectPinned
func builtinPinnedSQL(cat, o string) string {
	return fmt.Sprintf(`CASE WHEN current_setting('server_version_num')::int >= 150000 THEN %[2]s.oid < 12000
  ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = '%[1]s'::regclass AND pd.refobjid = %[2]s.oid) END`, cat, o)
}

// tsearchBuiltinsQuery reads a line of tsearch_builtins.tsv, less its
// releases, for each text search object a fresh database holds, all of
// which initdb made in pg_catalog, and for each token type of each parser
// (ts_token_type). Each line starts with its key, by which the lines are
// sorted: its kind and the names that tell it from the others of its kind.
const tsearchBuiltinsQuery = `SELECT key, line FROM (
  SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
      coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
      CASE WHEN ` + "%[1]s" + ` THEN 'pinned' ELSE '' END) AS line
    FROM pg_ts_parser p
  UNION ALL
  SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
    FROM pg_ts_parser p, ts_token_type(p.oid) t
  UNION ALL
  SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
      CASE WHEN ` + "%[2]s" + ` THEN 'pinned' ELSE '' END)
    FROM pg_ts_template t
  UNION ALL
  SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
      CASE WHEN ` + "%[3]s" + ` THEN 'pinned' ELSE '' END)
    FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
  UNION ALL
  SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
      CASE WHEN ` + "%[4]s" + ` THEN 'pinned' ELSE '' END)
    FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
  UNION ALL
  SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
      concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
    FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
    JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
) x ORDER BY key`

// tsearchBuiltinsOutsideCatalogQuery counts the text search objects of a
// fresh database outside pg_catalog, which tsearch_builtins.tsv cannot hold.
const tsearchBuiltinsOutsideCatalogQuery = `SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
  + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
  + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
  + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)`

// TestTextSearchBuiltins holds tsearch_builtins.tsv to the text search
// objects a fresh database of each release's pinned server holds
// (tsearchBuiltinsQuery). A recording writes the file.
func TestTextSearchBuiltins(t *testing.T) {
	query := fmt.Sprintf(tsearchBuiltinsQuery,
		builtinPinnedSQL("pg_ts_parser", "p"), builtinPinnedSQL("pg_ts_template", "t"),
		builtinPinnedSQL("pg_ts_dict", "d"), builtinPinnedSQL("pg_ts_config", "c"))
	checkBuiltinObjects(t, "tsearch_builtins.tsv", tsearchBuiltinsTSV, func(db *sql.DB) error {
		var outside int
		if err := db.QueryRow(tsearchBuiltinsOutsideCatalogQuery).Scan(&outside); err != nil {
			return err
		}
		if outside != 0 {
			return fmt.Errorf("%d text search objects outside pg_catalog", outside)
		}
		return nil
	}, query)
}

// conversionBuiltinsQuery reads a line of conversion_builtins.tsv, less its
// releases, for each conversion a fresh database holds, all of which initdb
// made in pg_catalog: its name, source and destination encodings, function,
// whether it is the default for its encodings, and whether it is pinned.
const conversionBuiltinsQuery = `SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
    pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
    CASE WHEN %s THEN 'pinned' ELSE '' END)
  FROM pg_conversion c ORDER BY c.conname`

// TestConversionBuiltins holds conversion_builtins.tsv to the conversions a
// fresh database of each release's pinned server holds
// (conversionBuiltinsQuery). A recording writes the file.
func TestConversionBuiltins(t *testing.T) {
	checkBuiltinObjects(t, "conversion_builtins.tsv", conversionBuiltinsTSV, func(db *sql.DB) error {
		var outside int
		if err := db.QueryRow(`SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace`).Scan(&outside); err != nil {
			return err
		}
		if outside != 0 {
			return fmt.Errorf("%d conversions outside pg_catalog", outside)
		}
		return nil
	}, fmt.Sprintf(conversionBuiltinsQuery, builtinPinnedSQL("pg_conversion", "c")))
}

// checkBuiltinObjects holds file, whose embedded text is committed, to what
// query answers on a fresh database of each release's pinned server, after
// check passes there: each row is a key, which orders the rows and tells
// apart the lines of one object, and a line. The file holds a line for each
// run of releases a line is the same on, the releases first. A recording
// writes the file.
func checkBuiltinObjects(t *testing.T, file, committed string, check func(*sql.DB) error, query string) {
	type line struct {
		release int
		text    string
	}
	byKey := map[string][]line{}
	for _, r := range gucReleases {
		db := testcontainer.OpenRole(t, r.role)
		if err := check(db); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		rows, err := db.Query(query)
		if err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		for rows.Next() {
			var key, text string
			if err := rows.Scan(&key, &text); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			if strings.Contains(text, "\n") {
				t.Fatalf("%s: %s holds a newline: %q", r.role, key, text)
			}
			byKey[key] = append(byKey[key], line{r.release, text})
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		rows.Close()
	}
	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var b strings.Builder
	for _, key := range keys {
		lines := byKey[key]
		for i := 0; i < len(lines); {
			j := i
			for j+1 < len(lines) && lines[j+1].release == lines[j].release+1 && lines[j+1].text == lines[i].text {
				j++
			}
			releases := fmt.Sprint(lines[i].release)
			if j > i {
				releases += fmt.Sprintf("-%d", lines[j].release)
			}
			fmt.Fprintf(&b, "%s\t%s\n", releases, lines[i].text)
			i = j + 1
		}
	}
	got := b.String()
	if got == committed {
		return
	}
	if mode, err := enginetest.RunMode(); err == nil && mode == enginetest.ModeRecord {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("%s is not what the servers answer; record it with OMNI_RECORD=1 go test ./pg/catalog/ -run '^%s$'", file, t.Name())
}
