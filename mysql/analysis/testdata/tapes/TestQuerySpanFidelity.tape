-- pin: mysql84 mysql:8.4.13 sha256:a81d043930e51745522bd5c430961cf8286f0a23f0a9a2a6e0108f7ea71b0902 mysql-8.4.13

== TestQuerySpanFidelity mysql84#1
> raw
| fixture
| CREATE DATABASE shop;
| CREATE DATABASE hr;
| CREATE TABLE shop.customers (id INT PRIMARY KEY, name VARCHAR(20), region VARCHAR(10), email VARCHAR(40));
| CREATE TABLE shop.orders (id INT PRIMARY KEY, customer_id INT, amount DECIMAL(10,2), status VARCHAR(10), created_at DATE);
| CREATE TABLE shop.items (order_id INT, sku VARCHAR(10), qty INT);
| CREATE TABLE shop.`MixedCase` (`Id` INT, `CamelCol` VARCHAR(10), lower_col VARCHAR(10));
| CREATE TABLE shop.mixedcase (id INT, note VARCHAR(10));
| CREATE TABLE hr.staff (id INT PRIMARY KEY, name VARCHAR(20), salary INT, dept_id INT);
| CREATE TABLE hr.depts (id INT PRIMARY KEY, name VARCHAR(20));
| INSERT INTO shop.customers VALUES (1, 'ann', 'east', 'a@x'), (2, 'bob', 'west', 'b@x'), (3, 'cy', 'east', 'c@x');
| INSERT INTO shop.orders VALUES (1, 1, 10.00, 'open', '2026-01-01'), (2, 2, 20.00, 'paid', '2026-01-02'), (3, 1, 5.00, 'open', '2026-01-03');
| INSERT INTO shop.items VALUES (1, 'a', 1), (1, 'b', 2), (2, 'a', 3);
| INSERT INTO shop.`MixedCase` VALUES (1, 'x', 'y'), (2, 'z', 'w');
| INSERT INTO shop.mixedcase VALUES (1, 'n'), (2, 'm');
| INSERT INTO hr.staff VALUES (1, 'dee', 100, 1), (2, 'eve', 200, 2), (3, 'fay', 150, 1);
| INSERT INTO hr.depts VALUES (1, 'ops'), (2, 'dev');
| CREATE VIEW shop.big_orders AS SELECT id, amount * 2 AS doubled, status, customer_id FROM shop.orders WHERE amount > 5;
| CREATE VIEW shop.customer_totals AS SELECT customer_id, SUM(amount) AS total, COUNT(*) AS n FROM shop.orders GROUP BY customer_id;
| CREATE VIEW shop.order_names AS SELECT b.id, b.doubled, c.name FROM shop.big_orders b JOIN shop.customers c ON c.id = b.customer_id;
| CREATE VIEW shop.renamed (a, b) AS SELECT id, name FROM shop.customers;
| CREATE VIEW shop.all_ids AS SELECT id FROM shop.orders UNION SELECT id FROM shop.customers;
| CREATE VIEW shop.staff_pay AS SELECT s.id, s.salary, d.name AS dept FROM hr.staff s JOIN hr.depts d ON d.id = s.dept_id;
| CREATE VIEW hr.rich AS SELECT name, salary FROM hr.staff WHERE salary > 120;
| CREATE VIEW hr.`Rich_Names` AS SELECT name AS `VipName` FROM hr.rich;
< raw
| {"databases":[{"name":"hr","tables":[{"name":"depts","columns":["id","name"]},{"name":"staff","columns":["id","name","salary","dept_id"]}],"views":[{"name":"Rich_Names","columns":["VipName"],"definition":"select `hr`.`rich`.`name` AS `VipName` from `hr`.`rich`"},{"name":"rich","columns":["name","salary"],"definition":"select `hr`.`staff`.`name` AS `name`,`hr`.`staff`.`salary` AS `salary` from `hr`.`staff` where (`hr`.`staff`.`salary` \u003e 120)"}]},{"name":"shop","tables":[{"name":"MixedCase","columns":["Id","CamelCol","lower_col"]},{"name":"customers","columns":["id","name","region","email"]},{"name":"items","columns":["order_id","sku","qty"]},{"name":"mixedcase","columns":["id","note"]},{"name":"orders","columns":["id","customer_id","amount","status","created_at"]}],"views":[{"name":"all_ids","columns":["id"],"definition":"select `shop`.`orders`.`id` AS `id` from `shop`.`orders` union select `shop`.`customers`.`id` AS `id` from `shop`.`customers`"},{"name":"big_orders","columns":["id","doubled","status","customer_id"],"definition":"select `shop`.`orders`.`id` AS `id`,(`shop`.`orders`.`amount` * 2) AS `doubled`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`customer_id` AS `customer_id` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5)"},{"name":"customer_totals","columns":["customer_id","total","n"],"definition":"select `shop`.`orders`.`customer_id` AS `customer_id`,sum(`shop`.`orders`.`amount`) AS `total`,count(0) AS `n` from `shop`.`orders` group by `shop`.`orders`.`customer_id`"},{"name":"order_names","columns":["id","doubled","name"],"definition":"select `shop`.`b`.`id` AS `id`,`shop`.`b`.`doubled` AS `doubled`,`c`.`name` AS `name` from (`shop`.`big_orders` `b` join `shop`.`customers` `c` on((`c`.`id` = `shop`.`b`.`customer_id`)))"},{"name":"renamed","columns":["a","b"],"definition":"select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name` from `shop`.`customers`"},{"name":"staff_pay","columns":["id","salary","dept"],"definition":"select `s`.`id` AS `id`,`s`.`salary` AS `salary`,`d`.`name` AS `dept` from (`hr`.`staff` `s` join `hr`.`depts` `d` on((`d`.`id` = `s`.`dept_id`)))"}]}]}
> raw
| span shop
| SELECT id, amount FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`amount` AS `amount` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT o.id AS order_id, o.amount FROM orders o
< raw
| {"columns":[{"name":"order_id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"amount","schema":"shop","table":"o","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `o`.`id` AS `order_id`,`o`.`amount` AS `amount` from `shop`.`orders` `o`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id + customer_id, upper(status) FROM orders
< raw
| {"columns":[{"name":"id + customer_id"},{"name":"upper(status)"}],"resolved":"/* select#1 */ select (`shop`.`orders`.`id` + `shop`.`orders`.`customer_id`) AS `id + customer_id`,upper(`shop`.`orders`.`status`) AS `upper(status)` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT CAST(amount AS CHAR) AS a, concat(name, '@', region) AS b FROM customers
< raw
| {"error":"1054"}
> raw
| span shop
| SELECT 1, 'a' AS b
< raw
| {"columns":[{"name":"1"},{"name":"b"}],"resolved":"/* select#1 */ select 1 AS `1`,'a' AS `b`","hidden":true}
> raw
| span shop
| SELECT count(*) FROM orders
< raw
| {"columns":[{"name":"count(*)"}],"resolved":"/* select#1 */ select count(0) AS `count(*)` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT DISTINCT region FROM customers
< raw
| {"columns":[{"name":"region","schema":"shop","table":"customers","orgTable":"customers","orgName":"region"}],"resolved":"/* select#1 */ select distinct `shop`.`customers`.`region` AS `region` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| SELECT name FROM customers ORDER BY region LIMIT 2
< raw
| {"columns":[{"name":"name","schema":"shop","table":"customers","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`customers`.`name` AS `name` from `shop`.`customers` order by `shop`.`customers`.`region` limit 2","tables":["shop.customers"]}
> raw
| span shop
| SELECT CASE WHEN amount > 5 THEN status ELSE 'small' END AS label FROM orders
< raw
| {"columns":[{"name":"label"}],"resolved":"/* select#1 */ select (case when (`shop`.`orders`.`amount` \u003e 5) then `shop`.`orders`.`status` else 'small' end) AS `label` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT coalesce(email, name) AS contact FROM customers
< raw
| {"columns":[{"name":"contact"}],"resolved":"/* select#1 */ select coalesce(`shop`.`customers`.`email`,`shop`.`customers`.`name`) AS `contact` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| SELECT amount AS id, id AS amount FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`amount` AS `id`,`shop`.`orders`.`id` AS `amount` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id   +   1, -amount, id IN (1, 2), NOT id FROM orders
< raw
| {"columns":[{"name":"id   +   1"},{"name":"-amount"},{"name":"id IN (1, 2)"},{"name":"NOT id"}],"resolved":"/* select#1 */ select (`shop`.`orders`.`id` + 1) AS `id   +   1`,-(`shop`.`orders`.`amount`) AS `-amount`,(`shop`.`orders`.`id` in (1,2)) AS `id IN (1, 2)`,(0 = `shop`.`orders`.`id`) AS `NOT id` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT 'x', 2.50, NULL, TRUE, _utf8mb4'y'
< raw
| {"columns":[{"name":"x"},{"name":"2.50"},{"name":"NULL"},{"name":"TRUE"},{"name":"y"}],"resolved":"/* select#1 */ select 'x' AS `x`,2.50 AS `2.50`,NULL AS `NULL`,true AS `TRUE`,_utf8mb4'y' AS `y`","hidden":true}
> raw
| span shop
| TABLE customers
< raw
| {"columns":[{"name":"id","schema":"shop","table":"customers","orgTable":"customers","orgName":"id"},{"name":"name","schema":"shop","table":"customers","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"customers","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"customers","orgTable":"customers","orgName":"email"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name`,`shop`.`customers`.`region` AS `region`,`shop`.`customers`.`email` AS `email` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| VALUES ROW(1, 2 + 3), ROW(4, 5)
< raw
| {"columns":[{"name":"column_0"},{"name":"column_1"}],"resolved":"values row(1,(2 + 3)),row(4,5)","hidden":true}
> raw
| span shop
| SELECT * FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"orders","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"orders","orgTable":"orders","orgName":"created_at"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`customer_id` AS `customer_id`,`shop`.`orders`.`amount` AS `amount`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`created_at` AS `created_at` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT o.* FROM orders o
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"o","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"o","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"o","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"o","orgTable":"orders","orgName":"created_at"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`o`.`customer_id` AS `customer_id`,`o`.`amount` AS `amount`,`o`.`status` AS `status`,`o`.`created_at` AS `created_at` from `shop`.`orders` `o`","tables":["shop.orders"]}
> raw
| span shop
| SELECT *, amount FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"orders","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"orders","orgTable":"orders","orgName":"created_at"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`customer_id` AS `customer_id`,`shop`.`orders`.`amount` AS `amount`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`created_at` AS `created_at`,`shop`.`orders`.`amount` AS `amount` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT c.*, o.amount FROM customers c JOIN orders o ON o.customer_id = c.id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"c","orgTable":"customers","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"c","orgTable":"customers","orgName":"email"},{"name":"amount","schema":"shop","table":"o","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `c`.`id` AS `id`,`c`.`name` AS `name`,`c`.`region` AS `region`,`c`.`email` AS `email`,`o`.`amount` AS `amount` from `shop`.`customers` `c` join `shop`.`orders` `o` where (`c`.`id` = `o`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT * FROM (SELECT * FROM customers) c
< raw
| {"columns":[{"name":"id","schema":"shop","table":"c","orgTable":"customers","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"c","orgTable":"customers","orgName":"email"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name`,`shop`.`customers`.`region` AS `region`,`shop`.`customers`.`email` AS `email` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| SELECT id FROM shop.orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT shop.orders.amount, orders.status FROM shop.orders
< raw
| {"columns":[{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"}],"resolved":"/* select#1 */ select `shop`.`orders`.`amount` AS `amount`,`shop`.`orders`.`status` AS `status` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT s.name, s.salary FROM hr.staff s
< raw
| {"columns":[{"name":"name","schema":"hr","table":"s","orgTable":"staff","orgName":"name"},{"name":"salary","schema":"hr","table":"s","orgTable":"staff","orgName":"salary"}],"resolved":"/* select#1 */ select `s`.`name` AS `name`,`s`.`salary` AS `salary` from `hr`.`staff` `s`","tables":["hr.staff"]}
> raw
| span shop
| SELECT o.id, s.name FROM orders o JOIN hr.staff s ON s.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"hr","table":"s","orgTable":"staff","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`s`.`name` AS `name` from `shop`.`orders` `o` join `hr`.`staff` `s` where (`s`.`id` = `o`.`customer_id`)","tables":["hr.staff","shop.orders"]}
> raw
| span shop
| SELECT ID, Amount FROM orders
< raw
| {"columns":[{"name":"ID","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"Amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `ID`,`shop`.`orders`.`amount` AS `Amount` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT `id`, `AMOUNT` FROM `orders`
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"AMOUNT","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`amount` AS `AMOUNT` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT O.ID FROM orders O
< raw
| {"columns":[{"name":"ID","schema":"shop","table":"O","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `O`.`id` AS `ID` from `shop`.`orders` `O`","tables":["shop.orders"]}
> raw
| span shop
| SELECT shop.o.id, shop.orders.status FROM orders o JOIN shop.orders ON orders.id = o.id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`shop`.`orders`.`status` AS `status` from `shop`.`orders` `o` join `shop`.`orders` where (`shop`.`orders`.`id` = `o`.`id`)","tables":["shop.orders"]}
> raw
| span shop
| SELECT `Id`, `CamelCol`, lower_col FROM `MixedCase`
< raw
| {"columns":[{"name":"Id","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"Id"},{"name":"CamelCol","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"CamelCol"},{"name":"lower_col","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"lower_col"}],"resolved":"/* select#1 */ select `shop`.`MixedCase`.`Id` AS `Id`,`shop`.`MixedCase`.`CamelCol` AS `CamelCol`,`shop`.`MixedCase`.`lower_col` AS `lower_col` from `shop`.`MixedCase`","tables":["shop.MixedCase"]}
> raw
| span shop
| SELECT * FROM `MixedCase`
< raw
| {"columns":[{"name":"Id","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"Id"},{"name":"CamelCol","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"CamelCol"},{"name":"lower_col","schema":"shop","table":"MixedCase","orgTable":"MixedCase","orgName":"lower_col"}],"resolved":"/* select#1 */ select `shop`.`MixedCase`.`Id` AS `Id`,`shop`.`MixedCase`.`CamelCol` AS `CamelCol`,`shop`.`MixedCase`.`lower_col` AS `lower_col` from `shop`.`MixedCase`","tables":["shop.MixedCase"]}
> raw
| span shop
| SELECT * FROM mixedcase
< raw
| {"columns":[{"name":"id","schema":"shop","table":"mixedcase","orgTable":"mixedcase","orgName":"id"},{"name":"note","schema":"shop","table":"mixedcase","orgTable":"mixedcase","orgName":"note"}],"resolved":"/* select#1 */ select `shop`.`mixedcase`.`id` AS `id`,`shop`.`mixedcase`.`note` AS `note` from `shop`.`mixedcase`","tables":["shop.mixedcase"]}
> raw
| span shop
| SELECT m.camelcol, m.LOWER_COL FROM `MixedCase` m
< raw
| {"columns":[{"name":"camelcol","schema":"shop","table":"m","orgTable":"MixedCase","orgName":"CamelCol"},{"name":"LOWER_COL","schema":"shop","table":"m","orgTable":"MixedCase","orgName":"lower_col"}],"resolved":"/* select#1 */ select `m`.`CamelCol` AS `camelcol`,`m`.`lower_col` AS `LOWER_COL` from `shop`.`MixedCase` `m`","tables":["shop.MixedCase"]}
> raw
| span shop
| SELECT orders.name FROM customers AS orders
< raw
| {"columns":[{"name":"name","schema":"shop","table":"orders","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `orders`.`name` AS `name` from `shop`.`customers` `orders`","tables":["shop.customers"]}
> raw
| span shop
| SELECT customers.amount FROM orders customers
< raw
| {"columns":[{"name":"amount","schema":"shop","table":"customers","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `customers`.`amount` AS `amount` from `shop`.`orders` `customers`","tables":["shop.orders"]}
> raw
| span shop
| SELECT o.id FROM customers o JOIN orders c ON c.customer_id = o.id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"customers","orgName":"id"}],"resolved":"/* select#1 */ select `o`.`id` AS `id` from `shop`.`customers` `o` join `shop`.`orders` `c` where (`o`.`id` = `c`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT * FROM (SELECT amount AS id FROM orders) orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`amount` AS `id` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM orders o JOIN customers c ON c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` join `shop`.`customers` `c` where (`c`.`id` = `o`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM orders o LEFT JOIN customers c ON c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` left join `shop`.`customers` `c` on((`c`.`id` = `o`.`customer_id`)) where true","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM customers c RIGHT JOIN orders o ON c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` left join `shop`.`customers` `c` on((`c`.`id` = `o`.`customer_id`)) where true","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM orders o CROSS JOIN customers c
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` join `shop`.`customers` `c`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM orders o, customers c WHERE c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` join `shop`.`customers` `c` where (`c`.`id` = `o`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT o.id, c.name FROM orders o STRAIGHT_JOIN customers c ON c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` `o` straight_join `shop`.`customers` `c` where (`c`.`id` = `o`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id FROM orders JOIN customers USING (id)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` join `shop`.`customers` where (`shop`.`customers`.`id` = `shop`.`orders`.`id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT * FROM orders JOIN customers USING (id)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"orders","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"orders","orgTable":"orders","orgName":"created_at"},{"name":"name","schema":"shop","table":"customers","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"customers","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"customers","orgTable":"customers","orgName":"email"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`customer_id` AS `customer_id`,`shop`.`orders`.`amount` AS `amount`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`created_at` AS `created_at`,`shop`.`customers`.`name` AS `name`,`shop`.`customers`.`region` AS `region`,`shop`.`customers`.`email` AS `email` from `shop`.`orders` join `shop`.`customers` where (`shop`.`customers`.`id` = `shop`.`orders`.`id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT * FROM orders o LEFT JOIN customers c USING (id)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"o","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"o","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"o","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"o","orgTable":"orders","orgName":"created_at"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"c","orgTable":"customers","orgName":"email"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`o`.`customer_id` AS `customer_id`,`o`.`amount` AS `amount`,`o`.`status` AS `status`,`o`.`created_at` AS `created_at`,`c`.`name` AS `name`,`c`.`region` AS `region`,`c`.`email` AS `email` from `shop`.`orders` `o` left join `shop`.`customers` `c` on((`c`.`id` = `o`.`id`)) where true","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT * FROM orders NATURAL JOIN customers
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"customer_id","schema":"shop","table":"orders","orgTable":"orders","orgName":"customer_id"},{"name":"amount","schema":"shop","table":"orders","orgTable":"orders","orgName":"amount"},{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"},{"name":"created_at","schema":"shop","table":"orders","orgTable":"orders","orgName":"created_at"},{"name":"name","schema":"shop","table":"customers","orgTable":"customers","orgName":"name"},{"name":"region","schema":"shop","table":"customers","orgTable":"customers","orgName":"region"},{"name":"email","schema":"shop","table":"customers","orgTable":"customers","orgName":"email"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`customer_id` AS `customer_id`,`shop`.`orders`.`amount` AS `amount`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`created_at` AS `created_at`,`shop`.`customers`.`name` AS `name`,`shop`.`customers`.`region` AS `region`,`shop`.`customers`.`email` AS `email` from `shop`.`orders` join `shop`.`customers` where (`shop`.`customers`.`id` = `shop`.`orders`.`id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id, name FROM orders NATURAL LEFT JOIN customers
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"customers","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`customers`.`name` AS `name` from `shop`.`orders` left join `shop`.`customers` on((`shop`.`customers`.`id` = `shop`.`orders`.`id`)) where true","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT i.sku, o.status, c.region FROM items i JOIN orders o ON o.id = i.order_id JOIN customers c ON c.id = o.customer_id
< raw
| {"columns":[{"name":"sku","schema":"shop","table":"i","orgTable":"items","orgName":"sku"},{"name":"status","schema":"shop","table":"o","orgTable":"orders","orgName":"status"},{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"}],"resolved":"/* select#1 */ select `i`.`sku` AS `sku`,`o`.`status` AS `status`,`c`.`region` AS `region` from `shop`.`items` `i` join `shop`.`orders` `o` join `shop`.`customers` `c` where ((`o`.`id` = `i`.`order_id`) and (`c`.`id` = `o`.`customer_id`))","tables":["shop.customers","shop.items","shop.orders"]}
> raw
| span shop
| SELECT a.id, b.id FROM orders a JOIN orders b ON b.customer_id = a.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"a","orgTable":"orders","orgName":"id"},{"name":"id","schema":"shop","table":"b","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `a`.`id` AS `id`,`b`.`id` AS `id` from `shop`.`orders` `a` join `shop`.`orders` `b` where (`b`.`customer_id` = `a`.`customer_id`)","tables":["shop.orders"]}
> raw
| span shop
| SELECT o.id FROM orders o JOIN (customers c JOIN items i ON i.order_id = c.id) ON c.id = o.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `o`.`id` AS `id` from `shop`.`orders` `o` join `shop`.`customers` `c` join `shop`.`items` `i` where ((`i`.`order_id` = `o`.`customer_id`) and (`c`.`id` = `o`.`customer_id`))","tables":["shop.customers","shop.items","shop.orders"]}
> raw
| span shop
| SELECT id, (SELECT name FROM customers c WHERE c.id = o.customer_id) AS who FROM orders o
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"who"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,(/* select#2 */ select `c`.`name` from `shop`.`customers` `c` where (`c`.`id` = `o`.`customer_id`)) AS `who` from `shop`.`orders` `o`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id, (SELECT max(amount) FROM orders) AS top FROM customers
< raw
| {"columns":[{"name":"id","schema":"shop","table":"customers","orgTable":"customers","orgName":"id"},{"name":"top"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,(/* select#2 */ select max(`shop`.`orders`.`amount`) from `shop`.`orders`) AS `top` from `shop`.`customers`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id FROM orders WHERE customer_id IN (SELECT id FROM customers WHERE region = 'east')
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`customers` join `shop`.`orders` where ((`shop`.`orders`.`customer_id` = `shop`.`customers`.`id`) and (`shop`.`customers`.`region` = 'east'))","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id FROM orders o WHERE EXISTS (SELECT 1 FROM items i WHERE i.order_id = o.id)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `o`.`id` AS `id` from `shop`.`orders` `o` semi join (`shop`.`items` `i`) where (`o`.`id` = `\u003csubquery2\u003e`.`order_id`)","tables":["shop.items","shop.orders"]}
> raw
| span shop
| SELECT d.k, d.v FROM (SELECT id AS k, amount AS v FROM orders) d
< raw
| {"columns":[{"name":"k","schema":"shop","table":"d","orgTable":"orders","orgName":"k"},{"name":"v","schema":"shop","table":"d","orgTable":"orders","orgName":"v"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `k`,`shop`.`orders`.`amount` AS `v` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT d.k FROM (SELECT id AS k FROM orders LIMIT 2) d
< raw
| {"columns":[{"name":"k","schema":"shop","table":"d","orgTable":"orders","orgName":"k"}],"resolved":"/* select#1 */ select `d`.`k` AS `k` from (/* select#2 */ select `shop`.`orders`.`id` AS `k` from `shop`.`orders` limit 2) `d`","tables":["shop.orders"]}
> raw
| span shop
| SELECT x.total FROM (SELECT customer_id, sum(amount) AS total FROM orders GROUP BY customer_id) x
< raw
| {"columns":[{"name":"total","table":"x","orgName":"total"}],"resolved":"/* select#1 */ select `x`.`total` AS `total` from (/* select#2 */ select `shop`.`orders`.`customer_id` AS `customer_id`,sum(`shop`.`orders`.`amount`) AS `total` from `shop`.`orders` group by `shop`.`orders`.`customer_id`) `x`","tables":["shop.orders"]}
> raw
| span shop
| SELECT d.a, d.b FROM (SELECT id, name FROM customers) AS d (a, b)
< raw
| {"columns":[{"name":"a","schema":"shop","table":"d","orgTable":"customers","orgName":"a"},{"name":"b","schema":"shop","table":"d","orgTable":"customers","orgName":"b"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `a`,`shop`.`customers`.`name` AS `b` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| SELECT o.id, l.n FROM orders o, LATERAL (SELECT count(*) AS n FROM items i WHERE i.order_id = o.id) l
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"n","table":"l","orgName":"n"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`l`.`n` AS `n` from `shop`.`orders` `o` join lateral (/* select#2 */ select count(0) AS `n` from `shop`.`items` `i` where (`i`.`order_id` = `o`.`id`)) `l`","tables":["shop.items","shop.orders"]}
> raw
| span shop
| SELECT o.id, l.sku FROM orders o JOIN LATERAL (SELECT sku FROM items i WHERE i.order_id = o.id LIMIT 1) l ON true
< raw
| {"columns":[{"name":"id","schema":"shop","table":"o","orgTable":"orders","orgName":"id"},{"name":"sku","schema":"shop","table":"l","orgTable":"items","orgName":"sku"}],"resolved":"/* select#1 */ select `o`.`id` AS `id`,`l`.`sku` AS `sku` from `shop`.`orders` `o` join lateral (/* select#2 */ select `i`.`sku` AS `sku` from `shop`.`items` `i` where (`i`.`order_id` = `o`.`id`) limit 1) `l` where true","tables":["shop.items","shop.orders"]}
> raw
| span shop
| SELECT y.k FROM (SELECT x.k FROM (SELECT id AS k FROM customers) x) y
< raw
| {"columns":[{"name":"k","schema":"shop","table":"y","orgTable":"customers","orgName":"k"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `k` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| WITH c AS (SELECT id, name FROM customers) SELECT id, name FROM c
< raw
| {"columns":[{"name":"id","schema":"shop","table":"c","orgTable":"customers","orgName":"id"},{"name":"name","schema":"shop","table":"c","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| WITH c (k, v) AS (SELECT id, amount FROM orders) SELECT k, v FROM c
< raw
| {"columns":[{"name":"k","schema":"shop","table":"c","orgTable":"orders","orgName":"k"},{"name":"v","schema":"shop","table":"c","orgTable":"orders","orgName":"v"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `k`,`shop`.`orders`.`amount` AS `v` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| WITH a AS (SELECT id, customer_id FROM orders), b AS (SELECT a.id, c.name FROM a JOIN customers c ON c.id = a.customer_id) SELECT * FROM b
< raw
| {"columns":[{"name":"id","schema":"shop","table":"b","orgTable":"orders","orgName":"id"},{"name":"name","schema":"shop","table":"b","orgTable":"c","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`orders` join `shop`.`customers` `c` where (`c`.`id` = `shop`.`orders`.`customer_id`)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| WITH c AS (SELECT id FROM customers) SELECT x.id, y.id FROM c x JOIN c y ON y.id = x.id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"x","orgTable":"customers","orgName":"id"},{"name":"id","schema":"shop","table":"y","orgTable":"customers","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`id` AS `id` from `shop`.`customers` join `shop`.`customers` where (`shop`.`customers`.`id` = `shop`.`customers`.`id`)","tables":["shop.customers"]}
> raw
| span shop
| WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n FROM r
< raw
| {"columns":[{"name":"n","table":"r","orgName":"n"}],"resolved":"with recursive `r` (`n`) as (/* select#2 */ select 1 AS `1` union all /* select#3 */ select (`r`.`n` + 1) AS `n + 1` from `r` where (`r`.`n` \u003c 3)) /* select#1 */ select `r`.`n` AS `n` from `r`","hidden":true}
> raw
| span shop
| WITH RECURSIVE r (id, name) AS (SELECT id, name FROM customers WHERE id = 1 UNION ALL SELECT c.id, c.name FROM customers c JOIN r ON c.id = r.id + 1) SELECT id, name FROM r
< raw
| {"columns":[{"name":"id","table":"r","orgName":"id"},{"name":"name","table":"r","orgName":"name"}],"resolved":"with recursive `r` (`id`,`name`) as (/* select#2 */ select '1' AS `id`,'ann' AS `name` from `shop`.`customers` where true union all /* select#3 */ select `c`.`id` AS `id`,`c`.`name` AS `name` from `shop`.`customers` `c` join `r` where (`c`.`id` = (`r`.`id` + 1))) /* select#1 */ select `r`.`id` AS `id`,`r`.`name` AS `name` from `r`","tables":["shop.customers"],"hidden":true}
> raw
| span shop
| WITH orders AS (SELECT id, name FROM customers) SELECT id, name FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"customers","orgName":"id"},{"name":"name","schema":"shop","table":"orders","orgTable":"customers","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name` from `shop`.`customers`","tables":["shop.customers"]}
> raw
| span shop
| WITH c AS (SELECT id, amount FROM orders) SELECT id FROM c WHERE amount > (SELECT avg(amount) FROM c)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"c","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e (/* select#3 */ select avg(`shop`.`orders`.`amount`) from `shop`.`orders`))","tables":["shop.orders"]}
> raw
| span shop
| WITH RECURSIVE c AS (SELECT id FROM orders), orders AS (SELECT 1 AS id) SELECT id FROM c
< raw
| {"columns":[{"name":"id","schema":"shop","table":"c","orgTable":"orders","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id FROM orders UNION SELECT id FROM customers
< raw
| {"columns":[{"name":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` union /* select#2 */ select `shop`.`customers`.`id` AS `id` from `shop`.`customers`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id, status FROM orders UNION ALL SELECT id, name FROM customers
< raw
| {"columns":[{"name":"id"},{"name":"status"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`orders`.`status` AS `status` from `shop`.`orders` union all /* select#2 */ select `shop`.`customers`.`id` AS `id`,`shop`.`customers`.`name` AS `name` from `shop`.`customers`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT name FROM customers INTERSECT SELECT status FROM orders
< raw
| {"columns":[{"name":"name"}],"resolved":"/* select#1 */ select `shop`.`customers`.`name` AS `name` from `shop`.`customers` intersect /* select#2 */ select `shop`.`orders`.`status` AS `status` from `shop`.`orders`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id FROM orders EXCEPT SELECT customer_id FROM orders
< raw
| {"columns":[{"name":"id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` except /* select#2 */ select `shop`.`orders`.`customer_id` AS `customer_id` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id AS k FROM orders UNION SELECT 1 ORDER BY k
< raw
| {"columns":[{"name":"k"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `k` from `shop`.`orders` union /* select#2 */ select 1 AS `1` order by `k`","tables":["shop.orders"],"hidden":true}
> raw
| span shop
| (SELECT id FROM orders LIMIT 1) UNION (SELECT id FROM customers LIMIT 1)
< raw
| {"columns":[{"name":"id"}],"resolved":"(/* select#1 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` limit 1) union (/* select#2 */ select `shop`.`customers`.`id` AS `id` from `shop`.`customers` limit 1)","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT u.id FROM (SELECT id FROM orders UNION SELECT id FROM customers) u
< raw
| {"columns":[{"name":"id","table":"u","orgName":"id"}],"resolved":"/* select#1 */ select `u`.`id` AS `id` from (/* select#2 */ select `shop`.`orders`.`id` AS `id` from `shop`.`orders` union /* select#3 */ select `shop`.`customers`.`id` AS `id` from `shop`.`customers`) `u`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT id, doubled FROM big_orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"big_orders","orgTable":"big_orders","orgName":"id"},{"name":"doubled","table":"big_orders","orgTable":"big_orders","orgName":"doubled"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,(`shop`.`orders`.`amount` * 2) AS `doubled` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5.00)","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT b.status, b.doubled FROM big_orders b
< raw
| {"columns":[{"name":"status","schema":"shop","table":"b","orgTable":"big_orders","orgName":"status"},{"name":"doubled","table":"b","orgTable":"big_orders","orgName":"doubled"}],"resolved":"/* select#1 */ select `shop`.`orders`.`status` AS `status`,(`shop`.`orders`.`amount` * 2) AS `doubled` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5.00)","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT * FROM big_orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"big_orders","orgTable":"big_orders","orgName":"id"},{"name":"doubled","table":"big_orders","orgTable":"big_orders","orgName":"doubled"},{"name":"status","schema":"shop","table":"big_orders","orgTable":"big_orders","orgName":"status"},{"name":"customer_id","schema":"shop","table":"big_orders","orgTable":"big_orders","orgName":"customer_id"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,(`shop`.`orders`.`amount` * 2) AS `doubled`,`shop`.`orders`.`status` AS `status`,`shop`.`orders`.`customer_id` AS `customer_id` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5.00)","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT customer_id, total, n FROM customer_totals
< raw
| {"columns":[{"name":"customer_id","schema":"shop","table":"customer_totals","orgTable":"customer_totals","orgName":"customer_id"},{"name":"total","schema":"shop","table":"customer_totals","orgTable":"customer_totals","orgName":"total"},{"name":"n","schema":"shop","table":"customer_totals","orgTable":"customer_totals","orgName":"n"}],"resolved":"/* select#1 */ select `shop`.`customer_totals`.`customer_id` AS `customer_id`,`shop`.`customer_totals`.`total` AS `total`,`shop`.`customer_totals`.`n` AS `n` from `shop`.`customer_totals`","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT * FROM order_names
< raw
| {"columns":[{"name":"id","schema":"shop","table":"order_names","orgTable":"order_names","orgName":"id"},{"name":"doubled","table":"order_names","orgTable":"order_names","orgName":"doubled"},{"name":"name","schema":"shop","table":"order_names","orgTable":"order_names","orgName":"name"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,(`shop`.`orders`.`amount` * 2) AS `doubled`,`c`.`name` AS `name` from `shop`.`orders` join `shop`.`customers` `c` where ((`c`.`id` = `shop`.`orders`.`customer_id`) and (`shop`.`orders`.`amount` \u003e 5.00))","tables":["shop.customers","shop.orders"],"readsView":true}
> raw
| span shop
| SELECT o.name, c.region FROM order_names o JOIN customers c ON c.name = o.name
< raw
| {"columns":[{"name":"name","schema":"shop","table":"o","orgTable":"order_names","orgName":"name"},{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"}],"resolved":"/* select#1 */ select `c`.`name` AS `name`,`c`.`region` AS `region` from `shop`.`orders` join `shop`.`customers` `c` join `shop`.`customers` `c` where ((`c`.`id` = `shop`.`orders`.`customer_id`) and (`c`.`name` = `c`.`name`) and (`shop`.`orders`.`amount` \u003e 5.00))","tables":["shop.customers","shop.orders"],"readsView":true}
> raw
| span shop
| SELECT a, b FROM renamed
< raw
| {"columns":[{"name":"a","schema":"shop","table":"renamed","orgTable":"renamed","orgName":"a"},{"name":"b","schema":"shop","table":"renamed","orgTable":"renamed","orgName":"b"}],"resolved":"/* select#1 */ select `shop`.`customers`.`id` AS `a`,`shop`.`customers`.`name` AS `b` from `shop`.`customers`","tables":["shop.customers"],"readsView":true}
> raw
| span shop
| SELECT id FROM all_ids
< raw
| {"columns":[{"name":"id","schema":"shop","table":"all_ids","orgTable":"all_ids","orgName":"id"}],"resolved":"/* select#1 */ select `shop`.`all_ids`.`id` AS `id` from `shop`.`all_ids`","tables":["shop.customers","shop.orders"],"readsView":true}
> raw
| span shop
| SELECT * FROM staff_pay
< raw
| {"columns":[{"name":"id","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"id"},{"name":"salary","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"salary"},{"name":"dept","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"dept"}],"resolved":"/* select#1 */ select `s`.`id` AS `id`,`s`.`salary` AS `salary`,`d`.`name` AS `dept` from `hr`.`staff` `s` join `hr`.`depts` `d` where (`s`.`dept_id` = `d`.`id`)","tables":["hr.depts","hr.staff"],"readsView":true}
> raw
| span shop
| SELECT name FROM hr.rich
< raw
| {"columns":[{"name":"name","schema":"hr","table":"rich","orgTable":"rich","orgName":"name"}],"resolved":"/* select#1 */ select `hr`.`staff`.`name` AS `name` from `hr`.`staff` where (`hr`.`staff`.`salary` \u003e 120)","tables":["hr.staff"],"readsView":true}
> raw
| span shop
| SELECT VipName FROM hr.`Rich_Names`
< raw
| {"columns":[{"name":"VipName","schema":"hr","table":"Rich_Names","orgTable":"Rich_Names","orgName":"VipName"}],"resolved":"/* select#1 */ select `hr`.`staff`.`name` AS `VipName` from `hr`.`staff` where (`hr`.`staff`.`salary` \u003e 120)","tables":["hr.staff"],"readsView":true}
> raw
| span shop
| SELECT b.id, t.total FROM big_orders b JOIN customer_totals t ON t.customer_id = b.customer_id
< raw
| {"columns":[{"name":"id","schema":"shop","table":"b","orgTable":"big_orders","orgName":"id"},{"name":"total","schema":"shop","table":"t","orgTable":"customer_totals","orgName":"total"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,`shop`.`t`.`total` AS `total` from `shop`.`orders` join `shop`.`customer_totals` `t` where ((`shop`.`t`.`customer_id` = `shop`.`orders`.`customer_id`) and (`shop`.`orders`.`amount` \u003e 5.00))","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT d.doubled FROM (SELECT doubled FROM big_orders) d
< raw
| {"columns":[{"name":"doubled","table":"d","orgName":"doubled"}],"resolved":"/* select#1 */ select (`shop`.`orders`.`amount` * 2) AS `doubled` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5.00)","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| WITH v AS (SELECT * FROM big_orders) SELECT doubled FROM v
< raw
| {"columns":[{"name":"doubled","table":"v","orgName":"doubled"}],"resolved":"/* select#1 */ select (`shop`.`orders`.`amount` * 2) AS `doubled` from `shop`.`orders` where (`shop`.`orders`.`amount` \u003e 5.00)","tables":["shop.orders"],"readsView":true}
> raw
| span shop
| SELECT id, row_number() OVER (ORDER BY amount) AS rn FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"rn"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,row_number() OVER (ORDER BY `shop`.`orders`.`amount` )  AS `rn` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id, sum(amount) OVER (PARTITION BY customer_id) AS running FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"running"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,sum(`shop`.`orders`.`amount`) OVER (PARTITION BY `shop`.`orders`.`customer_id` )  AS `running` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT id, rank() OVER w AS r FROM orders WINDOW w AS (PARTITION BY status ORDER BY amount)
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"r"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,rank() OVER `w` AS `r` from `shop`.`orders` window `w` AS (PARTITION BY `shop`.`orders`.`status` ORDER BY `shop`.`orders`.`amount` ) ","tables":["shop.orders"]}
> raw
| span shop
| SELECT id, lag(amount) OVER (ORDER BY id) AS prev FROM orders
< raw
| {"columns":[{"name":"id","schema":"shop","table":"orders","orgTable":"orders","orgName":"id"},{"name":"prev"}],"resolved":"/* select#1 */ select `shop`.`orders`.`id` AS `id`,lag(`shop`.`orders`.`amount`) OVER (ORDER BY `shop`.`orders`.`id` )  AS `prev` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT customer_id, sum(amount), count(*) FROM orders GROUP BY customer_id
< raw
| {"columns":[{"name":"customer_id","schema":"shop","table":"orders","orgTable":"orders","orgName":"customer_id"},{"name":"sum(amount)"},{"name":"count(*)"}],"resolved":"/* select#1 */ select `shop`.`orders`.`customer_id` AS `customer_id`,sum(`shop`.`orders`.`amount`) AS `sum(amount)`,count(0) AS `count(*)` from `shop`.`orders` group by `shop`.`orders`.`customer_id`","tables":["shop.orders"]}
> raw
| span shop
| SELECT status, avg(amount) AS a FROM orders GROUP BY status HAVING count(*) > 1
< raw
| {"columns":[{"name":"status","schema":"shop","table":"orders","orgTable":"orders","orgName":"status"},{"name":"a"}],"resolved":"/* select#1 */ select `shop`.`orders`.`status` AS `status`,avg(`shop`.`orders`.`amount`) AS `a` from `shop`.`orders` group by `shop`.`orders`.`status` having (count(0) \u003e 1)","tables":["shop.orders"]}
> raw
| span shop
| SELECT region, group_concat(name ORDER BY name) AS names FROM customers GROUP BY region
< raw
| {"columns":[{"name":"region","schema":"shop","table":"customers","orgTable":"customers","orgName":"region"},{"name":"names"}],"resolved":"/* select#1 */ select `shop`.`customers`.`region` AS `region`,group_concat(`shop`.`customers`.`name` order by `shop`.`customers`.`name` ASC separator ',') AS `names` from `shop`.`customers` group by `shop`.`customers`.`region`","tables":["shop.customers"]}
> raw
| span shop
| SELECT max(amount) FROM orders WHERE status = 'open'
< raw
| {"columns":[{"name":"max(amount)"}],"resolved":"/* select#1 */ select max(`shop`.`orders`.`amount`) AS `max(amount)` from `shop`.`orders` where (`shop`.`orders`.`status` = 'open')","tables":["shop.orders"]}
> raw
| span shop
| SELECT count(DISTINCT customer_id) AS buyers FROM orders
< raw
| {"columns":[{"name":"buyers"}],"resolved":"/* select#1 */ select count(distinct `shop`.`orders`.`customer_id`) AS `buyers` from `shop`.`orders`","tables":["shop.orders"]}
> raw
| span shop
| SELECT c.region, sum(o.amount) FROM customers c JOIN orders o ON o.customer_id = c.id GROUP BY c.region
< raw
| {"columns":[{"name":"region","schema":"shop","table":"c","orgTable":"customers","orgName":"region"},{"name":"sum(o.amount)"}],"resolved":"/* select#1 */ select `c`.`region` AS `region`,sum(`o`.`amount`) AS `sum(o.amount)` from `shop`.`customers` `c` join `shop`.`orders` `o` where (`c`.`id` = `o`.`customer_id`) group by `c`.`region`","tables":["shop.customers","shop.orders"]}
> raw
| span shop
| SELECT customer_id, sum(amount) FROM orders GROUP BY customer_id WITH ROLLUP
< raw
| {"columns":[{"name":"customer_id"},{"name":"sum(amount)"}],"resolved":"/* select#1 */ select rollup_group_item(`shop`.`orders`.`customer_id`,0) AS `customer_id`,rollup_sum_switcher(sum(`shop`.`orders`.`amount`)) AS `sum(amount)` from `shop`.`orders` group by `shop`.`orders`.`customer_id` with rollup","tables":["shop.orders"]}
> raw
| span shop
| SELECT nope FROM orders
< raw
| {"error":"1054"}
> raw
| span shop
| SELECT id FROM no_such_table
< raw
| {"error":"1146"}
> raw
| span shop
| SELECT id FROM orders JOIN customers ON customers.id = orders.customer_id
< raw
| {"error":"1052"}
> raw
| span hr
| SELECT name, salary FROM staff
< raw
| {"columns":[{"name":"name","schema":"hr","table":"staff","orgTable":"staff","orgName":"name"},{"name":"salary","schema":"hr","table":"staff","orgTable":"staff","orgName":"salary"}],"resolved":"/* select#1 */ select `hr`.`staff`.`name` AS `name`,`hr`.`staff`.`salary` AS `salary` from `hr`.`staff`","tables":["hr.staff"]}
> raw
| span hr
| SELECT s.name, d.name AS dept FROM staff s JOIN depts d ON d.id = s.dept_id
< raw
| {"columns":[{"name":"name","schema":"hr","table":"s","orgTable":"staff","orgName":"name"},{"name":"dept","schema":"hr","table":"d","orgTable":"depts","orgName":"name"}],"resolved":"/* select#1 */ select `s`.`name` AS `name`,`d`.`name` AS `dept` from `hr`.`staff` `s` join `hr`.`depts` `d` where (`s`.`dept_id` = `d`.`id`)","tables":["hr.depts","hr.staff"]}
> raw
| span hr
| SELECT o.amount FROM shop.orders o
< raw
| {"columns":[{"name":"amount","schema":"shop","table":"o","orgTable":"orders","orgName":"amount"}],"resolved":"/* select#1 */ select `o`.`amount` AS `amount` from `shop`.`orders` `o`","tables":["shop.orders"]}
> raw
| span hr
| SELECT * FROM rich
< raw
| {"columns":[{"name":"name","schema":"hr","table":"rich","orgTable":"rich","orgName":"name"},{"name":"salary","schema":"hr","table":"rich","orgTable":"rich","orgName":"salary"}],"resolved":"/* select#1 */ select `hr`.`staff`.`name` AS `name`,`hr`.`staff`.`salary` AS `salary` from `hr`.`staff` where (`hr`.`staff`.`salary` \u003e 120)","tables":["hr.staff"],"readsView":true}
> raw
| span hr
| SELECT * FROM shop.staff_pay
< raw
| {"columns":[{"name":"id","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"id"},{"name":"salary","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"salary"},{"name":"dept","schema":"shop","table":"staff_pay","orgTable":"staff_pay","orgName":"dept"}],"resolved":"/* select#1 */ select `s`.`id` AS `id`,`s`.`salary` AS `salary`,`d`.`name` AS `dept` from `hr`.`staff` `s` join `hr`.`depts` `d` where (`s`.`dept_id` = `d`.`id`)","tables":["hr.depts","hr.staff"],"readsView":true}
> raw
| span hr
| SELECT name FROM staff UNION SELECT name FROM shop.customers
< raw
| {"columns":[{"name":"name"}],"resolved":"/* select#1 */ select `hr`.`staff`.`name` AS `name` from `hr`.`staff` union /* select#2 */ select `shop`.`customers`.`name` AS `name` from `shop`.`customers`","tables":["hr.staff","shop.customers"]}
> raw
| fixture
| CREATE DATABASE inv;
| CREATE TABLE inv.i1 (k VARCHAR(10), a VARCHAR(10) INVISIBLE, b VARCHAR(10));
| CREATE TABLE inv.i2 (k VARCHAR(10) INVISIBLE, a VARCHAR(10), c VARCHAR(10));
| CREATE TABLE inv.i3 (k VARCHAR(10) INVISIBLE, a VARCHAR(10) INVISIBLE, d VARCHAR(10));
| CREATE TABLE inv.i4 (k VARCHAR(10), a VARCHAR(10), e VARCHAR(10));
| CREATE TABLE inv.i5 (k VARCHAR(10), b VARCHAR(10));
| CREATE TABLE inv.i6 (a VARCHAR(10), g VARCHAR(10));
| CREATE TABLE inv.i7 (h VARCHAR(10));
| INSERT INTO inv.i1 (k, a, b) VALUES ('p', 'q', 'r'), ('s', 't', 'u');
| INSERT INTO inv.i2 (k, a, c) VALUES ('p', 'q', 'r'), ('s', 't', 'u');
| INSERT INTO inv.i3 (k, a, d) VALUES ('p', 'q', 'r'), ('s', 't', 'u');
| INSERT INTO inv.i4 (k, a, e) VALUES ('p', 'q', 'r'), ('s', 't', 'u');
| INSERT INTO inv.i5 (k, b) VALUES ('p', 'r'), ('s', 'u');
| INSERT INTO inv.i6 (a, g) VALUES ('q', 'r'), ('t', 'u');
| INSERT INTO inv.i7 (h) VALUES ('r'), ('u');
| CREATE VIEW inv.starred AS SELECT * FROM inv.i1;
| CREATE VIEW inv.named AS SELECT a, b FROM inv.i1;
< raw
| {"databases":[{"name":"inv","tables":[{"name":"i1","columns":["k","a","b"],"invisible":["a"]},{"name":"i2","columns":["k","a","c"],"invisible":["k"]},{"name":"i3","columns":["k","a","d"],"invisible":["k","a"]},{"name":"i4","columns":["k","a","e"]},{"name":"i5","columns":["k","b"]},{"name":"i6","columns":["a","g"]},{"name":"i7","columns":["h"]}],"views":[{"name":"named","columns":["a","b"],"definition":"select `inv`.`i1`.`a` AS `a`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`"},{"name":"starred","columns":["k","b"],"definition":"select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`"}]}]}
> raw
| span inv
| SELECT * FROM i1
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| TABLE i1
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| SELECT a FROM i1
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i1","orgTable":"i1","orgName":"a"}],"resolved":"/* select#1 */ select `inv`.`i1`.`a` AS `a` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| SELECT x.*, x.a FROM i1 x
< raw
| {"columns":[{"name":"k","schema":"inv","table":"x","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"x","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"x","orgTable":"i1","orgName":"a"}],"resolved":"/* select#1 */ select `x`.`k` AS `k`,`x`.`b` AS `b`,`x`.`a` AS `a` from `inv`.`i1` `x`","tables":["inv.i1"]}
> raw
| span inv
| SELECT inv.i1.* FROM i1
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| SELECT b FROM i1 WHERE a = 'q' ORDER BY a
< raw
| {"columns":[{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`b` AS `b` from `inv`.`i1` where (`inv`.`i1`.`a` = 'q') order by `inv`.`i1`.`a`","tables":["inv.i1"]}
> raw
| span inv
| SELECT * FROM i1, i3
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i3`.`d` AS `d` from `inv`.`i1` join `inv`.`i3`","tables":["inv.i1","inv.i3"]}
> raw
| span inv
| SELECT * FROM i1 JOIN i2 ON i1.k = i2.k AND i1.a = i2.a
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c` from `inv`.`i1` join `inv`.`i2` where ((`inv`.`i2`.`a` = `inv`.`i1`.`a`) and (`inv`.`i2`.`k` = `inv`.`i1`.`k`))","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM i1 JOIN i2 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c` from `inv`.`i1` join `inv`.`i2` where (`inv`.`i2`.`k` = `inv`.`i1`.`k`)","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT i2.* FROM i1 JOIN i2 USING (k)
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"}],"resolved":"/* select#1 */ select `inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c` from `inv`.`i1` join `inv`.`i2` where (`inv`.`i2`.`k` = `inv`.`i1`.`k`)","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM i2 JOIN i1 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i1`.`b` AS `b` from `inv`.`i2` join `inv`.`i1` where (`inv`.`i1`.`k` = `inv`.`i2`.`k`)","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT k FROM i2 JOIN i3 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k` from `inv`.`i2` join `inv`.`i3` where (`inv`.`i3`.`k` = `inv`.`i2`.`k`)","tables":["inv.i2","inv.i3"]}
> raw
| span inv
| SELECT * FROM i2 JOIN i3 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d` from `inv`.`i2` join `inv`.`i3` where (`inv`.`i3`.`k` = `inv`.`i2`.`k`)","tables":["inv.i2","inv.i3"]}
> raw
| span inv
| SELECT * FROM i2 JOIN i3 USING (k, a)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d` from `inv`.`i2` join `inv`.`i3` where ((`inv`.`i3`.`a` = `inv`.`i2`.`a`) and (`inv`.`i3`.`k` = `inv`.`i2`.`k`))","tables":["inv.i2","inv.i3"]}
> raw
| span inv
| SELECT * FROM i1 LEFT JOIN i2 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c` from `inv`.`i1` left join `inv`.`i2` on((`inv`.`i2`.`k` = `inv`.`i1`.`k`)) where true","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM i1 RIGHT JOIN i2 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i1`.`b` AS `b` from `inv`.`i2` left join `inv`.`i1` on((`inv`.`i1`.`k` = `inv`.`i2`.`k`)) where true","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM i1 NATURAL JOIN i2
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c` from `inv`.`i1` join `inv`.`i2`","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM i1 NATURAL JOIN i4
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e` from `inv`.`i1` join `inv`.`i4` where (`inv`.`i4`.`k` = `inv`.`i1`.`k`)","tables":["inv.i1","inv.i4"]}
> raw
| span inv
| SELECT a FROM i1 NATURAL JOIN i4
< raw
| {"error":"1052"}
> raw
| span inv
| SELECT i1.a, i4.a FROM i1 NATURAL JOIN i4
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i1","orgTable":"i1","orgName":"a"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"}],"resolved":"/* select#1 */ select `inv`.`i1`.`a` AS `a`,`inv`.`i4`.`a` AS `a` from `inv`.`i1` join `inv`.`i4` where (`inv`.`i4`.`k` = `inv`.`i1`.`k`)","tables":["inv.i1","inv.i4"]}
> raw
| span inv
| SELECT * FROM i1 NATURAL RIGHT JOIN i4
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i1`.`b` AS `b` from `inv`.`i4` left join `inv`.`i1` on((`inv`.`i1`.`k` = `inv`.`i4`.`k`)) where true","tables":["inv.i1","inv.i4"]}
> raw
| span inv
| SELECT * FROM i3 NATURAL JOIN i4
< raw
| {"columns":[{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"}],"resolved":"/* select#1 */ select `inv`.`i3`.`d` AS `d`,`inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e` from `inv`.`i3` join `inv`.`i4`","tables":["inv.i3","inv.i4"]}
> raw
| span inv
| SELECT * FROM i3 NATURAL RIGHT JOIN i1
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i3`.`d` AS `d` from `inv`.`i1` left join `inv`.`i3` on(true) where true","tables":["inv.i1","inv.i3"]}
> raw
| span inv
| SELECT * FROM i1 NATURAL RIGHT JOIN i7
< raw
| {"columns":[{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i7`.`h` AS `h`,`inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i7` left join `inv`.`i1` on(true) where true","tables":["inv.i1","inv.i7"]}
> raw
| span inv
| SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i4
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"}],"resolved":"/* select#1 */ select `inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d`,`inv`.`i4`.`k` AS `k`,`inv`.`i4`.`e` AS `e` from `inv`.`i2` join `inv`.`i3` join `inv`.`i4` where ((`inv`.`i3`.`k` = `inv`.`i2`.`k`) and (`inv`.`i4`.`a` = `inv`.`i2`.`a`))","tables":["inv.i2","inv.i3","inv.i4"]}
> raw
| span inv
| SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i7
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"}],"resolved":"/* select#1 */ select `inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d`,`inv`.`i7`.`h` AS `h` from `inv`.`i2` join `inv`.`i3` join `inv`.`i7` where (`inv`.`i3`.`k` = `inv`.`i2`.`k`)","tables":["inv.i2","inv.i3","inv.i7"]}
> raw
| span inv
| SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i5 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d`,`inv`.`i5`.`b` AS `b` from `inv`.`i2` join `inv`.`i3` join `inv`.`i5` where ((`inv`.`i3`.`k` = `inv`.`i2`.`k`) and (`inv`.`i5`.`k` = `inv`.`i2`.`k`))","tables":["inv.i2","inv.i3","inv.i5"]}
> raw
| span inv
| SELECT * FROM (i2 JOIN i1 USING (k)) NATURAL JOIN i5
< raw
| {"columns":[{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"k","schema":"inv","table":"i5","orgTable":"i5","orgName":"k"}],"resolved":"/* select#1 */ select `inv`.`i1`.`b` AS `b`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i5`.`k` AS `k` from `inv`.`i2` join `inv`.`i1` join `inv`.`i5` where ((`inv`.`i1`.`k` = `inv`.`i2`.`k`) and (`inv`.`i5`.`b` = `inv`.`i1`.`b`))","tables":["inv.i1","inv.i2","inv.i5"]}
> raw
| span inv
| SELECT * FROM (i1 JOIN i2 ON i1.k = i2.k) NATURAL JOIN i6
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"k","schema":"inv","table":"i1","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"g","schema":"inv","table":"i6","orgTable":"i6","orgName":"g"}],"resolved":"/* select#1 */ select `inv`.`i2`.`a` AS `a`,`inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b`,`inv`.`i2`.`c` AS `c`,`inv`.`i6`.`g` AS `g` from `inv`.`i1` join `inv`.`i2` join `inv`.`i6` where ((`inv`.`i2`.`k` = `inv`.`i1`.`k`) and (`inv`.`i6`.`a` = `inv`.`i2`.`a`))","tables":["inv.i1","inv.i2","inv.i6"]}
> raw
| span inv
| SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d`,`inv`.`i7`.`h` AS `h` from `inv`.`i2` join `inv`.`i3` join `inv`.`i7` where ((`inv`.`i3`.`k` = `inv`.`i2`.`k`) and (`inv`.`i7`.`h` = `inv`.`i2`.`c`))","tables":["inv.i2","inv.i3","inv.i7"]}
> raw
| span inv
| SELECT * FROM i2 JOIN i3 USING (k), i7
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i2","orgTable":"i2","orgName":"k"},{"name":"a","schema":"inv","table":"i2","orgTable":"i2","orgName":"a"},{"name":"c","schema":"inv","table":"i2","orgTable":"i2","orgName":"c"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"}],"resolved":"/* select#1 */ select `inv`.`i2`.`k` AS `k`,`inv`.`i2`.`a` AS `a`,`inv`.`i2`.`c` AS `c`,`inv`.`i3`.`d` AS `d`,`inv`.`i7`.`h` AS `h` from `inv`.`i2` join `inv`.`i3` join `inv`.`i7` where (`inv`.`i3`.`k` = `inv`.`i2`.`k`)","tables":["inv.i2","inv.i3","inv.i7"]}
> raw
| span inv
| SELECT * FROM (SELECT * FROM i1) d
< raw
| {"columns":[{"name":"k","schema":"inv","table":"d","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"d","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)
< raw
| {"columns":[{"name":"a","schema":"inv","table":"d","orgTable":"i1","orgName":"a"},{"name":"b","schema":"inv","table":"d","orgTable":"i1","orgName":"b"},{"name":"d","schema":"inv","table":"i3","orgTable":"i3","orgName":"d"}],"resolved":"/* select#1 */ select `inv`.`i1`.`a` AS `a`,`inv`.`i1`.`b` AS `b`,`inv`.`i3`.`d` AS `d` from `inv`.`i1` join `inv`.`i3` where (`inv`.`i3`.`a` = `inv`.`i1`.`a`)","tables":["inv.i1","inv.i3"]}
> raw
| span inv
| WITH x AS (SELECT * FROM i1) SELECT * FROM x
< raw
| {"columns":[{"name":"k","schema":"inv","table":"x","orgTable":"i1","orgName":"k"},{"name":"b","schema":"inv","table":"x","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| WITH x AS (SELECT a, b FROM i1) SELECT * FROM x
< raw
| {"columns":[{"name":"a","schema":"inv","table":"x","orgTable":"i1","orgName":"a"},{"name":"b","schema":"inv","table":"x","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`a` AS `a`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"]}
> raw
| span inv
| SELECT * FROM i1 UNION SELECT c, a FROM i2
< raw
| {"columns":[{"name":"k"},{"name":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1` union /* select#2 */ select `inv`.`i2`.`c` AS `c`,`inv`.`i2`.`a` AS `a` from `inv`.`i2`","tables":["inv.i1","inv.i2"]}
> raw
| span inv
| SELECT * FROM starred
< raw
| {"columns":[{"name":"k","schema":"inv","table":"starred","orgTable":"starred","orgName":"k"},{"name":"b","schema":"inv","table":"starred","orgTable":"starred","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`k` AS `k`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"],"readsView":true}
> raw
| span inv
| SELECT * FROM named
< raw
| {"columns":[{"name":"a","schema":"inv","table":"named","orgTable":"named","orgName":"a"},{"name":"b","schema":"inv","table":"named","orgTable":"named","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i1`.`a` AS `a`,`inv`.`i1`.`b` AS `b` from `inv`.`i1`","tables":["inv.i1"],"readsView":true}
> raw
| span inv
| SELECT * FROM i4 JOIN (i7 RIGHT JOIN i5 ON 1 = 1) USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM (i7 RIGHT JOIN i5 ON 1 = 1) JOIN i4 USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i5","orgTable":"i5","orgName":"k"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"}],"resolved":"/* select#1 */ select `inv`.`i5`.`k` AS `k`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e` from `inv`.`i5` left join `inv`.`i7` on(true) join `inv`.`i4` where (`inv`.`i4`.`k` = `inv`.`i5`.`k`)","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 NATURAL JOIN (i7 RIGHT JOIN i5 ON 1 = 1)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 NATURAL RIGHT JOIN (i7 RIGHT JOIN i5 ON 1 = 1)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i5","orgTable":"i5","orgName":"k"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"}],"resolved":"/* select#1 */ select `inv`.`i5`.`k` AS `k`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e` from `inv`.`i5` left join `inv`.`i7` on(true) left join `inv`.`i4` on((`inv`.`i4`.`k` = `inv`.`i5`.`k`)) where true","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 LEFT JOIN (i7 LEFT JOIN i5 ON 1 = 1) USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i7`.`h` AS `h`,`inv`.`i5`.`b` AS `b` from `inv`.`i4` left join (`inv`.`i7` join `inv`.`i5`) on(((`inv`.`i5`.`k` = `inv`.`i4`.`k`))) where true","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 JOIN ((i7 RIGHT JOIN i5 ON 1 = 1) JOIN i6 ON 1 = 1) USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"a","schema":"inv","table":"i6","orgTable":"i6","orgName":"a"},{"name":"g","schema":"inv","table":"i6","orgTable":"i6","orgName":"g"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h`,`inv`.`i6`.`a` AS `a`,`inv`.`i6`.`g` AS `g` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) join `inv`.`i6` where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i6","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 JOIN (i6 RIGHT JOIN (i7 RIGHT JOIN i5 ON 1 = 1) ON 1 = 1) USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"a","schema":"inv","table":"i6","orgTable":"i6","orgName":"a"},{"name":"g","schema":"inv","table":"i6","orgTable":"i6","orgName":"g"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i5`.`b` AS `b`,`inv`.`i7`.`h` AS `h`,`inv`.`i6`.`a` AS `a`,`inv`.`i6`.`g` AS `g` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) left join `inv`.`i6` on(true) where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i6","inv.i7"]}
> raw
| span inv
| SELECT * FROM i7 RIGHT JOIN (i4 JOIN i5 USING (k)) ON 1 = 1
< raw
| {"columns":[{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i7`.`h` AS `h`,`inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i5`.`b` AS `b` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM (i7 RIGHT JOIN i5 ON 1 = 1) JOIN i6 ON 1 = 1
< raw
| {"columns":[{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"k","schema":"inv","table":"i5","orgTable":"i5","orgName":"k"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"},{"name":"a","schema":"inv","table":"i6","orgTable":"i6","orgName":"a"},{"name":"g","schema":"inv","table":"i6","orgTable":"i6","orgName":"g"}],"resolved":"/* select#1 */ select `inv`.`i7`.`h` AS `h`,`inv`.`i5`.`k` AS `k`,`inv`.`i5`.`b` AS `b`,`inv`.`i6`.`a` AS `a`,`inv`.`i6`.`g` AS `g` from `inv`.`i5` left join `inv`.`i7` on(true) join `inv`.`i6` where true","tables":["inv.i5","inv.i6","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 JOIN (SELECT * FROM i7 RIGHT JOIN i5 ON 1 = 1) d USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"h","schema":"inv","table":"d","orgTable":"i7","orgName":"h"},{"name":"b","schema":"inv","table":"d","orgTable":"i5","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i7`.`h` AS `h`,`inv`.`i5`.`b` AS `b` from `inv`.`i4` join `inv`.`i5` left join `inv`.`i7` on(true) where (`inv`.`i5`.`k` = `inv`.`i4`.`k`)","tables":["inv.i4","inv.i5","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 JOIN i6 USING (a), i7 RIGHT JOIN i5 ON 1 = 1
< raw
| {"columns":[{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"g","schema":"inv","table":"i6","orgTable":"i6","orgName":"g"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"k","schema":"inv","table":"i5","orgTable":"i5","orgName":"k"},{"name":"b","schema":"inv","table":"i5","orgTable":"i5","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i4`.`a` AS `a`,`inv`.`i4`.`k` AS `k`,`inv`.`i4`.`e` AS `e`,`inv`.`i6`.`g` AS `g`,`inv`.`i7`.`h` AS `h`,`inv`.`i5`.`k` AS `k`,`inv`.`i5`.`b` AS `b` from `inv`.`i4` join `inv`.`i6` join `inv`.`i5` left join `inv`.`i7` on(true) where (`inv`.`i6`.`a` = `inv`.`i4`.`a`)","tables":["inv.i4","inv.i5","inv.i6","inv.i7"]}
> raw
| span inv
| SELECT * FROM i4 JOIN (i1 RIGHT JOIN i7 ON 1 = 1) USING (k)
< raw
| {"columns":[{"name":"k","schema":"inv","table":"i4","orgTable":"i4","orgName":"k"},{"name":"a","schema":"inv","table":"i4","orgTable":"i4","orgName":"a"},{"name":"e","schema":"inv","table":"i4","orgTable":"i4","orgName":"e"},{"name":"h","schema":"inv","table":"i7","orgTable":"i7","orgName":"h"},{"name":"b","schema":"inv","table":"i1","orgTable":"i1","orgName":"b"}],"resolved":"/* select#1 */ select `inv`.`i4`.`k` AS `k`,`inv`.`i4`.`a` AS `a`,`inv`.`i4`.`e` AS `e`,`inv`.`i7`.`h` AS `h`,`inv`.`i1`.`b` AS `b` from `inv`.`i4` join `inv`.`i7` join `inv`.`i1` where (`inv`.`i1`.`k` = `inv`.`i4`.`k`)","tables":["inv.i1","inv.i4","inv.i7"]}
