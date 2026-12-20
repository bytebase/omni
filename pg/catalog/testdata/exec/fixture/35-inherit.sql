-- The inheritance, typed table, trigger, rule and row security operations
-- (cases/at_inheritance.tsv): a second composite type with the columns of
-- ty.ty_comp, which a typed table can be moved to.
CREATE TYPE ty.ty_comp_other AS (a integer, b text);
