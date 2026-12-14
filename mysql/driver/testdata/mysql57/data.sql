INSERT INTO accounts (id, email, bio, status, balance, coords, note) VALUES
	(1, 'a@example.com', 'first bio', 'open', 10, ST_GeomFromText('POINT(1 1)'), 'a'),
	(2, 'b@example.com', 'second bio', 'closed', 20, ST_GeomFromText('POINT(2 2)'), 'b'),
	(3, 'c@example.com', NULL, 'open', 30, ST_GeomFromText('POINT(3 3)'), NULL);

INSERT INTO orders (id, account_id, parent_order_id, total) VALUES (1, 1, NULL, 5), (2, 1, 1, 7), (3, 3, NULL, 9);

INSERT INTO legacy_latin (id, code, name, amount, d) VALUES (100, 'aa', 'x', 1, '2020-01-01'), (101, 'bb', 'y', 2, '2020-01-02'), (102, 'cc', NULL, 3, '2020-01-03');

INSERT INTO t_keyless VALUES (1, 1), (1, 1), (2, 2);

INSERT INTO `back``tick` VALUES (1, 1, 'a'), (2, 2, 'b');

INSERT INTO metrics_hash VALUES (1, 10), (2, 20), (3, 30);

INSERT INTO metrics_range VALUES (1, 1, 1), (2, 2, 2), (150, 1, 3);

INSERT INTO trig_t (id) VALUES (1), (2);
