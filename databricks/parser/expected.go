package parser

import (
	"slices"
	"strings"
)

// Expectation is what the grammar takes at the end of a statement cut short.
type Expectation struct {
	// Keywords are the words the grammar reads there as its own, upper case and
	// sorted. A word it would read as a name, as it does nearly every keyword of
	// Databricks SQL where a name fits, is not one of them.
	Keywords []string
	// NoName says that a name does not fit there. It is false too when the
	// parser refuses the text before its end.
	NoName bool
}

// ExpectedAt returns what the grammar takes at the end of prefix, the start of
// a statement cut where a caret is.
//
// It asks the parser: it parses prefix with a word after it and reads whether
// the parser took the word, and as a name or as a keyword (Parser.advance,
// Parser.advanceName). Most clauses are recognized by more than their first
// word, since Databricks SQL reserves almost none of them, so a word is tried
// with what completes it (wordTails).
func ExpectedAt(prefix string) Expectation {
	toks, err := lex(prefix)
	if err != nil || slices.ContainsFunc(toks, func(t Token) bool { return t.Kind == tokInvalid }) {
		return Expectation{}
	}
	toks = toks[:len(toks)-1] // EOF
	c := &cut{text: prefix, toks: toks}
	for _, b := range slices.Backward(openBrackets(toks)) {
		if b == tokLParen {
			c.closers += ")"
		} else {
			c.closers += "]"
		}
	}

	name := &probe{at: len(toks), phrases: map[string][]string{}}
	past, at := c.run(name, "omni_name")
	out := Expectation{NoName: at || past && name.word != takenAsName}
	// Whether a name fits can depend on what follows it: ON TABLE t TO x, or a
	// column list before an INSERT's query. TIMESTAMP AS OF takes a call alone.
	for _, rest := range []string{" TO x" + c.closers, c.closers + " SELECT 1", "()" + c.closers} {
		w := &probe{at: len(toks)}
		followed := &cut{text: prefix, toks: toks, closers: rest}
		if past, _ := followed.run(w, "omni_name"); past && w.word == takenAsName {
			out.NoName = false
		}
	}

	// The word before may be a clause's keyword or a name, and each reading has
	// its own words after it: SELECT a FROM reads FROM as the alias of a before
	// WHERE. Only the keyword's are wanted.
	byRole := map[taken][]string{}
	try := func(word string, tails []string) {
		var asName bool
		for _, tail := range tails {
			w := &probe{at: len(toks)}
			if past, _ := c.run(w, word+tail); !past || w.word != takenAsKeyword {
				continue
			}
			if w.before == takenAsName {
				asName = true
				continue
			}
			byRole[takenAsKeyword] = append(byRole[takenAsKeyword], word)
			return
		}
		if asName {
			byRole[takenAsName] = append(byRole[takenAsName], word)
		}
	}
	words := make(map[string][]string, len(keywords))
	for word := range keywords {
		words[word] = wordTails[word]
	}
	for word, tails := range wordTails {
		words[word] = tails
	}
	for word, tails := range name.phrases {
		words[word] = slices.Concat(words[word], tails)
	}
	for word, tails := range words {
		try(word, slices.Concat(tails, anyTails))
	}
	if len(toks) == 0 || !toks[len(toks)-1].Kind.isKeyword() || len(toks) > 1 && toks[len(toks)-2].Kind == tokDot {
		out.Keywords = slices.Concat(byRole[takenAsKeyword], byRole[takenAsName])
	} else if out.Keywords = byRole[takenAsKeyword]; out.Keywords == nil && !(past && name.word == takenAsName && name.before == takenAsKeyword) {
		out.Keywords = byRole[takenAsName]
	}
	slices.Sort(out.Keywords)
	return out
}

// anyTails complete a word wordTails does not hold.
var anyTails = []string{" x", "", " (x)"}

// wordTails hold what follows a word where the grammar looks past it before it
// reads it as a keyword.
var wordTails = map[string][]string{
	"LOCATION":        {" x RENAME TO x", " x TO x", " 'x'"},
	"USE":             {" x", " CATALOG ON x TO x"},
	"WHERE":           {" x = 1", " x = 1 SELECT x"},
	"CREDENTIAL":      {" x RENAME TO x", " x TO x", " x"},
	"FLOW":            {" x AS INSERT INTO x SELECT x", " INSERT BY NAME SELECT x"},
	"TIME":            {" ZONE LOCAL", " '10:00'"},
	"SCHEDULE":        {" EVERY 1 DAY", " CRON 'x'"},
	"DIRECTORY":       {" 'x' SELECT x"},
	"PRIMARY":         {" KEY (x)", " KEY"},
	"INTO":            {" x SELECT x", " x USING x ON x WHEN MATCHED THEN DELETE", " x FROM 'x' FILEFORMAT = x"},
	"METASTORE":       {" TO x GRANT EXECUTE FOR SCHEMAS", " TO x"},
	"EXPECT":          {" (x)"},
	"CONSTRAINT":      {" x CHECK (x)", " x EXPECT (x)", " x PRIMARY KEY (x)"},
	"ALL":             {" SELECT x", " x", ""},
	"ALTER":           {" TABLE x ADD COLUMN x INT", " COLUMN x TYPE INT", " x TYPE INT"},
	"ANTI":            {" JOIN x"},
	"APPLY":           {" CHANGES INTO x FROM x KEYS (x) SEQUENCE BY x"},
	"ARRAY":           {"<INT>", " x"},
	"AS":              {" x", " (x)", " SELECT x", " OF 1", " JSON", " x)", " rcfile", " INT"},
	"BY":              {" x", " NAME SELECT x", " (x)"},
	"CASE":            {" WHEN x THEN x END"},
	"CATALOG":         {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"CLONE":           {" x"},
	"CLUSTER":         {" BY x", " BY (x)"},
	"CONNECTION":      {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"CONVERT":         {" TO DELTA x"},
	"COPY":            {" INTO x FROM 'x' FILEFORMAT = x", " * AS SELECT x"},
	"CREATE":          {" TABLE x (x INT)", " TABLE x", " (x)"},
	"CROSS":           {" JOIN x"},
	"DATABASE":        {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"DATE":            {"", " '2020-01-01'"},
	"DENY":            {" SELECT ON x TO x"},
	"DISTRIBUTE":      {" BY x"},
	"ESCAPE":          {" 'x'"},
	"EXCEPT":          {" SELECT x", " (x)"},
	"EXISTS":          {" (SELECT x)", " x"},
	"EXTERNAL":        {" LOCATION x URL 'x' WITH (STORAGE CREDENTIAL x)", " TABLE x (x INT)", " VOLUME x LOCATION 'x'", " LOCATION x"},
	"FILTER":          {" (WHERE x)"},
	"FOR":             {" VERSION AS OF 1", " x IN (1)", " x AS SELECT 1 DO", " COLUMNS x", " x"},
	"FOREIGN":         {" CATALOG x USING CONNECTION x", " KEY (x) REFERENCES x"},
	"FROM":            {" x", " x SELECT x", " (SELECT x)", ""},
	"FSCK":            {" REPAIR TABLE x"},
	"FULL":            {" JOIN x", " x", ""},
	"FUNCTION":        {" x() RETURN 1", " x", " x TO x"},
	"GENERATE":        {" x FOR TABLE x"},
	"GET":             {" 'x' TO 'x'"},
	"GLOBAL":          {" TEMPORARY VIEW x AS SELECT x"},
	"GRANT":           {" SELECT ON x TO x", " SELECT FOR TABLES"},
	"GROUP":           {" BY x", " (ORDER BY x)", " x", " x ADD USER x"},
	"GROUPING":        {" SETS ((x))"},
	"IF":              {" EXISTS x", " NOT EXISTS x (x INT)", " NOT EXISTS x AS SELECT x", " NOT EXISTS x", " x THEN SELECT 1", " NOT EXISTS x() RETURN 1"},
	"IN":              {" (x)", " x", ""},
	"INNER":           {" JOIN x"},
	"INSERT":          {" INTO x SELECT x", " *", " (x) VALUES (x)"},
	"INTERSECT":       {" SELECT x"},
	"INTERVAL":        {" 1 DAY"},
	"IS":              {" NULL", " x"},
	"LATERAL":         {" VIEW x(x) x AS x", " (SELECT x)", " x(x)"},
	"LEFT":            {" JOIN x"},
	"MAP":             {"<INT, INT>", " x USING 'x'"},
	"MATCHED":         {" THEN DELETE", " THEN INSERT *", " BY SOURCE THEN DELETE"},
	"MATCH_RECOGNIZE": {" (PATTERN (x) DEFINE x AS x)"},
	"MATERIALIZED":    {" VIEW x AS SELECT x", " VIEW x SET TAGS ('x' = 'x')", " VIEW x"},
	"MINUS":           {" SELECT x"},
	"NATURAL":         {" JOIN x"},
	"NOCOPY":          {" * AS SELECT x"},
	"NOT":             {" x", " IN (x)", " NULL", " EXISTS x", " MATCHED THEN INSERT *"},
	"QUALIFY":         {" x = 1"},
	"OUTER":           {" JOIN x"},
	"AGGREGATE":       {" count(*)"},
	"NULLS":           {" FIRST"},
	"ON":              {" x = x", " x"},
	"OPTIMIZE":        {" x"},
	"OR":              {" x", " REPLACE TABLE x (x INT)", " REPLACE x INT", " REFRESH STREAMING TABLE x"},
	"ORDER":           {" BY x"},
	"OVER":            {" (ORDER BY x)"},
	"PARTITION":       {" (x = 1)", " BY x", " (x)"},
	"PATTERN":         {" (x) DEFINE x AS x"},
	"PIVOT":           {" (x(x) FOR x IN (1))"},
	"POLICY":          {" x ON SCHEMA x TO x GRANT EXECUTE FOR SCHEMAS", " x ON METASTORE", " x"},
	"PROCEDURE":       {" x() LANGUAGE SQL AS BEGIN SELECT 1; END", " x"},
	"PROVIDER":        {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"PUT":             {" 'x' INTO 'x'"},
	"RANGE":           {" BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW"},
	"RECIPIENT":       {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"RECURSIVE":       {" x AS (SELECT x) SELECT x"},
	"REFRESH":         {" STREAMING TABLE x", " TABLE x", " x"},
	"REMOVE":          {" 'x'"},
	"REORG":           {" TABLE x APPLY (PURGE)"},
	"REPLACE":         {" TABLE x (x INT)", " x INT", " WHERE x = 1 SELECT x", " USING (x) SELECT x"},
	"RESTORE":         {" TABLE x TO VERSION AS OF 1"},
	"REVOKE":          {" SELECT ON x FROM x"},
	"RIGHT":           {" JOIN x"},
	"ROWS":            {" BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW", ")", ""},
	"SCHEMA":          {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x", " EVOLUTION", " BINDING"},
	"SELECT":          {" x"},
	"SEMI":            {" JOIN x"},
	"SHARE":           {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x", " x ADD TABLE x"},
	"SORT":            {" BY x"},
	"STREAM":          {" x", " x(x)"},
	"STREAMING":       {" TABLE x", " TABLE x ADD COLUMN x INT"},
	"STRUCT":          {"<x: INT>", "(x)"},
	"SYSTEM_TIME":     {" AS OF 1"},
	"TABLE":           {" x", " (x)", " x SELECT x", " x (x INT)", " x ADD COLUMN x INT", " x TO x", " x x", " IF EXISTS x", ""},
	"TABLESAMPLE":     {" (1 PERCENT)"},
	"TEMP":            {" VIEW x AS SELECT x", " TABLE x", " FUNCTION x() RETURN 1"},
	"TEMPORARY":       {" VIEW x AS SELECT x", " TABLE x", " FUNCTION x() RETURN 1"},
	"THEN":            {" x END", " DELETE", " INSERT *", " x", " SELECT 1"},
	"TIMESTAMP":       {" AS OF 1", " '2020-01-01'"},
	"UNDROP":          {" TABLE x"},
	"UNION":           {" SELECT x", " ALL SELECT x"},
	"UNPIVOT":         {" (x FOR x IN (x))"},
	"USING":           {" (x)", " x ON x = x", " x"},
	"VACUUM":          {" x"},
	"VALUES":          {" (1)", " (x)"},
	"VERSION":         {" AS OF 1"},
	"VIEW":            {" x AS SELECT x", " x SET TAGS ('x' = 'x')", " x TO x", " x x", " x"},
	"VOLUME":          {" x", " x SET TAGS ('x' = 'x')", " x RENAME TO x", " x TO x", " x x", " IF EXISTS x", " x OWNER TO x"},
	"WHEN":            {" x THEN x END", " MATCHED THEN DELETE", " NOT MATCHED THEN INSERT *", " x THEN x"},
	"WINDOW":          {" x AS (ORDER BY x)"},
	"WITH":            {" x AS (SELECT x) SELECT x", " (x)", " ROLLUP", " CUBE", " SCHEMA EVOLUTION INTO x SELECT x", " x", ""},
	"WITHIN":          {" GROUP (ORDER BY x)"},
}

// probe watches how the parser takes one token and the one before it.
type probe struct {
	at           int // index of the token
	word, before taken
	// phrases collects, when not nil, the words the parser compares with the
	// token, each with the words it wants after it.
	phrases map[string][]string
}

type taken int

const (
	notTaken taken = iota
	takenAsName
	takenAsKeyword
)

// cut is a statement cut short: its text and tokens, and the brackets that
// close those it leaves open.
type cut struct {
	text    string
	toks    []Token
	closers string
}

// run parses the statement with words after it, and reports whether the parser
// got past the first of them, or stopped at it.
func (c *cut) run(w *probe, words string) (past, at bool) {
	start := len(c.text) + 1
	src := c.text + " " + words + c.closers
	rest, err := lex(src[start:])
	if err != nil {
		return false, false
	}
	for i := range rest {
		rest[i].Start += start
		rest[i].End += start
	}
	all := slices.Concat(c.toks, rest)
	if n := len(c.toks); n > 0 && all[n-1].Kind == tokPipe && startsPipeStage(all[n]) {
		all[n-1].Kind = tokOperatorPipe
	}
	p := &Parser{src: src, toks: all, probe: w}
	_, err = p.parseTopLevelStatement()
	if err == nil {
		return p.pos > w.at, p.pos == w.at
	}
	pe, ok := err.(*ParseError)
	return ok && pe.Position > start, ok && pe.Position == start
}

// take records how the parser read the current token.
func (p *Parser) take(as taken) {
	if p.probe == nil || p.gtPending > 0 {
		return
	}
	switch p.pos {
	case p.probe.at:
		p.probe.word = as
	case p.probe.at - 1:
		p.probe.before = as
	}
}

// compare records that the parser compares the coming tokens with words.
func (p *Parser) compare(words []string) {
	if p.probe == nil || p.probe.phrases == nil || p.gtPending > 0 {
		return
	}
	k := p.probe.at - p.pos
	if k < 0 || k >= len(words) {
		return
	}
	for i, w := range words[:k] {
		if !isWord(p.toks[p.pos+i], w) {
			return
		}
	}
	tail := ""
	if k+1 < len(words) {
		tail = " " + strings.Join(words[k+1:], " ")
	}
	if tails := p.probe.phrases[words[k]]; !slices.Contains(tails, tail+" x") {
		p.probe.phrases[words[k]] = append(tails, tail+" x", tail)
	}
}

// openBrackets returns the brackets toks leave open.
func openBrackets(toks []Token) []TokenKind {
	var open []TokenKind
	for _, t := range toks {
		switch t.Kind {
		case tokLParen, tokLBracket:
			open = append(open, t.Kind)
		case tokRParen, tokRBracket:
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		}
	}
	return open
}
