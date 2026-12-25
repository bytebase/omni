-- Statistics, computed now for every table rather than by InnoDB's
-- background thread at a time the load decides: a copying ALTER TABLE
-- reserves AUTO_INCREMENT values by the row count they estimate, so the
-- counter it leaves (4 or 5 after t_plain's three rows) otherwise depends
-- on whether the thread had run.
ANALYZE TABLE rel.t_plain, rel.t_empty, rel.t_pk, rel.t_idx, rel.t_parent, rel.t_child, rel.t_gen, rel.t_check,
  rel.t_part, rel.t_myisam, rel.t_ai, rel.t_ft, rel.t_types, rel.T_Mixed, rel.t_fidx, rel.t_self,
  rel.t_part_list, rel.t_part_hash, rel.t_part_key, rel.t_part_sub, rel.t_part_cols, rel.t_swap, rel.t_geo,
  rel.t_opts, rel.t_memory, rel.t_seq, rel.t_versioned, rel.t_vers_cols, rel.t_part_hist, rel.t_period,
  rel.t_invis, rel.t_hash, rel.t_mtypes, other.t_plain, other.t_ref;
