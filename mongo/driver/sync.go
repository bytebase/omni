package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mongo/analysis"
)

// systemDatabase are the databases no instance sync reports: MongoDB's own
// three and the one this driver reads its build information from.
var systemDatabase = map[string]bool{
	"admin":    true,
	"config":   true,
	"local":    true,
	"bytebase": true,
}

// SyncInstance reads the server version, its databases without their
// collections, and its users.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	version, err := d.getVersion(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := d.getInstanceRoles(ctx)
	if err != nil {
		return nil, err
	}
	databaseNames, err := d.getNonSystemDatabaseList(ctx)
	if err != nil {
		return nil, err
	}
	databases := make([]*metadatapb.DatabaseSchemaMetadata, 0, len(databaseNames))
	for _, databaseName := range databaseNames {
		databases = append(databases, &metadatapb.DatabaseSchemaMetadata{Name: databaseName})
	}
	return &driver.Instance{Version: version, Databases: databases, Roles: roles}, nil
}

// SyncDatabase reads the full schema of Config.Database: its collections with
// their sizes and indexes, and its views. A database that does not exist is
// driver.ErrNotFound.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	schemaMetadata := &metadatapb.SchemaMetadata{Name: ""}

	exist, err := d.isDatabaseExist(ctx, d.databaseName)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, fmt.Errorf("%w: database %s does not exist", driver.ErrNotFound, d.databaseName)
	}

	collections, err := d.client.ListCollections(ctx, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to list collection names: %w", err)
	}
	type collectionInfo struct {
		name    string
		options string // canonical Extended JSON, or empty when there are none
		bulk    bool   // whether readCollections can read it
	}
	var collectionsToSync []collectionInfo
	var viewsToSync []collectionInfo
	for _, collection := range collections {
		var tp string
		if t, ok := collection["type"]; ok {
			switch s, _ := t.(string); s {
			case "collection", "timeseries":
				// A time-series collection is a user collection whose
				// documents the server stores in buckets of its own.
				tp = "collection"
			case "view":
				tp = "view"
			}
		}
		name, ok := collection["name"]
		if !ok {
			return nil, errors.New("cannot get collection name from collection info")
		}
		collectionName, ok := name.(string)
		if !ok {
			return nil, errors.New("cannot convert collection name to string")
		}
		options, err := collectionOptions(collection)
		if err != nil {
			return nil, fmt.Errorf("cannot read the options of collection %s: %w", collectionName, err)
		}
		// $listCatalog states neither the index of a clustered collection nor
		// those of a time-series one as listIndexes does.
		bulk := collection["type"] == "collection" && !strings.Contains(options, `"clusteredIndex"`)
		info := collectionInfo{name: collectionName, options: options, bulk: bulk}
		switch tp {
		case "collection":
			collectionsToSync = append(collectionsToSync, info)
		case "view":
			viewsToSync = append(viewsToSync, info)
		default:
			// Other types like system collections
		}
	}
	slices.SortFunc(collectionsToSync, func(a, b collectionInfo) int { return strings.Compare(a.name, b.name) })
	slices.SortFunc(viewsToSync, func(a, b collectionInfo) int { return strings.Compare(a.name, b.name) })

	collectionsToSync = slices.DeleteFunc(collectionsToSync, func(c collectionInfo) bool { return isSystemCollection(c.name) })
	var names []string
	for _, c := range collectionsToSync {
		if c.bulk {
			names = append(names, c.name)
		}
	}
	bulk := d.readCollections(ctx, names)
	schemaMetadata.Tables = make([]*metadatapb.TableMetadata, len(collectionsToSync))
	if err := driver.ForEach(ctx, len(collectionsToSync), d.parallel, func(ctx context.Context, i int) error {
		collectionInfo := collectionsToSync[i]
		collectionName := collectionInfo.name
		if c := bulk[collectionName]; c != nil {
			indexes, err := indexMetadata(c.indexes)
			if err != nil {
				return fmt.Errorf("failed to get index schema of collection %s: %w", collectionName, err)
			}
			schemaMetadata.Tables[i] = &metadatapb.TableMetadata{
				Name:          collectionName,
				RowCount:      c.count,
				DataSize:      c.size,
				IndexSize:     c.indexSize,
				Indexes:       indexes,
				CreateOptions: collectionInfo.options,
			}
			return nil
		}
		count, err := d.estimatedDocumentCount(ctx, collectionName)
		if err != nil {
			return fmt.Errorf("failed to get estimated document count: %w", err)
		}
		// Get collection data size and total index size in byte.
		commandResult, err := d.client.CollStats(ctx, d.databaseName, collectionName)
		if err != nil {
			return fmt.Errorf("cannot run collStats command: %w", err)
		}
		dataSize, ok := commandResult["size"]
		if !ok {
			return errors.New("cannot get size from collStats command result")
		}
		// Bytebase logged a value it could not convert and read the size as
		// zero; the driver contract has no logger, so the reading stays.
		dataSize64, _ := convertEmptyInterfaceToInt64(dataSize)

		totalIndexSize, ok := commandResult["totalIndexSize"]
		if !ok {
			return errors.New("cannot get totalIndexSize from collStats command result")
		}
		totalIndexSize64, _ := convertEmptyInterfaceToInt64(totalIndexSize)

		indexes, err := getIndexes(ctx, d.client, d.databaseName, collectionName)
		if err != nil {
			return fmt.Errorf("failed to get index schema of collection %s: %w", collectionName, err)
		}
		schemaMetadata.Tables[i] = &metadatapb.TableMetadata{
			Name:          collectionName,
			RowCount:      count,
			DataSize:      dataSize64,
			IndexSize:     totalIndexSize64,
			Indexes:       indexes,
			CreateOptions: collectionInfo.options,
		}
		return nil
	}); err != nil {
		return nil, err
	}

	for _, info := range viewsToSync {
		view := &metadatapb.ViewMetadata{Name: info.name}
		if info.options != "" {
			if err := analysis.SetViewOptions(view, info.options); err != nil {
				slog.WarnContext(ctx, "cannot read the options of a view, no dump can write it", slog.String("database", d.databaseName), slog.String("view", info.name), slog.String("error", err.Error()))
			}
		}
		schemaMetadata.Views = append(schemaMetadata.Views, view)
	}

	return &metadatapb.DatabaseSchemaMetadata{
		Name:    d.databaseName,
		Schemas: []*metadatapb.SchemaMetadata{schemaMetadata},
	}, nil
}

// getIndexes returns all indexes schema of a collection.
// https://www.mongodb.com/docs/manual/reference/command/listIndexes/#output
func getIndexes(ctx context.Context, c client, database, collectionName string) ([]*metadatapb.IndexMetadata, error) {
	indexInfos, err := c.ListIndexes(ctx, database, collectionName)
	if err != nil {
		return nil, fmt.Errorf("failed to list indexes: %w", err)
	}
	return indexMetadata(indexInfos)
}

// indexMetadata maps a collection's index descriptions.
func indexMetadata(indexInfos []bson.M) ([]*metadatapb.IndexMetadata, error) {
	indexMap := make(map[string]*metadatapb.IndexMetadata)
	for _, indexInfo := range indexInfos {
		name, ok := indexInfo["name"]
		if !ok {
			return nil, errors.New("cannot get index name from index info")
		}
		indexName, ok := name.(string)
		if !ok {
			return nil, errors.New("cannot convert index name to string")
		}
		key, ok := indexInfo["key"]
		if !ok {
			return nil, errors.New("cannot get index key from index info")
		}
		expression, err := json.Marshal(key)
		if err != nil {
			return nil, fmt.Errorf("cannot marshal index key to json: %w", err)
		}
		unique := false
		if u, ok := indexInfo["unique"]; ok {
			unique, ok = u.(bool)
			if !ok {
				return nil, errors.New("cannot convert unique to bool")
			}
		}
		options, err := indexOptions(indexInfo)
		if err != nil {
			return nil, fmt.Errorf("cannot read the options of index %s: %w", indexName, err)
		}

		if _, ok := indexMap[indexName]; !ok {
			indexMap[indexName] = &metadatapb.IndexMetadata{
				Name:    indexName,
				Visible: indexInfo["hidden"] != true,
				Unique:  unique,
				Options: options,
			}
		}
		indexMap[indexName].Expressions = append(indexMap[indexName].Expressions, string(expression))
	}

	var indexes []*metadatapb.IndexMetadata
	var indexNames []string
	for name := range indexMap {
		indexNames = append(indexNames, name)
	}
	slices.Sort(indexNames)
	for _, name := range indexNames {
		indexes = append(indexes, indexMap[name])
	}
	return indexes, nil
}

// collectionRead is what a sync reads of one collection.
type collectionRead struct {
	count, size, indexSize int64
	indexes                []bson.M
}

// collectionsPerRead is how many collections one aggregation reads: a pipeline
// holds at most 1,000 stages, and each collection takes two or more.
const collectionsPerRead = 100

// readCollections reads the statistics and indexes of many collections in one
// request, where reading each takes three. It leaves out what it cannot read,
// for the caller to read one at a time: a server before MongoDB 6.0 has no
// $listCatalog, and one collection dropped meanwhile fails its whole request.
func (d *Driver) readCollections(ctx context.Context, names []string) map[string]*collectionRead {
	batches := slices.Collect(slices.Chunk(names, collectionsPerRead))
	reads := make([]map[string]*collectionRead, len(batches))
	_ = driver.ForEach(ctx, len(batches), d.parallel, func(ctx context.Context, i int) error {
		reads[i], _ = d.readCollectionBatch(ctx, batches[i])
		return nil
	})
	all := make(map[string]*collectionRead, len(names))
	for _, read := range reads {
		maps.Copy(all, read)
	}
	return all
}

func (d *Driver) readCollectionBatch(ctx context.Context, names []string) (map[string]*collectionRead, error) {
	stats := bson.A{
		bson.D{{Key: "$collStats", Value: bson.D{{Key: "storageStats", Value: bson.D{}}, {Key: "count", Value: bson.D{}}}}},
		bson.D{{Key: "$project", Value: bson.D{
			{Key: "ns", Value: 1},
			{Key: "count", Value: 1},
			{Key: "size", Value: "$storageStats.size"},
			{Key: "indexSize", Value: "$storageStats.totalIndexSize"},
		}}},
	}
	indexes := bson.A{
		bson.D{{Key: "$listCatalog", Value: bson.D{}}},
		bson.D{{Key: "$project", Value: bson.D{{Key: "ns", Value: 1}, {Key: "indexes", Value: "$md.indexes.spec"}}}},
	}
	union := func(name string, pipeline bson.A) bson.D {
		return bson.D{{Key: "$unionWith", Value: bson.D{{Key: "coll", Value: name}, {Key: "pipeline", Value: pipeline}}}}
	}
	pipeline := append(slices.Clone(stats), union(names[0], indexes))
	for _, name := range names[1:] {
		pipeline = append(pipeline, union(name, stats), union(name, indexes))
	}
	answer, err := d.client.RunCommand(ctx, d.databaseName, bson.D{
		{Key: "aggregate", Value: names[0]},
		{Key: "pipeline", Value: pipeline},
		{Key: "cursor", Value: bson.D{{Key: "batchSize", Value: 1 << 20}}},
	})
	if err != nil {
		return nil, err
	}
	data, err := bson.Marshal(answer)
	if err != nil {
		return nil, err
	}
	var result struct {
		Cursor struct {
			ID         int64 `bson:"id"`
			FirstBatch []struct {
				Namespace string   `bson:"ns"`
				Count     *float64 `bson:"count"`
				Size      float64  `bson:"size"`
				IndexSize float64  `bson:"indexSize"`
				Indexes   []bson.M `bson:"indexes"`
			} `bson:"firstBatch"`
		} `bson:"cursor"`
	}
	if err := bson.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if result.Cursor.ID != 0 {
		return nil, errors.New("the answer does not fit one batch")
	}
	// A sharded collection has one document of each kind from every shard that
	// holds a part of it: the sizes add up, and the indexes are the same.
	reads := make(map[string]*collectionRead, len(names))
	counted := make(map[string]bool, len(names))
	for _, doc := range result.Cursor.FirstBatch {
		name := strings.TrimPrefix(doc.Namespace, d.databaseName+".")
		if reads[name] == nil {
			reads[name] = &collectionRead{}
		}
		if doc.Count == nil {
			reads[name].indexes = doc.Indexes
			continue
		}
		counted[name] = true
		reads[name].count += int64(*doc.Count)
		reads[name].size += int64(doc.Size)
		reads[name].indexSize += int64(doc.IndexSize)
	}
	maps.DeleteFunc(reads, func(name string, read *collectionRead) bool {
		return !counted[name] || len(read.indexes) == 0
	})
	return reads, nil
}

func isSystemCollection(collectionName string) bool {
	return strings.HasPrefix(collectionName, "system.")
}

// estimatedDocumentCount reads a collection's estimated count.
func (d *Driver) estimatedDocumentCount(ctx context.Context, collectionName string) (int64, error) {
	return d.client.EstimatedDocumentCount(ctx, d.databaseName, collectionName)
}

// getVersion returns the version of mongod or mongos instance.
func (d *Driver) getVersion(ctx context.Context) (string, error) {
	commandResult, err := d.client.RunCommand(ctx, bytebaseDefaultDatabase, bson.D{{Key: "buildInfo", Value: 1}})
	if err != nil {
		return "", fmt.Errorf("cannot run buildInfo command: %w", annotateUnsupportedServerVersion(err))
	}
	version, ok := commandResult["version"]
	if !ok {
		return "", errors.New("cannot get version from buildInfo command result")
	}
	v, ok := version.(string)
	if !ok {
		return "", errors.New("cannot convert version to string")
	}
	return v, nil
}

// isDatabaseExist returns true if the database exists.
func (d *Driver) isDatabaseExist(ctx context.Context, databaseName string) (bool, error) {
	// We do the filter by hand instead of using the filter option of ListDatabaseNames because we may encounter the following error:
	// Unallowed argument in listDatabases command: filter
	databaseList, err := d.client.ListDatabaseNames(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to list database names: %w", err)
	}
	for _, database := range databaseList {
		if database == databaseName {
			return true, nil
		}
	}
	return false, nil
}

// getNonSystemDatabaseList returns the list of non system databases.
func (d *Driver) getNonSystemDatabaseList(ctx context.Context) ([]string, error) {
	databaseNames, err := d.client.ListDatabaseNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list database names: %w", err)
	}
	var nonSystemDatabaseList []string
	for _, databaseName := range databaseNames {
		if _, ok := systemDatabase[databaseName]; !ok {
			nonSystemDatabaseList = append(nonSystemDatabaseList, databaseName)
		}
	}
	return nonSystemDatabaseList, nil
}

// isAtlasUnauthorizedError returns true if the error is an Atlas unauthorized error.
func isAtlasUnauthorizedError(err error) bool {
	commandError, ok := err.(mongo.CommandError)
	if !ok {
		return strings.Contains(err.Error(), "AtlasError: Unauthorized")
	}
	// Atlas M0/M2/M5 shared cluster does not support usersInfo command.
	if commandError.Name == "AtlasError" && commandError.Code == 8000 && strings.Contains(commandError.Message, "Unauthorized") {
		return true
	}
	// M10/M20/M30 returns the following error.
	if commandError.Name == "Unauthorized" && commandError.Code == 13 {
		return true
	}

	return false
}

func convertEmptyInterfaceToInt64(value any) (int64, error) {
	// NOTE: convert uint64 to int64 may cause overflow. But we don't care about it.
	switch v := value.(type) {
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case float32:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case uint:
		return int64(v), nil
	case uint8:
		return int64(v), nil
	case uint16:
		return int64(v), nil
	case uint32:
		return int64(v), nil
	case uint64:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("cannot convert %v to int64", value)
	}
}
