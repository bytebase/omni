package ddlcorpus

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestFormReaderFails holds a reader that cannot start to its error, with its
// temporary directory removed.
func TestFormReaderFails(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	r, err := newFormReader(t.Context(), filepath.Join(tmp, "none.tar.gz"), "parser")
	if r != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, %v", r, err)
	}
	left, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("%s is left", left[0].Name())
	}
}

// TestFormReader holds the numbers a release's generated parser prints to the
// alternatives of its parser.y: newFormReader fails unless each rule has as
// many alternatives as numbers, each with as many symbols, and the statements
// here take the alternatives a reader of parser.y expects of them, chosen
// where neighbors have as many symbols.
func TestFormReader(t *testing.T) {
	for _, r := range releases {
		t.Run(r.version, func(t *testing.T) {
			t.Parallel()
			tarball := enginetest.Fetched(t, filepath.Join("..", "..", "testdata", "sources.tsv"), r.source)
			fr, err := newFormReader(t.Context(), tarball, r.parser)
			if err != nil {
				t.Fatal(err)
			}
			defer fr.Close()
			t.Logf("%d alternatives", len(fr.forms))
			for _, tc := range []struct{ setup, sql, form string }{
				{"", "ALTER TABLE t DROP COLUMN b", `AlterTableSpec: "DROP" ColumnKeywordOpt IfExists ColumnName RestrictOrCascadeOpt`},
				{"", "ALTER TABLE t DROP COLUMN b RESTRICT", `RestrictOrCascadeOpt: "RESTRICT"`},
				{"", "ALTER TABLE t DROP COLUMN b CASCADE", `RestrictOrCascadeOpt: "CASCADE"`},
				{"", "ALTER TABLE t ADD COLUMN x TINYINT", `IntegerType: "TINYINT"`},
				{"", "ALTER TABLE t ADD COLUMN x SMALLINT", `IntegerType: "SMALLINT"`},
				{"", "ALTER TABLE t ADD COLUMN x INT FIRST", `IntegerType: "INT"`},
				{"", "ALTER TABLE t ADD COLUMN x INTEGER", `IntegerType: "INTEGER"`},
				{"", "ALTER TABLE t ADD COLUMN x BIGINT", `IntegerType: "BIGINT"`},
				{"", "ALTER TABLE t ADD COLUMN x INT FIRST", `ColumnPosition: "FIRST"`},
				{"", "ALTER TABLE t ADD COLUMN x INT", `ColumnPosition: %empty`},
				{"", "ALTER TABLE t ADD COLUMN x INT AS (a) VIRTUAL", `VirtualOrStored: "VIRTUAL"`},
				{"", "ALTER TABLE t ADD COLUMN x INT AS (a) STORED", `VirtualOrStored: "STORED"`},
				{"", "ALTER TABLE t ADD COLUMN x MEDIUMTEXT", `TextType: "MEDIUMTEXT"`},
				{"", "ALTER TABLE t ADD COLUMN x LONGTEXT", `TextType: "LONGTEXT"`},
				{"", "ALTER TABLE t ADD COLUMN x INT NULL", `ColumnOption: "NULL"`},
				{"", "ALTER TABLE t ADD COLUMN x INT AUTO_INCREMENT", `ColumnOption: "AUTO_INCREMENT"`},
				{"", "ALTER TABLE t ADD COLUMN x INT COMMENT 'c'", `ColumnOption: "COMMENT" stringLit`},
				{"", "ALTER TABLE t ADD COLUMN x TEXT COLLATE utf8mb4_bin", `ColumnOption: "COLLATE" CollationName`},
				{"", "ALTER TABLE t ALGORITHM = DEFAULT", `AlgorithmClause: "ALGORITHM" EqOpt "DEFAULT"`},
				{"", "ALTER TABLE t ALGORITHM = COPY", `AlgorithmClause: "ALGORITHM" EqOpt "COPY"`},
				{"", "ALTER TABLE t ALGORITHM = INPLACE", `AlgorithmClause: "ALGORITHM" EqOpt "INPLACE"`},
				{"", "ALTER TABLE t ALGORITHM = INSTANT", `AlgorithmClause: "ALGORITHM" EqOpt "INSTANT"`},
				{"", "ALTER TABLE t DISABLE KEYS", `AlterTableSpec: "DISABLE" "KEYS"`},
				{"", "ALTER TABLE t ENABLE KEYS", `AlterTableSpec: "ENABLE" "KEYS"`},
				{"", "ALTER TABLE t RENAME TO u", `AlterTableSpec: "RENAME" "TO" TableName`},
				{"", "ALTER TABLE t RENAME AS u", `AlterTableSpec: "RENAME" "AS" TableName`},
				{"", "ALTER TABLE t CACHE", `AlterTableSpec: "CACHE"`},
				{"", "ALTER TABLE t NOCACHE", `AlterTableSpec: "NOCACHE"`},
				{"", "ALTER TABLE t MODIFY COLUMN b INT", `AlterTableSpec: "MODIFY" ColumnKeywordOpt IfExists ColumnDef ColumnPosition`},
				{"", "ALTER TABLE t ADD COLUMN b INT", `AlterTableSpec: "ADD" ColumnKeywordOpt IfNotExists ColumnDef ColumnPosition`},
				{"SET SESSION sql_mode = 'ANSI_QUOTES'", `ALTER TABLE t DROP COLUMN "b"`, `AlterTableSpec: "DROP" ColumnKeywordOpt IfExists ColumnName RestrictOrCascadeOpt`},
			} {
				g := ddlcorpus.Generated{Statement: tc.sql}
				if tc.setup != "" {
					g.Setup = []string{tc.setup}
				}
				got, err := fr.Forms(t.Context(), g)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Contains(got, tc.form) {
					t.Errorf("%s takes no %s but:\n%q", tc.sql, tc.form, got)
				}
			}
		})
	}
}
