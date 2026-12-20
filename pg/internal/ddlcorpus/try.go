package ddlcorpus

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// Try runs the cases whose ids match on a warm server (design §6.3), once,
// with no second run: a trial, to read what a new or changed case does
// before a recording. It writes no answer file and keeps no answer, so it
// is not an incremental recording (D10); answers come only from recordings
// of every case. The server keeps the fixture as a template database named
// for the fixture's hash, built again when the fixture changes.
func Try(ctx context.Context, c *Corpus, srv *testcontainer.Fresh, release int, match *regexp.Regexp, opts Options) (*Recording, error) {
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	admin, err := connect(ctx, srv, "postgres", nil)
	if err != nil {
		return nil, err
	}
	defer admin.Close(ctx)
	if _, err := run(ctx, admin, warmRoles); err != nil {
		return nil, fmt.Errorf("roles: %w", err)
	}
	fx := "fx_" + c.FixtureHash()
	res, err := run(ctx, admin, "SELECT datname FROM pg_database WHERE datname LIKE 'fx\\_%' OR datname LIKE 'ddl\\_%'")
	if err != nil {
		return nil, err
	}
	built := false
	for _, r := range res {
		for _, row := range r.Rows {
			db := string(row[0])
			if db == fx {
				built = true
				continue
			}
			// another fixture's template, or a clone a stopped trial left
			if _, err := run(ctx, admin, "DROP DATABASE "+db); err != nil {
				return nil, err
			}
		}
	}
	if !built {
		if err := buildFixture(ctx, srv, admin, c, release, fx); err != nil {
			// a fixture that fails leaves no template to reuse
			_, _ = run(ctx, admin, "DROP DATABASE IF EXISTS "+fx)
			return nil, err
		}
	}
	t, rec, err := readBaseline(ctx, srv, admin, release, fx)
	if err != nil {
		return nil, err
	}
	all, err := c.Generate(release, rec.Objects)
	if err != nil {
		return nil, err
	}
	for _, g := range all {
		if match.MatchString(g.ID) {
			rec.Cases = append(rec.Cases, g)
		}
	}
	order := make([]int, len(rec.Cases))
	for i := range order {
		order[i] = i
	}
	if err := t.runCases(ctx, srv, rec, order, opts, "ddl_try_"); err != nil {
		return nil, err
	}
	return rec, nil
}

// warmRoles creates the fixture's roles on a server that may have them.
var warmRoles = func() string {
	var b strings.Builder
	b.WriteString("DO $$ BEGIN\n")
	for _, r := range strings.Split(roles, "; ") {
		name := strings.TrimPrefix(r, "CREATE ROLE ")
		fmt.Fprintf(&b, "IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '%s') THEN CREATE ROLE %s; END IF;\n", name, name)
	}
	b.WriteString("END $$")
	return b.String()
}()

// TryReport is one line per case of a trial: its result, its site, and
// what the checks a recording runs say of it. With show, each line goes on
// with the answer and what the setup changed, as the files would write them.
func TryReport(rec *Recording, reach func(op, site string) string, show bool) []string {
	var out []string
	for _, g := range rec.Cases {
		a := rec.Answers[g.ID]
		line := fmt.Sprintf("PostgreSQL %d  %s  %s", rec.Release, g.ID, summary(a))
		if !a.OK() && reach != nil {
			line += "  [" + reach(g.Op, a.Site) + "]"
		}
		if len(a.SetupChanges) > 0 {
			line += fmt.Sprintf("  (setup changed %d rows)", len(a.SetupChanges))
		}
		for _, p := range checkAnswer(rec.Release, g, a) {
			line += "\n    FAILS " + p
		}
		if show {
			line += "\n    | " + indentLines(a.Text(), "    | ")
			if st := a.SetupText(); st != "" {
				line += "\n    setup changed:\n    | " + indentLines(st, "    | ")
			}
		}
		out = append(out, line)
	}
	return out
}
