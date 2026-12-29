-- t_vector: a VECTOR column and its index, which 11.7 adds.
CREATE TABLE rel.t_vector (a INT NOT NULL, b INT, c VARCHAR(20), v VECTOR(3) NOT NULL, PRIMARY KEY (a), VECTOR KEY k_v (v));
INSERT INTO rel.t_vector VALUES (1, 10, 'x', VEC_FromText('[1,2,3]')), (2, 20, 'y', VEC_FromText('[4,5,6]'));
ANALYZE TABLE rel.t_vector;
