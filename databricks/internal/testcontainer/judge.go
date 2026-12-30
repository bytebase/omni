package testcontainer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
)

// JudgeParallel is how many statements a recording asks the warehouse about
// at once. Each answer is a round trip or two, and the warehouse bills for the
// time it is awake.
const JudgeParallel = 64

// Judge returns the function that asks the pinned workspace whether it takes a
// statement's syntax (compat.DatabricksVerdict, which runs no statement). It
// fails t unless the workspace is the pin's host and still answers SELECT
// VERSION() as the pin's digest says, so answers of another release are not
// recorded under this one. The function is safe for concurrent use.
func Judge(t testing.TB, pin enginetest.Pin) func(sql string) (string, error) {
	t.Helper()
	host, token := credentials(t, pin)
	w := &warehouse{url: "https://" + host + "/api/2.0/sql/statements", token: token, client: &http.Client{Timeout: 2 * time.Minute}}
	version, err := w.run("SELECT VERSION()")
	if err != nil {
		t.Fatalf("testcontainer: %v", err)
	}
	if version.Status.State != "SUCCEEDED" || version.Result == nil || len(version.Result.DataArray) != 1 || len(version.Result.DataArray[0]) != 1 || version.Result.DataArray[0][0] == nil {
		t.Fatalf("testcontainer: %s did not answer SELECT VERSION()", host)
	}
	release := *version.Result.DataArray[0][0]
	if sum := sha256.Sum256([]byte(release)); "sha256:"+hex.EncodeToString(sum[:]) != pin.Digest {
		t.Fatalf("testcontainer: %s runs %q, which is not what %s pins", host, release, Pins)
	}
	return func(sql string) (string, error) { return compat.DatabricksVerdict(sql, w.ask) }
}

// warehouse sends statements to the pinned SQL warehouse.
type warehouse struct {
	url, token string
	client     *http.Client
}

func (w *warehouse) ask(sql string) (compat.DatabricksAnswer, error) {
	a, err := w.run(sql)
	if err != nil {
		return compat.DatabricksAnswer{}, err
	}
	switch a.Status.State {
	case "SUCCEEDED":
		return compat.DatabricksAnswer{}, nil
	case "FAILED":
		if a.Status.Error == nil {
			return compat.DatabricksAnswer{}, fmt.Errorf("the statement failed with no error")
		}
		return compat.DatabricksAnswer{Failed: true, Message: a.Status.Error.Message}, nil
	default:
		return compat.DatabricksAnswer{}, fmt.Errorf("the statement was left %s", a.Status.State)
	}
}

// run sends one statement and waits for it. A throttled request, or one a
// gateway refused, is sent again. No error it returns holds the token.
func (w *warehouse) run(sql string) (*statementAnswer, error) {
	body, err := json.Marshal(map[string]string{
		"warehouse_id":    WarehouseID,
		"catalog":         Catalog,
		"schema":          "default",
		"statement":       sql,
		"wait_timeout":    "50s",
		"on_wait_timeout": "CANCEL",
	})
	if err != nil {
		return nil, err
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(http.MethodPost, w.url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+w.token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := w.client.Do(req)
		if err != nil {
			return nil, err
		}
		text, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		switch resp.StatusCode {
		case http.StatusOK:
			var a statementAnswer
			if err := json.Unmarshal(text, &a); err != nil {
				return nil, fmt.Errorf("unreadable answer: %w", err)
			}
			if a.Status == nil {
				return nil, fmt.Errorf("an answer with no status")
			}
			return &a, nil
		case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			if attempt < 6 {
				wait := time.Second << attempt
				if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 && s < 60 {
					wait = time.Duration(s) * time.Second
				}
				time.Sleep(wait)
				continue
			}
		}
		return nil, fmt.Errorf("the workspace answered HTTP %d: %.300s", resp.StatusCode, text)
	}
}
