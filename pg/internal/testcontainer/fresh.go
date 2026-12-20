package testcontainer

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	tcpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bytebase/omni/enginetest"
)

// A Fresh is a server of its own, started for one recording and removed by
// Terminate, not shared with the tests a tape serves. The DDL corpus
// (pg/internal/ddlcorpus) records each release on two of them at once and
// keeps the answers only when both agree, so neither may hold anything
// another test made.
type Fresh struct {
	Pin   enginetest.Pin
	Major int // the server's major version

	container testcontainers.Container
	base      *pgx.ConnConfig
}

// StartFresh starts a server of pin, with settings passed to postgres as
// "-c name=value" each, and returns it once it answers at the pinned release.
func StartFresh(ctx context.Context, pin enginetest.Pin, settings ...string) (f *Fresh, err error) {
	// See instance.start: testcontainers-go panics when the Docker socket
	// denies access, and a recording reports that instead.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("docker provider panic: %v", r)
		}
	}()
	cmd := []string{"postgres"}
	for _, s := range settings {
		cmd = append(cmd, "-c", s)
	}
	c, err := tcpg.Run(ctx, pin.ImageRef(),
		tcpg.WithDatabase("postgres"),
		tcpg.WithUsername("postgres"),
		tcpg.WithPassword("test"),
		testcontainers.WithCmd(cmd...),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute)),
	)
	f = &Fresh{Pin: pin, container: c}
	if err != nil {
		f.Terminate()
		return nil, err
	}
	if err := CheckDigest(ctx, c, pin.Digest); err != nil {
		f.Terminate()
		return nil, err
	}
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		f.Terminate()
		return nil, err
	}
	if f.base, err = pgx.ParseConfig(dsn); err != nil {
		f.Terminate()
		return nil, err
	}
	conn, err := pgx.ConnectConfig(ctx, f.Config("postgres"))
	if err != nil {
		f.Terminate()
		return nil, err
	}
	defer conn.Close(ctx)
	var version string
	if err := conn.QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil {
		f.Terminate()
		return nil, fmt.Errorf("PostgreSQL does not answer: %w", err)
	}
	if want := Version(pin.Tag); version != want {
		f.Terminate()
		return nil, fmt.Errorf("the server reports %q, but pins.tsv pins PostgreSQL %s (%s)", version, want, pin.Tag)
	}
	major, _, _ := strings.Cut(version, ".")
	if f.Major, err = strconv.Atoi(major); err != nil {
		f.Terminate()
		return nil, fmt.Errorf("the server reports version %q: %w", version, err)
	}
	return f, nil
}

// Config is a superuser's connection to database on the server.
func (f *Fresh) Config(database string) *pgx.ConnConfig {
	cfg := f.base.Copy()
	cfg.Database = database
	return cfg
}

// Terminate removes the server.
func (f *Fresh) Terminate() {
	if f != nil && f.container != nil {
		_ = testcontainers.TerminateContainer(f.container)
	}
}
