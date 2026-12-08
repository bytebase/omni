// Package testcontainer is how pg's tests reach PostgreSQL: through a tape
// (enginetest/tape) that replays the pinned server's answers, or, in a
// recording (OMNI_RECORD=1), through the pinned server itself. That server is
// one testcontainer per pin role and test binary, started by the first test
// that records on it and removed by Terminate, which the package's TestMain
// calls.
package testcontainer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	tcpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/tape"
)

// Pins is pg/testdata/pins.tsv.
var Pins = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "pins.tsv")
}()

// Two of the pin roles in pins.tsv. Default (PostgreSQL 17) records the tapes
// of every test that names no other role; PG18 serves the other tests that ask
// PostgreSQL 18. The parser role is the release pg/parser's grammar is read
// from: it judges compat.tsv and records pg/parser's oracle tapes (ParserRole
// in pg/parser's tests). A compat suite is judged on the role it names
// (Judge).
const (
	Default = "default"
	PG18    = "pg18"
)

var server = &tape.Server{Pins: Pins, Live: live, Codec: Codec{}}

// Open returns t's connection to PostgreSQL: a replay of its tape, or the
// pinned server in a recording. Each call is a connection of its own, at
// session defaults, to the database of t's top-level test (Database). In a
// recording each top-level test starts on a server that holds nothing
// another test made: before its first connection the server's other
// databases and every role the image did not start with are dropped, and
// its database is created empty.
func Open(t testing.TB) *sql.DB {
	t.Helper()
	return tape.Open(t, server, Default)
}

// OpenRole is Open on the server of another pin row, such as PG18.
func OpenRole(t testing.TB, role string) *sql.DB {
	t.Helper()
	return tape.Open(t, server, role)
}

// OpenRoleNumberingOIDs is OpenRole for a test that reads OIDs as numbers,
// as a sync of system catalogs does to join them. A user object's OID
// (16384 and up) is the server's next free one when the object was made, so
// it differs with what the server made before; in a recording each such
// value of a result column of type oid becomes a stand-in, 2^32 plus the
// order in which the test first read that OID, the same in every
// connection of the test to that server. Stand-ins keep equality and are
// never sent back.
func OpenRoleNumberingOIDs(t testing.TB, role string) *sql.DB {
	t.Helper()
	s := &tape.Server{Pins: Pins, Codec: Codec{}, Live: func(t testing.TB, pin enginetest.Pin) driver.Connector {
		t.Helper()
		c := live(t, pin).(connector)
		c.oids = oidNumbering(enginetest.TopName(t.Name()), role)
		return c
	}}
	return tape.Open(t, s, role)
}

// firstUserOID is FirstNormalObjectId: the server numbers its own objects
// below it, the same in every run of an image.
const firstUserOID = 16384

// oidNumbers holds the stand-ins of each top-level test on each pin role.
// One server's numbering covers that role alone: the same object of the
// same corpus gets the same one on two pinned servers only while both
// counters start at the same place, and a server another test has created
// objects on does not, so a stand-in shared across roles would make a
// tape depend on what the run did before.
var oidNumbers = struct {
	sync.Mutex
	byServer map[string]*oids
}{byServer: map[string]*oids{}}

type oids struct {
	sync.Mutex
	standIn map[int64]int64
}

func oidNumbering(top, role string) *oids {
	oidNumbers.Lock()
	defer oidNumbers.Unlock()
	key := top + "\x00" + role
	o := oidNumbers.byServer[key]
	if o == nil {
		o = &oids{standIn: map[int64]int64{}}
		oidNumbers.byServer[key] = o
	}
	return o
}

func (o *oids) number(v int64) int64 {
	o.Lock()
	defer o.Unlock()
	n, ok := o.standIn[v]
	if !ok {
		n = 1<<32 + int64(len(o.standIn)) + 1
		o.standIn[v] = n
	}
	return n
}

// OpenDatabase is OpenRole on a database of the given name, for a test whose
// SQL names its database. A recording creates it empty on the test's first
// connection to it.
func OpenDatabase(t testing.TB, role, name string) *sql.DB {
	t.Helper()
	s := &tape.Server{Pins: Pins, Codec: Codec{}, Live: func(t testing.TB, pin enginetest.Pin) driver.Connector {
		t.Helper()
		return liveDatabase(t, pin, name)
	}}
	return tape.Open(t, s, role)
}

// OpenDatabaseNumberingOIDs is OpenDatabase for a test that reads OIDs as
// numbers: it gives the named database's connection OID stand-ins, as
// OpenRoleNumberingOIDs does for the role's own database, so a sync of its
// system catalogs records a reproducible tape.
func OpenDatabaseNumberingOIDs(t testing.TB, role, name string) *sql.DB {
	t.Helper()
	s := &tape.Server{Pins: Pins, Codec: Codec{}, Live: func(t testing.TB, pin enginetest.Pin) driver.Connector {
		t.Helper()
		c := liveDatabase(t, pin, name).(connector)
		c.oids = oidNumbering(enginetest.TopName(t.Name()), role)
		return c
	}}
	return tape.Open(t, s, role)
}

// OpenMissingDatabase returns t's connection to a database the pinned server
// does not have: the server refuses the connection, and a recording holds what it
// answered. name must be one no test creates; the emptying below drops every
// database the image did not start with and creates none.
func OpenMissingDatabase(t testing.TB, role, name string) *sql.DB {
	t.Helper()
	s := &tape.Server{Pins: Pins, Codec: Codec{}, Live: func(t testing.TB, pin enginetest.Pin) driver.Connector {
		t.Helper()
		return liveMissingDatabase(t, pin, name)
	}}
	return tape.Open(t, s, role)
}

// Reset runs fn on the default server before a test opens its connection,
// in a recording only: it puts what databases share (roles, tablespaces)
// into the state the test's tape starts from, so a replay needs nothing.
// fn's connection is to the database postgres, and is not recorded.
func Reset(t testing.TB, fn func(ctx context.Context, db *sql.DB) error) {
	t.Helper()
	ResetRole(t, Default, fn)
}

// ResetRole is Reset on the server of another pin row.
func ResetRole(t testing.TB, role string, fn func(ctx context.Context, db *sql.DB) error) {
	t.Helper()
	if !enginetest.Recording(t) {
		return
	}
	db := admin(t, role)
	defer db.Close()
	if err := fn(context.Background(), db); err != nil {
		t.Fatalf("reset PostgreSQL: %v", err)
	}
}

// Judge returns a connection to the server of pin itself, outside any tape,
// for the judge of compat.tsv, which runs only in a recording or
// verification: pin is the row of Pins the suite is recorded at, which
// compat.Check hands its judge. A statement sent with no arguments reaches
// the server as written, in one simple query.
func Judge(t testing.TB, pin enginetest.Pin) *sql.DB {
	t.Helper()
	if !enginetest.Recording(t) {
		t.Fatalf("testcontainer.Judge outside a recording: a replay reaches no server")
	}
	db := sql.OpenDB(stdlib.GetConnector(*started(t, pin).config("postgres")))
	t.Cleanup(func() { db.Close() })
	return db
}

// admin connects to the database postgres of the server in pin row role,
// starting the server on first use.
func admin(t testing.TB, role string) *sql.DB {
	t.Helper()
	pin, err := enginetest.LoadPin(Pins, role)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return sql.OpenDB(stdlib.GetConnector(*started(t, pin).config("postgres")))
}

// A instance is one pinned server this run started.
type instance struct {
	once      sync.Once
	pin       enginetest.Pin
	container testcontainers.Container
	base      *pgx.ConnConfig
	err       error

	roles       []string // the roles the image starts with
	tablespaces []string // the tablespaces the image starts with
	major       int      // the server's major version

	mu      sync.Mutex
	emptied map[string]bool // the top-level tests the server was emptied for
	created map[string]bool // each top-level test's databases, made for it
}

var shared = struct {
	sync.Mutex
	byRole map[string]*instance
}{byRole: map[string]*instance{}}

// started returns the server of pin, starting it on the first call.
func started(t testing.TB, pin enginetest.Pin) *instance {
	t.Helper()
	shared.Lock()
	in := shared.byRole[pin.Role]
	if in == nil {
		in = &instance{pin: pin, emptied: map[string]bool{}, created: map[string]bool{}}
		shared.byRole[pin.Role] = in
	}
	shared.Unlock()
	in.once.Do(func() { in.err = in.start(context.Background()) })
	if in.err != nil {
		t.Fatalf("start PostgreSQL (%s): %v", pin.Role, in.err)
	}
	if in.pin != pin {
		t.Fatalf("this run started PostgreSQL at %s, not %s", in.pin, pin)
	}
	return in
}

// live connects to the database of t's top-level test on the pinned server.
func live(t testing.TB, pin enginetest.Pin) driver.Connector {
	t.Helper()
	return liveDatabase(t, pin, Database(t))
}

// liveDatabase connects to the named database on the pinned server. On t's
// top-level test's first connection to the server it drops what other tests
// made, and on its first connection to the database it creates it empty.
func liveDatabase(t testing.TB, pin enginetest.Pin, name string) driver.Connector {
	t.Helper()
	in := started(t, pin)
	top := enginetest.TopName(t.Name())
	in.mu.Lock()
	defer in.mu.Unlock()
	if !in.emptied[top] || !in.created[top+"\x00"+name] {
		db := sql.OpenDB(stdlib.GetConnector(*in.config("postgres")))
		defer db.Close()
		var stmts []string
		if !in.emptied[top] {
			stmts = in.emptying(t, db)
			in.emptied[top] = true
		}
		stmts = append(stmts, in.dropDatabase(name, "IF EXISTS ")...)
		stmts = append(stmts, "CREATE DATABASE "+quote(name))
		for _, stmt := range stmts {
			if _, err := db.ExecContext(context.Background(), stmt); err != nil {
				t.Fatalf("%s: %v", stmt, err)
			}
		}
		in.created[top+"\x00"+name] = true
	}
	return connector{Connector: stdlib.GetConnector(*in.config(name))}
}

// liveMissingDatabase is liveDatabase without the database's creation: it
// empties the server as a test's first connection does, then connects to a name
// the emptying has left absent.
func liveMissingDatabase(t testing.TB, pin enginetest.Pin, name string) driver.Connector {
	t.Helper()
	in := started(t, pin)
	in.empty(t)
	return connector{Connector: stdlib.GetConnector(*in.config(name))}
}

// empty drops what other tests made, on t's top-level test's first
// connection to the server.
func (in *instance) empty(t testing.TB) {
	t.Helper()
	top := enginetest.TopName(t.Name())
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.emptied[top] {
		return
	}
	db := sql.OpenDB(stdlib.GetConnector(*in.config("postgres")))
	defer db.Close()
	for _, stmt := range in.emptying(t, db) {
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	in.emptied[top] = true
}

// emptying returns the statements that drop every database, tablespace and
// role the image did not start with: what a test before this one made, which
// an object of the server rather than of a database would let this test see.
func (in *instance) emptying(t testing.TB, db *sql.DB) []string {
	t.Helper()
	var stmts []string
	for _, d := range names(t, db, "SELECT datname FROM pg_database WHERE datname NOT IN ('postgres', 'template0', 'template1') ORDER BY 1") {
		stmts = append(stmts, in.dropDatabase(d, "")...)
	}
	for _, t := range names(t, db, "SELECT spcname FROM pg_tablespace ORDER BY 1") {
		if !slices.Contains(in.tablespaces, t) {
			stmts = append(stmts, "DROP TABLESPACE "+quote(t))
		}
	}
	for _, r := range names(t, db, "SELECT rolname FROM pg_roles ORDER BY 1") {
		if !slices.Contains(in.roles, r) {
			stmts = append(stmts, "DROP ROLE "+quote(r))
		}
	}
	return stmts
}

// dropDatabase returns the statements that drop a database its sessions
// still hold. PostgreSQL 12, which has no DROP DATABASE ... WITH (FORCE),
// ends the sessions first.
func (in *instance) dropDatabase(name, ifExists string) []string {
	if in.major >= 13 {
		return []string{"DROP DATABASE " + ifExists + quote(name) + " WITH (FORCE)"}
	}
	return []string{
		"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '" + strings.ReplaceAll(name, "'", "''") + "' AND pid <> pg_backend_pid()",
		"DROP DATABASE " + ifExists + quote(name),
	}
}

// names reads a query's one column of names.
func names(t testing.TB, db *sql.DB, q string) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), q)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return out
}

// quote writes a name as a quoted identifier.
func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// Database is the name of the database Open connects t to: one per
// top-level test, named for it, so that a test reads the same
// current_database() in every recording. PostgreSQL keeps 63 bytes of a
// name, so a long test name ends in a hash of the whole.
func Database(t testing.TB) string {
	top := strings.ToLower(enginetest.TopName(t.Name()))
	name := "omni_" + notNameChars.ReplaceAllString(top, "_")
	if len(name) > 63 {
		sum := sha256.Sum256([]byte(top))
		name = name[:54] + "_" + hex.EncodeToString(sum[:4])
	}
	return name
}

var notNameChars = regexp.MustCompile(`[^a-z0-9_]`)

// statementTimeout fails a statement that hangs, and with it its test and
// not the run.
const statementTimeout = "30s"

// config returns the connection settings for one database. Arguments are
// inlined (the simple protocol), since a tape holds each statement with its
// arguments and no prepared statement.
func (in *instance) config(database string) *pgx.ConnConfig {
	cfg := in.base.Copy()
	cfg.Database = database
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.RuntimeParams["statement_timeout"] = statementTimeout
	return cfg
}

func (in *instance) start(ctx context.Context) (err error) {
	// testcontainers-go panics from MustExtractDockerHost when the Docker
	// socket is reachable but access is denied, and a test must report that
	// rather than crash the binary.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("docker provider panic: %v", r)
		}
	}()
	c, err := tcpg.Run(ctx, in.pin.ImageRef(),
		tcpg.WithDatabase("postgres"),
		tcpg.WithUsername("postgres"),
		tcpg.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute)),
	)
	if c != nil {
		in.container = c
	}
	if err != nil {
		return err
	}
	if err := CheckDigest(ctx, c, in.pin.Digest); err != nil {
		return err
	}
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return err
	}
	if in.base, err = pgx.ParseConfig(dsn); err != nil {
		return err
	}
	db := sql.OpenDB(stdlib.GetConnector(*in.config("postgres")))
	defer db.Close()
	var version string
	if err := db.QueryRowContext(ctx, "SHOW server_version").Scan(&version); err != nil {
		return fmt.Errorf("PostgreSQL does not answer: %w", err)
	}
	if want := Version(in.pin.Tag); version != want {
		return fmt.Errorf("the server reports %q, but pins.tsv pins PostgreSQL %s (%s)", version, want, in.pin.Tag)
	}
	major, _, _ := strings.Cut(version, ".")
	if in.major, err = strconv.Atoi(major); err != nil {
		return fmt.Errorf("the server reports version %q: %w", version, err)
	}
	rows, err := db.QueryContext(ctx, "SELECT rolname FROM pg_roles ORDER BY 1")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return err
		}
		in.roles = append(in.roles, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	tablespaces, err := db.QueryContext(ctx, "SELECT spcname FROM pg_tablespace ORDER BY 1")
	if err != nil {
		return err
	}
	defer tablespaces.Close()
	for tablespaces.Next() {
		var t string
		if err := tablespaces.Scan(&t); err != nil {
			return err
		}
		in.tablespaces = append(in.tablespaces, t)
	}
	return tablespaces.Err()
}

// Version is the server_version of a source tag: 17.12 for REL_17_12.
func Version(tag string) string {
	return strings.ReplaceAll(strings.TrimPrefix(tag, "REL_"), "_", ".")
}

// ServerVersion is the server_version of the server in pin row role, 18.7 for
// pg18, read from pins.tsv: a test passes the version on as Bytebase passes the
// one it synced, with no exchange on its tape.
func ServerVersion(t testing.TB, role string) string {
	t.Helper()
	pin, err := enginetest.LoadPin(Pins, role)
	if err != nil {
		t.Fatal(err)
	}
	return Version(pin.Tag)
}

// Terminate removes every server this run started.
func Terminate() {
	shared.Lock()
	defer shared.Unlock()
	for _, in := range shared.byRole {
		if in.container != nil {
			_ = testcontainers.TerminateContainer(in.container)
		}
	}
}

// CheckDigest proves the container runs the pinned image. The pull names
// image@digest, so a moved tag cannot select another image; this check reads
// what the daemon actually started, which is where the recorded answers came
// from.
func CheckDigest(ctx context.Context, c testcontainers.Container, digest string) error {
	info, err := c.Inspect(ctx)
	if err != nil {
		return fmt.Errorf("inspect the PostgreSQL container: %w", err)
	}
	cli, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return fmt.Errorf("docker client: %w", err)
	}
	defer cli.Close()
	img, err := cli.ImageInspect(ctx, info.Image)
	if err != nil {
		return fmt.Errorf("inspect the PostgreSQL image: %w", err)
	}
	for _, d := range img.RepoDigests {
		if strings.HasSuffix(d, "@"+digest) {
			return nil
		}
	}
	return fmt.Errorf("the PostgreSQL container runs an image with digests %v, but pins.tsv pins %s", img.RepoDigests, digest)
}

// connector is pgx's, with one change to what its rows report: see rows.
type connector struct {
	driver.Connector
	oids *oids // nil unless the test asked for OID stand-ins
}

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	dc, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return conn{dc, c.oids}, nil
}

// conn passes the tape what it calls on a connection, and wraps the rows.
type conn struct {
	driver.Conn
	oids *oids
}

func (c conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func (c conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	r, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil {
		return nil, err
	}
	return rows{Rows: r, oids: c.oids}, nil
}

func (c conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
}

func (c conn) Ping(ctx context.Context) error { return c.Conn.(driver.Pinger).Ping(ctx) }

func (c conn) ResetSession(ctx context.Context) error {
	return c.Conn.(driver.SessionResetter).ResetSession(ctx)
}

// rows names a column's type as pgx does, except a type pgx does not know:
// pgx names that by its OID, which is the server's next free one when the
// type was made, and so differs from run to run. A tape holds - for it.
// With oids set it also replaces user OIDs (see OpenRoleNumberingOIDs).
type rows struct {
	driver.Rows
	oids *oids
}

func (r rows) Next(dest []driver.Value) error {
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	if r.oids == nil {
		return nil
	}
	typed := r.Rows.(driver.RowsColumnTypeDatabaseTypeName)
	for i, v := range dest {
		if n, ok := v.(int64); ok && n >= firstUserOID && typed.ColumnTypeDatabaseTypeName(i) == "OID" {
			dest[i] = r.oids.number(n)
		}
	}
	return nil
}

func (r rows) ColumnTypeDatabaseTypeName(i int) string {
	name := r.Rows.(driver.RowsColumnTypeDatabaseTypeName).ColumnTypeDatabaseTypeName(i)
	if _, err := strconv.ParseUint(name, 10, 32); err == nil {
		return "-"
	}
	return name
}

func (r rows) HasNextResultSet() bool {
	if n, ok := r.Rows.(driver.RowsNextResultSet); ok {
		return n.HasNextResultSet()
	}
	return false
}

func (r rows) NextResultSet() error {
	if n, ok := r.Rows.(driver.RowsNextResultSet); ok {
		return n.NextResultSet()
	}
	return errors.New("no next result set")
}

// An object's OID is the server's next free one when it was made, so it
// differs with everything the server made before: a test recorded alone gets
// other OIDs than the same test in a run of its package. A test that needs
// one reads it as text, 'oid:' || c.oid, and Codec, a tape.Renamer, gives
// each OID a test reads a stand-in, oid:0 and a number, which the server
// never writes. A request that sends the stand-in back, as
// substr($1, 5)::oid, reaches the server with the OID it stands for.
var madeUpOID = regexp.MustCompile(`\boid:[0-9]+\b`)

// catalogOID matches an OID in the detail of an error on a system catalog.
var catalogOID = regexp.MustCompile(`\b[0-9]{5,}\b`)

// MadeUp matches an OID read as text.
func (Codec) MadeUp() *regexp.Regexp { return madeUpOID }

// StandIn is the nth OID's stand-in: no OID's text starts with a 0.
func (Codec) StandIn(_ string, n int) string { return fmt.Sprintf("oid:0%d", n) }

// Codec renders pgx's *pgconn.PgError as its SQLSTATE and message on one
// line, then a line for each other field the server sent:
//
//	42601 syntax error at or near "FROM"
//	position: 8
//
// A line break inside a field is written \n, and a backslash \\. The
// source file, line and routine the server names are left out: they say
// where in PostgreSQL's code the error was raised, and move with a patch
// release that changes nothing a test reads.
type Codec struct{}

// errorFields are the fields a tape holds after the first line, in order.
var errorFields = []struct {
	name string
	get  func(*pgconn.PgError) *string
}{
	{"severity", func(e *pgconn.PgError) *string { return &e.Severity }},
	{"detail", func(e *pgconn.PgError) *string { return &e.Detail }},
	{"hint", func(e *pgconn.PgError) *string { return &e.Hint }},
	{"internal query", func(e *pgconn.PgError) *string { return &e.InternalQuery }},
	{"where", func(e *pgconn.PgError) *string { return &e.Where }},
	{"schema", func(e *pgconn.PgError) *string { return &e.SchemaName }},
	{"table", func(e *pgconn.PgError) *string { return &e.TableName }},
	{"column", func(e *pgconn.PgError) *string { return &e.ColumnName }},
	{"data type", func(e *pgconn.PgError) *string { return &e.DataTypeName }},
	{"constraint", func(e *pgconn.PgError) *string { return &e.ConstraintName }},
}

// plainSeverity is the severity of nearly every error, which a tape leaves
// out.
const plainSeverity = "ERROR"

var (
	escaper   = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`)
	unescaper = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r")
)

func (Codec) EncodeError(err error) (string, bool) {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return "", false
	}
	if pe.SchemaName == "pg_catalog" {
		// A violation of a system catalog's key quotes the OIDs in it
		// (Key (enumtypid, enumlabel)=(52831, a)), which differ from run to
		// run; see madeUpOID. User objects' OIDs have five digits or more.
		c := *pe
		c.Detail = catalogOID.ReplaceAllString(c.Detail, "…")
		pe = &c
	}
	var b strings.Builder
	b.WriteString(pe.Code + " " + escaper.Replace(pe.Message))
	if pe.Position != 0 {
		fmt.Fprintf(&b, "\nposition: %d", pe.Position)
	}
	if pe.InternalPosition != 0 {
		fmt.Fprintf(&b, "\ninternal position: %d", pe.InternalPosition)
	}
	for _, f := range errorFields {
		v := *f.get(pe)
		if v == "" || f.name == "severity" && v == plainSeverity {
			continue
		}
		b.WriteString("\n" + f.name + ": " + escaper.Replace(v))
	}
	return b.String(), true
}

func (Codec) DecodeError(text string) error {
	lines := strings.Split(text, "\n")
	code, message, ok := strings.Cut(lines[0], " ")
	if !ok || len(code) != 5 {
		return fmt.Errorf("tape: a PostgreSQL error %q", text)
	}
	pe := &pgconn.PgError{Severity: plainSeverity, Code: code, Message: unescaper.Replace(message)}
fields:
	for _, line := range lines[1:] {
		name, v, ok := strings.Cut(line, ": ")
		if !ok {
			return fmt.Errorf("tape: a PostgreSQL error field %q", line)
		}
		switch name {
		case "position", "internal position":
			n, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				return fmt.Errorf("tape: a PostgreSQL error field %q", line)
			}
			if name == "position" {
				pe.Position = int32(n)
			} else {
				pe.InternalPosition = int32(n)
			}
			continue
		}
		for _, f := range errorFields {
			if f.name == name {
				*f.get(pe) = unescaper.Replace(v)
				continue fields
			}
		}
		return fmt.Errorf("tape: a PostgreSQL error field %q", line)
	}
	pe.SeverityUnlocalized = pe.Severity
	return pe
}
