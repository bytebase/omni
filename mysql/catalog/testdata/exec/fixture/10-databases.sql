-- The fixture's databases: rel holds the objects the cases change, other
-- what they reach across a database for, and db_latin1 a database whose
-- default character set is not the server's. Every case runs on a server
-- that holds only these, built again before the case.
CREATE DATABASE rel;
CREATE DATABASE other;
CREATE DATABASE db_latin1 CHARACTER SET latin1 COLLATE latin1_swedish_ci;
