package driver

import (
	"context"
	sqldriver "database/sql/driver"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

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

// kerberosMu serializes Kerberos logins in the process. kinit writes the
// process's default credential cache and KRB5_CONFIG is process-wide, and both
// are read during a connection's GSSAPI exchange, so a login holds the lock
// until its connection is established.
var kerberosMu sync.Mutex

// kerberosConnector logs in before each connection it opens, so a pooled
// connection never authenticates as another driver's principal.
type kerberosConnector struct {
	*gohive.HiveConnector
	login *Kerberos
}

func (c kerberosConnector) Connect(ctx context.Context) (sqldriver.Conn, error) {
	kerberosMu.Lock()
	defer kerberosMu.Unlock()
	if err := kinit(ctx, c.login); err != nil {
		return nil, err
	}
	return c.HiveConnector.Connect(ctx)
}

// kinit writes the realm's krb5.conf, points KRB5_CONFIG at it, and obtains
// the principal's ticket from its keytab. The caller holds kerberosMu.
func kinit(ctx context.Context, k *Kerberos) error {
	dir := filepath.Join(os.TempDir(), "omni-hive-kerberos")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	protocol := ""
	if k.KDCTransportProtocol == "tcp" && runtime.GOOS == "darwin" {
		protocol = "tcp/"
	}
	conf := fmt.Sprintf("[libdefaults]\n\tdefault_realm = %s\n[realms]\n\t%s = {\n\t\tkdc = %s%s:%s\n\t}\n",
		k.Realm, k.Realm, protocol, k.KDCHost, k.KDCPort)
	confPath := filepath.Join(dir, "krb5.conf")
	if err := os.WriteFile(confPath, []byte(conf), 0o600); err != nil {
		return err
	}
	if err := os.Setenv("KRB5_CONFIG", confPath); err != nil {
		return err
	}
	keytabPath := filepath.Join(dir, "login.keytab")
	if err := os.WriteFile(keytabPath, k.Keytab, 0o600); err != nil {
		return err
	}
	defer os.Remove(keytabPath)
	if output, err := exec.CommandContext(ctx, "kinit", "-kt", keytabPath, k.principal()).CombinedOutput(); err != nil {
		return fmt.Errorf("kinit %s: %w: %s", k.principal(), err, output)
	}
	return nil
}
