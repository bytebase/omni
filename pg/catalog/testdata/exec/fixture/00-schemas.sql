-- One schema per family, and schemas with one purpose each: shadow holds
-- objects named like the representatives, which name-resolution mutations
-- put earlier in search_path; nameres holds a table named like a catalog.
CREATE SCHEMA rel;
CREATE SCHEMA ty;
CREATE SCHEMA fn;
CREATE SCHEMA shadow;
CREATE SCHEMA nameres;
