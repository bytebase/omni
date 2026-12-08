package pgregress

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/pg/internal/testcontainer"
	"github.com/bytebase/omni/pg/parser"
)

// parserRole is the row of pg/testdata/pins.tsv whose PostgreSQL judges the
// corpus: the release pg/parser's grammar is read from (ParserRole in
// pg/parser's tests).
const parserRole = "parser"

// corpusTag is the PostgreSQL source tag testdata/sql was copied from
// (README.md). It is the parser pin's: the scripts are the ones the judging
// release ships with.
const corpusTag = "REL_18_7"

// win1252Scripts are the scripts written in WIN1252 rather than UTF-8. Each
// sets client_encoding to WIN1252 before its first byte outside ASCII, so
// psql sends that text to the server converted from WIN1252.
var win1252Scripts = map[string]bool{"collate.windows.win1252.sql": true}

// A corpusStatement is one statement of the corpus: the script it is in, its
// index among the script's statements (ExtractStatements), the line it
// starts on, and the text both parsers judge (judgedText).
type corpusStatement struct {
	file string
	idx  int
	line int
	sql  string
}

func (s corpusStatement) key() string { return fmt.Sprintf("%s#%d", s.file, s.idx) }

// TestPGRegressMatchesPG holds Parse to PostgreSQL on PostgreSQL's own
// regression scripts (testdata/sql): for every statement psql would send from
// them, Parse accepts it exactly when the raw parser of the parser pin's
// PostgreSQL does. PostgreSQL's verdict is read with the raw-parse probe of
// compat.tsv's judge (compat.RawParseHead): nothing of the statement runs, so
// a statement the scripts expect to fail when it runs (a missing table, a
// type mismatch) is an acceptance, and only the lexer's and the grammar's
// refusals are refusals. The answers replay from testdata/tapes; a refresh
// of the corpus or a bump of the parser pin is recorded with OMNI_RECORD=1.
//
// The scripts are psql input, not SQL. ExtractStatements splits them as psql
// does: metacommands never reach the server, one that sends the query buffer
// (\g, \gset, \sendpipeline, ...) ends a statement and \r discards one, a
// branch of \if that does not run sends nothing, and a COPY's inline data is
// skipped. A psql variable (:var, :'var', :"var", :{?var}) is replaced by a
// placeholder before either parser sees the statement (judgedText), since
// its value is psql's and not in the text; both parsers judge the same text,
// so a disagreement is the parsers', never the placeholder's. Both read
// string literals with standard_conforming_strings on, the server default
// and Parse's. README.md describes each choice.
//
// A disagreement fails unless regressGaps lists it with the verdicts both
// sides give, and an entry fails when the statement it names no longer gives
// them. Rejections that disagree only on the byte are counted in the log and
// not held here: compat.tsv holds positions.
func TestPGRegressMatchesPG(t *testing.T) {
	pin, err := enginetest.LoadPin(testcontainer.Pins, parserRole)
	if err != nil {
		t.Fatal(err)
	}
	if pin.Tag != corpusTag {
		t.Fatalf("testdata/sql is from %s, and the parser pin is at %s: refresh the corpus from %s (README.md) and record the test", corpusTag, pin.Tag, pin.Tag)
	}
	stmts := corpus(t)

	// PostgreSQL is asked first, so what the test sends never depends on
	// omni's answer: each distinct text once, in corpus order.
	db := testcontainer.OpenRole(t, parserRole)
	pg := make(map[string]string)
	for _, s := range stmts {
		if _, asked := pg[s.sql]; asked {
			continue
		}
		v, err := rawParse(db, s.sql)
		if err != nil {
			t.Fatalf("%s line %d: %v", s.key(), s.line, err)
		}
		pg[s.sql] = v
	}

	var agree, falseRefusals, falseAccepts, listed, positions int
	held := make(map[string]bool)
	for _, s := range stmts {
		want, got := pg[s.sql], omniVerdict(s.sql)
		gap, isListed := regressGaps[s.key()]
		if isListed {
			held[s.key()] = true
		}
		switch {
		case verdictClass(got) == verdictClass(want):
			agree++
			if got != want {
				positions++
			}
			if isListed {
				t.Errorf("%s line %d: regressGaps lists it (%s), and Parse now answers %s where PostgreSQL answers %s: the gap is closed, remove the entry\n  SQL: %.300s", s.key(), s.line, gap.cause, got, want, s.sql)
			}
		case isListed && gap.omni == got && gap.pg == want:
			listed++
			if want == compat.Accept {
				falseRefusals++
			} else {
				falseAccepts++
			}
		case isListed:
			t.Errorf("%s line %d: regressGaps records Parse %s and PostgreSQL %s (%s), and they answer %s and %s\n  entry: %s\n  SQL: %.300s", s.key(), s.line, gap.omni, gap.pg, gap.cause, got, want, gapEntry(s, got, want), s.sql)
		default:
			t.Errorf("%s line %d: Parse answers %s, PostgreSQL %s\n  entry: %s\n  SQL: %.300s", s.key(), s.line, got, want, gapEntry(s, got, want), s.sql)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(regressGaps)) {
		if !held[key] {
			t.Errorf("regressGaps lists %s (%s), and the corpus has no such statement: remove the entry", key, regressGaps[key].cause)
		}
	}
	t.Logf("%d statements (%d distinct) of %s's regression scripts: %d agree with PostgreSQL, %d listed gaps (%d false refusals, %d false accepts); %d shared rejections are reported at another byte",
		len(stmts), len(pg), corpusTag, agree, listed, falseRefusals, falseAccepts, positions)
}

// corpus returns every statement of testdata/sql, script by script in name
// order.
func corpus(t *testing.T) []corpusStatement {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "sql", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("testdata/sql holds no regression scripts: refresh the corpus (README.md)")
	}
	slices.Sort(files)
	var out []corpusStatement
	for _, file := range files {
		base := filepath.Base(file)
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if win1252Scripts[base] {
			if content, err = fromWin1252(content); err != nil {
				t.Fatalf("%s: %v", base, err)
			}
		} else if !utf8.Valid(content) {
			t.Fatalf("%s is not UTF-8: list its encoding beside win1252Scripts", base)
		}
		for i, stmt := range ExtractStatements(base, content) {
			sql := judgedText(stmt)
			if strings.ContainsRune(sql, 0) {
				t.Fatalf("%s#%d holds a zero byte, which the protocol cannot carry", base, i)
			}
			out = append(out, corpusStatement{file: base, idx: i, line: stmt.StartLine, sql: sql})
		}
	}
	return out
}

// fromWin1252 converts WIN1252 text to UTF-8. Its bytes from 0xA0 are
// Latin-1's, the code points of the same value; 0x80 to 0x9F, which are not,
// do not occur in the corpus and are refused rather than guessed.
func fromWin1252(b []byte) ([]byte, error) {
	var out []byte
	for i, c := range b {
		switch {
		case c < 0x80:
			out = append(out, c)
		case c >= 0xA0:
			out = utf8.AppendRune(out, rune(c))
		default:
			return nil, fmt.Errorf("byte 0x%02X at offset %d has no conversion here", c, i)
		}
	}
	return out, nil
}

// rawParse returns the raw-parse verdict of the parser pin's PostgreSQL on
// sql, in compat.tsv's terms: accept, reject@<byte> or reject. The statement
// follows compat.RawParseHead in one simple query, which the server parses
// whole before it runs the head's division by zero, so nothing of it runs.
func rawParse(db *sql.DB, sql string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, compat.RawParseHead+sql)
	return compat.RawParseVerdict(sql, err, pgState)
}

// omniVerdict is Parse's answer in compat.tsv's terms: accept, or reject@ and
// the byte offset of the error, or reject where it reports none.
func omniVerdict(sql string) string {
	_, err := parser.Parse(sql)
	if err == nil {
		return compat.Accept
	}
	var pe *parser.ParseError
	if errors.As(err, &pe) && pe.Position >= 0 {
		return compat.RejectAt(pe.Position)
	}
	return compat.Reject
}

// verdictClass is accept or reject, the part of a verdict the test holds.
func verdictClass(v string) string {
	if v == compat.Accept {
		return compat.Accept
	}
	return compat.Reject
}

// pgState reads a server error for compat.RawParseVerdict.
func pgState(err error) (sqlstate string, position int, ok bool) {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return "", 0, false
	}
	return pe.Code, int(pe.Position), true
}

// gapEntry writes the regressGaps entry for s, with its cause to name.
func gapEntry(s corpusStatement, omni, pg string) string {
	return fmt.Sprintf("%q: {omni: %q, pg: %q, cause: <cause>},", s.key(), omni, pg)
}

// judgedText is the text of stmt both parsers judge: the statement with each
// psql variable replaced (ReplacePsqlVariables). A statement that is only a
// variable, which psql expands to a script of its own, becomes SELECT 1, a
// variable standing for a large object's OID becomes 1, and one standing for
// the query EXPLAIN explains becomes SELECT 1.
func judgedText(stmt ExtractedStmt) string {
	sqlToParse := stmt.SQL
	if !stmt.HasPsqlVar {
		return sqlToParse
	}

	sqlToParse, _ = ReplacePsqlVariables(stmt.SQL)
	sqlToParse = stripLeadingSQLComments(sqlToParse)

	// Full psql variable statements like ":variable;" are client-side macros,
	// not server SQL. Replace them with a harmless statement for parse coverage.
	for {
		trimmed := strings.TrimSpace(sqlToParse)
		if trimmed == "psql_var" {
			return "SELECT 1"
		}
		if !strings.HasPrefix(trimmed, "psql_var;") {
			sqlToParse = trimmed
			break
		}
		sqlToParse = stripLeadingSQLComments(strings.TrimSpace(strings.TrimPrefix(trimmed, "psql_var;")))
		if strings.TrimSpace(sqlToParse) == "" {
			return "SELECT 1"
		}
	}

	// COMMENT ON LARGE OBJECT requires a numeric OID. A psql variable in this
	// position is an OID captured by a previous \gset query.
	if strings.HasPrefix(strings.ToUpper(sqlToParse), "COMMENT ON LARGE OBJECT PSQL_VAR") {
		sqlToParse = strings.Replace(sqlToParse, "psql_var", "1", 1)
	}

	// Handle "EXPLAIN ... :var" -> "EXPLAIN ... psql_var" -> "EXPLAIN ... SELECT 1".
	// We check if EXPLAIN appears before psql_var.
	upper := strings.ToUpper(sqlToParse)
	expIdx := strings.Index(upper, "EXPLAIN")
	varIdx := strings.Index(sqlToParse, "psql_var")
	if expIdx >= 0 && varIdx > expIdx {
		sqlToParse = strings.Replace(sqlToParse, "psql_var", "SELECT 1", 1)
	}

	return sqlToParse
}

func stripLeadingSQLComments(sql string) string {
	for {
		sql = strings.TrimSpace(sql)
		switch {
		case strings.HasPrefix(sql, "--"):
			newline := strings.IndexByte(sql, '\n')
			if newline < 0 {
				return ""
			}
			sql = sql[newline+1:]
		case strings.HasPrefix(sql, "/*"):
			end := strings.Index(sql, "*/")
			if end < 0 {
				return ""
			}
			sql = sql[end+2:]
		default:
			return sql
		}
	}
}
