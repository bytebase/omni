#!/usr/bin/env bash
# Prints what CI tests for the commits between <base> and HEAD: `go test`
# targets of the root module (./mysql/...) and nested modules with their own
# go.mod (spanner/spanner-oracle), space-separated. Nothing printed means
# nothing to test.
#
# A change tests the whole top-level directory it is in, and every other one that
# holds a package which, itself or through its tests, depends on what changed:
#
#   - In an engine (a directory with a parser package) that is any package of the
#     engine: the engines are independent Go trees that few others import.
#   - In a directory the engines share, such as enginetest, metadata or review, it
#     is the package of the changed file. Every engine uses some package of
#     enginetest, so going by directory would test them all for a change to a
#     package that two of them use.
#
# Besides that:
#
#   - go.mod, go.sum and .github/ test everything.
#   - docs/migration/<engine>/ counts as <engine>, Markdown included: spanner
#     reads its official corpus from .md files there.
#   - Other Markdown tests nothing, wherever it is, and so do root files, the rest
#     of docs/ and the scripts that are not Go.
#   - proto/ counts as metadata, which is generated from it.
#   - A nested module lives in the engine that execs it, so it tests that module
#     and, as any subdirectory would, its engine: spanner/spanner-oracle tests
#     spanner. A nested module that depends on what changed is tested too.
#
# Usage: scripts/affected-packages.sh origin/main [HEAD]
set -euo pipefail

base=${1:?usage: affected-packages.sh <base-ref> [<head-ref>]}
head=${2:-HEAD}
cd "$(git rev-parse --show-toplevel)"

# Tracked files only: a worktree or build tree under an ignored directory
# (.claude/worktrees/) holds whole copies of the repo, go.mod files included.
# A go.mod under testdata/ (the tapes, pg's DDL corpus) only keeps test data
# out of the module zip; it holds no package to test.
modules=$(git ls-files '*/go.mod' | grep -v '/testdata/' | xargs -r dirname | sort -u)
files=() mods=()
while IFS= read -r f; do
	case "$f" in
	go.mod | go.sum | .github/*)
		echo ./... $modules
		exit 0
		;;
	docs/migration/*)
		e=${f#docs/migration/}
		files+=("${e%%/*}/.")
		;;
	*.md) ;;
	proto/*) files+=(metadata/.) ;;
	*/*)
		files+=("$f")
		for m in $modules; do
			case "$f" in "$m"/*) mods+=("$m") ;; esac
		done
		;;
	esac
done < <(git diff --name-only "$base...$head")

affected=
if [ ${#files[@]} -gt 0 ]; then
	mod=$(go list -m)/
	# One line a package: its import path and every package it depends on. -test
	# adds a line for each test binary, whose dependencies include its tests'.
	deps=$(go list -test -f '{{.ImportPath}} {{join .Deps " "}}' ./...)
	# A nested module's line starts with @. A module inside the engine it serves
	# shares the root module's import prefix, so its own packages are dropped
	# first: they would otherwise read as an import of their own engine and test
	# it on every change.
	for m in $modules; do
		self=$(cd "$m" && go list -m)
		deps+=$'\n'"@$m $(cd "$m" && go list -deps -test ./... 2>/dev/null | grep -v "^${self}" | xargs)"
	done
	affected=$({ printf '=%s\n' "${files[@]}"; printf '%s\n' "$deps"; } | awk -v mod="$mod" '
		function top(p) { sub("/.*", "", p); return p }
		/^=/ { f[++files] = substr($0, 2); next }
		# A test binary is named x.test, and a package of external tests x_test.
		{ sub(/(\.test|_test)$/, "", $1); line[++lines] = $0 }
		index($1, mod) == 1 { p = substr($1, length(mod) + 1); pkg[p] = 1; dir[top(p)] = 1 }
		END {
			for (i = 1; i <= files; i++) {
				d = top(f[i])
				if (!(d in dir)) continue # docs/ and a deleted engine hold no Go
				out["./" d "/..."] = 1
				# The package of a file is the nearest one above it: testdata belongs
				# to the package that holds it. With none, the directory changed.
				p = f[i]
				while (sub("/[^/]*$", "", p) && !(p in pkg));
				if ((d "/parser") in pkg || !(p in pkg)) wantdir[d] = 1; else want[p] = 1
			}
			for (i = 1; i <= lines; i++) {
				n = split(line[i], t, " ")
				for (j = 1; j <= n; j++) {
					if (index(t[j], mod) != 1) continue
					p = substr(t[j], length(mod) + 1)
					if (!(p in want) && !(top(p) in wantdir)) continue
					out[t[1] ~ /^@/ ? substr(t[1], 2) : "./" top(substr(t[1], length(mod) + 1)) "/..."] = 1
					break
				}
			}
			for (o in out) print o
		}')
fi

for t in $affected ${mods[@]+"${mods[@]}"}; do echo "$t"; done | sort -u | xargs
