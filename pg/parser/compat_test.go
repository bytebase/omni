package parser

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
	enginerules "github.com/bytebase/omni/enginetest/rules"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// ParserRole is the row of pg/testdata/pins.tsv that judges compat.tsv and
// records this package's oracle tapes: the PostgreSQL release the parser's
// grammar (pg/testdata/gram.y) is read from. It moves apart from the default
// row, which records every other pg package's tapes. It is exported for the
// package's external tests (parser_test) and is not part of the package.
const ParserRole = "parser"

// TestCompatibility holds omni to testdata/compat.tsv: a statement for each
// alternative of PostgreSQL's gram.y and its near-misses, and the suites
// testdata/README.md lists, with omni's verdict and PostgreSQL's. A
// rejection carries the byte it is reported at. The test reads the file and
// starts no server. OMNI_RECORD=1 judges the rows that have no verdict yet
// on the PostgreSQL of the parser pin.
func TestCompatibility(t *testing.T) {
	compat.Check(t, compat.Suite{
		Path:    filepath.Join("testdata", "compat.tsv"),
		Pins:    filepath.Join("..", "testdata", "pins.tsv"),
		PinRole: ParserRole,
		Grammar: filepath.Join("..", "testdata", "gram.y"),
		Tokens:  filepath.Join("..", "testdata", "tokens.tsv"),
		Omni:    omniVerdict,
		Source:  compat.SourceEngine,
		Judge:   compatJudge,
	})
	enginerules.Check(t, enginerules.Suite{
		Compat: filepath.Join("testdata", "compat.tsv"),
		Rules:  filepath.Join("..", "testdata", "rules.tsv"),
		Root:   filepath.Join("..", ".."),
	})
}

// omniVerdict is Parse's answer as a compat.tsv cell: accept, or reject@ and
// the byte offset of the error. PostgreSQL reports no position for a few
// errors; ParseError has none to give then either (-1).
func omniVerdict(sql string) string {
	_, err := Parse(sql)
	if err == nil {
		return compat.Accept
	}
	var pe *ParseError
	if errors.As(err, &pe) && pe.Position >= 0 {
		return compat.RejectAt(pe.Position)
	}
	return compat.Reject
}

// compatJudge asks the pinned PostgreSQL whether its raw parser accepts each
// statement, with the probe compat.RawParseVerdict reads: the statement after
// SELECT 1/0 in one simple query, which the server parses whole before it
// runs any of it. Nothing of the statement runs, so the judge needs no
// transaction and leaves nothing behind. It runs only in a recording or
// verification, on a connection outside any tape, to the server of pin: the
// row of pins.tsv the suite's PinRole names (ParserRole).
func compatJudge(t testing.TB, pin enginetest.Pin) func(string) (string, error) {
	t.Helper()
	db := testcontainer.Judge(t, pin)
	return func(sql string) (string, error) {
		// The protocol sends a query as a C string: the server would read a
		// statement only up to its first zero byte.
		if strings.ContainsRune(sql, 0) {
			return "", fmt.Errorf("the statement holds a zero byte, which the protocol cannot carry")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := db.ExecContext(ctx, compat.RawParseHead+sql)
		return compat.RawParseVerdict(sql, err, pgState)
	}
}

// pgState reads a server error for compat.RawParseVerdict.
func pgState(err error) (sqlstate string, position int, ok bool) {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return "", 0, false
	}
	return pe.Code, int(pe.Position), true
}
