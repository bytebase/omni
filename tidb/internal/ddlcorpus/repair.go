package ddlcorpus

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/bytebase/omni/tidb/parser"
)

// A fixtureStmt is a statement of the fixture and what it builds: a
// database, a policy, or an object and its rows, by its path in lower case.
type fixtureStmt struct {
	text   string
	object string // "" for a statement that builds none
}

var (
	buildsDatabase = regexp.MustCompile(`(?is)^CREATE\s+DATABASE\s`)
	buildsPolicy   = regexp.MustCompile(`(?is)^CREATE\s+PLACEMENT\s+POLICY\s`)
	buildsObject   = regexp.MustCompile("(?is)^(?:CREATE\\s[^(]*?\\b(?:TABLE|VIEW|SEQUENCE)|INSERT\\s+INTO|ALTER\\s+TABLE)\\s+`?([a-z0-9_]+)`?\\.`?([a-z0-9_]+)`?")
)

// splitFixture splits the fixture's script into its statements. Each builds
// something a repair can build again alone.
func splitFixture(script string) ([]fixtureStmt, error) {
	var out []fixtureStmt
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		text := strings.TrimSpace(comments.ReplaceAllString(seg.Text, ""))
		text = strings.TrimSpace(strings.TrimSuffix(text, ";"))
		f := fixtureStmt{text: text}
		if m := buildsObject.FindStringSubmatch(text); m != nil {
			f.object = strings.ToLower(m[1] + "." + m[2])
		} else if !buildsDatabase.MatchString(text) && !buildsPolicy.MatchString(text) {
			return nil, fmt.Errorf("the fixture's statement builds no database, policy, table, view or sequence named with its database: %s", text)
		}
		out = append(out, f)
	}
	return out, nil
}

var comments = regexp.MustCompile(`(?m)^\s*--.*$`)

// words are the names a text may hold, in lower case.
var words = regexp.MustCompile(`[A-Za-z0-9_]+`)

// damage is what a case left otherwise than the fixture, which a repair puts
// back.
type damage struct {
	whole     bool            // a fixture's database or policy changed: build it all again
	databases []string        // to drop
	policies  []string        // to drop
	drop      []*object       // as the last readout found them
	build     map[string]bool // the fixture's objects to build again, by path in lower case
}

func (d *damage) none() bool {
	return !d.whole && len(d.databases)+len(d.policies)+len(d.drop)+len(d.build) == 0
}

// damageOf compares what the last readout found with the fixture. ran is the
// text of a case that may have changed rows, which show in no definition: the
// objects of the fixture it names count as changed.
func damageOf(base, now *schema, ran string) *damage {
	d := &damage{build: map[string]bool{}}
	for name, text := range base.databases {
		d.whole = d.whole || now.databases[name] != text
	}
	for name, text := range base.policies {
		d.whole = d.whole || now.policies[name] != text
	}
	for name := range now.databases {
		if _, ok := base.databases[name]; !ok {
			d.databases = append(d.databases, name)
		}
	}
	for name := range now.policies {
		if _, ok := base.policies[name]; !ok {
			d.policies = append(d.policies, name)
		}
	}
	named := map[string]bool{}
	for _, w := range words.FindAllString(strings.ToLower(ran), -1) {
		named[w] = true
	}
	for path, b := range base.objects {
		o := now.objects[path]
		if o != nil && o.state() == b.state() && !named[strings.ToLower(b.name)] {
			continue
		}
		d.build[strings.ToLower(path)] = true
		if o != nil {
			d.drop = append(d.drop, o)
		}
	}
	for path, o := range now.objects {
		if _, ok := base.objects[path]; !ok {
			// A database that goes takes its tables along, but a cached one.
			if _, ok := base.databases[o.db]; ok || o.cached {
				d.drop = append(d.drop, o)
			}
		}
	}
	return d
}

// repair puts back what a case changed, on a session of its own, with the
// server's settings: it drops what d names and runs the fixture's statements
// of it again, in the fixture's order.
func repair(ctx context.Context, conn *sql.Conn, d *damage, now *schema, fixture []fixtureStmt) error {
	exec := func(stmt string) error {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
		return nil
	}
	if d.whole {
		d = &damage{whole: true, databases: sortedKeys(now.databases), policies: sortedKeys(now.policies)}
		for _, o := range now.objects {
			if o.cached {
				d.drop = append(d.drop, o)
			}
		}
	}
	// A foreign key holds the table or the database it names.
	if err := exec("SET SESSION foreign_key_checks = 0"); err != nil {
		return err
	}
	for _, o := range d.drop {
		if o.cached {
			// A cached table refuses to be dropped.
			if err := exec("ALTER TABLE " + quote(o.db) + "." + quote(o.name) + " NOCACHE"); err != nil {
				return err
			}
		}
		if err := exec("DROP " + o.kind + " " + quote(o.db) + "." + quote(o.name)); err != nil {
			return err
		}
	}
	for _, name := range d.databases {
		if err := exec("DROP DATABASE " + quote(name)); err != nil {
			return err
		}
	}
	// What used a policy is gone by now.
	for _, name := range d.policies {
		if err := exec("DROP PLACEMENT POLICY " + quote(name)); err != nil {
			return err
		}
	}
	if err := exec("SET SESSION foreign_key_checks = DEFAULT"); err != nil {
		return err
	}
	for _, s := range fixture {
		if d.whole || d.build[s.object] {
			if err := exec(s.text); err != nil {
				return err
			}
		}
	}
	return nil
}
