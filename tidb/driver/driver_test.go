package driver

import (
	"context"
	"crypto/tls"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/enginetest/stub"
)

func baseConfig() driver.Config {
	return driver.Config{User: "dba", Host: "db.example.com", Port: "4000"}
}

func TestConnConfigApplicationName(t *testing.T) {
	tests := []struct {
		name    string
		appName string
		attrs   string
		want    string
	}{
		{name: "no name", want: ""},
		{name: "a name", appName: "bytebase-taskrun-42", want: "program_name:bytebase-taskrun-42"},
		{name: "a comma would start another attribute", appName: "a,b", want: "program_name:a_b"},
		{name: "after the caller's attributes", appName: "bytebase", attrs: "team:dba", want: "team:dba,program_name:bytebase"},
		{name: "the caller's program_name wins", appName: "bytebase", attrs: "team:dba,program_name:custom", want: "team:dba,program_name:custom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseConfig()
			cfg.ApplicationName = tc.appName
			if tc.attrs != "" {
				cfg.Params = map[string]string{"connectionAttributes": tc.attrs}
			}
			mc, err := connConfig(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if mc.ConnectionAttributes != tc.want {
				t.Errorf("ConnectionAttributes = %q, want %q", mc.ConnectionAttributes, tc.want)
			}
		})
	}
}

func TestConnConfigAndSupportsCheckConstraint(t *testing.T) {
	mc, err := connConfig(baseConfig())
	if err != nil {
		t.Fatal(err)
	}
	if !mc.MultiStatements || mc.MaxAllowedPacket != 0 || mc.Addr != "db.example.com:4000" {
		t.Fatalf("unexpected defaults: %+v", mc)
	}

	noUser := baseConfig()
	noUser.User = ""
	if _, err := connConfig(noUser); err == nil || err.Error() != "user must be set" {
		t.Errorf("no user: err = %v, want user must be set", err)
	}

	for _, key := range []string{"allowAllFiles", "ALLOWALLFILES", " allowAllFiles "} {
		bad := baseConfig()
		bad.Params = map[string]string{key: "true"}
		if _, err := connConfig(bad); err == nil {
			t.Errorf("accepted %q", key)
		}
	}

	tlsCfg := baseConfig()
	tlsCfg.Params = map[string]string{"tls": "false", "allowFallbackToPlaintext": "true"}
	tlsCfg.TLS = func(host string) (*tls.Config, error) { return &tls.Config{ServerName: host}, nil }
	mcTLS, err := connConfig(tlsCfg)
	if err != nil || mcTLS.TLS == nil || mcTLS.TLS.ServerName != "db.example.com" || mcTLS.AllowFallbackToPlaintext {
		t.Fatalf("TLS config = %+v, err = %v", mcTLS, err)
	}

	paramTLS := baseConfig()
	paramTLS.Params = map[string]string{"tls": "true"}
	mcParam, err := connConfig(paramTLS)
	if err != nil || mcParam.TLS == nil || mcParam.TLS.ServerName != "db.example.com" {
		t.Fatalf("Params tls=true = %+v, err = %v", mcParam, err)
	}

	for _, tc := range []struct {
		ver  string
		want bool
	}{
		{"8.0.11-TiDB-v8.5.5", true},
		{"8.0.11-TiDB-v7.4.0", true},
		{"5.7.25-TiDB-v7.1.0", false},
		{"8.0.11-TiDB-CLOUD.202603.4", true},
		{"5.7.25-TiDB-CLOUD", false},
	} {
		if got := supportsCheckConstraintTable(tc.ver); got != tc.want {
			t.Errorf("supportsCheckConstraintTable(%q) = %v, want %v", tc.ver, got, tc.want)
		}
	}
}

func TestOpenSyncDatabaseHandshake1049AndKillOnCancel(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	var connNum atomic.Int32
	killed := make(chan string, 2)
	sleepStarted := make(chan struct{})

	appendPacket := func(dst []byte, seq byte, payload []byte) []byte {
		dst = append(dst, byte(len(payload)), byte(len(payload)>>8), byte(len(payload)>>16), seq)
		return append(dst, payload...)
	}
	writePacket := func(conn net.Conn, seq byte, payload []byte) error {
		_, err := conn.Write(appendPacket(nil, seq, payload))
		return err
	}
	// writeRow answers a one-row result set holding vals.
	writeRow := func(c net.Conn, vals ...string) {
		var out []byte
		seq := byte(1)
		out = appendPacket(out, seq, []byte{byte(len(vals))})
		var row []byte
		for _, val := range vals {
			seq++
			out = appendPacket(out, seq, []byte{3, 'd', 'e', 'f', 0, 0, 0, 2, 'i', 'd', 0, 0x0c, 0x21, 0x00, 10, 0, 0, 0, 0xfd, 0x00, 0x00, 0x00, 0x00, 0x00})
			row = append(append(row, byte(len(val))), val...)
		}
		out = appendPacket(out, seq+1, []byte{0xfe, 0, 0, 0x02, 0x00})
		out = appendPacket(out, seq+2, row)
		out = appendPacket(out, seq+3, []byte{0xfe, 0, 0, 0x02, 0x00})
		_, _ = c.Write(out)
	}
	readPacket := func(conn net.Conn) (byte, []byte, error) {
		var hdr [4]byte
		if _, err := io.ReadFull(conn, hdr[:]); err != nil {
			return 0, nil, err
		}
		n := int(hdr[0]) | int(hdr[1])<<8 | int(hdr[2])<<16
		buf := make([]byte, n)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return 0, nil, err
		}
		return hdr[3], buf, nil
	}
	greeting := func() []byte {
		var g []byte
		g = append(g, 0x0a)
		g = append(g, "8.0.11-TiDB-v8.5.5\x00"...)
		g = append(g, 1, 0, 0, 0)
		g = append(g, "12345678"...)
		g = append(g, 0x00, 0x09, 0x82, 0x21, 0x02, 0x00, 0x08, 0x00, 21)
		g = append(g, make([]byte, 10)...)
		g = append(g, "123456789012\x00"...)
		g = append(g, "mysql_native_password\x00"...)
		return g
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			n := connNum.Add(1)
			go func(c net.Conn, _ int32) {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
				if err := writePacket(c, 0, greeting()); err != nil {
					return
				}
				_, body, err := readPacket(c)
				if err != nil {
					return
				}
				if strings.Contains(string(body), "missing_db") {
					var errPkt []byte
					errPkt = append(errPkt, 0xff, 0x19, 0x04)
					errPkt = append(errPkt, "#42000Unknown database 'missing_db'"...)
					_ = writePacket(c, 2, errPkt)
					return
				}
				if err := writePacket(c, 2, []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00}); err != nil {
					return
				}
				for {
					_, pkt, err := readPacket(c)
					if err != nil || len(pkt) == 0 || pkt[0] == 0x01 {
						return
					}
					if pkt[0] != 0x03 {
						_ = writePacket(c, 1, []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00})
						continue
					}
					sql := string(pkt[1:])
					switch {
					case strings.Contains(sql, "max_allowed_packet"):
						writeRow(c, "67108864")
					case strings.Contains(sql, "CONNECTION_ID()"):
						writeRow(c, "77")
					case strings.Contains(sql, "@@SESSION.sql_mode"):
						writeRow(c, "STRICT_TRANS_TABLES", "utf8mb4")
					case strings.Contains(sql, "SLEEP"):
						close(sleepStarted)
						var b [1]byte
						_, _ = c.Read(b[:])
						return
					case strings.HasPrefix(sql, "KILL QUERY "):
						killed <- sql
						_ = writePacket(c, 1, []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00})
					default:
						_ = writePacket(c, 1, []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00})
					}
				}
			}(conn, n)
		}
	}()

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	dMissing, err := Open(context.Background(), driver.Config{
		Host: host, Port: port, Database: "missing_db", User: "root",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer dMissing.Close()
	_, err = dMissing.SyncDatabase(context.Background())
	var mysqlErr *gomysql.MySQLError
	if !errors.Is(err, driver.ErrNotFound) || !errors.As(err, &mysqlErr) || mysqlErr.Number != 1049 {
		t.Fatalf("missing db SyncDatabase err = %v", err)
	}

	dLive, err := Open(context.Background(), driver.Config{Host: host, Port: port, User: "root"})
	if err != nil {
		t.Fatal(err)
	}
	defer dLive.Close()
	sess, err := dLive.Session(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan []*driver.Result, 1)
	go func() {
		res, _ := sess.Query(ctx, "SELECT SLEEP(30);", driver.QueryOptions{})
		done <- res
	}()
	<-sleepStarted
	cancel()

	select {
	case got := <-killed:
		if got != "KILL QUERY 77" {
			t.Fatalf("kill SQL = %q, want KILL QUERY 77", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("never sent KILL QUERY on context cancel")
	}
	<-done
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
			{timeout: 10 * time.Second, params: map[string]string{"timeout": "0s"}, want: time.Minute},
			{timeout: 10 * time.Second, params: map[string]string{"timeout": "5s"}, want: 5 * time.Second},
		} {
			t.Run(fmt.Sprintf("%s/%s/%v", name, tc.timeout, tc.params), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					d, err := Open(t.Context(), driver.Config{User: "dba", Host: "127.0.0.1", Port: "3306", Dial: dial, ConnectTimeout: tc.timeout, Params: tc.params})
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

// TestShowCreateRequests holds a read of every object to one request for each
// queryBatch of them, and an error to the statement it is about.
func TestShowCreateRequests(t *testing.T) {
	names := make([]string, 2*queryBatch+1)
	for i := range names {
		names[i] = fmt.Sprintf("t%d", i)
	}
	refused := ""
	server := &stub.Server{Answer: func(query string) ([]string, [][]sqldriver.Value, error) {
		if query == refused {
			return nil, nil, errors.New("refused")
		}
		return []string{"Table", "Create Table"}, [][]sqldriver.Value{{"t", query}}, nil
	}}
	db := server.Open(t)
	d := &Driver{db: db, q: db, databaseName: "app"}
	read := 0
	use := func(i int, statement string) {
		if want := "SHOW CREATE TABLE `app`.`" + names[i] + "`"; i != read || statement != want {
			t.Fatalf("answer %d is %q, want %q as answer %d", i, statement, want, read)
		}
		read++
	}
	if err := d.showCreate(context.Background(), "TABLE", names, use); err != nil {
		t.Fatal(err)
	}
	if read != len(names) || len(server.Requests) != 3 {
		t.Errorf("read %d statements in %d requests, want %d in 3", read, len(server.Requests), len(names))
	}

	read, refused = 0, "SHOW CREATE TABLE `app`.`t1500`"
	err := d.showCreate(context.Background(), "TABLE", names, use)
	if read != 1500 || err == nil || !strings.Contains(err.Error(), refused) {
		t.Errorf("read %d statements, then %v; want 1500, then an error naming %s", read, err, refused)
	}
}

// TestInstanceRolesResume holds the read of the accounts to go on after one
// whose grants the server refuses to show.
func TestInstanceRolesResume(t *testing.T) {
	server := &stub.Server{Answer: func(query string) ([]string, [][]sqldriver.Value, error) {
		switch {
		case strings.Contains(query, "FROM mysql.user"):
			return []string{"user", "host"}, [][]sqldriver.Value{{"a", "%"}, {"b", "%"}, {"c", "%"}, {"d", "%"}}, nil
		case query == "SHOW GRANTS FOR 'b'@'%'":
			return nil, nil, errors.New("refused")
		}
		return []string{"Grants"}, [][]sqldriver.Value{{query}}, nil
	}}
	var got []string
	for _, role := range (&Driver{q: server.Open(t)}).getInstanceRoles(context.Background()) {
		got = append(got, role.Name+" "+*role.Attribute)
	}
	want := []string{"'a'@'%' SHOW GRANTS FOR 'a'@'%'", "'c'@'%' SHOW GRANTS FOR 'c'@'%'", "'d'@'%' SHOW GRANTS FOR 'd'@'%'"}
	if !slices.Equal(got, want) {
		t.Errorf("roles = %q, want %q", got, want)
	}
	if len(server.Requests) != 3 {
		t.Errorf("%d requests, want 3: the accounts, their grants, and the grants after the refused one", len(server.Requests))
	}
}
