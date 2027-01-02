package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// databaseName is the one database an Elasticsearch cluster is reported as.
// Bytebase named it "node" and left the naming to a later question.
const databaseName = "node"

// SyncInstance reads the server version, the cluster's indices and its users.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch version from Elasticsearch server: %w", err)
	}

	dbMetadata, err := d.SyncDatabase(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch indices from Elasticsearch server: %w", err)
	}

	instanceRoles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}

	return &driver.Instance{
		Version:   version,
		Databases: []*metadatapb.DatabaseSchemaMetadata{dbMetadata},
		Roles:     instanceRoles,
	}, nil
}

// SyncDatabase reads the cluster's indices and data streams, with the
// document count and data size each reports, and their aliases. An index carries
// the body of the request that creates it. A data stream
// is a table named for the stream, since a request reads it by that name and a
// masking policy must name it; its backing indices are hidden and stay out.
// Tables are ordered by name: the cat API's order is the server's, and the
// metadata and its golden must hold one order.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	indices, err := d.getIndices(ctx)
	if err != nil {
		return nil, err
	}
	aliases, err := d.getAliases(ctx, indices)
	if err != nil {
		return nil, err
	}
	return &metadatapb.DatabaseSchemaMetadata{
		Name: databaseName,
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables:   indices,
			Synonyms: aliases,
		}},
	}, nil
}

// aliasesRoute lists every index's aliases.
const aliasesRoute = "/_alias"

// aliasesResult is the part of one index's _alias entry the sync reads.
type aliasesResult struct {
	Aliases map[string]json.RawMessage `json:"aliases"`
}

// getAliases reads the aliases of the synced indices. An alias is another
// name a request may read an index by, which the engine resolves when it is
// used, so each is a synonym: one per index or data stream the alias names,
// ordered by alias and then target. An alias of an index the sync leaves out
// (a hidden one, a data stream's backing index) is left out with it.
func (d *Driver) getAliases(ctx context.Context, indices []*metadatapb.TableMetadata) ([]*metadatapb.SynonymMetadata, error) {
	resp, err := d.client.Do(ctx, http.MethodGet, aliasesRoute, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list aliases: %w", err)
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list aliases: %w", err)
	}
	var results map[string]aliasesResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("failed to parse Elasticsearch aliases response: %s: %w", truncate(body, 500), err)
	}
	var synonyms []*metadatapb.SynonymMetadata
	for _, index := range indices {
		for alias := range results[index.Name].Aliases {
			synonyms = append(synonyms, &metadatapb.SynonymMetadata{Name: alias, TargetName: index.Name})
		}
	}
	slices.SortFunc(synonyms, func(a, b *metadatapb.SynonymMetadata) int {
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.TargetName, b.TargetName)
	})
	return synonyms, nil
}

// versionResult is the part of the root document getVersion reads.
type versionResult struct {
	Version struct {
		Number string `json:"number"`
	} `json:"version"`
}

// getVersion reads the endpoint's version from its root document.
func (d *Driver) getVersion(ctx context.Context) (string, error) {
	resp, err := d.client.Do(ctx, http.MethodGet, "/", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result versionResult
	if err := json.Unmarshal(body, &result); err != nil {
		// Include response body to help debug parsing issues
		return "", fmt.Errorf("failed to parse version response: %s: %w", truncate(body, 500), err)
	}
	return result.Version.Number, nil
}

// indicesResult is the part of one _cat/indices entry the sync reads.
type indicesResult struct {
	IndexSize string `json:"store.size"`
	DocsCount string `json:"docs.count"`
	Index     string `json:"index"`
}

// indexResult is what the endpoint states of one index, each part as the request
// that creates an index takes it.
type indexResult struct {
	Aliases  json.RawMessage            `json:"aliases"`
	Mappings json.RawMessage            `json:"mappings"`
	Settings map[string]json.RawMessage `json:"settings"`
}

// indicesRoute reads every index, closed ones included. It leaves out a hidden one
// unless an alias of it is not hidden. No index is hidden before Elasticsearch 7.7.
//
// Ref: https://www.elastic.co/guide/en/elasticsearch/reference/7.17/multi-index.html (expand_wildcards)
const indicesRoute = "/*?expand_wildcards=open,closed&flat_settings=true"

// madeSettings are the settings the endpoint gives an index, and refuses in the
// request that creates one.
var madeSettings = []string{
	"index.creation_date",
	"index.provided_name",
	"index.uuid",
	"index.verified_before_close",
	"index.version.created",
	"index.version.upgraded",
}

// getDefinitions returns the body of the request that creates each index that is
// not hidden, by the index's name.
func (d *Driver) getDefinitions(ctx context.Context) (map[string]string, error) {
	resp, err := d.client.Do(ctx, http.MethodGet, indicesRoute, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get index definitions: %w", err)
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get index definitions: %w", err)
	}
	var results map[string]indexResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("failed to parse index definitions response: %w", err)
	}
	definitions := make(map[string]string, len(results))
	for name, index := range results {
		if string(index.Settings["index.hidden"]) == `"true"` {
			continue
		}
		for _, setting := range madeSettings {
			delete(index.Settings, setting)
		}
		definition, err := json.Marshal(index)
		if err != nil {
			return nil, fmt.Errorf("index %s: %w", name, err)
		}
		definitions[name] = string(definition)
	}
	return definitions, nil
}

// catIndicesRoute lists every index the cat API reports: the indices a
// wildcard reaches and the backing indices of each data stream it reaches,
// hidden as those are.
const catIndicesRoute = "/_cat/indices?format=json&pretty"

// getIndices reads every index's name, definition, document count and data size,
// hidden ones left out, and every data stream's, summed over its backing indices.
func (d *Driver) getIndices(ctx context.Context) ([]*metadatapb.TableMetadata, error) {
	definitions, err := d.getDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	dataStreams, err := d.getDataStreams(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := d.client.Do(ctx, http.MethodGet, catIndicesRoute, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list indices: %w", err)
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list indices: %w", err)
	}
	var results []indicesResult
	if err := json.Unmarshal(body, &results); err != nil {
		// Include response body to help debug parsing issues
		return nil, fmt.Errorf("failed to parse Elasticsearch indices response: %s: %w", truncate(body, 500), err)
	}

	streamOf := map[string]*metadatapb.TableMetadata{}
	var tables []*metadatapb.TableMetadata
	for _, stream := range dataStreams {
		if stream.Hidden {
			continue
		}
		// An index template makes a data stream, and the sync does not read those.
		table := &metadatapb.TableMetadata{Name: stream.Name, SkipDump: true}
		tables = append(tables, table)
		for _, index := range stream.Indices {
			streamOf[index.IndexName] = table
		}
	}
	for _, m := range results {
		stream := streamOf[m.Index]
		definition, ok := definitions[m.Index]
		if stream == nil && !ok {
			continue
		}
		dataSize, err := unitConversion(m.IndexSize)
		if err != nil {
			return nil, err
		}
		docCount, err := parseDocCount(m.DocsCount)
		if err != nil {
			return nil, err
		}
		if stream != nil {
			stream.DataSize += dataSize
			stream.RowCount += docCount
			continue
		}
		tables = append(tables, &metadatapb.TableMetadata{
			Name:          m.Index,
			DataSize:      dataSize,
			RowCount:      docCount,
			CreateOptions: definition,
		})
	}
	slices.SortFunc(tables, func(a, b *metadatapb.TableMetadata) int {
		return strings.Compare(a.Name, b.Name)
	})
	return tables, nil
}

// dataStreamsRoute lists the data streams a search reaches by wildcard
// (expand_wildcards defaults to open), so a hidden stream stays out as a
// hidden index does; a listed stream marked hidden is left out too.
//
// Ref: https://www.elastic.co/docs/api/doc/elasticsearch/v8/operation/operation-indices-get-data-stream
const dataStreamsRoute = "/_data_stream"

// dataStreamsResult is the part of the data stream listing the sync reads.
type dataStreamsResult struct {
	DataStreams []dataStream `json:"data_streams"`
}

type dataStream struct {
	Name    string `json:"name"`
	Hidden  bool   `json:"hidden"`
	Indices []struct {
		IndexName string `json:"index_name"`
	} `json:"indices"`
}

// getDataStreams reads every data stream and its backing indices. A server
// without data streams (before 7.9, or an OSS distribution) reads the route
// as an index named _data_stream and refuses it: 7.8.1 and 7.10.2 OSS answer
// 400 invalid_index_name_exception. That answer is no data streams.
func (d *Driver) getDataStreams(ctx context.Context) ([]dataStream, error) {
	resp, err := d.client.Do(ctx, http.MethodGet, dataStreamsRoute, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list data streams: %w", err)
	}
	body, err := readBody(resp)
	if err != nil {
		if resp.StatusCode == http.StatusBadRequest && errorType(body) == "invalid_index_name_exception" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to list data streams: %w", err)
	}
	var result dataStreamsResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse Elasticsearch data streams response: %s: %w", truncate(body, 500), err)
	}
	return result.DataStreams, nil
}

// errorType is the type of the error an Elasticsearch answer reports, or ""
// when the answer holds none.
func errorType(body []byte) string {
	var failure struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &failure) != nil {
		return ""
	}
	return failure.Error.Type
}

// parseDocCount parses document count string, returning 0 for empty values
// (e.g., closed indices).
func parseDocCount(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	count, err := strconv.Atoi(s)
	return int64(count), err
}

var sizeRe = regexp.MustCompile(`([0-9.]+)([kmgtpe]?b)`)

func unitConversion(sizeWithUnit string) (int64, error) {
	// Empty size is expected for closed indices (Elasticsearch answers null,
	// which unmarshals to "").
	if sizeWithUnit == "" {
		return 0, nil
	}

	sizeWithUnit = strings.ToLower(sizeWithUnit)
	match := sizeRe.FindSubmatch([]byte(sizeWithUnit))

	// Non-empty string that doesn't match expected format is unexpected
	if len(match) < 3 {
		return 0, fmt.Errorf("unexpected size format: %q", sizeWithUnit)
	}

	unit := string(match[2])

	size, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil {
		return 0, err
	}

	switch unit {
	case "kb":
		size *= 1024
	case "mb":
		size *= 1024 * 1024
	case "gb":
		size *= 1024 * 1024 * 1024
	case "tb":
		size *= 1024 * 1024 * 1024 * 1024
	case "pb":
		size *= 1024 * 1024 * 1024 * 1024 * 1024
	case "eb":
		size *= 1024 * 1024 * 1024 * 1024 * 1024 * 1024
	default:
		// For "b" (bytes) or any other unit, keep the size as-is
	}

	return int64(size), nil
}

// readBody reads and closes a response, failing on an error status with the
// body the endpoint sent.
func readBody(resp *http.Response) ([]byte, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if err := resp.Body.Close(); err != nil {
		return nil, fmt.Errorf("failed to close response body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return body, fmt.Errorf("request failed with status code %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

// truncate cuts text to limit code points and says so, so an unreadable
// answer's error carries a usable preview of it.
func truncate(text []byte, limit int) string {
	s := string(text)
	count := 0
	for i := range s {
		if count >= limit {
			return s[:i] + "..."
		}
		count++
	}
	return s
}
