BEGIN
DROP SCHEMA IF EXISTS omni_span CASCADE;
DROP SCHEMA IF EXISTS omni_span_hr CASCADE;
CREATE SCHEMA omni_span;
CREATE SCHEMA omni_span_hr;
CREATE TABLE omni_span.orders (id INT, customer_id INT, status STRING, amount DECIMAL(10,2), placed_at DATE);
CREATE TABLE omni_span.customers (id INT, name STRING, email STRING, region STRING);
CREATE TABLE omni_span.nested (id INT, tags ARRAY<STRING>, attrs MAP<STRING, STRING>, address STRUCT<city: STRING, zip: STRUCT<code: INT, plus4: INT>>, items ARRAY<STRUCT<sku: STRING, qty: INT>>, doc STRING, raw VARIANT);
CREATE TABLE omni_span.spans (id INT, started TIMESTAMP, ended TIMESTAMP, load DOUBLE);
CREATE TABLE omni_span.`odd-name` (`a-b` INT, `C.d` STRING, `select` INT) TBLPROPERTIES ('delta.columnMapping.mode' = 'name');
CREATE TABLE omni_span_hr.employees (id INT, name STRING, salary DECIMAL(10,2), manager_id INT);
CREATE VIEW omni_span.order_totals AS SELECT customer_id, sum(amount) AS total FROM omni_span.orders GROUP BY customer_id;
CREATE VIEW omni_span.big_customers (cid, label) AS SELECT c.id, concat(c.name, '!') FROM omni_span.customers c JOIN omni_span.order_totals t ON c.id = t.customer_id WHERE t.total > 100;
CREATE VIEW omni_span.staff AS SELECT * FROM omni_span_hr.employees;
CREATE FUNCTION omni_span.mask_name(n STRING) RETURNS STRING RETURN concat(left(n, 1), '***');
CREATE FUNCTION omni_span.top_salary() RETURNS DECIMAL(10,2) RETURN (SELECT max(salary) FROM workspace.omni_span_hr.employees);
CREATE FUNCTION omni_span.orders_over(floor DECIMAL(10,2)) RETURNS TABLE (order_id INT, total DECIMAL(10,2)) RETURN SELECT id, amount FROM workspace.omni_span.orders WHERE amount > floor;
CREATE FUNCTION omni_span.amount_of(id INT, floor INT DEFAULT 0) RETURNS DECIMAL(10,2) RETURN (SELECT max(amount) FROM workspace.omni_span.orders WHERE orders.id = amount_of.id AND amount > floor);
CREATE FUNCTION omni_span.shout(n STRING) RETURNS STRING RETURN upper(workspace.omni_span.mask_name(n));
CREATE FUNCTION omni_span.staff_of(boss INT) RETURNS TABLE (id INT, who STRING, boss INT) RETURN SELECT id, name, boss FROM workspace.omni_span_hr.employees WHERE manager_id = boss;
END
