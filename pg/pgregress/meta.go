package pgregress

import "strings"

// A metaCommand is one psql backslash command: its name, without the
// backslash, and its arguments.
type metaCommand struct {
	name string
	args []string
}

// wholeLineCommands take the rest of the line as their argument, backslashes
// included (OT_WHOLE_LINE in psql's command.c).
var wholeLineCommands = map[string]bool{
	"copy": true, "!": true, "ef": true, "ev": true, "sf": true, "sf+": true,
	"sv": true, "sv+": true, "h": true, "help": true,
}

// filePipeCommands take the rest of the line as their argument when it starts
// with a pipe, | command (OT_FILEPIPE in psql's command.c).
var filePipeCommands = map[string]bool{
	"g": true, "gx": true, "o": true, "out": true, "w": true, "write": true,
}

// psqlSends reports whether the metacommand sends the query buffer to the
// server, which ends the statement it holds: \g and its variants,
// \crosstabview and \watch, and psql 18's \sendpipeline and \parse.
func psqlSends(name string) bool {
	switch name {
	case "g", "gx", "gset", "gdesc", "gexec", "crosstabview", "watch", "sendpipeline", "parse":
		return true
	}
	return false
}

// readMetaCommands reads the psql metacommands that start at the backslash
// text[i], as psql's backslash lexer does (psqlscanslash.l): a name that runs
// to whitespace or a backslash, then arguments up to the next backslash
// outside quotes, which starts another command, or the end of the line. A
// command whose argument is the whole rest of the line takes it. \\ ends the
// commands, and psql reads SQL again after it: next is where SQL resumes, or
// len(text).
func readMetaCommands(text string, i int) (cmds []metaCommand, next int) {
	n := len(text)
	for i < n && text[i] == '\\' {
		if i+1 < n && text[i+1] == '\\' {
			return cmds, i + 2
		}
		j := i + 1
		for j < n && !isSpaceByte(text[j]) && text[j] != '\\' {
			j++
		}
		cmd := metaCommand{name: text[i+1 : j]}
		i = j
		for {
			for i < n && isSpaceByte(text[i]) {
				i++
			}
			if i >= n || text[i] == '\\' {
				break
			}
			if wholeLineCommands[cmd.name] || (filePipeCommands[cmd.name] && len(cmd.args) == 0 && text[i] == '|') {
				cmd.args = append(cmd.args, strings.TrimSpace(text[i:]))
				i = n
				break
			}
			end := metaArgEnd(text, i)
			cmd.args = append(cmd.args, text[i:end])
			i = end
		}
		cmds = append(cmds, cmd)
	}
	return cmds, n
}

// metaArgEnd returns the end of the metacommand argument at text[i]: it runs
// to whitespace or a backslash outside quotes. '...' takes backslash escapes
// and doubled quotes, as psql's arguments do; "..." and `...` run to their
// closing quote.
func metaArgEnd(text string, i int) int {
	n := len(text)
	for i < n && !isSpaceByte(text[i]) && text[i] != '\\' {
		switch q := text[i]; q {
		case '\'':
			i++
			for i < n {
				if text[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if text[i] == '\'' {
					if i+1 < n && text[i+1] == '\'' {
						i += 2
						continue
					}
					break
				}
				i++
			}
			i++
		case '"', '`':
			i++
			for i < n && text[i] != q {
				i++
			}
			i++
		default:
			i++
		}
	}
	if i > n {
		return n
	}
	return i
}

// psqlTrue evaluates the expression of \if or \elif as psql does
// (ParseVariableBool): a unique prefix of true, false, yes or no, on or off,
// or 1 or 0. psql takes anything else as false. A psql variable (:name,
// :{?name}) holds a value only psql knows when it runs; it is taken as
// false, as in the runs the scripts are written for (\if :skip_test).
func psqlTrue(args []string) bool {
	expr := strings.ToLower(strings.Join(args, " "))
	if expr == "" || strings.Contains(expr, ":") {
		return false
	}
	for _, word := range []string{"true", "yes"} {
		if strings.HasPrefix(word, expr) {
			return true
		}
	}
	return expr == "1" || (len(expr) >= 2 && strings.HasPrefix("on", expr))
}
