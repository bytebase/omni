// Command docsfunctions records the built-in functions Snowflake's function
// index (https://docs.snowflake.com/en/sql-reference/functions-all) lists in
// snowflake/internal/builtins/functions.tsv, which completion offers by name. Run it
// from the repo root to bump the list:
//
//	go run ./snowflake/completion/cmd/docsfunctions
//
// With -page it reads a saved copy of the index instead of the network. The
// file's pin header holds the index URL, the SHA-256 of the rows it wrote,
// and the date it read them; the date moves only when the rows do.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const indexURL = "https://docs.snowflake.com/en/sql-reference/functions-all"

func main() {
	page := flag.String("page", "", "a saved copy of the function index; the network when empty")
	out := flag.String("out", "snowflake/internal/builtins/functions.tsv", "the file to write")
	date := flag.String("date", "", "the date to pin when the rows change; today when empty")
	flag.Parse()

	body, err := read(*page)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := functionRows(body)
	if err != nil {
		log.Fatal(err)
	}
	text, err := render(*out, rows, *date)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeFile(*out, text); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d functions\n", len(rows))
}

func writeFile(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o644)
}

func read(page string) (string, error) {
	if page != "" {
		b, err := os.ReadFile(page)
		return string(b), err
	}
	req, err := http.NewRequest(http.MethodGet, indexURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "omni-docsfunctions")
	resp, err := (&http.Client{Timeout: time.Minute}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", indexURL, resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

var (
	indexRow = regexp.MustCompile(`(?s)<tr><td><a href="[^"]*">(.*?)</a></td><td>(.*?)</td><td>(.*?)</td></tr>`)
	tag      = regexp.MustCompile(`<[^>]*>`)
	space    = regexp.MustCompile(`\s+`)
	name     = regexp.MustCompile(`^[A-Z_][A-Z0-9_$]*$`)
	variant  = regexp.MustCompile(`^(.*?) \(([^()]*)\)$`)
)

// also holds the functions an index entry stands for without naming them: those
// it writes with a *, and the other spellings that only a function's own page
// gives. A real account has each of them.
var also = map[string]string{
	"ARRAY_AGG":                              "ARRAYAGG",
	"AS_TIMESTAMP_*":                         "AS_TIMESTAMP_LTZ AS_TIMESTAMP_NTZ AS_TIMESTAMP_TZ",
	"BITAND":                                 "BIT_AND",
	"BITAND_AGG":                             "BITANDAGG BIT_ANDAGG BIT_AND_AGG",
	"BITNOT":                                 "BIT_NOT",
	"BITOR":                                  "BIT_OR",
	"BITOR_AGG":                              "BITORAGG BIT_ORAGG BIT_OR_AGG",
	"BITSHIFTLEFT":                           "BIT_SHIFTLEFT",
	"BITSHIFTRIGHT":                          "BIT_SHIFTRIGHT",
	"BITXOR":                                 "BIT_XOR",
	"BITXOR_AGG":                             "BITXORAGG BIT_XORAGG BIT_XOR_AGG",
	"DATE_FROM_PARTS":                        "DATEFROMPARTS",
	"[ NOT ] EQUAL_NULL":                     "EQUAL_NULL",
	"IS_TIMESTAMP_*":                         "IS_TIMESTAMP_LTZ IS_TIMESTAMP_NTZ IS_TIMESTAMP_TZ",
	"OBJECT_AGG":                             "OBJECTAGG",
	"QUERY_HISTORY , QUERY_HISTORY_BY_*":     "QUERY_HISTORY_BY_SESSION QUERY_HISTORY_BY_USER QUERY_HISTORY_BY_WAREHOUSE",
	"REGEXP_SUBSTR_ALL":                      "REGEXP_EXTRACT_ALL",
	"ST_GEOGRAPHYFROMWKB":                    "ST_GEOGFROMEWKB ST_GEOGFROMWKB ST_GEOGRAPHYFROMEWKB",
	"ST_GEOGRAPHYFROMWKT":                    "ST_GEOGFROMEWKT ST_GEOGFROMTEXT ST_GEOGFROMWKT ST_GEOGRAPHYFROMEWKT ST_GEOGRAPHYFROMTEXT",
	"ST_GEOMETRYFROMWKB":                     "ST_GEOMETRYFROMEWKB ST_GEOMFROMEWKB ST_GEOMFROMWKB",
	"ST_GEOMETRYFROMWKT":                     "ST_GEOMETRYFROMEWKT ST_GEOMETRYFROMTEXT ST_GEOMFROMEWKT ST_GEOMFROMTEXT ST_GEOMFROMWKT",
	"TIME_FROM_PARTS":                        "TIMEFROMPARTS",
	"TIMESTAMP_FROM_PARTS":                   "TIMESTAMPFROMPARTS TIMESTAMPLTZFROMPARTS TIMESTAMPNTZFROMPARTS TIMESTAMPTZFROMPARTS TIMESTAMP_LTZ_FROM_PARTS TIMESTAMP_NTZ_FROM_PARTS TIMESTAMP_TZ_FROM_PARTS",
	"TO_TIMESTAMP / TO_TIMESTAMP_*":          "TO_TIMESTAMP_LTZ TO_TIMESTAMP_NTZ TO_TIMESTAMP_TZ",
	"TRY_TO_TIMESTAMP / TRY_TO_TIMESTAMP_*":  "TRY_TO_TIMESTAMP_LTZ TRY_TO_TIMESTAMP_NTZ TRY_TO_TIMESTAMP_TZ",
	"VECTOR_TRUNCATE":                        "VECTOR_TRUNC",
	"YEAR* / DAY* / WEEK* / MONTH / QUARTER": "YEAR YEAROFWEEK YEAROFWEEKISO DAY DAYOFMONTH DAYOFWEEK DAYOFWEEKISO DAYOFYEAR WEEK WEEKISO WEEKOFYEAR",
}

// schemas holds the schema of the functions whose bare name an account does not
// know and whose index entry does not say so.
var schemas = map[string]string{
	"INFORMATION_SCHEMA": "APPLICATION_CONFIGURATION_VALUE_HISTORY GET_TABLE_VERSIONS GET_TABLE_VERSION_REFS " +
		"ICEBERG_TABLE_FILES ICEBERG_TABLE_FILE_REGISTRATION_HISTORY ICEBERG_TABLE_SNAPSHOT_REFRESH_HISTORY " +
		"REST_EVENT_HISTORY REPLICATION_GROUP_LAG_HISTORY SEMANTIC_VIEW_MATERIALIZATION_REFRESH_HISTORY " +
		"STORAGE_LIFECYCLE_POLICY_HISTORY",
	"SNOWFLAKE.ACCOUNT_USAGE":    "TAG_REFERENCES_WITH_LINEAGE",
	"SNOWFLAKE.ALERT":            "GET_CONDITION_QUERY_UUID LAST_SUCCESSFUL_SCHEDULED_TIME SCHEDULED_TIME",
	"SNOWFLAKE.CORE":             "GET_CONTACTS",
	"SNOWFLAKE.DATA_PRIVACY":     "CUMULATIVE_PRIVACY_LOSSES ESTIMATE_REMAINING_DP_AGGREGATES",
	"SNOWFLAKE.LOCAL":            "DATA_QUALITY_MONITORING_EXPECTATION_STATUS DATA_QUALITY_MONITORING_RESULTS",
	"SNOWFLAKE.NOTIFICATION":     "APPLICATION_JSON EMAIL_INTEGRATION_CONFIG INTEGRATION SANITIZE_WEBHOOK_CONTENT TEXT_HTML TEXT_PLAIN",
	"SNOWFLAKE.SNOWPARK":         "GET_ANACONDA_PACKAGES_REPODATA SHOW_PYTHON_PACKAGES_DEPENDENCIES",
	"SNOWFLAKE.SNOWPARK_CONNECT": "GET_SPARK_APPLICATION_HISTORY",
	"SNOWFLAKE.SPCS":             "GET_JOB_HISTORY",
}

// function is a row of functions.tsv.
type function struct {
	name    string
	schema  string // the schema it is called with, empty for a bare name
	summary string
}

// functionRows returns the functions the index lists. An index entry can name
// several (LENGTH, LEN) and a variant in parentheses (AI_COMPLETE (Single
// string)), which can be the schema instead (CLASSIFY_TEXT (SNOWFLAKE.CORTEX)).
// The data metric functions and the ones of SYS_CONTEXT, which no query calls,
// are left out.
func functionRows(body string) ([]function, error) {
	matches := indexRow.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no rows in the function index; has its layout changed?")
	}
	schemaOf := map[string]string{}
	for schema, names := range schemas {
		for _, name := range strings.Fields(names) {
			schemaOf[name] = schema
		}
	}
	seen := map[string]bool{}
	var rows []function
	for _, m := range matches {
		entry, summary := clean(m[1]), clean(m[2])
		if strings.HasSuffix(entry, "— Obsoleted") {
			continue
		}
		entry = strings.TrimSuffix(entry, " — Deprecated")
		schema := ""
		if strings.Contains(m[3], "/info-schema") {
			schema = "INFORMATION_SCHEMA"
		}
		add := func(name, schema string) {
			if of := schemaOf[name]; of != "" && schema == "" {
				schema = of
			}
			if !seen[schema+"."+name] {
				seen[schema+"."+name] = true
				rows = append(rows, function{name: name, schema: schema, summary: summary})
			}
		}
		for _, part := range strings.FieldsFunc(entry, func(r rune) bool { return r == ',' || r == '/' }) {
			part, of := strings.TrimSpace(part), schema
			if v := variant.FindStringSubmatch(part); v != nil {
				if namespaced(v[2]) {
					continue
				}
				part = v[1]
				if strings.HasPrefix(v[2], "SNOWFLAKE.") {
					of = v[2]
				}
			}
			if name.MatchString(part) {
				add(part, of)
			}
		}
		for _, name := range strings.Fields(also[entry]) {
			add(name, schema)
		}
	}
	return rows, nil
}

func namespaced(paren string) bool {
	return strings.Contains(paren, "namespace") || strings.Contains(paren, "system data metric function") ||
		strings.Contains(paren, "SYS_CONTEXT")
}

func clean(s string) string {
	s = html.UnescapeString(tag.ReplaceAllString(s, ""))
	return strings.TrimSpace(space.ReplaceAllString(s, " "))
}

// render returns the file for rows, keeping the pinned date of out when the
// rows are the same.
func render(out string, rows []function, date string) (string, error) {
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(r.name + "\t" + r.schema + "\t" + r.summary + "\n")
	}
	sum := sha256.Sum256([]byte(b.String()))
	digest := "sha256:" + hex.EncodeToString(sum[:])
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
		if old, err := os.ReadFile(out); err == nil {
			if pin, ok := readPin(string(old)); ok && pin.digest == digest {
				date = pin.date
			}
		}
	}
	return header(digest, date) + b.String(), nil
}

func header(digest, date string) string {
	return "# Snowflake's built-in functions, with the schema of those an account does not\n" +
		"# know by a bare name and the summary the function index gives, written by\n" +
		"# snowflake/completion/cmd/docsfunctions.\n" +
		"# Do not edit it: run the command again to bump the pin.\n" +
		"# pin: " + indexURL + " " + digest + " " + date + "\n" +
		"# columns: name, schema, summary\n"
}

type pin struct{ digest, date string }

func readPin(text string) (pin, bool) {
	for _, line := range strings.Split(text, "\n") {
		if f := strings.Fields(strings.TrimPrefix(line, "# pin: ")); strings.HasPrefix(line, "# pin: ") && len(f) == 3 {
			return pin{digest: f[1], date: f[2]}, true
		}
	}
	return pin{}, false
}
