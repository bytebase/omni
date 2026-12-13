-- The span.tsv corpus: one query per line, run with the database the last
-- "-- session:" line names selected, on the fixture the last "-- fixture:"
-- line names. See ../README.md.

-- fixture: base
-- session: shop

-- Columns, aliases and expressions.
SELECT id, amount FROM orders
SELECT o.id AS order_id, o.amount FROM orders o
SELECT id + customer_id, upper(status) FROM orders
SELECT CAST(amount AS CHAR) AS a, concat(name, '@', region) AS b FROM customers
SELECT 1, 'a' AS b
SELECT count(*) FROM orders
SELECT DISTINCT region FROM customers
SELECT name FROM customers ORDER BY region LIMIT 2
SELECT CASE WHEN amount > 5 THEN status ELSE 'small' END AS label FROM orders
SELECT coalesce(email, name) AS contact FROM customers
SELECT amount AS id, id AS amount FROM orders
SELECT id   +   1, -amount, id IN (1, 2), NOT id FROM orders
SELECT 'x', 2.50, NULL, TRUE, _utf8mb4'y'
TABLE customers
VALUES ROW(1, 2 + 3), ROW(4, 5)

-- Stars.
SELECT * FROM orders
SELECT o.* FROM orders o
SELECT *, amount FROM orders
SELECT c.*, o.amount FROM customers c JOIN orders o ON o.customer_id = c.id
SELECT * FROM (SELECT * FROM customers) c

-- Qualified names, other databases and case.
SELECT id FROM shop.orders
SELECT shop.orders.amount, orders.status FROM shop.orders
SELECT s.name, s.salary FROM hr.staff s
SELECT o.id, s.name FROM orders o JOIN hr.staff s ON s.id = o.customer_id
SELECT ID, Amount FROM orders
SELECT `id`, `AMOUNT` FROM `orders`
SELECT O.ID FROM orders O
SELECT shop.o.id, shop.orders.status FROM orders o JOIN shop.orders ON orders.id = o.id
SELECT `Id`, `CamelCol`, lower_col FROM `MixedCase`
SELECT * FROM `MixedCase`
SELECT * FROM mixedcase
SELECT m.camelcol, m.LOWER_COL FROM `MixedCase` m

-- Aliases that shadow table names.
SELECT orders.name FROM customers AS orders
SELECT customers.amount FROM orders customers
SELECT o.id FROM customers o JOIN orders c ON c.customer_id = o.id
SELECT * FROM (SELECT amount AS id FROM orders) orders

-- Joins.
SELECT o.id, c.name FROM orders o JOIN customers c ON c.id = o.customer_id
SELECT o.id, c.name FROM orders o LEFT JOIN customers c ON c.id = o.customer_id
SELECT o.id, c.name FROM customers c RIGHT JOIN orders o ON c.id = o.customer_id
SELECT o.id, c.name FROM orders o CROSS JOIN customers c
SELECT o.id, c.name FROM orders o, customers c WHERE c.id = o.customer_id
SELECT o.id, c.name FROM orders o STRAIGHT_JOIN customers c ON c.id = o.customer_id
SELECT id FROM orders JOIN customers USING (id)
SELECT * FROM orders JOIN customers USING (id)
SELECT * FROM orders o LEFT JOIN customers c USING (id)
SELECT * FROM orders NATURAL JOIN customers
SELECT id, name FROM orders NATURAL LEFT JOIN customers
SELECT i.sku, o.status, c.region FROM items i JOIN orders o ON o.id = i.order_id JOIN customers c ON c.id = o.customer_id
SELECT a.id, b.id FROM orders a JOIN orders b ON b.customer_id = a.customer_id
SELECT o.id FROM orders o JOIN (customers c JOIN items i ON i.order_id = c.id) ON c.id = o.customer_id

-- Subqueries.
SELECT id, (SELECT name FROM customers c WHERE c.id = o.customer_id) AS who FROM orders o
SELECT id, (SELECT max(amount) FROM orders) AS top FROM customers
SELECT id FROM orders WHERE customer_id IN (SELECT id FROM customers WHERE region = 'east')
SELECT id FROM orders o WHERE EXISTS (SELECT 1 FROM items i WHERE i.order_id = o.id)
SELECT d.k, d.v FROM (SELECT id AS k, amount AS v FROM orders) d
SELECT d.k FROM (SELECT id AS k FROM orders LIMIT 2) d
SELECT x.total FROM (SELECT customer_id, sum(amount) AS total FROM orders GROUP BY customer_id) x
SELECT d.a, d.b FROM (SELECT id, name FROM customers) AS d (a, b)
SELECT o.id, l.n FROM orders o, LATERAL (SELECT count(*) AS n FROM items i WHERE i.order_id = o.id) l
SELECT o.id, l.sku FROM orders o JOIN LATERAL (SELECT sku FROM items i WHERE i.order_id = o.id LIMIT 1) l ON true
SELECT y.k FROM (SELECT x.k FROM (SELECT id AS k FROM customers) x) y

-- CTEs.
WITH c AS (SELECT id, name FROM customers) SELECT id, name FROM c
WITH c (k, v) AS (SELECT id, amount FROM orders) SELECT k, v FROM c
WITH a AS (SELECT id, customer_id FROM orders), b AS (SELECT a.id, c.name FROM a JOIN customers c ON c.id = a.customer_id) SELECT * FROM b
WITH c AS (SELECT id FROM customers) SELECT x.id, y.id FROM c x JOIN c y ON y.id = x.id
WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n FROM r
WITH RECURSIVE r (id, name) AS (SELECT id, name FROM customers WHERE id = 1 UNION ALL SELECT c.id, c.name FROM customers c JOIN r ON c.id = r.id + 1) SELECT id, name FROM r
WITH orders AS (SELECT id, name FROM customers) SELECT id, name FROM orders
WITH c AS (SELECT id, amount FROM orders) SELECT id FROM c WHERE amount > (SELECT avg(amount) FROM c)
WITH RECURSIVE c AS (SELECT id FROM orders), orders AS (SELECT 1 AS id) SELECT id FROM c

-- Set operations.
SELECT id FROM orders UNION SELECT id FROM customers
SELECT id, status FROM orders UNION ALL SELECT id, name FROM customers
SELECT name FROM customers INTERSECT SELECT status FROM orders
SELECT id FROM orders EXCEPT SELECT customer_id FROM orders
SELECT id AS k FROM orders UNION SELECT 1 ORDER BY k
(SELECT id FROM orders LIMIT 1) UNION (SELECT id FROM customers LIMIT 1)
SELECT u.id FROM (SELECT id FROM orders UNION SELECT id FROM customers) u

-- Views.
SELECT id, doubled FROM big_orders
SELECT b.status, b.doubled FROM big_orders b
SELECT * FROM big_orders
SELECT customer_id, total, n FROM customer_totals
SELECT * FROM order_names
SELECT o.name, c.region FROM order_names o JOIN customers c ON c.name = o.name
SELECT a, b FROM renamed
SELECT id FROM all_ids
SELECT * FROM staff_pay
SELECT name FROM hr.rich
SELECT VipName FROM hr.`Rich_Names`
SELECT b.id, t.total FROM big_orders b JOIN customer_totals t ON t.customer_id = b.customer_id
SELECT d.doubled FROM (SELECT doubled FROM big_orders) d
WITH v AS (SELECT * FROM big_orders) SELECT doubled FROM v

-- Window functions.
SELECT id, row_number() OVER (ORDER BY amount) AS rn FROM orders
SELECT id, sum(amount) OVER (PARTITION BY customer_id) AS running FROM orders
SELECT id, rank() OVER w AS r FROM orders WINDOW w AS (PARTITION BY status ORDER BY amount)
SELECT id, lag(amount) OVER (ORDER BY id) AS prev FROM orders

-- Aggregates.
SELECT customer_id, sum(amount), count(*) FROM orders GROUP BY customer_id
SELECT status, avg(amount) AS a FROM orders GROUP BY status HAVING count(*) > 1
SELECT region, group_concat(name ORDER BY name) AS names FROM customers GROUP BY region
SELECT max(amount) FROM orders WHERE status = 'open'
SELECT count(DISTINCT customer_id) AS buyers FROM orders
SELECT c.region, sum(o.amount) FROM customers c JOIN orders o ON o.customer_id = c.id GROUP BY c.region
SELECT customer_id, sum(amount) FROM orders GROUP BY customer_id WITH ROLLUP

-- Refused.
SELECT nope FROM orders
SELECT id FROM no_such_table
SELECT id FROM orders JOIN customers ON customers.id = orders.customer_id

-- fixture: base
-- session: hr

SELECT name, salary FROM staff
SELECT s.name, d.name AS dept FROM staff s JOIN depts d ON d.id = s.dept_id
SELECT o.amount FROM shop.orders o
SELECT * FROM rich
SELECT * FROM shop.staff_pay
SELECT name FROM staff UNION SELECT name FROM shop.customers

-- fixture: invisible
-- session: inv
SELECT * FROM i1
TABLE i1
SELECT a FROM i1
SELECT x.*, x.a FROM i1 x
SELECT inv.i1.* FROM i1
SELECT b FROM i1 WHERE a = 'q' ORDER BY a
SELECT * FROM i1, i3
SELECT * FROM i1 JOIN i2 ON i1.k = i2.k AND i1.a = i2.a
SELECT * FROM i1 JOIN i2 USING (k)
SELECT i2.* FROM i1 JOIN i2 USING (k)
SELECT * FROM i2 JOIN i1 USING (k)
SELECT k FROM i2 JOIN i3 USING (k)
SELECT * FROM i2 JOIN i3 USING (k)
SELECT * FROM i2 JOIN i3 USING (k, a)
SELECT * FROM i1 LEFT JOIN i2 USING (k)
SELECT * FROM i1 RIGHT JOIN i2 USING (k)
SELECT * FROM i1 NATURAL JOIN i2
SELECT * FROM i1 NATURAL JOIN i4
SELECT a FROM i1 NATURAL JOIN i4
SELECT i1.a, i4.a FROM i1 NATURAL JOIN i4
SELECT * FROM i1 NATURAL RIGHT JOIN i4
SELECT * FROM i3 NATURAL JOIN i4
SELECT * FROM i3 NATURAL RIGHT JOIN i1
SELECT * FROM i1 NATURAL RIGHT JOIN i7
SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i4
SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i7
SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i5 USING (k)
SELECT * FROM (i2 JOIN i1 USING (k)) NATURAL JOIN i5
SELECT * FROM (i1 JOIN i2 ON i1.k = i2.k) NATURAL JOIN i6
SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c
SELECT * FROM i2 JOIN i3 USING (k), i7
SELECT * FROM (SELECT * FROM i1) d
SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)
WITH x AS (SELECT * FROM i1) SELECT * FROM x
WITH x AS (SELECT a, b FROM i1) SELECT * FROM x
SELECT * FROM i1 UNION SELECT c, a FROM i2
SELECT * FROM starred
SELECT * FROM named
SELECT * FROM i4 JOIN (i7 RIGHT JOIN i5 ON 1 = 1) USING (k)
SELECT * FROM (i7 RIGHT JOIN i5 ON 1 = 1) JOIN i4 USING (k)
SELECT * FROM i4 NATURAL JOIN (i7 RIGHT JOIN i5 ON 1 = 1)
SELECT * FROM i4 NATURAL RIGHT JOIN (i7 RIGHT JOIN i5 ON 1 = 1)
SELECT * FROM i4 LEFT JOIN (i7 LEFT JOIN i5 ON 1 = 1) USING (k)
SELECT * FROM i4 JOIN ((i7 RIGHT JOIN i5 ON 1 = 1) JOIN i6 ON 1 = 1) USING (k)
SELECT * FROM i4 JOIN (i6 RIGHT JOIN (i7 RIGHT JOIN i5 ON 1 = 1) ON 1 = 1) USING (k)
SELECT * FROM i7 RIGHT JOIN (i4 JOIN i5 USING (k)) ON 1 = 1
SELECT * FROM (i7 RIGHT JOIN i5 ON 1 = 1) JOIN i6 ON 1 = 1
SELECT * FROM i4 JOIN (SELECT * FROM i7 RIGHT JOIN i5 ON 1 = 1) d USING (k)
SELECT * FROM i4 JOIN i6 USING (a), i7 RIGHT JOIN i5 ON 1 = 1
SELECT * FROM i4 JOIN (i1 RIGHT JOIN i7 ON 1 = 1) USING (k)
