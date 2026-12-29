package testcontainer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	mssql "github.com/microsoft/go-mssqldb"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	tcmssql "github.com/testcontainers/testcontainers-go/modules/mssql"

	"github.com/bytebase/omni/enginetest"
)

// A Fresh is a server of its own, started for one recording of the DDL
// corpus (mssql/internal/ddlcorpus) and removed by Terminate, not shared with
// the tests a tape serves.
type Fresh struct {
	Pin enginetest.Pin

	container *tcmssql.MSSQLServerContainer
	dsn       string
	admin     string // the address of the administrator's connection
}

// FreshOptions are how a fresh server differs from the image as it starts.
type FreshOptions struct {
	// Edition is MSSQL_PID, "" for the image's, Developer.
	Edition string
	// MemoryMB is the most memory the container may take, swap and all: a
	// container over it is killed alone, with its host up. The server's own
	// limit is set below it, so that the server gives memory back first.
	MemoryMB int
	// Admin opens the administrator's connection to the host. It alone reads
	// the tables the catalog views are drawn on.
	Admin bool
}

// adminPort is where a server listens for the administrator's connection.
const adminPort = "1434/tcp"

// serverShare is how much of the container's memory SQL Server may take.
const serverShare = 0.75

// starts is how many times StartFresh starts a server that stops by itself
// before it answers, as one of 2025 now and then does under load.
const starts = 3

// StartFresh starts a server of pin and returns it once it answers at the
// pinned release.
func StartFresh(ctx context.Context, pin enginetest.Pin, o FreshOptions) (*Fresh, error) {
	var all error
	for range starts {
		f, stopped, err := startFresh(ctx, pin, o)
		if err == nil {
			return f, nil
		}
		all = errors.Join(all, err)
		if !stopped {
			break
		}
	}
	return nil, all
}

// startFresh starts a server once. stopped says that it stopped by itself, and
// not at its memory limit.
func startFresh(ctx context.Context, pin enginetest.Pin, o FreshOptions) (f *Fresh, stopped bool, err error) {
	// testcontainers-go panics when the Docker socket denies access, and a
	// recording reports that instead.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("docker provider panic: %v", r)
		}
	}()
	env := map[string]string{"MSSQL_MEMORY_LIMIT_MB": fmt.Sprint(int(float64(o.MemoryMB) * serverShare))}
	if o.Edition != "" {
		env["MSSQL_PID"] = o.Edition
	}
	// A sweep's pin, of a release the corpus does not record, names a tag and
	// no digest.
	image := pin.ImageRef()
	if pin.Digest == "" {
		image = pin.Image
	}
	custom := []testcontainers.ContainerCustomizer{tcmssql.WithAcceptEULA(), tcmssql.WithPassword(password),
		testcontainers.WithEnv(env),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.Memory = int64(o.MemoryMB) << 20
			hc.MemorySwap = hc.Memory
		})}
	if o.Admin {
		custom = append(custom, testcontainers.WithExposedPorts(adminPort))
	}
	c, err := tcmssql.Run(ctx, image, custom...)
	f = &Fresh{Pin: pin, container: c}
	if err != nil {
		said := ""
		if c != nil {
			if x, exitErr := f.Exited(ctx); exitErr == nil && x != nil {
				said, stopped = "\n"+x.Log, !x.OOMKilled
			}
		}
		f.Terminate()
		return nil, stopped, fmt.Errorf("start %s: %w%s", image, err, said)
	}
	fail := func(err error) (*Fresh, bool, error) {
		x, exitErr := f.Exited(ctx)
		f.Terminate()
		return nil, exitErr == nil && x != nil && !x.OOMKilled, err
	}
	if pin.Digest != "" {
		if err := checkDigest(ctx, c, pin.Digest); err != nil {
			return fail(err)
		}
	}
	if f.dsn, err = c.ConnectionString(ctx); err != nil {
		return fail(err)
	}
	conn, err := f.Connector("master")
	if err != nil {
		return fail(err)
	}
	db := sql.OpenDB(conn)
	defer db.Close()
	version, err := firstAnswer(ctx, db)
	if err != nil {
		return fail(fmt.Errorf("SQL Server does not answer: %w", err))
	}
	if version != pin.Tag {
		return fail(fmt.Errorf("the server reports version %q, but %s pins %s", version, Pins, pin.Tag))
	}
	if o.Admin {
		if _, err := db.ExecContext(ctx, "EXEC sp_configure 'remote admin connections', 1; RECONFIGURE"); err != nil {
			return fail(err)
		}
		host, err := c.Host(ctx)
		if err != nil {
			return fail(err)
		}
		port, err := c.MappedPort(ctx, adminPort)
		if err != nil {
			return fail(err)
		}
		f.admin = net.JoinHostPort(host, port.Port())
	}
	return f, false, nil
}

// loginFailed is the number of a refused login.
const loginFailed = 18456

// firstAnswer asks a server that has just started for its release. A 2025
// server under load takes connections before it has set the password of sa, and
// refuses the login until it has.
func firstAnswer(ctx context.Context, db *sql.DB) (version string, err error) {
	for deadline := time.Now().Add(time.Minute); ; {
		err = db.QueryRowContext(ctx, "SELECT CAST(SERVERPROPERTY('ProductVersion') AS NVARCHAR(128))").Scan(&version)
		var refused mssql.Error
		if err == nil || !errors.As(err, &refused) || refused.Number != loginFailed || time.Now().After(deadline) {
			return version, err
		}
		time.Sleep(time.Second)
	}
}

// Connector connects sa to a database of the server, with the session options
// Bytebase's driver sends: go-mssqldb's own.
func (f *Fresh) Connector(database string) (*mssql.Connector, error) {
	return f.connector("", database)
}

// AdminConnector is Connector on the administrator's connection, of which a
// server has one at a time.
func (f *Fresh) AdminConnector(database string) (*mssql.Connector, error) {
	return f.connector(f.admin, database)
}

func (f *Fresh) connector(address, database string) (*mssql.Connector, error) {
	u, err := url.Parse(f.dsn)
	if err != nil {
		return nil, err
	}
	if address != "" {
		u.Host = address
	}
	q := u.Query()
	q.Set("database", database)
	u.RawQuery = q.Encode()
	return mssql.NewConnector(u.String())
}

// unreadable are the lines a server that crashes leaves behind its own: what it
// may not read of /proc for its dump.
var unreadable = regexp.MustCompile(`(?m)^find: '/proc.*\n`)

// An Exit is how a server that is no longer up stopped.
type Exit struct {
	// OOMKilled says the kernel killed it at its memory limit.
	OOMKilled bool
	Code      int
	Log       string // the end of its log
}

// Exited is how the server stopped, nil while its container runs.
func (f *Fresh) Exited(ctx context.Context) (*Exit, error) {
	st, err := f.container.State(ctx)
	if err != nil {
		return nil, err
	}
	if st.Running {
		return nil, nil
	}
	x := &Exit{OOMKilled: st.OOMKilled, Code: st.ExitCode}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if r, err := f.container.Logs(ctx); err == nil {
		b, _ := io.ReadAll(r)
		r.Close()
		log := unreadable.ReplaceAllString(string(b), "")
		x.Log = strings.TrimSpace(log[max(0, len(log)-4000):])
	}
	return x, nil
}

// MemoryPeak is the most memory the container took, in bytes, as its control
// group counts it.
func (f *Fresh) MemoryPeak(ctx context.Context) (string, error) {
	_, r, err := f.container.Exec(ctx, []string{"cat", "/sys/fs/cgroup/memory.peak", "/sys/fs/cgroup/memory.events"}, tcexec.Multiplexed())
	if err != nil {
		return "", err
	}
	b, err := io.ReadAll(r)
	return string(b), err
}

// Terminate removes the server.
func (f *Fresh) Terminate() {
	if f != nil && f.container != nil {
		_ = testcontainers.TerminateContainer(f.container)
	}
}
