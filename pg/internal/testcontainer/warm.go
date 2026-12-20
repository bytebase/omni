package testcontainer

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bytebase/omni/enginetest"
)

// Warm returns a server of pin that outlives the test that asked for it:
// the container named name, started when it is not running or runs
// another image. The DDL corpus's trials (pg/internal/ddlcorpus.Try) run on
// such servers, so that trying a few cases does not wait for a server to
// start. Nothing removes it; docker rm -f name does. It is started through
// the docker CLI, since testcontainers removes what it starts when the
// test process ends.
func Warm(ctx context.Context, pin enginetest.Pin, name string, settings ...string) (*Fresh, error) {
	image, _ := docker(ctx, "inspect", "-f", "{{.Config.Image}} {{.State.Running}}", name)
	if image != pin.ImageRef()+" true" {
		_, _ = docker(ctx, "rm", "-f", name)
		args := []string{"run", "-d", "--name", name, "--label", "omni.warm=" + pin.Role,
			"-e", "POSTGRES_PASSWORD=test", "-p", "127.0.0.1::5432", pin.ImageRef(), "postgres"}
		for _, s := range settings {
			args = append(args, "-c", s)
		}
		if out, err := docker(ctx, args...); err != nil {
			return nil, fmt.Errorf("start %s: %v: %s", name, err, out)
		}
	}
	addr, err := docker(ctx, "port", name, "5432/tcp")
	if err != nil {
		return nil, fmt.Errorf("the port of %s: %v: %s", name, err, addr)
	}
	addr, _, _ = strings.Cut(addr, "\n")
	cfg, err := pgx.ParseConfig("postgres://postgres:test@" + addr + "/postgres?sslmode=disable")
	if err != nil {
		return nil, err
	}
	f := &Fresh{Pin: pin, base: cfg}
	// The image's entrypoint initializes the cluster on a server that
	// listens on no TCP port, then starts the real one.
	deadline := time.Now().Add(2 * time.Minute)
	for {
		version, err := serverVersion(ctx, f.Config("postgres"))
		if err == nil {
			if want := Version(pin.Tag); version != want {
				return nil, fmt.Errorf("%s reports %q, but pins.tsv pins PostgreSQL %s (%s)", name, version, want, pin.Tag)
			}
			major, _, _ := strings.Cut(version, ".")
			f.Major, err = strconv.Atoi(major)
			return f, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("%s does not answer: %w", name, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func serverVersion(ctx context.Context, cfg *pgx.ConnConfig) (string, error) {
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	var version string
	err = conn.QueryRow(ctx, "SHOW server_version").Scan(&version)
	return version, err
}

func docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
