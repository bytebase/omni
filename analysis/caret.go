package analysis

import "unicode/utf8"

// CaretOffset is the byte offset in script of the caret at a 1-based line and a
// 0-based UTF-16 code-unit column, as an editor reports it.
func CaretOffset(script string, line, column int) int {
	currentLine := 1
	at := 0
	for i := 0; i < len(script); {
		if currentLine == line && at >= column {
			return i
		}
		r, size := utf8.DecodeRuneInString(script[i:])
		if r == '\n' {
			if currentLine == line {
				return i
			}
			currentLine++
			at = 0
		} else if r <= 0xFFFF {
			at++
		} else {
			at += 2
		}
		i += size
	}
	return len(script)
}
