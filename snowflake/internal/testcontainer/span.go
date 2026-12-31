package testcontainer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/tape"
)

// Span is the pin row of the account that judges snowflake/analysis's span.tsv.
const Span = "span"

// Spans asks the pinned account what a query reads. Its tape holds one raw
// exchange per question, and no query runs: the account describes it and
// explains it.
type Spans struct {
	raw *tape.Raw
}

// OpenSpans returns t's Spans: a replay of its tape, or the pinned account in a
// recording.
func OpenSpans(t testing.TB) *Spans {
	t.Helper()
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatalf("%v", err)
	}
	var ask func(string) (string, error)
	if mode != enginetest.ModeReplay {
		pin, err := enginetest.LoadPin(Pins, Span)
		if err != nil {
			t.Fatalf("%v", err)
		}
		l := &spanAccount{config: account(t), schemas: map[string]*sql.DB{}}
		t.Cleanup(l.close)
		checkRelease(t, l.in(""), pin)
		ask = l.ask
	}
	return &Spans{raw: tape.OpenRaw(t, server, Span, ask)}
}

// SpanRelation is a table or a view the account stored for a fixture.
type SpanRelation struct {
	Schema  string   `json:"schema"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"` // TABLE_TYPE of INFORMATION_SCHEMA.TABLES
	Columns []string `json:"columns"`
	// Definition is a view's, as INFORMATION_SCHEMA.VIEWS states it.
	Definition string `json:"definition,omitempty"`
}

// SpanFunction is a user-defined function the account stored for a fixture.
type SpanFunction struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	// Definition is what GET_DDL states of it.
	Definition string `json:"definition"`
}

// SpanFixture is what a fixture makes.
type SpanFixture struct {
	Relations []SpanRelation `json:"relations"`
	Functions []SpanFunction `json:"functions"`
}

// SpanAnswer is what the account states about one query.
type SpanAnswer struct {
	// Error is the number of the error a refused query has; the rest is empty.
	Error string `json:"error,omitempty"`
	// Columns is the output column names, in order.
	Columns []string `json:"columns,omitempty"`
	// Tables is the tables the query's plan scans, as database.schema.table.
	Tables []string `json:"tables,omitempty"`
	// Scanned is, for each output column, the columns the plan of a query for
	// that column alone scans, as database.schema.table.column.
	Scanned [][]string `json:"scanned,omitempty"`
	// Rows is the columns the plan of COUNT(*) over the query scans: those that
	// decide which rows there are.
	Rows []string `json:"rows,omitempty"`
}

// Fixture runs ddl, statements ending in ";" at the end of a line, in the test
// database and returns what it then holds.
func (s *Spans) Fixture(ddl string) (SpanFixture, error) {
	var fixture SpanFixture
	return fixture, s.do("fixture\n"+ddl, &fixture)
}

// Span returns what the account states of query in schema.
func (s *Spans) Span(schema, query string) (SpanAnswer, error) {
	var a SpanAnswer
	return a, s.do("span "+schema+"\n"+query, &a)
}

func (s *Spans) do(request string, into any) error {
	answer, err := s.raw.Do(request)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(answer), into)
}

// spanAccount is the account a recording asks.
type spanAccount struct {
	config *gosnowflake.Config
	// schemas holds the connections whose sessions are in each schema.
	schemas map[string]*sql.DB
}

func (l *spanAccount) in(schema string) *sql.DB {
	db := l.schemas[schema]
	if db == nil {
		config := *l.config
		config.Schema = schema
		db = sql.OpenDB(gosnowflake.NewConnector(gosnowflake.SnowflakeDriver{}, config))
		db.SetMaxIdleConns(JudgeParallel)
		l.schemas[schema] = db
	}
	return db
}

func (l *spanAccount) close() {
	for _, db := range l.schemas {
		_ = db.Close()
	}
}

func (l *spanAccount) ask(request string) (string, error) {
	head, body, _ := strings.Cut(request, "\n")
	kind, schema, _ := strings.Cut(head, " ")
	var (
		answer any
		err    error
	)
	switch kind {
	case "fixture":
		answer, err = l.fixture(context.Background(), body)
	case "span":
		answer, err = l.span(context.Background(), l.in(schema), body)
	default:
		return "", fmt.Errorf("testcontainer: unknown span request %q", head)
	}
	if err != nil {
		return "", err
	}
	text, err := json.Marshal(answer)
	return string(text), err
}

func (l *spanAccount) fixture(ctx context.Context, ddl string) (*SpanFixture, error) {
	conn, err := l.in("").Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	for _, statement := range strings.Split(ddl, ";\n") {
		statement = strings.TrimSuffix(strings.TrimSpace(statement), ";")
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("fixture statement %q: %w", statement, err)
		}
	}
	rows, err := conn.QueryContext(ctx, `
		SELECT T.TABLE_SCHEMA, T.TABLE_NAME, T.TABLE_TYPE, C.COLUMN_NAME, IFNULL(V.VIEW_DEFINITION, '')
		FROM INFORMATION_SCHEMA.TABLES T
		JOIN INFORMATION_SCHEMA.COLUMNS C ON C.TABLE_SCHEMA = T.TABLE_SCHEMA AND C.TABLE_NAME = T.TABLE_NAME
		LEFT JOIN INFORMATION_SCHEMA.VIEWS V ON V.TABLE_SCHEMA = T.TABLE_SCHEMA AND V.TABLE_NAME = T.TABLE_NAME
		WHERE T.TABLE_SCHEMA <> 'INFORMATION_SCHEMA'
		ORDER BY T.TABLE_SCHEMA, T.TABLE_NAME, C.ORDINAL_POSITION`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var relations []SpanRelation
	for rows.Next() {
		var r SpanRelation
		var column string
		if err := rows.Scan(&r.Schema, &r.Name, &r.Kind, &column, &r.Definition); err != nil {
			return nil, err
		}
		if n := len(relations); n == 0 || relations[n-1].Schema != r.Schema || relations[n-1].Name != r.Name {
			relations = append(relations, r)
		}
		last := &relations[len(relations)-1]
		last.Columns = append(last.Columns, column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	functions, err := storedFunctions(ctx, conn)
	return &SpanFixture{Relations: relations, Functions: functions}, err
}

func storedFunctions(ctx context.Context, conn *sql.Conn) ([]SpanFunction, error) {
	rows, err := conn.QueryContext(ctx, `
		SHOW USER FUNCTIONS IN DATABASE ->>
		SELECT "schema_name", "name", SPLIT_PART("arguments", ' RETURN ', 1) FROM $1 ORDER BY 1, 3`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var functions []SpanFunction
	for rows.Next() {
		var f SpanFunction
		var signature string
		if err := rows.Scan(&f.Schema, &f.Name, &signature); err != nil {
			return nil, err
		}
		if err := conn.QueryRowContext(ctx, "SELECT GET_DDL('FUNCTION', ?, TRUE)", f.Schema+"."+signature).Scan(&f.Definition); err != nil {
			return nil, fmt.Errorf("the definition of %s: %w", signature, err)
		}
		functions = append(functions, f)
	}
	return functions, rows.Err()
}

func (l *spanAccount) span(ctx context.Context, db *sql.DB, query string) (SpanAnswer, error) {
	var a SpanAnswer
	rows, err := db.QueryContext(gosnowflake.WithDescribeOnly(ctx), query)
	var refused *gosnowflake.SnowflakeError
	if errors.As(err, &refused) {
		a.Error = strconv.Itoa(refused.Number)
		return a, nil
	}
	if err != nil {
		return a, err
	}
	a.Columns, err = rows.Columns()
	_ = rows.Close()
	if err != nil {
		return a, err
	}

	// The plan of a query for one column scans what that column needs and no
	// more, as Snowflake prunes the columns nothing reads.
	a.Scanned = make([][]string, len(a.Columns))
	errs := make([]error, len(a.Columns)+2)
	var wg sync.WaitGroup
	explain := func(i int, query string, tables, columns *[]string) {
		wg.Go(func() { errs[i] = scans(ctx, db, query, tables, columns) })
	}
	for i := range a.Columns {
		explain(i, fmt.Sprintf("SELECT $%d FROM (%s\n)", i+1, query), nil, &a.Scanned[i])
	}
	explain(len(a.Columns), fmt.Sprintf("SELECT COUNT(*) FROM (%s\n)", query), nil, &a.Rows)
	explain(len(a.Columns)+1, query, &a.Tables, nil)
	wg.Wait()
	return a, errors.Join(errs...)
}

// scans reads the tables and the columns that query's plan scans.
//
// https://docs.snowflake.com/en/sql-reference/sql/explain
func scans(ctx context.Context, db *sql.DB, query string, tables, columns *[]string) error {
	var text string
	if err := db.QueryRowContext(ctx, "EXPLAIN USING JSON "+query).Scan(&text); err != nil {
		return fmt.Errorf("explain %s: %w", query, err)
	}
	var plan struct {
		Operations [][]struct {
			Operation   string   `json:"operation"`
			Objects     []string `json:"objects"`
			Expressions []string `json:"expressions"`
		}
	}
	if err := json.Unmarshal([]byte(text), &plan); err != nil {
		return err
	}
	for _, step := range plan.Operations {
		for _, op := range step {
			if op.Operation != "TableScan" {
				continue
			}
			if len(op.Expressions) == 0 {
				// It reads a part of a semi-structured column.
				op.Expressions = []string{""}
			}
			for _, table := range op.Objects {
				table = strings.ReplaceAll(table, `"`, "")
				if tables != nil {
					*tables = append(*tables, table)
				}
				for _, column := range op.Expressions {
					if columns != nil {
						*columns = append(*columns, table+"."+column)
					}
				}
			}
		}
	}
	for _, list := range []*[]string{tables, columns} {
		if list != nil {
			slices.Sort(*list)
			*list = slices.Compact(*list)
		}
	}
	return nil
}
