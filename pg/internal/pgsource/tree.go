// Package pgsource reads PostgreSQL's source at a pin's source tag: the
// places that raise an error (Sites), and, for the DDL corpus of
// docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md, the
// operations PostgreSQL dispatches and the sites each can reach (the files
// under pg/testdata/ddl). It is a test harness: Tree fetches the source through
// enginetest, and nothing outside tests imports it.
package pgsource

import (
	"archive/tar"
	"compress/bzip2"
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

// sources is pg/testdata/sources.tsv: one tarball per source tag.
var sources = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "sources.tsv")
}()

// treeLocks keeps the tests of one binary from extracting the same tag twice
// at once. Tests of other binaries may still race; the rename settles that.
var treeLocks sync.Map // tag -> *sync.Mutex

// Tree returns the root of PostgreSQL's source tree at tag, a source tag in
// pg/testdata/pins.tsv such as "REL_18_7": the directory holding src/ and
// doc/. The tarball is fetched once per machine through enginetest.Fetched,
// which checks its checksum on every call, and extracted once beside it. The
// extraction lands under a temporary name and is renamed into place, so a
// tree that exists is whole.
func Tree(t testing.TB, tag string) string {
	t.Helper()
	mu, _ := treeLocks.LoadOrStore(tag, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()

	tarball := enginetest.Fetched(t, sources, tag)
	dest := tarball + ".tree"
	if fi, err := os.Stat(dest); err == nil && fi.IsDir() {
		return dest
	}
	if err := extract(tarball, dest); err != nil {
		t.Fatalf("extract %s: %v", tag, err)
	}
	return dest
}

// extract unpacks a .tar.bz2 into dest, dropping the archive's top
// directory (postgresql-18.7/).
func extract(tarball, dest string) error {
	f, err := os.Open(tarball)
	if err != nil {
		return err
	}
	defer f.Close()
	tmp, err := os.MkdirTemp(filepath.Dir(dest), filepath.Base(dest)+".tmp*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := untar(tar.NewReader(bzip2.NewReader(f)), tmp); err != nil {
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
		name := path.Clean(h.Name)
		_, rest, ok := strings.Cut(name, "/")
		if !ok {
			continue // the top directory itself
		}
		if !fs.ValidPath(rest) {
			return fmt.Errorf("archive entry %q leaves the tree", h.Name)
		}
		target := filepath.Join(dir, filepath.FromSlash(rest))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				mode = 0o755
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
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
		default:
			// The release tarballs hold only directories and files; a
			// link or device would be nothing the readers here open.
		}
	}
}
