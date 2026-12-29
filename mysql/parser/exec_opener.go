package parser

// MySQL sql/sql_lex.cc, MY_LEX_LONG_COMMENT: five digits give the
// minimum version. From 8.4 a sixth followed by whitespace counts too.
// A shorter digit sequence belongs to the body.
func (mode LexOptions) commentVersion(s string, i int) (int, int) {
	j := i + 3
	v := 0
	for k := 0; k < 5; k++ {
		if j >= len(s) || s[j] < '0' || s[j] > '9' {
			return 0, i + 3
		}
		v = 10*v + int(s[j]-'0')
		j++
	}
	if mode.ServerVersion >= 80400 && j+1 < len(s) && s[j] >= '0' && s[j] <= '9' && (s[j+1] == ' ' || (s[j+1] >= '\t' && s[j+1] <= '\r')) {
		v = 10*v + int(s[j]-'0')
		j++
	}
	return v, j
}

func (mode LexOptions) skippedComment(s string, i int) bool {
	if mode.ServerVersion <= 0 || i+2 >= len(s) || s[i:i+3] != "/*!" {
		return false
	}
	v, _ := mode.commentVersion(s, i)
	return v > mode.ServerVersion
}

// consume_comment(lip, 1) reads raw bytes with one level of inner
// comments. Quotes and semicolons in a skipped body have no meaning.
func skippedCommentEnd(s string, i int) int {
	nested := false
	for i += 3; i+1 < len(s); i++ {
		switch {
		case !nested && s[i:i+2] == "/*":
			nested = true
			i++
		case s[i:i+2] == "*/":
			if !nested {
				return i + 2
			}
			nested = false
			i++
		}
	}
	return -1
}

// execOpener reports whether s[i:], which starts with "/*", opens an
// executable comment, "/*!" and any version digits after it, and the offset
// its body starts at.
func (mode LexOptions) execOpener(s string, i int) (int, bool) {
	if i+2 >= len(s) || s[i] != '/' || s[i+1] != '*' || s[i+2] != '!' {
		return 0, false
	}
	if mode.ServerVersion > 0 {
		v, body := mode.commentVersion(s, i)
		return body, v <= mode.ServerVersion
	}
	j := i + 3
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	return j, true
}
