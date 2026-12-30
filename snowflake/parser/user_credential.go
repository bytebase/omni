package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// ALTER USER: MFA methods and credentials
// ---------------------------------------------------------------------------
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user (mfaActions)
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-add-key-pair
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-modify-key-pair
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-remove-key-pair
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-rotate-key-pair
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-add-programmatic-access-token
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-modify-programmatic-access-token
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-remove-programmatic-access-token
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-rotate-programmatic-access-token
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-add-workload-identity
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-modify-workload-identity
//	https://docs.snowflake.com/en/sql-reference/sql/alter-user-remove-workload-identity

// userCredentials are the keywords of each kind of credential.
var userCredentials = []struct {
	words []string
	kind  ast.UserCredentialKind
}{
	{[]string{"KEY", "PAIR"}, ast.UserCredentialKeyPair},
	{[]string{"PROGRAMMATIC", "ACCESS", "TOKEN"}, ast.UserCredentialPAT},
	{[]string{"PAT"}, ast.UserCredentialPAT},
	{[]string{"WORKLOAD", "IDENTITY"}, ast.UserCredentialWorkloadIdentity},
	{[]string{"MFA", "METHOD"}, ast.UserCredentialMFAMethod},
}

// parseAlterUserCredential parses, after ALTER USER [ IF EXISTS ] [ <name> ],
//
//	ENROLL MFA
//	ADD <credential> <name> [ <properties> ]
//	ROTATE { KEY PAIR | <token> } <name> [ <properties> ]
//	REMOVE <credential> <name>
//	MODIFY <credential> <name> { RENAME TO <new_name> | SET <properties> | UNSET <property> [ , ... ] }
//
// where a <credential> is KEY PAIR, WORKLOAD IDENTITY, MFA METHOD, which MODIFY
// only sets, or a <token>: { PROGRAMMATIC ACCESS TOKEN | PAT }, which alone takes
// IF [ NOT ] EXISTS.
func (p *Parser) parseAlterUserCredential(stmt *ast.AlterUserStmt) error {
	if p.acceptWords("ENROLL", "MFA") {
		stmt.Action = ast.AlterUserEnrollMFA
		return nil
	}
	switch {
	case p.acceptWords("ADD"):
		stmt.Action = ast.AlterUserAddCredential
	case p.acceptWords("ROTATE"):
		stmt.Action = ast.AlterUserRotateCredential
	case p.acceptWords("REMOVE"):
		stmt.Action = ast.AlterUserRemoveCredential
	case p.acceptWords("MODIFY"):
		stmt.Action = ast.AlterUserModifyCredentialSet
	default:
		return p.syntaxErrorAtCur()
	}
	if !p.acceptUserCredential(stmt) {
		return p.syntaxErrorAtCur()
	}

	var err error
	if stmt.Credential == ast.UserCredentialPAT {
		if stmt.Action == ast.AlterUserAddCredential {
			err = p.parseIfNotExists(&stmt.CredentialIfNotExists)
		} else {
			err = p.parseIfExists(&stmt.CredentialIfExists)
		}
		if err != nil {
			return err
		}
	}
	if stmt.CredentialName, err = p.parseObjectName(); err != nil {
		return err
	}

	switch stmt.Action {
	case ast.AlterUserAddCredential, ast.AlterUserRotateCredential:
		stmt.Options, err = p.parseProperties()
		return err
	case ast.AlterUserRemoveCredential:
		return nil
	}
	mfa := stmt.Credential == ast.UserCredentialMFAMethod
	switch {
	case p.acceptWords("SET"):
		stmt.Options, err = p.parseSetProperties()
	case !mfa && p.curIs(kwRENAME):
		stmt.Action = ast.AlterUserModifyCredentialRename
		stmt.NewName, err = p.parseRenameTo()
	case !mfa && p.acceptWords("UNSET"):
		stmt.Action = ast.AlterUserModifyCredentialUnset
		stmt.UnsetProps, err = p.parseUnsetProperties()
	default:
		err = p.syntaxErrorAtCur()
	}
	return err
}

// acceptUserCredential consumes a credential's keywords into stmt, and reports
// whether they were there.
func (p *Parser) acceptUserCredential(stmt *ast.AlterUserStmt) bool {
	for _, c := range userCredentials {
		if stmt.Action == ast.AlterUserRotateCredential &&
			(c.kind == ast.UserCredentialWorkloadIdentity || c.kind == ast.UserCredentialMFAMethod) {
			continue
		}
		if p.acceptWords(c.words...) {
			stmt.Credential = c.kind
			return true
		}
	}
	return false
}
