package ddlcorpus

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-sql/sqlexp"
	gomssql "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
	"github.com/bytebase/omni/mssql/parser"
)

// Options are how a recording of a SQL Server target runs.
type Options struct {
	ddlcorpus.Options
	// MemoryMB is the limit of each container, one a run.
	MemoryMB int
	// CheckEvery is how many cases run between two checks that a reset left
	// the fixture as it was built.
	CheckEvery int
	// Autocommit runs every case outside a transaction, for a trial that asks
	// which cases answer otherwise there.
	Autocommit bool
	// Base, where set, gets the rows of the server's base tables each case
	// changed, for a trial that asks whether the readout misses any. The
	// cases then run on the administrator's connection, which reads them and
	// of which a server has one.
	Base func(id string, changed []string)
}

// Record records a target (ddlcorpus.Record) on servers of pin.
func Record(ctx context.Context, c *ddlcorpus.Corpus, pin enginetest.Pin, t ddlcorpus.Target, opts Options) (*ddlcorpus.Recording, error) {
	collation, err := Collation(t.Profile)
	if err != nil {
		return nil, err
	}
	other, err := os.ReadFile(c.Dir + "/other.sql")
	if err != nil {
		return nil, err
	}
	e := &engine{corpus: c, pin: pin, target: t, collation: collation, other: string(other), opts: opts, hosts: map[ddlcorpus.Run]*host{}}
	defer e.close()
	rec, err := ddlcorpus.Record(ctx, c, t, e, opts.Options)
	if err != nil {
		return nil, err
	}
	rec.Pin = pin
	return rec, nil
}

// An engine is what recording one target asks of SQL Server. Each run has one
// container, which holds a database for each worker.
type engine struct {
	corpus    *ddlcorpus.Corpus
	pin       enginetest.Pin
	target    ddlcorpus.Target
	collation string
	other     string // the script of the database the workers share
	opts      Options

	mu    sync.Mutex
	hosts map[ddlcorpus.Run]*host
}

// A host is the container of a run.
type host struct {
	once sync.Once
	srv  *testcontainer.Fresh
	err  error
}

// DatabaseName is what cases call the database they run in, whose name differs
// from worker to worker. The workers' names have its length, so that nothing
// a name's length decides differs with them.
const DatabaseName = "ddl_self"

func databaseName(i int) string { return fmt.Sprintf("ddl_%04d", i) }

func (e *engine) host(ctx context.Context, run ddlcorpus.Run) (*testcontainer.Fresh, error) {
	e.mu.Lock()
	h := e.hosts[run]
	if h == nil {
		h = &host{}
		e.hosts[run] = h
	}
	e.mu.Unlock()
	h.once.Do(func() {
		if h.srv, h.err = testcontainer.StartFresh(ctx, e.pin, testcontainer.FreshOptions{MemoryMB: e.opts.MemoryMB, Admin: e.opts.Base != nil}); h.err != nil {
			return
		}
		h.err = func() error {
			master, err := newSession(ctx, h.srv, "master", "")
			if err != nil {
				return err
			}
			defer master.close()
			if err := master.run(ctx, "CREATE DATABASE other COLLATE "+e.collation); err != nil {
				return err
			}
			other, err := newSession(ctx, h.srv, "other", "")
			if err != nil {
				return err
			}
			defer other.close()
			return other.script(ctx, e.other)
		}()
	})
	return h.srv, h.err
}

func (e *engine) close() {
	for run, h := range e.hosts {
		if h.srv == nil {
			continue
		}
		if e.opts.Log != nil {
			if m, err := h.srv.MemoryPeak(context.Background()); err == nil {
				e.opts.Log("%s: run %d's container: memory.peak and events: %s", e.target, run+1, strings.Join(strings.Fields(m), " "))
			}
		}
		h.srv.Terminate()
	}
}

func (e *engine) Start(ctx context.Context, run ddlcorpus.Run, i int) (ddlcorpus.Server, error) {
	srv, err := e.host(ctx, run)
	if err != nil {
		return nil, err
	}
	s := &server{engine: e, srv: srv, name: databaseName(i)}
	if err := s.build(ctx); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (e *engine) Objects(baseline *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	return objectsOf(baseline)
}

func (e *engine) CheckEvery() int { return max(e.opts.CheckEvery, 1) }

// A server is a database of a SQL Server that cases run in, one at a time.
type server struct {
	engine *engine
	srv    *testcontainer.Fresh
	name   string

	baseline *ddlcorpus.Snapshot // the fixture, as the first readout read it
	numbers  map[string]int      // the numbers that readout gave to names the server made
	options  map[string]string   // the database's options, as built

	conn    *session // the session of the case
	g       ddlcorpus.Generated
	mode    mode
	dirty   bool // the case left what a rollback does not undo
	altered bool // a setup altered the database's options, or the case did
	kept    bool // batches of the setup ran in no transaction, or in one before the statement's
	undone  bool // the refusal ended the transaction, and with it the setup
	last    *ddlcorpus.Snapshot
	setUp   *ddlcorpus.Snapshot // the readout after the setup
	base    map[string]raw      // the base tables before the statement (Options.Base)
	setups  []string            // the case's setups that ran, and its statement, for again
	stmt    string
}

// A mode is how the open case runs.
type mode int

const (
	notBegun mode = iota // nothing of it has run but what the setup holds of outsideOnly
	inside               // in a transaction, which Reset rolls back
	outside              // outside one
)

// build creates the database, its fixture and the snapshot of it that a reset
// goes back to where a rollback does not do.
func (s *server) build(ctx context.Context) error {
	master, err := newSession(ctx, s.srv, "master", "")
	if err != nil {
		return err
	}
	defer master.close()
	for _, stmt := range []string{
		"IF DB_ID('" + s.name + "_ss') IS NOT NULL DROP DATABASE " + s.name + "_ss",
		"IF DB_ID('" + s.name + "') IS NOT NULL BEGIN ALTER DATABASE " + s.name + " SET SINGLE_USER WITH ROLLBACK IMMEDIATE; DROP DATABASE " + s.name + " END",
		"CREATE DATABASE " + s.name + " COLLATE " + s.engine.collation,
		// Statistics the server makes by itself, to compare a column, stay
		// after a rollback, and so does what the Query Store writes.
		"ALTER DATABASE " + s.name + " SET AUTO_CREATE_STATISTICS OFF",
		"ALTER DATABASE " + s.name + " SET QUERY_STORE = OFF",
	} {
		if err := master.run(ctx, stmt); err != nil {
			return err
		}
	}
	db, err := newSession(ctx, s.srv, s.name, s.name)
	if err != nil {
		return err
	}
	defer db.close()
	for _, f := range ddlcorpus.FixtureFor(s.engine.corpus.Fixture, s.engine.target.Release) {
		if err := db.script(ctx, f.Text); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	if s.options, err = db.options(ctx); err != nil {
		return err
	}
	s.baseline, s.dirty = nil, false
	return master.run(ctx, "CREATE DATABASE "+s.name+"_ss ON (NAME = "+s.name+", FILENAME = '/var/opt/mssql/data/"+s.name+".ss') AS SNAPSHOT OF "+s.name)
}

func (s *server) Close() {
	if s.conn != nil {
		s.conn.close()
		s.conn = nil
	}
}

// Restart builds the database again: a case ruins no more than that, and a
// server that died stops the recording.
func (s *server) Restart(ctx context.Context) (ddlcorpus.Server, error) {
	s.Close()
	n := &server{engine: s.engine, srv: s.srv, name: s.name}
	return n, n.build(ctx)
}

// Reset undoes the case before: its transaction is rolled back and, where it
// left what a rollback does not undo, the database goes back to its snapshot.
func (s *server) Reset(ctx context.Context) error {
	if s.conn != nil {
		if s.mode == inside && !s.conn.lost {
			if err := s.conn.run(ctx, "IF @@TRANCOUNT > 0 ROLLBACK"); err != nil {
				return err
			}
		}
		s.conn.close()
		s.conn = nil
	}
	if s.mode == outside && s.last != nil && s.baseline != nil {
		delta, err := ddlcorpus.Delta(s.baseline, s.last)
		s.dirty = s.dirty || err != nil || len(delta) > 0
	}
	if s.dirty {
		master, err := newSession(ctx, s.srv, "master", "")
		if err != nil {
			return err
		}
		defer master.close()
		for _, stmt := range []string{
			"ALTER DATABASE " + s.name + " SET SINGLE_USER WITH ROLLBACK IMMEDIATE",
			"RESTORE DATABASE " + s.name + " FROM DATABASE_SNAPSHOT = '" + s.name + "_ss'",
			"ALTER DATABASE " + s.name + " SET MULTI_USER",
		} {
			if err := master.run(ctx, stmt); err != nil {
				return err
			}
		}
	}
	var err error
	if s.conn, err = s.newCase(ctx); err != nil {
		return err
	}
	if s.altered {
		if err := s.conn.restoreOptions(ctx, s.options); err != nil {
			return err
		}
	}
	s.mode, s.dirty, s.altered, s.kept, s.undone, s.last = notBegun, false, false, false, false, nil
	s.setups, s.stmt, s.setUp = nil, "", nil
	return nil
}

// deadlocks is how many times a case may be a deadlock's victim.
const deadlocks = 3

// victim reports whether the server ended what ran to break a deadlock with
// another session, its own background work among them, which says nothing of
// the case.
func victim(err error) bool {
	var e *serverError
	return errors.As(err, &e) && e.number == 1205
}

// again runs the case again up to where a deadlock ended its transaction.
// What runs outside one is still there.
func (s *server) again(ctx context.Context) error {
	if s.mode != inside {
		return nil
	}
	return s.replay(ctx)
}

// replay runs what the case has run on the fixture anew. The readout of its
// setup stays the one its statement is compared with, so what that holds of
// ids is read again: the setup's objects have others now.
func (s *server) replay(ctx context.Context) error {
	setups, stmt, before := s.setups, s.stmt, s.setUp
	if err := s.Reset(ctx); err != nil {
		return err
	}
	for _, x := range setups {
		if err := s.Setup(ctx, x); err != nil {
			return err
		}
	}
	if before != nil {
		now, err := s.conn.readout(ctx, false, waiting...)
		if err != nil {
			return err
		}
		for rel, rows := range now.Rows {
			for key, row := range rows {
				if was := before.Rows[rel][key]; was != nil {
					was.Facts = row.Facts
				}
			}
		}
		s.setUp = before
	}
	if stmt == "" {
		return nil
	}
	return s.Execute(ctx, stmt, &ddlcorpus.Answer{})
}

func (s *server) session(ctx context.Context) (*session, error) {
	if s.conn != nil && !s.conn.lost {
		return s.conn, nil
	}
	if s.conn != nil {
		s.conn.close()
	}
	var err error
	s.conn, err = s.newCase(ctx)
	return s.conn, err
}

// newCase opens the session a case runs in.
func (s *server) newCase(ctx context.Context) (*session, error) {
	connector := s.srv.Connector
	if s.engine.opts.Base != nil {
		connector = s.srv.AdminConnector
	}
	c, err := openSession(ctx, connector, s.name, s.name)
	if err == nil && s.baseline != nil {
		c.numbers = maps.Clone(s.numbers)
	}
	return c, err
}

// Facts reads what a rollback does not put back: the last value an identity
// column or a sequence gave.
func (s *server) Facts(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	c, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	return c.readout(ctx, true)
}

// Begin names the case. The session is the one Reset opened, and its
// transaction starts after the last batch of the setup that a transaction
// refuses.
func (s *server) Begin(_ context.Context, g ddlcorpus.Generated) error {
	s.g = g
	return nil
}

func (s *server) begin(ctx context.Context) error {
	if s.mode != notBegun {
		return nil
	}
	if s.g.Mode == autocommit || s.engine.opts.Autocommit {
		s.mode = outside
		return nil
	}
	s.mode = inside
	return s.conn.run(ctx, "BEGIN TRANSACTION")
}

func (s *server) Setup(ctx context.Context, stmt string) error {
	err := s.setup(ctx, stmt)
	for try := 0; try < deadlocks && victim(err); try++ {
		if err = s.again(ctx); err == nil {
			err = s.setup(ctx, stmt)
		}
	}
	if err == nil {
		s.setups = append(s.setups, stmt)
	}
	return err
}

func (s *server) setup(ctx context.Context, stmt string) error {
	ws := words(stmt)
	if s.mode == notBegun && slices.ContainsFunc(s.g.Setup[min(len(s.setups), len(s.g.Setup)):], outsideOnly) {
		if isAlterDatabase(ws) {
			s.altered = true
		} else {
			s.dirty, s.kept = true, true
		}
		return s.conn.run(ctx, stmt)
	}
	if err := s.begin(ctx); err != nil {
		return err
	}
	s.dirty = s.dirty || s.mode == outside || updatesStatistics(ws)
	return s.conn.run(ctx, stmt)
}

// Execute runs the case's batch: every message and error in order, then
// whether its transaction is still open.
func (s *server) Execute(ctx context.Context, stmt string, a *ddlcorpus.Answer) error {
	if err := s.begin(ctx); err != nil {
		return err
	}
	if s.engine.opts.Base != nil {
		var err error
		if s.base, err = s.conn.baseRead(ctx); err != nil {
			return err
		}
	}
	for try := 0; ; try++ {
		did := *a
		if err := s.conn.execute(ctx, stmt, &did); err != nil {
			return err
		}
		if did.Code != "1205" {
			*a = did
			break
		}
		if try == deadlocks {
			return fmt.Errorf("%s: a deadlock's victim %d times", clip(stmt), try+1)
		}
		if err := s.again(ctx); err != nil {
			return err
		}
		if err := s.begin(ctx); err != nil {
			return err
		}
	}
	s.stmt = stmt
	ws := words(stmt)
	if slices.Contains(ws, "ONLINE") || slices.Contains(ws, "RESUMABLE") {
		// The server clears the allocations of an online operation later, and
		// refuses the next change of the table until then (689), after a
		// rollback too.
		s.dirty = true
	}
	if updatesStatistics(ws) {
		// A rollback leaves the options it gave the statistics.
		s.dirty = true
	}
	if isAlterDatabase(ws) {
		s.altered = true
	}
	if s.mode != inside {
		// What ran stays, rows that no readout shows among it.
		s.dirty = s.dirty || a.Code == "" || severalStatements(stmt)
		return nil
	}
	if s.conn.lost {
		a.Ended, s.undone = true, true
		return nil
	}
	n, err := s.conn.scalar(ctx, "SELECT @@TRANCOUNT")
	if err != nil {
		return err
	}
	a.Ended = n == "0"
	s.undone = a.Ended
	return nil
}

// End leaves the transaction open for the last readout. Reset ends it.
func (s *server) End() {}

func (s *server) Read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	snap, err := s.read(ctx)
	for try := 0; try < deadlocks && victim(err); try++ {
		if err = s.again(ctx); err != nil {
			break
		}
		// The other session may be the server's own, which the readout waits
		// for and which waits for the case: sys.selective_xml_index_paths
		// reads that way where the case has created or altered such an index.
		// So the readout goes outside the transaction.
		kept := s.mode == inside && !s.undone
		if kept {
			if err = s.conn.run(ctx, "COMMIT"); err != nil {
				break
			}
			s.mode, s.dirty = outside, true
		}
		snap, err = s.read(ctx)
		if kept && err == nil && s.stmt == "" {
			// That was the setup. The statement finds it in its own
			// transaction, as ever.
			s.setUp = snap
			err = s.replay(ctx)
		}
	}
	if err == nil && len(s.setups) > 0 && s.stmt == "" {
		s.setUp = snap
	}
	return snap, err
}

func (s *server) read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	c, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	if s.undone && s.kept {
		// The setup went with the transaction, and so goes what ran before it.
		if err := s.Reset(ctx); err != nil {
			return nil, err
		}
		c = s.conn
	}
	if err := s.letGo(ctx, c); err != nil {
		return nil, err
	}
	snap, err := c.readout(ctx, false)
	if err != nil {
		return nil, err
	}
	if s.baseline == nil {
		s.baseline, s.numbers = snap, maps.Clone(c.numbers)
	}
	if s.undone && s.altered {
		// What the case changed is told from the fixture, since the setup
		// went with the transaction. Its ALTER DATABASE ran before that and
		// stays, which is no change of the statement's.
		snap.Rows["databases"] = s.baseline.Rows["databases"]
	}
	s.last = snap
	if s.base != nil {
		after, err := c.baseRead(ctx)
		if err != nil {
			return nil, err
		}
		s.engine.opts.Base(s.g.ID, baseDelta(s.base, after))
		s.base = nil
	}
	return snap, nil
}

// letGo commits the case's transaction where the readout could not be read in
// it, and opens another. From 2025, sys.json_index_paths reads the table of
// each JSON index in a transaction of its own, which waits for the case's when
// that has altered the table: the session is in a deadlock with itself, and
// its victim each time.
func (s *server) letGo(ctx context.Context, c *session) error {
	if s.mode != inside || s.undone || s.baseline == nil || len(s.baseline.Rows["json_index_paths"]) == 0 {
		return nil
	}
	n, err := c.scalar(ctx, `SELECT COUNT(*) FROM sys.dm_tran_locks l JOIN sys.json_indexes i ON i.object_id = l.resource_associated_entity_id
		WHERE l.request_session_id = @@SPID AND l.resource_database_id = DB_ID() AND l.resource_type = 'OBJECT' AND l.request_mode = 'Sch-M'`)
	if err != nil || n == "0" {
		return err
	}
	return s.commit(ctx, c)
}

// commit keeps what the case did so far and goes on in another transaction.
// The catalog reads the same.
func (s *server) commit(ctx context.Context, c *session) error {
	s.dirty, s.kept = true, s.kept || s.stmt == ""
	return c.run(ctx, "COMMIT; BEGIN TRANSACTION")
}

// Crashed is why the server died by itself. A container the kernel killed at
// its memory limit is no answer of the case, and stops the recording.
func (s *server) Crashed() *ddlcorpus.Death {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	time.Sleep(time.Second)
	x, err := s.srv.Exited(ctx)
	if err != nil || x == nil || x.OOMKilled {
		return nil
	}
	if m := fatal.FindString(x.Log); m != "" {
		return &ddlcorpus.Death{What: m}
	}
	return nil
}

// fatal is what the server's log holds when it died by itself.
var fatal = regexp.MustCompile(`(?i)this program has encountered a fatal error|signal: SIG[A-Z]+|assertion[^\n]*`)

// A session is a connection of its own to a database of a server.
type session struct {
	db    *sql.DB
	conn  *sql.Conn
	self  string          // the database's own name, written DatabaseName in the cases and the answers
	lost  bool            // the server closed it: an error of level 20 or more
	views map[string]bool // the catalog views the release has, once read
	// numbers are what its readouts numbered names the server made with.
	numbers map[string]int
}

func newSession(ctx context.Context, srv *testcontainer.Fresh, database, self string) (*session, error) {
	return openSession(ctx, srv.Connector, database, self)
}

func openSession(ctx context.Context, connector func(string) (*gomssql.Connector, error), database, self string) (*session, error) {
	c, err := connector(database)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(c)
	var conn *sql.Conn
	// A database that just left single-user mode refuses a login for a moment.
	for range 20 {
		if conn, err = db.Conn(ctx); err == nil {
			return &session{db: db, conn: conn, self: self, numbers: map[string]int{}}, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	db.Close()
	return nil, fmt.Errorf("connect to %s: %w", database, err)
}

func (c *session) close() {
	_ = c.conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = c.conn.Close()
	_ = c.db.Close()
}

// out writes a case's text for the server, and in writes the server's for an
// answer.
func (c *session) out(sql string) string {
	if c.self == "" {
		return sql
	}
	return strings.ReplaceAll(sql, DatabaseName, c.self)
}

func (c *session) in(text string) string {
	if c.self == "" {
		return text
	}
	return strings.ReplaceAll(text, c.self, DatabaseName)
}

// A message is an error or a notice the server sent for a batch, or a count
// of rows.
type message struct {
	number int32
	state  uint8
	class  uint8
	text   string
	rows   int64
	kind   messageKind
}

type messageKind int

const (
	errorMessage messageKind = iota
	noticeMessage
	rowsMessage
)

// batch runs a batch and returns what the server sent for it, in order, with
// each row to each, by the number of its result set. args make it a call of
// sp_executesql, whose session settings end with it.
func (c *session) batch(ctx context.Context, text string, each func(set int, cols []string, vals []any) error, args ...any) ([]message, error) {
	var out []message
	rm := &sqlexp.ReturnMessage{}
	// go-mssqldb sends a text that looks like a procedure's name as a call of
	// it; a final newline keeps it a batch.
	rows, err := c.conn.QueryContext(ctx, c.out(text)+"\n", append([]any{rm}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := 0
	for {
		switch m := rm.Message(ctx).(type) {
		case sqlexp.MsgNotice:
			e, ok := m.Message.(gomssql.Error)
			if !ok {
				return nil, fmt.Errorf("a notice of type %T", m.Message)
			}
			out = append(out, message{kind: noticeMessage, number: e.Number, state: e.State, class: e.Class, text: c.in(e.Message)})
		case sqlexp.MsgError:
			var e gomssql.Error
			if !errors.As(m.Error, &e) {
				return out, m.Error
			}
			out = append(out, message{kind: errorMessage, number: e.Number, state: e.State, class: e.Class, text: c.in(e.Message)})
			if e.Class >= 20 {
				c.lost = true
				return out, nil
			}
		case sqlexp.MsgRowsAffected:
			out = append(out, message{kind: rowsMessage, rows: m.Count})
		case sqlexp.MsgNext:
			cols, err := rows.Columns()
			if err != nil {
				return out, err
			}
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			for rows.Next() {
				if err := rows.Scan(ptrs...); err != nil {
					return out, err
				}
				if each != nil {
					if err := each(set, cols, vals); err != nil {
						return out, err
					}
				}
			}
			set++
		case sqlexp.MsgNextResultSet:
			if !rows.NextResultSet() {
				return out, ctx.Err()
			}
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
	}
}

// A serverError is an error the server gave what must succeed.
type serverError struct {
	number int32
	text   string
}

func (e *serverError) Error() string { return fmt.Sprintf("error %d: %s", e.number, e.text) }

// run runs a batch that must succeed.
func (c *session) run(ctx context.Context, text string) error {
	ms, err := c.batch(ctx, text, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", clip(text), err)
	}
	for _, m := range ms {
		if m.kind == errorMessage {
			return fmt.Errorf("%s: %w", clip(text), &serverError{m.number, m.text})
		}
	}
	return nil
}

func clip(s string) string {
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}

// script runs a script's batches, which GO separates.
func (c *session) script(ctx context.Context, text string) error {
	for _, b := range batches(text) {
		if err := c.run(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

// batches are the batches of a script that hold a statement.
func batches(script string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(script); {
		end := strings.IndexByte(script[i:], '\n')
		line, next := script[i:], len(script)+1
		if end >= 0 {
			line, next = script[i:i+end], i+end+1
		}
		if _, _, ok := parser.GoSeparator(line); ok || next > len(script) {
			b := script[start:i]
			if !ok {
				b = script[start:]
			}
			if len(parser.Tokenize(b)) > 0 {
				out = append(out, strings.TrimSpace(b))
			}
			start = min(next, len(script))
		}
		i = next
	}
	return out
}

// scalar is the one value a query returns.
func (c *session) scalar(ctx context.Context, query string) (string, error) {
	var v string
	ms, err := c.batch(ctx, query, func(_ int, _ []string, vals []any) error { v = fmt.Sprint(vals[0]); return nil })
	if err != nil {
		return "", err
	}
	for _, m := range ms {
		if m.kind == errorMessage {
			return "", fmt.Errorf("%s: %w", query, &serverError{m.number, m.text})
		}
	}
	return v, nil
}

// changedDatabase and changedLanguage are what USE and SET LANGUAGE say, and
// a login: nothing of the statement's own.
const (
	changedDatabase = 5701
	changedLanguage = 5703
)

// strayNumber is a number the server writes into error 11432 that has nothing
// to do with the statement and differs from run to run.
var strayNumber = regexp.MustCompile(`(MAX_DURATION = -?\d+ is not a valid value; .* less than )-?\d+`)

// execute runs a case's batch and writes what the server said into a.
func (c *session) execute(ctx context.Context, stmt string, a *ddlcorpus.Answer) error {
	ms, err := c.batch(ctx, stmt, nil)
	if err != nil {
		return err
	}
	for _, m := range ms {
		text := strayNumber.ReplaceAllString(unhash(m.text), "${1}<a number>")
		switch {
		case m.kind == rowsMessage:
			a.Lines = append(a.Lines, fmt.Sprintf("rows affected: %d", m.rows))
		case m.kind == errorMessage:
			lines := []string{fmt.Sprintf("level: %d", m.class), fmt.Sprintf("state: %d", m.state)}
			if a.Code == "" {
				a.Code, a.Message = strconv.Itoa(int(m.number)), text
				a.Lines = append(lines, a.Lines...)
				continue
			}
			a.More = append(a.More, ddlcorpus.Error{Code: strconv.Itoa(int(m.number)), Message: text, Lines: lines})
		case m.number == changedDatabase || m.number == changedLanguage:
		default:
			a.Notes = append(a.Notes, fmt.Sprintf(warningPrefix+"%d %s", m.number, ddlcorpus.IndentLines(text, "         ")))
		}
	}
	return nil
}

// options are the options of the database a case's setup may alter: those of
// its own row of sys.databases, whether it tracks changes, and its scoped
// configuration, each by the clause of ALTER DATABASE that sets it.
func (c *session) options(ctx context.Context) (map[string]string, error) {
	out := map[string]string{}
	ms, err := c.batch(ctx, `SELECT * FROM sys.databases WHERE database_id = DB_ID();
		SELECT COUNT(*) FROM sys.change_tracking_databases WHERE database_id = DB_ID();
		SELECT name, CAST(value AS NVARCHAR(100)) FROM sys.database_scoped_configurations`, func(set int, cols []string, vals []any) error {
		switch set {
		case 0:
			for i, col := range cols {
				if clause, ok := databaseOptions[col]; ok {
					out["CURRENT SET "+clause] = value(vals[i])
				}
			}
		case 1:
			out["CURRENT SET CHANGE_TRACKING = "] = value(vals[0])
		case 2:
			out["SCOPED CONFIGURATION SET "+value(vals[0])+" = "] = value(vals[1])
		}
		return nil
	})
	if err == nil {
		for _, m := range ms {
			if m.kind == errorMessage {
				return nil, &serverError{m.number, m.text}
			}
		}
		if len(out) <= 1 {
			err = errors.New("sys.databases does not list the database")
		}
	}
	return out, err
}

// databaseOptions are the options of sys.databases a case may alter by their
// column, as ALTER DATABASE CURRENT SET names them.
var databaseOptions = map[string]string{
	"compatibility_level":                   "COMPATIBILITY_LEVEL = ",
	"is_ansi_null_default_on":               "ANSI_NULL_DEFAULT ",
	"is_ansi_nulls_on":                      "ANSI_NULLS ",
	"is_ansi_padding_on":                    "ANSI_PADDING ",
	"is_ansi_warnings_on":                   "ANSI_WARNINGS ",
	"is_arithabort_on":                      "ARITHABORT ",
	"is_concat_null_yields_null_on":         "CONCAT_NULL_YIELDS_NULL ",
	"is_quoted_identifier_on":               "QUOTED_IDENTIFIER ",
	"is_recursive_triggers_on":              "RECURSIVE_TRIGGERS ",
	"is_numeric_roundabort_on":              "NUMERIC_ROUNDABORT ",
	"is_temporal_history_retention_enabled": "TEMPORAL_HISTORY_RETENTION ",
	"recovery_model_desc":                   "RECOVERY ",
}

// restoreOptions sets the database's options back to want, or returns
// ddlcorpus.ErrRuined where one stays otherwise.
func (c *session) restoreOptions(ctx context.Context, want map[string]string) error {
	have, err := c.options(ctx)
	if err != nil {
		return err
	}
	for _, clause := range slices.Sorted(maps.Keys(want)) {
		v := want[clause]
		if have[clause] == v {
			continue
		}
		switch v {
		case "true", "1":
			v = "ON"
		case "false", "0":
			v = "OFF"
		}
		if err := c.run(ctx, "ALTER DATABASE "+clause+v); err != nil {
			return fmt.Errorf("%w: %v", ddlcorpus.ErrRuined, err)
		}
	}
	if have, err = c.options(ctx); err == nil && !maps.Equal(have, want) {
		return fmt.Errorf("%w: the database's options stay altered", ddlcorpus.ErrRuined)
	}
	return err
}
