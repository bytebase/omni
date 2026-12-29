package parser

// execOpener reports whether s[i:], which starts with "/*", opens an
// executable comment, and the offset its body starts at: "/*!" or MariaDB's
// own "/*M!", and any version digits after it. MariaDB 11.8.8 runs
// "SELECT 1 /*M! + 1 */" as 2, where MySQL reads an ordinary comment; "/*m!"
// is an ordinary comment to both. A comment MariaDB skips (skippedComment)
// opens none.
func (mode LexOptions) execOpener(s string, i int) (int, bool) {
	if i+2 >= len(s) || s[i] != '/' || s[i+1] != '*' {
		return 0, false
	}
	j := i + 3
	switch {
	case s[i+2] == '!':
	case s[i+2] == 'M' && i+3 < len(s) && s[i+3] == '!':
		j = i + 4
	default:
		return 0, false
	}
	if mode.skippedComment(s, i) {
		return 0, false
	}
	if mode.ServerVersion > 0 {
		start := j
		for j < len(s) && j-start < 6 && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j-start < 5 {
			j = start
		}
		return j, true
	}
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	return j, true
}

// skippedComment reports whether s[i:] opens a versioned comment MariaDB skips
// unread. MariaDB reads five version digits, or six when a sixth follows, and
// skips
//
//   - a "/*!" comment versioned from 50700 to 99999, which it takes for MySQL
//     5.7 or 8.0 ("Ignore all versioned comments with MySQL versions in the
//     range 50700-999999", sql/sql_lex.cc, mariadb-11.8.8), so MariaDB 11.8.8
//     returns 4 for "SELECT 1 /*!80023 + 1 */ + 3" and 5 for
//     "SELECT 1 /*!50699 + 1 */ + 3"; "/*M!" carries MariaDB versions and has
//     no such range;
//   - a "/*!" or "/*M!" comment versioned 999999, a version no server reaches.
//     mariadb-dump opens every dump with "/*M!999999\- enable the sandbox mode */",
//     whose body is not SQL.
//
// When the caller supplies a server version, skip newer bodies too.
func (mode LexOptions) skippedComment(s string, i int) bool {
	if i+2 >= len(s) || s[i] != '/' || s[i+1] != '*' {
		return false
	}
	j := i + 3
	mariadb := false
	switch {
	case s[i+2] == '!':
	case s[i+2] == 'M' && i+3 < len(s) && s[i+3] == '!':
		j = i + 4
		mariadb = true
	default:
		return false
	}
	v, n := 0, 0
	for j < len(s) && n < 6 && s[j] >= '0' && s[j] <= '9' {
		v = v*10 + int(s[j]-'0')
		j++
		n++
	}
	if n >= 5 && mode.ServerVersion > 0 && v > mode.ServerVersion {
		return true
	}
	if n == 6 && v == 999999 {
		return true
	}
	return !mariadb && n >= 5 && v >= 50700 && v <= 99999
}

// skippedCommentEnd returns the offset after the "*/" that ends the skipped
// comment opening at s[i:], or -1 when the input ends first. MariaDB lets
// comments nest one level here and reads raw bytes, not tokens
// (consume_comment(1) in sql/sql_lex.cc, "only one level of nested comments are
// allowed"): a "/*" in the comment opens an inner one, which ends at the first
// "*/" whatever "/*" it holds, and the first "*/" outside an inner comment ends
// the skipped one. A quote means nothing. MariaDB 11.8.8 returns 4 for
// "SELECT 1 /*!80023 + 1 /* c */ + 2 */ + 3", for
// "SELECT 1 /*!80023 /* /* */ */ + 3" and for "SELECT 1 /*!80023 'x */ + 3".
func skippedCommentEnd(s string, i int) int {
	nested := false
	for i += 2; i+1 < len(s); {
		switch {
		case !nested && s[i] == '/' && s[i+1] == '*':
			nested = true
			i += 2
		case s[i] == '*' && s[i+1] == '/':
			i += 2
			if !nested {
				return i
			}
			nested = false
		default:
			i++
		}
	}
	return -1
}
