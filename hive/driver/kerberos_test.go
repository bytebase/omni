package driver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeKinit puts a kinit on PATH that records its arguments, the krb5.conf
// KRB5_CONFIG names and the keytab it is given, then exits with code.
func fakeKinit(t *testing.T, code string) (record string) {
	bin := t.TempDir()
	record = filepath.Join(t.TempDir(), "record")
	script := "#!/bin/sh\n" +
		`printf '%s\n' "$@" > ` + record + "\n" +
		`cat "$KRB5_CONFIG" >> ` + record + "\n" +
		`cat "$2" >> ` + record + "\n" +
		"echo refused >&2\nexit " + code + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "kinit"), []byte(script), 0o700))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KRB5_CONFIG", "")
	t.Setenv("TMPDIR", t.TempDir())
	return record
}

func TestKinit(t *testing.T) {
	record := fakeKinit(t, "0")
	login := &Kerberos{
		Primary: "etl", Instance: "host1", Realm: "EXAMPLE.COM",
		Keytab:  []byte("keytab-bytes\n"),
		KDCHost: "kdc.example.com", KDCPort: "88",
	}
	require.NoError(t, kinit(context.Background(), login))

	got, err := os.ReadFile(record)
	require.NoError(t, err)
	keytab := filepath.Join(os.TempDir(), "omni-hive-kerberos", "login.keytab")
	require.Equal(t, "-kt\n"+keytab+"\netl/host1@EXAMPLE.COM\n"+
		"[libdefaults]\n\tdefault_realm = EXAMPLE.COM\n[realms]\n\tEXAMPLE.COM = {\n\t\tkdc = kdc.example.com:88\n\t}\n"+
		"keytab-bytes\n", string(got))
	require.Equal(t, filepath.Join(os.TempDir(), "omni-hive-kerberos", "krb5.conf"), os.Getenv("KRB5_CONFIG"))
	require.NoFileExists(t, keytab)
}

func TestKinitFailure(t *testing.T) {
	fakeKinit(t, "1")
	err := kinit(context.Background(), &Kerberos{Primary: "etl", Realm: "EXAMPLE.COM"})
	require.ErrorContains(t, err, "kinit etl@EXAMPLE.COM")
	require.ErrorContains(t, err, "refused")
	require.NoFileExists(t, filepath.Join(os.TempDir(), "omni-hive-kerberos", "login.keytab"))
}
