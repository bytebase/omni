package analysis

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mongo/internal/testcontainer"
	"github.com/bytebase/omni/mongo/parser"
)

// TestQuerySpanFidelity holds the collections a statement reads to the pinned
// MongoDB: for each statement of testdata/span/queries.js, Analyze's Reads,
// with views expanded against the views the server stored for the fixture,
// and the collections the server's plan reads. testdata/README.md says where
// each answer comes from.
func TestQuerySpanFidelity(t *testing.T) {
	queries, err := readSpanCorpus(filepath.Join("testdata", "span", "queries.js"))
	if err != nil {
		t.Fatal(err)
	}
	span.Check(t, span.Suite[[]testcontainer.SpanView]{
		Pins:    testcontainer.Pins,
		Queries: queries,
		Omni:    omniSpan,
		Engine: func(t testing.TB) span.Engine[[]testcontainer.SpanView] {
			s := testcontainer.OpenSpans(t)
			return span.Engine[[]testcontainer.SpanView]{
				Build: func(script string) ([]testcontainer.SpanView, error) {
					a, err := s.SpanFixture(script)
					return a.Views, err
				},
				Ask: func(_ []testcontainer.SpanView, session, statement string) (span.Answer, error) {
					a, err := s.Span(session, statement)
					if err != nil {
						return span.Answer{}, err
					}
					if a.Error != "" {
						return span.Answer{Error: a.Error}, nil
					}
					return unstatedFields(span.Answer{Tables: a.Tables}), nil
				},
			}
		},
	})
}

// omniSpan is the collections Analyze says statement reads in database
// session, with each view followed to what it reads, as Bytebase would
// expand them from the views its sync stores.
func omniSpan(views []testcontainer.SpanView, session, statement string) span.Answer {
	nodes, err := parser.Parse(statement)
	if err != nil || len(nodes) != 1 {
		return span.Answer{Error: "omni"}
	}
	a := Analyze(nodes[0])
	if a == nil {
		return span.Answer{Error: "omni"}
	}
	qualify := func(ns Namespace) Namespace {
		if ns.Database == "" {
			ns.Database = session
		}
		return ns
	}
	stored := map[Namespace]*metadata.ViewMetadata{}
	for _, v := range views {
		view := &metadata.ViewMetadata{Name: v.Name}
		if err := SetViewOptions(view, v.Definition); err != nil {
			return span.Answer{Error: "omni"}
		}
		stored[Namespace{Database: v.Database, Collection: v.Name}] = view
	}
	reads, err := ExpandViews(a.Reads, func(ns Namespace) *metadata.ViewMetadata { return stored[qualify(ns)] })
	if err != nil {
		return span.Answer{Error: "omni"}
	}
	var out span.Answer
	for _, ns := range reads {
		ns = qualify(ns)
		out.Tables = append(out.Tables, ns.Database+"."+ns.Collection)
	}
	return unstatedFields(out)
}

// unstatedFields marks the output fields unstated. A plan does not name the
// fields a query returns, and Analyze does not either: Bytebase masks each
// returned document against its collection's schema.
func unstatedFields(a span.Answer) span.Answer {
	a.Results = []string{span.Unstated}
	a.Lineage = [][]string{{span.Unstated}}
	return a
}

// readSpanCorpus reads queries.js: one statement per line, in the database
// and on the fixture the last "// session:" and "// fixture:" lines name.
// Other lines starting "//" are comments.
func readSpanCorpus(path string) ([]span.Query, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var (
		out              []span.Query
		fixture, session string
	)
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "":
		case strings.HasPrefix(line, "// fixture:"):
			fixture = strings.TrimSpace(strings.TrimPrefix(line, "// fixture:"))
		case strings.HasPrefix(line, "// session:"):
			session = strings.TrimSpace(strings.TrimPrefix(line, "// session:"))
		case strings.HasPrefix(line, "//"):
		case fixture == "" || session == "":
			return nil, fmt.Errorf("%s:%d: a statement before the // fixture: and // session: lines", path, n)
		default:
			out = append(out, span.Query{Fixture: fixture, Session: session, Statement: line})
		}
	}
	return out, sc.Err()
}
