package driver

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

func baseConfig() driver.Config {
	return driver.Config{User: "dba", Host: "db.example.com", Port: "5432"}
}

func TestConnConfigDefaults(t *testing.T) {
	c, err := connConfig(baseConfig())
	if err != nil {
		t.Fatal(err)
	}
	// PgBouncer in transaction mode refuses named prepared statements.
	if c.DefaultQueryExecMode != pgx.QueryExecModeExec || c.StatementCacheCapacity != 0 {
		t.Errorf("query mode %v, statement cache %d; want exec and none", c.DefaultQueryExecMode, c.StatementCacheCapacity)
	}
	if c.Database != "postgres" {
		t.Errorf("database %q, want postgres", c.Database)
	}
	// libpq's default sslmode=prefer: TLS first, then plaintext.
	if c.TLSConfig == nil || len(c.Fallbacks) != 1 || c.Fallbacks[0].TLSConfig != nil {
		t.Errorf("TLS %v with fallbacks %v, want TLS then plaintext", c.TLSConfig, c.Fallbacks)
	}
	if _, ok := c.RuntimeParams["default_transaction_read_only"]; ok {
		t.Errorf("a session that is not read-only sets default_transaction_read_only")
	}
}

func TestConnConfigSettings(t *testing.T) {
	cfg := baseConfig()
	cfg.Database = "sales"
	cfg.Password = "secret"
	cfg.ApplicationName = "bytebase-taskrun-7"
	cfg.ReadOnly = true
	c, err := connConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if c.Database != "sales" || c.User != "dba" || c.Password != "secret" {
		t.Errorf("database %q user %q password %q", c.Database, c.User, c.Password)
	}
	if got := c.RuntimeParams["application_name"]; got != "bytebase-taskrun-7" {
		t.Errorf("application_name %q", got)
	}
	if got := c.RuntimeParams["default_transaction_read_only"]; got != "true" {
		t.Errorf("default_transaction_read_only %q, want true", got)
	}
}

func TestConnConfigParamsOverride(t *testing.T) {
	cfg := baseConfig()
	cfg.Params = map[string]string{
		"default_query_exec_mode":  "simple_protocol",
		"statement_cache_capacity": "128",
		"options":                  "'-c search_path=hr'",
		"sslmode":                  "disable",
	}
	cfg.TLS = func(string) (*tls.Config, error) { return &tls.Config{}, nil }
	c, err := connConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if c.DefaultQueryExecMode != pgx.QueryExecModeSimpleProtocol || c.StatementCacheCapacity != 128 {
		t.Errorf("query mode %v, statement cache %d; want the Params'", c.DefaultQueryExecMode, c.StatementCacheCapacity)
	}
	// A value keeps libpq syntax: the caller quoted it.
	if got := c.RuntimeParams["options"]; got != "-c search_path=hr" {
		t.Errorf("options %q", got)
	}
	// Params cannot turn off the TLS the caller requires.
	if c.TLSConfig == nil {
		t.Errorf("Params sslmode=disable turned TLS off")
	}
}

// TestConnConfigTLSCannotBeDowngraded: with TLS set, no sslmode in Params
// leaves a host that pgx dials in plaintext, and each host is dialed once.
func TestConnConfigTLSCannotBeDowngraded(t *testing.T) {
	for _, mode := range []string{"disable", "allow", "prefer", "require", "verify-full"} {
		t.Run(mode, func(t *testing.T) {
			cfg := baseConfig()
			cfg.Host = "pg-1.example.com,pg-2.example.com"
			cfg.Params = map[string]string{"sslmode": mode}
			cfg.TLS = func(host string) (*tls.Config, error) { return &tls.Config{ServerName: host}, nil }
			c, err := connConfig(cfg)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{c.Host + " " + c.TLSConfig.ServerName}
			for _, f := range c.Fallbacks {
				if f.TLSConfig == nil {
					t.Fatalf("%s is dialed in plaintext", f.Host)
				}
				got = append(got, f.Host+" "+f.TLSConfig.ServerName)
			}
			want := []string{"pg-1.example.com pg-1.example.com", "pg-2.example.com pg-2.example.com"}
			if !slices.Equal(got, want) {
				t.Errorf("hosts dialed %q, want %q", got, want)
			}
		})
	}
}

func TestConnConfigKeepsEachValueWhole(t *testing.T) {
	open := func(edit func(*driver.Config)) (*pgx.ConnConfig, error) {
		cfg := baseConfig()
		edit(&cfg)
		return connConfig(cfg)
	}
	t.Run("a port cannot name another host", func(t *testing.T) {
		if _, err := open(func(c *driver.Config) { c.Port = "5432 host=other.example.com" }); err == nil || !strings.Contains(err.Error(), "invalid port") {
			t.Errorf("err %v, want invalid port", err)
		}
	})
	t.Run("a host carrying options stays one host", func(t *testing.T) {
		c, err := open(func(c *driver.Config) { c.Host = "db.example.com port=6543" })
		if err != nil {
			t.Fatal(err)
		}
		if c.Host != "db.example.com port=6543" || c.Port != 5432 {
			t.Errorf("host %q port %d", c.Host, c.Port)
		}
	})
	t.Run("a user carrying options stays one user", func(t *testing.T) {
		c, err := open(func(c *driver.Config) { c.User = "dba host=other.example.com" })
		if err != nil {
			t.Fatal(err)
		}
		if c.User != "dba host=other.example.com" || c.Host != "db.example.com" {
			t.Errorf("user %q host %q", c.User, c.Host)
		}
	})
	t.Run("surrounding whitespace is ignored", func(t *testing.T) {
		c, err := open(func(c *driver.Config) { c.Host, c.Port = " db.example.com ", " 5432 " })
		if err != nil {
			t.Fatal(err)
		}
		if c.Host != "db.example.com" || c.Port != 5432 {
			t.Errorf("host %q port %d", c.Host, c.Port)
		}
	})
	for _, tc := range []struct {
		name string
		edit func(*driver.Config)
		want string
	}{
		{"a blank host is refused", func(c *driver.Config) { c.Host = "   " }, "host must be set"},
		{"a blank port is refused", func(c *driver.Config) { c.Port = "   " }, "port must be set"},
		{"a blank user is refused", func(c *driver.Config) { c.User = "" }, "user must be set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := open(tc.edit); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err %v, want %q", err, tc.want)
			}
		})
	}
}

// TestConnConfigTLSForEveryHost: with TLS set, every host pgx may dial uses
// the configuration the caller made for that host, and none falls back to
// plaintext.
func TestConnConfigTLSForEveryHost(t *testing.T) {
	cfg := baseConfig()
	cfg.Host = "pg-1.example.com,pg-2.example.com,pg-3.example.com"
	var asked []string
	cfg.TLS = func(host string) (*tls.Config, error) {
		asked = append(asked, host)
		return &tls.Config{ServerName: "for " + host}, nil
	}
	c, err := connConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{c.Host + ": " + c.TLSConfig.ServerName}
	for _, f := range c.Fallbacks {
		if f.TLSConfig == nil {
			t.Fatalf("fallback %s dials without TLS", f.Host)
		}
		got = append(got, f.Host+": "+f.TLSConfig.ServerName)
	}
	want := []string{
		"pg-1.example.com: for pg-1.example.com",
		"pg-2.example.com: for pg-2.example.com",
		"pg-3.example.com: for pg-3.example.com",
	}
	if !slices.Equal(got, want) || !slices.Equal(asked, []string{"pg-1.example.com", "pg-2.example.com", "pg-3.example.com"}) {
		t.Errorf("TLS per host %q, asked for %q", got, asked)
	}
}

// TestConnConfigDialWithoutHost: a cloud connector's dialer names its
// instance itself, so the host may be left out.
func TestConnConfigDialWithoutHost(t *testing.T) {
	var dialed bool
	cfg := driver.Config{User: "sa@project.iam", Dial: func(context.Context, string, string) (net.Conn, error) {
		dialed = true
		return nil, net.ErrClosed
	}}
	c, err := connConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if c.DialFunc == nil {
		t.Fatal("DialFunc is not the caller's")
	}
	_, _ = c.DialFunc(context.Background(), "tcp", "ignored")
	if !dialed {
		t.Error("DialFunc is not the caller's")
	}
}

// TestPingMissingDatabase holds what PostgreSQL answers for a database the
// caller named and the server does not have: the connection is refused, before
// any statement reaches it, with pgx's own error. The tape replays the refusal.
func TestPingMissingDatabase(t *testing.T) {
	db := testcontainer.OpenMissingDatabase(t, testcontainer.Default, missingDatabase)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, databaseName: missingDatabase}

	err := d.Ping(context.Background())
	var engineError *pgconn.PgError
	if !errors.As(err, &engineError) || engineError.Code != "3D000" {
		t.Fatalf("Ping = %v, want a PostgreSQL error 3D000", err)
	}
}

// missingDatabase is a database no test creates, so a recording's server does
// not have it.
const missingDatabase = "omni_no_such_database"

// TestOpenDoesNotConnect: Open only prepares the pool, and a failed config
// opens nothing.
func TestOpenDoesNotConnect(t *testing.T) {
	cfg := baseConfig()
	cfg.Host, cfg.Port = "127.0.0.1", "1"
	d, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Ping(context.Background()); err == nil {
		t.Error("Ping reached a server on port 1")
	}
	if err := d.Close(); err != nil {
		t.Error(err)
	}
	cfg.User = ""
	if _, err := Open(context.Background(), cfg); err == nil {
		t.Error("Open without a user succeeded")
	}
}

type ownerSession struct {
	results []*driver.Result
	err     error
	query   string
}

func (s *ownerSession) Query(_ context.Context, script string, _ driver.QueryOptions) ([]*driver.Result, error) {
	s.query = script
	return s.results, s.err
}

func (*ownerSession) Close() error { return nil }

func TestDatabaseOwnerAnswerShapes(t *testing.T) {
	ctx := context.Background()
	errServer := errors.New("permission denied for table pg_authid")
	owner := &ownerSession{results: []*driver.Result{{Rows: [][]driver.Value{{{Kind: driver.String, String: "app_owner"}}}}}}
	if got, err := DatabaseOwner(ctx, owner); err != nil || got != "app_owner" {
		t.Fatalf("DatabaseOwner = %q, %v", got, err)
	}
	if owner.query != currentDatabaseOwnerQuery {
		t.Fatalf("query = %q", owner.query)
	}
	for _, tc := range []struct {
		session *ownerSession
		want    string
	}{
		{session: &ownerSession{err: errServer}, want: errServer.Error()},
		{session: &ownerSession{}, want: "failed to get database owner: no result"},
		{session: &ownerSession{results: []*driver.Result{{}, {}}}, want: "failed to get database owner: no result"},
		{session: &ownerSession{results: []*driver.Result{{Err: errServer}}}, want: errServer.Error()},
		{session: &ownerSession{results: []*driver.Result{{}}}, want: "failed to get database owner: unexpected result shape"},
		{session: &ownerSession{results: []*driver.Result{{Rows: [][]driver.Value{{{Kind: driver.Null}}}}}}, want: "failed to get database owner: unexpected result shape"},
		{session: &ownerSession{results: []*driver.Result{{Rows: [][]driver.Value{{{Kind: driver.String}, {Kind: driver.String}}}}}}, want: "failed to get database owner: unexpected result shape"},
	} {
		if got, err := DatabaseOwner(ctx, tc.session); err == nil || err.Error() != tc.want || got != "" {
			t.Errorf("DatabaseOwner = %q, %v, want error %q", got, err, tc.want)
		}
	}
}

func TestOwnerRoleStatement(t *testing.T) {
	ctx := context.Background()
	session := &ownerSession{results: []*driver.Result{{Rows: [][]driver.Value{{{Kind: driver.String, String: `o'w"ner`}}}}}}
	if got, err := OwnerRoleStatement(ctx, session); err != nil || got != `SET SESSION ROLE "o'w""ner";` {
		t.Fatalf("OwnerRoleStatement = %q, %v", got, err)
	}
	if session.query != currentDatabaseOwnerQuery {
		t.Fatalf("query = %q", session.query)
	}
	errServer := errors.New("permission denied for table pg_authid")
	if got, err := OwnerRoleStatement(ctx, &ownerSession{err: errServer}); !errors.Is(err, errServer) || got != "" {
		t.Fatalf("OwnerRoleStatement = %q, %v, want error %v", got, err, errServer)
	}
}

// TestOwnerRoleStatementSwitchesRole runs the statement on a server inside a
// transaction, as a tenant-mode probe does, and rolls it back.
func TestOwnerRoleStatementSwitchesRole(t *testing.T) {
	ctx := context.Background()
	d := openQueryDriver(t, testcontainer.Default)
	mustExec(t, d.db, `CREATE ROLE "o'w""ner" NOLOGIN;`)
	mustExec(t, d.db, fmt.Sprintf(`ALTER DATABASE %s OWNER TO "o'w""ner";`, quoteIdent(d.databaseName)))
	d.db.SetMaxOpenConns(1)
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	statement, err := OwnerRoleStatement(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	currentUser := func() string {
		t.Helper()
		results, err := session.Query(ctx, "SELECT CURRENT_USER", driver.QueryOptions{})
		if err != nil || len(results) != 1 || results[0].Err != nil || len(results[0].Rows) != 1 {
			t.Fatalf("SELECT CURRENT_USER = %+v, %v", results, err)
		}
		return results[0].Rows[0][0].String
	}
	for _, script := range []string{"BEGIN;", statement} {
		if results, err := session.Query(ctx, script, driver.QueryOptions{}); err != nil || results[0].Err != nil {
			t.Fatalf("%s: %+v, %v", script, results, err)
		}
	}
	if got := currentUser(); got != `o'w"ner` {
		t.Fatalf("CURRENT_USER after %s = %q", statement, got)
	}
	if results, err := session.Query(ctx, "ROLLBACK;", driver.QueryOptions{}); err != nil || results[0].Err != nil {
		t.Fatalf("ROLLBACK: %+v, %v", results, err)
	}
	if got := currentUser(); got != "postgres" {
		t.Fatalf("CURRENT_USER after ROLLBACK = %q", got)
	}
}

func TestOpenNeon(t *testing.T) {
	d, err := Open(context.Background(), withOptions(baseConfig(), Options{Neon: true}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if !d.neon {
		t.Error("Open dropped Options.Neon")
	}
	cfg := baseConfig()
	cfg.Options = &Options{Neon: true}
	if _, err := Open(context.Background(), cfg); !errors.Is(err, driver.ErrWrongOptions) {
		t.Errorf("Open(*Options) = %v, want ErrWrongOptions", err)
	}
}

// Time is synctest's, so the test waits for no bound. The caller's context ends
// after a minute, which is what stops a Ping with no connect timeout.
func TestConnectTimeout(t *testing.T) {
	hosts := map[string]func(context.Context, string, string) (net.Conn, error){
		"never accepts": func(ctx context.Context, _, _ string) (net.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
		"accepts and never answers": func(context.Context, string, string) (net.Conn, error) {
			conn, host := net.Pipe()
			go func() { _, _ = io.Copy(io.Discard, host) }()
			return conn, nil
		},
	}
	for name, dial := range hosts {
		for _, tc := range []struct {
			timeout time.Duration
			params  map[string]string
			want    time.Duration
		}{
			{want: time.Minute},
			{timeout: 10 * time.Second, want: 10 * time.Second},
			{timeout: 10 * time.Second, params: map[string]string{"connect_timeout": "0"}, want: time.Minute},
			{timeout: 10 * time.Second, params: map[string]string{"connect_timeout": "5"}, want: 5 * time.Second},
		} {
			t.Run(fmt.Sprintf("%s/%s/%v", name, tc.timeout, tc.params), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					d, err := Open(t.Context(), driver.Config{User: "dba", Host: "127.0.0.1", Port: "5432", Dial: dial, ConnectTimeout: tc.timeout, Params: tc.params})
					if err != nil {
						t.Fatal(err)
					}
					defer d.Close()
					ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
					defer cancel()
					start := time.Now()
					if err := d.Ping(ctx); err == nil {
						t.Fatal("Ping succeeded against a host that does not answer")
					}
					if got := time.Since(start); got != tc.want {
						t.Errorf("Ping failed after %s, want %s", got, tc.want)
					}
				})
			})
		}
	}
}
