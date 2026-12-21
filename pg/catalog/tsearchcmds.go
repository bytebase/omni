package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
)

// alterTSConfiguration checks ALTER TEXT SEARCH CONFIGURATION ... MAPPING.
// The catalog keeps no text search configuration or dictionary, so it
// checks the schemas the names give. The configuration is looked up
// allowing it to be missing, then refused as not existing, so a missing
// schema there is 42704; each dictionary is looked up strictly, so a
// missing schema there is 3F000. IF EXISTS of DROP MAPPING lets a mapping
// be missing, not the configuration.
//
// pg: src/backend/commands/tsearchcmds.c — AlterTSConfiguration, GetTSConfigTuple, MakeConfigurationMapping
// pg: src/backend/catalog/namespace.c — get_ts_config_oid, get_ts_dict_oid
func (c *Catalog) alterTSConfiguration(stmt *nodes.AlterTSConfigurationStmt) error {
	if err := c.checkUnkeptObjectSchema(stmt.Cfgname); err != nil {
		if missingObject(err) {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("text search configuration \"%s\" does not exist", nameListToString(stmt.Cfgname))}
		}
		return err
	}
	if stmt.Dicts != nil {
		for _, dict := range stmt.Dicts.Items {
			if err := c.checkUnkeptObjectSchema(dict); err != nil {
				return err
			}
		}
	}
	return nil
}
