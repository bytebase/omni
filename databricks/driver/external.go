package driver

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	dbsql "github.com/databricks/databricks-sdk-go/service/sql"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/driver"
)

const (
	// inlineLimitExceeded is how the service's refusal of an INLINE result over
	// 25 MiB starts. The SDK's ExecuteAndWait keeps only the text of a failure.
	inlineLimitExceeded = "Inline byte limit exceeded"

	// storageAttempts is how often a chunk is asked of cloud storage, each time
	// through a new link.
	storageAttempts = 3
	// storageTimeout bounds one attempt, so a connection that stalls is retried.
	storageTimeout = 5 * time.Minute
)

// query runs a statement of a session. Its result is asked for INLINE, which
// takes one request and no access to cloud storage. The service fails a
// statement whose result passes 25 MiB that way, and the result is gone, so a
// statement that only reads runs again with its result left in cloud storage.
// A statement that may write never runs twice.
//
// https://docs.databricks.com/api/workspace/statementexecution/executestatement
func (d *Driver) query(ctx context.Context, statement string, opts driver.QueryOptions) (*statementAnswer, error) {
	request := d.request(statement, opts)
	answer, err := d.execute(ctx, request)
	if err == nil || !strings.Contains(err.Error(), inlineLimitExceeded) {
		return answer, err
	}
	// A statement that cannot be judged read-only keeps the service's error.
	if readOnly, _, judgeErr := dbxanalysis.Engine.ValidateQuery(statement); judgeErr != nil || !readOnly {
		return nil, err
	}
	request.Disposition = dbsql.DispositionExternalLinks
	// The one format both dispositions state, so a cell decodes the same way.
	request.Format = dbsql.FormatJsonArray
	answer, err = d.execute(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("the result is over the inline limit and reading it from cloud storage failed: %w", err)
	}
	return answer, nil
}

// readExternal takes the rows of chunk index from cloud storage, through the
// link data holds. Links last 15 minutes at most and how an expired one fails
// depends on the cloud, so any failure asks the workspace for a new link.
func (a *statementAnswer) readExternal(ctx context.Context, index int, data *dbsql.ResultData) error {
	for attempt := 1; ; attempt++ {
		link, err := linkOf(data, index)
		if err != nil {
			return err
		}
		rows, err := a.storage.fetch(ctx, link)
		if err == nil {
			a.rows, a.next = rows, link.NextChunkIndex
			a.read += int64(len(rows))
			return nil
		}
		err = fmt.Errorf("failed to download result chunk %d: %w", index, err)
		if attempt == storageAttempts || ctx.Err() != nil {
			return err
		}
		if attempt > 1 {
			// A new link did not help, so the link was not the cause.
			select {
			case <-ctx.Done():
				return err
			case <-time.After(time.Second):
			}
		}
		if data, err = a.fetchChunk(ctx, index); err != nil {
			return err
		}
	}
}

// linkOf returns the link to chunk index. An answer may hold links to later
// chunks too; those are asked for again when their turn comes, unexpired.
func linkOf(data *dbsql.ResultData, index int) (dbsql.ExternalLink, error) {
	for _, link := range data.ExternalLinks {
		if link.ChunkIndex == index {
			return link, nil
		}
	}
	return dbsql.ExternalLink{}, fmt.Errorf("no link to result chunk %d", index)
}

// storage downloads result chunks from the cloud storage the service links to.
// It is apart from the SDK's client, which would send the workspace's token.
type storage struct {
	// transport returns the transport that reaches one storage host.
	transport func(host string) (http.RoundTripper, error)

	mu      sync.Mutex
	clients map[string]*http.Client
}

// newStorage reaches storage hosts through cfg's dialer and TLS settings.
func newStorage(cfg driver.Config) *storage {
	return &storage{transport: func(host string) (http.RoundTripper, error) {
		return httpTransport(cfg, host)
	}}
}

// client returns the client for host, built once.
func (s *storage) client(host string) (*http.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if client := s.clients[host]; client != nil {
		return client, nil
	}
	transport, err := s.transport(host)
	if err != nil {
		return nil, err
	}
	client := &http.Client{
		Transport: transport,
		// The TLS settings are this host's and a link's headers may hold a
		// decryption key, so neither follows a redirect elsewhere.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	if s.clients == nil {
		s.clients = map[string]*http.Client{}
	}
	s.clients[host] = client
	return client, nil
}

// close drops the idle connections.
func (s *storage) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, client := range s.clients {
		client.CloseIdleConnections()
	}
}

// fetch downloads the chunk link points at. The URL is itself a credential, so
// no error holds more of it than its host.
func (s *storage) fetch(ctx context.Context, link dbsql.ExternalLink) ([][]string, error) {
	target, err := url.Parse(link.ExternalLink)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" {
		return nil, errors.New("the result link is not an https URL")
	}
	client, err := s.client(target.Hostname())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()
	request := (&http.Request{Method: http.MethodGet, URL: target, Header: http.Header{}}).WithContext(ctx)
	for key, value := range link.HttpHeaders {
		request.Header.Set(key, value)
	}
	response, err := client.Do(request)
	if err != nil {
		// url.Error prints the whole URL.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("cloud storage %s: %w", target.Host, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cloud storage %s answered %d%s", target.Host, response.StatusCode, storageErrorCode(response.Body))
	}
	rows, err := decodeRows(response.Body)
	if err != nil {
		return nil, fmt.Errorf("cloud storage %s: %w", target.Host, err)
	}
	return rows, nil
}

// storageErrorCode reads the code of a storage's error, such as
// " AccessDenied": XML from S3, Azure and GCS, JSON from the storage Databricks
// manages. The rest of the body may repeat the request's credentials.
func storageErrorCode(body io.Reader) string {
	text, err := io.ReadAll(io.LimitReader(body, 64<<10))
	if err != nil {
		return ""
	}
	var failure struct {
		XMLName xml.Name `json:"-"`
		Code    string   `json:"error_code" xml:"Code"`
	}
	if json.Unmarshal(text, &failure) != nil && xml.Unmarshal(text, &failure) != nil || failure.Code == "" {
		return ""
	}
	return " " + failure.Code
}

// decodeRows reads a chunk's JSON array a row at a time, so its text is not
// held beside its rows.
func decodeRows(body io.Reader) ([][]string, error) {
	decoder := json.NewDecoder(body)
	if token, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("unreadable result chunk: %w", err)
	} else if token != json.Delim('[') {
		return nil, errors.New("the result chunk is not a JSON array")
	}
	var rows [][]string
	for decoder.More() {
		var cells []string
		if err := decoder.Decode(&cells); err != nil {
			return nil, fmt.Errorf("unreadable result chunk: %w", err)
		}
		rows = append(rows, cells)
	}
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("unreadable result chunk: %w", err)
	}
	return rows, nil
}
