package driver

import (
	"cmp"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"io"
	"maps"
	"math/big"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gocmp "github.com/google/go-cmp/cmp"
	goora "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/converters"

	omnidriver "github.com/bytebase/omni/driver"
)

func TestOptionsParams(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options Options
		params  map[string]string
		want    map[string]string
	}{
		{name: "nothing set", want: map[string]string{}},
		{name: "service name", options: Options{ServiceName: "ORCLPDB1"}, want: map[string]string{"SERVICE_NAME": "ORCLPDB1"}},
		{name: "SID", options: Options{SID: "ORCL"}, want: map[string]string{"SID": "ORCL"}},
		{
			name:    "params keep their spelling",
			options: Options{ServiceName: "ORCLPDB1"},
			params:  map[string]string{"WALLET": "/opt/oracle/wallet", "prefetch_rows": "500"},
			want:    map[string]string{"SERVICE_NAME": "ORCLPDB1", "WALLET": "/opt/oracle/wallet", "prefetch_rows": "500"},
		},
		{name: "a SID in params wins", options: Options{SID: "ORCL"}, params: map[string]string{"sid": "STANDBY"}, want: map[string]string{"sid": "STANDBY"}},
		{name: "a service name in params wins", options: Options{ServiceName: "ORCLPDB1"}, params: map[string]string{"service_name": "OTHER"}, want: map[string]string{"service_name": "OTHER"}},
		{name: "an empty entry still wins", options: Options{ServiceName: "ORCLPDB1"}, params: map[string]string{"Service_Name": ""}, want: map[string]string{"Service_Name": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			given := maps.Clone(tc.params)
			if got := tc.options.params(tc.params); !maps.Equal(got, tc.want) {
				t.Errorf("params = %v, want %v", got, tc.want)
			}
			if !maps.Equal(given, tc.params) {
				t.Errorf("the caller's params changed to %v", tc.params)
			}
		})
	}
}

func TestConnectionOptions(t *testing.T) {
	tests := []struct {
		name    string
		params  map[string]string
		appName string
		useTLS  bool
		want    map[string]string
	}{
		{
			name: "no parameters",
			want: map[string]string{"CONNECTION TIMEOUT": "10"},
		},
		{
			name:   "the service stays out of the options",
			params: map[string]string{"SERVICE_NAME": "ORCLPDB1"},
			want:   map[string]string{"CONNECTION TIMEOUT": "10"},
		},
		{
			name:   "a SID passes through in its own spelling",
			params: map[string]string{"Sid": "ORCL"},
			want:   map[string]string{"CONNECTION TIMEOUT": "10", "Sid": "ORCL"},
		},
		{
			name:   "dial timeout in the exact spelling",
			params: map[string]string{"CONNECTION TIMEOUT": "5"},
			want:   map[string]string{"CONNECTION TIMEOUT": "5"},
		},
		{
			name:   "dial timeout in lowercase",
			params: map[string]string{"connection timeout": "5"},
			want:   map[string]string{"connection timeout": "5"},
		},
		{
			name:   "dial timeout alias",
			params: map[string]string{"CONNECT TIMEOUT": "5"},
			want:   map[string]string{"CONNECT TIMEOUT": "5"},
		},
		{
			name:   "dial timeout turned off",
			params: map[string]string{"CONNECTION TIMEOUT": "0"},
			want:   map[string]string{"CONNECTION TIMEOUT": "0"},
		},
		{
			name:   "read timeout is a different option",
			params: map[string]string{"TIMEOUT": "30"},
			want:   map[string]string{"TIMEOUT": "30", "CONNECTION TIMEOUT": "10"},
		},
		{
			name: "other options pass through in their own spelling",
			params: map[string]string{
				"SERVER":     "standby-1.example.com:1521, standby-2.example.com:1521",
				"WALLET":     "/opt/oracle/wallet",
				"AUTH TYPE":  "TCPS",
				"ssl verify": "false",
			},
			want: map[string]string{
				"CONNECTION TIMEOUT": "10",
				"SERVER":             "standby-1.example.com:1521, standby-2.example.com:1521",
				"WALLET":             "/opt/oracle/wallet",
				"AUTH TYPE":          "TCPS",
				"ssl verify":         "false",
			},
		},
		{
			name:   "TLS sets SSL",
			useTLS: true,
			want:   map[string]string{"CONNECTION TIMEOUT": "10", "SSL": "TRUE"},
		},
		{
			name:   "TLS replaces an SSL option in any spelling",
			params: map[string]string{"ssl": "FALSE"},
			useTLS: true,
			want:   map[string]string{"CONNECTION TIMEOUT": "10", "SSL": "TRUE"},
		},
		{
			name:   "TLS passes the other TLS options through",
			params: map[string]string{"SSL VERIFY": "FALSE", "WALLET": "/opt/oracle/wallet"},
			useTLS: true,
			want: map[string]string{
				"CONNECTION TIMEOUT": "10",
				"SSL":                "TRUE",
				"SSL VERIFY":         "FALSE",
				"WALLET":             "/opt/oracle/wallet",
			},
		},
		{
			name:    "the application name is the program",
			appName: "bytebase-taskrun-42",
			want:    map[string]string{"CONNECTION TIMEOUT": "10", "PROGRAM": "bytebase-taskrun-42"},
		},
		{
			name:    "a PROGRAM parameter in any spelling wins over the application name",
			params:  map[string]string{"program": "sqlplus"},
			appName: "bytebase",
			want:    map[string]string{"CONNECTION TIMEOUT": "10", "program": "sqlplus"},
		},
		{
			name:   "without TLS an SSL option passes through",
			params: map[string]string{"ssl": "TRUE"},
			want:   map[string]string{"CONNECTION TIMEOUT": "10", "ssl": "TRUE"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := maps.Clone(test.params)
			got := connectionOptions(test.params, test.appName, test.useTLS)
			if diff := gocmp.Diff(test.want, got); diff != "" {
				t.Errorf("options (-want +got):\n%s", diff)
			}
			if diff := gocmp.Diff(params, test.params); diff != "" {
				t.Errorf("connectionOptions changed its input (-before +after):\n%s", diff)
			}
		})
	}
}

// TestOpenDialsThroughConfig pins that a caller's Dial reaches the client
// instead of a direct connection: the test's dialer fails, and so does the
// connection.
func TestOpenDialsThroughConfig(t *testing.T) {
	dialed := false
	_, err := Open(context.Background(), omnidriver.Config{
		Host:     "primary.example.com",
		Port:     "1521",
		User:     "scott",
		Password: "tiger",
		Database: "APP",
		Params:   map[string]string{"SERVICE_NAME": "ORCLPDB1"},
		Dial: func(context.Context, string, string) (net.Conn, error) {
			dialed = true
			return nil, errors.New("the test's dialer refuses")
		},
	})
	if !dialed {
		t.Fatalf("the driver dialed directly: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "the test's dialer refuses") {
		t.Errorf("error = %v, want the dialer's", err)
	}
}

// TestOpenWithoutAnEndpoint pins that a caller whose dialer names the server
// needs no host or port.
func TestOpenWithoutAnEndpoint(t *testing.T) {
	dialed := false
	driver, err := Open(context.Background(), omnidriver.Config{
		User:     "scott",
		Password: "tiger",
		Database: "APP",
		Params:   map[string]string{"SERVICE_NAME": "ORCLPDB1"},
		Dial: func(context.Context, string, string) (net.Conn, error) {
			dialed = true
			return nil, errors.New("the test's dialer refuses")
		},
	})
	if !dialed {
		t.Fatalf("the driver did not dial through the caller's dialer: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "the test's dialer refuses") {
		t.Errorf("error = %v, want the dialer's", err)
	}
	if driver != nil {
		_ = driver.Close()
	}

	if _, err := Open(context.Background(), omnidriver.Config{User: "scott", Password: "tiger", Params: map[string]string{"SERVICE_NAME": "ORCLPDB1"}}); err == nil {
		t.Error("a driver with no endpoint and no dialer opened")
	}
}

// TestOpenChecksHosts pins that a host or SERVER address is dialed as written or
// refused, never read as client options.
func TestOpenChecksHosts(t *testing.T) {
	open := func(host, server string) (dialed []string, err error) {
		_, err = Open(context.Background(), omnidriver.Config{
			Host:     host,
			Port:     "1521",
			User:     "scott",
			Password: "tiger",
			Database: "APP",
			Params:   map[string]string{"SERVICE_NAME": "ORCLPDB1", "server": server},
			Dial: func(_ context.Context, _, address string) (net.Conn, error) {
				dialed = append(dialed, address)
				return nil, errors.New("the test's dialer refuses")
			},
		})
		return dialed, err
	}
	for _, tc := range []struct {
		host, server string
		want         []string
	}{
		{host: " db_1.example.com. ", want: []string{"db_1.example.com.:1521"}},
		{host: "192.0.2.1", want: []string{"192.0.2.1:1521"}},
		{host: "2001:db8::1", want: []string{"[2001:db8::1]:1521"}},
		{
			host:   "db1",
			server: "db2:1522, [2001:db8::1]:1523,",
			want:   []string{"db1:1521", "db2:1522", "[2001:db8::1]:1523"},
		},
	} {
		if got, err := open(tc.host, tc.server); !slices.Equal(got, tc.want) {
			t.Errorf("host %q, SERVER %q dialed %q, want %q: %v", tc.host, tc.server, got, tc.want, err)
		}
	}
	for _, tc := range []struct{ host, server, want string }{
		{host: "::1]:1521/?TRACE FILE=trace.log&CID=[", want: "invalid host"},
		{host: "::1%25]:1521/?TRACE FILE=trace.log&CID=[", want: "invalid host"},
		{host: "db1/?SID=OTHER", want: "invalid host"},
		{host: "db1\ndb2", want: "invalid host"},
		{host: "db1", server: "db2:1521&TRACE FILE=trace.log", want: "invalid SERVER address"},
		{host: "db1", server: "db2:1521,db3&SID=OTHER:1521", want: "invalid SERVER address"},
		{host: "db1", server: "db2", want: "invalid SERVER address"},
	} {
		if dialed, err := open(tc.host, tc.server); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("host %q, SERVER %q: error = %v, dialed %q, want %q", tc.host, tc.server, err, dialed, tc.want)
		}
	}
}

func TestServiceName(t *testing.T) {
	for _, test := range []struct {
		name   string
		params map[string]string
		want   string
	}{
		{name: "named", params: map[string]string{"SERVICE_NAME": "ORCLPDB1"}, want: "ORCLPDB1"},
		{name: "named in another spelling", params: map[string]string{"service_name": "ORCLPDB1"}, want: "ORCLPDB1"},
		{
			// go-ora reads the SID in place of the service.
			name:   "a SID stands in for the service",
			params: map[string]string{"SID": "ORCL"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := serviceName(test.params)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("service = %q, want %q", got, test.want)
			}
		})
	}
	if _, err := serviceName(nil); err == nil {
		t.Error("an endpoint with no service and no SID was accepted")
	}
	if _, err := serviceName(map[string]string{"SERVICE_NAME": " "}); err == nil {
		t.Error("an empty service was accepted")
	}
}

func TestIsInsertFirst(t *testing.T) {
	for _, test := range []struct {
		statement string
		want      bool
	}{
		{statement: "INSERT FIRST WHEN id < 10 THEN INTO t1 VALUES (id) SELECT id FROM t", want: true},
		{statement: "insert first when id < 10 then into t1 values (id) select id from t", want: true},
		{statement: "/* a script's own note */ INSERT FIRST WHEN 1 = 1 THEN INTO t VALUES (1) SELECT 1 FROM DUAL", want: true},
		{statement: "INSERT ALL INTO t1 VALUES (id) INTO t2 VALUES (id) SELECT id FROM t"},
		{statement: "INSERT INTO t VALUES (1)"},
		{statement: "UPDATE t SET a = 1"},
	} {
		if got := isInsertFirst(test.statement); got != test.want {
			t.Errorf("isInsertFirst(%q) = %v, want %v", test.statement, got, test.want)
		}
	}
}

func TestWithDynamicSamplingHint(t *testing.T) {
	const hint = "OPT_PARAM('optimizer_dynamic_sampling' 11)"
	for _, test := range []struct {
		statement string
		want      string
	}{
		{statement: "UPDATE t SET a = 1", want: "UPDATE /*+ " + hint + " */ t SET a = 1"},
		{statement: "  delete from t", want: "  delete /*+ " + hint + " */ from t"},
		{
			// Only a hint block joins the hint: a plain comment is not one, so
			// the hint goes before it.
			statement: "INSERT /* move */ FIRST WHEN id < 10 THEN INTO t1 VALUES (id) SELECT id FROM t",
			want:      "INSERT /*+ " + hint + " */ /* move */ FIRST WHEN id < 10 THEN INTO t1 VALUES (id) SELECT id FROM t",
		},
		{
			statement: "MERGE /*+ PARALLEL(4) */ INTO t2 USING t ON (t2.id = t.id) WHEN MATCHED THEN UPDATE SET t2.v = t.v",
			want:      "MERGE /*+ " + hint + "  PARALLEL(4) */ INTO t2 USING t ON (t2.id = t.id) WHEN MATCHED THEN UPDATE SET t2.v = t.v",
		},
		{
			// Other statements are planned as they are.
			statement: "SELECT * FROM t",
			want:      "SELECT * FROM t",
		},
	} {
		if got := withDynamicSamplingHint(test.statement); got != test.want {
			t.Errorf("withDynamicSamplingHint(%q) = %q, want %q", test.statement, got, test.want)
		}
	}
}

func TestSkipSpaceAndComments(t *testing.T) {
	for _, test := range []struct {
		statement string
		want      int
	}{
		{statement: "UPDATE t SET a = 1", want: 0},
		{statement: " \t\nUPDATE t", want: 3},
		{statement: "-- a note\nUPDATE t", want: 10},
		{statement: "/* a note */ UPDATE t", want: 13},
		{statement: "-- an unterminated note", want: 23},
		{statement: "/* an unterminated note", want: 23},
	} {
		if got := skipSpaceAndComments(test.statement); got != test.want {
			t.Errorf("skipSpaceAndComments(%q) = %d, want %d", test.statement, got, test.want)
		}
	}
}

func TestPlanJSON(t *testing.T) {
	columns := []string{"ID", "OPERATION", "OBJECT_NAME", "FILTER_PREDICATES"}
	rows := [][]any{
		{[]byte("0"), []byte("SELECT STATEMENT"), nil, nil},
		{[]byte("1"), []byte("TABLE ACCESS"), []byte("T"), []byte("a\n= 1")},
	}
	got, err := planJSON(columns, rows)
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"id":"0","operation":"SELECT STATEMENT"},{"filter_predicates":"a\n= 1","id":"1","object_name":"T","operation":"TABLE ACCESS"}]`
	if got != want {
		t.Errorf("plan = %s, want %s", got, want)
	}
	// A row shorter than the columns names no value for the rest.
	if _, err := planJSON(columns, [][]any{{[]byte("0")}}); err != nil {
		t.Errorf("a ragged row failed: %v", err)
	}
}

type sharedGoOraDriver struct{}

func (sharedGoOraDriver) Driver() sqldriver.Driver { return goora.GetDefaultDriver() }

// TestOpenIsolatesGoOraDriver pins that each Open creates its own go-ora
// driver rather than sharing go-ora's process-wide default, whose cached
// character-set converters would otherwise bleed across Oracle data sources.
func TestOpenIsolatesGoOraDriver(t *testing.T) {
	const we8iso8859p1, al16utf16 = 31, 2000
	goora.SetStringConverter(sharedGoOraDriver{}, converters.NewStringConverter(we8iso8859p1), converters.NewStringConverter(al16utf16))
	t.Cleanup(func() { goora.SetStringConverter(sharedGoOraDriver{}, nil, nil) })

	cfg := omnidriver.Config{
		Host:   "db.example.com",
		Port:   "1521",
		User:   "scott",
		Params: map[string]string{"SERVICE_NAME": "ORCLPDB1"},
	}
	d1, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d1.Close() }()

	d2, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d2.Close() }()

	shared := goora.GetDefaultDriver()
	if d1.db.Driver() == shared || d2.db.Driver() == shared {
		t.Fatal("Open shared go-ora's process-wide default driver")
	}
	if d1.db.Driver() == d2.db.Driver() {
		t.Fatal("separate Open calls shared one go-ora driver instance")
	}
}

type recordingOracleConnector struct {
	mu    sync.Mutex
	opens int
	execs []string
}

func (c *recordingOracleConnector) Connect(context.Context) (sqldriver.Conn, error) {
	c.mu.Lock()
	c.opens++
	c.mu.Unlock()
	return &recordingOracleConn{parent: c}, nil
}

func (*recordingOracleConnector) Driver() sqldriver.Driver { return nil }

type recordingOracleConn struct {
	parent *recordingOracleConnector
}

func (*recordingOracleConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*recordingOracleConn) Close() error                           { return nil }
func (*recordingOracleConn) Begin() (sqldriver.Tx, error)           { return nil, errors.New("unused") }

func (c *recordingOracleConn) ExecContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Result, error) {
	c.parent.mu.Lock()
	c.parent.execs = append(c.parent.execs, query)
	c.parent.mu.Unlock()
	return sqldriver.RowsAffected(0), nil
}

func (c *recordingOracleConn) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	c.parent.mu.Lock()
	c.parent.execs = append(c.parent.execs, query)
	c.parent.mu.Unlock()
	return &singleCellOracleRows{val: "1"}, nil
}

type singleCellOracleRows struct {
	val  string
	done bool
}

func (*singleCellOracleRows) Columns() []string { return []string{"N"} }
func (*singleCellOracleRows) Close() error      { return nil }
func (r *singleCellOracleRows) Next(dest []sqldriver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.val
	return nil
}

// TestSessionKeepsOneConnAndResetsCurrentSchemaOnClose pins that a Session
// reuses one connection across Query calls and restores the driver's schema
// before returning the connection to the pool.
func TestSessionKeepsOneConnAndResetsCurrentSchemaOnClose(t *testing.T) {
	ctx := context.Background()
	conn := &recordingOracleConnector{}
	db := sql.OpenDB(conn)
	defer func() { _ = db.Close() }()

	d := &Driver{db: db, databaseName: "APP"}
	s, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Query(ctx, "ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY/MM/DD'", omnidriver.QueryOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Query(ctx, "SELECT 1 FROM DUAL", omnidriver.QueryOptions{Schema: `OTHER"SCHEMA`}); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	conn.mu.Lock()
	defer conn.mu.Unlock()
	if conn.opens != 1 {
		t.Fatalf("connections opened = %d, want 1", conn.opens)
	}
	want := []string{
		"ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY/MM/DD'",
		`ALTER SESSION SET CURRENT_SCHEMA = "OTHER""SCHEMA"`,
		"SELECT 1 FROM DUAL",
		`ALTER SESSION SET CURRENT_SCHEMA = "APP"`,
	}
	if !slices.Equal(conn.execs, want) {
		t.Fatalf("statements = %q, want %q", conn.execs, want)
	}
}

func TestWithoutSQLPlusCommands(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   string
	}{
		{script: "SELECT 1 FROM DUAL", want: "SELECT 1 FROM DUAL"},
		{script: "", want: ""},
		{script: "SET DEFINE OFF\nSELECT 1 AS A FROM DUAL", want: "              \nSELECT 1 AS A FROM DUAL"},
		{script: "SET DEFINE OFF\r\nSELECT 1 FROM DUAL;", want: "              \r\nSELECT 1 FROM DUAL;"},
		{script: "SET DEFINE OFF\n\n\nSELECT 1 FROM DUAL;", want: "              \n\n\nSELECT 1 FROM DUAL;"},
		{script: "SELECT 1 FROM DUAL;\nPROMPT done\nSELECT 2 FROM DUAL;", want: "SELECT 1 FROM DUAL;\n           \nSELECT 2 FROM DUAL;"},
		{script: "BEGIN NULL; END;\n/\nPROMPT done\nSELECT 1 FROM DUAL;", want: "BEGIN NULL; END;\n/\n           \nSELECT 1 FROM DUAL;"},
		{script: "SET DEFINE OFF", want: "              "},
	} {
		got := withoutSQLPlusCommands(tc.script)
		if got != tc.want {
			t.Errorf("withoutSQLPlusCommands(%q) = %q, want %q", tc.script, got, tc.want)
		}
		if len(got) != len(tc.script) {
			t.Errorf("withoutSQLPlusCommands(%q) changed the length", tc.script)
		}
	}
}

// TestOpenAppliesTLSConfig holds go-ora to the caller's TLS configuration: it
// verifies each server it dials against that server's own name, and no
// parameter turns the caller's TLS off.
func TestOpenAppliesTLSConfig(t *testing.T) {
	server, client, pool := tlsPair(t)
	plain := &tls.Config{Certificates: []tls.Certificate{server}}
	mutual := &tls.Config{Certificates: []tls.Certificate{server}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pool}
	const badName = "x509: cannot validate certificate for 127.0.0.1"
	for _, tc := range []struct {
		name   string
		server *tls.Config
		client *tls.Config
		host   string
		// toServer sends the connection to a SERVER address that names localhost.
		toServer bool
		params   map[string]string
		// wantErr is the client's error, and wantServerErr the listener's; empty
		// means the handshake succeeds.
		wantErr, wantServerErr string
		wantPeer               string
	}{
		{name: "no TLS", server: plain, wantServerErr: "first record does not look like a TLS handshake"},
		{name: "no verification", server: plain, client: &tls.Config{InsecureSkipVerify: true}, host: "127.0.0.1"},
		{name: "a name in the certificate", server: plain, client: &tls.Config{RootCAs: pool}},
		{name: "a name the certificate does not list", server: plain, client: &tls.Config{RootCAs: pool}, host: "127.0.0.1", wantErr: badName},
		{name: "an unrelated authority", server: plain, client: &tls.Config{RootCAs: x509.NewCertPool()}, wantErr: "x509: certificate signed by unknown authority"},
		{name: "a SERVER address", server: plain, client: &tls.Config{RootCAs: pool}, host: "127.0.0.1", toServer: true},
		{name: "a client certificate", server: mutual, client: &tls.Config{RootCAs: pool, Certificates: []tls.Certificate{client}}, wantPeer: "client"},
		{name: "no client certificate", server: mutual, client: &tls.Config{RootCAs: pool}, wantServerErr: "client didn't provide a certificate"},
		{name: "SSL=FALSE", server: plain, client: &tls.Config{RootCAs: pool}, params: map[string]string{"ssl": "FALSE"}},
		{name: "SSL VERIFY=FALSE", server: plain, client: &tls.Config{RootCAs: pool}, host: "127.0.0.1", params: map[string]string{"SSL VERIFY": "FALSE"}, wantErr: badName},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port, handshakes := listenTLS(t, tc.server)
			cfg := omnidriver.Config{Host: cmp.Or(tc.host, "localhost"), Port: port, User: "scott", Password: "tiger", Params: map[string]string{"SERVICE_NAME": "ORCLPDB1"}}
			maps.Copy(cfg.Params, tc.params)
			if tc.toServer {
				cfg.Port = closedPort(t)
				cfg.Params["SERVER"] = "localhost:" + port
			}
			if tc.client != nil {
				cfg.TLS = func(string) (*tls.Config, error) { return tc.client, nil }
			}
			d, err := Open(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			// The listener closes the connection after the handshake, so the ping
			// never succeeds.
			if err := d.Ping(ctx); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Ping error = %v, want %q", err, tc.wantErr)
			}
			select {
			case got := <-handshakes:
				if wantFailure := tc.wantErr != "" || tc.wantServerErr != ""; (got.err != nil) != wantFailure {
					t.Errorf("handshake error = %v, want failure %t", got.err, wantFailure)
				}
				if got.err != nil && !strings.Contains(got.err.Error(), tc.wantServerErr) {
					t.Errorf("handshake error = %v, want %q", got.err, tc.wantServerErr)
				}
				if got.peer != tc.wantPeer {
					t.Errorf("client certificate = %q, want %q", got.peer, tc.wantPeer)
				}
			case <-ctx.Done():
				t.Error("no connection reached the listener")
			}
		})
	}
}

// tlsPair returns a certificate for localhost, a client certificate, and the
// pool of the authority that signed both.
func tlsPair(t *testing.T) (server, client tls.Certificate, pool *x509.CertPool) {
	t.Helper()
	issue := func(template, parent *x509.Certificate, parentKey *ecdsa.PrivateKey) tls.Certificate {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		template.SerialNumber = big.NewInt(1)
		template.NotBefore, template.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
		if parent == nil {
			parent, parentKey = template, key
		}
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, parentKey)
		if err != nil {
			t.Fatal(err)
		}
		leaf, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
	}
	ca := issue(&x509.Certificate{Subject: pkix.Name{CommonName: "ca"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}, nil, nil)
	caKey := ca.PrivateKey.(*ecdsa.PrivateKey)
	server = issue(&x509.Certificate{DNSNames: []string{"localhost"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}, ca.Leaf, caKey)
	client = issue(&x509.Certificate{Subject: pkix.Name{CommonName: "client"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}, ca.Leaf, caKey)
	pool = x509.NewCertPool()
	pool.AddCert(ca.Leaf)
	return server, client, pool
}

type tlsHandshake struct {
	err error
	// peer is the common name of the client certificate, if one was presented.
	peer string
}

// listenTLS stands in for an Oracle TCPS port: it reports each handshake and
// closes the connection.
func listenTLS(t *testing.T, config *tls.Config) (port string, handshakes <-chan tlsHandshake) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	results := make(chan tlsHandshake, 32)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				tlsConn := tls.Server(conn, config)
				defer tlsConn.Close()
				_ = tlsConn.SetDeadline(time.Now().Add(10 * time.Second))
				result := tlsHandshake{err: tlsConn.Handshake()}
				if peers := tlsConn.ConnectionState().PeerCertificates; len(peers) > 0 {
					result.peer = peers[0].Subject.CommonName
				}
				select {
				case results <- result:
				default:
				}
			}()
		}
	}()
	_, port, err = net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port, results
}

// closedPort returns a port nothing listens on.
func closedPort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	_ = listener.Close()
	return port
}
