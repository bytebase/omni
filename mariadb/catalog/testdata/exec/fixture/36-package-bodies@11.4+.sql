-- The body of pkg_plain, in a file of its own: omni reads a file whole, and
-- takes a package alone.
CREATE PACKAGE BODY rel.pkg_plain
  FUNCTION f() RETURNS INT RETURN 1;
  PROCEDURE p(x INT) SELECT x;
END;
