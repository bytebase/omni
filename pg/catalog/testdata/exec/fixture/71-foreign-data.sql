-- Foreign data: what CREATE and ALTER FOREIGN DATA WRAPPER, CREATE and
-- ALTER SERVER, CREATE, ALTER and DROP USER MAPPING and IMPORT FOREIGN
-- SCHEMA name. postgres_fdw and file_fdw are installed in fdw, so that no
-- object of theirs sits in public; nothing here depends on an object of
-- another fixture file.
CREATE SCHEMA fdw;
CREATE EXTENSION postgres_fdw WITH SCHEMA fdw;
CREATE EXTENSION file_fdw WITH SCHEMA fdw;
-- The representatives of a wrapper and a server: nothing depends on either,
-- and no case alters them.
CREATE FOREIGN DATA WRAPPER fdw_fd_plain;
-- The wrapper the servers below use: no handler, no validator.
CREATE FOREIGN DATA WRAPPER fdw_fd_base;
CREATE SERVER srv_fd_plain FOREIGN DATA WRAPPER fdw_fd_base;
-- A wrapper ALTER FOREIGN DATA WRAPPER changes: an option to SET or DROP,
-- and no validator, which would judge the options.
CREATE FOREIGN DATA WRAPPER fdw_fd_alter OPTIONS (a '1');
-- A wrapper with a handler and a validator, which NO HANDLER and NO
-- VALIDATOR take away.
CREATE FOREIGN DATA WRAPPER fdw_fd_handled HANDLER fdw.postgres_fdw_handler VALIDATOR fdw.postgres_fdw_validator;
-- A server ALTER SERVER changes: a version, and an option to SET or DROP.
CREATE SERVER srv_fd_alter VERSION '1.0' FOREIGN DATA WRAPPER fdw_fd_base OPTIONS (a '1');
-- A server with user mappings, for ALTER and DROP USER MAPPING and the
-- mappings CREATE USER MAPPING collides with: one for the current user, one
-- for PUBLIC and one for fx_owner, each with an option.
CREATE SERVER srv_fd_mapped FOREIGN DATA WRAPPER fdw_fd_base;
CREATE USER MAPPING FOR CURRENT_USER SERVER srv_fd_mapped OPTIONS (a '1');
CREATE USER MAPPING FOR PUBLIC SERVER srv_fd_mapped OPTIONS (a '1');
CREATE USER MAPPING FOR fx_owner SERVER srv_fd_mapped OPTIONS (a '1');
-- A server with no user mapping, which CREATE USER MAPPING maps.
CREATE SERVER srv_fd_unmapped FOREIGN DATA WRAPPER fdw_fd_base;
-- IMPORT FOREIGN SCHEMA's server: postgres_fdw over the server's own
-- socket, as the current user, a superuser, whom postgres_fdw lets connect
-- with no password. A case's setup adds dbname, the clone's name, which
-- only the clone knows. fdw_remote is the schema it imports.
CREATE SERVER srv_fd_loopback FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host '/var/run/postgresql');
CREATE USER MAPPING FOR CURRENT_USER SERVER srv_fd_loopback;
CREATE SCHEMA fdw_remote;
CREATE TABLE fdw_remote.t_fd_import_a (a integer DEFAULT 1, b text);
CREATE TABLE fdw_remote.t_fd_import_b (a integer);
-- A server of file_fdw, whose handler does not import.
CREATE SERVER srv_fd_file FOREIGN DATA WRAPPER file_fdw;
