-- The span.tsv corpus: one query per line, run in the schema the last
-- "-- session:" line names on the fixture the last "-- fixture:" line names.
-- See ../README.md.

-- fixture: base
-- session: omni_span

-- Columns, aliases and expressions.
SELECT id, amount FROM orders
SELECT o.id AS order_id, o.amount FROM orders o
SELECT o.id order_id, o.amount `Amt` FROM orders AS o
SELECT ID, Orders.Amount, omni_span.orders.status, workspace.omni_span.orders.id FROM orders
SELECT id + customer_id, upper(status) FROM orders
SELECT CAST(amount AS STRING) AS a, status::STRING, TRY_CAST(status AS INT), amount::INT, CAST(id AS BIGINT) FROM orders
SELECT (amount), ((id)), (id + 1), id FROM orders
SELECT -amount, +id, ~id, NOT (amount > 1), amount IS NULL, amount IS NOT NULL FROM orders
SELECT 1, 'a' AS b, 'it''s', "dq", 1.5, 2e3, 1L, 1.0BD, true, NULL, X'1F'
SELECT 1 + 1, 'a' || 'b', DATE '2020-01-01', TIMESTAMP '2020-01-01 00:00:00', INTERVAL '1' DAY, INTERVAL 2 HOURS
SELECT count(*), count(DISTINCT id), COUNT(1), sum(amount) FROM orders
SELECT DISTINCT region FROM customers
SELECT name FROM customers ORDER BY region LIMIT 5
SELECT id FROM orders ORDER BY amount LIMIT 2 OFFSET 1
SELECT id, id FROM orders
SELECT amount AS status, status AS amount FROM orders
SELECT status AS `a b`, id AS `C` FROM orders
SELECT `a-b`, `C.d`, `select` FROM `odd-name`
SELECT id = 1, id <> 1, id != 1, id <=> 1, id < 1, id >= 1, id == 1 FROM orders
SELECT id * 2 - 1, id / 2, id % 2, id DIV 2, id & 1, id | 1, id ^ 1, id << 1, id >> 1 FROM orders
SELECT id > 1 AND amount > 2 OR status = 'x', NOT id > 1 FROM orders
SELECT status LIKE 'a%', status NOT LIKE 'a%', status ILIKE 'a%', status RLIKE 'a', status LIKE ANY ('a', 'b') FROM orders
SELECT status IN ('a', 'b'), status NOT IN ('a'), amount BETWEEN 1 AND id, amount NOT BETWEEN 1 AND 2 FROM orders
SELECT id IS DISTINCT FROM customer_id, id IS NOT DISTINCT FROM customer_id, (id > 1) IS TRUE, (id > 1) IS NOT FALSE, (id > 1) IS UNKNOWN FROM orders
SELECT CASE WHEN amount > 1 THEN status ELSE 'x' END, CASE status WHEN 'a' THEN id END FROM orders
SELECT if(id > 1, status, 'x'), coalesce(status, 'y'), nvl(status, 'z'), nullif(status, ''), ifnull(status, 'w') FROM orders
SELECT concat(name, ' ', region), name || email FROM customers
SELECT status COLLATE UTF8_LCASE, collate(status, 'UNICODE') FROM orders
SELECT extract(YEAR FROM placed_at), date_trunc('month', placed_at), dateadd(DAY, 1, placed_at), datediff(DAY, placed_at, current_date()), date_part('year', placed_at) FROM orders
SELECT trim(BOTH 'x' FROM status), trim(status), position('a' IN status), substring(status FROM 1 FOR 2), substr(status, 1, id), overlay(status PLACING 'x' FROM 1) FROM orders
SELECT current_date, current_user, current_timestamp IS NULL
SELECT current_date AS d, id FROM orders
SELECT placed_at + INTERVAL 1 DAY, placed_at - INTERVAL '1' MONTH, placed_at + 1 FROM orders
SELECT array(id, customer_id), map(status, amount), named_struct('a', id), struct(id, status), (id, status), (id AS k, status) FROM orders
SELECT array(id)[0], map(status, amount)['x'], struct(id AS k).k, named_struct('col1', id).col1 FROM orders
SELECT first(status), last(status, true), any_value(status), max_by(status, amount), min(DISTINCT amount) FROM orders
SELECT sum(amount) FILTER (WHERE status = 'x'), count(*) FILTER (WHERE id > 1) FROM orders
SELECT listagg(status, ',') WITHIN GROUP (ORDER BY amount), percentile_cont(0.5) WITHIN GROUP (ORDER BY amount) FROM orders
SELECT mask_name(status), top_salary(), workspace.omni_span.mask_name(status) FROM orders
SELECT to_json(struct(*)) FROM customers
SELECT count(*), count(id, status) FROM orders o
SELECT IDENTIFIER('status'), IDENTIFIER('upper')(status), IDENTIFIER('orders.id') FROM orders
SELECT ALL id FROM orders
SELECT concat_ws(',', *) FROM customers
SELECT try_divide(amount, id), round(amount, 1), abs(id), greatest(id, customer_id) FROM orders
SELECT rand() IS NULL, uuid() IS NULL FROM orders
SELECT id::STRING || status, (id)::STRING, o.id::STRING, id :: decimal(10, 2) FROM orders o
SELECT upper(  status /* why */ ), UPPER(status), Upper(Status) FROM orders
SELECT CAST(1 AS STRING), 1::STRING, CAST(id + 1 AS STRING), upper(id::STRING), (id + 1)::STRING, CAST(CAST(id AS STRING) AS INT) FROM orders
SELECT -1, - id, 1 - -1, 'a' = "b", 1.50, .5, 1e-2, 12S, 3Y, 1.5D, 1F, r'a\n', 'a' 'b' FROM orders
SELECT id AS `x.y`, `x.y` FROM (SELECT 1 AS id, 2 AS `x.y`)
SELECT id + NULL, status = 'A' OR false, id IN (1, 2, 3) FROM orders
SELECT id IN (SELECT id FROM customers), id NOT IN (SELECT id FROM customers), EXISTS (SELECT 1 FROM customers) FROM orders
SELECT upper(substr(status, 1, 2)) || lower(status) || 'x', length(trim(status)), md5(status), date_format(placed_at, 'yyyy') FROM orders
SELECT amount_of(id), amount_of(id, 3), amount_of(floor => 1, id => id), shout(status) FROM orders
SELECT try_cast(status AS DATE), timestampadd(HOUR, 1, placed_at), date_diff(DAY, placed_at, placed_at), months_between(placed_at, placed_at) FROM orders
SELECT status LIKE 'a' ESCAPE '/', status NOT RLIKE 'x', status NOT ILIKE 'b', status REGEXP 'c', status LIKE ALL ('a'), status NOT LIKE ANY ('a') FROM orders
SELECT hash(*), struct(o.*) FROM orders o

-- An alias names a column of FROM first, then an item before it, then an outer
-- query's column.
SELECT id a, a + 1 b, b * 2 FROM orders
SELECT id AS a, a FROM orders
SELECT *, amount * 2 AS d, d + id FROM orders
SELECT status AS amount, amount AS x FROM orders
SELECT id AS a, sum(a) OVER (ORDER BY a) FROM orders
SELECT status AS a, customer_id AS a2, a || a2 AS c, upper(c) FROM orders
SELECT id AS a, (SELECT max(a) FROM customers) FROM orders
SELECT customer_id AS cid, sum(amount) AS s, s / 2 AS half FROM orders GROUP BY cid
SELECT id AS a FROM orders WHERE a > 1
SELECT a, id AS a FROM orders
SELECT id AS a, orders.a FROM orders
SELECT status AS s, customer_id AS s, s FROM orders
SELECT struct(id AS k, status AS v) AS s, s.k, s.v || 'x' AS t FROM orders
SELECT upper(status) AS amount, amount FROM orders
SELECT id AS a, a + 1 AS a, status FROM orders
SELECT placed_at AS current_date, current_date FROM orders

-- Stars.
SELECT * FROM orders
SELECT o.* FROM orders o
SELECT orders.*, 1 FROM orders
SELECT omni_span.orders.* FROM orders
SELECT *, amount FROM orders
SELECT * EXCEPT (status, amount) FROM orders
SELECT o.* EXCEPT (o.status) FROM orders o
SELECT * FROM orders o, customers c
SELECT c.*, o.id FROM orders o JOIN customers c ON o.customer_id = c.id
SELECT address.* FROM nested
SELECT n.address.zip.* FROM nested n
SELECT * EXCEPT (address.city) FROM nested
SELECT * EXCEPT (address.zip.code, tags) FROM nested
SELECT x.* FROM (SELECT id, status FROM orders) x
SELECT y.* FROM (SELECT struct(id, status) AS y FROM orders)
SELECT x.y.* FROM (SELECT named_struct('a', id, 'b', upper(status)) AS y FROM orders) x
SELECT x.* FROM nested LATERAL VIEW explode(items) e AS x
SELECT o.*, c.* EXCEPT (id) FROM orders o JOIN customers c ON o.id = c.id
SELECT * EXCEPT (c.id) FROM orders o JOIN customers c ON o.id = c.id
SELECT count(DISTINCT *) FROM orders
SELECT count(*) AS n, * FROM customers GROUP BY ALL
SELECT nosuch.* FROM orders
SELECT * EXCEPT (nosuch) FROM orders

-- Joins.
SELECT o.id, c.name FROM orders o JOIN customers c ON o.customer_id = c.id
SELECT o.id, c.name FROM orders o, customers c WHERE o.customer_id = c.id
SELECT * FROM orders JOIN customers USING (id)
SELECT * FROM customers JOIN omni_span_hr.employees USING (name)
SELECT * FROM customers JOIN omni_span_hr.employees USING (name, id)
SELECT * FROM customers RIGHT JOIN omni_span_hr.employees USING (name)
SELECT * FROM customers FULL JOIN omni_span_hr.employees USING (name)
SELECT * FROM customers NATURAL JOIN omni_span_hr.employees
SELECT * FROM customers LEFT SEMI JOIN omni_span_hr.employees USING (name)
SELECT * FROM customers NATURAL ANTI JOIN omni_span_hr.employees
SELECT upper(id), customers.id FROM orders FULL JOIN customers USING (id)
SELECT id FROM orders JOIN customers USING (id)
SELECT orders.id, customers.id, id FROM orders LEFT JOIN customers USING (id)
SELECT * FROM orders o RIGHT JOIN customers c USING (id)
SELECT * FROM orders o FULL JOIN customers c USING (id)
SELECT id, o.id, c.id FROM orders o FULL OUTER JOIN customers c USING (id)
SELECT * FROM orders NATURAL JOIN customers
SELECT id FROM orders NATURAL LEFT JOIN customers
SELECT * FROM orders o LEFT SEMI JOIN customers c ON o.customer_id = c.id
SELECT * FROM orders o ANTI JOIN customers c USING (id)
SELECT * FROM (orders o JOIN customers c ON o.customer_id = c.id)
SELECT j.name, j.status FROM (orders JOIN customers USING (id)) j
SELECT * FROM orders o CROSS JOIN customers c
SELECT a.id, b.id FROM orders a JOIN orders b ON a.id = b.customer_id
SELECT id FROM orders, customers
SELECT * FROM orders a JOIN customers b USING (id) JOIN omni_span_hr.employees c USING (id)
SELECT id, a.id, b.id, c.id FROM orders a FULL JOIN customers b USING (id) FULL JOIN omni_span_hr.employees c USING (id)
SELECT a.*, b.* FROM orders a JOIN customers b USING (id)
SELECT o.id, l.name FROM orders o JOIN LATERAL (SELECT name FROM customers c WHERE c.id = o.customer_id) l
SELECT o.id, l.x FROM orders o, LATERAL (SELECT o.status AS x) l
SELECT o.id, l.* FROM orders o LEFT JOIN LATERAL (SELECT o.amount * 2, o.status) l ON true
SELECT * FROM orders o, omni_span_hr.employees e JOIN customers c ON o.customer_id = c.id
SELECT omni_span.customers.id, omni_span_hr.employees.id FROM customers, omni_span_hr.employees

-- Subqueries and CTEs.
SELECT x FROM (SELECT id AS x, status FROM orders)
SELECT s.x FROM (SELECT id AS x, status FROM orders) AS s
SELECT a, b FROM (SELECT id, status FROM orders) AS s(a, b)
SELECT s.b FROM (SELECT upper(status) b FROM orders) s
SELECT o.a, o.b FROM customers AS o(a, b, c, d)
SELECT a, b FROM customers AS (a, b, c, d)
SELECT orders.id FROM (SELECT id FROM orders)
SELECT `count(1)`, `(id > 1)` FROM (SELECT count(*), id > 1 FROM orders GROUP BY id)
SELECT `upper(status)`, `(id + 1)` FROM (SELECT upper(status), id + 1 FROM orders)
SELECT `max(amount)` FROM (SELECT max(amount) FROM orders)
WITH c AS (SELECT id, status FROM orders) SELECT * FROM c
WITH c(a, b) AS (SELECT id, status FROM orders) SELECT b, a FROM c
WITH c AS (SELECT id FROM orders), d AS (SELECT id AS x FROM c) SELECT x FROM d
WITH orders AS (SELECT name AS id FROM customers) SELECT id FROM orders
WITH orders AS (SELECT * FROM orders) SELECT id FROM orders
WITH c AS (WITH c AS (SELECT name FROM customers) SELECT * FROM c) SELECT * FROM c
WITH c AS (SELECT id, name FROM customers) SELECT a.name, b.id FROM c a JOIN c b USING (id)
WITH RECURSIVE r(n) AS (SELECT id FROM orders UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n FROM r
WITH RECURSIVE r(a, b, c) AS (SELECT id, name, region FROM customers UNION ALL SELECT a, c, b FROM r WHERE a < 3) SELECT b, a FROM r
WITH a AS (SELECT id FROM orders), b AS (SELECT * FROM a UNION ALL SELECT * FROM a) SELECT * FROM b, a
WITH c AS (SELECT id AS x FROM orders) SELECT (SELECT max(x) FROM c) AS m, (SELECT count(*) FROM c WHERE c.x = o.id) AS n FROM orders o
WITH RECURSIVE r AS (SELECT id, name, manager_id FROM omni_span_hr.employees UNION ALL SELECT e.id, e.name, r.id FROM omni_span_hr.employees e JOIN r ON e.manager_id = r.id) SELECT * FROM r
SELECT * FROM (WITH c AS (SELECT id FROM orders) SELECT * FROM c) s
SELECT id, (SELECT max(name) FROM customers c WHERE c.id = o.customer_id) FROM orders o
SELECT id IN (SELECT id FROM customers) AS i, EXISTS (SELECT name FROM customers) AS e, NOT EXISTS (SELECT 1 FROM customers) AS n FROM orders
SELECT (SELECT 1), (SELECT status) FROM orders
SELECT (SELECT o.status || c.name FROM customers c LIMIT 1) AS x FROM orders o
SELECT id FROM orders WHERE customer_id IN (SELECT id FROM customers WHERE region = 'x')
SELECT id FROM orders o WHERE EXISTS (SELECT 1 FROM customers c WHERE c.id = o.customer_id)
SELECT (id, status) IN (SELECT id, name FROM customers) AS p FROM orders
SELECT x.y.id FROM (SELECT struct(id, status) AS y FROM orders) x
SELECT (SELECT max(salary) FROM omni_span_hr.employees) + id AS s FROM orders
SELECT id, (SELECT count(*) FROM customers c WHERE c.name = o.status) AS n FROM orders o
SELECT * FROM (SELECT * FROM (SELECT * FROM orders))

-- Set operations.
SELECT id FROM orders UNION SELECT id FROM customers
SELECT id, status FROM orders UNION ALL SELECT id, name FROM customers UNION ALL SELECT id, name FROM omni_span_hr.employees
SELECT id AS a FROM orders UNION ALL SELECT customer_id AS b FROM orders
SELECT id FROM orders INTERSECT SELECT id FROM customers
SELECT id FROM orders EXCEPT SELECT id FROM customers
SELECT id FROM orders MINUS SELECT id FROM customers
(SELECT id FROM orders) UNION ALL (SELECT id FROM customers ORDER BY name LIMIT 1)
SELECT id FROM orders UNION ALL SELECT id FROM customers EXCEPT SELECT customer_id FROM orders
SELECT * FROM (SELECT id, status FROM orders UNION ALL SELECT id, name FROM customers) u
SELECT id FROM orders UNION SELECT id FROM customers ORDER BY id
SELECT id, status FROM orders UNION ALL SELECT id FROM customers
SELECT 1 AS n UNION ALL SELECT id FROM orders
VALUES (1, 'a'), (2, 'b')
SELECT * FROM VALUES (1, 'a') AS v(n, s)
SELECT col1, v.col2 FROM VALUES (1, 'a') v
SELECT * FROM VALUES 1, 2
SELECT * FROM VALUES (1, (SELECT 2)), (3, 4) AS v
SELECT * FROM VALUES struct(1 AS a, 2 AS b), (3, 4)
TABLE customers
SELECT o.id, v.x FROM orders o, LATERAL (SELECT o.status UNION ALL SELECT o.id::STRING) v(x)

-- Grouping, windows and conditions.
SELECT customer_id, sum(amount) FROM orders GROUP BY customer_id
SELECT customer_id, sum(amount) AS s FROM orders GROUP BY customer_id HAVING sum(amount) > 10
SELECT customer_id AS c, max(status) AS m FROM orders GROUP BY 1 HAVING m = 'x'
SELECT customer_id, max(status) AS amount FROM orders GROUP BY customer_id, amount HAVING amount IS NOT NULL
SELECT customer_id, status, grouping(status), grouping_id() FROM orders GROUP BY CUBE (customer_id, status)
SELECT customer_id, status, count(*) FROM orders GROUP BY GROUPING SETS ((customer_id), (status), ())
SELECT status, count(*) FROM orders GROUP BY ROLLUP (status)
SELECT status, count(*) FROM orders GROUP BY status WITH ROLLUP
SELECT status, count(*) FROM orders GROUP BY ALL
SELECT row_number() OVER (PARTITION BY status ORDER BY placed_at) FROM orders
SELECT id, sum(amount) OVER (PARTITION BY status) AS s, lag(amount, 1) OVER w FROM orders WINDOW w AS (PARTITION BY customer_id ORDER BY placed_at)
SELECT sum(amount) OVER (ORDER BY placed_at ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s FROM orders
SELECT id FROM orders QUALIFY row_number() OVER (PARTITION BY customer_id ORDER BY amount DESC) = 1
SELECT max(sum(amount)) OVER () FROM orders GROUP BY customer_id
SELECT rank() OVER (ORDER BY sum(amount)) AS r, customer_id FROM orders GROUP BY customer_id
SELECT rank() OVER (w) FROM orders WINDOW w AS (ORDER BY id)
SELECT id FROM orders ORDER BY upper(status)
SELECT upper(status) AS u FROM orders GROUP BY upper(status) ORDER BY u
SELECT id FROM orders CLUSTER BY id
SELECT id FROM orders DISTRIBUTE BY status SORT BY amount

-- Nested values.
SELECT address.city, address.zip.code, n.address.zip FROM nested n
SELECT items.sku, items[0], items[0].qty + 1, attrs.a, upper(address.city), (address).city, address['city'] FROM nested
SELECT nested.address.city, omni_span.nested.address.zip.plus4 FROM nested
SELECT address.zip.code AS c, address.city c2 FROM nested
SELECT tags[0], attrs['x'], attrs.x, items[0].sku, items.sku, items[0] FROM nested
SELECT doc:a, doc:a.b, doc:a[0].b, doc:['x'], doc:a::INT, raw:x, raw:x.y::STRING FROM nested
SELECT raw:a:b, n.doc:a FROM nested n
SELECT get_json_object(doc, '$.a'), from_json(doc, 'a INT').a, variant_get(raw, '$.x', 'int') FROM nested
SELECT transform(tags, x -> upper(x)), filter(tags, (x, i) -> i > id), aggregate(items, 0, (acc, x) -> acc + x.qty) FROM nested
SELECT transform(tags, id -> id), exists(tags, x -> x = doc) FROM nested
SELECT transform(tags, x -> transform(items, y -> x || y.sku)) AS t FROM nested
SELECT size(tags), element_at(attrs, 'a'), map_keys(attrs), array_contains(tags, doc) FROM nested
SELECT explode(tags) FROM nested
SELECT id, explode(attrs) FROM nested
SELECT id, explode(attrs) AS (k, v) FROM nested
SELECT posexplode(tags) FROM nested
SELECT inline(items) FROM nested
SELECT stack(2, id, doc, id, doc) FROM nested
SELECT explode(tags) AS t, upper(doc) FROM nested
SELECT json_tuple(doc, 'a', 'b') FROM nested

-- Rows from functions.
SELECT id, t FROM nested LATERAL VIEW explode(tags) e AS t
SELECT * FROM nested LATERAL VIEW explode(attrs) e
SELECT e.key, value FROM nested LATERAL VIEW OUTER explode(attrs) e
SELECT nested.id, e.t, x.k FROM nested LATERAL VIEW explode(tags) e AS t LATERAL VIEW explode(attrs) x AS k, v
SELECT explode.col FROM nested, LATERAL explode(tags)
SELECT * FROM nested, LATERAL explode(items) AS e
SELECT id, x.sku, s FROM nested LATERAL VIEW explode(items) e AS x LATERAL VIEW explode(split(x.sku, ',')) f AS s
SELECT p, c FROM nested LATERAL VIEW posexplode(tags) e AS p, c
SELECT sku, qty FROM nested LATERAL VIEW inline(items) e
SELECT id, col FROM nested, LATERAL explode(tags)
SELECT n.id, e.* FROM nested n, LATERAL explode(n.attrs) AS e(k, v)
SELECT n.id, e.pos, e.col FROM nested n, LATERAL posexplode(n.tags) e
SELECT n.id, i.* FROM nested n, LATERAL inline(n.items) i
SELECT v.* FROM nested n, LATERAL variant_explode(n.raw) v
SELECT * FROM range(3)
SELECT r.id + o.id FROM range(3) r, orders o
SELECT * FROM explode(array(1, 2)) AS t(x)
SELECT * FROM orders_over(3)
SELECT f.total, order_id FROM orders_over(3) f
SELECT o.id, f.total FROM orders o, LATERAL orders_over(o.amount) f
SELECT * FROM omni_span.orders_over(floor => 3) AS f(a, b)
SELECT * FROM staff_of(1)
SELECT o.id, s.* FROM orders o, LATERAL staff_of(o.customer_id) s
SELECT orders_over.total FROM orders_over(3)
SELECT * FROM (SELECT stack(2, id, customer_id) AS (a) FROM orders)

-- Pivots.
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount) FOR status IN ('a', 'b'))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount) AS s, max(amount) AS m FOR status IN ('a' AS x, 'b' AS y))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount), max(amount) FOR status IN ('a', 'b' AS y))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount * 2) AS s, count(*) FOR customer_id IN (1, 2 AS two))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (max(upper(status)) FOR customer_id IN (1, -2, NULL))
SELECT * FROM (SELECT placed_at, amount FROM orders) PIVOT (sum(amount) FOR placed_at IN (DATE '2020-01-01', DATE '2021-01-01' AS y21))
SELECT * FROM (SELECT customer_id, status, amount, id FROM orders) PIVOT (sum(amount) FOR (status, customer_id) IN (('a', 1), ('b', 2) AS z))
SELECT x, customer_id FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount) FOR status IN ('a' AS x))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount) + count(customer_id) FOR status IN ('a'))
SELECT * FROM (SELECT customer_id, status, amount FROM orders) PIVOT (sum(amount * customer_id) FOR status IN ('a'))
SELECT * FROM orders UNPIVOT (v FOR n IN (id, customer_id))
SELECT * FROM orders UNPIVOT INCLUDE NULLS (v FOR n IN (id AS a, customer_id AS b)) u
SELECT u.v, u.n, u.status FROM orders UNPIVOT (v FOR n IN (id, customer_id)) u
SELECT * FROM orders UNPIVOT ((v, w) FOR n IN ((id, amount) AS a, (customer_id, amount) AS b))
SELECT * FROM orders o JOIN customers c ON o.customer_id = c.id PIVOT (count(1) FOR region IN ('x'))
SELECT * FROM spans BIN BY (RANGE started TO ended BIN WIDTH INTERVAL '5' MINUTE DISTRIBUTE UNIFORM (load))
SELECT id, load, bin_start, r FROM spans BIN BY (RANGE started TO ended BIN WIDTH INTERVAL '5' MINUTE DISTRIBUTE UNIFORM (load) BIN_DISTRIBUTE_RATIO AS r) b
SELECT * FROM orders MATCH_RECOGNIZE (PARTITION BY customer_id ORDER BY placed_at MEASURES first(a.amount) AS f, last(status) AS l PATTERN (a b+) DEFINE b AS b.amount > a.amount)
SELECT * FROM orders MATCH_RECOGNIZE (PARTITION BY customer_id ORDER BY placed_at MEASURES last(amount) AS l ALL ROWS PER MATCH PATTERN (a+) DEFINE a AS a.amount > 1) m

-- Pipes.
FROM orders
FROM orders |> SELECT id, status
FROM orders |> WHERE amount > 1 |> SELECT id
FROM orders |> EXTEND amount * 2 AS d |> SELECT d, id
FROM orders |> EXTEND amount * 2 AS d, id + 1
FROM orders |> EXTEND amount * 2 AS d, d + 1 AS e
FROM orders |> SELECT id |> WHERE orders.id > 1
FROM orders |> SELECT id AS x |> WHERE orders.id > 1
FROM customers c |> EXTEND upper(name) AS u |> SELECT c.id, c.name, u
FROM orders |> SET id = 1, id = 2
FROM orders |> SET status = concat(status, amount), amount = status
FROM orders |> SET status = upper(status), amount = id
FROM orders o |> SET status = upper(status) |> SELECT o.status, status
FROM orders |> DROP status, amount
FROM orders |> AS x |> SELECT x.id
FROM orders o |> SELECT id, status |> WHERE o.amount > 1
FROM orders |> AGGREGATE sum(amount) AS s, count(*) GROUP BY customer_id, upper(status) AS u
FROM orders |> AGGREGATE max(status)
FROM orders |> AGGREGATE GROUP BY status
FROM orders |> AGGREGATE sum(amount) GROUP BY 1
FROM customers |> JOIN omni_span_hr.employees USING (name)
FROM orders |> UNPIVOT (v FOR n IN (id, customer_id)) |> SELECT v, n
FROM orders |> DROP id |> UNION ALL (SELECT id, name, id, placed_at FROM orders o JOIN customers USING (id))
FROM orders |> JOIN customers USING (id) |> SELECT name, id
FROM orders o |> LEFT JOIN customers c ON o.customer_id = c.id |> SELECT o.id, c.name
FROM orders |> SELECT id |> UNION ALL (SELECT id FROM customers)
FROM orders |> SELECT id |> EXCEPT (SELECT id FROM customers) |> WHERE id > 1
FROM orders |> ORDER BY amount |> LIMIT 3 |> SELECT id
FROM orders |> SELECT customer_id, status, amount |> PIVOT (sum(amount) FOR status IN ('a', 'b'))
FROM orders |> SELECT id, sum(amount) OVER (PARTITION BY status) AS s
FROM orders |> TABLESAMPLE (10 ROWS) |> SELECT id
FROM orders SELECT id, status WHERE amount > 1
FROM orders o SELECT o.id SELECT o.customer_id
FROM nested LATERAL VIEW explode(tags) e AS t SELECT id, t
FROM orders |> SELECT id AS a |> SELECT a + 1 AS b, a |> EXTEND a * b AS c
FROM orders |> EXTEND id AS id2 |> SELECT *
FROM orders |> EXTEND id AS id |> SELECT id

-- Views, functions and other schemas.
SELECT * FROM order_totals
SELECT total FROM order_totals WHERE customer_id = 1
SELECT label, cid FROM big_customers
SELECT s.name, s.salary * 2 FROM staff s
SELECT * FROM omni_span_hr.employees
SELECT e.name, c.name FROM omni_span_hr.employees e JOIN customers c ON e.id = c.id
SELECT customers.name FROM workspace.omni_span.customers
SELECT * FROM IDENTIFIER('omni_span_hr.employees')
SELECT * FROM STREAM orders
SELECT * FROM table_changes('orders', 0)
SELECT o._metadata.file_path, _metadata FROM orders o
SELECT * FROM orders VERSION AS OF 0
SELECT * FROM orders@v0 TABLESAMPLE (10 PERCENT) x

-- Names and rows through more than one step.
SELECT top_salary() FROM orders
SELECT customers.* FROM customers JOIN omni_span_hr.employees USING (name)
SELECT employees.*, name FROM customers RIGHT JOIN omni_span_hr.employees USING (name)
SELECT * FROM orders JOIN customers USING (id) JOIN omni_span_hr.employees USING (id)
SELECT * FROM orders FULL JOIN customers USING (id) FULL JOIN omni_span_hr.employees USING (id)
SELECT id, customers.id, employees.name FROM orders FULL JOIN customers USING (id) LEFT JOIN omni_span_hr.employees USING (id)
SELECT * FROM (SELECT * FROM orders JOIN customers USING (id)) j JOIN omni_span_hr.employees e ON j.id = e.id
SELECT o.id FROM orders o LEFT SEMI JOIN customers USING (id)
WITH orders AS (SELECT id, status FROM orders) SELECT * FROM orders
WITH a AS (SELECT id FROM orders), b AS (WITH a AS (SELECT name FROM customers) SELECT * FROM a) SELECT * FROM a, b
WITH a AS (SELECT id FROM orders) SELECT (SELECT max(id) FROM a), (WITH a AS (SELECT email FROM customers) SELECT max(email) FROM a)
WITH a(x) AS (SELECT status FROM orders), b(y) AS (SELECT x || 'z' FROM a) SELECT y, x FROM a JOIN b ON x = y
WITH RECURSIVE r AS (SELECT id, manager_id, name FROM omni_span_hr.employees WHERE manager_id IS NULL UNION ALL SELECT e.id, e.manager_id, r.name || e.name FROM omni_span_hr.employees e JOIN r ON e.manager_id = r.id) SELECT * FROM r
WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 5) SELECT r.n, o.status FROM r JOIN orders o ON o.id = r.n
SELECT x.s.a, x.s.b.c, x.* FROM (SELECT named_struct('a', id, 'b', named_struct('c', status)) AS s FROM orders) x
SELECT s.* FROM (SELECT struct(id, status AS t, address.*) AS s FROM (SELECT o.id, o.status, n.address FROM orders o, nested n))
SELECT i.sku, i.qty + 1 FROM (SELECT explode(items) AS i FROM nested)
SELECT transform(items, i -> struct(i.sku, id)) AS t, items[0].sku, items.sku[0], address.zip.code FROM nested
SELECT k, v.sku FROM nested LATERAL VIEW explode(map('a', items[0])) m AS k, v
SELECT a, b FROM nested LATERAL VIEW explode(tags) x AS a LATERAL VIEW OUTER posexplode(array(a, doc)) y AS p, b
SELECT o.id, (SELECT max(c.name) FROM customers c WHERE c.id = o.customer_id AND EXISTS (SELECT 1 FROM omni_span_hr.employees e WHERE e.name = c.name AND e.id = o.id)) FROM orders o
SELECT (SELECT max((SELECT max(e.name) FROM omni_span_hr.employees e WHERE e.id = c.id)) FROM customers c) FROM orders
SELECT CASE WHEN status IN (SELECT name FROM customers) THEN amount ELSE (SELECT max(salary) FROM omni_span_hr.employees) END AS c FROM orders
SELECT id IN (SELECT id FROM customers WHERE name = status), (id, status) IN (SELECT id, name FROM customers) FROM orders
SELECT label, total FROM big_customers JOIN order_totals ON cid = customer_id
SELECT s.name, t.total FROM staff s, LATERAL (SELECT total FROM order_totals WHERE customer_id = s.id) t
SELECT upper(name) AS name, name FROM (SELECT name FROM staff UNION SELECT label FROM big_customers)
(SELECT id, status FROM orders) EXCEPT (SELECT id, name FROM customers) INTERSECT (SELECT id, name FROM omni_span_hr.employees)
SELECT status, id FROM orders UNION ALL (SELECT name, id FROM customers ORDER BY email LIMIT 1) ORDER BY 1
SELECT * FROM (TABLE orders) o JOIN (VALUES (1, 'a'), (2, 'b')) v(id, l) USING (id)
SELECT status, sum(amount) AS amount, amount FROM orders GROUP BY ALL
SELECT lower(status) AS s, count(*) FROM orders GROUP BY s HAVING max(amount) > 1 ORDER BY max(placed_at)
SELECT id, first_value(status) OVER w AS f FROM orders WINDOW v AS (PARTITION BY customer_id), w AS (v ORDER BY placed_at)
SELECT * EXCEPT (status, amount), upper(status) AS status FROM orders QUALIFY row_number() OVER (PARTITION BY customer_id ORDER BY amount DESC) = 1
SELECT mask_name(mask_name(status)) AS m, shout(mask_name(region)) AS n FROM orders JOIN customers ON customer_id = customers.id
SELECT f.* FROM orders_over(floor => 5) f JOIN customers c ON f.id = c.id
SELECT c.name, f.* FROM customers c, LATERAL orders_over(c.id) f
FROM orders |> JOIN customers USING (id) |> SELECT id, name, status
FROM orders o |> WHERE amount > 1 |> EXTEND amount * 2 AS d, d + id AS e |> DROP amount |> AS q |> SELECT q.d, q.e, q.*
FROM orders |> AGGREGATE max(amount) AS m, count(*) GROUP BY status AS s, customer_id |> WHERE m > 1 |> ORDER BY s
FROM orders |> SELECT id, status |> UNION ALL (SELECT id, name FROM customers) |> LIMIT 5
SELECT * FROM (SELECT id, status, amount FROM orders) UNPIVOT (v FOR n IN (id AS a, amount AS b)) u
SELECT count(*), max(id) FROM (SELECT DISTINCT id, status FROM orders)
SELECT nvl(o.status, c.name), if(o.id > 1, c.email, 'x'), o.id = c.id FROM orders o JOIN customers c

-- What the workspace refuses, or omni has no lineage of.
SELECT nosuch FROM orders
SELECT o.nosuch FROM orders o
SELECT * FROM nosuch
SELECT id FROM (SELECT status FROM orders)
SELECT c.id FROM orders o
SELECT id FROM orders o WHERE x.id = 1
SELECT orders.id FROM orders o
SELECT o.id, l.id FROM orders o JOIN (SELECT o.id) l

-- session: omni_span_hr
SELECT * FROM employees
SELECT orders.id FROM omni_span.orders
SELECT e.name, m.name FROM employees e LEFT JOIN employees m ON e.manager_id = m.id
SELECT staff.name FROM omni_span.staff
SELECT label FROM omni_span.big_customers
