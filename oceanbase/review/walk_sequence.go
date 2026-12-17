package review

import (
	"errors"
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/review"
)

// sequence lowers CREATE, ALTER or DROP SEQUENCE, false for OceanBase's other
// objects, which the walk does not follow. Bytebase's sync reads no sequence,
// so the walk holds a sequence statement only to what OceanBase refuses of it
// whatever the database holds (catalog.CheckSequenceStatement), and goes on
// past it.
func (b *builder) sequence(v *ast.ObjectDDLStmt) bool {
	if !isSequence(v) {
		return false
	}
	var refusal *catalog.Error
	if errors.As(catalog.CheckSequenceStatement(v), &refusal) {
		code := review.UnsupportedForm
		if refusal.Code == 1059 {
			code = review.NameTooLong
		}
		b.fail(b.anchor(), nil, code, refused(refusal))
	}
	return true
}

// isSequence reports whether a statement creates, alters or drops a sequence.
func isSequence(n ast.Node) bool {
	v, ok := n.(*ast.ObjectDDLStmt)
	return ok && strings.HasSuffix(v.Action, " SEQUENCE")
}
