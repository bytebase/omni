package completion

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

const (
	ofKeyword  = analysis.CandidateKeyword
	ofCatalog  = analysis.CandidateCatalog
	ofSchema   = analysis.CandidateSchema
	ofTable    = analysis.CandidateTable
	ofView     = analysis.CandidateView
	ofMatView  = analysis.CandidateMaterializedView
	ofColumn   = analysis.CandidateColumn
	ofFunction = analysis.CandidateFunction
	ofProc     = analysis.CandidateProcedure
)

// TestNames holds the names offered at a caret, per type, to exactly the ones
// wanted. Which names a query's clauses see is TestScopeMatchesTheServer's.
func TestNames(t *testing.T) {
	const (
		catalogs = "other workspace"
		schemas  = "omni_completion sales"
	)
	type want map[analysis.CandidateType]string
	for _, tc := range []struct {
		sql  string
		want want
	}{
		{"SELECT * FROM ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: "t u", ofView: "v"}},
		{"SELECT * FROM o‸", want{ofCatalog: "other", ofSchema: "omni_completion", ofTable: ""}},
		{"SELECT * FROM SALES.‸", want{ofCatalog: "", ofSchema: "", ofTable: "orders raw", ofMatView: "daily", ofFunction: ""}},
		{"SELECT * FROM other.‸", want{ofCatalog: "", ofSchema: "default", ofTable: ""}},
		{"SELECT * FROM Other.default.‸", want{ofSchema: "", ofTable: "far"}},
		{"SELECT * FROM `other`.`default`.f‸", want{ofTable: "far"}},
		{"SELECT * FROM missing.default.‸", want{ofSchema: "", ofTable: ""}},
		{"SELECT * FROM t JOIN sales.o‸ ON true", want{ofTable: "orders"}},
		{"SELECT * FROM t‸", want{ofTable: "t", ofFunction: "table_changes() table_changes_by_path() table_files() tf()"}},
		{"SELECT * FROM t‸()", want{ofFunction: "table_changes table_changes_by_path table_files tf"}},
		{"SELECT other.default.far.‸ FROM other.default.far", want{ofColumn: "z"}},
		{"SELECT o.‸ FROM sales.orders o", want{ofColumn: "id total"}},
		{"SELECT omni_completion.‸ FROM t", want{ofFunction: "f()", ofTable: ""}},
		{"SELECT fl‸(1)", want{ofFunction: "flatten float floor"}},
		{"SELECT mi‸ FROM t", want{ofColumn: "`Mixed Case`"}},
		{"SELECT `mi‸ FROM t", want{ofColumn: "Mixed Case"}},
		{"SELECT `mi‸` FROM t", want{ofColumn: "Mixed Case"}},
		{"SELECT u.o‸ FROM u", want{ofColumn: "`order`"}},
		{"SELECT a ‸ FROM t", want{ofColumn: "", ofFunction: "", ofTable: ""}},
		{"SELECT a AS ‸ FROM t", want{ofColumn: "", ofFunction: "", ofTable: "", ofKeyword: ""}},
		{"SELECT * FROM t ‸", want{ofColumn: "", ofTable: "", ofSchema: ""}},
		{"SELECT * FROM t LIMIT fl‸", want{ofColumn: "", ofFunction: "flatten() float() floor()"}},
		{"SELECT * FROM t LIMIT omni_completion.‸", want{ofFunction: "f()", ofTable: ""}},
		{"SELECT * FROM t LIMIT 1 ‸", want{ofFunction: ""}},
		{"SELECT z.a‸ FROM t TIMESTAMP AS OF current_timestamp() - INTERVAL 1 DAY AS z", want{ofColumn: "a arr"}},
		{"SELECT z.a‸ FROM t TIMESTAMP AS OF TIMESTAMP '2026-01-01' z", want{ofColumn: "a arr"}},
		{"SELECT * FROM t TIMESTAMP AS OF date_sub(fl‸, 1)", want{ofColumn: "", ofFunction: "flatten() float() floor()"}},
		{"SELECT * FROM t VERSION AS OF ‸", want{ofFunction: "", ofColumn: ""}},
		{"RESTORE TABLE t TO TIMESTAMP AS OF fl‸", want{ofFunction: "flatten() float() floor()"}},
		{"EXECUTE IMMEDIATE fl‸", want{ofFunction: "flatten() float() floor()"}},
		{"EXECUTE IMMEDIATE 'SELECT 1' INTO ‸", want{ofFunction: ""}},
		{"BEGIN DECLARE x INT DEFAULT fl‸", want{ofFunction: "flatten() float() floor()"}},
		{"ALTER TABLE t ALTER COLUMN a SET DEFAULT fl‸", want{ofFunction: "flatten() float() floor()"}},
		{"CREATE CONNECTION c TYPE mysql OPTIONS (host 'x', password fl‸)", want{ofFunction: "flatten() float() floor()"}},
		{"ALTER TABLE t ALTER COLUMN a SET MASK ‸", want{ofFunction: "f nested tf", ofSchema: schemas}},
		{"ALTER TABLE t SET ROW FILTER ‸ ON (a)", want{ofFunction: "f nested tf", ofSchema: schemas}},
		{"CREATE TABLE x (a INT MASK ‸)", want{ofFunction: "f nested tf"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER ‸ TO x FOR TABLES", want{ofFunction: "f nested tf"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER f TO x FOR TABLES WHEN ‸", want{ofFunction: "has_tag() has_tag_value()"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER f TO x FOR TABLES WHEN has_tag('a') AND ‸", want{ofFunction: "has_tag() has_tag_value()"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER f TO x FOR TABLES MATCH COLUMNS ‸", want{ofFunction: "has_tag() has_tag_value()"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER f TO x FOR TABLES MATCH COLUMNS has_tag('a') AS k, ‸", want{ofFunction: "has_tag() has_tag_value()"}},
		{"CREATE POLICY p ON TABLE t ROW FILTER f TO x FOR TABLES MATCH COLUMNS has_tag('a') ‸", want{ofFunction: ""}},
		{"FROM t |> SELECT . ‸", want{ofTable: ""}},
		{"FROM t |> SELECT . |> SELECT ‸", want{ofTable: ""}},
		{"SELECT 'a ‸' FROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},
		{"SELECT \"a ‸\" FROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},
		{"SELECT a -- ‸\nFROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},
		{"SELECT a /* ‸ */ FROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},
		{"SELECT 12‸ FROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},
		{"SELECT :a‸ FROM t", want{ofColumn: "", ofKeyword: "", ofFunction: ""}},

		{"INSERT INTO ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: "t u", ofFunction: ""}},
		{"INSERT INTO t (‸", want{ofColumn: "`Mixed Case` a arr b"}},
		{"INSERT INTO t (a, ‸) VALUES (1, 2)", want{ofColumn: "`Mixed Case` a arr b"}},
		{"COPY INTO ‸ FROM '/x' FILEFORMAT = CSV", want{ofTable: "t u"}},
		{"UPDATE ‸ SET a = 1", want{ofTable: "t u"}},
		{"DELETE FROM sales.‸", want{ofTable: "orders raw"}},
		{"MERGE INTO ‸ USING u ON true", want{ofTable: "t u"}},

		{"DROP TABLE ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: "t u", ofView: ""}},
		{"DROP TABLE IF EXISTS sales.‸", want{ofTable: "orders raw", ofMatView: ""}},
		{"DROP VIEW ‸", want{ofTable: "", ofView: "v"}},
		{"DROP MATERIALIZED VIEW sales.‸", want{ofTable: "", ofMatView: "daily"}},
		{"DROP FUNCTION ‸", want{ofFunction: "f nested tf", ofSchema: schemas}},
		{"DROP PROCEDURE ‸", want{ofProc: "refresh_all", ofFunction: ""}},
		{"DROP SCHEMA ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: ""}},
		{"DROP SCHEMA other.‸", want{ofSchema: "default"}},
		{"DROP CATALOG ‸", want{ofCatalog: catalogs, ofSchema: ""}},
		{"ALTER TABLE ‸", want{ofTable: "t u", ofSchema: schemas}},
		{"ALTER TABLE t DROP COLUMN ‸", want{ofColumn: "`Mixed Case` a arr b"}},
		{"ALTER TABLE t RENAME COLUMN ‸ TO z", want{ofColumn: "`Mixed Case` a arr b"}},
		{"ALTER TABLE t ALTER COLUMN ‸ SET NOT NULL", want{ofColumn: "`Mixed Case` a arr b"}},
		{"ALTER TABLE sales.orders ADD COLUMN x INT AFTER ‸", want{ofColumn: "id total"}},
		{"ALTER TABLE t CLUSTER BY (‸)", want{ofColumn: "`Mixed Case` a arr b"}},
		{"ALTER TABLE t ADD COLUMN ‸", want{ofColumn: "", ofTable: ""}},
		{"TRUNCATE TABLE ‸", want{ofTable: "t u"}},
		{"OPTIMIZE ‸", want{ofTable: "t u"}},
		{"OPTIMIZE t WHERE ‸", want{ofColumn: "`Mixed Case` a arr b"}},
		{"OPTIMIZE t ZORDER BY (‸)", want{ofColumn: "`Mixed Case` a arr b"}},
		{"VACUUM ‸", want{ofTable: "t u"}},
		{"COMMENT ON TABLE ‸", want{ofTable: "t u"}},
		{"COMMENT ON COLUMN u.‸", want{ofColumn: "`order` a c"}},
		{"GRANT SELECT ON TABLE ‸ TO x", want{ofTable: "t u"}},
		{"CREATE TABLE ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: ""}},
		{"CREATE TABLE x LIKE ‸", want{ofTable: "t u"}},
		{"CREATE TABLE x SHALLOW CLONE ‸", want{ofTable: "t u"}},
		{"CREATE OR REPLACE VIEW x AS SELECT ‸ FROM v", want{ofColumn: "va vc"}},
		{"CREATE TABLE x AS SELECT * FROM ‸", want{ofTable: "t u", ofView: "v"}},

		{"CALL ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofProc: "refresh_all", ofFunction: ""}},
		{"USE ‸", want{ofCatalog: catalogs, ofSchema: schemas}},
		{"USE CATALOG ‸", want{ofCatalog: catalogs, ofSchema: ""}},
		{"USE SCHEMA other.‸", want{ofSchema: "default"}},
		{"SHOW TABLES IN ‸", want{ofCatalog: catalogs, ofSchema: schemas, ofTable: ""}},
		{"SHOW SCHEMAS IN ‸", want{ofCatalog: catalogs, ofSchema: ""}},
		{"SHOW COLUMNS IN ‸", want{ofTable: "t u"}},
		{"SHOW CREATE TABLE ‸", want{ofTable: "t u"}},
		{"DESCRIBE ‸", want{ofTable: "t u", ofView: "v"}},
		{"DESCRIBE t ‸", want{ofColumn: "`Mixed Case` a arr b"}},
		{"DESCRIBE HISTORY ‸", want{ofTable: "t u"}},
		{"EXPLAIN SELECT ‸ FROM v", want{ofColumn: "va vc"}},
		{"CREATE TABLE x (s STRUCT<p: INT, q: MAP<STRING, INT>>, a INT, CHECK (‸))", want{ofColumn: "a s"}},
		{"CREATE FUNCTION g(p INT, q INT) RETURNS INT RETURN ‸", want{ofColumn: "p q"}},
		{"CREATE FUNCTION g(p INT) RETURNS INT RETURN (SELECT max(‸) FROM v)", want{ofColumn: "p va vc"}},
		{"CREATE TABLE x (p INT, q INT, CONSTRAINT k CHECK (‸))", want{ofColumn: "p q"}},
		{"CREATE TABLE x (p INT, q INT) PARTITIONED BY (‸)", want{ofColumn: "p q"}},
		{"ALTER TABLE u ADD CONSTRAINT k CHECK (‸)", want{ofColumn: "`order` a c"}},
		{"CREATE FLOW g AS INSERT INTO ‸ SELECT 1", want{ofTable: "t u"}},
		{"REORG TABLE t WHERE ‸", want{ofColumn: "`Mixed Case` a arr b"}},

		{"BEGIN SELECT ‸ FROM v; END", want{ofColumn: "va vc"}},
		{"BEGIN SELECT 1; INSERT INTO u (‸) SELECT 1; END", want{ofColumn: "`order` a c"}},
		{"BEGIN IF true THEN DELETE FROM u WHERE ‸; END IF; END", want{ofColumn: "`order` a c"}},
		{"BEGIN IF CASE WHEN true THEN true ELSE false END THEN BEGIN SELECT ‸ FROM u; END; END IF; END", want{ofColumn: "`order` a c"}},
		{"BEGIN FOR r AS SELECT 1 AS k DO SELECT ‸ FROM u; END FOR; END", want{ofColumn: "`order` a c"}},
		{"BEGIN l: LOOP SELECT ‸ FROM u; END LOOP l; END", want{ofColumn: "`order` a c"}},
		{"BEGIN NOT ATOMIC SELECT ‸ FROM u; END", want{ofColumn: "`order` a c"}},
		{"BEGIN CASE WHEN true THEN SELECT 1; ELSE SELECT ‸ FROM u; END CASE; END", want{ofColumn: "`order` a c"}},
		{"BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN SELECT ‸ FROM u; END; END", want{ofColumn: "`order` a c"}},
		{"CREATE PROCEDURE p() LANGUAGE SQL SQL SECURITY INVOKER AS BEGIN SELECT ‸ FROM u; END", want{ofColumn: "`order` a c"}},
		{"SELECT ‸ FROM u /* unfinished", want{ofColumn: "`order` a c"}},
		{"SELECT ‸ FROM u -- FROM v", want{ofColumn: "`order` a c"}},
		{"SELECT ‸ FROM WORKSPACE.omni_completion.u", want{ofColumn: "`order` a c"}},
		{"BEGIN SELECT do, begin FROM u ORDER BY ‸; END", want{ofColumn: "`order` a c"}},
		{"CREATE VIEW x AS SELECT 1 AS begin FROM u ORDER BY ‸", want{ofColumn: "`order` a begin c"}},
	} {
		got := completeAt(t, fixtureRequest(), tc.sql)
		for typ, names := range tc.want {
			want, got := splitNames(names), append([]string{}, texts(got, typ)...)
			slices.Sort(want)
			slices.Sort(got)
			assert.Equal(t, strings.Join(want, " "), strings.Join(got, " "), "%v at %s", typ, tc.sql)
		}
	}
}

var nameRE = regexp.MustCompile("`[^`]*`|\\S+")

func splitNames(s string) []string {
	if s == "Mixed Case" {
		return []string{s}
	}
	return append([]string{}, nameRE.FindAllString(s, -1)...)
}

// TestKeywords holds the keywords at a caret to some it must and must not have.
func TestKeywords(t *testing.T) {
	for _, tc := range []struct{ sql, has, not string }{
		{"‸", "SELECT WITH FROM INSERT CREATE USE EXPLAIN BEGIN TABLE", "WHERE"},
		{"SEL‸", "SELECT", "SET"},
		{"SELECT ‸", "DISTINCT CASE NOT NULL TRY_CAST", "WHERE FROM"},
		{"SELECT a ‸", "FROM AS AND IS BETWEEN", "SELECT"},
		{"SELECT a FROM ‸", "LATERAL VALUES", "WHERE GROUP"},
		{"SELECT a FROM t ‸", "WHERE GROUP ORDER JOIN LEFT UNION LIMIT QUALIFY PIVOT TABLESAMPLE", "SELECT SET"},
		{"SELECT a FROM t LEFT ‸", "JOIN OUTER SEMI ANTI", "WHERE"},
		{"SELECT a FROM t GROUP ‸", "BY", "WHERE"},
		{"SELECT a FROM t ORDER BY a ‸", "ASC DESC NULLS LIMIT", "WHERE"},
		{"SELECT a FROM t WHERE a ‸", "IS IN LIKE BETWEEN AND OR NOT", "WHERE"},
		{"SELECT sum(a) OVER (‸", "PARTITION ORDER", "WHERE"},
		{"SELECT CASE WHEN a THEN b ‸", "WHEN ELSE END", "FROM"},
		{"WITH c AS (SELECT 1) ‸", "SELECT INSERT", "WHERE"},
		{"SELECT (SELECT a FROM t ‸)", "WHERE GROUP", "SELECT"},
		{"FROM t |> ‸", "SELECT WHERE EXTEND AGGREGATE DROP JOIN", "FROM"},
		{"INSERT ‸", "INTO OVERWRITE", "SELECT"},
		{"INSERT INTO t ‸", "VALUES SELECT", "WHERE"},
		{"UPDATE t ‸", "SET", "FROM"},
		{"MERGE INTO t USING u ON t.a = u.a ‸", "WHEN", "WHERE"},
		{"MERGE INTO t USING u ON t.a = u.a WHEN ‸", "MATCHED NOT", ""},
		{"CREATE ‸", "TABLE VIEW FUNCTION SCHEMA OR", "SELECT"},
		{"CREATE TABLE ‸", "IF", "SELECT"},
		{"DROP ‸", "TABLE VIEW FUNCTION SCHEMA", "SELECT"},
		{"ALTER TABLE t ‸", "ADD DROP RENAME SET", "SELECT"},
		{"SHOW ‸", "TABLES SCHEMAS COLUMNS CREATE", "SELECT"},
		{"BEGIN SELECT 1; ‸", "SELECT INSERT END", "WHERE"},
		{"BEGIN IF a THEN SELECT 1; ‸", "ELSE ELSEIF END", "WHERE"},
		{"SELECT a, b, c, d ‸", "FROM AS", "SELECT"},
		{"SELECT a, b FROM t, u, v ‸", "WHERE JOIN", "FROM"},
		{"SELECT sum(a) OVER (PARTITION BY a, b ORDER BY c, d, e ‸)", "ROWS RANGE DESC", "PARTITION"},
	} {
		got := texts(completeAt(t, fixtureRequest(), tc.sql), ofKeyword)
		assert.Subset(t, got, strings.Fields(tc.has), tc.sql)
		for _, word := range strings.Fields(tc.not) {
			assert.NotContains(t, got, word, tc.sql)
		}
	}
}

func TestReadOnlyOffersReadsAlone(t *testing.T) {
	request := fixtureRequest()
	request.ReadOnly = true
	require.ElementsMatch(t, []string{"SELECT", "WITH", "FROM", "VALUES", "TABLE", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "LIST"}, texts(completeAt(t, request, "‸"), ofKeyword))
	require.NotContains(t, texts(completeAt(t, request, "WITH c AS (SELECT 1) ‸"), ofKeyword), "INSERT")
}

// TestPosition places the caret by line and UTF-16 column, in one statement of
// several.
func TestPosition(t *testing.T) {
	sql := "SELECT * FROM missing WHERE;\nSELECT '😀é', ‸\n  FROM v;\nDELETE FROM u"
	require.Equal(t, []string{"va", "vc"}, texts(completeAt(t, fixtureRequest(), sql), ofColumn))
	require.Equal(t, []string{"va", "vc"}, texts(completeAt(t, fixtureRequest(), "SELECT 1; SELECT v.‸ FROM v"), ofColumn))
	require.Contains(t, texts(completeAt(t, fixtureRequest(), "SELECT 1;‸"), ofKeyword), "SELECT")
}

func TestCandidateDetail(t *testing.T) {
	got := completeAt(t, fixtureRequest(), "SELECT * FROM t, sales.orders WHERE ‸")
	require.Contains(t, got, analysis.Candidate{Type: ofColumn, Text: "total", Definition: "sales.orders | DECIMAL(10,2)"})
	require.Contains(t, got, analysis.Candidate{Type: ofFunction, Text: "f()", Definition: "f(x INT)"})
	require.Contains(t, completeAt(t, fixtureRequest(), "SELECT * FROM ‸"), analysis.Candidate{Type: ofTable, Text: "t", Definition: "omni_completion.t", Comment: "the t table"})
}

// TestWithoutMetadata completes what the statement itself says when the catalog
// is missing or fails.
func TestWithoutMetadata(t *testing.T) {
	failing := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return nil, errors.New("down") },
		GetDatabase:       func(context.Context, string) (*analysis.Database, error) { return nil, errors.New("down") },
	}
	for _, catalog := range []analysis.Catalog{{}, failing} {
		request := analysis.CompletionRequest{DefaultDatabase: "workspace", Catalog: catalog}
		require.Equal(t, []string{"k"}, texts(completeAt(t, request, "WITH w AS (SELECT a AS k FROM t) SELECT ‸ FROM w"), ofColumn))
		require.Equal(t, []string{"w"}, texts(completeAt(t, request, "WITH w AS (SELECT 1) SELECT * FROM ‸"), ofTable))
		require.Contains(t, texts(completeAt(t, request, "SELECT ab‸"), ofFunction), "abs()")
	}
}

// TestLoadsFewCatalogs bounds the catalogs one completion loads.
func TestLoadsFewCatalogs(t *testing.T) {
	request := fixtureRequest()
	loads := 0
	get := request.Catalog.GetDatabase
	request.Catalog.ListDatabaseNames = nil
	request.Catalog.GetDatabase = func(ctx context.Context, name string) (*analysis.Database, error) {
		loads++
		return get(ctx, name)
	}
	completeAt(t, request, "SELECT ‸ FROM a.s.t, b.s.t, c.s.t, d.s.t, e.s.t, f.s.t, a.s.u")
	require.LessOrEqual(t, loads, maxCatalogLoads+1)
}

// accepted returns the statements of the parser's corpus the engine accepts.
func accepted(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../parser/testdata/compat.tsv")
	require.NoError(t, err)
	var out []string
	for line := range strings.Lines(string(data)) {
		cells := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(cells) == 5 && cells[0] == "accept" && cells[1] == "accept" && !strings.Contains(cells[4], `\`) {
			out = append(out, cells[4])
		}
	}
	require.NotEmpty(t, out)
	return out
}

// TestEveryCaret completes statements of the corpus cut or whole at every byte,
// valid text or not.
func TestEveryCaret(t *testing.T) {
	statements := accepted(t)
	cat := newCatalog(context.Background(), fixtureRequest())
	carets := 0
	for i := 0; i < len(statements); i += 53 {
		sql := statements[i]
		for caret := 0; caret <= len(sql); caret++ {
			carets++
			for _, stmt := range []string{sql, sql[:caret]} {
				word, before, ok := caretWordAt(stmt, caret)
				if !ok {
					continue
				}
				after, _ := parser.Tokenize(stmt[word.end:])
				s := newScope(newOutline(before, after[:max(0, len(after)-1)]), cat)
				p, levels := s.atCaret()
				_, qualifier := s.caretChain()
				c := &collector{scope: s, word: word}
				c.names(p, levels, qualifier)
				s.keywordPrefix(stmt[:word.start])
				for _, candidate := range c.out {
					require.NotContains(t, candidate.Text, placeholder, stmt)
				}
			}
		}
	}
	require.Greater(t, carets, 5000)
}

// TestBrokenStatements completes in statements that miss, repeat or swap words:
// none panics.
func TestBrokenStatements(t *testing.T) {
	statements := slices.Concat(columnCases, relationCases)
	var words []string
	for _, sql := range statements {
		words = append(words, strings.Fields(regexp.MustCompile(`[(),.]|\|>|->`).ReplaceAllString(sql, " $0 "))...)
	}
	marks := []string{".", ".", ",", "(", ")", "|>", "SELECT", "FROM", "AS", "BY", "WITH", "JOIN", "LATERAL", "PIVOT", "BIN BY (", "BEGIN", "IN", "ON"}
	random := rand.New(rand.NewPCG(1, 2))
	word := func() string {
		if random.IntN(2) == 0 {
			return marks[random.IntN(len(marks))]
		}
		return words[random.IntN(len(words))]
	}
	cat := newCatalog(context.Background(), fixtureRequest())
	for range 20000 {
		at := random.IntN(len(words) - 25)
		stmt := slices.Clone(words[at : at+5+random.IntN(20)])
		for range 1 + random.IntN(3) {
			i := random.IntN(len(stmt))
			switch random.IntN(3) {
			case 0:
				stmt = slices.Delete(stmt, i, i+1)
			case 1:
				stmt[i] = word()
			case 2:
				stmt = slices.Insert(stmt, i, word())
			}
		}
		i := random.IntN(len(stmt) + 1)
		before, _ := parser.Tokenize(strings.ReplaceAll(strings.Join(stmt[:i], " "), "‸", " "))
		after, _ := parser.Tokenize(strings.ReplaceAll(strings.Join(stmt[i:], " "), "‸", " "))
		sql := strings.Join(stmt[:i], " ") + " ‸ " + strings.Join(stmt[i:], " ")
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s: %v", sql, r)
				}
			}()
			s := newScope(newOutline(before[:max(0, len(before)-1)], after[:max(0, len(after)-1)]), cat)
			p, levels := s.atCaret()
			_, qualifier := s.caretChain()
			(&collector{scope: s}).names(p, levels, qualifier)
		}()
	}
}

// TestPlacesMatchTheParser holds the place of each name the parser reads in the
// corpus to what it read there: a relation, a function or a procedure.
func TestPlacesMatchTheParser(t *testing.T) {
	names, wrong := 0, []string{}
	for _, sql := range accepted(t) {
		result, err := parser.Parse(sql)
		if err != nil {
			continue
		}
		for _, ref := range result.Names {
			if ref.Kind == parser.NamePath {
				continue
			}
			start := ref.Loc.Start
			word, before, ok := caretWordAt(sql, start)
			if !ok {
				continue
			}
			for word.end < len(sql) && isWordByte(sql[word.end]) {
				word.end++
			}
			after, err := parser.Tokenize(sql[word.end:])
			if err != nil {
				continue
			}
			s := newScope(newOutline(before, after[:len(after)-1]), newCatalog(context.Background(), analysis.CompletionRequest{}))
			p, _ := s.atCaret()
			names++
			var fits bool
			switch ref.Kind {
			case parser.NameTable:
				fits = p.kind == kindRelation
			case parser.NameProcedure:
				fits = p.kind == kindProcedure
			default:
				fits = p.kind == kindExpr || p.kind == kindConstant || p.kind == kindTags || p.kind == kindFunction || p.kind == kindRelation && p.from
			}
			if !fits {
				wrong = append(wrong, sql[:start]+"‸"+sql[start:])
			}
		}
	}
	require.Greater(t, names, 1000)
	slices.Sort(wrong)
	wrong = slices.Compact(wrong)
	// The rest are keywords used as names and the sources of a streaming flow.
	require.LessOrEqual(t, len(wrong), 20, strings.Join(wrong, "\n"))
}

// TestStatementsOnTables offers a table where a statement other than a query
// takes one.
func TestStatementsOnTables(t *testing.T) {
	for _, sql := range []string{
		"SELECT * FROM STREAM(‸)",
		"CREATE STREAMING TABLE x FLOW AUTO CDC FROM STREAM(‸) KEYS (a) SEQUENCE BY a",
		"DESCRIBE TABLE EXTENDED ‸",
		"SHOW STATISTICS ‸",
		"SHOW STATISTICS FROM ‸ AS JSON",
	} {
		candidates := completeAt(t, fixtureRequest(), sql)
		require.True(t, slices.ContainsFunc(candidates, func(c analysis.Candidate) bool {
			return c.Type == analysis.CandidateTable && c.Text == "t"
		}), "%s: %v", sql, candidates)
	}
}

// TestCandidatesParse puts each candidate at the caret of a statement that a
// name completes: the parser accepts it.
func TestCandidatesParse(t *testing.T) {
	for _, sql := range slices.Concat(columnCases, relationCases) {
		for _, c := range completeAt(t, fixtureRequest(), sql) {
			if c.Type == ofKeyword {
				continue
			}
			full := strings.Replace(sql, "‸", c.Text, 1)
			_, err := parser.Parse(full)
			require.NoError(t, err, full)
		}
	}
}

// TestDeepNesting completes in statements far deeper and longer than any
// written by hand.
func TestDeepNesting(t *testing.T) {
	const n = 500
	for _, sql := range []string{
		strings.Repeat("(", n) + "‸",
		strings.Repeat("SELECT * FROM (", n) + "SELECT ‸ FROM t" + strings.Repeat(")", n),
		"SELECT ‸ FROM " + strings.Repeat("(SELECT * FROM ", n) + "t" + strings.Repeat(")", n),
		"SELECT ‸ FROM t" + strings.Repeat(" UNION ALL SELECT a FROM t", n),
		"SELECT ‸ FROM t" + strings.Repeat(" JOIN u ON t.a = u.a", n),
		"FROM t" + strings.Repeat(" |> EXTEND a AS b", n) + " |> SELECT ‸",
		"INSERT INTO t VALUES " + strings.Repeat("(1, 2),", n) + "(‸",
		"SELECT * FROM t WHERE a = 1" + strings.Repeat(" AND a = 1", 10*n) + " AND ‸",
		"BEGIN " + strings.Repeat("SELECT a FROM t;", 10*n) + " ‸",
	} {
		completeAt(t, fixtureRequest(), sql)
	}
}
