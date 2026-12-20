-- From 18: a comment on the not-null constraint of rel.t_ct_like's column
-- d, which LIKE ... INCLUDING COMMENTS copies with the constraint.
COMMENT ON CONSTRAINT t_ct_like_d_not_null ON rel.t_ct_like IS 'not null';
