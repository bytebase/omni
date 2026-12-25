package testcontainer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bytebase/omni/enginetest"
)

// A Fresh is a server of its own, started for one recording of the DDL
// corpus (mariadb/internal/ddlcorpus) and removed by Terminate, not shared
// with the tests a tape serves. It starts from an empty data directory on a
// tmpfs and reads no option file, since the images' set the character set on
// some releases and not on others.
type Fresh struct {
	Pin     enginetest.Pin
	Version string // VERSION(), as the server reports it
	// LogDir is a host directory mounted at /trace, where the server writes
	// its error log (error.log).
	LogDir string

	container testcontainers.Container
	config    *mysql.Config
}

// FreshOptions are how a fresh server starts.
type FreshOptions struct {
	// Memory is the most memory the container may take, in bytes, its tmpfs
	// and gdb included. It gets no swap, so a server that grows past it dies
	// alone (KilledForMemory).
	Memory int64
	// Symbols is the path of the release's symbol package
	// (mariadb-server-core-dbgsym). With it the server runs on an image
	// built from the pin with the symbols and gdb installed, kept on the
	// machine, and its container lets gdb attach.
	Symbols string
	// LogDir is the host directory the server writes its error log to.
	LogDir string
	// Files are written into the container, by their paths there.
	Files map[string]string
}

const freshPassword = "test"

// freshStart keeps no thread for the next connection: a kept one hands on
// what the last statement left in its LEX, and ALTER SEQUENCE ... AS reads
// there the keys an ALTER TABLE before it added (MariaDB 11.8.10), so that a
// case would answer by what another did.
const freshStart = `#!/bin/bash
set -e
server=$(command -v mariadbd || command -v mysqld)
install=$(command -v mariadb-install-db || command -v mysql_install_db)
mkdir -p /data/db /run/mysqld
chown mysql:mysql /data/db /run/mysqld
"$install" --no-defaults --user=mysql --datadir=/data/db --auth-root-authentication-method=normal --skip-test-db >/trace/install.log 2>&1
exec "$server" --no-defaults --user=mysql --datadir=/data/db --init-file=/omni-init.sql \
  --innodb-buffer-pool-size=32M --thread-cache-size=0 --log-error=/trace/error.log "$@"
`

const freshInit = `CREATE USER IF NOT EXISTS root@'%' IDENTIFIED BY '` + freshPassword + `';
GRANT ALL PRIVILEGES ON *.* TO root@'%' WITH GRANT OPTION;
`

// StartFresh starts a server of pin and returns it once it answers at the
// pinned release.
func StartFresh(ctx context.Context, pin enginetest.Pin, o FreshOptions) (f *Fresh, err error) {
	// testcontainers-go panics when the Docker socket denies access, and a
	// recording reports that instead.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("docker provider panic: %v", r)
		}
	}()
	if o.LogDir == "" || o.Memory <= 0 {
		return nil, errors.New("a server of the DDL corpus needs a log directory and a memory limit")
	}
	image := pin.ImageRef()
	if o.Symbols != "" {
		if image, err = symbolsImage(ctx, pin, o.Symbols); err != nil {
			return nil, err
		}
	}
	// The server runs as mysql (uid 999) and the host reads and removes what
	// it writes: the directory is open to all, and UMASK makes the server's
	// files readable.
	if err := os.MkdirAll(o.LogDir, 0o777); err != nil {
		return nil, err
	}
	if err := os.Chmod(o.LogDir, 0o777); err != nil {
		return nil, err
	}
	files := append(containerFiles(o.Files),
		testcontainers.ContainerFile{Reader: strings.NewReader(freshStart), ContainerFilePath: "/omni-start.sh", FileMode: 0o755},
		testcontainers.ContainerFile{Reader: strings.NewReader(freshInit), ContainerFilePath: "/omni-init.sql", FileMode: 0o644})
	port := nat.Port("3306/tcp")
	req := testcontainers.ContainerRequest{
		Image:        image,
		Entrypoint:   []string{"/bin/bash", "/omni-start.sh"},
		Env:          map[string]string{"UMASK": "0644"},
		ExposedPorts: []string{string(port)},
		Files:        files,
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.Binds = append(hc.Binds, o.LogDir+":/trace")
			hc.Tmpfs = map[string]string{"/data": "rw,size=4g"}
			// Memory alone would let the container take as much swap again.
			hc.Memory, hc.MemorySwap = o.Memory, o.Memory
			if o.Symbols != "" {
				hc.CapAdd = append(hc.CapAdd, "SYS_PTRACE")
				hc.SecurityOpt = append(hc.SecurityOpt, "seccomp=unconfined")
			}
		},
		WaitingFor: wait.ForSQL(port, "mysql", func(host string, p nat.Port) string {
			return fmt.Sprintf("root:%s@tcp(%s:%s)/", freshPassword, host, p.Port())
		}).WithStartupTimeout(3 * time.Minute),
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	f = &Fresh{Pin: pin, LogDir: o.LogDir, container: c}
	defer func() {
		if err != nil {
			f.Terminate()
			f = nil
		}
	}()
	if err != nil {
		return f, fmt.Errorf("start %s: %w", image, err)
	}
	if o.Symbols == "" {
		if err := CheckDigest(ctx, c, pin.Digest); err != nil {
			return f, err
		}
	}
	host, err := c.Host(ctx)
	if err != nil {
		return f, err
	}
	mapped, err := c.MappedPort(ctx, port)
	if err != nil {
		return f, err
	}
	f.config = mysql.NewConfig()
	f.config.User, f.config.Passwd = "root", freshPassword
	f.config.Net, f.config.Addr = "tcp", host+":"+mapped.Port()
	f.config.MultiStatements = true
	db, err := f.Open("")
	if err != nil {
		return f, err
	}
	defer db.Close()
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&f.Version); err != nil {
		return f, fmt.Errorf("MariaDB does not answer: %w", err)
	}
	want := strings.TrimPrefix(pin.Tag, "mariadb-")
	if release, _, _ := strings.Cut(f.Version, "-"); release != want {
		return f, fmt.Errorf("the server reports %q, but %s pins %s", f.Version, Pins, pin.Tag)
	}
	return f, nil
}

// StartSymbols starts a container of the image StartFresh would run with
// o.Symbols, which runs cmd and no server.
func StartSymbols(ctx context.Context, pin enginetest.Pin, o FreshOptions, cmd ...string) (*Fresh, error) {
	image, err := symbolsImage(ctx, pin, o.Symbols)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(o.LogDir, 0o777); err != nil {
		return nil, err
	}
	req := testcontainers.ContainerRequest{
		Image: image, Entrypoint: cmd, Files: containerFiles(o.Files),
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.Binds = append(hc.Binds, o.LogDir+":/trace")
			hc.Memory, hc.MemorySwap = o.Memory, o.Memory
		},
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	f := &Fresh{Pin: pin, LogDir: o.LogDir, container: c}
	if err != nil {
		f.Terminate()
		return nil, fmt.Errorf("start %s: %w", image, err)
	}
	return f, nil
}

func containerFiles(texts map[string]string) []testcontainers.ContainerFile {
	var files []testcontainers.ContainerFile
	for path, text := range texts {
		files = append(files, testcontainers.ContainerFile{Reader: strings.NewReader(text), ContainerFilePath: path, FileMode: 0o644})
	}
	return files
}

// Open is a pool of root's connections to database on the server, which
// may send several statements at once.
func (f *Fresh) Open(database string) (*sql.DB, error) {
	cfg := f.config.Clone()
	cfg.DBName = database
	return sql.Open("mysql", cfg.FormatDSN())
}

// Terminate removes the server.
func (f *Fresh) Terminate() {
	if f != nil && f.container != nil {
		_ = testcontainers.TerminateContainer(f.container)
	}
}

// Exec runs a command in the container and returns what it wrote.
func (f *Fresh) Exec(ctx context.Context, cmd ...string) (string, error) {
	code, r, err := f.container.Exec(ctx, cmd, tcexec.Multiplexed())
	if err != nil {
		return "", err
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return string(b), fmt.Errorf("%s: exit %d: %s", strings.Join(cmd, " "), code, strings.TrimSpace(string(b)))
	}
	return string(b), nil
}

// Memory is what a container takes, in bytes: the most it held at once, and
// what its processes and its tmpfs hold now.
type Memory struct{ Peak, Processes, Data int64 }

// Memory is what the container took: the most memory it held at once, in
// bytes, and what its processes and its data directory hold now, which the
// kernel cannot take back as it can the file cache. killed says whether the
// kernel killed something in it, the server or gdb, for passing its limit.
// What a server answered in such a container is no answer of the release. Of
// a container that has ended, only killed is known.
func (f *Fresh) Memory(ctx context.Context) (m Memory, killed bool, err error) {
	ended := func() (bool, bool, error) {
		state, err := f.container.State(ctx)
		if err != nil {
			return false, false, err
		}
		// Its cgroup goes with it: Docker keeps the flag, and exit 137 is a
		// SIGKILL's, whoever sent it.
		return !state.Running, state.OOMKilled || !state.Running && state.ExitCode == 137, nil
	}
	gone, killed, err := ended()
	if err != nil || gone {
		return m, killed, err
	}
	out, err := f.Exec(ctx, "sh", "-c", `cd /sys/fs/cgroup; echo "peak $(cat memory.peak)"; grep -E '^(anon|shmem) ' memory.stat; grep '^oom_kill ' memory.events`)
	if err != nil {
		// A server that died a moment ago takes its container with it.
		if gone, killed, stateErr := ended(); stateErr == nil && gone {
			return m, killed, nil
		}
		return m, false, err
	}
	of := map[string]int64{}
	fields := strings.Fields(out)
	for i := 1; i < len(fields); i++ {
		if n, err := strconv.ParseInt(fields[i], 10, 64); err == nil {
			of[fields[i-1]] = n
		}
	}
	if len(of) != 4 {
		return m, false, fmt.Errorf("read the container's memory: %q", out)
	}
	return Memory{Peak: of["peak"], Processes: of["anon"], Data: of["shmem"]}, of["oom_kill"] != 0 || killed, nil
}

var symbolImages sync.Map // tag -> *symbolBuild

type symbolBuild struct {
	once sync.Once
	err  error
}

// symbolsImage is an image of the pinned server with gdb and the release's
// symbols installed, built once on a machine and kept. Its tag names the pin,
// the package and the build, so another of any builds another.
func symbolsImage(ctx context.Context, pin enginetest.Pin, pkg string) (string, error) {
	b, err := os.ReadFile(pkg)
	if err != nil {
		return "", err
	}
	// The package is unpacked and not installed: it depends on the exact
	// server package, whose files the image has. MariaDB's own apt
	// repository is left out, since gdb is the distribution's. An index
	// saves gdb reading every symbol to find one, and omni-symbols.txt
	// saves the gdb of each server reading any (gdb/attached.py).
	dockerfile := fmt.Sprintf(`FROM %s
COPY symbols.deb /tmp/
RUN dpkg-deb -x /tmp/symbols.deb / && rm /tmp/symbols.deb && rm -f /etc/apt/sources.list.d/mariadb* && \
  apt-get update -qq && apt-get install -y -qq --no-install-recommends gdb binutils && rm -rf /var/lib/apt/lists/*
RUN f=$(ls -S /usr/lib/debug/.build-id/*/*.debug | head -1) && gdb-add-index $f && \
  nm --defined-only -S $f | grep -E 'Diagnostics_area16set_error_status|Postponed_error_handler16handle_condition|_Z10MYSQLparseP3THD|_Z8ORAparseP3THD' >/omni-symbols.txt
`, pin.ImageRef())
	sum := sha256.Sum256(append([]byte(dockerfile), b...))
	tag := fmt.Sprintf("%s-%s-%s", pin.Tag, pin.Digest[len(pin.Digest)-12:], hex.EncodeToString(sum[:6]))
	image := "omni-mariadb-symbols:" + tag
	v, _ := symbolImages.LoadOrStore(tag, &symbolBuild{})
	build := v.(*symbolBuild)
	build.once.Do(func() {
		cli, err := testcontainers.NewDockerClientWithOpts(ctx)
		if err != nil {
			build.err = fmt.Errorf("docker client: %w", err)
			return
		}
		defer cli.Close()
		if _, err := cli.ImageInspect(ctx, image); err == nil {
			return
		}
		dir, err := os.MkdirTemp("", "omni-mariadb-symbols-")
		if err != nil {
			build.err = err
			return
		}
		defer os.RemoveAll(dir)
		if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(dockerfile), 0o644); err != nil {
			build.err = err
			return
		}
		if err := os.WriteFile(filepath.Join(dir, "symbols.deb"), b, 0o644); err != nil {
			build.err = err
			return
		}
		p, err := testcontainers.NewDockerProvider()
		if err != nil {
			build.err = err
			return
		}
		defer p.Close()
		req := testcontainers.ContainerRequest{FromDockerfile: testcontainers.FromDockerfile{
			Context: dir, Repo: "omni-mariadb-symbols", Tag: tag, KeepImage: true, BuildLogWriter: io.Discard,
		}}
		if _, err := p.BuildImage(ctx, &req); err != nil {
			build.err = fmt.Errorf("build %s: %w", image, err)
		}
	})
	return image, build.err
}
