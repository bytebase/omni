package catalog

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/pg/internal/pgsource"
)

var updateExtensionControls = flag.Bool("update-extension-controls", false, "write extension_controls.tsv again from the pinned source trees")

// TestExtensionControls holds extension_controls.tsv to the control files
// and scripts of the pinned source trees of 12 to 18 (pg/testdata/pins.tsv,
// roles pg12 to pg18); -update writes it again.
func TestExtensionControls(t *testing.T) {
	tags := map[int]string{}
	pins, err := os.ReadFile("../testdata/pins.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(pins), "\n") {
		f := strings.Split(line, "\t")
		var r int
		if len(f) >= 4 && strings.HasPrefix(f[0], "pg") {
			if _, err := fmt.Sscanf(f[0], "pg%d", &r); err == nil && r >= 12 && r <= 18 {
				tags[r] = f[3]
			}
		}
	}
	var b strings.Builder
	b.WriteString("# release\textension\tdefault_version\tschema\tscripts\n")
	for r := 12; r <= 18; r++ {
		tag := tags[r]
		if tag == "" {
			t.Fatalf("pins.tsv names no source tag for pg%d", r)
		}
		lines, err := readExtensionControls(pgsource.Tree(t, tag))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range lines {
			fmt.Fprintf(&b, "%d\t%s\n", r, l)
		}
	}
	const file = "extension_controls.tsv"
	if *updateExtensionControls {
		if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != b.String() {
		t.Fatalf("%s is not what the source trees hold; write it again with -update-extension-controls", file)
	}
}

// readExtensionControls reads each control file under contrib/ and src/pl/
// of a source tree: name, default_version, schema and the script files
// beside it, sorted by name.
func readExtensionControls(root string) ([]string, error) {
	var out []string
	for _, base := range []string{"contrib", "src/pl"} {
		err := filepath.WalkDir(filepath.Join(root, base), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".control") || strings.Contains(d.Name(), "--") {
				return err
			}
			name := strings.TrimSuffix(d.Name(), ".control")
			fields, err := readControlFile(path)
			if err != nil {
				return err
			}
			entries, err := os.ReadDir(filepath.Dir(path))
			if err != nil {
				return err
			}
			script := regexp.MustCompile("^" + regexp.QuoteMeta(name) + "--(.+)\\.sql$")
			var scripts []string
			for _, e := range entries {
				if m := script.FindStringSubmatch(e.Name()); m != nil {
					scripts = append(scripts, m[1])
				}
			}
			slices.Sort(scripts)
			out = append(out, fmt.Sprintf("%s\t%s\t%s\t%s", name, fields["default_version"], fields["schema"], strings.Join(scripts, " ")))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(out)
	return out, nil
}

// readControlFile reads a control file's parameters, unquoted.
//
// pg: src/backend/commands/extension.c — parse_extension_control_file
func readControlFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		v = strings.TrimSuffix(strings.TrimPrefix(v, "'"), "'")
		out[strings.TrimSpace(k)] = v
	}
	return out, sc.Err()
}
