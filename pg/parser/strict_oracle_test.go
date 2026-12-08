package parser

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

// syntaxCase is one statement and whether PostgreSQL's grammar accepts it.
type syntaxCase struct {
	sql    string
	accept bool
}

// assertSyntaxMatchesPG checks every case against the raw parser of the
// parser pin's PostgreSQL (ParserRole) and then against Parse. A statement
// the raw parser refuses must fail Parse with the same SQLSTATE and message,
// and at the same position when the server reports one. Checking PG first
// keeps the expectation tied to the engine rather than to memory. A case
// syntaxGaps lists passes only while Parse answers as the entry records.
func assertSyntaxMatchesPG(t *testing.T, cases []syntaxCase) {
	t.Helper()
	gaps := syntaxGaps[t.Name()]
	held := make(map[string]bool, len(cases))
	for _, c := range cases {
		held[c.sql] = true
	}
	for _, sql := range slices.Sorted(maps.Keys(gaps)) {
		if !held[sql] {
			t.Errorf("syntaxGaps lists %q under %s, and no case holds it: remove the entry", sql, t.Name())
		}
	}
	o := startFirstSetOracle(t)
	for _, c := range cases {
		t.Run(c.sql, func(t *testing.T) {
			pgErr := o.rawParse(t, c.sql)
			if pgAccept := pgErr == nil; pgAccept != c.accept {
				t.Fatalf("postgres accept = %v, want %v (err = %v)", pgAccept, c.accept, pgErr)
			}
			_, err := Parse(c.sql)
			want, got := pgSyntaxAnswer(c.sql, pgErr), omniSyntaxAnswer(err, pgErr)
			gap, listed := gaps[c.sql]
			switch {
			case got == want && listed:
				t.Errorf("syntaxGaps lists this case (%s), and Parse now answers %s, as PostgreSQL does: the gap is closed, remove the entry", gap.family, got)
			case got == want:
			case listed && got == gap.omni:
				t.Logf("known gap (%s): Parse answers %s, PostgreSQL %s", gap.family, got, want)
			case listed:
				t.Errorf("syntaxGaps records Parse answering %s (%s), and it answers %s; PostgreSQL answers %s", gap.omni, gap.family, got, want)
			default:
				t.Errorf("Parse answers %s, PostgreSQL answers %s", got, want)
			}
		})
	}
}

// pgSyntaxAnswer writes the raw parser's answer to sql: accept, or reject,
// the byte it points at when it reports one, the SQLSTATE and the message.
func pgSyntaxAnswer(sql string, pgErr *pgconn.PgError) string {
	if pgErr == nil {
		return "accept"
	}
	at := ""
	if pgErr.Position > 0 {
		at = fmt.Sprintf("@%d", byteOffset(rawParsePrefix+sql, int(pgErr.Position)-1)-len(rawParsePrefix))
	}
	return fmt.Sprintf("reject%s %s %q", at, pgErr.Code, pgErr.Message)
}

// omniSyntaxAnswer writes Parse's answer in pgSyntaxAnswer's terms. Where
// the server reports no position, the answer holds none either.
func omniSyntaxAnswer(err error, pgErr *pgconn.PgError) string {
	if err == nil {
		return "accept"
	}
	var pe *ParseError
	if !errors.As(err, &pe) {
		return fmt.Sprintf("%T %v", err, err)
	}
	at := ""
	if pe.Position >= 0 && (pgErr == nil || pgErr.Position > 0) {
		at = fmt.Sprintf("@%d", pe.Position)
	}
	code := pe.Code
	if code == "" {
		code = "42601"
	}
	return fmt.Sprintf("reject%s %s %q", at, code, pe.Message)
}

// A syntaxGap is a case Parse answers otherwise than the parser pin's
// PostgreSQL: Parse's answer, in omniSyntaxAnswer's terms, and the family of
// PostgreSQL 18 changes whose parser work closes it.
type syntaxGap struct {
	family string
	omni   string
}

// syntaxGaps lists, by test and statement, the cases of assertSyntaxMatchesPG
// that Parse answers otherwise than PostgreSQL 18 today: the forms 18 added
// that omni's parser does not read yet, and the errors 18 reports at another
// byte than 17 did. PostgreSQL's side of each is on the test's tape. A listed
// case passes only while Parse gives the recorded answer, so an entry cannot
// hide another failure and cannot outlive its gap: a fix fails the case until
// the entry is removed, and so does an entry no case holds.
//
// This is the work list. An entry is not a way to make a new failure pass.
var syntaxGaps = map[string]map[string]syntaxGap{
	"TestConstraintAttributesMatchPG": {
		// PostgreSQL 18's processCASbits points at the attributes it refuses.
		"CREATE TABLE n (id int, PRIMARY KEY (id) NOT VALID)":                 {"error positions PostgreSQL 18 reports", `reject 0A000 "PRIMARY KEY constraints cannot be marked NOT VALID"`},
		"CREATE TABLE n (id int, PRIMARY KEY (id) NO INHERIT)":                {"error positions PostgreSQL 18 reports", `reject 0A000 "PRIMARY KEY constraints cannot be marked NO INHERIT"`},
		"ALTER TABLE t ADD CONSTRAINT k PRIMARY KEY USING INDEX i NOT VALID":  {"error positions PostgreSQL 18 reports", `reject 0A000 "PRIMARY KEY constraints cannot be marked NOT VALID"`},
		"CREATE TABLE n (id int, UNIQUE (id) NOT VALID)":                      {"error positions PostgreSQL 18 reports", `reject 0A000 "UNIQUE constraints cannot be marked NOT VALID"`},
		"ALTER TABLE t ADD CONSTRAINT k UNIQUE USING INDEX i NO INHERIT":      {"error positions PostgreSQL 18 reports", `reject 0A000 "UNIQUE constraints cannot be marked NO INHERIT"`},
		"CREATE TABLE n (id int, EXCLUDE (id WITH =) NOT VALID)":              {"error positions PostgreSQL 18 reports", `reject 0A000 "EXCLUDE constraints cannot be marked NOT VALID"`},
		"CREATE TABLE n (id int, EXCLUDE (id WITH =) NO INHERIT)":             {"error positions PostgreSQL 18 reports", `reject 0A000 "EXCLUDE constraints cannot be marked NO INHERIT"`},
		"CREATE TABLE n (id int, CHECK (id > 0) DEFERRABLE)":                  {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		"CREATE TABLE n (id int, CHECK (id > 0) INITIALLY DEFERRED)":          {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		"CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NO INHERIT)":   {"error positions PostgreSQL 18 reports", `reject 0A000 "FOREIGN KEY constraints cannot be marked NO INHERIT"`},
		"ALTER TABLE t ADD CONSTRAINT x CHECK (x > 0) DEFERRABLE":             {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		"ALTER TABLE t ADD CONSTRAINT x PRIMARY KEY (x) NOT VALID":            {"error positions PostgreSQL 18 reports", `reject 0A000 "PRIMARY KEY constraints cannot be marked NOT VALID"`},
		"CREATE TABLE n OF ty (PRIMARY KEY (id) NOT VALID)":                   {"error positions PostgreSQL 18 reports", `reject 0A000 "PRIMARY KEY constraints cannot be marked NOT VALID"`},
		"CREATE TABLE n PARTITION OF t (CHECK (id > 0) DEFERRABLE) DEFAULT":   {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		"CREATE FOREIGN TABLE n (id int, CHECK (id > 0) DEFERRABLE) SERVER s": {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		// PostgreSQL 18's ALTER CONSTRAINT takes [NO] INHERIT and [NOT]
		// ENFORCED, and refuses NOT VALID with a message of its own.
		"ALTER TABLE t ALTER CONSTRAINT c NOT VALID":                                                  {"NOT NULL constraints and [NO] INHERIT", `reject 0A000 "FOREIGN KEY constraints cannot be marked NOT VALID"`},
		"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT":                                                 {"NOT NULL constraints and [NO] INHERIT", `reject 0A000 "FOREIGN KEY constraints cannot be marked NO INHERIT"`},
		"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NOT VALID FOR EACH ROW EXECUTE FUNCTION f()":  {"error positions PostgreSQL 18 reports", `reject 0A000 "TRIGGER constraints cannot be marked NOT VALID"`},
		"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NO INHERIT FOR EACH ROW EXECUTE FUNCTION f()": {"error positions PostgreSQL 18 reports", `reject 0A000 "TRIGGER constraints cannot be marked NO INHERIT"`},
		"ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) DEFERRABLE":                                {"error positions PostgreSQL 18 reports", `reject 0A000 "CHECK constraints cannot be marked DEFERRABLE"`},
		"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NO INHERIT":                                         {"NOT NULL constraints and [NO] INHERIT", `accept`},
		"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NOT VALID":                                          {"error positions PostgreSQL 18 reports", `reject 0A000 "NOT NULL constraints cannot be marked NOT VALID"`},
		"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL DEFERRABLE":                                         {"error positions PostgreSQL 18 reports", `reject 0A000 "NOT NULL constraints cannot be marked DEFERRABLE"`},
		"CREATE DOMAIN d AS int NOT NULL NO INHERIT":                                                  {"NOT NULL constraints and [NO] INHERIT", `reject@32 42601 "syntax error at or near \"NO\""`},
	},
	"TestDDLFormsMatchPG": {
		"CREATE TABLE t (a int) PARTITION BY foo (a)": {"error positions PostgreSQL 18 reports", `reject 22023 "unrecognized partitioning strategy \"foo\""`},
	},
	"TestTableConstraintSyntaxMatchesPG": {
		"CREATE TABLE t (a int GENERATED ALWAYS AS (a + 1))": {"virtual generated columns", `reject@49 42601 "syntax error at or near \")\""`},
	},
	"TestSelectLimitMatchesPG": {
		// PostgreSQL 18 points a repeated LIMIT or OFFSET at its keyword, and
		// WITH TIES errors at the limit option; 17 pointed at the expression,
		// or nowhere.
		"(SELECT 1 LIMIT 1) LIMIT 2":                   {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT ALL) LIMIT 2":                 {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT ALL":                 {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 FETCH FIRST 1 ROW ONLY) LIMIT 2":    {"error positions PostgreSQL 18 reports", `reject@40 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) FETCH FIRST 2 ROWS ONLY":   {"error positions PostgreSQL 18 reports", `reject@31 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) FETCH FIRST -2 ROWS ONLY":  {"error positions PostgreSQL 18 reports", `reject@31 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) FETCH FIRST +2 ROWS ONLY":  {"error positions PostgreSQL 18 reports", `reject@31 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) FETCH FIRST (2) ROWS ONLY": {"error positions PostgreSQL 18 reports", `reject@32 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 OFFSET 1) OFFSET 2":                 {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple OFFSET clauses not allowed"`},
		"(SELECT 1 OFFSET 1) OFFSET 2 ROWS":            {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple OFFSET clauses not allowed"`},
		"(SELECT 1 OFFSET 1) OFFSET -2 ROWS":           {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple OFFSET clauses not allowed"`},
		"(SELECT 1 LIMIT 1 OFFSET 1) OFFSET 2":         {"error positions PostgreSQL 18 reports", `reject@35 42601 "multiple OFFSET clauses not allowed"`},
		"((SELECT 1 LIMIT 1)) LIMIT 2":                 {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple LIMIT clauses not allowed"`},
		// PostgreSQL 18's insertSelectOptions dropped "multiple limit options
		// not allowed": an outer OFFSET sets no limit option.
		"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) OFFSET 1":               {"error positions PostgreSQL 18 reports", `reject 42601 "multiple limit options not allowed"`},
		"(SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES) LIMIT 1":                {"error positions PostgreSQL 18 reports", `reject@56 42601 "multiple LIMIT clauses not allowed"`},
		"SELECT 1 FETCH FIRST 1 ROW WITH TIES":                                     {"error positions PostgreSQL 18 reports", `reject 42601 "WITH TIES cannot be specified without ORDER BY clause"`},
		"WITH a AS (SELECT 1) SELECT * FROM a FETCH FIRST 1 ROW WITH TIES":         {"error positions PostgreSQL 18 reports", `reject 42601 "WITH TIES cannot be specified without ORDER BY clause"`},
		"SELECT 1 ORDER BY 1 FETCH FIRST 1 ROW WITH TIES FOR UPDATE SKIP LOCKED":   {"error positions PostgreSQL 18 reports", `reject 42601 "SKIP LOCKED and WITH TIES options cannot be used together"`},
		"SELECT 1 ORDER BY 1 FOR UPDATE SKIP LOCKED FETCH FIRST 1 ROW WITH TIES":   {"error positions PostgreSQL 18 reports", `reject 42601 "SKIP LOCKED and WITH TIES options cannot be used together"`},
		"(SELECT 1 FOR UPDATE SKIP LOCKED) ORDER BY 1 FETCH FIRST 1 ROW WITH TIES": {"error positions PostgreSQL 18 reports", `reject 42601 "SKIP LOCKED and WITH TIES options cannot be used together"`},
		"WITH a AS (SELECT 1) (SELECT 1 LIMIT 1) LIMIT 2":                          {"error positions PostgreSQL 18 reports", `reject@46 42601 "multiple LIMIT clauses not allowed"`},
		"CREATE VIEW v AS (SELECT 1 LIMIT 1) LIMIT 2":                              {"error positions PostgreSQL 18 reports", `reject@42 42601 "multiple LIMIT clauses not allowed"`},
		"CREATE MATERIALIZED VIEW v AS (SELECT 1 OFFSET 1) OFFSET 2":               {"error positions PostgreSQL 18 reports", `reject@57 42601 "multiple OFFSET clauses not allowed"`},
		"CREATE TABLE x AS (SELECT 1 LIMIT 1) LIMIT 2":                             {"error positions PostgreSQL 18 reports", `reject@43 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT (2)":                                             {"error positions PostgreSQL 18 reports", `reject@26 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT ((2))":                                           {"error positions PostgreSQL 18 reports", `reject@27 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT ( /* c */ 2)":                                    {"error positions PostgreSQL 18 reports", `reject@35 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT (2)::int":                                        {"error positions PostgreSQL 18 reports", `reject@26 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT (SELECT 2)":                                      {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT ((SELECT 2) + 1)":                                {"error positions PostgreSQL 18 reports", `reject@26 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT (-2)":                                            {"error positions PostgreSQL 18 reports", `reject@26 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT 1 + 1":                                           {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT -1":                                              {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT x.y":                                             {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT f(1)":                                            {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 LIMIT 1) LIMIT CAST(1 AS int)":                                  {"error positions PostgreSQL 18 reports", `reject@25 42601 "multiple LIMIT clauses not allowed"`},
		"(SELECT 1 OFFSET 1) OFFSET (2)":                                           {"error positions PostgreSQL 18 reports", `reject@28 42601 "multiple OFFSET clauses not allowed"`},
		"(SELECT 1 OFFSET 1) OFFSET (ARRAY[1])[1] ROWS":                            {"error positions PostgreSQL 18 reports", `reject@37 42601 "multiple OFFSET clauses not allowed"`},
	},
}

// rawParsePrefix runs before the statement a raw-parse probe sends.
const rawParsePrefix = "SELECT 1/0;\n"

// rawParse returns the error PostgreSQL's raw parser refuses a statement
// with, or nil when it accepts it. The statement follows SELECT 1/0 in one
// simple query: the server parses the whole string before it runs any of
// it, so a division by zero means the statement parsed, and any other
// error is the parser's, whatever its SQLSTATE. The query carries no
// arguments, which pgx always sends over the simple protocol, the one
// that takes several statements (pgx v5 Conn.exec).
func (o *firstSetOracle) rawParse(t *testing.T, sqlStr string) *pgconn.PgError {
	t.Helper()
	ctx, cancel := context.WithTimeout(o.ctx, 5*time.Second)
	defer cancel()
	_, err := o.db.ExecContext(ctx, rawParsePrefix+sqlStr)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("raw parse probe: %v", err)
	}
	if pgErr.Code == "22012" {
		return nil
	}
	return pgErr
}

// byteOffset converts a character offset into s, as the server reports
// positions, to a byte offset.
func byteOffset(s string, chars int) int {
	off := 0
	for i := 0; i < chars && off < len(s); i++ {
		_, size := utf8.DecodeRuneInString(s[off:])
		off += size
	}
	return off
}
