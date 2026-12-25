package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mariadb/internal/ddlcorpus"
	"github.com/bytebase/omni/mariadb/parser"
)

// TestDDLCorpusExec holds catalog.Exec to what each target of the DDL corpus
// did with each case: whether it took the statement, the error number it
// refused it with, and, where both took it, the rows the statement changed
// (corpusComparison). enginecorpus.Judge says how, and what writes omni.tsv
// and omni_changes.tsv.
func TestDDLCorpusExec(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	judge := &enginecorpus.Judge{Dir: ddlCorpus, Answers: answers, Targets: ddlcorpus.Targets,
		Engine: "MariaDB", Name: "mariadb", Compare: corpusComparison}
	judge.Check(t, func() ([]*enginecorpus.Judged, error) {
		var out []*enginecorpus.Judged
		for _, tg := range ddlcorpus.Targets {
			if _, ok := answers.On[tg.String()]; !ok {
				continue // TestDDLCorpus fails a target with no answers
			}
			j, err := judgeTarget(c, judge, tg)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", tg, err)
			}
			out = append(out, j)
		}
		return out, nil
	})
}

func judgeTarget(c *enginecorpus.Corpus, judge *enginecorpus.Judge, tg enginecorpus.Target) (*enginecorpus.Judged, error) {
	cases, err := c.TargetCases(tg)
	if err != nil {
		return nil, err
	}
	version, ok := ParseVersion(tg.Release.String())
	if !ok {
		return nil, fmt.Errorf("the catalog knows no such release")
	}
	fixture := enginecorpus.FixtureFor(c.Fixture, tg.Release)
	j := judge.Target(tg)
	build := func(refused func(statement, result string)) corpusCatalog {
		cat := New()
		cat.SetVersion(version)
		for _, f := range fixture {
			res, err := cat.Exec(f.Text, &ExecOptions{ContinueOnError: true})
			if err != nil {
				refused(f.Name, corpusVerdict(err))
			}
			for _, x := range res {
				if x.Error != nil {
					refused(fmt.Sprintf("%s:%d", f.Name, x.Line), corpusVerdict(x.Error))
				}
			}
		}
		return corpusCatalog{cat}
	}
	holding := build(j.Refused).Read()
	j.Fixture(holding)

	did := make([]enginecorpus.Did, len(cases))
	reads := make([]bool, len(cases))
	for i, g := range cases {
		reads[i] = j.Reads(g.ID)
	}
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				before := holding
				if !reads[i] {
					before = nil
				}
				did[i] = judge.Run(build(func(string, string) {}), cases[i].Setup, cases[i].Statement, before)
			}
		}()
	}
	for i := range cases {
		next <- i
	}
	close(next)
	wg.Wait()
	for i, g := range cases {
		j.Case(g.ID, did[i])
	}
	return j, nil
}

// A corpusCatalog is the catalog a case runs on.
type corpusCatalog struct{ c *Catalog }

// Exec is omni's verdict on sql: the first statement Exec refuses, else
// "skip" when it runs none of them, else "ok".
func (x corpusCatalog) Exec(sql string) (v string) {
	defer func() {
		if recover() != nil {
			v = "panic"
		}
	}()
	res, err := x.c.Exec(sql, nil)
	if err != nil {
		return corpusVerdict(err)
	}
	ran := false
	for _, r := range res {
		if r.Error != nil {
			return corpusVerdict(r.Error)
		}
		ran = ran || !r.Skipped
	}
	if !ran {
		return "skip"
	}
	return "ok"
}

func corpusVerdict(err error) string {
	var refusal *Error
	var syntax *parser.ParseError
	switch {
	case errors.As(err, &refusal) && refusal.Code > 0:
		return strconv.Itoa(refusal.Code)
	case errors.As(err, &syntax):
		return parseCode(syntax)
	default:
		return "error"
	}
}

// corpusComparison is what of the rows a statement changes the catalog can
// state. A column's default and EXTRA, a table's options, a partition's
// bounds and a stored program's body are compared in the SHOW CREATE text
// alone. Left out are what InnoDB stores and AUTO_INCREMENT's value, which
// the catalog does not model, a stored program's sql_mode, character set and
// collations, which Exec does not keep for all of them, and a package's text,
// of which Exec keeps nothing.
var corpusComparison = &enginecorpus.Comparison{
	Fixture:  true,
	Refusals: true, // a DROP TABLE of two, one of them missing, drops the other
	Unjudged: true,
	Relations: map[string][]string{
		"schemata":                {"DEFAULT_CHARACTER_SET_NAME", "DEFAULT_COLLATION_NAME"},
		"tables":                  {"TABLE_TYPE", "ENGINE", "TABLE_COLLATION", "TABLE_COMMENT"},
		"columns":                 {"ORDINAL_POSITION", "IS_NULLABLE", "DATA_TYPE", "COLUMN_TYPE", "CHARACTER_SET_NAME", "COLLATION_NAME", "COLUMN_COMMENT", "IS_GENERATED"},
		"statistics":              {"NON_UNIQUE", "COLUMN_NAME", "COLLATION", "SUB_PART", "INDEX_TYPE", "INDEX_COMMENT", "IGNORED"},
		"table_constraints":       nil,
		"key_column_usage":        {"COLUMN_NAME", "REFERENCED_TABLE_SCHEMA", "REFERENCED_TABLE_NAME", "REFERENCED_COLUMN_NAME"},
		"referential_constraints": {"MATCH_OPTION", "UPDATE_RULE", "DELETE_RULE", "REFERENCED_TABLE_NAME"},
		"check_constraints":       {"CHECK_CLAUSE"},
		"views":                   {"CHECK_OPTION", "SECURITY_TYPE", "ALGORITHM"},
		"triggers":                {"EVENT_OBJECT_TABLE", "ACTION_TIMING", "ACTION_ORDER"},
		"routines":                nil,
		"parameters":              {"PARAMETER_MODE", "PARAMETER_NAME"},
		"events":                  nil,
		"partitions":              nil,
		"periods":                 {"START_COLUMN_NAME", "END_COLUMN_NAME"},
		"key_period_usage":        nil,
		"sequences":               {"DATA_TYPE", "START_VALUE", "MINIMUM_VALUE", "MAXIMUM_VALUE", "INCREMENT", "CYCLE_OPTION"},
		"show create table":       {"text"},
		"show create sequence":    {"text"},
		"show create view":        {"text"},
		"show create procedure":   {"text"},
		"show create function":    {"text"},
		"show create trigger":     {"text"},
		"show create event":       {"text"},
	},
	Rewrite: func(_ enginecorpus.Target, c *enginecorpus.Change) bool {
		if c.Relation == "columns" && sequenceColumns[enginecorpus.LastPart(c.Name)] {
			return false // a sequence's, which follow from its type
		}
		for _, cols := range []map[string]string{c.Old, c.New} {
			if text, ok := cols["text"]; ok {
				cols["text"] = autoIncrementOption.ReplaceAllString(text, "")
			}
		}
		return true
	},
}

// sequenceColumns are the columns of the one row a sequence is.
var sequenceColumns = map[string]bool{"next_not_cached_value": true, "minimum_value": true, "maximum_value": true,
	"start_value": true, "increment": true, "cache_size": true, "cycle_option": true, "cycle_count": true}

var autoIncrementOption = regexp.MustCompile(` AUTO_INCREMENT=\d+`)

// Read writes the catalog's state as the corpus's readout reads a server's.
func (x corpusCatalog) Read() *enginecorpus.Snapshot {
	c, s := x.c, enginecorpus.NewSnapshot()
	add := func(relation, name string, cols map[string]string) {
		// Two rows under one name are a fault of the catalog's, which the
		// comparison must show and not stop at.
		key := name
		for s.Add(relation, key, &enginecorpus.Row{Name: key, Cols: cols}) != nil {
			key += "+"
		}
	}
	either := func(b bool, yes, no string) string {
		if b {
			return yes
		}
		return no
	}
	or := func(v, otherwise string) string {
		if v == "" {
			return otherwise
		}
		return v
	}
	// INFORMATION_SCHEMA has PERIODS from 11.4 and SEQUENCES from 11.5.
	listsPeriods, listsSequences := c.Version().release() >= 1104, c.Version().release() >= 1105
	null := enginecorpus.Null
	text := func(v string) map[string]string { return map[string]string{"text": v} }
	for _, db := range c.Databases() {
		d := db.Name
		add("schemata", d, map[string]string{"DEFAULT_CHARACTER_SET_NAME": db.Charset, "DEFAULT_COLLATION_NAME": db.Collation})
		for _, t := range db.Tables {
			if t == nil || t.Temporary {
				continue
			}
			p := d + "." + t.Name
			add("tables", p, map[string]string{"TABLE_TYPE": either(t.SystemVersioned, "SYSTEM VERSIONED", "BASE TABLE"),
				"ENGINE": or(t.Engine, "InnoDB"), "TABLE_COLLATION": t.Collation, "TABLE_COMMENT": t.Comment})
			add("show create table", p, text(c.ShowCreateTable(d, t.Name)))
			for i, col := range t.VisibleColumns() {
				add("columns", p+"."+col.Name, map[string]string{"ORDINAL_POSITION": strconv.Itoa(i + 1),
					"IS_NULLABLE": either(col.Nullable, "YES", "NO"), "DATA_TYPE": col.DataType, "COLUMN_TYPE": col.ColumnType,
					"CHARACTER_SET_NAME": or(col.Charset, null), "COLLATION_NAME": or(col.Collation, null),
					"COLUMN_COMMENT": col.Comment, "IS_GENERATED": either(col.Generated != nil, "ALWAYS", "NEVER")})
			}
			for _, ix := range t.Indexes {
				for i, part := range ix.Columns {
					at := fmt.Sprintf("%s.%s.%d", p, ix.Name, i+1)
					kind := or(strings.ToUpper(ix.IndexType), "BTREE")
					switch {
					case ix.Fulltext:
						kind = "FULLTEXT"
					case ix.Spatial:
						kind = "SPATIAL"
					}
					prefix := null
					if part.Length > 0 {
						prefix = strconv.Itoa(part.Length)
					}
					order := either(part.Descending, "D", "A")
					if ix.Fulltext {
						order = null
					}
					add("statistics", at, map[string]string{"NON_UNIQUE": either(ix.Unique || ix.Primary, "0", "1"), "COLUMN_NAME": part.Name,
						"COLLATION": order, "SUB_PART": prefix, "INDEX_TYPE": kind, "INDEX_COMMENT": ix.Comment, "IGNORED": either(ix.Visible, "NO", "YES")})
					if part.WithoutOverlaps && listsPeriods {
						add("key_period_usage", p+"."+ix.Name+"."+part.Name, nil)
					}
					if ix.Primary || ix.Unique {
						add("key_column_usage", at, map[string]string{"COLUMN_NAME": part.Name,
							"REFERENCED_TABLE_SCHEMA": null, "REFERENCED_TABLE_NAME": null, "REFERENCED_COLUMN_NAME": null})
					}
				}
				if ix.Primary {
					add("table_constraints", p+".PRIMARY KEY."+ix.Name, nil)
				} else if ix.Unique {
					add("table_constraints", p+".UNIQUE."+ix.Name, nil)
				}
			}
			for _, k := range t.Constraints {
				switch k.Type {
				case ConForeignKey:
					add("table_constraints", p+".FOREIGN KEY."+k.Name, nil)
					add("referential_constraints", p+"."+k.Name, map[string]string{"MATCH_OPTION": or(k.MatchType, "NONE"),
						"UPDATE_RULE": or(strings.ToUpper(k.OnUpdate), "RESTRICT"), "DELETE_RULE": or(strings.ToUpper(k.OnDelete), "RESTRICT"),
						"REFERENCED_TABLE_NAME": k.RefTable})
					for i, col := range k.Columns {
						ref := null
						if i < len(k.RefColumns) {
							ref = k.RefColumns[i]
						}
						add("key_column_usage", fmt.Sprintf("%s.%s.%d", p, k.Name, i+1), map[string]string{"COLUMN_NAME": col,
							"REFERENCED_TABLE_SCHEMA": or(k.RefDatabase, d), "REFERENCED_TABLE_NAME": k.RefTable, "REFERENCED_COLUMN_NAME": ref})
					}
				case ConCheck:
					add("table_constraints", p+".CHECK."+k.Name, nil)
					add("check_constraints", fmt.Sprintf("%s.%s.%s", p, either(k.Column != "", "Column", "Table"), k.Name), map[string]string{"CHECK_CLAUSE": k.CheckExpr})
				}
			}
			if t.Partitioning != nil {
				for _, part := range t.Partitioning.Partitions {
					if len(part.SubPartitions) == 0 {
						add("partitions", p+"."+part.Name, nil)
					}
					for _, sub := range part.SubPartitions {
						add("partitions", p+"."+part.Name+"."+sub.Name, nil)
					}
				}
			}
			if listsPeriods && t.AppPeriodName != "" {
				add("periods", p+"."+t.AppPeriodName, map[string]string{"START_COLUMN_NAME": t.AppPeriodStartCol, "END_COLUMN_NAME": t.AppPeriodEndCol})
			}
			if listsPeriods && t.SystemVersioned && t.PeriodStartCol != "" {
				add("periods", p+".SYSTEM_TIME", map[string]string{"START_COLUMN_NAME": t.PeriodStartCol, "END_COLUMN_NAME": t.PeriodEndCol})
			}
		}
		for _, q := range db.Sequences {
			if q.Temporary {
				continue
			}
			p := d + "." + q.Name
			add("tables", p, map[string]string{"TABLE_TYPE": "SEQUENCE", "ENGINE": or(q.Engine, "InnoDB"), "TABLE_COLLATION": db.Collation, "TABLE_COMMENT": q.Comment})
			if listsSequences {
				add("sequences", p, map[string]string{"DATA_TYPE": q.DataType, "START_VALUE": q.Start, "MINIMUM_VALUE": q.MinValue,
					"MAXIMUM_VALUE": q.MaxValue, "INCREMENT": q.Increment, "CYCLE_OPTION": either(q.Cycle, "1", "0")})
			}
			add("show create sequence", p, text(c.ShowCreateSequence(d, q.Name)))
		}
		for _, sm := range c.DatabaseMetadata(d).GetSchemas() {
			for _, v := range sm.GetViews() {
				for i, col := range v.GetColumns() {
					kind, _, _ := strings.Cut(col.GetType(), "(")
					kind, _, _ = strings.Cut(kind, " ")
					add("columns", d+"."+v.GetName()+"."+col.GetName(), map[string]string{"ORDINAL_POSITION": strconv.Itoa(i + 1),
						"IS_NULLABLE": either(col.GetNullable(), "YES", "NO"), "DATA_TYPE": kind, "COLUMN_TYPE": col.GetType(),
						"CHARACTER_SET_NAME": or(col.GetCharacterSet(), null), "COLLATION_NAME": or(col.GetCollation(), null),
						"COLUMN_COMMENT": col.GetComment(), "IS_GENERATED": "NEVER"})
				}
			}
		}
		for _, v := range db.Views {
			p := d + "." + v.Name
			add("tables", p, map[string]string{"TABLE_TYPE": "VIEW", "ENGINE": null, "TABLE_COLLATION": null, "TABLE_COMMENT": "VIEW"})
			add("views", p, map[string]string{"CHECK_OPTION": or(v.CheckOption, "NONE"), "SECURITY_TYPE": or(v.SqlSecurity, "DEFINER"), "ALGORITHM": or(v.Algorithm, "UNDEFINED")})
			add("show create view", p, text(c.ShowCreateView(d, v.Name)))
		}
		routine := func(kind string, r *Routine, show string) {
			p := d + "." + kind + "." + r.Name
			add("routines", p, nil)
			add("show create "+strings.ToLower(kind), d+"."+r.Name, text(show))
			if kind == "FUNCTION" {
				add("parameters", p+".0", map[string]string{"PARAMETER_MODE": null, "PARAMETER_NAME": null})
			}
			for i, a := range r.Params {
				add("parameters", fmt.Sprintf("%s.%d", p, i+1), map[string]string{"PARAMETER_MODE": or(a.Direction, "IN"), "PARAMETER_NAME": a.Name})
			}
		}
		for _, r := range db.Functions {
			routine("FUNCTION", r, c.ShowCreateFunction(d, r.Name))
		}
		for _, r := range db.Procedures {
			routine("PROCEDURE", r, c.ShowCreateProcedure(d, r.Name))
		}
		for _, pkg := range db.Packages {
			for kind, part := range map[string]*PackagePart{"PACKAGE": pkg.Spec, "PACKAGE BODY": pkg.Body} {
				if part != nil {
					add("routines", d+"."+kind+"."+pkg.Name, nil)
				}
			}
		}
		for _, t := range db.Triggers {
			add("triggers", d+"."+t.Name+"."+strings.ToUpper(t.Event), map[string]string{"EVENT_OBJECT_TABLE": t.Table, "ACTION_TIMING": strings.ToUpper(t.Timing),
				"ACTION_ORDER": strconv.Itoa(effectiveTriggerOrder(db, t)[toLower(t.Name)] + 1)})
			add("show create trigger", d+"."+t.Name, text(c.ShowCreateTrigger(d, t.Name)))
		}
		for _, e := range db.Events {
			add("events", d+"."+e.Name, nil)
			add("show create event", d+"."+e.Name, text(c.ShowCreateEvent(d, e.Name)))
		}
	}
	return s
}
