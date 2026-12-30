package testcontainer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
)

// TestRequestAndAnswerRoundTrip keeps the tape's own encoding readable by the
// transport after a recording.
func TestRequestAndAnswerRoundTrip(t *testing.T) {
	text, err := request{Method: "POST", Route: "/api/2.0/sql/statements", Body: `{"statement":"SELECT 1"}`}.text()
	if err != nil {
		t.Fatalf("request text: %v", err)
	}
	var got request
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatalf("unreadable request: %v", err)
	}
	if got.Method != "POST" || got.Route != "/api/2.0/sql/statements" || !strings.Contains(got.Body, "SELECT 1") {
		t.Errorf("request round trip = %+v", got)
	}

	a, err := json.Marshal(answer{Status: 200, ContentType: "application/json", Body: `{"statement_id":"x"}`})
	if err != nil {
		t.Fatalf("answer text: %v", err)
	}
	var decoded answer
	if err := json.Unmarshal(a, &decoded); err != nil {
		t.Fatalf("unreadable answer: %v", err)
	}
	if decoded.Status != 200 || decoded.ContentType != "application/json" || decoded.Body != `{"statement_id":"x"}` {
		t.Errorf("answer round trip = %+v", decoded)
	}
}

// TestNarrowStatementKeepsWhatTheDriverReads drops the service's timings,
// chunks and links, and keeps the state, columns and rows.
func TestNarrowStatementKeepsWhatTheDriverReads(t *testing.T) {
	body := []byte(`{
		"statement_id":"01f1e285-b8ba-1656-acc4-631d2033d907",
		"status":{"state":"SUCCEEDED"},
		"manifest":{"format":"JSON_ARRAY","schema":{"column_count":1,"columns":[{"name":"n","type_text":"INT","type_name":"INT","position":0}]},"total_chunk_count":1,"total_row_count":1,"truncated":false,"chunks":[{"chunk_index":0}]},
		"result":{"chunk_index":0,"row_offset":0,"row_count":1,"data_array":[["1"]],"next_chunk_index":1}
	}`)
	narrowed, ok := narrowStatement(&links{}, body)
	if !ok {
		t.Fatal("narrowStatement refused the answer")
	}
	text := string(narrowed)
	for _, want := range []string{`"state":"SUCCEEDED"`, `"name":"n"`, `"data_array":[["1"]]`, `"truncated":false`, `"next_chunk_index":1`} {
		if !strings.Contains(text, want) {
			t.Errorf("narrowed answer %s does not hold %s", text, want)
		}
	}
	for _, unwanted := range []string{"total_chunk_count", "chunks"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("narrowed answer %s still holds %s", text, unwanted)
		}
	}
}

// TestNarrowResultChunkKeepsTheContinuation keeps a later chunk's rows and
// the index that names the one after it.
func TestNarrowResultChunkKeepsTheContinuation(t *testing.T) {
	body := []byte(`{"chunk_index":1,"row_offset":5250,"row_count":2,"data_array":[["a"],["b"]],"next_chunk_index":2}`)
	narrowed, ok := narrowResultChunk(&links{}, body)
	if !ok {
		t.Fatal("narrowResultChunk refused the answer")
	}
	text := string(narrowed)
	for _, want := range []string{`"chunk_index":1`, `"data_array":[["a"],["b"]]`, `"next_chunk_index":2`} {
		if !strings.Contains(text, want) {
			t.Errorf("narrowed chunk %s does not hold %s", text, want)
		}
	}
}

// TestPresignedLinksHaveStandIns keeps a presigned URL and its headers on the
// live side, which sends them for the stand-in and sends no token.
func TestPresignedLinksHaveStandIns(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("sig") != "secret" || r.Header.Get("X-Key") != "hidden" || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`[["1"]]`))
	}))
	defer storage.Close()

	l := &links{}
	link := `{"external_links":[{"external_link":"` + storage.URL + `/0?sig=secret","http_headers":{"X-Key":"hidden"},"expiration":"2026-12-17T06:00:00Z","next_chunk_index":1}]}`
	statement, ok := narrowStatement(l, []byte(`{"manifest":{"total_row_count":1},"result":`+link+`}`))
	if !ok {
		t.Fatal("narrowStatement refused the answer")
	}
	chunk, ok := narrowResultChunk(l, []byte(link))
	if !ok {
		t.Fatal("narrowResultChunk refused the answer")
	}
	if want := `{"manifest":{"truncated":false,"total_row_count":1},"result":{"external_links":[{"next_chunk_index":1,"external_link":"https://storage.invalid/1"}]}}`; string(statement) != want {
		t.Errorf("narrowed statement = %s, want %s", statement, want)
	}
	if want := `{"external_links":[{"next_chunk_index":1,"external_link":"https://storage.invalid/2"}]}`; string(chunk) != want {
		t.Errorf("narrowed chunk = %s, want %s", chunk, want)
	}

	body, err := l.download("https://storage.invalid/2")
	if err != nil || string(body) != `[["1"]]` {
		t.Errorf("download = %q, %v", body, err)
	}
	if _, err := l.download("https://storage.invalid/3"); err == nil {
		t.Error("a stand-in nothing stands behind was downloaded")
	}
	storage.Close()
	if _, err := l.download("https://storage.invalid/1"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("download from a closed storage = %v, want an error without the URL", err)
	}
}

// TestNarrowTablesSortsByNameAndPosition makes a listing's order the tape's.
func TestNarrowTablesSortsByNameAndPosition(t *testing.T) {
	body := []byte(`{"tables":[
		{"name":"b","columns":[{"name":"z","position":1},{"name":"a","position":0}]},
		{"name":"a","columns":[]}
	]}`)
	narrowed, ok := narrowTables(body)
	if !ok {
		t.Fatal("narrowTables refused the answer")
	}
	var got struct {
		Tables []table `json:"tables"`
	}
	if err := json.Unmarshal(narrowed, &got); err != nil {
		t.Fatalf("unreadable narrowed answer: %v", err)
	}
	if len(got.Tables) != 2 || got.Tables[0].Name != "a" || got.Tables[1].Name != "b" {
		t.Fatalf("tables = %+v, want a then b", got.Tables)
	}
	if got.Tables[1].Columns[0].Name != "a" || got.Tables[1].Columns[1].Name != "z" {
		t.Errorf("columns = %+v, want a then z", got.Tables[1].Columns)
	}
}

// TestNarrowDropsWhatNamesTheAccount holds an answer to what the driver reads: no
// owner, storage path or made-up name reaches a tape.
func TestNarrowDropsWhatNamesTheAccount(t *testing.T) {
	listing, ok := narrowTables([]byte(`{"tables":[{"name":"t","owner":"secret","table_id":"secret","storage_location":"s3://secret","columns":[{"name":"p","partition_index":0}],
		"properties":{"k":"v","io.unitycatalog.tableId":"secret","delta.lastCommitTimestamp":"secret","view.sqlConfig.a":"secret","view.schemaMode":"BINDING"}}]}`))
	if want := `{"tables":[{"name":"t","columns":[{"name":"p","nullable":false,"partition_index":0}],"properties":{"k":"v","view.schemaMode":"BINDING"}}]}`; !ok || string(listing) != want {
		t.Errorf("narrowed listing = %s, want %s", listing, want)
	}
	extended, ok := narrowStatement(&links{}, []byte(`{"manifest":{"schema":{"columns":[{"name":"tableName"},{"name":"information"}]}},"result":{"data_array":[["t","Owner: secret\nTable Constraints: [(p,PRIMARY KEY (a))]\nLocation: s3://secret"],["u","Owner: secret"],[null,null]]}}`))
	if text := string(extended); !ok || strings.Contains(text, "secret") || !strings.Contains(text, `["t","\nTable Constraints: [(p,PRIMARY KEY (a))]\n"],["u",""],[null,null]`) {
		t.Errorf("narrowed SHOW TABLE EXTENDED = %s", text)
	}
	routines, ok := narrowRoutines([]byte(`{"functions":[{"name":"f","owner":"secret","function_id":"secret","created_by":"secret","full_data_type":"INT","properties":"{\"sqlConfig.a\":\"secret\",\"collation\":\"UTF8_LCASE\"}"}]}`))
	if want := `{"functions":[{"name":"f","full_data_type":"INT","properties":"{\"collation\":\"UTF8_LCASE\"}"}]}`; !ok || string(routines) != want {
		t.Errorf("narrowed functions = %s, want %s", routines, want)
	}
	one, ok := narrowRoutine([]byte(`{"name":"f","owner":"secret","input_params":{"parameters":[{"name":"a","position":0,"type_json":"{}","type_name":"INT"}]}}`))
	if want := `{"name":"f","input_params":{"parameters":[{"name":"a","type_json":"{}","position":0}]}}`; !ok || string(one) != want {
		t.Errorf("narrowed function = %s, want %s", one, want)
	}
	session, ok := narrowSession([]byte(`{"session_id":"01f1e285-b8ba-1656-acc4-631d2033d907","user":"secret"}`))
	if !ok || string(session) != `{"session_id":"01f1e285-b8ba-1656-acc4-631d2033d907"}` {
		t.Errorf("narrowed session = %s", session)
	}
}

// TestMadeUpStatementIDHasAStandIn keeps a poll's path consistent with the
// answer that named it, without recording the service's own ID.
func TestMadeUpStatementIDHasAStandIn(t *testing.T) {
	c := codec{}
	real := "01f1e285-b8ba-1656-acc4-631d2033d907"
	standIn := c.StandIn(real, 1)
	if !c.MadeUp().MatchString(standIn) {
		t.Fatalf("stand-in %q does not match the made-up pattern", standIn)
	}
	if standIn == real {
		t.Fatal("stand-in is the service's own ID")
	}
	if got := c.MadeUp().ReplaceAllString(`"statement_id":"`+real+`"`, standIn); !strings.Contains(got, standIn) {
		t.Errorf("replacement = %q, want the stand-in", got)
	}
}

// TestPinNamesTheRecordedWorkspace keeps the constants the tests hand the
// driver from drifting from the pin row the tapes name.
func TestPinNamesTheRecordedWorkspace(t *testing.T) {
	pin, err := enginetest.LoadPin(Pins, Driver)
	if err != nil {
		t.Fatalf("LoadPin: %v", err)
	}
	if !strings.Contains(pin.Tag, "warehouse_id="+WarehouseID) {
		t.Errorf("pin source tag %q does not name warehouse %q", pin.Tag, WarehouseID)
	}
	if !strings.Contains(pin.Tag, "catalog="+Catalog) {
		t.Errorf("pin source tag %q does not name catalog %q", pin.Tag, Catalog)
	}
}

func TestNarrowPlan(t *testing.T) {
	plan := "== Parsed Logical Plan ==\n'UnresolvedRelation [t]\n\n== Analyzed Logical Plan ==\na: int, u: string\nWithCTE\n" +
		":- CTERelationDef 41, false\n:  +- Project [a#97, me@secret.com AS u#99]\n:     +- SubqueryAlias c.s.v\n:        +- View (`c`.`s`.`v`, [a#97])\n" +
		":           +- Relation c.s.t[a#97L] parquet, s3://secret\nOwner: secret\nLocation: s3://secret\n\n+- CTERelationRef 41, true, [a#97]\n" +
		"== Optimized Logical Plan ==\nRelation secret"
	want := "== Analyzed Logical Plan ==\nWithCTE\n:- CTERelationDef 1, false\n:  +- Project [a#2, user@example.com AS u#3]\n:     +- SubqueryAlias c.s.v\n" +
		":        +- View (`c`.`s`.`v`, [a#2])\n:           +- Relation c.s.t[a#2L]\n+- CTERelationRef 1, true, [a#2]"
	if got := narrowPlan(plan); got != want {
		t.Errorf("narrowPlan = %q, want %q", got, want)
	}
	if got := narrowPlan("== Physical Plan ==\nLocalTableScan [a#97]"); got != "== Physical Plan ==\nLocalTableScan [a#0]" {
		t.Errorf("a physical plan is %q", got)
	}
}
