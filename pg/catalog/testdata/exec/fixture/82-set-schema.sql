-- ALTER ... SET SCHEMA (cases/set_schema.tsv): the schema the cases move an
-- object of each kind into. It is empty: a case that needs an object of the
-- moved one's name there (a collision) creates it in its setup.
CREATE SCHEMA ssc_dest;
