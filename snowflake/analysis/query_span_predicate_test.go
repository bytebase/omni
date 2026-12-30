package analysis

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/enginetest/cputime"
)

var predicateCatalog = testCatalog{
	"DB.PUBLIC.USERS":  {"ID", "NAME", "EMAIL", "SSN", "TAGS"},
	"DB.PUBLIC.ORDERS": {"ID", "USER_ID", "AMOUNT", "NOTE", "PATH"},
}

// predicateColumns resolves sql against predicateCatalog and returns its
// predicate columns as TABLE.COLUMN, all of which are in DB.PUBLIC.
func predicateColumns(t *testing.T, sql string) ([]string, error) {
	t.Helper()
	span, err := checkedSpan(t, sql, resolveOptions{
		DefaultDatabase: "DB",
		ResolveTable:    predicateCatalog.resolve,
	})
	if err != nil {
		return nil, err
	}
	out := []string{}
	for c := range span.PredicateColumns {
		if c.Database != "DB" || c.Schema != "PUBLIC" {
			return nil, fmt.Errorf("predicate column %+v is outside DB.PUBLIC", c)
		}
		out = append(out, c.Table+"."+c.Column)
	}
	sort.Strings(out)
	return out, nil
}

// The first group mirrors the MySQL predicate-column corpus, whose answers
// were checked against MySQL; the rest is Snowflake's own syntax.
func TestQuerySpanPredicateColumns(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{"where", "SELECT id FROM users WHERE email = 'x'", []string{"USERS.EMAIL"}},
		{"where reads no select-list column", "SELECT email FROM users WHERE id = 1", []string{"USERS.ID"}},
		{"join on", "SELECT u.id FROM users u JOIN orders o ON u.email = o.note", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"comma join", "SELECT u.id FROM users u, orders o WHERE u.id = o.user_id", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"in subquery", "SELECT u.id FROM users u WHERE u.id IN (SELECT user_id FROM orders WHERE note = 'x')", []string{"ORDERS.NOTE", "ORDERS.USER_ID", "USERS.ID"}},
		{"in subquery qualified", "SELECT u.id FROM users u WHERE u.id IN (SELECT o.user_id FROM orders o)", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"not in union subquery", "SELECT id FROM users WHERE email NOT IN (SELECT note FROM orders UNION SELECT name FROM users)", []string{"ORDERS.NOTE", "USERS.EMAIL", "USERS.NAME"}},
		{"exists correlated", "SELECT id FROM users WHERE EXISTS (SELECT 1 FROM orders o WHERE o.user_id = users.id AND o.amount > 1)", []string{"ORDERS.AMOUNT", "ORDERS.USER_ID", "USERS.ID"}},
		{"exists output", "SELECT id FROM users WHERE EXISTS (SELECT note FROM orders)", []string{}},
		{"not exists output", "SELECT id FROM users WHERE NOT EXISTS (SELECT note FROM orders WHERE amount > 1)", []string{"ORDERS.AMOUNT"}},
		{"exists output feeding a comparison", "SELECT id FROM users WHERE id IN (SELECT IFF(EXISTS (SELECT note FROM orders), 1, 0))", []string{"USERS.ID"}},
		{"having aggregate", "SELECT name, count(*) FROM users GROUP BY name HAVING max(ssn) > 'a'", []string{"USERS.SSN"}},
		{"having group column", "SELECT name FROM users GROUP BY name HAVING name = 'x'", []string{"USERS.NAME"}},
		{"cte", "WITH c AS (SELECT id, email FROM users WHERE ssn = '1') SELECT id FROM c WHERE email = 'x'", []string{"USERS.EMAIL", "USERS.SSN"}},
		{"cte chain", "WITH a AS (SELECT * FROM users WHERE ssn = '1'), b AS (SELECT id FROM a WHERE email = 'x') SELECT id FROM b", []string{"USERS.EMAIL", "USERS.SSN"}},
		{"cte unused", "WITH a AS (SELECT * FROM users WHERE ssn = '1') SELECT id FROM users", []string{}},
		{"cte column list", "WITH c (k, v) AS (SELECT id, ssn FROM users) SELECT k FROM c WHERE v = '1'", []string{"USERS.SSN"}},
		{"cte read by a subquery", "WITH c AS (SELECT user_id FROM orders WHERE amount > 1) SELECT id FROM users WHERE id IN (SELECT user_id FROM c)", []string{"ORDERS.AMOUNT", "ORDERS.USER_ID", "USERS.ID"}},
		{"recursive cte", "WITH RECURSIVE r AS (SELECT id FROM users WHERE ssn = '1' UNION ALL SELECT o.id FROM orders o JOIN r ON o.user_id = r.id) SELECT id FROM r", []string{"ORDERS.ID", "ORDERS.USER_ID", "USERS.ID", "USERS.SSN"}},
		{"cte intersect", "WITH c AS (SELECT ssn AS x FROM users INTERSECT SELECT note FROM orders) SELECT x FROM c", []string{"ORDERS.NOTE", "USERS.SSN"}},
		{"cte except with column list", "WITH c (x) AS (SELECT email FROM users EXCEPT SELECT note FROM orders) SELECT 1 FROM c", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"cte intersect unused", "WITH c AS (SELECT ssn FROM users INTERSECT SELECT note FROM orders) SELECT id FROM users", []string{}},
		{"recursive cte over an intersect", "WITH RECURSIVE r AS (SELECT id FROM users INTERSECT SELECT user_id FROM orders UNION ALL SELECT r.id FROM r WHERE r.id < 0) SELECT id FROM r", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"derived alias", "SELECT d.id FROM (SELECT id, email AS e FROM users) d WHERE d.e = 'x'", []string{"USERS.EMAIL"}},
		{"derived chain", "SELECT x FROM (SELECT y AS x FROM (SELECT ssn AS y FROM users) a) b WHERE x = '1'", []string{"USERS.SSN"}},
		{"derived where", "SELECT id FROM (SELECT id FROM users WHERE ssn = '1') t", []string{"USERS.SSN"}},
		{"derived join", "SELECT a.id FROM (SELECT id, ssn FROM users) a JOIN orders o ON a.ssn = o.note", []string{"ORDERS.NOTE", "USERS.SSN"}},
		{"derived join condition", "SELECT t.id FROM (SELECT u.id, u.ssn FROM users u JOIN orders o ON o.user_id = u.id) t WHERE t.ssn = '1'", []string{"ORDERS.USER_ID", "USERS.ID", "USERS.SSN"}},
		{"union", "SELECT id FROM users WHERE email = 'a' UNION SELECT id FROM orders WHERE note = 'b'", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"union all output", "SELECT email FROM users UNION ALL SELECT note FROM orders", []string{}},
		{"intersect", "SELECT email FROM users INTERSECT SELECT note FROM orders", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"except", "SELECT email FROM users EXCEPT SELECT note FROM orders", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"minus", "SELECT email FROM users MINUS SELECT note FROM orders", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"case", "SELECT id FROM users WHERE CASE WHEN ssn = '1' THEN 1 ELSE 0 END = 1", []string{"USERS.SSN"}},
		{"function", "SELECT id FROM users WHERE upper(email) = 'X'", []string{"USERS.EMAIL"}},
		{"coalesce", "SELECT id FROM users WHERE coalesce(ssn, email) = 'x'", []string{"USERS.EMAIL", "USERS.SSN"}},
		{"scalar subquery", "SELECT id FROM users WHERE id = (SELECT max(user_id) FROM orders)", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"like and is null", "SELECT id FROM users WHERE email LIKE '%a' AND name IS NOT NULL", []string{"USERS.EMAIL", "USERS.NAME"}},
		{"between", "SELECT id FROM users WHERE email BETWEEN 'a' AND 'b'", []string{"USERS.EMAIL"}},
		{"star", "SELECT * FROM users WHERE ssn IS NULL", []string{"USERS.SSN"}},
		{"in list", "SELECT id FROM users WHERE email IN ('a', 'b')", []string{"USERS.EMAIL"}},
		{"not", "SELECT id FROM users WHERE NOT (ssn = '1')", []string{"USERS.SSN"}},
		{"left join where", "SELECT u.id FROM users u LEFT JOIN orders o ON o.user_id = u.id WHERE o.amount > 5", []string{"ORDERS.AMOUNT", "ORDERS.USER_ID", "USERS.ID"}},
		{"join using", "SELECT name FROM users JOIN orders USING (id)", []string{"ORDERS.ID", "USERS.ID"}},
		{"natural join", "SELECT name FROM users NATURAL JOIN orders", []string{"ORDERS.ID", "USERS.ID"}},
		{"select-list subquery condition", "SELECT id, (SELECT max(amount) FROM orders o WHERE o.user_id = u.id) FROM users u", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"select-list exists", "SELECT EXISTS (SELECT note FROM orders WHERE amount > 1) FROM users", []string{"ORDERS.AMOUNT"}},
		{"inner scope first", "SELECT id FROM users WHERE id IN (SELECT id FROM orders WHERE amount > 1)", []string{"ORDERS.AMOUNT", "ORDERS.ID", "USERS.ID"}},
		{"unqualified correlated", "SELECT id FROM users WHERE EXISTS (SELECT 1 FROM orders WHERE ssn = user_id)", []string{"ORDERS.USER_ID", "USERS.SSN"}},
		{"correlated nearest enclosing query", "SELECT 1 FROM users WHERE EXISTS (SELECT 1 FROM orders WHERE EXISTS (SELECT 1 FROM (SELECT 1 AS z) x WHERE id = 1))", []string{"ORDERS.ID"}},
		{"join on resolves in the join first", "SELECT id FROM orders WHERE EXISTS (SELECT 1 FROM users u JOIN (SELECT 1 AS z) d ON id = 1)", []string{"USERS.ID"}},
		{"limit", "SELECT id FROM users WHERE id > 0 LIMIT 1", []string{"USERS.ID"}},
		{"limit subquery condition", "SELECT id FROM users LIMIT (SELECT count(*) FROM orders WHERE amount > 1)", []string{"ORDERS.AMOUNT"}},
		{"qualified by schema", "SELECT id FROM db.public.users WHERE public.users.ssn = '1'", []string{"USERS.SSN"}},

		{"select list only", "SELECT email, ssn FROM users", []string{}},
		{"order by", "SELECT email FROM users ORDER BY ssn", []string{}},
		{"group by", "SELECT ssn, count(*) FROM users GROUP BY ssn", []string{}},
		{"window", "SELECT id, row_number() OVER (PARTITION BY ssn ORDER BY email) FROM users", []string{}},
		{"order by subquery condition", "SELECT id FROM users u ORDER BY (SELECT max(amount) FROM orders o WHERE o.user_id = u.id)", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"group by subquery condition", "SELECT count(*) FROM users GROUP BY (SELECT max(amount) FROM orders WHERE note = 'x')", []string{"ORDERS.NOTE"}},
		{"top fetch offset", "SELECT TOP 1 id FROM users", []string{}},
		{"fetch", "SELECT id FROM users OFFSET 1 FETCH FIRST 1 ROWS ONLY", []string{}},

		{"qualify window", "SELECT id FROM users QUALIFY row_number() OVER (PARTITION BY ssn ORDER BY email) = 1", []string{"USERS.EMAIL", "USERS.SSN"}},
		{"qualify alias", "SELECT id, row_number() OVER (PARTITION BY ssn ORDER BY email) AS rn FROM users QUALIFY rn = 1", []string{"USERS.EMAIL", "USERS.SSN"}},
		{"where alias", "SELECT email AS e FROM users WHERE e = 'x'", []string{"USERS.EMAIL"}},
		{"alias without from", "SELECT (SELECT max(ssn) FROM users) AS s WHERE s = 'x'", []string{"USERS.SSN"}},
		{"alias without from in a subquery", "SELECT id FROM users WHERE EXISTS (SELECT (SELECT max(amount) FROM orders) AS m WHERE m > 0)", []string{"ORDERS.AMOUNT"}},
		{"alias named like another table's column", "SELECT email AS amount FROM users WHERE amount = 'x' AND id IN (SELECT user_id FROM orders)", []string{"ORDERS.USER_ID", "USERS.EMAIL", "USERS.ID"}},
		{"having alias", "SELECT name, max(ssn) AS m FROM users GROUP BY name HAVING m > 'a'", []string{"USERS.SSN"}},
		{"column before alias", "SELECT ssn AS email FROM users WHERE email = 'x'", []string{"USERS.EMAIL"}},
		{"connect by", "SELECT id FROM users START WITH name = 'a' CONNECT BY PRIOR id = ssn", []string{"USERS.ID", "USERS.NAME", "USERS.SSN"}},
		{"lateral flatten", "SELECT u.id FROM users u, LATERAL FLATTEN(input => u.tags) f", []string{"USERS.TAGS"}},
		{"table flatten unqualified", "SELECT id FROM users, TABLE(FLATTEN(input => tags))", []string{"USERS.TAGS"}},
		{"flatten output condition", "SELECT u.id FROM users u, LATERAL FLATTEN(input => u.tags) f WHERE f.value = 'x'", []string{"USERS.TAGS"}},
		{"flatten output named like a table column", "SELECT o.id FROM orders o, LATERAL FLATTEN(input => o.note) f WHERE f.path = 'x'", []string{"ORDERS.NOTE"}},
		{"lateral subquery", "SELECT u.id FROM users u, LATERAL (SELECT amount FROM orders o WHERE o.user_id = u.id) x", []string{"ORDERS.USER_ID", "USERS.ID"}},
		{"asof join", "SELECT u.id FROM users u ASOF JOIN orders o MATCH_CONDITION(u.id >= o.user_id) ON u.name = o.note", []string{"ORDERS.NOTE", "ORDERS.USER_ID", "USERS.ID", "USERS.NAME"}},
		{"lambda parameter", "SELECT id FROM users WHERE ARRAY_SIZE(FILTER(tags, x -> x = name)) > 0", []string{"USERS.NAME", "USERS.TAGS"}},
		{"lambda parameter shadows a column", "SELECT id FROM users WHERE ARRAY_SIZE(FILTER(tags, ssn -> ssn = 'x')) > 0", []string{"USERS.TAGS"}},
		{"identifier", "SELECT id FROM users WHERE IDENTIFIER('ssn') = 'x'", []string{"USERS.SSN"}},
		{"identifier alias", "SELECT email AS e FROM users WHERE IDENTIFIER('e') = 'x'", []string{"USERS.EMAIL"}},
		{"identifier join on", "SELECT u.id FROM users u JOIN orders o ON IDENTIFIER('u.email') = o.note", []string{"ORDERS.NOTE", "USERS.EMAIL"}},
		{"identifier in subquery", "SELECT id FROM users WHERE id IN (SELECT IDENTIFIER('user_id') FROM orders WHERE IDENTIFIER('note') = 'x')", []string{"ORDERS.NOTE", "ORDERS.USER_ID", "USERS.ID"}},
		{"identifier in derived table", "SELECT d.id FROM (SELECT id, IDENTIFIER('email') FROM users) d WHERE d.email = 'x'", []string{"USERS.EMAIL"}},
		{"identifier order by and group by", "SELECT count(*) FROM users GROUP BY IDENTIFIER($c) ORDER BY IDENTIFIER($c)", []string{}},
		{"set operation after a parenthesized with", "(WITH orders AS (SELECT id FROM users) SELECT id FROM orders) EXCEPT SELECT note FROM orders WHERE amount > 1", []string{"ORDERS.AMOUNT", "ORDERS.NOTE", "USERS.ID"}},

		{"limit after a parenthesis", "(SELECT id FROM users) LIMIT (SELECT MAX(amount) FROM orders)", []string{"ORDERS.AMOUNT"}},
		{"order by after a parenthesis", "(SELECT id FROM users) ORDER BY (SELECT 1 FROM orders WHERE note = 'x'), id", []string{"ORDERS.NOTE"}},
		{"order by of a cte", "WITH c (k) AS (SELECT ssn FROM users) SELECT id FROM orders UNION (SELECT id FROM users) ORDER BY (SELECT MAX(k) FROM c WHERE k > '1')", []string{"USERS.SSN"}},
		{"order by of a cte in the parenthesis", "(WITH c (k) AS (SELECT ssn FROM users) SELECT id FROM orders) ORDER BY (SELECT MAX(k) FROM c WHERE k > '1')", []string{"USERS.SSN"}},
		{"sorted cte", "WITH c AS ((SELECT id FROM users WHERE ssn = '1') INTERSECT (SELECT id FROM orders) ORDER BY 1) SELECT id FROM c", []string{"ORDERS.ID", "USERS.ID", "USERS.SSN"}},
		{"all", "SELECT id FROM users WHERE name <> ALL (SELECT note FROM orders)", []string{"ORDERS.NOTE", "USERS.NAME"}},
		{"star argument", "SELECT id FROM users u WHERE HASH(u.* EXCLUDE (id, tags)) = 1", []string{"USERS.EMAIL", "USERS.NAME", "USERS.SSN"}},
		{"bare star argument", "SELECT id FROM (SELECT id, ssn FROM users) WHERE HASH(*) = 1", []string{"USERS.ID", "USERS.SSN"}},

		// A nested query that cannot be resolved counts every column it
		// names, by name, in the tables the statement reads.
		{"unresolved nested query", "SELECT id FROM users WHERE id IN (SELECT ssn FROM missing)", []string{"USERS.ID", "USERS.SSN"}},
		{"unresolved nested query with an identifier", "SELECT id FROM users WHERE id IN (SELECT IDENTIFIER('ssn') FROM missing)", []string{"USERS.ID", "USERS.SSN"}},
		{"unresolved column", "SELECT id FROM users u WHERE missing.ssn = '1'", []string{"USERS.SSN"}},
		// A nested query that fails part-way through its WITH leaves no CTE
		// visible to the conditions after it.
		{"failed with leaves no cte", "SELECT name FROM users WHERE name IN (WITH orders AS (SELECT * FROM users), b AS (SELECT * FROM missing) SELECT 1 FROM b) AND EXISTS (SELECT 1 FROM orders o WHERE o.id = 1)", []string{"ORDERS.ID", "USERS.NAME"}},
		{"failed set operation with leaves no cte", "SELECT name FROM users WHERE name IN (WITH orders AS (SELECT * FROM users), b AS (SELECT * FROM missing) SELECT 1 FROM b UNION SELECT 1) AND EXISTS (SELECT 1 FROM orders o WHERE o.id = 1)", []string{"ORDERS.ID", "USERS.NAME"}},
		{"failed recursive cte leaves no cte", "SELECT name FROM users WHERE name IN (WITH RECURSIVE orders AS (SELECT * FROM users UNION ALL SELECT * FROM missing) SELECT 1 FROM orders) AND EXISTS (SELECT 1 FROM orders o WHERE o.id = 1)", []string{"ORDERS.ID", "USERS.NAME"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := predicateColumns(t, tc.sql)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got, tc.sql)
		})
	}
}

// TestQuerySpanPredicateColumnsStayLinear: every nested query is
// extracted once, however deep.
func TestQuerySpanPredicateColumnsStayLinear(t *testing.T) {
	const depth = 1000
	nest := func(innermost, wrap string) string {
		open, closing, _ := strings.Cut(wrap, "?")
		return strings.Repeat(open, depth) + innermost + strings.Repeat(closing, depth)
	}
	for _, tc := range []struct{ name, sql string }{
		{"EXISTS", nest("SELECT 1 FROM users", "SELECT 1 FROM users WHERE EXISTS (?)")},
		{"IN", nest("SELECT id FROM users", "SELECT id FROM users WHERE ssn IN (?)")},
		{"derived table", nest("SELECT id FROM users WHERE ssn = '1'", "SELECT id FROM (?) x WHERE id > 0")},
		{"scalar", nest("SELECT max(id) FROM users", "SELECT (?) FROM orders WHERE amount > 0")},
		{"unresolved table", nest("SELECT nosuch FROM missing", "SELECT id FROM users WHERE ssn IN (?)")},
		{"unresolved select list", nest("SELECT 1", "SELECT id FROM users WHERE ssn IN (SELECT nosuch FROM users WHERE id IN (?))")},
		{"unresolved condition", nest("SELECT 1", "SELECT id FROM users WHERE nosuch = 1 AND ssn IN (?)")},
	} {
		var err error
		cputime.Within(t, 2*time.Second, fmt.Sprintf("%s: predicate columns through %d nested queries", tc.name, depth), func() {
			_, err = predicateColumns(t, tc.sql)
		})
		require.NoErrorf(t, err, "%s", tc.name)
	}
}
