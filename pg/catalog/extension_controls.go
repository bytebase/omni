package catalog

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// extensionControlsTSV lists, for each release from 12 to 18, the control
// file of each extension PostgreSQL's source tree builds (contrib/ and
// src/pl/): its name, default_version, fixed schema ("" for none) and the
// script files of its script directory, each an installation script's
// version or an update script's "from--to". TestExtensionControls writes
// it from the pinned source trees with -update.
//
// pg: src/backend/commands/extension.c — read_extension_control_file, get_ext_ver_list
//
//go:embed extension_controls.tsv
var extensionControlsTSV string

// An extensionControl is what CREATE and ALTER EXTENSION read of an
// extension's control file and script directory.
type extensionControl struct {
	defaultVersion string
	// schema is the schema a non-relocatable extension must be installed
	// in, "" when the control file names none.
	schema string
	// installable holds the versions with an installation script.
	installable map[string]bool
	// updates holds, for each version, the versions an update script
	// takes it to.
	updates map[string][]string
}

// extensionControls reads extensionControlsTSV: release -> extension ->
// control.
var extensionControls = sync.OnceValue(func() map[Version]map[string]*extensionControl {
	out := map[Version]map[string]*extensionControl{}
	for _, line := range strings.Split(strings.TrimSpace(extensionControlsTSV), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			continue
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		v := Version(n)
		x := &extensionControl{defaultVersion: f[2], schema: f[3], installable: map[string]bool{}, updates: map[string][]string{}}
		for _, s := range strings.Fields(f[4]) {
			if from, to, ok := strings.Cut(s, "--"); ok {
				x.updates[from] = append(x.updates[from], to)
			} else {
				x.installable[s] = true
			}
		}
		if out[v] == nil {
			out[v] = map[string]*extensionControl{}
		}
		out[v][f[1]] = x
	}
	return out
})

// knows reports whether version names a script of the extension's
// directory, as installation script or either end of an update script.
func (x *extensionControl) knows(version string) bool {
	if x.installable[version] || len(x.updates[version]) > 0 {
		return true
	}
	for _, tos := range x.updates {
		for _, to := range tos {
			if to == version {
				return true
			}
		}
	}
	return false
}

// updatePath reports whether update scripts lead from one version to
// another.
//
// pg: src/backend/commands/extension.c — find_update_path
func (x *extensionControl) updatePath(from, to string) bool {
	seen := map[string]bool{from: true}
	queue := []string{from}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, next := range x.updates[v] {
			if next == to {
				return true
			}
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}

// canInstall reports whether a version can be installed: it has an
// installation script, or update scripts lead to it from one that does.
//
// pg: src/backend/commands/extension.c — CreateExtensionInternal, find_install_path
func (x *extensionControl) canInstall(version string) bool {
	if x.installable[version] {
		return true
	}
	for start := range x.installable {
		if x.updatePath(start, version) {
			return true
		}
	}
	return false
}
