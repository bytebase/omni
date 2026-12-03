// Package v1reviewtest runs an engine's V1 rules over YAML corpora the way
// Bytebase's SQL review runs them, so a corpus pins the advice a user sees.
package v1reviewtest

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

var update = flag.Bool("update", false, "rewrite the V1 review corpora under testdata from this run")

// Bytebase's advice statuses, as the corpora record them.
const (
	statusWarning = 2
	statusError   = 3
)

// maxAdvicePerStatus is how many advices of one status Bytebase reports per review.
const maxAdvicePerStatus = 50

// maxProbes is how many statements Bytebase lets a rule probe.
const maxProbes = 10

// Rule is one rule a corpus runs. Its corpus is testdata/<lower-case Type>.yaml.
type Rule struct {
	Type    string
	Payload v1review.Payload
	// Error runs the rule at ERROR level instead of WARNING.
	Error bool
}

// Corpus is an engine's corpora and what Bytebase reviews them with.
type Corpus[N any] struct {
	// Engine is the engine's name, as analysis.DatabaseNameCase takes it.
	Engine string
	Rules  *v1review.Engine[N]
	Parser analysis.Parser
	// WalkThrough, when set, replaces the final schema with the schema after
	// the script, as Bytebase does before running the rules.
	WalkThrough analysis.WalkThrougher
	// Node returns the rule node for a parsed statement's node, false to skip
	// the statement. Nil keeps nodes of type N and a nil node as N's zero.
	Node func(any) (N, bool)
	// Database returns a fresh copy of the schema the script runs against.
	Database            func() *metadata.DatabaseSchemaMetadata
	ObjectCaseSensitive bool
	CurrentDatabase     string
	SessionUser         string
	// PriorBackup is what BUILTIN_PRIOR_BACKUP_CHECK receives.
	PriorBackup *v1review.PriorBackupFacts
	// Live is what the live rules of a corpus run with; nil is a review with
	// no live connection.
	Live *v1review.Live
}

// Advice is one piece of advice as a corpus records it.
type Advice struct {
	Status        int       `yaml:"status"`
	Code          int       `yaml:"code"`
	Title         string    `yaml:"title"`
	Content       string    `yaml:"content"`
	StartPosition *Position `yaml:"startposition"`
	EndPosition   *Position `yaml:"endposition"`
}

// Position is an advice position as a corpus records it.
type Position struct {
	Line   int32 `yaml:"line"`
	Column int32 `yaml:"column"`
}

type testCase struct {
	Statement string    `yaml:"statement"`
	Want      []*Advice `yaml:"want,omitempty"`
}

// Run reviews every case of each rule's corpus and compares the advice with
// the case's want, rewriting the corpus instead under -update.
func (c Corpus[N]) Run(t *testing.T, rules []Rule) {
	t.Helper()
	for _, rule := range rules {
		if c.Rules.Rules[rule.Type] == nil && c.Rules.LiveRules[rule.Type] == nil {
			t.Fatalf("%s has no rule %s", c.Engine, rule.Type)
		}
		path := filepath.Join("testdata", strings.ToLower(rule.Type)+".yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cases []testCase
		if err := yaml.Unmarshal(data, &cases); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for i, tc := range cases {
			got := c.Review(rule, tc.Statement)
			if *update {
				cases[i].Want = got
				continue
			}
			if !reflect.DeepEqual(tc.Want, got) {
				t.Errorf("%s case %d %q:\n got %s\nwant %s", rule.Type, i, tc.Statement, dump(got), dump(tc.Want))
			}
		}
		if *update {
			var buf bytes.Buffer
			enc := yaml.NewEncoder(&buf)
			enc.SetIndent(2)
			if err := enc.Encode(cases); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Review reviews script with one rule as Bytebase's SQL review does: parse,
// walk the script through the final schema, run the rule, then sort the
// advice by line and content. It returns nil for no advice.
func (c Corpus[N]) Review(rule Rule, script string) []*Advice {
	live := c.Live
	if live == nil {
		live = &v1review.Live{MaxProbes: maxProbes}
	}
	return c.ReviewLive(rule, script, live)
}

// ReviewLive is Review with the live connection a live rule reads.
func (c Corpus[N]) ReviewLive(rule Rule, script string, live *v1review.Live) []*Advice {
	parsed, err := c.Parser.Parse(script)
	if err != nil {
		if syntaxErr, ok := err.(*analysis.SyntaxError); ok {
			return []*Advice{{Status: statusError, Code: 201, Title: "Syntax error", Content: syntaxErr.Message, StartPosition: position(syntaxErr.Position)}}
		}
		return []*Advice{{Status: statusError, Code: int(code.Internal), Title: "Syntax error", Content: err.Error()}}
	}

	positions := analysis.NewPositions(script)
	in := &v1review.Input[N]{Request: v1review.Request{
		Type:                rule.Type,
		Payload:             rule.Payload,
		Original:            c.schema(c.Database(), c.ObjectCaseSensitive),
		DBSchema:            c.Database(),
		ObjectCaseSensitive: c.ObjectCaseSensitive,
		CurrentDatabase:     c.CurrentDatabase,
		SessionUser:         c.SessionUser,
	}}
	if rule.Type == "BUILTIN_PRIOR_BACKUP_CHECK" {
		in.PriorBackup = c.PriorBackup
	}
	var walked []analysis.ParsedStatement
	for _, p := range parsed {
		if p.Empty {
			continue
		}
		text := script[p.Start:p.End]
		walked = append(walked, analysis.ParsedStatement{Statement: analysis.Statement{Text: text}, Node: p.Node})
		node, ok := c.node(p.Node)
		if !ok {
			continue
		}
		start := positions.At(p.Start)
		in.Statements = append(in.Statements, v1review.Statement[N]{Node: node, Text: text, BaseLine: start.Line - 1, Start: &v1review.Position{Line: int32(start.Line), Column: int32(start.Column)}})
		in.Nodes = append(in.Nodes, node)
	}
	if len(walked) == 0 {
		return nil
	}

	final := c.Database()
	in.Final = c.schema(final, c.ObjectCaseSensitive)
	if c.WalkThrough != nil {
		result := c.WalkThrough.WalkThrough(context.Background(), analysis.WalkThroughRequest{
			Database: &analysis.Database{Name: final.GetName(), Metadata: final, ObjectCaseSensitive: in.Final.ObjectCaseSensitive},
			Script:   script,
		}, walked)
		if result.Database != nil {
			in.Final = c.schema(result.Database.Metadata, result.Database.ObjectCaseSensitive)
		}
	}

	var advices []v1review.Advice
	if run, ok := c.Rules.LiveRules[rule.Type]; ok {
		advices, err = run(context.Background(), in, live)
	} else {
		advices, err = c.Rules.Rules[rule.Type](in)
	}
	if err != nil {
		var unsupported *v1review.UnsupportedError
		if errors.As(err, &unsupported) {
			err = fmt.Errorf("%s: %w", c.Engine, err)
		}
		return []*Advice{{Status: statusError, Code: int(code.Internal), Title: rule.Type, Content: fmt.Sprintf("Rule check failed: %v", err)}}
	}
	var errs, warnings []*Advice
	for _, a := range advices {
		got := &Advice{Status: statusWarning, Code: int(a.Code), Title: cmp.Or(a.Title, rule.Type), Content: a.Content}
		if a.Start != nil {
			got.StartPosition = &Position{Line: a.Start.Line, Column: a.Start.Column}
		}
		if a.End != nil {
			got.EndPosition = &Position{Line: a.End.Line, Column: a.End.Column}
		}
		if rule.Error && !a.Warning {
			got.Status = statusError
			if len(errs) < maxAdvicePerStatus {
				errs = append(errs, got)
			}
		} else if len(warnings) < maxAdvicePerStatus {
			warnings = append(warnings, got)
		}
	}
	list := append(errs, warnings...)
	slices.SortFunc(list, func(x, y *Advice) int {
		if x.StartPosition == nil || y.StartPosition == nil {
			if x.StartPosition == nil && y.StartPosition == nil {
				return 0
			} else if x.StartPosition == nil {
				return -1
			}
			return 1
		}
		if x.StartPosition.Line != y.StartPosition.Line {
			if x.StartPosition.Line < y.StartPosition.Line {
				return -1
			}
			return 1
		}
		return strings.Compare(x.Content, y.Content)
	})
	return list
}

func (c Corpus[N]) node(n any) (N, bool) {
	if c.Node != nil {
		return c.Node(n)
	}
	var zero N
	if n == nil {
		return zero, true
	}
	node, ok := n.(N)
	return node, ok
}

// schema is a snapshot as Bytebase's metadata wrapper reports it.
func (c Corpus[N]) schema(m *metadata.DatabaseSchemaMetadata, objectCaseSensitive bool) *v1review.Schema {
	objects, _ := analysis.DatabaseNameCase(c.Engine, objectCaseSensitive, m)
	return &v1review.Schema{Metadata: m, ObjectCaseSensitive: objects}
}

func position(p analysis.Position) *Position {
	return &Position{Line: int32(p.Line), Column: int32(p.Column)}
}

func dump(list []*Advice) string {
	out, _ := yaml.Marshal(list)
	return string(out)
}
