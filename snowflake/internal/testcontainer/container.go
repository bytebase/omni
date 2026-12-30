// Package testcontainer is how snowflake's tests reach an account: through a
// tape (enginetest/tape) that replays a pinned account's answers, or, in a
// recording (OMNI_RECORD=1), through the account SNOWFLAKE_DSN names. Judge asks
// the account about the parser's compat.tsv, which holds its answers itself.
//
// Snowflake is a service with no image omni can start, so nothing is started
// and a replay reaches no account. A recording reads SNOWFLAKE_DSN and refuses
// to run without it: a recording that skipped would write an empty tape and call
// it a pass. The account and the login never enter a tape; only the statements
// and the answers do, with a stand-in where an answer names the login.
//
// The pin row names the account's Snowflake release, and the digest is the
// SHA-256 of SELECT CURRENT_VERSION()'s answer. An account of another release is
// refused rather than recorded under the wrong pin.
package testcontainer

import (
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/tape"
)

// Pins is snowflake/testdata/pins.tsv.
var Pins = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "pins.tsv")
}()

// Driver is the pin row of the account the driver's tapes were recorded on.
const Driver = "driver"

// Database is the database the tapes were recorded against. A test constructs
// its driver with it instead of reading a DSN, so a replay needs no
// environment.
const Database = "OMNI_RECORD"

// server is the tape server the driver's recordings are written to.
var server = &tape.Server{Pins: Pins, Live: live, Codec: Codec{}}

// Open returns t's connection: a replay of its tape, or, in a recording, the
// pinned account with every exchange written down.
func Open(t testing.TB) *sql.DB {
	t.Helper()
	return tape.Open(t, server, Driver)
}

// live connects to the account SNOWFLAKE_DSN names and proves it is the one the
// pin row records.
func live(t testing.TB, pin enginetest.Pin) driver.Connector {
	t.Helper()
	config := account(t)
	if config.Database != Database {
		t.Fatalf("testcontainer: SNOWFLAKE_DSN names the database %q, but the tapes are of %q", config.Database, Database)
	}
	connector := gosnowflake.NewConnector(gosnowflake.SnowflakeDriver{}, *config)
	db := sql.OpenDB(connector)
	defer func() { _ = db.Close() }()
	checkRelease(t, db, pin)
	return connector
}

// account reads SNOWFLAKE_DSN. It fails rather than skips when the variable is
// unset: a recording without an account must not record nothing and pass.
func account(t testing.TB) *gosnowflake.Config {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("SNOWFLAKE_DSN"))
	if dsn == "" {
		t.Fatalf("testcontainer: recording needs SNOWFLAKE_DSN, and OMNI_RECORD was set")
	}
	config, err := gosnowflake.ParseDSN(dsn)
	if err != nil {
		// The DSN holds the credential, and the client's error may quote it.
		t.Fatalf("testcontainer: SNOWFLAKE_DSN does not parse")
	}
	return config
}

// checkRelease fails t unless the account runs the release pin names.
func checkRelease(t testing.TB, db *sql.DB, pin enginetest.Pin) {
	t.Helper()
	var version string
	if err := db.QueryRow("SELECT CURRENT_VERSION()").Scan(&version); err != nil {
		t.Fatalf("testcontainer: SELECT CURRENT_VERSION(): %v", err)
	}
	if want := strings.TrimPrefix(pin.Image, "snowflake:"); version != want {
		t.Fatalf("testcontainer: the account runs Snowflake %s, but pins.tsv pins %q", version, pin.Image)
	}
	sum := sha256.Sum256([]byte(version))
	if got := "sha256:" + hex.EncodeToString(sum[:]); got != pin.Digest {
		t.Fatalf("testcontainer: SELECT CURRENT_VERSION() hashes to %s, but pins.tsv pins %s", got, pin.Digest)
	}
}

// Codec renders gosnowflake's *gosnowflake.SnowflakeError as its number, its
// SQLSTATE and its message, so a replayed test's errors.As finds the same type
// and the same text. The query ID is the account's own for each run, so it is
// left out.
type Codec struct{}

// EncodeError renders an error the account answered.
func (Codec) EncodeError(err error) (string, bool) {
	var se *gosnowflake.SnowflakeError
	if !errors.As(err, &se) {
		return "", false
	}
	message := se.Message
	if len(se.MessageArgs) > 0 {
		message = fmt.Sprintf(message, se.MessageArgs...)
	}
	return fmt.Sprintf("%06d (%s) %s", se.Number, se.SQLState, strconv.Quote(message)), true
}

// DecodeError rebuilds the error EncodeError rendered.
func (Codec) DecodeError(text string) error {
	number, rest, ok := strings.Cut(text, " (")
	state, quoted, found := strings.Cut(rest, ") ")
	code, err := strconv.Atoi(number)
	if !ok || !found || err != nil {
		return fmt.Errorf("tape: a Snowflake error %q", text)
	}
	message, err := strconv.Unquote(quoted)
	if err != nil {
		return fmt.Errorf("tape: a Snowflake error message %q", text)
	}
	return &gosnowflake.SnowflakeError{Number: code, SQLState: state, Message: message}
}

// standInLogin is what a tape holds where the account named the login.
const standInLogin = "OMNI_LOGIN"

// login matches the login a recording runs as.
var login = sync.OnceValue(func() *regexp.Regexp {
	user := ""
	if config, err := gosnowflake.ParseDSN(strings.TrimSpace(os.Getenv("SNOWFLAKE_DSN"))); err == nil {
		user = config.User
	}
	return loginPattern(user)
})

// loginPattern matches a login's name. The service user VERIFY.md creates is
// named like the database and is nobody's name, so it stays as it is.
func loginPattern(user string) *regexp.Regexp {
	if user == "" || strings.EqualFold(user, Database) {
		return regexp.MustCompile(standInLogin)
	}
	return regexp.MustCompile(`(?i)` + regexp.QuoteMeta(user) + `|` + standInLogin)
}

// MadeUp and StandIn make Codec a tape.Renamer: SHOW TASKS names the user who
// created a task, and a recording may run through a person's own login.
func (Codec) MadeUp() *regexp.Regexp { return login() }

// StandIn is the same name for every spelling of the one login.
func (Codec) StandIn(string, int) string { return standInLogin }
