package testcontainer

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bytebase/omni/enginetest"
)

// A Fresh is a server of its own, started for one recording of the DDL
// corpus (tidb/internal/ddlcorpus) and removed by Terminate, not shared with
// the tests a tape serves: one TiDB with its built-in store (unistore) on a
// tmpfs, at the image's settings but for its log, which holds the Go stack of
// each error.
type Fresh struct {
	Pin enginetest.Pin
	// LogDir is the host directory the server writes to: its log
	// (tidb.log), and what the Go runtime writes as it dies (stderr.log).
	LogDir string
	// Status is the address of the server's HTTP status port.
	Status string

	container testcontainers.Container
	config    *mysql.Config
}

const (
	// freshMemory is the most memory a fresh server's container may take,
	// its store on tmpfs included. Swap is not allowed beyond it, so a server
	// that grows dies alone.
	freshMemory = 2 << 30
	freshTmpfs  = "rw,size=1g,mode=1777"

	// enable-error-stack writes the Go stack of an error beside it.
	freshConfig = "[log]\nenable-error-stack = true\n"

	// freshStart keeps what the server writes to standard error, where the Go
	// runtime says why a process died. It runs in a directory the server may
	// write to, where it opens its slow log.
	freshStart = "cd /data && exec /tidb-server --config=/omni.toml --store=unistore --path=/data/db " +
		"--log-file=/omni-log/tidb.log >/omni-log/stderr.log 2>&1"
)

// StartFresh starts a server of pin that logs to logDir, and returns it once
// it answers at the pinned release.
func StartFresh(ctx context.Context, pin enginetest.Pin, logDir string) (f *Fresh, err error) {
	// testcontainers-go panics when the Docker socket denies access, and a
	// recording reports that instead.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("docker provider panic: %v", r)
		}
	}()
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, err
	}
	// A sweep's pin, of a release the corpus does not record, names a tag and
	// no digest.
	image := pin.ImageRef()
	if pin.Digest == "" {
		image = pin.Image
	}
	sqlPort, statusPort := nat.Port("4000/tcp"), nat.Port("10080/tcp")
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: image,
			// TiDB writes a log its own user alone can read, and that is this
			// process's.
			User:         fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
			Entrypoint:   []string{"/bin/sh", "-c", freshStart},
			ExposedPorts: []string{string(sqlPort), string(statusPort)},
			Files: []testcontainers.ContainerFile{
				{Reader: strings.NewReader(freshConfig), ContainerFilePath: "/omni.toml", FileMode: 0o644},
			},
			HostConfigModifier: func(hc *container.HostConfig) {
				hc.Memory, hc.MemorySwap = freshMemory, freshMemory
				hc.Tmpfs = map[string]string{"/data": freshTmpfs}
				hc.Binds = append(hc.Binds, logDir+":/omni-log")
			},
			WaitingFor: wait.ForSQL(sqlPort, "mysql", func(host string, p nat.Port) string {
				return fmt.Sprintf("root@tcp(%s:%s)/", host, p.Port())
			}).WithStartupTimeout(3 * time.Minute),
		},
		Started: true,
	})
	f = &Fresh{Pin: pin, LogDir: logDir, container: c}
	defer func() {
		if err != nil {
			f.Terminate()
			f = nil
		}
	}()
	if err != nil {
		log, _ := os.ReadFile(f.Log())
		return nil, fmt.Errorf("start %s: %w\n%s%s", image, err, f.Stderr(), log[max(0, len(log)-2000):])
	}
	if pin.Digest != "" {
		if err := CheckDigest(ctx, c, pin.Digest); err != nil {
			return nil, err
		}
	}
	host, err := c.Host(ctx)
	if err != nil {
		return nil, err
	}
	port, err := c.MappedPort(ctx, sqlPort)
	if err != nil {
		return nil, err
	}
	status, err := c.MappedPort(ctx, statusPort)
	if err != nil {
		return nil, err
	}
	f.Status = host + ":" + status.Port()
	f.config = mysql.NewConfig()
	f.config.User = "root"
	f.config.Net, f.config.Addr = "tcp", host+":"+port.Port()
	f.config.MultiStatements = true
	db, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var version string
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		return nil, fmt.Errorf("TiDB does not answer: %w", err)
	}
	if !strings.HasSuffix(version, "-TiDB-"+pin.Tag) {
		return nil, fmt.Errorf("the server reports %q, but %s pins TiDB %s", version, Pins, pin.Tag)
	}
	return f, nil
}

// Open is a pool of root's connections to the server, with no default
// database, which may send several statements at once.
func (f *Fresh) Open() (*sql.DB, error) { return sql.Open("mysql", f.config.FormatDSN()) }

// Get reads a path of the server's HTTP status port.
func (f *Fresh) Get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+f.Status+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s: %s", path, resp.Status, strings.TrimSpace(string(b)))
	}
	return b, nil
}

// Log is the path of the server's log on the host.
func (f *Fresh) Log() string { return filepath.Join(f.LogDir, "tidb.log") }

// Stderr is what the server wrote to its standard output and error.
func (f *Fresh) Stderr() string {
	b, _ := os.ReadFile(filepath.Join(f.LogDir, "stderr.log"))
	return string(b)
}

// OutOfMemory reports whether the kernel killed the server for taking more
// memory than its container may. The container holds nothing else.
func (f *Fresh) OutOfMemory(ctx context.Context) (bool, error) {
	info, err := f.container.Inspect(ctx)
	if err != nil {
		return false, err
	}
	return info.State.OOMKilled, nil
}

// PeakMemory is the most memory the server's container has taken, its store
// on tmpfs included, in bytes.
func (f *Fresh) PeakMemory(ctx context.Context) (int64, error) {
	code, out, err := f.container.Exec(ctx, []string{"cat", "/sys/fs/cgroup/memory.peak"})
	if err != nil {
		return 0, err
	}
	b, err := io.ReadAll(out)
	if err != nil {
		return 0, err
	}
	if code != 0 {
		return 0, fmt.Errorf("read memory.peak: exit %d: %s", code, b)
	}
	digits := strings.TrimFunc(string(b), func(r rune) bool { return r < '0' || r > '9' })
	return strconv.ParseInt(digits, 10, 64)
}

// Terminate removes the server.
func (f *Fresh) Terminate() {
	if f != nil && f.container != nil {
		_ = testcontainers.TerminateContainer(f.container)
	}
}
