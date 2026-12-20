package ddlcorpus

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// sharedVolatile are the columns of the shared catalogs that move with no
// statement of a case: a database's transaction ID horizons.
var sharedVolatile = setOf("pg_database.datfrozenxid", "pg_database.datminmxid", "pg_database.datlastsysoid")

// sharedState reads every row of every shared catalog: roles, databases,
// tablespaces, their settings, comments and labels, and the dependencies on
// them. A clone undoes nothing written there, and a case in scope writes
// nothing there that outlives its clone, so a recording reads them before
// its cases and after, and fails if they differ.
func sharedState(ctx context.Context, pc *pgconn.PgConn) (map[string][]string, error) {
	res, err := run(ctx, pc, `SELECT c.relname, string_agg('coalesce(' || quote_ident(a.attname) || '::text, ''∅'')', ' || '' '' || ' ORDER BY a.attnum)
		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid
		WHERE c.relisshared AND c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped
		  AND (c.relname || '.' || a.attname) <> ALL (ARRAY['`+strings.Join(sortedKeys(sharedVolatile), "','")+`'])
		GROUP BY c.relname ORDER BY c.relname`)
	if err != nil {
		return nil, fmt.Errorf("list the shared catalogs: %w", err)
	}
	state := map[string][]string{}
	for _, r := range res[0].Rows {
		cat, expr := string(r[0]), string(r[1])
		rows, err := run(ctx, pc, fmt.Sprintf("SELECT %s FROM pg_catalog.%s ORDER BY 1", expr, cat))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", cat, err)
		}
		for _, row := range rows[0].Rows {
			state[cat] = append(state[cat], string(row[0]))
		}
	}
	return state, nil
}

func diffShared(before, after map[string][]string) string {
	var out []string
	for _, cat := range sortedKeys(mergeKeys(before, after)) {
		b, a := strings.Join(before[cat], "\n"), strings.Join(after[cat], "\n")
		if a != b {
			out = append(out, cat+":\n"+lineDiff(b, a))
		}
	}
	return strings.Join(out, "\n")
}

func mergeKeys(a, b map[string][]string) map[string]bool {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	return m
}
