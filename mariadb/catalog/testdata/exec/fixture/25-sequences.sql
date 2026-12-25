-- Sequences, which are tables of one row to INFORMATION_SCHEMA and share
-- their names. s_plain has every option at its default, s_opts none.
CREATE SEQUENCE rel.s_plain;
CREATE SEQUENCE rel.s_opts START WITH 5 INCREMENT BY 2 MINVALUE 1 MAXVALUE 100 CACHE 10 CYCLE COMMENT = 'options';
CREATE SEQUENCE other.s_plain;
-- t_seq: a column whose default takes a sequence's next value.
CREATE SEQUENCE rel.s_used;
CREATE TABLE rel.t_seq (a INT DEFAULT NEXTVAL(rel.s_used), b INT, c VARCHAR(20));
INSERT INTO rel.t_seq (b, c) VALUES (10, 'x');
