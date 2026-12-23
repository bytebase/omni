// Package mysqlsource reads MySQL's source at a release the DDL corpus
// records (mysql/catalog/testdata/exec): the places that raise an error, by
// the function a debug build's trace names for them (Sites). It is a test
// harness: Tree fetches the source through enginetest, and nothing outside
// tests imports it.
package mysqlsource

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest"
)

// sources is mysql/testdata/sources.tsv, which names each release's source
// tarball mysql-<release>.tar.gz.
var sources = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "sources.tsv")
}()

// kept are the parts of the source tree an extraction keeps: the server, the
// storage engines a stock server builds that DDL reaches, mysys, which
// raises the global errors (below 1000) of the files a statement writes,
// and the error messages. The rest (tests, clients, NDB, bundled libraries)
// is most of the tarball and nothing the readers here open.
var kept = []string{
	"sql/",
	"mysys/",
	"include/mysys_err.h",
	"storage/innobase/",
	"storage/archive/",
	"storage/blackhole/",
	"storage/csv/",
	"storage/heap/",
	"storage/myisam/",
	"storage/myisammrg/",
	"storage/perfschema/",
	"share/",
}

// treeLocks keeps the tests of one binary from extracting the same release
// twice at once. Tests of other binaries may still race; the rename settles
// that.
var treeLocks sync.Map // release -> *sync.Mutex

// Tree returns the root of MySQL's source tree at a release ("8.0.46"): the
// directory holding sql/ and storage/, with only the parts kept lists. The
// tarball is fetched once per machine through enginetest.Fetched, which
// checks its checksum on every call, and extracted once beside it, under a
// name that says what it keeps. The
// extraction lands under a temporary name and is renamed into place, so a
// tree that exists is whole.
func Tree(t testing.TB, release string) string {
	t.Helper()
	mu, _ := treeLocks.LoadOrStore(release, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()

	tarball := enginetest.Fetched(t, sources, "mysql-"+release+".tar.gz")
	sum := sha256.Sum256([]byte(strings.Join(kept, "\n")))
	dest := tarball + ".tree-" + hex.EncodeToString(sum[:4])
	if fi, err := os.Stat(dest); err == nil && fi.IsDir() {
		return dest
	}
	if err := extract(tarball, dest); err != nil {
		t.Fatalf("extract MySQL %s: %v", release, err)
	}
	return dest
}

// extract unpacks the kept parts of a .tar.gz into dest, dropping the
// archive's top directory (mysql-8.0.46/).
func extract(tarball, dest string) error {
	f, err := os.Open(tarball)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dest), filepath.Base(dest)+".tmp*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := untar(tar.NewReader(z), tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		// Another process renamed its own extraction into place first.
		if fi, statErr := os.Stat(dest); statErr == nil && fi.IsDir() {
			return nil
		}
		return err
	}
	return nil
}

func untar(r *tar.Reader, dir string) error {
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			// Directories are made as files need them; the readers here
			// open no link or device.
			continue
		}
		name := path.Clean(h.Name)
		_, rest, ok := strings.Cut(name, "/")
		if !ok || !keep(rest) {
			continue
		}
		if !fs.ValidPath(rest) {
			return fmt.Errorf("archive entry %q leaves the tree", h.Name)
		}
		target := filepath.Join(dir, filepath.FromSlash(rest))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, r); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
	}
}

func keep(rest string) bool {
	for _, k := range kept {
		if strings.HasPrefix(rest, k) {
			return true
		}
	}
	return false
}
