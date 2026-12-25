package catalog

import "strings"

// SetCurrentUser sets the account the session runs as. An object a
// statement creates without a DEFINER, or with DEFINER = CURRENT_USER, is
// defined by it, as MySQL gives such an object the account that runs the
// statement, and ALTER EVENT without a DEFINER makes it the event's definer.
// Unset, the default, an object created without a DEFINER is `root`@`%`,
// CURRENT_USER is kept as written, and ALTER EVENT keeps the event's definer.
func (c *Catalog) SetCurrentUser(user, host string) {
	c.currentUser = formatAccount(user, host)
}

// definer is the definer of an object a statement creates with the DEFINER
// it wrote, or "" for none, as MySQL stores it: `user`@`host`, each part
// quoted with backticks, the host in lower case and '%' when the statement
// names none (mysql:8.0.46 stores DEFINER = 'Nobody'@'LocalHost' as
// `Nobody`@`localhost` and DEFINER = 'nobody' as `nobody`@`%`).
func (c *Catalog) definer(written string) string {
	switch {
	case written == "":
		if c.currentUser != "" {
			return c.currentUser
		}
		return "`root`@`%`"
	case isCurrentUser(written):
		if c.currentUser != "" {
			return c.currentUser
		}
		return written
	}
	user, host := splitAccount(written)
	return formatAccount(user, host)
}

func isCurrentUser(account string) bool {
	return strings.EqualFold(account, "CURRENT_USER") || strings.EqualFold(account, "CURRENT_USER()")
}

// splitAccount splits an account as the parser writes a DEFINER: each part
// a quoted string, its quotes kept and its text unescaped, or a bare name,
// the host after an '@'. A quoted user name may hold an '@' itself, so the
// account is split only at an '@' with a whole part on each side, and one
// without is a user name alone: mysql:8.0.46 stores DEFINER =
// 'alice@example.com' as `alice@example.com`@`%`, and 'alice@x'@localhost
// as `alice@x`@`localhost`.
func splitAccount(account string) (user, host string) {
	for at := strings.LastIndexByte(account, '@'); at >= 0; at = strings.LastIndexByte(account[:at], '@') {
		if wholeAccountPart(account[:at]) && wholeAccountPart(account[at+1:]) {
			return unquoteAccountPart(account[:at]), unquoteAccountPart(account[at+1:])
		}
	}
	return unquoteAccountPart(account), "%"
}

// wholeAccountPart reports whether part is one part of an account: a string
// in matching quotes, or a bare name, which starts and ends with no quote.
func wholeAccountPart(part string) bool {
	if part == "" {
		return false
	}
	first, last := part[0], part[len(part)-1]
	if isAccountQuote(first) || isAccountQuote(last) {
		return len(part) >= 2 && first == last
	}
	return true
}

func isAccountQuote(b byte) bool { return b == '\'' || b == '"' || b == '`' }

// unquoteAccountPart removes the quotes around one part of an account. A
// string the parser quoted holds its text as written; a part quoted with
// backticks doubles the backticks it holds.
func unquoteAccountPart(part string) string {
	if len(part) >= 2 {
		switch q := part[0]; q {
		case '\'', '"':
			if part[len(part)-1] == q {
				return part[1 : len(part)-1]
			}
		case '`':
			if part[len(part)-1] == q {
				return strings.ReplaceAll(part[1:len(part)-1], "``", "`")
			}
		}
	}
	return part
}

// formatAccount writes an account as MySQL stores a definer.
func formatAccount(user, host string) string {
	return "`" + strings.ReplaceAll(user, "`", "``") + "`@`" + strings.ReplaceAll(strings.ToLower(host), "`", "``") + "`"
}
