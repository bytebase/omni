package driver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeKinit puts a kinit on PATH that records its arguments, the credential
// cache it would write, the krb5.conf KRB5_CONFIG names and the keytab it is
// given, then exits with code.
func fakeKinit(t *testing.T, code string) (record string) {
	bin := t.TempDir()
	record = filepath.Join(t.TempDir(), "record")
	script := "#!/bin/sh\n" +
		`printf '%s\n' "$@" "$KRB5CCNAME" > ` + record + "\n" +
		`cat "$KRB5_CONFIG" "$2" >> ` + record + "\n" +
		"echo refused >&2\nexit " + code + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "kinit"), []byte(script), 0o700))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KRB5_CONFIG", "")
	t.Setenv("KRB5CCNAME", "")
	return record
}

func TestKinit(t *testing.T) {
	record := fakeKinit(t, "0")
	dir := t.TempDir()
	login := &Kerberos{
		Primary: "etl", Instance: "host1", Realm: "EXAMPLE.COM",
		Keytab:  []byte("keytab-bytes\n"),
		KDCHost: "kdc.example.com", KDCPort: "88",
	}
	require.NoError(t, kinit(context.Background(), login, dir))

	got, err := os.ReadFile(record)
	require.NoError(t, err)
	require.Equal(t, "-kt\n"+filepath.Join(dir, "login.keytab")+"\netl/host1@EXAMPLE.COM\nFILE:"+filepath.Join(dir, "ccache")+"\n"+
		"[libdefaults]\n\tdefault_realm = EXAMPLE.COM\n[realms]\n\tEXAMPLE.COM = {\n\t\tkdc = kdc.example.com:88\n\t}\n"+
		"keytab-bytes\n", string(got))
	require.Equal(t, filepath.Join(dir, "krb5.conf"), os.Getenv("KRB5_CONFIG"))
}

func TestKinitChecksConfigValues(t *testing.T) {
	record := fakeKinit(t, "0")
	for _, tc := range []struct{ realm, host, port, want string }{
		{realm: "EXAMPLE.COM", host: " kdc_1.example.com. ", port: " 88 ", want: "kdc = kdc_1.example.com.:88\n"},
		{realm: "EXAMPLE.COM", host: "192.0.2.1", port: "88", want: "kdc = 192.0.2.1:88\n"},
		{realm: "EXAMPLE.COM", host: "2001:db8::1", port: "88", want: "kdc = [2001:db8::1]:88\n"},
		{realm: "EXAMPLE.COM", host: "[2001:db8::1]", port: "88", want: "kdc = [2001:db8::1]:88\n"},
	} {
		login := &Kerberos{Primary: "etl", Realm: tc.realm, KDCHost: tc.host, KDCPort: tc.port}
		require.NoError(t, kinit(context.Background(), login, t.TempDir()))
		got, err := os.ReadFile(record)
		require.NoError(t, err)
		require.Contains(t, string(got), tc.want)
	}
	for _, tc := range []struct{ realm, host, port, want string }{
		{realm: "EXAMPLE.COM\n[plugins]", host: "kdc", port: "88", want: "invalid realm"},
		{realm: "EXAMPLE.COM = {", host: "kdc", port: "88", want: "invalid realm"},
		{realm: "EXAMPLE.COM", host: "kdc:88\n}\n[plugins]\nx", port: "88", want: "invalid KDC host"},
		{realm: "EXAMPLE.COM", host: "kdc }", port: "88", want: "invalid KDC host"},
		{realm: "EXAMPLE.COM", host: "fe80::1%x\n[plugins]", port: "88", want: "invalid KDC host"},
		{realm: "EXAMPLE.COM", host: "kdc", port: "88\n}\n[plugins]", want: "invalid KDC port"},
	} {
		login := &Kerberos{Primary: "etl", Realm: tc.realm, KDCHost: tc.host, KDCPort: tc.port}
		require.ErrorContains(t, kinit(context.Background(), login, t.TempDir()), tc.want)
	}
}

func TestKinitFailure(t *testing.T) {
	fakeKinit(t, "1")
	err := kinit(context.Background(), &Kerberos{Primary: "etl", Realm: "EXAMPLE.COM"}, t.TempDir())
	require.ErrorContains(t, err, "kinit etl@EXAMPLE.COM")
	require.ErrorContains(t, err, "refused")
}

func TestKerberosConnectCleansUp(t *testing.T) {
	fakeKinit(t, "1")
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("KRB5CCNAME", "FILE:/var/run/app.ccache")
	require.NoError(t, os.Unsetenv("KRB5_CONFIG"))
	_, err := kerberosConnector{login: &Kerberos{Primary: "etl", Realm: "EXAMPLE.COM", Keytab: []byte("k")}}.Connect(context.Background())
	require.ErrorContains(t, err, "refused")
	left, err := os.ReadDir(os.TempDir())
	require.NoError(t, err)
	require.Empty(t, left)
	require.Equal(t, "FILE:/var/run/app.ccache", os.Getenv("KRB5CCNAME"))
	_, set := os.LookupEnv("KRB5_CONFIG")
	require.False(t, set)
}

func TestKerberosConnectWaitsOnlyAsLongAsItsContext(t *testing.T) {
	kerberosLogin <- struct{}{}
	defer func() { <-kerberosLogin }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := kerberosConnector{login: &Kerberos{}}.Connect(ctx)
	require.ErrorIs(t, err, context.Canceled)
}
