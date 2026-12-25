-- The fixture's databases: rel holds the objects the cases change, other
-- what they reach across a database for, and db_latin1 a database whose
-- default character set is another. Every case runs on a server that holds
-- only these, built again before the case. rel and other name their character
-- set, since a server's own default is latin1 before 11.6 and utf8mb4 after.
CREATE DATABASE rel CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
CREATE DATABASE other CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
CREATE DATABASE db_latin1 CHARACTER SET latin1 COLLATE latin1_swedish_ci;
