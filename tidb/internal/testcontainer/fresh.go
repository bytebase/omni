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
	"github.com/testcontainers/testcontainers-go/exec"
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
	// A return of nil clears f before the deferred call runs.
	started := f
	defer func() {
		if err != nil {
			started.Terminate()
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

// Memory is what a fresh server's container holds, in bytes.
type Memory struct {
	// Peak is the most it has held at once.
	Peak int64
	// Anon is the server's own memory; Shmem is its store, on tmpfs; File is
	// the page cache, Shmem included, whose rest the kernel takes back before
	// the container reaches its limit.
	Anon, Shmem, File int64
}

func (m Memory) String() string {
	return fmt.Sprintf("%d MB of its own, %d MB of store, %d MB of page cache; peak %d MB",
		m.Anon>>20, m.Shmem>>20, (m.File-m.Shmem)>>20, m.Peak>>20)
}

// Memory reads what the server's container holds.
func (f *Fresh) Memory(ctx context.Context) (Memory, error) {
	code, out, err := f.container.Exec(ctx,
		[]string{"sh", "-c", "cd /sys/fs/cgroup && echo peak $(cat memory.peak) && cat memory.stat"}, exec.Multiplexed())
	if err != nil {
		return Memory{}, err
	}
	b, err := io.ReadAll(out)
	if err != nil {
		return Memory{}, err
	}
	if code != 0 {
		return Memory{}, fmt.Errorf("read the container's memory: exit %d: %s", code, b)
	}
	var m Memory
	fields := map[string]*int64{"peak": &m.Peak, "anon": &m.Anon, "shmem": &m.Shmem, "file": &m.File}
	read := 0
	for _, line := range strings.Split(string(b), "\n") {
		name, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		to, ok := fields[name]
		if !ok {
			continue
		}
		if *to, err = strconv.ParseInt(value, 10, 64); err != nil {
			return Memory{}, fmt.Errorf("the container's memory: %q: %w", line, err)
		}
		read++
	}
	if read != len(fields) {
		return Memory{}, fmt.Errorf("the container's memory: %d of %d figures in\n%s", read, len(fields), b)
	}
	return m, nil
}

// Terminate removes the server.
func (f *Fresh) Terminate() {
	if f != nil && f.container != nil {
		_ = testcontainers.TerminateContainer(f.container)
	}
}
