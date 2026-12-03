package driver

import (
	"crypto/tls"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cosmosdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

func TestEmulatorDefaults(t *testing.T) {
	cfg, opts := emulatorDefaults(driver.Config{}, Options{Emulator: true})
	require.Equal(t, AuthMasterKey, opts.Auth)
	require.Equal(t, testcontainer.EmulatorKey, cfg.Password)
	tlsConfig, err := cfg.TLS("localhost")
	require.NoError(t, err)
	require.True(t, tlsConfig.InsecureSkipVerify)
	require.Equal(t, uint16(tls.VersionTLS12), tlsConfig.MinVersion)

	// What the caller set is kept.
	callerTLS := func(string) (*tls.Config, error) { return &tls.Config{ServerName: "caller"}, nil }
	cfg, opts = emulatorDefaults(driver.Config{
		User:     "client",
		Password: "secret",
		TLS:      callerTLS,
	}, Options{Emulator: true, Auth: AuthClientSecret, TenantID: "tenant"})
	require.Equal(t, AuthClientSecret, opts.Auth)
	require.Equal(t, "secret", cfg.Password)
	tlsConfig, err = cfg.TLS("localhost")
	require.NoError(t, err)
	require.Equal(t, "caller", tlsConfig.ServerName)
}
