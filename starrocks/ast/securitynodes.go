package ast

// This file holds security DDL AST node types (T5.5):
//   - ROW POLICY
//   - ENCRYPTION KEY
//   - DICTIONARY
//   - ROLE
//   - USER / SET PASSWORD

// ---------------------------------------------------------------------------
// ROW POLICY
// ---------------------------------------------------------------------------

// CreateRowPolicyStmt represents:
//
//	CREATE ROW POLICY [IF NOT EXISTS] name ON table_name
//	    [AS {RESTRICTIVE | PERMISSIVE}]
//	    TO user_or_role
//	    USING (expr)
type CreateRowPolicyStmt struct {
	Name        string
	IfNotExists bool
	Type        string      // "RESTRICTIVE" or "PERMISSIVE"; empty = default
	On          *ObjectName // ON table_name
	To          string      // TO user_or_role
	Using       string      // USING (expr) — stored as raw text
	Loc
}

var _ Node = (*CreateRowPolicyStmt)(nil)

// DropRowPolicyStmt represents:
//
//	DROP ROW POLICY name ON table_name
type DropRowPolicyStmt struct {
	Name string
	On   *ObjectName
	Loc
}

var _ Node = (*DropRowPolicyStmt)(nil)

// ---------------------------------------------------------------------------
// ENCRYPTION KEY
// ---------------------------------------------------------------------------

// CreateEncryptKeyStmt represents:
//
//	CREATE ENCRYPTKEY [IF NOT EXISTS] name AS 'key_value'
type CreateEncryptKeyStmt struct {
	Name        *ObjectName
	IfNotExists bool
	Key         string // AS 'key_value'
	Loc
}

var _ Node = (*CreateEncryptKeyStmt)(nil)

// DropEncryptKeyStmt represents:
//
//	DROP ENCRYPTKEY [IF EXISTS] name
type DropEncryptKeyStmt struct {
	Name     *ObjectName
	IfExists bool
	Loc
}

var _ Node = (*DropEncryptKeyStmt)(nil)

// ---------------------------------------------------------------------------
// DICTIONARY
// ---------------------------------------------------------------------------

// DictionaryColumn represents one column entry in a CREATE DICTIONARY column list:
//
//	col_name KEY | VALUE
type DictionaryColumn struct {
	Name string
	Role string // "KEY" or "VALUE"
	Loc
}

var _ Node = (*DictionaryColumn)(nil)

// CreateDictionaryStmt represents:
//
//	CREATE DICTIONARY [IF NOT EXISTS] name
//	    USING table_name
//	    (col1 KEY, col2 VALUE, ...)
//	    LAYOUT(HASH_MAP|IP_TRIE|...)
//	    PROPERTIES(...)
type CreateDictionaryStmt struct {
	Name       *ObjectName
	UsingTable *ObjectName
	Columns    []*DictionaryColumn
	Properties []*Property
	Loc
}

var _ Node = (*CreateDictionaryStmt)(nil)

// AlterDictionaryStmt represents:
//
//	ALTER DICTIONARY name PROPERTIES(...)
type AlterDictionaryStmt struct {
	Name       *ObjectName
	Properties []*Property
	Loc
}

var _ Node = (*AlterDictionaryStmt)(nil)

// DropDictionaryStmt represents:
//
//	DROP DICTIONARY [IF EXISTS] name
type DropDictionaryStmt struct {
	Name  *ObjectName
	Cache bool // DROP DICTIONARY ... CACHE
	Loc
}

var _ Node = (*DropDictionaryStmt)(nil)

// RefreshDictionaryStmt represents:
//
//	REFRESH DICTIONARY name
type RefreshDictionaryStmt struct {
	Name *ObjectName
	Loc
}

var _ Node = (*RefreshDictionaryStmt)(nil)

// ---------------------------------------------------------------------------
// ROLE
// ---------------------------------------------------------------------------

// CreateRoleStmt represents createRoleStatement (StarRocks.g4:1651):
//
//	CREATE ROLE [IF NOT EXISTS] roleList [comment]
type CreateRoleStmt struct {
	Names       []string
	IfNotExists bool
	Comment     string
	Loc
}

var _ Node = (*CreateRoleStmt)(nil)

// AlterRoleStmt represents alterRoleStatement (StarRocks.g4:1654):
//
//	ALTER ROLE [IF EXISTS] roleList SET COMMENT '=' string
type AlterRoleStmt struct {
	Names    []string
	IfExists bool
	Comment  string
	Loc
}

var _ Node = (*AlterRoleStmt)(nil)

// DropRoleStmt represents dropRoleStatement (StarRocks.g4:1658):
//
//	DROP ROLE [IF EXISTS] roleList
type DropRoleStmt struct {
	Names    []string
	IfExists bool
	Loc
}

var _ Node = (*DropRoleStmt)(nil)

// ---------------------------------------------------------------------------
// USER
// ---------------------------------------------------------------------------

// UserIdentity represents the 'user'@'host' form used in user statements.
// Host defaults to '%' when omitted. Domain marks `'user'@['domain']`, which
// StarRocks keeps apart from a plain host: the brackets name a domain.
type UserIdentity struct {
	Username string
	Host     string // '%' when not specified
	Domain   bool   // the host was written inside brackets
	Loc
}

var _ Node = (*UserIdentity)(nil)

// CreateUserStmt represents createUserStatement (StarRocks.g4:1623):
//
//	CREATE USER [IF NOT EXISTS] user [authOption] [DEFAULT ROLE roleList] [properties]
type CreateUserStmt struct {
	Name         *UserIdentity
	IfNotExists  bool
	Password     string      // IDENTIFIED BY 'password'
	PasswordHash string      // IDENTIFIED BY PASSWORD 'hash'
	Plugin       string      // IDENTIFIED WITH plugin
	AuthBy       string      // authOption's (BY | AS) string: "BY", "AS" or ""
	AuthString   string      // the string the plugin's credentials were given as
	DefaultRoles []string    // DEFAULT ROLE roleList
	Properties   []*Property // properties
	Loc
}

var _ Node = (*CreateUserStmt)(nil)

// AlterUserStmt represents alterUserStatement (StarRocks.g4:1631):
//
//	ALTER USER [IF EXISTS] user authOption
//	ALTER USER [IF EXISTS] user DEFAULT ROLE (NONE | ALL | roleList)
//	ALTER USER [IF EXISTS] user SET properties
type AlterUserStmt struct {
	Name         *UserIdentity
	IfExists     bool
	Password     string      // authOption: IDENTIFIED BY 'password'
	PasswordHash string      // authOption: IDENTIFIED BY PASSWORD 'hash'
	Plugin       string      // authOption: IDENTIFIED WITH plugin
	AuthBy       string      // authOption's (BY | AS) string: "BY", "AS" or ""
	AuthString   string      // the string the plugin's credentials were given as
	DefaultRole  string      // DEFAULT ROLE's NONE or ALL; empty when it names a list
	DefaultRoles []string    // DEFAULT ROLE roleList
	Properties   []*Property // SET properties
	Loc
}

var _ Node = (*AlterUserStmt)(nil)

// DropUserStmt represents:
//
//	DROP USER [IF EXISTS] 'user'@'host'
type DropUserStmt struct {
	Name     *UserIdentity
	IfExists bool
	Loc
}

var _ Node = (*DropUserStmt)(nil)

// SetPasswordStmt represents:
//
//	SET PASSWORD [FOR 'user'@'host'] = 'password'
//	SET PASSWORD [FOR 'user'@'host'] = PASSWORD('cleartext')
type SetPasswordStmt struct {
	For      *UserIdentity // nil when no FOR clause
	Password string        // final password value (cleartext or hash)
	IsHash   bool          // true when the RHS was a bare string (hash), false when PASSWORD(...)
	Loc
}

var _ Node = (*SetPasswordStmt)(nil)

// ---------------------------------------------------------------------------
// GRANT / REVOKE (T7.1)
// ---------------------------------------------------------------------------

// GrantStmt represents grantRoleStatement and grantPrivilegeStatement
// (StarRocks.g4:1666, :1690):
//
//	GRANT role, ... TO [USER] user | ROLE role
//	GRANT IMPERSONATE ON USER user, ... TO grantee [WITH GRANT OPTION]
//	GRANT priv, ... ON object, ... TO grantee [WITH GRANT OPTION]
//	GRANT priv, ... ON [GLOBAL] FUNCTION f(types), ... TO grantee [WITH GRANT OPTION]
//	GRANT priv, ... ON SYSTEM TO grantee [WITH GRANT OPTION]
//	GRANT priv, ... ON object_type object, ... TO grantee [WITH GRANT OPTION]
//	GRANT priv, ... ON ALL object_types [IN ALL DATABASES | IN DATABASE db] TO grantee [WITH GRANT OPTION]
//
// The two forms are distinguished by whether Roles is non-empty (role-grant
// form) or Privileges is non-empty (privilege-grant form).
type GrantStmt struct {
	// Privilege-grant form fields.
	Privileges      []string      // SELECT, ALL PRIVILEGES, CREATE TABLE, etc.
	ObjectType      string        // "" (bare names), USER, FUNCTION, GLOBAL FUNCTION, SYSTEM, TABLE, ..., or ALL TABLES, ...
	Object          *ObjectName   // the first object, or nil
	Objects         []*ObjectName // every object named
	FunctionArgs    [][]*TypeName // for FUNCTION: each function's argument types, beside Objects
	InDatabase      string        // ALL ... IN DATABASE db
	InAllDatabases  bool          // ALL ... IN ALL DATABASES
	ToType          string        // USER or ROLE (empty when the grantee has no keyword)
	Grantees        []string      // user@host or role name (raw text)
	WithGrantOption bool

	// Role-grant form fields (GRANT role1, role2 TO user/role).
	Roles []string

	Loc
}

var _ Node = (*GrantStmt)(nil)

// RevokeStmt represents revokeRoleStatement and revokePrivilegeStatement
// (StarRocks.g4:1671, :1704), the forms of GrantStmt with FROM for TO and
// no WITH GRANT OPTION.
type RevokeStmt struct {
	// Privilege-revoke form fields.
	Privileges     []string
	ObjectType     string
	Object         *ObjectName
	Objects        []*ObjectName
	FunctionArgs   [][]*TypeName
	InDatabase     string
	InAllDatabases bool
	FromType       string   // USER or ROLE (empty when the revokee has no keyword)
	Revokees       []string // user@host or role name (raw text)

	// Role-revoke form fields.
	Roles []string

	Loc
}

var _ Node = (*RevokeStmt)(nil)
