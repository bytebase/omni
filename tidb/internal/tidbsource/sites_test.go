package tidbsource

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeTree writes a small source tree laid out as a release's, with its
// packages under pkg/ or at the top.
func writeTree(t *testing.T, pkg string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	codes := &strings.Builder{}
	codes.WriteString("package errno\n\nconst (\n\tErrDupFieldName = 1060\n\tErrBadField = 1054\n\tErrNoSuchTable = 1146\n\tErrUnsupportedDDLOperation = 8200\n\tErrHex = 0x10\n")
	for i := range 1000 {
		fmt.Fprintf(codes, "\tErrFiller%d = %d\n", i, 20000+i)
	}
	codes.WriteString(")\n")
	all := map[string]string{
		"errno/errcode.go":        codes.String(),
		"parser/mysql/errcode.go": "package mysql\n\nconst ErrParse = 1064\n",
		"ddl/doc.go":              "package ddl\n",
	}
	for name, text := range files {
		all[name] = text
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/pingcap/tidb\n\nrequire (\n\tgithub.com/pingcap/errors v0.11.5-0.20240318064555-6bd07397691f\n)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, text := range all {
		path := filepath.Join(root, pkg, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestSites(t *testing.T) {
	for _, pkg := range []string{"", "pkg"} {
		mod := module
		if pkg != "" {
			mod += pkg + "/"
		}
		root := writeTree(t, pkg, map[string]string{
			"util/dbterror/ddl_terror.go": `package dbterror

import (
	"` + mod + `errno"
	"` + mod + `infoschema"
	mysql "` + mod + `errno"
)

var (
	ErrColumnExists  = ClassDDL.NewStd(mysql.ErrDupFieldName)
	ErrNoColumn      = ClassDDL.NewStd(errno.ErrBadField)
	ErrTableMissing  = infoschema.ErrTableNotExists
	ErrUnsupported   = ClassDDL.NewStdErr(mysql.ErrUnsupportedDDLOperation, parser_mysql.Message("no", nil))
	errOwn           = ClassDDL.New(codeOwn, "own")
)
`,
			"infoschema/error.go": `package infoschema

import mysql "` + mod + `errno"

var ErrTableNotExists = ClassSchema.NewStd(mysql.ErrNoSuchTable)
`,
			"ddl/column.go": `package ddl

import (
	"fmt"

	"github.com/pingcap/errors"
	"` + mod + `util/dbterror"
)

type executor struct{}

func (e *executor) AddColumn(n string) error {
	if err := checkAdd(n); err != nil {
		return errors.Trace(err)
	}
	return findTable(n)
}

func checkAdd(n string) error {
	if n == "a" {
		return dbterror.ErrColumnExists.GenWithStackByArgs(n)
	}
	if n == "b" {
		return dbterror.ErrNoColumn.FastGenByArgs(n)
	}
	if n == "c" {
		return dbterror.ErrUnsupported
	}
	if n == "d" {
		return errors.Trace(dbterror.ErrNoColumn)
	}
	ctx.AppendWarning(dbterror.ErrColumnExists.FastGenByArgs(n))
	return errors.New("other")
}

func findTable(n string) error {
	f := func() error { return dbterror.ErrTableMissing.FastGenByArgs(n) }
	if n == "" {
		return fmt.Errorf("no name")
	}
	return f()
}
`,
		})
		sites, err := Sites(root, []string{"ddl"})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range sites {
			how := "bare"
			if s.Stack {
				how = "stack"
			}
			if s.Warns {
				how = "warning"
			}
			got = append(got, fmt.Sprintf("%s %s:%d %s %d %s [%s]", s.Func, s.File, s.Line, s.Name, s.Errno, how, strings.Join(s.Frames, ", ")))
		}
		const add, check = "ddl.(*executor).AddColumn (ddl/column.go)", "ddl.checkAdd (ddl/column.go)"
		want := []string{
			"ddl.checkAdd ddl/column.go:21 ErrColumnExists 1060 stack [" + check + "]",
			// The ways up are the functions', not the calls': checkAdd traces
			// another error, and AddColumn hands another one on, so checkAdd's
			// own frame and none are listed with AddColumn's, the only true one.
			"ddl.checkAdd ddl/column.go:24 ErrNoColumn 1054 bare [" + add + ", " + check + ", none]",
			"ddl.checkAdd ddl/column.go:27 ErrUnsupported 8200 bare [" + add + ", " + check + ", none]",
			"ddl.checkAdd ddl/column.go:30 ErrNoColumn 1054 stack [" + check + "]",
			"ddl.checkAdd ddl/column.go:32 ErrColumnExists 1060 warning [" + add + ", " + check + ", none]",
			"ddl.checkAdd ddl/column.go:33 errors.New 1105 stack [" + check + "]",
			// AddColumn hands findTable's error on as it is.
			"ddl.findTable ddl/column.go:37 ErrTableMissing 1146 bare [" + add + ", none]",
			"ddl.findTable ddl/column.go:39 fmt.Errorf 1105 bare [" + add + ", none]",
		}
		if !slices.Equal(got, want) {
			t.Errorf("pkg %q:\ngot\n%s\nwant\n%s", pkg, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// TestGrammarSites holds that an action's error is its rule's, that one the
// parser turns into a warning is one, and that a syntax error, which has no
// name, is no site.
func TestGrammarSites(t *testing.T) {
	root := writeTree(t, "pkg", map[string]string{
		"parser/yy_parser.go": "package parser\n\nimport \"" + module + "pkg/parser/mysql\"\n\nvar ErrNoTable = terror.ClassParser.NewStd(mysql.ErrNoSuchTable)\n",
		"parser/ast/ddl.go":   "package ast\n\nimport \"" + module + "pkg/parser/mysql\"\n\nvar ErrName = terror.ClassDDL.NewStd(mysql.ErrDupFieldName)\n",
		"parser/parser.y": `%%
TableName:
	Identifier
	{
		yylex.AppendError(ast.ErrName.GenWithStackByArgs($1))
		return 1
	}
|	Other
	{
		yylex.AppendError(yylex.Errorf("no name"))
	}

Option:
	"OPTION"
	{
		yylex.AppendError(ErrNoTable)
		parser.lastErrorAsWarn()
	}
`,
	})
	sites, err := Sites(root, []string{"parser", "parser/ast"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range sites {
		got = append(got, fmt.Sprintf("%s %s:%d %s %d warns=%v %v", s.Func, s.File, s.Line, s.Name, s.Errno, s.Warns, s.Frames))
	}
	want := []string{
		"rule:TableName parser/parser.y:5 ErrName 1060 warns=false [none]",
		"rule:Option parser/parser.y:16 ErrNoTable 1146 warns=true [none]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestSitesOfVariables holds the errors a call hides: one a parameter names,
// one kept in a field that another function returns, and a job's warning.
func TestSitesOfVariables(t *testing.T) {
	root := writeTree(t, "pkg", map[string]string{
		"ddl/check.go": `package ddl

import (
	"github.com/pingcap/errors"
	"` + module + `pkg/infoschema"
)

func tooLong(n string, errTooLong *terror.Error) error {
	return errTooLong.GenWithStackByArgs(n)
}

type checker struct{ err error }

func (c *checker) enter(n string) {
	c.err = infoschema.ErrTableNotExists.FastGenByArgs(n)
	job.Warning = toTError(errors.New(n))
}

func check(n string) error {
	c := &checker{}
	c.enter(n)
	return errors.Trace(c.err)
}
`,
		"infoschema/error.go": "package infoschema\n\nimport mysql \"" + module + "pkg/errno\"\n\nvar ErrTableNotExists = ClassSchema.NewStd(mysql.ErrNoSuchTable)\n",
	})
	sites, err := Sites(root, []string{"ddl"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range sites {
		got = append(got, fmt.Sprintf("%s:%d %s %d warns=%v [%s]", s.Func, s.Line, s.Name, s.Errno, s.Warns, strings.Join(s.Frames, ", ")))
	}
	want := []string{
		"ddl.tooLong:9 errTooLong 0 warns=false [ddl.tooLong (ddl/check.go)]",
		"ddl.(*checker).enter:15 ErrTableNotExists 1146 warns=false [ddl.check (ddl/check.go), none]",
		"ddl.(*checker).enter:16 errors.New 1105 warns=true [ddl.(*checker).enter (ddl/check.go)]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestSitesOfEmptyStacks holds that an error made with an empty stack is one
// no function traces, where the release's errors library takes the empty
// stack for one, and that an error returned as it is declared is traced.
func TestSitesOfEmptyStacks(t *testing.T) {
	const own = "ddl.drop (ddl/drop.go)"
	for version, want := range map[string][]string{
		"v0.11.5-0.20231212100244-799fae176cfb": {"8 [none]", "10 [" + own + "]"},
		"v0.11.5-0.20240318064555-6bd07397691f": {"8 [" + own + ", none]", "10 [" + own + "]"},
	} {
		root := writeTree(t, "", map[string]string{
			"ddl/drop.go": `package ddl

import "github.com/pingcap/errors"
import "` + module + `infoschema"

func drop(n string) error {
	if n == "" {
		return errors.Trace(infoschema.ErrTableNotExists.FastGenByArgs(n))
	}
	return errors.Trace(infoschema.ErrTableNotExists)
}
`,
			"infoschema/error.go": "package infoschema\n\nimport mysql \"" + module + "errno\"\n\nvar ErrTableNotExists = ClassSchema.NewStd(mysql.ErrNoSuchTable)\n",
		})
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/pingcap/tidb\n\nrequire github.com/pingcap/errors "+version+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sites, err := Sites(root, []string{"ddl"})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range sites {
			got = append(got, fmt.Sprintf("%d [%s]", s.Line, strings.Join(s.Frames, ", ")))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", version, got, want)
		}
	}
}
