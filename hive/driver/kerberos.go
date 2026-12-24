package driver

import (
	"context"
	sqldriver "database/sql/driver"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	gohive "github.com/beltran/gohive/v2"
)

// Options are Hive's own settings, passed as driver.Config.Options.
type Options struct {
	// Kerberos logs in to HiveServer2 as a principal over SASL GSSAPI, in
	// place of the auth parameter. The service parameter defaults to the
	// principal's Primary.
	Kerberos *Kerberos
}

// Kerberos is a principal's keytab login: {Primary}/{Instance}@{Realm}, or
// {Primary}@{Realm} with no Instance.
type Kerberos struct {
	Primary  string
	Instance string
	Realm    string
	// Keytab is the content of the principal's keytab file.
	Keytab []byte
	// KDCHost and KDCPort name the realm's key distribution center.
	KDCHost string
	KDCPort string
	// KDCTransportProtocol "tcp" makes the login reach the KDC over TCP on
	// macOS, whose Kerberos does not fall back to TCP after UDP.
	KDCTransportProtocol string
}

func (k *Kerberos) principal() string {
	if k.Instance == "" {
		return fmt.Sprintf("%s@%s", k.Primary, k.Realm)
	}
	return fmt.Sprintf("%s/%s@%s", k.Primary, k.Instance, k.Realm)
}

// kerberosLogin serializes Kerberos logins in the process. KRB5_CONFIG and
// KRB5CCNAME are process-wide and a connection's GSSAPI exchange reads both, so
// a login holds this until its connection is established.
var kerberosLogin = make(chan struct{}, 1)

// kerberosConnector logs in before each connection it opens, so a pooled
// connection never authenticates as another driver's principal.
type kerberosConnector struct {
	*gohive.HiveConnector
	login *Kerberos
}

func (c kerberosConnector) Connect(ctx context.Context) (sqldriver.Conn, error) {
	select {
	case kerberosLogin <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-kerberosLogin }()
	defer keepEnv("KRB5_CONFIG")()
	defer keepEnv("KRB5CCNAME")()
	// The login's files live in a directory only this process can read, and go
	// once the connection has its security context.
	dir, err := os.MkdirTemp("", "omni-hive-kerberos-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := kinit(ctx, c.login, dir); err != nil {
		return nil, err
	}
	return c.HiveConnector.Connect(ctx)
}

// keepEnv returns a func that puts the environment variable back as it is now,
// unset if it is unset.
func keepEnv(name string) func() {
	value, ok := os.LookupEnv(name)
	return func() {
		if ok {
			_ = os.Setenv(name, value)
		} else {
			_ = os.Unsetenv(name)
		}
	}
}

var (
	domainName = regexp.MustCompile(`^[\w.-]*$`)
	portNumber = regexp.MustCompile(`^\d*$`)
)

// krb5Conf returns the realm's krb5.conf. The format has no escaping, so a value
// that could add a line or a section is refused.
func (k *Kerberos) krb5Conf() (string, error) {
	if !domainName.MatchString(k.Realm) {
		return "", fmt.Errorf("invalid realm %q", k.Realm)
	}
	host := strings.TrimSpace(k.KDCHost)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	// An IPv6 zone can hold any text.
	if addr, err := netip.ParseAddr(host); !domainName.MatchString(host) && (err != nil || addr.Zone() != "") {
		return "", fmt.Errorf("invalid KDC host %q, use a host name or an IP address", k.KDCHost)
	}
	port := strings.TrimSpace(k.KDCPort)
	if !portNumber.MatchString(port) {
		return "", fmt.Errorf("invalid KDC port %q, use a number", k.KDCPort)
	}
	protocol := ""
	if k.KDCTransportProtocol == "tcp" && runtime.GOOS == "darwin" {
		protocol = "tcp/"
	}
	return fmt.Sprintf("[libdefaults]\n\tdefault_realm = %s\n[realms]\n\t%s = {\n\t\tkdc = %s%s\n\t}\n",
		k.Realm, k.Realm, protocol, net.JoinHostPort(host, port)), nil
}

// kinit writes the realm's krb5.conf into dir, points KRB5_CONFIG and a
// credential cache in dir at it, and obtains the principal's ticket from its
// keytab. The caller holds kerberosLogin.
func kinit(ctx context.Context, k *Kerberos, dir string) error {
	conf, err := k.krb5Conf()
	if err != nil {
		return err
	}
	confPath := filepath.Join(dir, "krb5.conf")
	if err := os.WriteFile(confPath, []byte(conf), 0o600); err != nil {
		return err
	}
	keytabPath := filepath.Join(dir, "login.keytab")
	if err := os.WriteFile(keytabPath, k.Keytab, 0o600); err != nil {
		return err
	}
	if err := os.Setenv("KRB5_CONFIG", confPath); err != nil {
		return err
	}
	if err := os.Setenv("KRB5CCNAME", "FILE:"+filepath.Join(dir, "ccache")); err != nil {
		return err
	}
	if output, err := exec.CommandContext(ctx, "kinit", "-kt", keytabPath, k.principal()).CombinedOutput(); err != nil {
		return fmt.Errorf("kinit %s: %w: %s", k.principal(), err, output)
	}
	return nil
}
