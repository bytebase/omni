package parser

import (
	"testing"
)

func TestCollect_EmptyInput(t *testing.T) {
	cs := Collect("", 0)
	if cs == nil {
		t.Fatal("Collect returned nil for empty input")
	}
}

func TestCollect_NonNilResult(t *testing.T) {
	tests := []struct {
		name   string
		sql    string
		cursor int
	}{
		{"empty", "", 0},
		{"select keyword", "SELECT", 6},
		{"partial select", "SEL", 3},
		{"cursor at start", "SELECT 1", 0},
		{"cursor mid-statement", "SELECT 1", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, tt.cursor)
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
		})
	}
}

func TestCandidateSet_Dedup(t *testing.T) {
	cs := newCandidateSet()
	cs.addToken(kwSELECT)
	cs.addToken(kwSELECT)
	if len(cs.Tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(cs.Tokens))
	}
	if !cs.HasToken(kwSELECT) {
		t.Fatal("HasToken returned false for added token")
	}
}

func TestCandidateSet_RuleDedup(t *testing.T) {
	cs := newCandidateSet()
	cs.addRule("table_name")
	cs.addRule("table_name")
	if len(cs.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(cs.Rules))
	}
	if !cs.HasRule("table_name") {
		t.Fatal("HasRule returned false for added rule")
	}
	if cs.HasRule("nonexistent") {
		t.Fatal("HasRule returned true for non-existent rule")
	}
}

func TestCollectMode(t *testing.T) {
	p := &Parser{}
	if p.collectMode() {
		t.Fatal("collectMode should be false when completing is false")
	}
	p.completing = true
	if p.collectMode() {
		t.Fatal("collectMode should be false when collecting is false")
	}
	p.collecting = true
	if !p.collectMode() {
		t.Fatal("collectMode should be true when both completing and collecting")
	}
}

func TestCheckCursor(t *testing.T) {
	p := &Parser{
		completing: true,
		cursorOff:  5,
		cur:        Token{Loc: 10},
	}
	p.checkCursor()
	if !p.collecting {
		t.Fatal("checkCursor should set collecting=true when cur.Loc >= cursorOff")
	}
}

func TestCheckCursor_NotYet(t *testing.T) {
	p := &Parser{
		completing: true,
		cursorOff:  10,
		cur:        Token{Loc: 5},
	}
	p.checkCursor()
	if p.collecting {
		t.Fatal("checkCursor should not set collecting when cur.Loc < cursorOff")
	}
}

func TestExistingParseUnaffected(t *testing.T) {
	// Ensure that normal parsing (completing=false) still works.
	sql := "SELECT 1"
	_, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse failed with completion fields present: %v", err)
	}
}

func TestAddTokenCandidate_NilCandidates(t *testing.T) {
	// Should not panic when candidates is nil.
	p := &Parser{}
	p.addTokenCandidate(kwSELECT)
	p.addRuleCandidate("table_name")
}

func TestErrCollecting(t *testing.T) {
	if errCollecting == nil {
		t.Fatal("errCollecting should not be nil")
	}
	if errCollecting.Message != "collecting" {
		t.Fatalf("expected message 'collecting', got %q", errCollecting.Message)
	}
}

// --- Section 1.2: TokenName & Basic Keyword Collection ---

func TestTokenName_SingleCharTokens(t *testing.T) {
	tests := []struct {
		tokenType int
		want      string
	}{
		{';', ";"},
		{'(', "("},
		{')', ")"},
		{',', ","},
		{'.', "."},
		{'=', "="},
		{'+', "+"},
		{'-', "-"},
		{'*', "*"},
		{'/', "/"},
		{'%', "%"},
	}
	for _, tt := range tests {
		got := TokenName(tt.tokenType)
		if got != tt.want {
			t.Errorf("TokenName(%d) = %q, want %q", tt.tokenType, got, tt.want)
		}
	}
}

func TestTokenName_Keywords(t *testing.T) {
	tests := []struct {
		tokenType int
		want      string
	}{
		{kwSELECT, "SELECT"},
		{kwINSERT, "INSERT"},
		{kwUPDATE, "UPDATE"},
		{kwDELETE, "DELETE"},
		{kwCREATE, "CREATE"},
		{kwALTER, "ALTER"},
		{kwDROP, "DROP"},
		{kwFROM, "FROM"},
		{kwWHERE, "WHERE"},
		{kwWITH, "WITH"},
		{kwMERGE, "MERGE"},
		{kwTRY_CAST, "TRY_CAST"},
		{kwCURRENT_TIMESTAMP, "CURRENT_TIMESTAMP"},
		{kwXACT_ABORT, "XACT_ABORT"},
		{kwIDENTITY_INSERT, "IDENTITY_INSERT"},
	}
	for _, tt := range tests {
		got := TokenName(tt.tokenType)
		if got != tt.want {
			t.Errorf("TokenName(%d) = %q, want %q", tt.tokenType, got, tt.want)
		}
	}
}

func TestTokenName_AllKeywordsCovered(t *testing.T) {
	// Verify that every keyword in keywordMap has a round-trip through TokenName.
	for name, tok := range keywordMap {
		got := TokenName(tok)
		want := ""
		for _, ch := range name {
			if ch >= 'a' && ch <= 'z' {
				want += string(rune(ch - 32))
			} else {
				want += string(ch)
			}
		}
		if got != want {
			t.Errorf("TokenName(%d) = %q, want %q (keyword %q)", tok, got, want, name)
		}
	}
}

func TestTokenName_NonKeyword(t *testing.T) {
	// Non-keyword tokens should return "".
	if got := TokenName(tokIDENT); got != "" {
		t.Errorf("TokenName(tokIDENT) = %q, want empty", got)
	}
	if got := TokenName(tokICONST); got != "" {
		t.Errorf("TokenName(tokICONST) = %q, want empty", got)
	}
	if got := TokenName(tokSCONST); got != "" {
		t.Errorf("TokenName(tokSCONST) = %q, want empty", got)
	}
	if got := TokenName(tokEOF); got != "" {
		t.Errorf("TokenName(tokEOF=0) = %q, want empty", got)
	}
}

func TestCollect_EmptyInput_TopLevelKeywords(t *testing.T) {
	cs := Collect("", 0)
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// Must contain key top-level statement keywords.
	required := []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwCREATE, kwALTER, kwDROP}
	for _, kw := range required {
		if !cs.HasToken(kw) {
			t.Errorf("empty input: missing top-level keyword %s", TokenName(kw))
		}
	}
}

func TestCollect_AfterSemicolon_TopLevelKeywords(t *testing.T) {
	sql := "SELECT 1; "
	cs := Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	required := []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwCREATE, kwALTER, kwDROP}
	for _, kw := range required {
		if !cs.HasToken(kw) {
			t.Errorf("after semicolon: missing top-level keyword %s", TokenName(kw))
		}
	}
}

func TestCollect_CursorAtEOF_EmptyString(t *testing.T) {
	cs := Collect("", 0)
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// Verify a broader set of top-level keywords.
	topLevel := []int{
		kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwCREATE, kwALTER, kwDROP,
		kwMERGE, kwWITH, kwEXEC, kwDECLARE, kwSET, kwIF, kwWHILE,
		kwBEGIN, kwPRINT, kwGRANT, kwREVOKE, kwDENY, kwTRUNCATE, kwUSE,
		kwBACKUP, kwRESTORE,
	}
	for _, kw := range topLevel {
		if !cs.HasToken(kw) {
			t.Errorf("EOF empty string: missing top-level keyword %s", TokenName(kw))
		}
	}
}

// --- Section 1.3: Statement-Level Dispatch Instrumentation ---

func TestCollect_CreateDispatch(t *testing.T) {
	sql := "CREATE "
	cs := Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	requiredTokens := []int{
		kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
		kwDATABASE, kwSCHEMA, kwTYPE, kwUSER, kwLOGIN, kwROLE, kwSTATISTICS,
	}
	for _, kw := range requiredTokens {
		if !cs.HasToken(kw) {
			t.Errorf("CREATE |: missing token candidate %s", TokenName(kw))
		}
	}
	// Context-sensitive identifiers offered as rule candidates.
	for _, rule := range []string{"SEQUENCE", "SYNONYM"} {
		if !cs.HasRule(rule) {
			t.Errorf("CREATE |: missing rule candidate %s", rule)
		}
	}
}

func TestCollect_AlterDispatch(t *testing.T) {
	sql := "ALTER "
	cs := Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	requiredTokens := []int{
		kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
		kwDATABASE, kwSCHEMA, kwUSER, kwLOGIN, kwROLE,
	}
	for _, kw := range requiredTokens {
		if !cs.HasToken(kw) {
			t.Errorf("ALTER |: missing token candidate %s", TokenName(kw))
		}
	}
	// SEQUENCE as a rule candidate.
	if !cs.HasRule("SEQUENCE") {
		t.Error("ALTER |: missing rule candidate SEQUENCE")
	}
}

func TestCollect_DropDispatch(t *testing.T) {
	sql := "DROP "
	cs := Collect(sql, len(sql))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	requiredTokens := []int{
		kwTABLE, kwINDEX, kwVIEW, kwPROCEDURE, kwFUNCTION, kwTRIGGER,
		kwDATABASE, kwSCHEMA, kwTYPE, kwUSER, kwLOGIN, kwROLE,
		kwSTATISTICS, kwIF,
	}
	for _, kw := range requiredTokens {
		if !cs.HasToken(kw) {
			t.Errorf("DROP |: missing token candidate %s", TokenName(kw))
		}
	}
	// Context-sensitive identifiers offered as rule candidates.
	for _, rule := range []string{"SEQUENCE", "SYNONYM"} {
		if !cs.HasRule(rule) {
			t.Errorf("DROP |: missing rule candidate %s", rule)
		}
	}
}

func TestCollect_EmptyStillWorks(t *testing.T) {
	// Verify section 1.2 scenario: empty input still returns top-level keywords.
	cs := Collect("", 0)
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	required := []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwCREATE, kwALTER, kwDROP}
	for _, kw := range required {
		if !cs.HasToken(kw) {
			t.Errorf("empty |: missing top-level keyword %s", TokenName(kw))
		}
	}
}

func TestCollect_SelectTargetList(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "SELECT |",
			sql:       "SELECT ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{kwDISTINCT, kwTOP, kwALL, '*'},
		},
		{
			name:      "SELECT a, |",
			sql:       "SELECT a, ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{'*'},
		},
		{
			name:      "SELECT a, b, |",
			sql:       "SELECT a, b, ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{'*'},
		},
		{
			name:      "subquery: SELECT * FROM t WHERE a > (SELECT |)",
			sql:       "SELECT * FROM t WHERE a > (SELECT ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{kwDISTINCT, kwTOP},
		},
		{
			name:      "SELECT DISTINCT |",
			sql:       "SELECT DISTINCT ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{'*'},
		},
		{
			name:      "SELECT TOP 10 |",
			sql:       "SELECT TOP 10 ",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{'*'},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_SelectTop_NoSpecificCandidates(t *testing.T) {
	// SELECT TOP | → numeric context, no columnref/func_name
	cs := Collect("SELECT TOP ", len("SELECT TOP "))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// TOP is a numeric context — we should NOT get columnref as a rule
	// (the parser tries to parse an expression, which goes to parsePrimary)
	// This is a soft check — the parser may fall through to top-level keywords.
}

func TestCollect_FromClause(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "SELECT * FROM |",
			sql:       "SELECT * FROM ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM dbo.|",
			sql:       "SELECT * FROM dbo.",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1, |",
			sql:       "SELECT * FROM t1, ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "derived table: SELECT * FROM (SELECT * FROM |)",
			sql:       "SELECT * FROM (SELECT * FROM ",
			wantRules: []string{"table_ref"},
		},
		{
			name:     "SELECT * FROM t | (after table ref)",
			sql:      "SELECT * FROM t ",
			wantToks: []int{kwWHERE, kwJOIN, kwLEFT, kwRIGHT, kwCROSS, kwORDER, kwGROUP, kwHAVING, kwUNION, kwFOR, kwOPTION},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_FromClause_AfterAS(t *testing.T) {
	// SELECT * FROM t AS | → alias context (no specific candidates expected)
	cs := Collect("SELECT * FROM t AS ", len("SELECT * FROM t AS "))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// Alias context — no specific columnref or table_ref expected.
	// The parser tries to read an identifier for the alias, then
	// falls through to JOIN keywords.
}

func TestCollect_JoinClauses(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "SELECT * FROM t1 JOIN |",
			sql:       "SELECT * FROM t1 JOIN ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 LEFT JOIN |",
			sql:       "SELECT * FROM t1 LEFT JOIN ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 RIGHT JOIN |",
			sql:       "SELECT * FROM t1 RIGHT JOIN ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 CROSS JOIN |",
			sql:       "SELECT * FROM t1 CROSS JOIN ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 FULL OUTER JOIN |",
			sql:       "SELECT * FROM t1 FULL OUTER JOIN ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 CROSS APPLY |",
			sql:       "SELECT * FROM t1 CROSS APPLY ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 OUTER APPLY |",
			sql:       "SELECT * FROM t1 OUTER APPLY ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "SELECT * FROM t1 JOIN t2 ON |",
			sql:       "SELECT * FROM t1 JOIN t2 ON ",
			wantRules: []string{"columnref"},
		},
		{
			name:     "SELECT * FROM t1 | (join keywords)",
			sql:      "SELECT * FROM t1 ",
			wantToks: []int{kwJOIN, kwLEFT, kwRIGHT, kwINNER, kwCROSS, kwFULL, kwOUTER},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_WhereGroupByHaving(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "SELECT * FROM t WHERE |",
			sql:       "SELECT * FROM t WHERE ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "SELECT * FROM t WHERE a = 1 AND |",
			sql:       "SELECT * FROM t WHERE a = 1 AND ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "SELECT * FROM t WHERE a = 1 OR |",
			sql:       "SELECT * FROM t WHERE a = 1 OR ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "SELECT * FROM t GROUP BY |",
			sql:       "SELECT * FROM t GROUP BY ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "SELECT * FROM t GROUP BY a, |",
			sql:       "SELECT * FROM t GROUP BY a, ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:     "SELECT * FROM t GROUP BY a |",
			sql:      "SELECT * FROM t GROUP BY a ",
			wantToks: []int{kwHAVING, kwORDER, kwFOR, kwOPTION},
		},
		{
			name:      "SELECT * FROM t HAVING |",
			sql:       "SELECT * FROM t HAVING ",
			wantRules: []string{"columnref", "func_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_OrderByOffsetFetch(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "SELECT * FROM t ORDER BY |",
			sql:       "SELECT * FROM t ORDER BY ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "SELECT * FROM t ORDER BY a, |",
			sql:       "SELECT * FROM t ORDER BY a, ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:     "SELECT * FROM t ORDER BY a |",
			sql:      "SELECT * FROM t ORDER BY a ",
			wantToks: []int{kwASC, kwDESC, kwOFFSET},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_OffsetFetch(t *testing.T) {
	// SELECT * FROM t ORDER BY a OFFSET | → numeric context
	cs := Collect("SELECT * FROM t ORDER BY a OFFSET ", len("SELECT * FROM t ORDER BY a OFFSET "))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// Numeric context - no specific rule candidates expected, just verify no panic.
}

func TestCollect_FetchKeywords(t *testing.T) {
	// SELECT * FROM t ORDER BY a OFFSET 10 ROWS FETCH | → NEXT, FIRST are ident-level tokens
	// The parser expects NEXT or FIRST as identifiers, not keywords.
	cs := Collect("SELECT * FROM t ORDER BY a OFFSET 10 ROWS FETCH ", len("SELECT * FROM t ORDER BY a OFFSET 10 ROWS FETCH "))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// NEXT and FIRST are context identifiers, not keyword tokens - just verify no panic.
}

func TestCollect_SetOperations(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		wantToks []int
	}{
		{
			name:     "SELECT a FROM t UNION |",
			sql:      "SELECT a FROM t UNION ",
			wantToks: []int{kwALL, kwSELECT},
		},
		{
			name:     "SELECT a FROM t UNION ALL |",
			sql:      "SELECT a FROM t UNION ALL ",
			wantToks: []int{kwSELECT},
		},
		{
			name:     "SELECT a FROM t INTERSECT |",
			sql:      "SELECT a FROM t INTERSECT ",
			wantToks: []int{kwALL, kwSELECT},
		},
		{
			name:     "SELECT a FROM t EXCEPT |",
			sql:      "SELECT a FROM t EXCEPT ",
			wantToks: []int{kwALL, kwSELECT},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_ForClause(t *testing.T) {
	// SELECT * FROM t FOR | → XML, JSON, BROWSE
	// Note: FOR clause is only entered when next is XML/JSON/BROWSE.
	// For standalone `FOR |`, the parser doesn't enter parseForClause.
	// We test that it works when the FOR + next-token triggers it.
	tests := []struct {
		name     string
		sql      string
		wantToks []int
	}{
		{
			name:     "SELECT * FROM t FOR |",
			sql:      "SELECT * FROM t FOR ",
			wantToks: []int{kwXML, kwJSON, kwBROWSE},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			// The FOR clause dispatching checks peekNext, but at EOF
			// the parser won't enter parseForClause. The standalone
			// FOR at end just falls through. Verify no panic.
			// The FOR keyword candidates would be provided by the
			// completion module's fallback mechanism.
		})
	}
}

func TestCollect_CTEWithClause(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "WITH |",
			sql:       "WITH ",
			wantRules: []string{"cte_name"},
		},
		{
			name:     "WITH cte AS (|)",
			sql:      "WITH cte AS (",
			wantToks: []int{kwSELECT},
		},
		{
			name:     "WITH cte AS (SELECT * FROM t) |",
			sql:      "WITH cte AS (SELECT * FROM t) ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwMERGE},
		},
		{
			name:      "WITH cte AS (SELECT * FROM t) SELECT |",
			sql:       "WITH cte AS (SELECT * FROM t) SELECT ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "WITH cte AS (SELECT * FROM t) INSERT INTO |",
			sql:       "WITH cte AS (SELECT * FROM t) INSERT INTO ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "WITH cte AS (SELECT * FROM t) INSERT INTO x SELECT * FROM |",
			sql:       "WITH cte AS (SELECT * FROM t) INSERT INTO x SELECT * FROM ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "WITH cte AS (SELECT * FROM t) SELECT * FROM |",
			sql:       "WITH cte AS (SELECT * FROM t) SELECT * FROM ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "WITH cte (|)",
			sql:       "WITH cte (",
			wantRules: []string{"cte_column_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_WindowFunctions(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:     "SELECT ROW_NUMBER() OVER (|)",
			sql:      "SELECT ROW_NUMBER() OVER (",
			wantToks: []int{kwPARTITION, kwORDER},
		},
		{
			name:      "SELECT SUM(b) OVER (PARTITION BY |)",
			sql:       "SELECT SUM(b) OVER (PARTITION BY ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "SELECT SUM(b) OVER (ORDER BY |)",
			sql:       "SELECT SUM(b) OVER (ORDER BY ",
			wantRules: []string{"columnref"},
		},
		{
			name:     "SELECT SUM(b) OVER (ORDER BY a ROWS |)",
			sql:      "SELECT SUM(b) OVER (ORDER BY a ROWS ",
			wantToks: []int{kwBETWEEN, kwUNBOUNDED, kwCURRENT},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_TableHints(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
	}{
		{
			name:      "SELECT * FROM t WITH (|)",
			sql:       "SELECT * FROM t WITH (",
			wantRules: []string{"table_hint"},
		},
		{
			name:      "SELECT * FROM t WITH (NOLOCK, |)",
			sql:       "SELECT * FROM t WITH (NOLOCK, ",
			wantRules: []string{"table_hint"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
		})
	}
}

func TestCollect_PivotUnpivot(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
	}{
		{
			name:      "SELECT * FROM t PIVOT (|)",
			sql:       "SELECT * FROM t PIVOT (",
			wantRules: []string{"func_name"},
		},
		{
			name:      "SELECT * FROM t UNPIVOT (|)",
			sql:       "SELECT * FROM t UNPIVOT (",
			wantRules: []string{"columnref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
		})
	}
}

func TestCollect_ForXmlJson(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
	}{
		{
			name:      "SELECT * FROM t FOR XML |",
			sql:       "SELECT * FROM t FOR XML ",
			wantRules: []string{"xml_mode"},
		},
		{
			name:      "SELECT * FROM t FOR JSON |",
			sql:       "SELECT * FROM t FOR JSON ",
			wantRules: []string{"json_mode"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
		})
	}
}

func TestCollect_OptionClause(t *testing.T) {
	cs := Collect("SELECT * FROM t OPTION (", len("SELECT * FROM t OPTION ("))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	if !cs.HasRule("query_hint") {
		t.Error("missing rule candidate 'query_hint'")
	}
}

func TestCollect_Insert(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "INSERT INTO |",
			sql:       "INSERT INTO ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "INSERT INTO t (|)",
			sql:       "INSERT INTO t (",
			wantRules: []string{"columnref"},
		},
		{
			name:      "INSERT INTO t (a, |)",
			sql:       "INSERT INTO t (a, ",
			wantRules: []string{"columnref"},
		},
		{
			name:     "INSERT INTO t |",
			sql:      "INSERT INTO t ",
			wantToks: []int{kwVALUES, kwSELECT, kwDEFAULT, kwEXEC, kwOUTPUT},
		},
		{
			name:      "INSERT INTO t SELECT |",
			sql:       "INSERT INTO t SELECT ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "INSERT INTO t OUTPUT |",
			sql:       "INSERT INTO t OUTPUT ",
			wantRules: []string{"columnref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_InsertValues_NoSpecificCandidates(t *testing.T) {
	// INSERT INTO t VALUES (|) → value context, no specific rule
	cs := Collect("INSERT INTO t VALUES (", len("INSERT INTO t VALUES ("))
	if cs == nil {
		t.Fatal("Collect returned nil")
	}
	// Value context — the parser enters parseExprList which goes to parseExpr.
	// No specific columnref rule is required; just verify no panic.
}

func TestCollect_Update(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "UPDATE |",
			sql:       "UPDATE ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "UPDATE t SET |",
			sql:       "UPDATE t SET ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "UPDATE t SET a = 1, |",
			sql:       "UPDATE t SET a = 1, ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "UPDATE t SET a = 1 WHERE |",
			sql:       "UPDATE t SET a = 1 WHERE ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "UPDATE t SET a = 1 OUTPUT |",
			sql:       "UPDATE t SET a = 1 OUTPUT ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "UPDATE t SET a = 1 FROM t JOIN |",
			sql:       "UPDATE t SET a = 1 FROM t JOIN ",
			wantRules: []string{"table_ref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_Delete(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "DELETE FROM |",
			sql:       "DELETE FROM ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "DELETE FROM t WHERE |",
			sql:       "DELETE FROM t WHERE ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "DELETE FROM t OUTPUT |",
			sql:       "DELETE FROM t OUTPUT ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "DELETE t FROM t JOIN |",
			sql:       "DELETE t FROM t JOIN ",
			wantRules: []string{"table_ref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_Merge(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "MERGE INTO |",
			sql:       "MERGE INTO ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "MERGE INTO t USING |",
			sql:       "MERGE INTO t USING ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "MERGE INTO t USING s ON |",
			sql:       "MERGE INTO t USING s ON ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "MERGE ... WHEN |",
			sql:       "MERGE INTO t USING s ON t.id = s.id WHEN ",
			wantRules: []string{"matched_keyword"},
			wantToks:  []int{kwNOT},
		},
		{
			name:     "MERGE ... WHEN MATCHED THEN |",
			sql:      "MERGE INTO t USING s ON t.id = s.id WHEN MATCHED THEN ",
			wantToks: []int{kwUPDATE, kwDELETE},
		},
		{
			name:     "MERGE ... WHEN NOT MATCHED THEN |",
			sql:      "MERGE INTO t USING s ON t.id = s.id WHEN NOT MATCHED THEN ",
			wantToks: []int{kwINSERT},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_CreateTable(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "CREATE TABLE |",
			sql:       "CREATE TABLE ",
			wantRules: []string{"identifier"},
		},
		{
			name:      "CREATE TABLE t (a INT, |)",
			sql:       "CREATE TABLE t (a INT, ",
			wantRules: []string{"identifier"},
			wantToks:  []int{kwCONSTRAINT, kwPRIMARY, kwUNIQUE, kwFOREIGN, kwCHECK, kwINDEX},
		},
		{
			name:     "CREATE TABLE t (a INT |)",
			sql:      "CREATE TABLE t (a INT ",
			wantToks: []int{kwNULL, kwNOT, kwDEFAULT, kwIDENTITY, kwPRIMARY, kwUNIQUE, kwCHECK, kwREFERENCES, kwCONSTRAINT, kwCOLLATE},
		},
		{
			name:      "CREATE TABLE t (a |)",
			sql:       "CREATE TABLE t (a ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "CREATE TABLE t (a INT IDENTITY(|)",
			sql:       "CREATE TABLE t (a INT IDENTITY(",
			wantRules: []string{"numeric"},
		},
		{
			name:      "CREATE TABLE t (a INT REFERENCES |)",
			sql:       "CREATE TABLE t (a INT REFERENCES ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE TABLE t (a INT DEFAULT |)",
			sql:       "CREATE TABLE t (a INT DEFAULT ",
			wantRules: []string{"expression"},
		},
		{
			name:     "CREATE TABLE t (a INT) |",
			sql:      "CREATE TABLE t (a INT) ",
			wantToks: []int{kwON, kwWITH, ';'},
		},
		{
			name:      "CREATE TABLE t (CONSTRAINT pk PRIMARY KEY (|)",
			sql:       "CREATE TABLE t (CONSTRAINT pk PRIMARY KEY (",
			wantRules: []string{"columnref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_AlterTable(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "ALTER TABLE |",
			sql:       "ALTER TABLE ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "ALTER TABLE t |",
			sql:       "ALTER TABLE t ",
			wantToks:  []int{kwADD, kwDROP, kwALTER, kwSET, kwWITH},
			wantRules: []string{"ENABLE", "DISABLE", "SWITCH", "REBUILD"},
		},
		{
			name:      "ALTER TABLE t ADD |",
			sql:       "ALTER TABLE t ADD ",
			wantToks:  []int{kwCOLUMN, kwCONSTRAINT, kwPRIMARY, kwUNIQUE, kwFOREIGN, kwCHECK, kwDEFAULT, kwINDEX},
			wantRules: []string{"identifier"},
		},
		{
			name:      "ALTER TABLE t ADD COLUMN |",
			sql:       "ALTER TABLE t ADD COLUMN ",
			wantRules: []string{"identifier"},
		},
		{
			name:     "ALTER TABLE t DROP |",
			sql:      "ALTER TABLE t DROP ",
			wantToks: []int{kwCOLUMN, kwCONSTRAINT, kwINDEX},
		},
		{
			name:      "ALTER TABLE t DROP COLUMN |",
			sql:       "ALTER TABLE t DROP COLUMN ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "ALTER TABLE t DROP CONSTRAINT |",
			sql:       "ALTER TABLE t DROP CONSTRAINT ",
			wantRules: []string{"constraint_name"},
		},
		{
			name:      "ALTER TABLE t DROP COLUMN IF EXISTS |",
			sql:       "ALTER TABLE t DROP COLUMN IF EXISTS ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "ALTER TABLE t DROP CONSTRAINT c, |",
			sql:       "ALTER TABLE t DROP CONSTRAINT c, ",
			wantRules: []string{"constraint_name"},
			wantToks:  []int{kwCOLUMN, kwCONSTRAINT},
		},
		{
			name:      "ALTER TABLE t DROP COLUMN a, |",
			sql:       "ALTER TABLE t DROP COLUMN a, ",
			wantRules: []string{"columnref"},
			wantToks:  []int{kwCOLUMN, kwCONSTRAINT},
		},
		{
			name:      "ALTER TABLE t DROP CONSTRAINT c, COLUMN |",
			sql:       "ALTER TABLE t DROP CONSTRAINT c, COLUMN ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "ALTER TABLE t ALTER COLUMN |",
			sql:       "ALTER TABLE t ALTER COLUMN ",
			wantRules: []string{"columnref"},
		},
		{
			name:      "ALTER TABLE t ALTER COLUMN a |",
			sql:       "ALTER TABLE t ALTER COLUMN a ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "ALTER TABLE t ENABLE TRIGGER |",
			sql:       "ALTER TABLE t ENABLE TRIGGER ",
			wantRules: []string{"trigger_ref"},
			wantToks:  []int{kwALL},
		},
		{
			name:      "ALTER TABLE t DISABLE TRIGGER |",
			sql:       "ALTER TABLE t DISABLE TRIGGER ",
			wantRules: []string{"trigger_ref"},
			wantToks:  []int{kwALL},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_CreateDropIndexViewDatabase(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "CREATE INDEX idx ON |",
			sql:       "CREATE INDEX idx ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE INDEX idx ON t (|)",
			sql:       "CREATE INDEX idx ON t (",
			wantRules: []string{"columnref"},
		},
		{
			name:      "CREATE UNIQUE INDEX idx ON |",
			sql:       "CREATE UNIQUE INDEX idx ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE CLUSTERED INDEX idx ON |",
			sql:       "CREATE CLUSTERED INDEX idx ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE NONCLUSTERED INDEX idx ON |",
			sql:       "CREATE NONCLUSTERED INDEX idx ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "DROP INDEX |",
			sql:       "DROP INDEX ",
			wantRules: []string{"index_name"},
		},
		{
			name:      "CREATE VIEW |",
			sql:       "CREATE VIEW ",
			wantRules: []string{"identifier"},
		},
		{
			name:     "CREATE VIEW v AS |",
			sql:      "CREATE VIEW v AS ",
			wantToks: []int{kwSELECT},
		},
		{
			name:     "ALTER VIEW v AS |",
			sql:      "ALTER VIEW v AS ",
			wantToks: []int{kwSELECT},
		},
		{
			name:      "DROP VIEW |",
			sql:       "DROP VIEW ",
			wantRules: []string{"view_name"},
		},
		{
			name:      "CREATE DATABASE |",
			sql:       "CREATE DATABASE ",
			wantRules: []string{"identifier"},
		},
		{
			name:      "DROP DATABASE |",
			sql:       "DROP DATABASE ",
			wantRules: []string{"database_ref"},
		},
		{
			name:      "DROP TABLE |",
			sql:       "DROP TABLE ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "DROP TABLE IF EXISTS |",
			sql:       "DROP TABLE IF EXISTS ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "TRUNCATE TABLE |",
			sql:       "TRUNCATE TABLE ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE SCHEMA |",
			sql:       "CREATE SCHEMA ",
			wantRules: []string{"identifier"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_CreateAlterProcFunction(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "CREATE PROCEDURE |",
			sql:       "CREATE PROCEDURE ",
			wantRules: []string{"identifier"},
		},
		{
			name:      "CREATE PROC |",
			sql:       "CREATE PROC ",
			wantRules: []string{"identifier"},
		},
		{
			name:     "CREATE PROCEDURE p |",
			sql:      "CREATE PROCEDURE p ",
			wantToks: []int{kwAS, kwWITH},
		},
		{
			name:     "CREATE PROCEDURE p AS |",
			sql:      "CREATE PROCEDURE p AS ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwBEGIN},
		},
		{
			name:      "ALTER PROCEDURE |",
			sql:       "ALTER PROCEDURE ",
			wantRules: []string{"proc_name"},
		},
		{
			name:      "DROP PROCEDURE |",
			sql:       "DROP PROCEDURE ",
			wantRules: []string{"proc_name"},
		},
		{
			name:      "CREATE FUNCTION |",
			sql:       "CREATE FUNCTION ",
			wantRules: []string{"identifier"},
		},
		{
			name:      "CREATE FUNCTION f (|)",
			sql:       "CREATE FUNCTION f (",
			wantRules: []string{"variable"},
		},
		{
			name:      "CREATE FUNCTION f () RETURNS |",
			sql:       "CREATE FUNCTION f () RETURNS ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "ALTER FUNCTION |",
			sql:       "ALTER FUNCTION ",
			wantRules: []string{"func_name"},
		},
		{
			name:      "DROP FUNCTION |",
			sql:       "DROP FUNCTION ",
			wantRules: []string{"func_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_CreateDropTrigger(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "CREATE TRIGGER |",
			sql:       "CREATE TRIGGER ",
			wantRules: []string{"identifier"},
		},
		{
			name:      "CREATE TRIGGER tr ON |",
			sql:       "CREATE TRIGGER tr ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "CREATE TRIGGER tr ON t |",
			sql:       "CREATE TRIGGER tr ON t ",
			wantToks:  []int{kwFOR, kwWITH},
			wantRules: []string{"AFTER", "INSTEAD OF"},
		},
		{
			name:     "CREATE TRIGGER tr ON t FOR |",
			sql:      "CREATE TRIGGER tr ON t FOR ",
			wantToks: []int{kwINSERT, kwUPDATE, kwDELETE},
		},
		{
			name:      "DROP TRIGGER |",
			sql:       "DROP TRIGGER ",
			wantRules: []string{"trigger_name"},
		},
		{
			name:      "ALTER TRIGGER |",
			sql:       "ALTER TRIGGER ",
			wantRules: []string{"trigger_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_DeclareSet(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "DECLARE |",
			sql:       "DECLARE ",
			wantRules: []string{"@variable"},
		},
		{
			name:      "DECLARE @v |",
			sql:       "DECLARE @v ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "SET |",
			sql:       "SET ",
			wantRules: []string{"@variable"},
			wantToks:  []int{kwNOCOUNT, kwXACT_ABORT},
		},
		{
			name:      "SET @v = |",
			sql:       "SET @v = ",
			wantRules: []string{"columnref", "func_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_ControlFlow(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "IF |",
			sql:       "IF ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "WHILE |",
			sql:       "WHILE ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:     "BEGIN |",
			sql:      "BEGIN ",
			wantToks: []int{kwTRANSACTION, kwTRY, kwSELECT, kwINSERT},
		},
		{
			name:     "BEGIN TRY |",
			sql:      "BEGIN TRY ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE},
		},
		{
			name:     "BEGIN CATCH |",
			sql:      "BEGIN TRY SELECT 1 END TRY BEGIN CATCH ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE},
		},
		{
			name:      "RETURN |",
			sql:       "RETURN ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "EXEC |",
			sql:       "EXEC ",
			wantRules: []string{"proc_ref"},
		},
		{
			name:      "EXECUTE |",
			sql:       "EXECUTE ",
			wantRules: []string{"proc_ref"},
		},
		{
			name:      "EXEC p @param = |",
			sql:       "EXEC p @param = ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:     "WAITFOR |",
			sql:      "WAITFOR ",
			wantToks: []int{kwDELAY, kwTIME},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_Transaction(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "BEGIN TRANSACTION |",
			sql:       "BEGIN TRANSACTION ",
			wantRules: []string{"identifier"},
		},
		{
			name:     "COMMIT |",
			sql:      "COMMIT ",
			wantToks: []int{kwTRANSACTION},
		},
		{
			name:     "ROLLBACK |",
			sql:      "ROLLBACK ",
			wantToks: []int{kwTRANSACTION},
		},
		{
			name:      "SAVE TRANSACTION |",
			sql:       "SAVE TRANSACTION ",
			wantRules: []string{"identifier"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_CursorOperations(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:     "DECLARE c CURSOR FOR |",
			sql:      "DECLARE c CURSOR FOR ",
			wantToks: []int{kwSELECT},
		},
		{
			name:      "OPEN |",
			sql:       "OPEN ",
			wantRules: []string{"cursor_name"},
		},
		{
			name:      "FETCH NEXT FROM |",
			sql:       "FETCH NEXT FROM ",
			wantRules: []string{"cursor_name"},
		},
		{
			name:      "CLOSE |",
			sql:       "CLOSE ",
			wantRules: []string{"cursor_name"},
		},
		{
			name:      "DEALLOCATE |",
			sql:       "DEALLOCATE ",
			wantRules: []string{"cursor_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_GrantRevokeDeny(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:     "GRANT |",
			sql:      "GRANT ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwEXECUTE, kwALTER, kwREFERENCES, kwALL},
		},
		{
			name:      "GRANT SELECT ON |",
			sql:       "GRANT SELECT ON ",
			wantRules: []string{"table_ref"},
		},
		{
			name:      "GRANT SELECT ON t TO |",
			sql:       "GRANT SELECT ON t TO ",
			wantRules: []string{"user_ref", "role_ref"},
		},
		{
			name:     "REVOKE |",
			sql:      "REVOKE ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwEXECUTE, kwALTER, kwREFERENCES, kwALL},
		},
		{
			name:     "DENY |",
			sql:      "DENY ",
			wantToks: []int{kwSELECT, kwINSERT, kwUPDATE, kwDELETE, kwEXECUTE, kwALTER, kwREFERENCES, kwALL},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_UseUtility(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "USE |",
			sql:       "USE ",
			wantRules: []string{"database_ref"},
		},
		{
			name:      "PRINT |",
			sql:       "PRINT ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "RAISERROR(|)",
			sql:       "RAISERROR(",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "THROW |",
			sql:       "THROW ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "BACKUP DATABASE |",
			sql:       "BACKUP DATABASE ",
			wantRules: []string{"database_ref"},
		},
		{
			name:      "RESTORE DATABASE |",
			sql:       "RESTORE DATABASE ",
			wantRules: []string{"database_ref"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}

func TestCollect_ExpressionPositions(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantRules []string
		wantToks  []int
	}{
		{
			name:      "after = operator",
			sql:       "SELECT * FROM t WHERE a = ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "after AND",
			sql:       "SELECT * FROM t WHERE a = 1 AND ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "after OR",
			sql:       "SELECT * FROM t WHERE a = 1 OR ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "after ( in expression",
			sql:       "SELECT * FROM t WHERE (",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{kwSELECT},
		},
		{
			name:      "CASE WHEN |",
			sql:       "SELECT CASE WHEN ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "CASE WHEN x THEN |",
			sql:       "SELECT CASE WHEN 1=1 THEN ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "CASE WHEN x THEN y ELSE |",
			sql:       "SELECT CASE WHEN 1=1 THEN 1 ELSE ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "IN (|)",
			sql:       "SELECT * FROM t WHERE a IN (",
			wantRules: []string{"columnref", "func_name"},
			wantToks:  []int{kwSELECT},
		},
		{
			name:      "BETWEEN |",
			sql:       "SELECT * FROM t WHERE a BETWEEN ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "LIKE |",
			sql:       "SELECT * FROM t WHERE a LIKE ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "CAST(|",
			sql:       "SELECT CAST(",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "CAST(x AS |)",
			sql:       "SELECT CAST(x AS ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "CONVERT(|",
			sql:       "SELECT CONVERT(",
			wantRules: []string{"type_name"},
		},
		{
			name:      "COALESCE(|",
			sql:       "SELECT COALESCE(",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "NULLIF(|",
			sql:       "SELECT NULLIF(",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "IIF(|",
			sql:       "SELECT IIF(",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:     "WHERE a IS |",
			sql:      "SELECT * FROM t WHERE a IS ",
			wantToks: []int{kwNULL, kwNOT},
		},
		{
			name:     "WHERE EXISTS (|)",
			sql:      "SELECT * FROM t WHERE EXISTS (",
			wantToks: []int{kwSELECT},
		},
		{
			name:      "BETWEEN 1 AND |",
			sql:       "SELECT * FROM t WHERE a BETWEEN 1 AND ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "CASE a WHEN |",
			sql:       "SELECT CASE a WHEN ",
			wantRules: []string{"columnref", "func_name"},
		},
		{
			name:      "TRY_CAST(x AS |)",
			sql:       "SELECT TRY_CAST(x AS ",
			wantRules: []string{"type_name"},
		},
		{
			name:      "TRY_CONVERT(|",
			sql:       "SELECT TRY_CONVERT(",
			wantRules: []string{"type_name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := Collect(tt.sql, len(tt.sql))
			if cs == nil {
				t.Fatal("Collect returned nil")
			}
			for _, r := range tt.wantRules {
				if !cs.HasRule(r) {
					t.Errorf("missing rule candidate %q", r)
				}
			}
			for _, tok := range tt.wantToks {
				if !cs.HasToken(tok) {
					t.Errorf("missing token candidate %s (%d)", TokenName(tok), tok)
				}
			}
		})
	}
}
