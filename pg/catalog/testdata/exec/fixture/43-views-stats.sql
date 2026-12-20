-- Views and statistics: the views CREATE OR REPLACE VIEW replaces and WITH
-- CHECK OPTION is asked about, the view a created view's name collides
-- with, and the statistics object ALTER STATISTICS changes and CREATE
-- STATISTICS collides with. Every object here is built on this file's own
-- tables, so no existing object gains a dependent.

-- The base of this file's views: an integer, a text of the database's
-- collation, and texts of collations "C" and "POSIX", whose mix has no
-- collation.
CREATE TABLE rel.t_vs_base (a integer, b text, c text COLLATE "C", d text COLLATE "POSIX");

-- The view CREATE OR REPLACE VIEW replaces: columns a, b and c as
-- rel.t_vs_base has them.
CREATE VIEW rel.v_vs_replace AS SELECT a, b, c FROM rel.t_vs_base;

-- The view a created view's name collides with (swaps.tsv): columns a
-- integer and b text, which OR REPLACE keeps.
CREATE VIEW rel.v_vs_collision AS SELECT a, b FROM rel.t_vs_base;

-- A view that is automatically updatable, and one that is not (DISTINCT),
-- for the views WITH CHECK OPTION is written over.
CREATE VIEW rel.v_vs_updatable AS SELECT a, b FROM rel.t_vs_base WHERE a > 0;
CREATE VIEW rel.v_vs_readonly AS SELECT DISTINCT a, b FROM rel.t_vs_base;

-- The base of this file's statistics objects: a and b of types with a
-- default btree operator class, and p, a point, of a type without one.
CREATE TABLE rel.t_vs_stats (a integer, b text, c integer, p point);

-- The statistics object ALTER STATISTICS changes, which a created statistics
-- object's name collides with (swaps.tsv), and its namesake in shadow, which
-- name resolution finds first.
CREATE STATISTICS rel.st_vs_plain ON a, b FROM rel.t_vs_stats;
CREATE STATISTICS shadow.st_vs_plain ON a, c FROM rel.t_vs_stats;
