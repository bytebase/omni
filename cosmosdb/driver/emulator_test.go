package driver

import (
	"crypto/tls"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cosmosdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

func TestEmulatorDefaults(t *testing.T) {
	cfg := emulatorDefaults(driver.Config{Params: map[string]string{ParamEmulator: "true"}})
	require.Equal(t, AuthMasterKey, cfg.Params[ParamAuth])
	require.Equal(t, testcontainer.EmulatorKey, cfg.Password)
	tlsConfig, err := cfg.TLS("localhost")
	require.NoError(t, err)
	require.True(t, tlsConfig.InsecureSkipVerify)
	require.Equal(t, uint16(tls.VersionTLS12), tlsConfig.MinVersion)

	// What the caller set is kept.
	callerTLS := func(string) (*tls.Config, error) { return &tls.Config{ServerName: "caller"}, nil }
	cfg = emulatorDefaults(driver.Config{
		User:     "client",
		Password: "secret",
		TLS:      callerTLS,
		Params:   map[string]string{ParamEmulator: "true", ParamAuth: AuthClientSecret, ParamTenantID: "tenant"},
	})
	require.Equal(t, AuthClientSecret, cfg.Params[ParamAuth])
	require.Equal(t, "secret", cfg.Password)
	tlsConfig, err = cfg.TLS("localhost")
	require.NoError(t, err)
	require.Equal(t, "caller", tlsConfig.ServerName)

	// The caller's map is not written to.
	params := map[string]string{ParamEmulator: "true"}
	emulatorDefaults(driver.Config{Params: params})
	require.NotContains(t, params, ParamAuth)
}
