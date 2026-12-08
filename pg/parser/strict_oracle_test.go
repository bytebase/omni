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
// that Parse answers otherwise than the parser pin's PostgreSQL: after a pin
// bump, the forms the new release added that omni's parser does not read
// yet, and the errors it reports at another byte. PostgreSQL's side of each
// is on the test's tape. A listed case passes only while Parse gives the
// recorded answer, so an entry cannot hide another failure and cannot
// outlive its gap: a fix fails the case until the entry is removed, and so
// does an entry no case holds. It is empty: every case agrees with
// PostgreSQL 18.7.
//
// This is the work list. An entry is not a way to make a new failure pass.
var syntaxGaps = map[string]map[string]syntaxGap{}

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
