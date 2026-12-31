-- The span.tsv corpus: one query per line, run in the session the last
-- "-- session:" line names on the fixture the last "-- fixture:" line names.
-- See ../README.md.

-- fixture: base
-- session: SALES

-- Columns, aliases and expressions.
SELECT id, amount FROM orders
SELECT o.id AS order_id, o.amount FROM orders o
SELECT o.id order_id, o.amount "Amt" FROM orders AS o
SELECT id + customer_id, upper(status) FROM orders
SELECT CAST(amount AS varchar) AS a, status::VARCHAR, TRY_CAST(status AS INT) FROM orders
SELECT amount::INT FROM orders
SELECT (amount) FROM orders
SELECT -amount, NOT (amount > 1), amount IS NULL FROM orders
SELECT 1, 'a' AS b
SELECT 1 + 1, 'a' || 'b', NULL, TRUE, CURRENT_DATE
SELECT COUNT(*) FROM orders WHERE id > 0
SELECT count( * ), COUNT(DISTINCT id) FROM orders
SELECT DISTINCT region FROM customers
SELECT name FROM customers ORDER BY region LIMIT 5
SELECT id FROM orders ORDER BY amount LIMIT 2 OFFSET 1
SELECT TOP 3 id, status FROM orders

-- An alias names a column of FROM first, then an item before it, then an
-- outer query's column.
SELECT id a, a + 1 b, b * 2 FROM orders
SELECT id AS a, a FROM orders
SELECT *, amount * 2 AS d, d + id FROM orders
SELECT status AS amount, amount AS x FROM orders
SELECT id AS a, SUM(a) OVER (ORDER BY a) FROM orders
SELECT id AS a FROM orders WHERE a > 1
SELECT a, id AS a FROM orders
SELECT id AS a, (SELECT SUM(a) FROM customers) FROM orders
SELECT id AS a, orders.a FROM orders

-- An unaliased expression is named by its text.
SELECT ID   +  1, (id), ((id)), (id + 1), ((id + 1)) FROM orders
SELECT "ID" || 'It''s', (id)::INT, o.id::VARCHAR FROM orders o
SELECT upper(status /* why */), status::VARCHAR(5) FROM orders
SELECT amount AS status, status AS amount FROM orders
SELECT CONCAT(name, ' ', region), name || email FROM customers
SELECT status LIKE 'a%', status IN ('a', 'b'), amount BETWEEN 1 AND id FROM orders
SELECT DATEDIFF(day, placed_at, CURRENT_DATE), DATE_TRUNC('month', placed_at) FROM orders
SELECT DATEADD(month, 1, placed_at), DATE_PART(year, placed_at), LAST_DAY(placed_at, year), DATE_TRUNC(week, placed_at) FROM orders
SELECT DATEDIFF(day, d.day, d.day) FROM (SELECT placed_at AS day FROM orders) d
SELECT EXTRACT(year FROM placed_at), TRIM(status), SUBSTRING(status, 1, id) FROM orders
SELECT status COLLATE 'en' FROM orders
SELECT id, id FROM orders
SELECT $1, $2 + $3 FROM orders
SELECT o.$1 FROM orders o
TABLE customers
FROM customers SELECT name
SELECT IDENTIFIER('name') FROM customers

-- Stars.
SELECT * FROM orders
SELECT o.* FROM orders o
SELECT *, amount FROM orders
SELECT id, * FROM orders
SELECT c.*, o.amount FROM customers c JOIN orders o ON o.customer_id = c.id
SELECT * FROM (SELECT * FROM customers) c
SELECT * EXCLUDE amount FROM orders
SELECT * EXCLUDE (amount, status) FROM orders
SELECT * RENAME status AS s FROM orders
SELECT * RENAME (status AS s, id AS i) FROM orders
SELECT * EXCLUDE id RENAME status AS s FROM orders
SELECT * REPLACE (amount * id AS amount) FROM orders
SELECT * ILIKE '%id%' FROM orders
SELECT c.* EXCLUDE name, o.* ILIKE 'a%' FROM customers c JOIN orders o ON o.customer_id = c.id
SELECT customers.* FROM customers
SELECT sales.customers.* FROM sales.customers
SELECT * FROM customers, orders
SELECT HASH(*) FROM customers
SELECT COUNT(c.*) FROM customers c
SELECT {*} FROM customers
SELECT {* EXCLUDE email} AS o FROM customers

-- Qualified names and case.
SELECT id FROM sales.orders
SELECT id FROM omni_record.sales.orders
SELECT sales.orders.amount, orders.status FROM sales.orders
SELECT omni_record.sales.orders.amount FROM omni_record.sales.orders
SELECT orders.id, customers.name FROM sales.orders JOIN omni_record.sales.customers ON orders.customer_id = customers.id
SELECT Id, AMOUNT FROM Orders
SELECT "ID", "AMOUNT" FROM "ORDERS"
SELECT "CamelCol", "lower", upper_col FROM "MixedCase"
SELECT * FROM "MixedCase"
SELECT m."lower" FROM "MixedCase" m
SELECT "Foo".id AS "Foo", "Foo"."AMOUNT" AS bar FROM orders AS "Foo"

-- Joins.
SELECT o.id, c.name FROM orders o JOIN customers c ON o.customer_id = c.id
SELECT o.id, c.name FROM orders o LEFT JOIN customers c ON o.customer_id = c.id WHERE c.region = 'z'
SELECT o.id, c.name FROM orders o RIGHT OUTER JOIN customers c ON o.customer_id = c.id
SELECT o.id, c.name FROM orders o FULL JOIN customers c ON o.customer_id = c.id
SELECT * FROM orders JOIN items ON orders.id = items.order_id
SELECT * FROM customers JOIN hr.customers h USING (id)
SELECT * FROM customers LEFT JOIN hr.customers h USING (id)
SELECT * FROM customers FULL JOIN hr.customers h USING (id)
SELECT id, h.vip FROM customers c JOIN hr.customers h USING (id)
SELECT * FROM customers c NATURAL JOIN hr.customers h
SELECT * FROM customers c NATURAL LEFT JOIN hr.customers h
SELECT c.*, h.* FROM customers c JOIN hr.customers h USING (id, name)
SELECT c.name, COUNT(*) FROM customers c CROSS JOIN orders o GROUP BY c.name
SELECT e.name, m.name AS manager FROM hr.employees e LEFT JOIN hr.employees m ON e.manager_id = m.id
SELECT c.name, h.name FROM customers c, hr.customers h WHERE c.id = h.id
SELECT region, vip FROM customers JOIN hr.customers h ON customers.id = h.id
SELECT o.id, i.sku, c.name FROM orders o JOIN items i ON o.id = i.order_id JOIN customers c ON c.id = o.customer_id
SELECT o.id, i.sku, c.name FROM orders o JOIN (items i JOIN customers c ON i.qty = c.id) ON o.id = i.order_id
SELECT o.id, p.amount FROM orders o ASOF JOIN orders p MATCH_CONDITION (o.placed_at >= p.placed_at) ON o.customer_id = p.customer_id

-- Subqueries.
SELECT x.id, x.total FROM (SELECT id, amount * 2 AS total FROM orders) x
SELECT * FROM (SELECT id, amount FROM orders) AS x (a, b)
SELECT x.$2 FROM (SELECT id, amount FROM orders) AS x
SELECT name FROM customers WHERE id IN (SELECT customer_id FROM orders WHERE amount > 10)
SELECT name, (SELECT SUM(amount) FROM orders o WHERE o.customer_id = c.id) AS top FROM customers c
SELECT name FROM customers c WHERE EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id)
SELECT (SELECT SUM(amount) FROM orders) AS top, (SELECT SUM(salary) FROM hr.employees) AS n
SELECT name IN (SELECT name FROM hr.customers) FROM customers
SELECT EXISTS (SELECT salary FROM hr.employees WHERE salary > 100) AS e
SELECT (SELECT LISTAGG(name) FROM hr.depts) AS n FROM customers AS depts
SELECT name FROM customers WHERE region > ALL (SELECT region FROM hr.depts)
SELECT y.n FROM (SELECT x.name AS n FROM (SELECT * FROM customers) x) y
SELECT (SELECT MAX(d.name) FROM hr.depts d WHERE d.region = c.region) || c.name FROM customers c

-- Common table expressions.
WITH big AS (SELECT id, amount FROM orders WHERE amount > 10) SELECT id, amount FROM big
WITH a AS (SELECT id, name FROM customers), b AS (SELECT a.name, o.amount FROM a JOIN orders o ON o.customer_id = a.id) SELECT * FROM b
WITH orders AS (SELECT id, name AS status FROM customers) SELECT status FROM orders
WITH t (x, y) AS (SELECT id, name FROM customers) SELECT y FROM t
WITH unused AS (SELECT salary FROM hr.employees) SELECT name FROM customers

-- A nested WITH does not take the name of an outer CTE.
WITH t AS (SELECT name FROM customers) SELECT * FROM (WITH t AS (SELECT status FROM orders) SELECT * FROM t)
WITH t AS (SELECT name FROM customers), u AS (WITH t AS (SELECT status AS name FROM orders) SELECT name FROM t) SELECT name FROM u
WITH t AS (SELECT name FROM customers) SELECT (WITH t AS (SELECT status AS name FROM orders) SELECT SUM(name) FROM t) AS s FROM customers
WITH t AS (SELECT name FROM customers) SELECT name FROM t UNION ALL (WITH t AS (SELECT status AS name FROM orders) SELECT name FROM t)
WITH u AS (WITH t AS (SELECT status AS name FROM orders) SELECT name FROM t), t AS (SELECT name FROM customers) SELECT u.name, t.name FROM u, t
WITH t AS (SELECT name FROM customers) SELECT t.* FROM orders AS t
WITH t AS (SELECT name FROM customers) SELECT t.status FROM sales.orders AS t

-- Recursion.
WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n FROM r
WITH RECURSIVE m (id, name, lvl) AS (SELECT id, name, 1 FROM hr.employees WHERE manager_id IS NULL UNION ALL SELECT e.id, m.name || e.name, m.lvl + 1 FROM hr.employees e JOIN m ON e.manager_id = m.id) SELECT * FROM m
WITH a AS (SELECT * FROM customers) SELECT x.name, y.email FROM a x JOIN a y ON x.id = y.id

-- Set operations.
SELECT id, name FROM customers UNION SELECT id, name FROM hr.customers
SELECT id FROM orders INTERSECT SELECT customer_id FROM orders
SELECT name FROM customers EXCEPT SELECT name FROM hr.employees
SELECT name FROM customers MINUS SELECT name FROM hr.employees
SELECT id FROM orders UNION ALL SELECT id FROM customers UNION ALL SELECT order_id FROM items
SELECT * FROM (SELECT id AS k FROM orders UNION SELECT id FROM customers) u
SELECT id, name FROM customers UNION ALL BY NAME SELECT name, id FROM hr.customers
SELECT id, name, email FROM customers UNION ALL BY NAME SELECT vip, id FROM hr.customers
(SELECT id FROM orders) UNION ALL (SELECT id FROM customers) ORDER BY 1

-- VALUES and table functions.
SELECT * FROM (VALUES (1, 'a'), (2, 'b')) AS v (x, y)
SELECT * FROM (VALUES (1, 'a'), (2, 'b'))
SELECT column1, $2 FROM VALUES (1, 'a')
SELECT * FROM (VALUES (1, 'a')) AS v (x)
SELECT v.x, c.name FROM (VALUES (1), (2)) v (x) JOIN customers c ON c.id = v.x
SELECT seq4() AS s FROM TABLE(GENERATOR(ROWCOUNT => 3))
SELECT value FROM TABLE(SPLIT_TO_TABLE('a.b', '.'))
SELECT c.name, s.value FROM customers c, TABLE(SPLIT_TO_TABLE(c.email, '@')) s
SELECT * FROM TABLE(STRTOK_SPLIT_TO_TABLE('a.b', '.'))
SELECT ** [id, email], name FROM customers
SELECT c.name, s.* FROM customers c, LATERAL SPLIT_TO_TABLE(c.email, '@') s

-- Semi-structured data.
SELECT detail:a FROM items
SELECT detail:a.b::INT, detail:c[0], detail['a'] FROM items
SELECT i.detail:a:b AS b FROM items i
SELECT tags[0], ARRAY_SIZE(tags) FROM items
SELECT f.value FROM items i, LATERAL FLATTEN(INPUT => i.tags) f
SELECT i.sku, f.index, f.value::VARCHAR FROM items i, LATERAL FLATTEN(i.tags) f
SELECT f.key, f.value FROM items, LATERAL FLATTEN(INPUT => detail, OUTER => TRUE) f
SELECT * FROM items i, LATERAL FLATTEN(INPUT => i.tags) f
SELECT f.* FROM items i, LATERAL FLATTEN(INPUT => i.tags) f
SELECT g.value FROM items i, LATERAL FLATTEN(INPUT => i.detail) f, LATERAL FLATTEN(INPUT => f.value) g
SELECT flatten.value FROM items, LATERAL FLATTEN(tags)
SELECT a, e FROM items i, LATERAL FLATTEN(i.tags) f (a, b, c, d, e)
SELECT value FROM TABLE(FLATTEN(INPUT => PARSE_JSON('[1]')))
SELECT OBJECT_CONSTRUCT('n', name, 'r', region) AS o FROM customers
SELECT OBJECT_CONSTRUCT(*) FROM customers
SELECT {'n': name, 'r': region}, [id, email] FROM customers
SELECT FILTER(tags, t -> t <> 'a'), TRANSFORM(tags, t -> t || sku) FROM items
SELECT TRANSFORM(tags, sku -> sku || 'x') FROM items
SELECT REDUCE(tags, '', (acc, t) -> acc || t) FROM items

-- Lateral.
SELECT c.name, l.amount FROM customers c, LATERAL (SELECT amount FROM orders o WHERE o.customer_id = c.id) l
SELECT c.name, l.total FROM customers c CROSS JOIN LATERAL (SELECT SUM(amount) AS total FROM orders o WHERE o.customer_id = c.id) l
SELECT c.name, l.n FROM customers c, LATERAL (SELECT c.region AS n) l

-- Windows.
SELECT id, ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY placed_at) AS rn FROM orders
SELECT id, SUM(amount) OVER (PARTITION BY status) FROM orders
SELECT id, RANK() OVER (ORDER BY amount DESC) FROM orders
SELECT LAG(amount, 1) OVER (ORDER BY id) FROM orders
SELECT SUM(amount) OVER (ORDER BY id ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) FROM orders
SELECT name FROM customers QUALIFY ROW_NUMBER() OVER (PARTITION BY region ORDER BY id) = 1

-- Grouping.
SELECT status, COUNT(*) AS n, SUM(amount) FROM orders GROUP BY status
SELECT status, SUM(amount) FROM orders GROUP BY ALL
SELECT status, customer_id, SUM(amount) FROM orders GROUP BY ROLLUP (status, customer_id)
SELECT region, COUNT(*) FROM customers GROUP BY CUBE (region)
SELECT status, GROUPING(status) FROM orders GROUP BY GROUPING SETS ((status), ())
SELECT status FROM orders GROUP BY status HAVING SUM(amount) > 100
SELECT COUNT_IF(amount > 10), MAX_BY(id, amount), COUNT(DISTINCT status) FROM orders
SELECT LISTAGG(name, ',') WITHIN GROUP (ORDER BY region) FROM customers
SELECT ARRAY_AGG(name) WITHIN GROUP (ORDER BY id) FROM customers
SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount) FROM orders
SELECT 1 FROM orders GROUP BY status

-- CASE and conditionals.
SELECT CASE WHEN amount > 100 THEN 'big' ELSE status END AS kind FROM orders
SELECT CASE status WHEN 'x' THEN id END FROM orders
SELECT COALESCE(c.email, c.name) AS contact, IFF(o.amount > 0, o.id, NULL) FROM orders o JOIN customers c ON o.customer_id = c.id
SELECT NVL(name, email), NVL2(name, region, email), DECODE(region, 'a', name), ZEROIFNULL(id) FROM customers

-- PIVOT, UNPIVOT, SAMPLE and MATCH_RECOGNIZE.
SELECT * FROM (SELECT customer_id, amount, status FROM orders) PIVOT (SUM(amount) FOR status IN ('a', 'z'))
SELECT * FROM (SELECT customer_id, amount, status FROM orders) PIVOT (SUM(amount) FOR status IN ('a', 'z')) AS p (c, a, z)
SELECT customer_id, "'a'" FROM (SELECT customer_id, amount, status FROM orders) PIVOT (SUM(amount) FOR status IN ('a', 'z')) p
SELECT * FROM (SELECT customer_id, amount, status FROM orders) PIVOT (SUM(amount) AS s FOR status IN ('a' AS aa, 'it''s', 1.50, -1))
SELECT p.aa FROM (SELECT customer_id, amount, status FROM orders) x PIVOT (SUM(x.amount) FOR x.status IN ('a' AS aa)) p
SELECT x.customer_id FROM (SELECT customer_id, amount, status FROM orders) x PIVOT (SUM(amount) FOR status IN ('a')) p
SELECT * FROM orders PIVOT (SUM(amount) FOR status IN ('a', 'z'))
SELECT * FROM quarters UNPIVOT (sales FOR q IN (q1, q2, q3))
SELECT * FROM quarters UNPIVOT (sales FOR q IN (q1, q2)) AS u (a, b, c)
SELECT * FROM quarters u UNPIVOT (sales FOR k IN (q1, q2)) PIVOT (SUM(sales) FOR k IN ('Q1', 'Q2'))
SELECT emp, q, sales FROM quarters UNPIVOT (sales FOR q IN (q1, q2))
SELECT sales, emp FROM quarters UNPIVOT INCLUDE NULLS (sales FOR q IN (q1 AS a, q2 AS b))
SELECT name FROM customers SAMPLE (10)
SELECT c.name FROM customers c TABLESAMPLE BERNOULLI (10)
SELECT * FROM orders MATCH_RECOGNIZE (PARTITION BY customer_id ORDER BY placed_at MEASURES MATCH_NUMBER() AS mn, FIRST(amount) AS first_amount ONE ROW PER MATCH PATTERN (up+) DEFINE up AS amount > LAG(amount))

SELECT m.customer_id, m.fa FROM orders o MATCH_RECOGNIZE (PARTITION BY customer_id ORDER BY placed_at MEASURES FIRST(up.amount) AS fa PATTERN (st up+) DEFINE up AS amount > LAG(amount)) m
SELECT * FROM orders MATCH_RECOGNIZE (PARTITION BY customer_id + 1 ORDER BY placed_at MEASURES LAST(status) AS ls, CLASSIFIER() AS c PATTERN (up+) DEFINE up AS amount > LAG(amount))

-- Hierarchies.
SELECT CONNECT_BY_ROOT name FROM hr.employees START WITH manager_id IS NULL CONNECT BY manager_id = PRIOR id
SELECT level FROM hr.employees
SELECT name, manager_id FROM hr.employees START WITH manager_id IS NULL CONNECT BY manager_id = PRIOR id
SELECT SYS_CONNECT_BY_PATH(name, '/'), LEVEL FROM hr.employees START WITH manager_id IS NULL CONNECT BY manager_id = PRIOR id

-- Views, over views, across schemas.
SELECT * FROM big_orders
SELECT id, doubled FROM big_orders WHERE customer_id > 0
SELECT omni_record.sales.big_orders.doubled FROM omni_record.sales.big_orders
SELECT * FROM big_order_names
SELECT b.name FROM big_order_names b JOIN orders o ON b.id = o.id
SELECT * FROM named
SELECT * FROM starred
SELECT mail FROM secured
SELECT * FROM with_cte
SELECT * FROM hr.dept_pay
SELECT * FROM hr.sales_customers
SELECT * FROM hr."Vip_Names"
SELECT "VipName" FROM hr."Vip_Names"
SELECT DOUBLED * 2 FROM (SELECT * FROM big_orders)

-- User-defined functions.
SELECT email_of(customer_id) FROM orders
SELECT o.id, sales.email_of(p => o.customer_id) AS mail FROM orders o
SELECT IDENTIFIER('email_of')(customer_id) AS mail FROM orders
SELECT domain_of(customer_id) FROM orders
SELECT twice(amount) + 1, twice(twice(id)) FROM orders
SELECT id, last_region() AS r FROM orders
SELECT shadow('x') AS s
SELECT label_of(id) FROM orders
SELECT shout(status), grade(amount) FROM orders
SELECT pick(id) FROM orders
SELECT upper(status), "UPPER"(status) FROM orders
SELECT sales.upper(status) FROM orders
SELECT id FROM orders WHERE email_of(customer_id) = 'a'
SELECT * FROM TABLE(orders_of(700))
SELECT c.name, f.o, f.paid, f.asked FROM customers c, TABLE(orders_of(c.id)) f
SELECT regions.r FROM TABLE(regions())
SELECT o.id, w.w FROM orders o, TABLE(words(o.status)) w
SELECT * FROM with_function
SELECT TRANSFORM(tags, x -> shout(x::VARCHAR)) FROM items
SELECT nowhere(id) FROM orders
SELECT email_of(id, id) FROM orders
SELECT orders_of(id) FROM orders

-- A name in the current schema, or else in PUBLIC.
SELECT * FROM shared
SELECT label FROM shared s JOIN orders o ON s.id = o.id
SELECT * FROM employees

-- Refused.
SELECT nothing FROM orders
SELECT id FROM nowhere
SELECT id FROM hr.orders
SELECT "id" FROM orders
SELECT * FROM "mixedcase"
SELECT vip FROM customers
SELECT orders.id FROM orders o

-- session: HR

-- The same names resolve in the session's schema.
SELECT id, name FROM customers
SELECT * FROM customers
SELECT e.name, d.name FROM employees e JOIN depts d ON e.dept_id = d.id
SELECT * FROM dept_pay
SELECT name FROM sales.customers
SELECT c.name, h.vip FROM sales.customers c JOIN customers h ON c.id = h.id
SELECT * FROM sales_customers
SELECT * FROM sales.big_orders
SELECT sales.domain_of(id), label_of(id) FROM employees
SELECT email_of(id) FROM employees
SELECT * FROM employees
SELECT * FROM shared

-- session: PUBLIC

SELECT id FROM sales.orders
SELECT * FROM hr.employees e JOIN hr.depts d ON e.dept_id = d.id
SELECT name FROM omni_record.hr.customers
SELECT * FROM sales.big_order_names
WITH x AS (SELECT * FROM sales.customers) SELECT x.name, d.name FROM x JOIN hr.depts d ON x.region = d.region
