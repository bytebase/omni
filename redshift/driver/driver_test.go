package driver

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bytebase/omni/driver"
)

// TestConnConfigBuildsTheConnection covers the settings Open hands pgx: which
// ones are required, which have a default, and how a caller's TLS, Dial and
// Params reach the connection. None of it needs a server.
func TestConnConfigBuildsTheConnection(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  driver.Config
		want func(t *testing.T, got *pgx.ConnConfig)
	}{
		{
			name: "the default database is Redshift's own",
			cfg:  driver.Config{User: "dba", Host: "redshift.example.com", Port: "5439"},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.Database != "dev" {
					t.Errorf("Database = %q, want %q", got.Database, "dev")
				}
				if got.User != "dba" {
					t.Errorf("User = %q, want dba", got.User)
				}
				if got.RuntimeParams["default_transaction_read_only"] != "" {
					t.Error("the session was made read-only without ReadOnly")
				}
			},
		},
		{
			name: "the caller's database, password and host list are kept whole",
			cfg: driver.Config{
				User:     "dba",
				Password: "s3cret",
				Host:     "one.example.com,two.example.com",
				Port:     "5439,5440",
				Database: "analytics",
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.Database != "analytics" {
					t.Errorf("Database = %q, want analytics", got.Database)
				}
				if got.Password != "s3cret" {
					t.Errorf("Password = %q", got.Password)
				}
				if got.Host != "one.example.com" || got.Port != 5439 {
					t.Errorf("host = %q:%d, want one.example.com:5439", got.Host, got.Port)
				}
				if len(got.Fallbacks) == 0 {
					t.Fatal("the second host is not a fallback")
				}
			},
		},
		{
			name: "TLS is required and supplied for every host the driver dials",
			cfg: driver.Config{
				User:   "dba",
				Host:   "one.example.com,two.example.com",
				Port:   "5439",
				Params: map[string]string{"sslmode": "prefer"},
				TLS: func(host string) (*tls.Config, error) {
					return &tls.Config{ServerName: host}, nil
				},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.TLSConfig == nil || got.TLSConfig.ServerName != "one.example.com" {
					t.Errorf("TLSConfig = %v, want one.example.com's", got.TLSConfig)
				}
				// sslmode=prefer adds a plaintext attempt per host; every host
				// is dialed once, with the caller's TLS.
				if len(got.Fallbacks) == 0 {
					t.Fatal("no fallback was configured")
				}
				for _, fallback := range got.Fallbacks {
					if fallback.TLSConfig == nil || fallback.TLSConfig.ServerName != fallback.Host {
						t.Errorf("%s:%d dialed with %v, want the caller's TLS for %s",
							fallback.Host, fallback.Port, fallback.TLSConfig, fallback.Host)
					}
				}
			},
		},
		{
			name: "a dialer that names its own endpoint needs no host",
			cfg: driver.Config{
				User: "dba",
				Dial: func(context.Context, string, string) (net.Conn, error) { return nil, nil },
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.DialFunc == nil {
					t.Error("DialFunc is not the caller's dialer")
				}
			},
		},
		{
			name: "read-only is a session default",
			cfg:  driver.Config{User: "dba", Host: "redshift.example.com", Port: "5439", ReadOnly: true},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.RuntimeParams["default_transaction_read_only"] != "true" {
					t.Errorf("default_transaction_read_only = %q, want true", got.RuntimeParams["default_transaction_read_only"])
				}
			},
		},
		{
			name: "a datashare database is not made read-only",
			cfg: driver.Config{
				User:     "dba",
				Host:     "redshift.example.com",
				Port:     "5439",
				ReadOnly: true,
				Options:  Options{Datashare: true},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if _, ok := got.RuntimeParams["default_transaction_read_only"]; ok {
					t.Error("a datashare database was asked for a read-only session")
				}
			},
		},
		{
			name: "a dbname in Params is the database",
			cfg: driver.Config{
				User:     "dba",
				Host:     "redshift.example.com",
				Port:     "5439",
				Database: "dev",
				Params:   map[string]string{"dbname": "analytics"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.Database != "analytics" {
					t.Errorf("Database = %q, want analytics: Params are applied last", got.Database)
				}
			},
		},
		{
			name: "a user and a password in Params are the login",
			cfg: driver.Config{
				User:     "dba",
				Password: "configured",
				Host:     "redshift.example.com",
				Port:     "5439",
				Params:   map[string]string{"user": "loader", "password": "'fr0m-par4ms'"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.User != "loader" {
					t.Errorf("User = %q, want loader: Params are applied last", got.User)
				}
				if got.Password != "fr0m-par4ms" {
					t.Errorf("Password = %q, want the libpq value decoded", got.Password)
				}
			},
		},
		{
			name: "a user in Params needs no Config user",
			cfg: driver.Config{
				Host:   "redshift.example.com",
				Port:   "5439",
				Params: map[string]string{"user": "loader"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.User != "loader" {
					t.Errorf("User = %q, want loader", got.User)
				}
			},
		},
		{
			name: "a quoted dbname in Params is read as pgx reads it",
			cfg: driver.Config{
				User:     "dba",
				Host:     "redshift.example.com",
				Port:     "5439",
				Database: "dev",
				Params:   map[string]string{"dbname": "'analytics'"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.Database != "analytics" {
					t.Errorf("Database = %q, want analytics: the libpq value is quoted, and pgx decodes it", got.Database)
				}
			},
		},
		{
			name: "the application name and Params reach the session",
			cfg: driver.Config{
				User:            "dba",
				Host:            "redshift.example.com",
				Port:            "5439",
				ApplicationName: "bytebase",
				Params:          map[string]string{"search_path": "app"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.RuntimeParams["application_name"] != "bytebase" {
					t.Errorf("application_name = %q, want bytebase", got.RuntimeParams["application_name"])
				}
				if got.RuntimeParams["search_path"] != "app" {
					t.Errorf("search_path = %q, want app", got.RuntimeParams["search_path"])
				}
			},
		},
		{
			name: "queries run as simple statements unless Params say otherwise",
			cfg:  driver.Config{User: "dba", Host: "redshift.example.com", Port: "5439"},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.DefaultQueryExecMode != pgx.QueryExecModeExec {
					t.Errorf("DefaultQueryExecMode = %v, want exec", got.DefaultQueryExecMode)
				}
				if got.StatementCacheCapacity != 0 {
					t.Errorf("StatementCacheCapacity = %d, want 0", got.StatementCacheCapacity)
				}
			},
		},
		{
			name: "a Params execution mode overrides the default",
			cfg: driver.Config{
				User:   "dba",
				Host:   "redshift.example.com",
				Port:   "5439",
				Params: map[string]string{"default_query_exec_mode": "simple_protocol", "statement_cache_capacity": "512"},
			},
			want: func(t *testing.T, got *pgx.ConnConfig) {
				if got.DefaultQueryExecMode != pgx.QueryExecModeSimpleProtocol {
					t.Errorf("DefaultQueryExecMode = %v, want simple protocol", got.DefaultQueryExecMode)
				}
				if got.StatementCacheCapacity != 512 {
					t.Errorf("StatementCacheCapacity = %d, want 512", got.StatementCacheCapacity)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := connConfig(tc.cfg, optionsOf(t, tc.cfg))
			if err != nil {
				t.Fatalf("connConfig: %v", err)
			}
			tc.want(t, got)
		})
	}
}

// TestConnConfigRefusesWhatCannotNameAServer covers the values Open refuses
// rather than letting pgx fall back to this machine's socket or port 5432.
func TestConnConfigRefusesWhatCannotNameAServer(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cfg     driver.Config
		wantErr string
	}{
		{
			name:    "no user",
			cfg:     driver.Config{Host: "redshift.example.com", Port: "5439"},
			wantErr: "user must be set",
		},
		{
			name:    "a blank host",
			cfg:     driver.Config{User: "dba", Host: "  ", Port: "5439"},
			wantErr: "host must be set",
		},
		{
			name:    "a blank port",
			cfg:     driver.Config{User: "dba", Host: "redshift.example.com"},
			wantErr: "port must be set",
		},
		{
			// A value holding a keyword must not be read as one.
			name:    "a port naming another host",
			cfg:     driver.Config{User: "dba", Host: "redshift.example.com", Port: "5439 host=other.example.com"},
			wantErr: "invalid port",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := connConfig(tc.cfg, optionsOf(t, tc.cfg))
			if err == nil {
				t.Fatal("connConfig accepted the configuration")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %q, want it to hold %q", err, tc.wantErr)
			}
		})
	}
}

// TestOpenReportsADatashare checks that Open, which reaches no server, records
// the database's kind for the sync, the queries and Execute to read.
func TestOpenReportsADatashare(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options any
		want    bool
	}{
		{name: "unset"},
		{name: "true", options: Options{Datashare: true}, want: true},
		{name: "false", options: Options{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := driver.Config{
				User:     "dba",
				Host:     "redshift.example.com",
				Port:     "5439",
				Database: "shared",
				Options:  tc.options,
			}
			d, err := Open(context.Background(), cfg)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer d.Close()
			if d.datashare != tc.want {
				t.Errorf("datashare = %v, want %v", d.datashare, tc.want)
			}
			if d.databaseName != "shared" {
				t.Errorf("databaseName = %q, want shared", d.databaseName)
			}
		})
	}
}

// optionsOf is the Options cfg carries, as Open reads them.
func optionsOf(t *testing.T, cfg driver.Config) Options {
	t.Helper()
	opts, err := driver.OptionsOf[Options](cfg)
	if err != nil {
		t.Fatal(err)
	}
	return opts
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
