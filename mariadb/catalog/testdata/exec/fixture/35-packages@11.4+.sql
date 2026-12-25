-- pkg_plain: a package.
CREATE PACKAGE rel.pkg_plain
  FUNCTION f() RETURNS INT;
  PROCEDURE p(x INT);
END;
