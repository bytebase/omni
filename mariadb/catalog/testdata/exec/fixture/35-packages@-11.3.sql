-- pkg_plain: a package and its body, which releases before 11.4 write under
-- sql_mode=ORACLE alone.
SET SESSION sql_mode = 'ORACLE';
CREATE PACKAGE rel.pkg_plain AS
  FUNCTION f RETURN INT;
  PROCEDURE p(x INT);
END;
CREATE PACKAGE BODY rel.pkg_plain AS
  FUNCTION f RETURN INT AS BEGIN RETURN 1; END;
  PROCEDURE p(x INT) AS BEGIN SELECT x; END;
END;
SET SESSION sql_mode = DEFAULT;
