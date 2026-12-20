-- Storage: an unlogged table SET LOGGED changes, and a second table access
-- method, built on heap's own handler, SET ACCESS METHOD moves a table to.
CREATE UNLOGGED TABLE rel.t_unlogged (a integer, b text);
CREATE ACCESS METHOD tam_heap2 TYPE TABLE HANDLER heap_tableam_handler;
