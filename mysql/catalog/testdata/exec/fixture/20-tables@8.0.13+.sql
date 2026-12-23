-- t_fidx: a functional index (8.0.13), an invisible one and a descending
-- one (8.0).
CREATE TABLE rel.t_fidx (a INT, b INT, c VARCHAR(20), KEY k_expr ((a + b)), KEY k_inv (b) INVISIBLE, KEY k_desc (a DESC, c));
INSERT INTO rel.t_fidx VALUES (1, 10, 'x'), (2, 20, 'y');
