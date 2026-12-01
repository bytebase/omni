package catalog

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// sequenceShift is how a migration moves a sequence, or an identity column's
// sequence, forward to where its new options need it. Oracle refuses a
// MINVALUE above the last value handed out (ORA-04007), or a MAXVALUE below it
// on a descending sequence (ORA-04009), and a new START WITH is reached by
// moving forward, never by rewinding over values already handed out. A current
// value past the new far bound is left for the server to refuse.
type sequenceShift struct {
	// restart is where the ALTER restarts the sequence, when the old range
	// holds no value at or past it.
	restart *big.Int
	// need is the value the sequence must have handed out before the ALTER.
	need *big.Int
	// behind compares a handed-out value with need; far is the far bound
	// clause of the new options.
	behind, far string
	// last is the least value an exhausted sequence can have handed out last,
	// one old increment short of its old far bound.
	last *big.Int
}

func planSequenceShift(oldSeq, newSeq *metadatapb.SequenceMetadata) sequenceShift {
	oldInc, newInc := sequenceIncrement(oldSeq), sequenceIncrement(newSeq)
	if oldInc == nil || newInc == nil {
		return sequenceShift{}
	}
	oldMin, oldMax, oldOK := sequenceRange(oldSeq, oldInc)
	newMin, newMax, newOK := sequenceRange(newSeq, newInc)
	if !oldOK || !newOK {
		return sequenceShift{}
	}
	ascending := newInc.Sign() > 0
	// ahead reports whether a is past b in the new direction.
	ahead := func(a, b *big.Int) bool {
		if ascending {
			return a.Cmp(b) > 0
		}
		return a.Cmp(b) < 0
	}
	var need, next *big.Int
	near, oldNear := newMin, oldMin
	if !ascending {
		near, oldNear = newMax, oldMax
	}
	if ahead(near, oldNear) {
		need, next = near, near
	}
	oldStart, oldOK := parseSignedBigInt(oldSeq.GetStart())
	newStart, newOK := parseSignedBigInt(newSeq.GetStart())
	if oldOK && newOK && ahead(newStart, oldStart) {
		if before := new(big.Int).Sub(newStart, newInc); need == nil || ahead(before, need) {
			need = before
		}
		if next == nil || ahead(newStart, next) {
			next = newStart
		}
	}
	switch {
	case need == nil:
		return sequenceShift{}
	case ascending && oldMax.Cmp(next) < 0, !ascending && oldMin.Cmp(next) > 0:
		return sequenceShift{restart: next}
	}
	shift := sequenceShift{need: need, behind: "<", far: boundClause("MAXVALUE", newSeq.GetMaxValue()), last: oldMax}
	if !ascending {
		shift.behind, shift.far = ">", boundClause("MINVALUE", newSeq.GetMinValue())
	}
	oldFar := oldMax
	if oldInc.Sign() < 0 {
		oldFar = oldMin
	}
	shift.last = new(big.Int).Sub(oldFar, oldInc)
	shift.last.Add(shift.last, big.NewInt(int64(oldInc.Sign())))
	return shift
}

// block is the PL/SQL that runs before the ALTER and steps the sequence to
// need with a NEXTVAL at a temporary increment. A concurrent NEXTVAL only
// moves it further, so no value is handed out twice. An exhausted sequence
// (ORA-08004) is read as at last, so a move overshoots need by less than one
// old increment. declare and setup are the caller's declarations and first
// statements, nextval reads a value into v, and alterHead and alterTail are
// the SQL around the temporary options.
func (s sequenceShift) block(declare, setup, nextval, alterHead, alterTail string) string {
	if s.need == nil {
		return ""
	}
	alter := sqlLiteral(alterHead+" NOCACHE "+s.far+" INCREMENT BY ") + " || TO_CHAR(" + s.need.String() + " - v)"
	if alterTail != "" {
		alter += " || " + sqlLiteral(alterTail)
	}
	return fmt.Sprintf(`DECLARE
  v NUMBER;
  exhausted EXCEPTION;
  PRAGMA EXCEPTION_INIT(exhausted, -8004);%s
BEGIN%s
  BEGIN
    %s
  EXCEPTION
    WHEN exhausted THEN v := %s;
  END;
  IF v %s %s THEN
    EXECUTE IMMEDIATE %s;
    %s
  END IF;
END;
/
`, declare, setup, nextval, s.last.String(), s.behind, s.need.String(), alter, nextval)
}

// sequenceOptionChanges returns the INCREMENT BY, bound and CACHE clauses
// that turn oldSeq's options into newSeq's. moved restates the increment and
// cache a shift leaves behind.
func sequenceOptionChanges(oldSeq, newSeq *metadatapb.SequenceMetadata, moved bool) []string {
	var clauses []string
	oldIncrement, newIncrement := oldSeq.GetIncrement(), newSeq.GetIncrement()
	if oldIncrement == "" {
		oldIncrement = "1"
	}
	if newIncrement == "" {
		newIncrement = "1"
	}
	if oldIncrement != newIncrement || moved {
		clauses = append(clauses, "INCREMENT BY "+newIncrement)
	}
	// Oracle derives an unstated bound from the increment's sign.
	flipped := strings.HasPrefix(oldIncrement, "-") != strings.HasPrefix(newIncrement, "-")
	if oldSeq.GetMinValue() != newSeq.GetMinValue() || (flipped && newSeq.GetMinValue() == "") {
		clauses = append(clauses, boundClause("MINVALUE", newSeq.GetMinValue()))
	}
	if oldSeq.GetMaxValue() != newSeq.GetMaxValue() || (flipped && newSeq.GetMaxValue() == "") {
		clauses = append(clauses, boundClause("MAXVALUE", newSeq.GetMaxValue()))
	}
	if oldSeq.GetCacheSize() != newSeq.GetCacheSize() || moved {
		switch newSeq.GetCacheSize() {
		case "0":
			clauses = append(clauses, "NOCACHE")
		case "":
			clauses = append(clauses, "CACHE "+oracleDefaultSeqCache)
		default:
			clauses = append(clauses, "CACHE "+newSeq.GetCacheSize())
		}
	}
	return clauses
}

// sequenceFlagClauses states a sequence's ORDER, KEEP, SCALE, SHARD and
// SESSION options. Each is written only where it is on, so a release that
// lacks the option, whose sync never sets it, is never sent it. One EXTEND
// modifier applies to both SCALE and SHARD.
func sequenceFlagClauses(seq *metadatapb.SequenceMetadata) []string {
	var clauses []string
	if seq.GetOrder() {
		clauses = append(clauses, "ORDER")
	}
	if seq.GetKeep() {
		clauses = append(clauses, "KEEP")
	}
	if seq.GetScale() {
		clauses = append(clauses, "SCALE")
	}
	if seq.GetSharded() {
		clauses = append(clauses, "SHARD")
	}
	if seq.GetExtend() && (seq.GetScale() || seq.GetSharded()) {
		clauses = append(clauses, "EXTEND")
	}
	if seq.GetSession() {
		clauses = append(clauses, "SESSION")
	}
	return clauses
}

// sequenceFlagChanges returns the clauses that turn oldSeq's ORDER, KEEP,
// SCALE, SHARD and SESSION options into newSeq's.
func sequenceFlagChanges(oldSeq, newSeq *metadatapb.SequenceMetadata) []string {
	var clauses []string
	toggle := func(was, is bool, on, off string) {
		switch {
		case is && !was:
			clauses = append(clauses, on)
		case was && !is:
			clauses = append(clauses, off)
		}
	}
	toggle(oldSeq.GetOrder(), newSeq.GetOrder(), "ORDER", "NOORDER")
	toggle(oldSeq.GetKeep(), newSeq.GetKeep(), "KEEP", "NOKEEP")
	if oldSeq.GetScale() && !newSeq.GetScale() {
		clauses = append(clauses, "NOSCALE")
	}
	if oldSeq.GetSharded() && !newSeq.GetSharded() {
		clauses = append(clauses, "NOSHARD")
	}
	// EXTEND is stated through a SCALE or SHARD clause, so a changed EXTEND
	// restates the one that stays on.
	extendChanged := oldSeq.GetExtend() != newSeq.GetExtend()
	scale := newSeq.GetScale() && (!oldSeq.GetScale() || extendChanged)
	shard := newSeq.GetSharded() && (!oldSeq.GetSharded() || extendChanged)
	if scale {
		clauses = append(clauses, "SCALE")
	}
	if shard {
		clauses = append(clauses, "SHARD")
	}
	if scale || shard {
		if newSeq.GetExtend() {
			clauses = append(clauses, "EXTEND")
		} else {
			clauses = append(clauses, "NOEXTEND")
		}
	}
	toggle(oldSeq.GetSession(), newSeq.GetSession(), "SESSION", "GLOBAL")
	return clauses
}

func boundClause(keyword, value string) string {
	if value == "" {
		return "NO" + keyword
	}
	return keyword + " " + value
}

// identitySequence states an identity column's sequence options as a
// sequence's. A zero increment is unstated, and a zero seed is the near bound
// Oracle starts an identity at when it states none, since Oracle records an
// identity's START WITH.
func identitySequence(column *metadatapb.ColumnMetadata) *metadatapb.SequenceMetadata {
	options := parseColumnIdentityOptions(column.GetOptions())
	seq := &metadatapb.SequenceMetadata{MinValue: options.minValue, MaxValue: options.maxValue, CacheSize: options.cache}
	if increment := column.GetIdentityIncrement(); increment != 0 && increment != 1 {
		seq.Increment = strconv.FormatInt(increment, 10)
	}
	seq.Start = strconv.FormatInt(column.GetIdentitySeed(), 10)
	if column.GetIdentitySeed() == 0 {
		if inc := sequenceIncrement(seq); inc != nil {
			if lowest, highest, ok := sequenceRange(seq, inc); ok {
				seq.Start = lowest.String()
				if inc.Sign() < 0 {
					seq.Start = highest.String()
				}
			}
		}
	}
	return seq
}

// sequenceIncrement is a sequence's INCREMENT BY, or nil where it is not a
// nonzero integer.
func sequenceIncrement(seq *metadatapb.SequenceMetadata) *big.Int {
	if seq.GetIncrement() == "" {
		return big.NewInt(1)
	}
	inc, ok := parseSignedBigInt(seq.GetIncrement())
	if !ok || inc.Sign() == 0 {
		return nil
	}
	return inc
}

// sequenceRange is a sequence's MINVALUE and MAXVALUE, with Oracle's defaults
// for the direction of inc where it states none.
func sequenceRange(seq *metadatapb.SequenceMetadata, inc *big.Int) (lowest, highest *big.Int, ok bool) {
	minText, maxText := seq.GetMinValue(), seq.GetMaxValue()
	if minText == "" {
		minText = oracleDefaultSeqMinAsc
		if inc.Sign() < 0 {
			minText = oracleDefaultSeqMinDesc
		}
	}
	if maxText == "" {
		maxText = oracleDefaultSeqMaxAsc
		if inc.Sign() < 0 {
			maxText = oracleDefaultSeqMaxDesc
		}
	}
	lowest, minOK := parseSignedBigInt(minText)
	highest, maxOK := parseSignedBigInt(maxText)
	return lowest, highest, minOK && maxOK
}

func sqlLiteral(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

// identityShiftBlock is shift's block for an identity column, whose sequence
// Oracle names and moves only through the column. clause is the column's new
// identity clause, whose generation the temporary options keep.
func identityShiftBlock(shift sequenceShift, schema, table, column, clause string) string {
	owner := "SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA')"
	target := `"` + table + `"`
	if schema != "" {
		owner = sqlLiteral(schema)
		target = `"` + schema + `".` + target
	}
	generation, _, _ := strings.Cut(clause, " (")
	return shift.block(
		"\n  s VARCHAR2(300);",
		fmt.Sprintf(`
  SELECT '"' || OWNER || '"."' || SEQUENCE_NAME || '"' INTO s FROM ALL_TAB_IDENTITY_COLS WHERE OWNER = %s AND TABLE_NAME = %s AND COLUMN_NAME = %s;`, owner, sqlLiteral(table), sqlLiteral(column)),
		`EXECUTE IMMEDIATE 'SELECT ' || s || '.NEXTVAL FROM DUAL' INTO v;`,
		fmt.Sprintf(`ALTER TABLE %s MODIFY ("%s" %s (`, target, column, generation),
		"))",
	)
}
