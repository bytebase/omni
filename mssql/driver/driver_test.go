package driver

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"

	"github.com/bytebase/omni/driver"
)

func baseConfig() driver.Config {
	return driver.Config{User: "sa", Host: "db.example.com", Port: "1433"}
}

func TestMSSQLConfigDefaults(t *testing.T) {
	config, err := (&Driver{}).mssqlConfig(baseConfig())
	if err != nil {
		t.Fatal(err)
	}
	if config.Host != "db.example.com" || config.Port != 1433 {
		t.Errorf("host %q port %d", config.Host, config.Port)
	}
	if config.User != "sa" || config.Database != "" || config.AppName != "bytebase" {
		t.Errorf("user %q database %q app name %q", config.User, config.Database, config.AppName)
	}
	if config.Encryption != msdsn.EncryptionOff {
		t.Errorf("encryption %d, want off", config.Encryption)
	}
	if got := config.Parameters[msdsn.TrustServerCertificate]; got != "true" {
		t.Errorf("trustservercertificate %q, want the client to accept the server's certificate", got)
	}
	if got := config.Parameters[msdsn.TLSMin]; got != "1.0" {
		t.Errorf("tlsmin %q", got)
	}
}

func TestMSSQLConfigSettings(t *testing.T) {
	cfg := baseConfig()
	cfg.Password = "p@ss/word?x=y&database=other"
	cfg.Database = "sales"
	cfg.ApplicationName = "bytebase-taskrun-7"
	cfg.Params = map[string]string{"Encrypt": "strict", "packet size": "8192"}
	config, err := (&Driver{}).mssqlConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// The credentials never reach the DSN, so a separator in one names nothing.
	if config.User != "sa" || config.Password != cfg.Password || config.Database != "sales" {
		t.Errorf("user %q password %q database %q", config.User, config.Password, config.Database)
	}
	if config.AppName != "bytebase-taskrun-7" {
		t.Errorf("app name %q", config.AppName)
	}
	if config.Encryption != msdsn.EncryptionStrict {
		t.Errorf("encryption %d, want the Params' strict", config.Encryption)
	}
	if got := config.Parameters["packet size"]; got != "8192" {
		t.Errorf("packet size %q", got)
	}
}

func TestMSSQLConfigInstanceAndIPv6(t *testing.T) {
	cfg := baseConfig()
	cfg.Host = `db.example.com\SQLEXPRESS`
	config, err := (&Driver{}).mssqlConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if config.Host != "db.example.com" || config.Instance != "SQLEXPRESS" {
		t.Errorf("host %q instance %q", config.Host, config.Instance)
	}

	ipv6 := baseConfig()
	ipv6.Host = "[2001:db8::1]"
	ipv6.Port = ""
	config, err = (&Driver{}).mssqlConfig(ipv6)
	if err != nil {
		t.Fatal(err)
	}
	if config.Host != "2001:db8::1" || config.Port != 1433 {
		t.Errorf("host %q port %d", config.Host, config.Port)
	}
}

func TestMSSQLConfigTLS(t *testing.T) {
	cfg := baseConfig()
	cfg.Params = map[string]string{"encrypt": "false"}
	var asked string
	cfg.TLS = func(host string) (*tls.Config, error) {
		asked = host
		return &tls.Config{ServerName: host}, nil
	}
	config, err := (&Driver{}).mssqlConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if asked != "db.example.com" || config.TLSConfig == nil || config.TLSConfig.ServerName != "db.example.com" {
		t.Fatalf("TLS asked for %q, config %+v", asked, config.TLSConfig)
	}
	// A caller's TLS cannot be turned off by Params.
	if config.Encryption != msdsn.EncryptionRequired {
		t.Errorf("encryption %d, want required", config.Encryption)
	}
}

// A connection that lets the client build its TLS configuration from the
// parameters must verify the host it dials, not the placeholder the client
// reads the rest of the DSN from.
func TestMSSQLConfigTLSVerifiesTheHost(t *testing.T) {
	cfg := baseConfig()
	cfg.Params = map[string]string{"encrypt": "true"}
	config, err := (&Driver{}).mssqlConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if config.TLSConfig == nil {
		t.Fatal("no TLS configuration")
	}
	if config.TLSConfig.ServerName != "db.example.com" {
		t.Fatalf("TLS verifies %q, want db.example.com", config.TLSConfig.ServerName)
	}

	instance := baseConfig()
	instance.Host = `db.example.com\SQLEXPRESS`
	instance.Params = map[string]string{"encrypt": "true"}
	config, err = (&Driver{}).mssqlConfig(instance)
	if err != nil {
		t.Fatal(err)
	}
	if config.TLSConfig == nil || config.TLSConfig.ServerName != "db.example.com" {
		t.Fatalf("named-instance TLS verifies %+v, want db.example.com", config.TLSConfig)
	}

	// A caller that names the certificate's host keeps it: an alias or an IP
	// address dialed to a server whose certificate names another DNS host
	// still verifies.
	named := baseConfig()
	named.Params = map[string]string{"encrypt": "true", "hostnameincertificate": "sql.example.com"}
	config, err = (&Driver{}).mssqlConfig(named)
	if err != nil {
		t.Fatal(err)
	}
	if config.TLSConfig == nil || config.TLSConfig.ServerName != "sql.example.com" {
		t.Fatalf("TLS verifies %+v, want the caller's sql.example.com", config.TLSConfig)
	}
}

func TestMSSQLConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*driver.Config)
		want string
	}{
		{"blank user", func(c *driver.Config) { c.User = "" }, "user must be set"},
		{"blank host", func(c *driver.Config) { c.Host = "  " }, "host must be set"},
		{"bad port", func(c *driver.Config) { c.Port = "5432 host=other.example.com" }, "invalid port"},
	} {
		cfg := baseConfig()
		tc.edit(&cfg)
		if _, err := (&Driver{}).mssqlConfig(cfg); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestMSSQLConfigDial(t *testing.T) {
	cfg := baseConfig()
	cfg.Dial = func(context.Context, string, string) (net.Conn, error) { return nil, net.ErrClosed }
	d := &Driver{}
	config, err := d.mssqlConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Protocols) != 1 || config.Protocols[0] != d.dialProtocol {
		t.Fatalf("protocols %q, want the registered dialer", config.Protocols)
	}
	if _, ok := msdsn.ProtocolDialers[d.dialProtocol]; !ok {
		t.Fatal("the dialer is not registered")
	}
	d.closeDialer()
	if _, ok := msdsn.ProtocolDialers[d.dialProtocol]; ok {
		t.Fatal("Close kept the dialer registered")
	}
}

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
}

// A token login needs no user, and its provider must reach the client's
// security-token connector rather than stay in this package.
func TestOpenUsesTokenProvider(t *testing.T) {
	cfg := baseConfig()
	cfg.User = ""
	wantToken := "token-for-azure-sql"
	cfg.TokenProvider = func(context.Context) (string, error) { return wantToken, nil }

	original := newSecurityTokenConnector
	defer func() { newSecurityTokenConnector = original }()
	var gotConfig msdsn.Config
	var gotProvider func(context.Context) (string, error)
	newSecurityTokenConnector = func(config msdsn.Config, provider func(context.Context) (string, error)) (*gomssqldb.Connector, error) {
		gotConfig, gotProvider = config, provider
		return gomssqldb.NewConnectorConfig(config), nil
	}

	d, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if gotProvider == nil {
		t.Fatal("the token provider did not reach the client's connector")
	}
	token, err := gotProvider(context.Background())
	if err != nil || token != wantToken {
		t.Fatalf("token %q, err %v, want %q", token, err, wantToken)
	}
	if gotConfig.Host != "db.example.com" || gotConfig.User != "" {
		t.Fatalf("connector host %q user %q, want db.example.com and no user", gotConfig.Host, gotConfig.User)
	}
}

func TestWithParams(t *testing.T) {
	token := func(context.Context) (string, error) { return "", nil }
	for _, tc := range []struct {
		name string
		cfg  driver.Config
		opt  options
		want driver.Config
	}{
		{
			name: "params override the login, the app name and the endpoint",
			cfg: driver.Config{Host: "db.example.com", Port: "1433", User: "sa", Password: "secret", ApplicationName: "bytebase", Params: map[string]string{
				"Server": `other.example.com\SQLEXPRESS`, "Port": "1444", "User ID": "other", "Password": "pw", "App Name": "etl",
			}},
			want: driver.Config{Host: `other.example.com\SQLEXPRESS`, Port: "1444", User: "other", Password: "pw", ApplicationName: "etl"},
		},
		{
			name: "params name the database only where Config names none",
			cfg:  driver.Config{Params: map[string]string{"Database": "other"}},
			want: driver.Config{Database: "other"},
		},
		{
			name: "Config's database stays",
			cfg:  driver.Config{Database: "sales", Params: map[string]string{"Database": "other"}},
			want: driver.Config{Database: "sales"},
		},
		{
			name: "other params reach the client in lower case",
			cfg:  driver.Config{Params: map[string]string{"packet size": "8192", "TLSMin": "1.2"}},
			want: driver.Config{Params: map[string]string{"packet size": "8192", "tlsmin": "1.2"}},
		},
		{
			name: "a token leaves no login",
			cfg:  driver.Config{TokenProvider: token, Params: map[string]string{"FedAuth": "ActiveDirectoryMSI", "User ID": "other", "Password": "other"}},
		},
		{
			name: "params alone encrypt as they say",
			cfg:  driver.Config{Params: map[string]string{"Encrypt": "false", "TrustServerCertificate": "false"}},
			opt:  options{VerifyServerCertificate: true, CA: "ca"},
			want: driver.Config{Params: map[string]string{"encrypt": "false", "trustservercertificate": "false"}},
		},
		{
			name: "encrypted without verification",
			opt:  options{Encrypt: true},
			want: driver.Config{Params: map[string]string{"encrypt": "true", "trustservercertificate": "true"}},
		},
		{
			name: "encrypted and verified",
			opt:  options{Encrypt: true, VerifyServerCertificate: true},
			want: driver.Config{Params: map[string]string{"encrypt": "true", "trustservercertificate": "false"}},
		},
		{
			name: "params cannot turn encryption or verification off",
			cfg:  driver.Config{Params: map[string]string{"encrypt": "disable", "TrustServerCertificate": "true"}},
			opt:  options{Encrypt: true, VerifyServerCertificate: true},
			want: driver.Config{Params: map[string]string{"encrypt": "true", "trustservercertificate": "false"}},
		},
		{
			name: "params can ask for strict encryption and verification",
			cfg:  driver.Config{Params: map[string]string{"Encrypt": "Strict", "trustservercertificate": "false"}},
			opt:  options{Encrypt: true},
			want: driver.Config{Params: map[string]string{"encrypt": "Strict", "trustservercertificate": "false"}},
		},
		{
			name: "the authority replaces a certificate param",
			cfg:  driver.Config{Params: map[string]string{"Certificate": "/tmp/other.pem"}},
			opt:  options{Encrypt: true, CA: "ca"},
			want: driver.Config{Params: map[string]string{"encrypt": "true", "trustservercertificate": "true"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := withParams(tc.cfg, tc.opt)
			if (got.TokenProvider != nil) != (tc.cfg.TokenProvider != nil) {
				t.Error("the token provider changed")
			}
			got.TokenProvider = nil
			if tc.want.Params == nil {
				tc.want.Params = map[string]string{}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("config = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestTakeOptions(t *testing.T) {
	cfg := driver.Config{Params: map[string]string{
		ParamRequireEncryption:       "true",
		ParamVerifyServerCertificate: "true",
		ParamCA:                      "ca",
		"Encrypt":                    "strict",
	}}
	opt, err := takeOptions(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	if want := (options{Encrypt: true, VerifyServerCertificate: true, CA: "ca"}); opt != want {
		t.Errorf("options = %+v, want %+v", opt, want)
	}
	if want := map[string]string{"Encrypt": "strict"}; !reflect.DeepEqual(cfg.Params, want) {
		t.Errorf("params left = %v, want %v", cfg.Params, want)
	}
	if _, err := takeOptions(&driver.Config{Params: map[string]string{ParamRequireEncryption: "on"}}); err == nil {
		t.Error("takeOptions accepted a ParamRequireEncryption that is not a boolean")
	}
}

// TestMSSQLConfigTLSParamsWithCAFile pins how encrypt, trustservercertificate,
// and certificate parameters build msdsn.Config.TLSConfig.
func TestMSSQLConfigTLSParamsWithCAFile(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Omni Test CA"},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, caPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name           string
		params         map[string]string
		opt            options
		wantSkipVerify bool
		wantRootCAs    bool
	}{
		{
			name:        "verified against an authority's PEM",
			opt:         options{Encrypt: true, VerifyServerCertificate: true, CA: string(caPEM)},
			wantRootCAs: true,
		},
		{
			name:        "an authority replaces the certificate path",
			params:      map[string]string{"Certificate": "/nonexistent/other.pem"},
			opt:         options{Encrypt: true, VerifyServerCertificate: true, CA: string(caPEM)},
			wantRootCAs: true,
		},
		{
			name:           "verified against CA file",
			params:         map[string]string{"encrypt": "true", "trustservercertificate": "false", "certificate": caPath},
			wantSkipVerify: false,
			wantRootCAs:    true,
		},
		{
			name:           "verified against system trust",
			params:         map[string]string{"encrypt": "true", "trustservercertificate": "false"},
			wantSkipVerify: false,
			wantRootCAs:    false,
		},
		{
			name:           "encrypted without verification",
			params:         map[string]string{"encrypt": "true", "trustservercertificate": "true", "certificate": caPath},
			wantSkipVerify: true,
			wantRootCAs:    true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseConfig()
			cfg.Params = tc.params
			got, err := (&Driver{}).clientConfig(cfg, tc.opt)
			if err != nil {
				t.Fatal(err)
			}
			if got.Encryption != msdsn.EncryptionRequired {
				t.Errorf("encryption = %d, want required", got.Encryption)
			}
			if got.TLSConfig == nil {
				t.Fatal("TLSConfig is nil")
			}
			if got.TLSConfig.InsecureSkipVerify != tc.wantSkipVerify {
				t.Errorf("InsecureSkipVerify = %v, want %v", got.TLSConfig.InsecureSkipVerify, tc.wantSkipVerify)
			}
			if (got.TLSConfig.RootCAs != nil) != tc.wantRootCAs {
				t.Errorf("RootCAs present = %v, want %v", got.TLSConfig.RootCAs != nil, tc.wantRootCAs)
			}
			if got.TLSConfig.ServerName != "db.example.com" {
				t.Errorf("ServerName = %q, want db.example.com", got.TLSConfig.ServerName)
			}
			if len(tc.opt.CA) > 0 {
				if _, err := ca.Verify(x509.VerifyOptions{Roots: got.TLSConfig.RootCAs}); err != nil {
					t.Errorf("the authority is not among the roots: %v", err)
				}
			}
		})
	}

	pinned := baseConfig()
	pinned.Params = map[string]string{"ServerCertificate": caPath}
	if _, err := (&Driver{}).clientConfig(pinned, options{Encrypt: true, CA: string(caPEM)}); err == nil {
		t.Error("an authority beside a pinned server certificate was accepted")
	}
}
