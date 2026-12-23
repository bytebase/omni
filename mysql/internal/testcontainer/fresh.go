package testcontainer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	gomysql "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bytebase/omni/enginetest"
)

// A Fresh is a server of its own, started for one recording of the DDL
// corpus (mysql/internal/ddlcorpus) and removed by Terminate, not shared
// with the tests a tape serves. It starts from an empty data directory on a
// tmpfs with the image's settings, the binary log on as MySQL 8.0 starts,
// and lower_case_table_names as FreshOptions says.
type Fresh struct {
	Pin     enginetest.Pin
	Version string // VERSION(), as the server reports it
	// LogDir is a host directory the server writes its error log
	// (error.log) and, a debug build, its DBUG traces to; "" for none.
	LogDir string

	container testcontainers.Container
	config    *gomysql.Config
}

// FreshOptions are how a fresh server differs from the image as it starts.
type FreshOptions struct {
	// LowerCaseTableNames is the server's lower_case_table_names. 2 runs the
	// server in a privileged container on a case-insensitive tmpfs, since a
	// server on a case-sensitive file system reads 2 as 0.
	LowerCaseTableNames int
	// Debug starts the release's debug build, mysqld-debug, in place of
	// its release build.
	Debug bool
	// DebugPackage is the path of the package that holds the debug build,
	// for an image without it: MySQL's debug server package from 8.0 on,
	// or, for 5.7, the server package itself, which holds mysqld-debug
	// beside mysqld (the Oracle Linux image deletes it; 5.7.16's Debian
	// image keeps it, and needs no package). The server then runs on an
	// image built from the pin with the build installed, kept on the
	// machine.
	DebugPackage string
	// LogDir is where the server writes its error log and a debug build
	// its traces, which a debug build needs; "" keeps the log in the
	// container.
	LogDir string
}

const freshPassword = "test"

// The start script initializes a data directory below the tmpfs (a server
// of the debug build fails an assertion in os0file.cc on a mount point),
// then starts the server on it with an account for the host.
const freshStart = `#!/bin/bash
set -e
mysqld="$1"; shift
mkdir -p /data/db
chown mysql:mysql /data/db
"$mysqld" --user=mysql --initialize-insecure --datadir=/data/db "$@"
exec "$mysqld" --user=mysql --datadir=/data/db --init-file=/omni-init.sql "$@"
`

const freshInit = `CREATE USER IF NOT EXISTS 'root'@'%' IDENTIFIED BY '` + freshPassword + `';
GRANT ALL PRIVILEGES ON *.* TO 'root'@'%' WITH GRANT OPTION;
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
	// A sweep's pin, of a release the corpus does not record, names a
	// tag and no digest.
	image, mysqld := pin.ImageRef(), "mysqld"
	if pin.Digest == "" {
		image = pin.Image
	}
	if o.Debug {
		mysqld = "mysqld-debug"
		if o.DebugPackage != "" {
			if image, err = debugImage(ctx, pin, o.DebugPackage); err != nil {
				return nil, err
			}
		}
	}
	args := []string{fmt.Sprintf("--lower-case-table-names=%d", o.LowerCaseTableNames)}
	entrypoint := []string{"/bin/bash", "/omni-start.sh", mysqld}
	files := []testcontainers.ContainerFile{
		{Reader: strings.NewReader(freshStart), ContainerFilePath: "/omni-start.sh", FileMode: 0o755},
		{Reader: strings.NewReader(freshInit), ContainerFilePath: "/omni-init.sql", FileMode: 0o644},
	}
	var binds []string
	if o.Debug && o.LogDir == "" {
		return nil, fmt.Errorf("a debug server needs a log directory")
	}
	if o.LogDir != "" {
		// The server runs as mysql (uid 999) and the host reads and removes
		// what it writes: the directory is open to all, and UMASK makes the
		// server's files readable.
		if err := os.MkdirAll(o.LogDir, 0o777); err != nil {
			return nil, err
		}
		if err := os.Chmod(o.LogDir, 0o777); err != nil {
			return nil, err
		}
		binds = append(binds, o.LogDir+":/trace")
		args = append(args, "--log-error=/trace/error.log")
	}
	privileged := o.LowerCaseTableNames == 2
	if privileged {
		bin, err := casefoldHelper(ctx)
		if err != nil {
			return nil, err
		}
		files = append(files, testcontainers.ContainerFile{HostFilePath: bin, ContainerFilePath: "/omni-cfmount", FileMode: 0o755})
		entrypoint = append([]string{"/omni-cfmount", "/data"}, entrypoint...)
	}
	port := nat.Port("3306/tcp")
	req := testcontainers.ContainerRequest{
		Image:        image,
		Entrypoint:   entrypoint,
		Cmd:          args,
		Env:          map[string]string{"UMASK": "0644"},
		ExposedPorts: []string{string(port)},
		Files:        files,
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.Privileged = privileged
			hc.Binds = append(hc.Binds, binds...)
			if !privileged {
				hc.Tmpfs = map[string]string{"/data": "rw,size=4g"}
			}
		},
		WaitingFor: wait.ForSQL(port, "mysql", func(host string, p nat.Port) string {
			return fmt.Sprintf("root:%s@tcp(%s:%s)/", freshPassword, host, p.Port())
		}).WithStartupTimeout(3 * time.Minute),
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	f = &Fresh{Pin: pin, LogDir: o.LogDir, container: c}
	if err != nil {
		f.Terminate()
		return nil, fmt.Errorf("start %s: %w", image, err)
	}
	if image == pin.ImageRef() && pin.Digest != "" {
		if err := checkDigest(ctx, c, pin.Digest); err != nil {
			f.Terminate()
			return nil, err
		}
	}
	host, err := c.Host(ctx)
	if err != nil {
		f.Terminate()
		return nil, err
	}
	mapped, err := c.MappedPort(ctx, port)
	if err != nil {
		f.Terminate()
		return nil, err
	}
	f.config = gomysql.NewConfig()
	f.config.User, f.config.Passwd = "root", freshPassword
	f.config.Net, f.config.Addr = "tcp", host+":"+mapped.Port()
	f.config.MultiStatements = true
	db, err := f.Open("")
	if err != nil {
		f.Terminate()
		return nil, err
	}
	defer db.Close()
	var lctn int
	if err := db.QueryRowContext(ctx, "SELECT VERSION(), @@lower_case_table_names").Scan(&f.Version, &lctn); err != nil {
		f.Terminate()
		return nil, fmt.Errorf("MySQL does not answer: %w", err)
	}
	want := strings.TrimPrefix(pin.Tag, "mysql-")
	if o.Debug {
		want += "-debug"
	}
	if f.Version != want {
		f.Terminate()
		return nil, fmt.Errorf("the server reports %q, but %s pins %s", f.Version, Pins, pin.Tag)
	}
	if lctn != o.LowerCaseTableNames {
		f.Terminate()
		return nil, fmt.Errorf("the server reads lower_case_table_names as %d, not %d", lctn, o.LowerCaseTableNames)
	}
	return f, nil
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

var (
	debugImages   sync.Map // tag -> *debugBuild
	casefoldOnce  sync.Once
	casefoldPath  string
	casefoldError error
)

type debugBuild struct {
	once sync.Once
	err  error
}

// debugImage is an image of the pinned server with the release's debug
// build installed beside it, built once on a machine and kept. Its tag names
// the pin and the package, so another pin or package builds another.
func debugImage(ctx context.Context, pin enginetest.Pin, pkg string) (string, error) {
	b, err := os.ReadFile(pkg)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	tag := fmt.Sprintf("%s-%s-%s", pin.Tag, pin.Digest[len(pin.Digest)-12:], hex.EncodeToString(sum[:6]))
	image := "omni-mysql-debug:" + tag
	v, _ := debugImages.LoadOrStore(tag, &debugBuild{})
	build := v.(*debugBuild)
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
		dir, err := os.MkdirTemp("", "omni-mysql-debug-")
		if err != nil {
			build.err = err
			return
		}
		defer os.RemoveAll(dir)
		// numactl-libs is the one library mysqld-debug needs that the image
		// lacks; the package's other dependencies are the image's own. A
		// server package is installed in the image already, and gives only
		// mysqld-debug.
		install := "microdnf install -y numactl-libs && microdnf clean all && rpm -i --nodeps /tmp/server-debug.rpm"
		if !strings.Contains(filepath.Base(pkg), "-server-debug-") {
			install = "rpm2cpio /tmp/server-debug.rpm | (cd / && cpio -idm ./usr/sbin/mysqld-debug)"
		}
		dockerfile := fmt.Sprintf(`FROM %s
COPY server-debug.rpm /tmp/
RUN %s && rm /tmp/server-debug.rpm
`, pin.ImageRef(), install)
		if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(dockerfile), 0o644); err != nil {
			build.err = err
			return
		}
		if err := os.WriteFile(filepath.Join(dir, "server-debug.rpm"), b, 0o644); err != nil {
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
			Context: dir, Repo: "omni-mysql-debug", Tag: tag, KeepImage: true, BuildLogWriter: io.Discard,
		}}
		if _, err := p.BuildImage(ctx, &req); err != nil {
			build.err = fmt.Errorf("build %s: %w", image, err)
		}
	})
	return image, build.err
}

// casefoldHelper builds cfmount for the Docker host's platform, once.
func casefoldHelper(ctx context.Context) (string, error) {
	casefoldOnce.Do(func() {
		dir, err := os.MkdirTemp("", "omni-cfmount-")
		if err != nil {
			casefoldError = err
			return
		}
		casefoldPath = filepath.Join(dir, "cfmount")
		_, file, _, _ := runtime.Caller(0)
		cmd := exec.CommandContext(ctx, filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", casefoldPath, ".")
		cmd.Dir = filepath.Join(filepath.Dir(file), "cfmount")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+runtime.GOARCH)
		if out, err := cmd.CombinedOutput(); err != nil {
			casefoldError = fmt.Errorf("build cfmount: %v\n%s", err, out)
		}
	})
	return casefoldPath, casefoldError
}
