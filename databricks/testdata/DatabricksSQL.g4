/*
 * The statements and clauses of the Databricks SQL reference, written as an
 * ANTLR 4 grammar so enginetest/grammar can generate a row for each form and
 * its near-misses. It was transcribed by hand from the Syntax blocks of
 * https://docs.databricks.com/aws/en/sql/language-manual/ as they read on
 * 2026-12-30; the comment over each rule names its page. What Apache Spark's
 * SqlBaseParser.g4 already covers is written here only where Databricks adds
 * to it.
 *
 * This grammar judges nothing. A page can promise a form the workspace
 * refuses, or miss one it takes: the pinned workspace gives the verdict on
 * every row (see ../parser/testdata/README.md).
 *
 * IDENTIFIER, STRING_LITERAL and the number tokens come from SqlBaseLexer.g4
 * and are sampled by tokens.tsv.
 */

parser grammar DatabricksSQL;

options { tokenVocab = SqlBaseLexer; }

databricksStatement
    : alterCatalog | alterConnection | alterCredential | alterLocation
    | alterMaterializedView | alterProvider | alterRecipient | alterSchema
    | alterShare | alterStreamingTable | alterTable | alterView | alterVolume
    | commentOn | createCatalog | createForeignCatalog | createConnection
    | createLocation | createMaterializedView | createPolicy | createProcedure
    | createRecipient | createSchema | createServer | createShare
    | createFunctionBody | createStreamingTable | createTableFlow | createTable
    | createTableLikeClauses | createTableClone | createView | createVolume
    | declareVariable
    | dropCatalog | dropConnection | dropCredential | dropLocation | dropPolicy
    | dropProcedure | dropProvider | dropRecipient | dropSchema | dropShare
    | dropTable | dropVariable | dropView | dropVolume
    | refreshForeign | refreshFull | refreshFunction | repairTable
    | setTag | unsetTag
    | undropCatalog | undropSchema | undropTable | undropVolume
    | useCatalog | useSchema
    | insertForms | mergeForms | copyInto | deleteFrom | updateTable
    | convertToDelta | dropBloomfilterIndex | createBloomfilterIndex
    | describeHistory | describeDetail | fsckRepair
    | generateManifest | optimizeTable | reorgTable | restoreTable | vacuumTable
    | cacheSelect
    | alterGroup | createGroup | dropGroup | denyPrivilege | grantPrivilege
    | revokePrivilege | grantShare | revokeShare | msckRepairPrivileges
    | showGrants
    | analyzeTable | callProcedure | executeImmediate | setPath | setCollation
    | setQueryTags | setRecipient | setCatalog
    | connectorGet | connectorPut | connectorRemove | listUrl
    | describeCatalog | describeConnection | describeCredential
    | describeLocation | describePolicy | describeProcedure | describeProvider
    | describeRecipient | describeShare | describeVolume | describeTableJson
    | showAllInShare | showCatalogs | showConnections | showCredentials
    | showGroups | showLocations | showPolicies | showProcedures
    | showProviders | showRecipients | showSchemasDropped | showShares
    | showTablesDropped | showUsers | showVolumes | showStatistics
    | syncObject
    | beginTransaction | commitTransaction | rollbackTransaction
    | scriptBlock
    | queryStatement
    ;

// --- names and values shared by the pages ---

// sql-ref-names: a one- to three-part name.
objectName : IDENTIFIER ('.' IDENTIFIER ('.' IDENTIFIER)?)? | 'IDENTIFIER' '(' STRING_LITERAL ')' ;

// sql-ref-principal
principalName : IDENTIFIER | BACKQUOTED_IDENTIFIER ;

twoPartName : IDENTIFIER '.' IDENTIFIER ;

plainQuery : 'SELECT' IDENTIFIER ;

// sql-ref-syntax-ddl-tblproperties
propertyList_ : '(' propertyPair_ (',' propertyPair_)* ')' ;
propertyPair_ : propertyName_ '='? STRING_LITERAL ;
propertyName_ : IDENTIFIER ('.' IDENTIFIER)* | STRING_LITERAL ;
propertyNames_ : '(' propertyName_ (',' STRING_LITERAL)* ')' ;

tagList_ : '(' STRING_LITERAL ('=' STRING_LITERAL)? (',' STRING_LITERAL ('=' STRING_LITERAL)?)* ')' ;
tagNames_ : '(' STRING_LITERAL (',' STRING_LITERAL)* ')' ;

retentionUnit : 'HOUR' | 'HOURS' | 'DAY' | 'DAYS' | 'WEEK' | 'WEEKS' ;

// sql-ref-partition
partitionClause_ : 'PARTITION' '(' IDENTIFIER '=' INTEGER_VALUE (',' BACKQUOTED_IDENTIFIER '=' INTEGER_VALUE)* ')' ;

// data-types/*: the types Spark 4.0's grammar does not have.
databricksType
    : 'INT'
    | 'VARIANT'
    | 'OBJECT' '<' '>'
    | 'OBJECT' '<' IDENTIFIER ':'? 'INT' '>'
    | 'GEOGRAPHY' '(' geoSrid ')'
    | 'GEOMETRY' '(' geoSrid ')'
    | 'GEOGRAPHY' | 'GEOMETRY'
    | 'BLOB'
    | 'FILE' 'EXTERNAL'
    | 'FILE'
    | 'DECFLOAT' ('(' INTEGER_VALUE ')')?
    | 'TIME' ('(' INTEGER_VALUE ')')?
    | 'TIME' 'WITHOUT' 'TIME' 'ZONE'
    | 'TIMESTAMP' '(' INTEGER_VALUE ')'
    | 'TIMESTAMP' ('(' INTEGER_VALUE ')')? 'WITHOUT' 'TIME' 'ZONE'
    | 'TIMESTAMP' ('(' INTEGER_VALUE ')')? 'WITH' 'LOCAL' 'TIME' 'ZONE'
    | 'TIMESTAMP_LTZ' ('(' INTEGER_VALUE ')')?
    | 'TIMESTAMP_NTZ' '(' INTEGER_VALUE ')'
    | 'NULL'
    | 'VOID'
    | 'STRUCT' '<' IDENTIFIER ':'? 'STRING' ('NOT' 'NULL')? ('COLLATE' COLLATION_TEXT)? ('COMMENT' STRING_LITERAL)? '>'
    | 'STRUCT' '<' IDENTIFIER 'STRING' 'DEFAULT' STRING_LITERAL '>'
    | 'STRING' 'COLLATE' COLLATION_TEXT
    ;
geoSrid : SRID_VALUE | 'ANY' ;

// --- DDL: ALTER ---

// sql-ref-syntax-ddl-alter-catalog
alterCatalog : 'ALTER' 'CATALOG' IDENTIFIER alterCatalogAction | 'ALTER' 'CATALOG' 'SET' 'TAGS' tagList_ | 'ALTER' 'CATALOG' 'OWNER' 'TO' principalName ;
alterCatalogAction
    : 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    | ('ENABLE' | 'DISABLE' | 'INHERIT') 'PREDICTIVE' 'OPTIMIZATION'
    | 'OPTIONS' propertyList_
    | 'SET' 'MANAGED' 'LOCATION' STRING_LITERAL
    | 'SET'? 'RETAIN' 'DROPPED' 'TO' INTEGER_VALUE retentionUnit
    | 'SET' 'DBPROPERTIES' propertyList_
    | 'RENAME' 'TO' IDENTIFIER
    ;

// sql-ref-syntax-ddl-alter-connection
alterConnection : ('ALTER' 'CONNECTION' | 'ALTER' 'SERVER') IDENTIFIER alterConnectionAction ;
alterConnectionAction
    : 'SET'? 'OWNER' 'TO' principalName
    | 'RENAME' 'TO' IDENTIFIER
    | 'OPTIONS' propertyList_
    ;

// sql-ref-syntax-ddl-alter-credential
alterCredential : 'ALTER' ('STORAGE' | 'SERVICE')? 'CREDENTIAL' IDENTIFIER ('RENAME' 'TO' IDENTIFIER | 'SET'? 'OWNER' 'TO' principalName) ;

// sql-ref-syntax-ddl-alter-location
alterLocation : 'ALTER' 'EXTERNAL' 'LOCATION' IDENTIFIER alterLocationAction ;
alterLocationAction
    : 'RENAME' 'TO' IDENTIFIER
    | 'SET' 'URL' STRING_LITERAL 'FORCE'?
    | 'SET' 'STORAGE' 'CREDENTIAL' IDENTIFIER
    | 'SET'? 'OWNER' 'TO' principalName
    ;

// sql-ref-syntax-ddl-alter-materialized-view
alterMaterializedView : 'ALTER' 'MATERIALIZED' 'VIEW' objectName alterRefreshedAction ;
// sql-ref-syntax-ddl-alter-streaming-table
alterStreamingTable : 'ALTER' 'STREAMING' 'TABLE' objectName alterRefreshedAction ;
alterRefreshedAction
    : ('ADD' | 'ALTER') scheduleClause_
    | 'DROP' 'SCHEDULE'
    | 'ALTER' 'COLUMN' IDENTIFIER alterRefreshedColumn
    | 'SET' rowFilterClause_
    | 'DROP' 'ROW' 'FILTER'
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    | 'SET' 'OWNER' 'TO' principalName
    | 'OWNER' 'TO' principalName
    ;
alterRefreshedColumn
    : 'COMMENT' STRING_LITERAL
    | 'SET' columnMask_
    | 'DROP' 'MASK'
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    ;
scheduleClause_
    : 'SCHEDULE' 'REFRESH'? scheduleTiming
    | 'TRIGGER' 'ON' 'UPDATE' ('AT' 'MOST' 'EVERY' triggerInterval)?
    ;
scheduleTiming
    : 'EVERY' INTEGER_VALUE retentionUnit
    | 'CRON' STRING_LITERAL ('AT' 'TIME' 'ZONE' STRING_LITERAL)?
    ;
triggerInterval : 'INTERVAL' INTEGER_VALUE 'HOUR' | 'INTERVAL' NUMBER_TEXT 'MINUTE' ;

// sql-ref-syntax-ddl-row-filter
rowFilterClause_ : 'ROW' 'FILTER' objectName 'ON' '(' (filterArgument (',' filterArgument)*)? ')' ;
filterArgument : IDENTIFIER | STRING_LITERAL | INTEGER_VALUE | 'TRUE' | 'NULL' ;
// sql-ref-syntax-ddl-column-mask
columnMask_ : 'MASK' objectName ('USING' 'COLUMNS' '(' filterArgument (',' filterArgument)* ')')? ;

// sql-ref-syntax-ddl-alter-provider
alterProvider : 'ALTER' 'PROVIDER' IDENTIFIER ('RENAME' 'TO' IDENTIFIER | 'SET'? 'OWNER' 'TO' principalName) ;

// sql-ref-syntax-ddl-alter-recipient
alterRecipient : 'ALTER' 'RECIPIENT' IDENTIFIER alterRecipientAction ;
alterRecipientAction
    : 'RENAME' 'TO' IDENTIFIER
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'PROPERTIES' propertyList_
    | 'UNSET' 'PROPERTIES' propertyNames_
    ;

// sql-ref-syntax-ddl-alter-schema
alterSchema : 'ALTER' ('SCHEMA' | 'DATABASE') objectName alterSchemaAction ;
alterSchemaAction
    : 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    | ('ENABLE' | 'DISABLE' | 'INHERIT') 'PREDICTIVE' 'OPTIMIZATION'
    | 'SET' 'MANAGED' 'LOCATION' STRING_LITERAL
    | 'SET'? 'RETAIN' 'DROPPED' 'TO' INTEGER_VALUE retentionUnit
    ;

// sql-ref-syntax-ddl-alter-share
alterShare : 'ALTER' 'SHARE' IDENTIFIER alterShareAction ;
alterShareAction
    : ('ALTER' | 'ADD') 'MATERIALIZED' 'VIEW' objectName ('COMMENT' STRING_LITERAL)? ('AS' twoPartName)?
    | 'REMOVE' 'MATERIALIZED' 'VIEW' objectName
    | ('ALTER' | 'ADD') 'TABLE'? objectName ('COMMENT' STRING_LITERAL)? partitionClause_? ('AS' twoPartName)? ('WITH' 'HISTORY' | 'WITHOUT' 'HISTORY')?
    | 'REMOVE' 'TABLE' objectName
    | ('ALTER' | 'ADD') 'SCHEMA' objectName ('COMMENT' STRING_LITERAL)?
    | 'REMOVE' 'SCHEMA' objectName
    | ('ALTER' | 'ADD') 'VIEW' objectName ('COMMENT' STRING_LITERAL)? ('AS' twoPartName)? ('WITH' 'HISTORY' | 'WITHOUT' 'HISTORY')?
    | 'REMOVE' 'VIEW' objectName
    | ('ALTER' | 'ADD') 'MODEL' objectName ('COMMENT' STRING_LITERAL)? ('AS' twoPartName)?
    | 'REMOVE' 'MODEL' objectName
    | ('ALTER' | 'ADD') 'VOLUME' objectName ('COMMENT' STRING_LITERAL)? ('AS' twoPartName)?
    | 'REMOVE' 'VOLUME' objectName
    | 'RENAME' 'TO' IDENTIFIER
    | 'SET'? 'OWNER' 'TO' principalName
    ;

// sql-ref-syntax-ddl-alter-table
alterTable : 'ALTER' 'TABLE' objectName alterTableAction ;
alterTableAction
    // sql-ref-syntax-ddl-alter-table-manage-column
    : 'ADD' ('COLUMN' | 'COLUMNS') '(' addedColumn (',' addedColumn)* ')'
    | 'ADD' ('COLUMN' | 'COLUMNS') addedColumn
    | ('ALTER' | 'CHANGE') 'COLUMN'? alteredColumn (',' alteredColumn)*
    | ('ALTER' | 'CHANGE') 'COLUMN'? IDENTIFIER 'SET' columnMask_
    | ('ALTER' | 'CHANGE') 'COLUMN'? IDENTIFIER 'DROP' 'MASK'
    | ('ALTER' | 'CHANGE') 'COLUMN' IDENTIFIER 'SET' 'TAGS' tagList_
    | ('ALTER' | 'CHANGE') 'COLUMN' IDENTIFIER 'UNSET' 'TAGS' tagNames_
    | 'DROP' ('COLUMN' | 'COLUMNS') ('IF' 'EXISTS')? '(' IDENTIFIER ('.' IDENTIFIER)* (',' IDENTIFIER)* ')'
    | 'DROP' ('COLUMN' | 'COLUMNS') ('IF' 'EXISTS')? IDENTIFIER
    | 'RENAME' 'COLUMN' IDENTIFIER ('.' IDENTIFIER)* 'TO' IDENTIFIER
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    // sql-ref-syntax-ddl-alter-table-add-constraint
    | 'ADD' ('CONSTRAINT' IDENTIFIER) 'CHECK' '(' IDENTIFIER ')' ('ENFORCED' | 'NOT' 'ENFORCED')?
    | 'ADD' tableConstraint
    // sql-ref-syntax-ddl-alter-table-drop-constraint
    | 'DROP' 'PRIMARY' 'KEY' ('IF' 'EXISTS')? ('RESTRICT' | 'CASCADE')?
    | 'DROP' 'FOREIGN' 'KEY' ('IF' 'EXISTS')? '(' IDENTIFIER (',' IDENTIFIER)* ')'
    | 'DROP' 'CONSTRAINT' ('IF' 'EXISTS')? IDENTIFIER ('RESTRICT' | 'CASCADE')?
    // sql-ref-syntax-ddl-alter-table-drop-feature
    | 'DROP' 'FEATURE' featureName ('TRUNCATE' 'HISTORY')?
    | 'SET' rowFilterClause_
    | 'DROP' 'ROW' 'FILTER'
    | 'SET' 'EXTERNAL'
    | 'SET' 'MANAGED' ('COPY' | 'MOVE' | 'TRUNCATE' 'UNIFORM' 'HISTORY')?
    | 'UNSET' 'MANAGED'
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    | clusterByClause_
    | 'REPLACE' 'PARTITIONED' 'BY' 'WITH' clusterByClause_
    | ('ENABLE' | 'DISABLE' | 'INHERIT') 'PREDICTIVE' 'OPTIMIZATION'
    | 'SET' 'LOCATION' STRING_LITERAL
    | 'RECOVER' 'PARTITIONS'
    | 'ADD' ('IF' 'NOT' 'EXISTS')? partitionClause_ ('LOCATION' STRING_LITERAL)?
    | 'DROP' ('IF' 'EXISTS')? partitionClause_ (',' partitionClause_)* 'PURGE'?
    ;
featureName : IDENTIFIER | STRING_LITERAL ;
addedColumn
    : IDENTIFIER ('.' IDENTIFIER)* databricksType ('COLLATE' COLLATION_TEXT)? ('DEFAULT' INTEGER_VALUE)? ('COMMENT' STRING_LITERAL)? ('FIRST' | 'AFTER' IDENTIFIER)? columnMask_?
    ;
alteredColumn : IDENTIFIER ('.' IDENTIFIER)* alteredColumnAction ;
alteredColumnAction
    : 'COMMENT' STRING_LITERAL
    | 'FIRST'
    | 'AFTER' IDENTIFIER
    | ('SET' | 'DROP') 'NOT' 'NULL'
    | 'TYPE' 'BIGINT'
    | 'SET' 'DEFAULT' INTEGER_VALUE
    | 'DROP' 'DEFAULT'
    | 'SYNC' 'IDENTITY'
    ;
// sql-ref-syntax-ddl-cluster-by
clusterByClause_ : 'CLUSTER' 'BY' ('(' IDENTIFIER (',' IDENTIFIER)* ')' | 'AUTO' | 'NONE') ;

// sql-ref-syntax-ddl-create-table-constraint
tableConstraint
    : ('CONSTRAINT' IDENTIFIER)? 'PRIMARY' 'KEY' '(' IDENTIFIER 'TIMESERIES'? (',' IDENTIFIER 'TIMESERIES'?)* ')' keyOption*
    | ('CONSTRAINT' IDENTIFIER)? 'UNIQUE' '(' IDENTIFIER (',' IDENTIFIER)* ')' keyOption*
    | ('CONSTRAINT' IDENTIFIER)? 'FOREIGN' 'KEY' '(' IDENTIFIER (',' IDENTIFIER)* ')' 'REFERENCES' objectName ('(' IDENTIFIER (',' IDENTIFIER)* ')')? (keyOption | foreignKeyOption)*
    | 'CONSTRAINT' IDENTIFIER 'CHECK' '(' IDENTIFIER ')' keyOption*
    ;
columnConstraint
    : ('CONSTRAINT' IDENTIFIER)? 'PRIMARY' 'KEY' keyOption*
    | ('CONSTRAINT' IDENTIFIER)? 'UNIQUE' keyOption*
    | ('CONSTRAINT' IDENTIFIER)? ('FOREIGN' 'KEY')? 'REFERENCES' objectName ('(' IDENTIFIER (',' IDENTIFIER)* ')')? (keyOption | foreignKeyOption)*
    | ('CONSTRAINT' IDENTIFIER)? 'CHECK' '(' IDENTIFIER ')' keyOption*
    ;
keyOption : 'NOT' 'ENFORCED' | 'ENFORCED' | 'DEFERRABLE' | 'NOT' 'DEFERRABLE' | 'INITIALLY' 'DEFERRED' | 'INITIALLY' 'IMMEDIATE' | 'NORELY' | 'RELY' | 'ENABLE' | 'DISABLE' | 'NOVALIDATE' | 'VALIDATE' ;
foreignKeyOption : 'MATCH' 'FULL' | 'ON' 'UPDATE' 'NO' 'ACTION' | 'ON' 'DELETE' 'NO' 'ACTION' | 'ON' 'DELETE' 'CASCADE' ;

// sql-ref-syntax-ddl-alter-view, alter-view-manage-column
alterView : 'ALTER' 'VIEW' objectName alterViewAction ;
alterViewAction
    : 'RENAME' 'TO' objectName
    | 'SET' 'TBLPROPERTIES' propertyList_
    | 'UNSET' 'TBLPROPERTIES' ('IF' 'EXISTS')? propertyNames_
    | 'AS' plainQuery
    | 'AS' yamlBody
    | 'WITH' 'SCHEMA' ('BINDING' | 'TYPE'? 'EVOLUTION' | 'COMPENSATION')
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    | 'ADD' ('CONSTRAINT' IDENTIFIER)? ('MANY' | 'ONE') 'TO' ('MANY' | 'ONE') 'RELATIONSHIP' 'TO' objectName ('AS'? IDENTIFIER)? ('ON' IDENTIFIER | 'USING' '(' IDENTIFIER (',' IDENTIFIER)* ')')
    | 'DROP' 'CONSTRAINT' ('IF' 'EXISTS')? IDENTIFIER
    | 'ALTER' 'COLUMN' IDENTIFIER 'SET' 'TAGS' tagList_
    | 'ALTER' 'COLUMN' IDENTIFIER 'UNSET' 'TAGS' tagNames_
    | 'ALTER' 'COLUMN' IDENTIFIER 'COMMENT' STRING_LITERAL
    ;
yamlBody : DOLLAR_QUOTED ;

// sql-ref-syntax-ddl-alter-volume
alterVolume : 'ALTER' 'VOLUME' objectName alterVolumeAction ;
alterVolumeAction
    : 'RENAME' 'TO' objectName
    | 'SET'? 'OWNER' 'TO' principalName
    | 'SET' 'TAGS' tagList_
    | 'UNSET' 'TAGS' tagNames_
    ;

// --- DDL: COMMENT ON, CREATE ---

// sql-ref-syntax-ddl-comment
commentOn
    : 'COMMENT' 'ON' commentTarget 'IS' (STRING_LITERAL | 'NULL')
    | 'COMMENT' 'ON' 'TABLE' objectName 'COLUMN' '(' IDENTIFIER 'IS' STRING_LITERAL (',' IDENTIFIER 'IS' STRING_LITERAL)* ')'
    ;
commentTarget
    : 'CATALOG' IDENTIFIER
    | 'COLUMN' IDENTIFIER '.' IDENTIFIER
    | 'CONNECTION' IDENTIFIER
    | 'PROVIDER' IDENTIFIER
    | 'RECIPIENT' IDENTIFIER
    | ('SCHEMA' | 'DATABASE') objectName
    | 'SHARE' IDENTIFIER
    | 'TABLE' objectName
    | 'VIEW' objectName
    | 'FUNCTION' objectName
    | 'PROCEDURE' objectName
    | 'VOLUME' objectName
    | 'EXTERNAL' 'LOCATION' IDENTIFIER
    | 'STORAGE' 'CREDENTIAL' IDENTIFIER
    ;

// sql-ref-syntax-ddl-create-catalog
createCatalog : 'CREATE' 'CATALOG' ('IF' 'NOT' 'EXISTS')? IDENTIFIER createCatalogClause* ;
createCatalogClause
    : 'USING' 'SHARE' IDENTIFIER '.' IDENTIFIER
    | 'MANAGED' 'LOCATION' STRING_LITERAL
    | 'RETAIN' 'DROPPED' 'FOR' INTEGER_VALUE retentionUnit
    | 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'OPTIONS' propertyList_
    ;
createForeignCatalog : 'CREATE' 'FOREIGN' 'CATALOG' ('IF' 'NOT' 'EXISTS')? IDENTIFIER 'USING' 'CONNECTION' IDENTIFIER ('COMMENT' STRING_LITERAL)? 'OPTIONS' propertyList_ ;

// sql-ref-syntax-ddl-create-connection
createConnection : 'CREATE' 'CONNECTION' ('IF' 'NOT' 'EXISTS')? IDENTIFIER 'TYPE' IDENTIFIER 'OPTIONS' '(' connectionOption (',' connectionOption)* ')' ('COMMENT' STRING_LITERAL)? ;
connectionOption : IDENTIFIER STRING_LITERAL | IDENTIFIER 'secret' '(' STRING_LITERAL ',' STRING_LITERAL ')' ;
// sql-ref-syntax-ddl-create-server
createServer : 'CREATE' 'SERVER' ('IF' 'NOT' 'EXISTS')? IDENTIFIER 'TYPE' IDENTIFIER 'OPTIONS' propertyList_ ;

// sql-ref-syntax-ddl-create-location
createLocation : 'CREATE' 'EXTERNAL' 'LOCATION' ('IF' 'NOT' 'EXISTS')? IDENTIFIER 'URL' STRING_LITERAL 'WITH' '(' 'STORAGE'? 'CREDENTIAL' IDENTIFIER ')' ('COMMENT' STRING_LITERAL)? ;

// sql-ref-syntax-ddl-create-materialized-view
createMaterializedView : ('CREATE' 'OR' 'REPLACE' 'MATERIALIZED' 'VIEW' | 'CREATE' 'MATERIALIZED' 'VIEW' ('IF' 'NOT' 'EXISTS')?) objectName refreshedColumns? materializedViewClause* 'AS' plainQuery ;
materializedViewClause
    : 'USING' ('DELTA' | 'ICEBERG')
    | 'PARTITIONED' 'BY' '(' IDENTIFIER (',' IDENTIFIER)* ')'
    | clusterByClause_
    | 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' 'UTF8_BINARY'
    | 'TBLPROPERTIES' propertyList_
    // sql-ref-syntax-ddl-create-materialized-view-refresh-policy
    | 'REFRESH' 'POLICY' ('AUTO' | 'INCREMENTAL' 'STRICT'? | 'FULL')
    | scheduleClause_
    | 'WITH' rowFilterClause_
    ;
refreshedColumns : '(' refreshedColumn (',' refreshedColumn)* (',' refreshedExpectation)* (',' tableConstraint)* ')' ;
refreshedColumn : IDENTIFIER databricksType? refreshedColumnProperty* ;
refreshedColumnProperty
    : 'NOT' 'NULL'
    | 'COMMENT' STRING_LITERAL
    | columnConstraint
    | columnMask_
    | 'GENERATED' 'ALWAYS' 'AS' '(' IDENTIFIER ')'
    | 'DEFAULT' INTEGER_VALUE
    ;
refreshedExpectation : 'CONSTRAINT' IDENTIFIER 'EXPECT' '(' IDENTIFIER ')' ('ON' 'VIOLATION' ('FAIL' 'UPDATE' | 'DROP' 'ROW'))? ;

// sql-ref-syntax-ddl-create-policy
createPolicy : 'CREATE' ('OR' 'REPLACE')? 'POLICY' IDENTIFIER 'ON' policyScope ('COMMENT' STRING_LITERAL)? policyBody ;
policyScope
    : 'CATALOG' IDENTIFIER
    | 'METASTORE'
    | 'SCHEMA' objectName
    | 'TABLE' objectName
    | ('MODEL' | 'MODEL' 'SERVICE' | 'MODEL' 'PROVIDER' 'SERVICE' | 'MCP' 'SERVICE' | 'AGENT' 'SERVICE' | 'SKILL') objectName
    ;
policyBody
    : 'ROW' 'FILTER' objectName 'TO' principalList_ ('EXCEPT' principalList_)? 'FOR' 'TABLES' ('WHEN' policyCondition)? matchColumns? ('USING' 'COLUMNS' '(' filterArgument (',' filterArgument)* ')')?
    | 'COLUMN' 'MASK' objectName 'TO' principalList_ ('EXCEPT' principalList_)? 'FOR' 'TABLES' ('WHEN' policyCondition)? matchColumns? 'ON' 'COLUMN' IDENTIFIER ('USING' 'COLUMNS' '(' filterArgument (',' filterArgument)* ')')?
    | 'TO' principalList_ ('EXCEPT' principalList_)? 'GRANT' 'SELECT' (',' 'MODIFY')* 'FOR' ('TABLES' | 'SCHEMAS') ('WHEN' policyCondition)?
    ;
principalList_ : principalName (',' principalName)* ;
policyCondition : IDENTIFIER '(' STRING_LITERAL ')' ;
matchColumns : 'MATCH' 'COLUMNS' policyCondition ('AS'? IDENTIFIER)? (',' policyCondition ('AS'? IDENTIFIER)?)* ;

// sql-ref-syntax-ddl-create-procedure
createProcedure : 'CREATE' ('OR' 'REPLACE')? 'PROCEDURE' ('IF' 'NOT' 'EXISTS')? objectName '(' (procedureParameter (',' procedureParameter)*)? ')' procedureCharacteristic* 'SQL' 'SECURITY' ('INVOKER' | 'DEFINER') procedureCharacteristic* 'AS' 'BEGIN' plainQuery ';' 'END' ;
procedureParameter : ('IN' | 'OUT' | 'INOUT')? IDENTIFIER databricksType ('DEFAULT' INTEGER_VALUE)? ('COMMENT' STRING_LITERAL)? ;
procedureCharacteristic
    : 'LANGUAGE' 'SQL'
    | 'NOT' 'DETERMINISTIC'
    | 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'MODIFIES' 'SQL' 'DATA'
    ;

// sql-ref-syntax-ddl-create-recipient
createRecipient : 'CREATE' 'RECIPIENT' ('IF' 'NOT' 'EXISTS')? IDENTIFIER ('USING' 'ID' STRING_LITERAL)? ('COMMENT' STRING_LITERAL)? ('PROPERTIES' propertyList_)? ;

// sql-ref-syntax-ddl-create-schema
createSchema : 'CREATE' ('SCHEMA' | 'DATABASE') ('IF' 'NOT' 'EXISTS')? objectName createSchemaClause* ;
createSchemaClause
    : 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'LOCATION' STRING_LITERAL
    | 'MANAGED' 'LOCATION' STRING_LITERAL
    | 'RETAIN' 'DROPPED' 'FOR' INTEGER_VALUE retentionUnit
    | 'WITH' 'DBPROPERTIES' propertyList_
    ;

// sql-ref-syntax-ddl-create-share
createShare : 'CREATE' 'SHARE' ('IF' 'NOT' 'EXISTS')? IDENTIFIER ('COMMENT' STRING_LITERAL)? ;

// sql-ref-syntax-ddl-create-sql-function
createFunctionBody : 'CREATE' ('OR' 'REPLACE')? ('TEMPORARY' | 'TEMP')? 'FUNCTION' ('IF' 'NOT' 'EXISTS')? objectName '(' (functionParameter (',' functionParameter)*)? ')' functionReturns? (functionCharacteristic* functionBody_ | 'RETURNS' 'INT' externalCharacteristic* 'LANGUAGE' ('PYTHON' | 'SCALA' | 'JAVA') externalCharacteristic* externalBody) ;
functionParameter : IDENTIFIER databricksType ('DEFAULT' INTEGER_VALUE)? ('COMMENT' STRING_LITERAL)? ;
functionReturns
    : 'RETURNS' databricksType
    | 'RETURNS' 'TABLE' ('(' IDENTIFIER databricksType ('COMMENT' STRING_LITERAL)? (',' IDENTIFIER databricksType)* ')')?
    ;
functionCharacteristic
    : 'LANGUAGE' 'SQL'
    | 'NOT'? 'DETERMINISTIC'
    | 'COMMENT' STRING_LITERAL
    | 'CONTAINS' 'SQL'
    | 'READS' 'SQL' 'DATA'
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    ;
externalCharacteristic
    : 'NOT'? 'DETERMINISTIC'
    | 'COMMENT' STRING_LITERAL
    | 'PARAMETER' 'STYLE' 'PANDAS'
    | 'CREDENTIALS' '(' serviceCredential (',' serviceCredential)* ')'
    | 'SECRETS' '(' IDENTIFIER '.' IDENTIFIER '.' IDENTIFIER (',' IDENTIFIER '.' IDENTIFIER '.' IDENTIFIER)* ')'
    | 'ENVIRONMENT' '(' IDENTIFIER '=' STRING_LITERAL (',' IDENTIFIER '=' STRING_LITERAL)* ')'
    | 'HANDLER' STRING_LITERAL
    ;
serviceCredential : IDENTIFIER ('DEFAULT' | 'AS' IDENTIFIER)? ;
functionBody_
    : 'RETURN' IDENTIFIER
    | 'RETURN' plainQuery
    ;
externalBody : 'AS' DOLLAR_QUOTED | 'AS' STRING_LITERAL ;

// sql-ref-syntax-ddl-create-streaming-table
createStreamingTable : ('CREATE' 'OR' ('REFRESH' | 'REPLACE') 'STREAMING' 'TABLE' | 'CREATE' 'STREAMING' 'TABLE' ('IF' 'NOT' 'EXISTS')?) objectName streamingColumns? streamingTableClause* streamingSource? ;
streamingColumns : '(' streamingColumn (',' streamingColumn)* (',' refreshedExpectation)* (',' tableConstraint)* ')' ;
streamingColumn : IDENTIFIER 'INT' refreshedColumnProperty* ;
streamingTableClause
    : 'USING' ('DELTA' | 'ICEBERG')
    | 'PARTITIONED' 'BY' '(' IDENTIFIER (',' IDENTIFIER)* ')'
    | clusterByClause_
    | 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' 'UTF8_BINARY'
    | 'TBLPROPERTIES' propertyList_
    | scheduleClause_
    | 'WITH' rowFilterClause_
    ;
streamingSource
    : 'AS' plainQuery
    | 'AS' 'SELECT' '*' 'FROM' 'STREAM' objectName
    | 'AS' 'SELECT' '*' 'FROM' 'STREAM' '(' objectName ')'
    | flowClause_
    ;
flowClause_
    : 'FLOW' 'INSERT' 'BY' 'NAME' plainQuery
    | 'FLOW' 'REPLACE' 'WHERE' IDENTIFIER 'BY' 'NAME' plainQuery
    | 'FLOW' 'REPLACE' 'USING' '(' IDENTIFIER (',' IDENTIFIER)* ')' 'SEQUENCE' 'BY' IDENTIFIER 'BY' 'NAME' plainQuery
    // sql-ref-syntax-ddl-create-streaming-table-auto-cdc
    | 'FLOW' 'AUTO' 'CDC' 'FROM' 'STREAM'? objectName 'KEYS' '(' IDENTIFIER (',' IDENTIFIER)* ')' ('IGNORE' 'NULL' 'UPDATES')? ('APPLY' 'AS' 'DELETE' 'WHEN' IDENTIFIER)? ('APPLY' 'AS' 'TRUNCATE' 'WHEN' IDENTIFIER)? 'SEQUENCE' 'BY' IDENTIFIER ('COLUMNS' cdcColumns)? ('STORED' 'AS' 'SCD' 'TYPE' ('1' | '2'))? ('TRACK' 'HISTORY' 'ON' cdcColumns)?
    ;
cdcColumns : '(' IDENTIFIER (',' IDENTIFIER)* ')' | '*' 'EXCEPT' '(' IDENTIFIER (',' IDENTIFIER)* ')' ;

// sql-ref-syntax-ddl-create-table-flow
createTableFlow : 'CREATE' 'TABLE' objectName streamingColumns? streamingTableClause* 'FLOW' 'INSERT' 'BY' 'NAME' plainQuery ;

// sql-ref-syntax-ddl-create-table-using
createTable
    : ('CREATE' 'OR')? 'REPLACE' ('TEMP' | 'TEMPORARY')? 'TABLE' objectName tableSpecification? ('USING' tableSource)? tableClause_* ('AS' plainQuery)?
    | 'CREATE' 'TABLE' objectName '(' IDENTIFIER 'BIGINT' 'GENERATED' ('ALWAYS' | 'BY' 'DEFAULT') 'AS' 'IDENTITY' ('(' ('START' 'WITH'? INTEGER_VALUE)? ('INCREMENT' 'BY'? INTEGER_VALUE)? ')')? ')'
    | 'CREATE' 'EXTERNAL'? 'TABLE' ('IF' 'NOT' 'EXISTS')? objectName tableSpecification? ('USING' tableSource)? tableClause_* ('AS' plainQuery)?
    | 'CREATE' ('TEMP' | 'TEMPORARY') 'TABLE' ('IF' 'NOT' 'EXISTS')? objectName tableSpecification? ('AS' plainQuery)?
    ;
tableSource : 'DELTA' | 'ICEBERG' | 'CSV' ;
tableSpecification : '(' tableColumn (',' tableColumn)* (',' tableConstraint)* ')' ;
tableColumn : IDENTIFIER databricksType tableColumnProperty* | IDENTIFIER 'STRING' 'COLLATE' COLLATION_TEXT ;
tableColumnProperty
    : 'NOT' 'NULL'
    | 'GENERATED' 'ALWAYS' 'AS' '(' IDENTIFIER ')'
    | 'DEFAULT' INTEGER_VALUE
    | 'COMMENT' STRING_LITERAL
    | columnConstraint
    | columnMask_
    ;
tableClause_
    : 'OPTIONS' propertyList_
    | 'PARTITIONED' 'BY' '(' IDENTIFIER databricksType? (',' IDENTIFIER databricksType?)* ')'
    | clusterByClause_
    | 'CLUSTERED' 'BY' '(' IDENTIFIER ')' ('SORTED' 'BY' '(' IDENTIFIER 'ASC'? ')')? 'INTO' INTEGER_VALUE 'BUCKETS'
    | 'LOCATION' STRING_LITERAL ('WITH' '(' 'CREDENTIAL' IDENTIFIER ')')?
    | 'COMMENT' STRING_LITERAL
    | 'TBLPROPERTIES' propertyList_
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'WITH' rowFilterClause_
    | 'RETAIN' 'DROPPED' 'FOR' INTEGER_VALUE retentionUnit
    | 'WITH' 'TAGS' tagList_
    ;

// sql-ref-syntax-ddl-create-table-like
createTableLikeClauses : 'CREATE' ('TEMP' | 'TEMPORARY')? 'TABLE' ('IF' 'NOT' 'EXISTS')? objectName 'LIKE' objectName tableLikeClause* ;
tableLikeClause
    : 'USING' tableSource
    | 'LOCATION' STRING_LITERAL
    | 'TBLPROPERTIES' propertyList_
    | 'STORED' 'AS' 'PARQUET'
    | 'INCLUDING' 'ALL'
    ;

// delta-clone
createTableClone
    : 'CREATE' 'TABLE' ('IF' 'NOT' 'EXISTS')? objectName ('SHALLOW' | 'DEEP')? 'CLONE' objectName cloneVersion? ('TBLPROPERTIES' propertyList_)? ('LOCATION' STRING_LITERAL)?
    | ('CREATE' 'OR')? 'REPLACE' 'TABLE' objectName ('SHALLOW' | 'DEEP')? 'CLONE' objectName ('TBLPROPERTIES' propertyList_)? ('LOCATION' STRING_LITERAL)?
    ;
cloneVersion : 'VERSION' 'AS' 'OF' INTEGER_VALUE | 'TIMESTAMP' 'AS' 'OF' STRING_LITERAL ;

// sql-ref-syntax-ddl-create-view
createView
    : 'CREATE' ('OR' 'REPLACE')? ('GLOBAL'? ('TEMPORARY' | 'TEMP'))? 'VIEW' ('IF' 'NOT' 'EXISTS')? objectName ('(' IDENTIFIER ('COMMENT' STRING_LITERAL)? (',' IDENTIFIER)* ')')? viewClause_* 'AS' plainQuery
    // the metric view form
    | 'CREATE' ('OR' 'REPLACE')? 'VIEW' ('IF' 'NOT' 'EXISTS')? objectName 'WITH' 'METRICS' 'LANGUAGE' 'YAML' ('COMMENT' STRING_LITERAL)? ('TBLPROPERTIES' propertyList_)? 'AS' yamlBody
    | 'CREATE' ('OR' 'REPLACE')? 'GLOBAL'? 'TEMPORARY' 'VIEW' ('IF' 'NOT' 'EXISTS')? objectName 'USING' 'CSV' ('OPTIONS' propertyList_)?
    ;
viewClause_
    : 'WITH' viewWith
    | 'WITH' '(' viewWith (',' viewWith)* ')'
    | 'COMMENT' STRING_LITERAL
    | 'DEFAULT' 'COLLATION' COLLATION_TEXT
    | 'TBLPROPERTIES' propertyList_
    | 'LANGUAGE' 'YAML'
    | 'LANGUAGE' 'SQL'
    | 'COPY'
    | 'NOCOPY'
    | 'SQL' 'SECURITY' ('INVOKER' | 'DEFINER')
    ;
viewWith : 'SCHEMA' ('BINDING' | 'COMPENSATION' | 'TYPE'? 'EVOLUTION') | 'METRICS' ;

// sql-ref-syntax-ddl-create-volume
createVolume
    : 'CREATE' 'VOLUME' ('IF' 'NOT' 'EXISTS')? objectName ('COMMENT' STRING_LITERAL)?
    | 'CREATE' 'EXTERNAL' 'VOLUME' ('IF' 'NOT' 'EXISTS')? objectName 'LOCATION' STRING_LITERAL ('COMMENT' STRING_LITERAL)?
    ;

// sql-ref-syntax-ddl-declare-variable
declareVariable : 'DECLARE' ('OR' 'REPLACE')? ('VARIABLE' | 'VAR')? IDENTIFIER (',' IDENTIFIER)* (databricksType | databricksType? ('DEFAULT' | '=') INTEGER_VALUE) ;

// --- DDL: DROP, REFRESH, REPAIR, tags, UNDROP, USE ---

// sql-ref-syntax-ddl-drop-*
dropCatalog : 'DROP' 'CATALOG' ('IF' 'EXISTS')? IDENTIFIER ('RESTRICT' | 'CASCADE')? ;
dropConnection : 'DROP' ('CONNECTION' | 'SERVER') ('IF' 'EXISTS')? IDENTIFIER ;
dropCredential : 'DROP' ('STORAGE' | 'SERVICE')? 'CREDENTIAL' ('IF' 'EXISTS')? IDENTIFIER 'FORCE'? ;
dropLocation : 'DROP' 'EXTERNAL' 'LOCATION' ('IF' 'EXISTS')? IDENTIFIER 'FORCE'? ;
dropPolicy : 'DROP' 'POLICY' IDENTIFIER 'ON' dropPolicyScope ;
dropPolicyScope : 'CATALOG' IDENTIFIER | 'METASTORE' | 'SCHEMA' objectName | 'TABLE' objectName | ('MODEL' 'SERVICE' | 'SKILL') objectName ;
dropProcedure : 'DROP' 'PROCEDURE' ('IF' 'EXISTS')? objectName ;
dropProvider : 'DROP' 'PROVIDER' ('IF' 'EXISTS')? IDENTIFIER ;
dropRecipient : 'DROP' 'RECIPIENT' ('IF' 'EXISTS')? IDENTIFIER ;
dropSchema : 'DROP' ('SCHEMA' | 'DATABASE') ('IF' 'EXISTS')? objectName ('RESTRICT' | 'CASCADE' | 'FORCE')? ;
dropShare : 'DROP' 'SHARE' ('IF' 'EXISTS')? IDENTIFIER ;
dropTable
    : 'DROP' 'TABLE' ('IF' 'EXISTS')? objectName ('FORCE' | 'PURGE')?
    | 'DROP' ('TEMP' | 'TEMPORARY') 'TABLE' ('IF' 'EXISTS')? objectName
    | 'DROP' 'STREAMING' 'TABLE' ('IF' 'EXISTS')? objectName
    ;
dropVariable : 'DROP' ('TEMPORARY' | 'TEMP') 'VARIABLE' ('IF' 'EXISTS')? objectName ;
dropView : 'DROP' 'MATERIALIZED'? 'VIEW' ('IF' 'EXISTS')? objectName ;
dropVolume : 'DROP' 'VOLUME' ('IF' 'EXISTS')? objectName ;

// sql-ref-syntax-ddl-refresh-foreign
refreshForeign
    : 'REFRESH' 'FOREIGN' 'CATALOG' IDENTIFIER
    | 'REFRESH' 'FOREIGN' ('SCHEMA' | 'TABLE') objectName ('RESOLVE' 'DBFS' 'LOCATION')?
    ;
// sql-ref-syntax-ddl-refresh-full
refreshFull : 'REFRESH' ('MATERIALIZED' 'VIEW' | 'STREAMING' 'TABLE' | 'TABLE') objectName 'FULL'? ('WHERE' IDENTIFIER)? ('SYNC' | 'ASYNC')? ;
// sql-ref-syntax-aux-cache-refresh-function
refreshFunction : 'REFRESH' 'FUNCTION' objectName ;
// sql-ref-syntax-ddl-repair-table
repairTable : 'MSCK'? 'REPAIR' 'TABLE' objectName (('ADD' | 'DROP' | 'SYNC') 'PARTITIONS' | 'SYNC' 'METADATA')? ;

// sql-ref-syntax-ddl-set-tag, unset-tag
setTag : 'SET' 'TAG' 'ON' tagTarget IDENTIFIER ('=' tagName_)? ;
unsetTag : 'UNSET' 'TAG' 'ON' tagTarget tagName_ ;
tagName_ : IDENTIFIER | BACKQUOTED_IDENTIFIER | STRING_LITERAL ;
tagTarget
    : 'CATALOG' IDENTIFIER
    | 'COLUMN' IDENTIFIER '.' IDENTIFIER
    | 'EXTERNAL' 'METADATA' IDENTIFIER
    | ('FUNCTION' | 'PROCEDURE') objectName
    | ('SCHEMA' | 'DATABASE') objectName
    | 'SECRET' objectName
    | 'TABLE' objectName
    | 'VIEW' objectName
    | 'VOLUME' objectName
    ;

// sql-ref-syntax-ddl-undrop-*
undropCatalog : 'UNDROP' 'CATALOG' (IDENTIFIER | 'WITH' 'ID' UUID_TEXT) ;
undropSchema : 'UNDROP' ('SCHEMA' | 'DATABASE') (objectName | 'WITH' 'ID' UUID_TEXT) ;
undropTable : 'UNDROP' ('MATERIALIZED' 'VIEW' | 'TABLE') (objectName | 'WITH' 'ID' UUID_TEXT) ;
undropVolume : 'UNDROP' 'VOLUME' (objectName | 'WITH' 'ID' UUID_TEXT) ;

// sql-ref-syntax-ddl-use-catalog, use-schema
useCatalog : 'USE' 'CATALOG' (IDENTIFIER | STRING_LITERAL)? ;
setCatalog : 'SET' 'CATALOG' (IDENTIFIER | STRING_LITERAL)? ;
useSchema : 'USE' ('SCHEMA' | 'DATABASE')? objectName ;

// --- DML and Delta ---

// sql-ref-syntax-dml-insert-into
insertForms
    : 'INSERT' ('WITH' 'SCHEMA' 'EVOLUTION')? ('OVERWRITE' | 'INTO') 'TABLE'? objectName partitionClause_? ('(' IDENTIFIER (',' IDENTIFIER)* ')' | 'BY' 'NAME')? plainQuery
    | 'INSERT' ('WITH' 'SCHEMA' 'EVOLUTION')? 'INTO' 'TABLE'? objectName ('(' IDENTIFIER (',' IDENTIFIER)* ')' | 'BY' 'NAME')? 'REPLACE' 'WHERE' IDENTIFIER plainQuery
    | 'INSERT' ('WITH' 'SCHEMA' 'EVOLUTION')? 'INTO' 'TABLE'? objectName ('BY' 'NAME')? 'REPLACE' 'USING' '(' IDENTIFIER (',' IDENTIFIER)* ')' plainQuery
    | 'INSERT' ('WITH' 'SCHEMA' 'EVOLUTION')? 'INTO' 'TABLE'? objectName ('(' IDENTIFIER (',' IDENTIFIER)* ')' | 'BY' 'NAME')? ('AS' IDENTIFIER)? 'REPLACE' 'ON' IDENTIFIER ('(' plainQuery ')' ('AS'? IDENTIFIER)? | plainQuery)
    | 'WITH' IDENTIFIER 'AS' '(' plainQuery ')' 'INSERT' 'INTO' objectName 'TABLE' IDENTIFIER
    | 'INSERT' 'INTO' objectName 'VALUES' '(' 'DEFAULT' (',' INTEGER_VALUE)* ')'
    ;

// delta-merge-into
mergeForms : mergeWith? 'MERGE' ('WITH' 'SCHEMA' 'EVOLUTION')? 'INTO' objectName IDENTIFIER? 'USING' objectName IDENTIFIER? 'ON' IDENTIFIER mergeWhen+ ;
mergeWith : 'WITH' IDENTIFIER 'AS' '(' plainQuery ')' ;
mergeWhen
    : 'WHEN' 'MATCHED' ('AND' IDENTIFIER)? 'THEN' mergeMatched
    | 'WHEN' 'NOT' 'MATCHED' ('BY' 'TARGET')? ('AND' IDENTIFIER)? 'THEN' mergeNotMatched
    | 'WHEN' 'NOT' 'MATCHED' 'BY' 'SOURCE' ('AND' IDENTIFIER)? 'THEN' mergeMatched
    ;
mergeMatched
    : 'DELETE'
    | 'UPDATE' 'SET' '*' ('EXCEPT' '(' IDENTIFIER (',' IDENTIFIER)* ')')?
    | 'UPDATE' 'SET' IDENTIFIER '=' (IDENTIFIER | 'DEFAULT') (',' IDENTIFIER '=' IDENTIFIER)*
    ;
mergeNotMatched
    : 'INSERT' '*' ('EXCEPT' '(' IDENTIFIER (',' IDENTIFIER)* ')')?
    | 'INSERT' '(' IDENTIFIER (',' IDENTIFIER)* ')' 'VALUES' '(' (IDENTIFIER | 'DEFAULT') (',' IDENTIFIER)* ')'
    | 'INSERT' 'VALUES' '(' IDENTIFIER ')'
    ;

// delta-delete-from, delta-update
deleteFrom : ('WITH' IDENTIFIER 'AS' '(' plainQuery ')')? 'DELETE' 'FROM' objectName ('AS'? IDENTIFIER)? ('WHERE' IDENTIFIER)? ;
updateTable : ('WITH' IDENTIFIER 'AS' '(' plainQuery ')')? 'UPDATE' objectName ('AS'? IDENTIFIER)? 'SET' IDENTIFIER ('.' IDENTIFIER)* '=' (IDENTIFIER | 'DEFAULT') (',' IDENTIFIER '=' IDENTIFIER)* ('WHERE' IDENTIFIER)? ;

// delta-copy-into
copyInto : 'COPY' 'INTO' objectName ('BY' 'POSITION' | '(' IDENTIFIER (',' IDENTIFIER)* ')')? 'FROM' copySource 'FILEFORMAT' '=' IDENTIFIER copyValidate? copyFiles? ('FORMAT_OPTIONS' copyOptions)? ('COPY_OPTIONS' copyOptions)? ;
copySource : copyLocation | '(' 'SELECT' (IDENTIFIER | '*') (',' IDENTIFIER)* 'FROM' copyLocation ')' ;
copyLocation : STRING_LITERAL ('WITH' '(' copyCredential? ('ENCRYPTION' copyOptions)? ')')? ;
copyCredential : 'CREDENTIAL' (IDENTIFIER | copyOptions) ;
copyValidate : 'VALIDATE' ('ALL' | INTEGER_VALUE 'ROWS')? ;
copyFiles : 'FILES' '=' '(' STRING_LITERAL (',' STRING_LITERAL)* ')' | 'PATTERN' '=' STRING_LITERAL ;
copyOptions : '(' copyOption (',' copyOption)* ')' ;
copyOption : STRING_LITERAL '=' (STRING_LITERAL | 'TRUE' | INTEGER_VALUE) ;

// delta-convert-to-delta
convertToDelta : 'CONVERT' 'TO' 'DELTA' (objectName | IDENTIFIER '.' BACKQUOTED_IDENTIFIER) ('NO' 'STATISTICS')? ('PARTITIONED' 'BY' '(' IDENTIFIER 'INT' (',' IDENTIFIER 'INT')* ')')? ;
// delta-create-bloomfilter-index, delta-drop-bloomfilter-index
createBloomfilterIndex : 'CREATE' 'BLOOMFILTER' 'INDEX' 'ON' 'TABLE'? objectName 'FOR' 'COLUMNS' '(' IDENTIFIER ('OPTIONS' propertyList_)? (',' IDENTIFIER)* ')' ('OPTIONS' propertyList_)? ;
dropBloomfilterIndex : 'DROP' 'BLOOMFILTER' 'INDEX' 'ON' 'TABLE'? objectName ('FOR' 'COLUMNS' '(' IDENTIFIER (',' IDENTIFIER)* ')')? ;
// delta-describe-history
describeHistory : ('DESCRIBE' | 'DESC') 'HISTORY' (objectName | STRING_LITERAL) ('LIMIT' INTEGER_VALUE)? ;
describeDetail : ('DESCRIBE' | 'DESC') 'DETAIL' (objectName | STRING_LITERAL) ;
// delta-fsck
fsckRepair : 'FSCK' 'REPAIR' 'TABLE' objectName ('METADATA' 'ONLY' | 'VERIFY' 'ALL' 'FILES' | 'VERIFY' 'FILES' 'MODIFIED' 'BETWEEN' STRING_LITERAL 'AND' STRING_LITERAL)? ('DRY' 'RUN')? ;
// delta-generate
generateManifest : 'GENERATE' IDENTIFIER 'FOR' 'TABLE' objectName ;
// delta-optimize
optimizeTable
    : 'OPTIMIZE' (objectName | STRING_LITERAL) 'FULL'? ('WHERE' IDENTIFIER)? ('ZORDER' 'BY' '(' IDENTIFIER (',' IDENTIFIER)* ')')?
    | 'OPTIMIZE' objectName 'ZORDER' 'BY' IDENTIFIER (',' IDENTIFIER)*
    | 'OPTIMIZE' objectName 'EXTENDED'
    ;
// delta-reorg-table
reorgTable
    : 'REORG' 'TABLE'? objectName ('WHERE' IDENTIFIER)? 'APPLY' '(' 'PURGE' ')'
    | 'REORG' 'TABLE'? objectName 'APPLY' '(' 'UPGRADE' 'UNIFORM' '(' 'ICEBERG_COMPAT_VERSION' '=' INTEGER_VALUE ')' ')'
    | 'REORG' 'TABLE'? objectName 'APPLY' '(' 'CHECKPOINT' ')'
    | 'REORG' 'TABLE'? objectName 'APPLY' '(' 'SET' 'PARQUET' '(' 'FORMAT_VERSION' '=' DECIMAL_VALUE ')' ')'
    ;
// delta-restore
restoreTable : 'RESTORE' 'TABLE'? objectName 'TO'? ('TIMESTAMP' 'AS' 'OF' (STRING_LITERAL | IDENTIFIER '(' ')') | 'VERSION' 'AS' 'OF' INTEGER_VALUE) ;
// delta-vacuum
vacuumTable
    : 'VACUUM' (objectName | STRING_LITERAL) ('FULL' | 'LITE')? ('RETAIN' INTEGER_VALUE 'HOURS')? ('DRY' 'RUN')?
    | 'VACUUM' objectName 'USING' 'INVENTORY' (objectName | '(' plainQuery ')') ('RETAIN' DECIMAL_VALUE 'HOURS')? ('DRY' 'RUN')?
    ;
// delta-cache
cacheSelect : 'CACHE' 'SELECT' (IDENTIFIER | '*') (',' IDENTIFIER)* 'FROM' objectName ('WHERE' IDENTIFIER)? ;

// --- security ---

// security-alter-group, create-group, drop-group
alterGroup : 'ALTER' 'GROUP' principalName ('ADD' | 'DROP') groupMembers+ ;
groupMembers : 'GROUP' principalName (',' principalName)* | 'USER' principalName (',' principalName)* ;
createGroup : 'CREATE' 'GROUP' principalName ('WITH' ('USER' principalName (',' principalName)*)? 'GROUP' principalName (',' principalName)* | 'WITH' 'USER' principalName (',' principalName)*)? ;
dropGroup : 'DROP' 'GROUP' principalName ;

// security-grant, security-revoke, security-deny
grantPrivilege : 'GRANT' grantedPrivileges 'ON' grantSecurable 'TO' principalName (',' principalName)* ('WITH' 'GRANT' 'OPTION')? ;
revokePrivilege : 'REVOKE' ('GRANT' 'OPTION' 'FOR')? grantedPrivileges 'ON' grantSecurable 'FROM' principalName (',' principalName)* ;
denyPrivilege : 'DENY' grantedPrivileges 'ON' grantSecurable 'TO' principalName ;
grantedPrivileges : 'ALL' 'PRIVILEGES' | privilegeType (',' privilegeType)* ;
// sql-ref-privileges, sql-ref-privileges-hms
privilegeType
    : 'SELECT' | 'MODIFY' | 'USAGE' | 'CREATE' | 'READ_METADATA' | 'EXECUTE' | 'MANAGE' | 'APPLY' 'TAG' | 'BROWSE'
    | 'ACCESS' | 'CREATE' 'CATALOG' | 'CREATE' 'CONNECTION' | 'CREATE' 'EXTERNAL' 'LOCATION' | 'CREATE' 'EXTERNAL' 'TABLE'
    | 'CREATE' 'EXTERNAL' 'VOLUME' | 'CREATE' 'FOREIGN' 'CATALOG' | 'CREATE' 'FOREIGN' 'SECURABLE' | 'CREATE' 'FUNCTION'
    | 'CREATE' 'MANAGED' 'STORAGE' | 'CREATE' 'MATERIALIZED' 'VIEW' | 'CREATE' 'MODEL' | 'CREATE' 'PROVIDER'
    | 'CREATE' 'RECIPIENT' | 'CREATE' 'SCHEMA' | 'CREATE' 'SERVICE' 'CREDENTIAL' | 'CREATE' 'SHARE'
    | 'CREATE' 'STORAGE' 'CREDENTIAL' | 'CREATE' 'TABLE' | 'CREATE' 'VOLUME' | 'EXTERNAL' 'USE' 'LOCATION'
    | 'EXTERNAL' 'USE' 'SCHEMA' | 'READ' 'FILES' | 'READ' 'VOLUME' | 'REFRESH' | 'SET' 'SHARE' 'PERMISSION'
    | 'USE' 'CATALOG' | 'USE' 'CONNECTION' | 'USE' 'MARKETPLACE' 'ASSETS' | 'USE' 'PROVIDER' | 'USE' 'RECIPIENT'
    | 'USE' 'SCHEMA' | 'USE' 'SHARE' | 'WRITE' 'FILES' | 'WRITE' 'VOLUME' | 'MODIFY_CLASSPATH' | 'CREATE_NAMED_FUNCTION'
    ;
grantSecurable
    : 'TABLE'? objectName
    | 'CATALOG' IDENTIFIER?
    | 'CONNECTION' IDENTIFIER
    | 'CLEAN' 'ROOM' IDENTIFIER
    | 'EXTERNAL' 'LOCATION' IDENTIFIER
    | 'EXTERNAL' 'METADATA' IDENTIFIER
    | 'FUNCTION' objectName
    | 'METASTORE'
    | 'PROCEDURE' objectName
    | ('SCHEMA' | 'DATABASE') objectName
    | 'SHARE' IDENTIFIER
    | ('STORAGE' | 'SERVICE')? 'CREDENTIAL' IDENTIFIER
    | 'MATERIALIZED' 'VIEW' objectName
    | 'VIEW' objectName
    | 'VOLUME' objectName
    | 'ANY' 'FILE'
    | 'ANONYMOUS' 'FUNCTION'
    | 'MODEL' objectName
    | 'PROVIDER' IDENTIFIER
    | 'RECIPIENT' IDENTIFIER
    ;
// security-grant-share, security-revoke-share
grantShare : 'GRANT' 'SELECT' 'ON' 'SHARE' IDENTIFIER 'TO' 'RECIPIENT' IDENTIFIER ;
revokeShare : 'REVOKE' 'SELECT' 'ON' 'SHARE' IDENTIFIER 'FROM' 'RECIPIENT' IDENTIFIER ;
// security-msck
msckRepairPrivileges : 'MSCK' 'REPAIR' msckObject 'PRIVILEGES' ;
msckObject : ('SCHEMA' | 'DATABASE') objectName | 'FUNCTION' objectName | 'TABLE' objectName | 'VIEW' objectName | 'ANONYMOUS' 'FUNCTION' | 'ANY' 'FILE' | 'CATALOG' ;
// security-show-grant, show-grant-on-share, show-grant-to-recipient
showGrants
    : 'SHOW' ('GRANTS' | 'GRANT') principalName? 'ON' showGrantSecurable
    | 'SHOW' ('GRANTS' | 'GRANT') 'TO' 'RECIPIENT' IDENTIFIER
    ;
showGrantSecurable : 'TABLE'? objectName | 'CATALOG' IDENTIFIER | 'SCHEMA' objectName | 'SHARE' IDENTIFIER | 'METASTORE' | 'VOLUME' objectName | 'EXTERNAL' 'LOCATION' IDENTIFIER | 'STORAGE' 'CREDENTIAL' IDENTIFIER | 'FUNCTION' objectName | 'VIEW' objectName | 'CONNECTION' IDENTIFIER ;

// --- auxiliary statements ---

// sql-ref-syntax-aux-analyze-*
analyzeTable
    : 'ANALYZE' 'TABLE' objectName partitionClause_? 'COMPUTE' 'DELTA'? 'STATISTICS' ('NOSCAN' | 'FOR' 'COLUMNS' IDENTIFIER (',' IDENTIFIER)* | 'FOR' 'ALL' 'COLUMNS')?
    | 'ANALYZE' 'TABLES' (('FROM' | 'IN') objectName)? 'COMPUTE' 'STATISTICS' 'NOSCAN'?
    | 'ANALYZE' 'TABLE' objectName 'COMPUTE' 'STORAGE' 'METRICS' ('USING' 'INVENTORY' 'LOCATION' STRING_LITERAL 'CONF' IDENTIFIER)?
    | 'ANALYZE' 'TABLE' objectName 'DROP' ('MANUAL' | 'AUTO' | 'ALL')? 'STATISTICS'
    ;
// sql-ref-syntax-aux-call
callProcedure : 'CALL' objectName '(' (callArgument (',' callArgument)*)? ')' ;
callArgument : INTEGER_VALUE | IDENTIFIER '=>' INTEGER_VALUE ;
// sql-ref-syntax-aux-execute-immediate
executeImmediate : 'EXECUTE' 'IMMEDIATE' (STRING_LITERAL | IDENTIFIER) ('INTO' IDENTIFIER (',' IDENTIFIER)*)? ('USING' INTEGER_VALUE ('AS'? IDENTIFIER)? (',' INTEGER_VALUE)*)? ;
// sql-ref-syntax-aux-conf-mgmt-set-path, set-collation, set-query-tags
setPath : 'SET' 'PATH' '=' pathElement (',' twoPartName)* ;
pathElement : 'DEFAULT_PATH' | 'SYSTEM_PATH' | 'CURRENT_SCHEMA' | 'PATH' | twoPartName ;
setCollation : 'SET' 'COLLATION' COLLATION_TEXT ;
setQueryTags : 'SET' 'QUERY_TAGS' ('[' STRING_LITERAL ']' '=' STRING_LITERAL (',' 'QUERY_TAGS' '[' STRING_LITERAL ']' '=' STRING_LITERAL)*)? ;
// sql-ref-syntax-aux-set-recipient
setRecipient : 'SET' 'RECIPIENT' IDENTIFIER ;
// sql-ref-syntax-aux-connector-*
connectorGet : 'GET' VOLUME_PATH 'TO' STRING_LITERAL ;
connectorPut : 'PUT' STRING_LITERAL 'INTO' VOLUME_PATH 'OVERWRITE'? ;
connectorRemove : 'REMOVE' VOLUME_PATH ;
// sql-ref-syntax-aux-list
listUrl : 'LIST' STRING_LITERAL ('WITH' '(' 'CREDENTIAL' IDENTIFIER ')')? ('LIMIT' INTEGER_VALUE)? ;
// sql-ref-syntax-aux-describe-*
describeCatalog : ('DESC' | 'DESCRIBE') 'CATALOG' 'EXTENDED'? IDENTIFIER ;
describeConnection : ('DESC' | 'DESCRIBE') 'CONNECTION' IDENTIFIER ;
describeCredential : ('DESC' | 'DESCRIBE') ('STORAGE' | 'SERVICE')? 'CREDENTIAL' IDENTIFIER ;
describeLocation : ('DESC' | 'DESCRIBE') 'EXTERNAL' 'LOCATION' IDENTIFIER ;
describePolicy : ('DESC' | 'DESCRIBE') 'POLICY' IDENTIFIER 'ON' policyScope ;
describeProcedure : ('DESC' | 'DESCRIBE') 'PROCEDURE' 'EXTENDED'? objectName ;
describeProvider : ('DESC' | 'DESCRIBE') 'PROVIDER' IDENTIFIER ;
describeRecipient : ('DESC' | 'DESCRIBE') 'RECIPIENT' IDENTIFIER ;
describeShare : ('DESC' | 'DESCRIBE') 'SHARE' IDENTIFIER ;
describeVolume : ('DESC' | 'DESCRIBE') 'VOLUME' objectName ;
describeTableJson : ('DESC' | 'DESCRIBE') 'TABLE'? 'EXTENDED'? objectName (partitionClause_ | IDENTIFIER)? | ('DESC' | 'DESCRIBE') 'TABLE'? 'EXTENDED' objectName partitionClause_? 'AS' 'JSON' ;
// sql-ref-syntax-aux-show-*
showAllInShare : 'SHOW' 'ALL' 'IN' 'SHARE' IDENTIFIER ;
showCatalogs
    : 'SHOW' 'CATALOGS' ('LIKE'? STRING_LITERAL)?
    | 'SHOW' 'CATALOGS' 'DROPPED' ('LIMIT' INTEGER_VALUE)?
    ;
showConnections : 'SHOW' 'CONNECTIONS' ('LIKE'? STRING_LITERAL)? ;
showCredentials : 'SHOW' ('STORAGE' | 'SERVICE')? 'CREDENTIALS' ;
showGroups : 'SHOW' 'GROUPS' ('WITH' 'USER' principalName | 'WITH' 'GROUP' principalName)? ('LIKE'? STRING_LITERAL)? ;
showLocations : 'SHOW' 'EXTERNAL' 'LOCATIONS' ;
showPolicies : 'SHOW' 'EFFECTIVE'? 'POLICIES' 'ON' policyScope ;
showProcedures : 'SHOW' 'PROCEDURES' (('FROM' | 'IN') objectName)? ('LIKE'? STRING_LITERAL)? ;
showProviders : 'SHOW' 'PROVIDERS' ('LIKE'? STRING_LITERAL)? ;
showRecipients : 'SHOW' 'RECIPIENTS' ('LIKE'? STRING_LITERAL)? ;
showSchemasDropped : 'SHOW' ('SCHEMAS' | 'DATABASES') 'DROPPED' (('FROM' | 'IN') IDENTIFIER)? ('LIMIT' INTEGER_VALUE)? ;
showShares
    : 'SHOW' 'SHARES' ('LIKE'? STRING_LITERAL)?
    | 'SHOW' 'SHARES' 'IN' 'PROVIDER' IDENTIFIER ('LIKE'? STRING_LITERAL)?
    ;
showTablesDropped : 'SHOW' 'TABLES' 'DROPPED' (('FROM' | 'IN') objectName)? ('LIMIT' INTEGER_VALUE)? ;
showUsers : 'SHOW' 'USERS' ('LIKE'? STRING_LITERAL)? ;
showVolumes
    : 'SHOW' 'VOLUMES' (('FROM' | 'IN') objectName)? ('LIKE'? STRING_LITERAL)?
    | 'SHOW' 'VOLUMES' 'DROPPED' (('FROM' | 'IN') objectName)? ('LIMIT' INTEGER_VALUE)?
    ;
showStatistics : 'SHOW' 'STATISTICS' ('FROM' | 'IN')? objectName ('FOR' 'COLUMNS' IDENTIFIER (',' IDENTIFIER)* | 'FOR' 'ALL' 'COLUMNS')? 'AS' 'JSON' ;
// sql-ref-syntax-aux-sync
syncObject : 'SYNC' ('SCHEMA' | 'TABLE') objectName ('AS' 'EXTERNAL')? 'FROM' objectName ('SET' 'OWNER' principalName)? ('DRY' 'RUN')? ;
// sql-ref-syntax-txn-*
beginTransaction : 'BEGIN' ('TRANSACTION' | 'WORK') | 'START' 'TRANSACTION' ;
commitTransaction : 'COMMIT' ('TRANSACTION' | 'WORK')? ;
rollbackTransaction : 'ROLLBACK' ('TRANSACTION' | 'WORK')? ;

// --- control-flow/* ---

scriptBlock : 'BEGIN' ('NOT' 'ATOMIC')? scriptDeclaration* (scriptStatement ';')* 'END' ;
scriptDeclaration
    : 'DECLARE' IDENTIFIER (',' IDENTIFIER)* 'INT' ('DEFAULT' INTEGER_VALUE)? ';'
    | 'DECLARE' IDENTIFIER 'CONDITION' ('FOR' 'SQLSTATE' 'VALUE'? SQLSTATE_TEXT)? ';'
    | 'DECLARE' IDENTIFIER ('ASENSITIVE' | 'INSENSITIVE')? 'CURSOR' 'FOR' plainQuery ('FOR' 'READ' 'ONLY')? ';'
    | 'DECLARE' ('EXIT' | 'CONTINUE') 'HANDLER' 'FOR' handlerCondition (',' 'SQLSTATE' SQLSTATE_TEXT)* handlerAction ';'
    | 'DECLARE' IDENTIFIER 'CONDITION' ';' 'DECLARE' 'EXIT' 'HANDLER' 'FOR' IDENTIFIER 'BEGIN' 'END' ';'
    ;
handlerCondition : 'SQLEXCEPTION' | 'NOT' 'FOUND' | 'SQLSTATE' 'VALUE'? SQLSTATE_TEXT ;
handlerAction : 'BEGIN' 'END' | 'BEGIN' handlerStatement ';' 'END' | plainQuery | 'SET' IDENTIFIER '=' INTEGER_VALUE ;
handlerStatement
    // get-diagnostics-stmt, resignal-stmt
    : 'GET' 'DIAGNOSTICS' 'CONDITION' '1' IDENTIFIER '=' ('MESSAGE_TEXT' | 'RETURNED_SQLSTATE' | 'MESSAGE_ARGUMENTS' | 'CONDITION_IDENTIFIER' | 'LINE_NUMBER') (',' IDENTIFIER '=' 'MESSAGE_TEXT')*
    | 'RESIGNAL'
    ;
scriptStatement
    : plainQuery
    // open-stmt, fetch-stmt, close-stmt
    | 'OPEN' IDENTIFIER ('USING' INTEGER_VALUE ('AS' IDENTIFIER)? (',' INTEGER_VALUE)*)?
    | 'FETCH' ('NEXT'? 'FROM')? IDENTIFIER 'INTO' IDENTIFIER (',' IDENTIFIER)*
    | 'CLOSE' IDENTIFIER
    | 'GET' 'DIAGNOSTICS' IDENTIFIER '=' ('TRANSACTION_ACTIVE' | 'ROW_COUNT') (',' IDENTIFIER '=' 'ROW_COUNT')*
    // signal-stmt
    | 'BEGIN' 'DECLARE' IDENTIFIER 'CONDITION' ';' 'SIGNAL' IDENTIFIER ('SET' ('MESSAGE_ARGUMENTS' '=' IDENTIFIER | 'MESSAGE_TEXT' '=' STRING_LITERAL))? ';' 'END'
    | 'SIGNAL' 'SQLSTATE' 'VALUE'? SQLSTATE_TEXT ('SET' 'MESSAGE_TEXT' '=' STRING_LITERAL)?
    // for-stmt, if-stmt, while-stmt, repeat-stmt, loop-stmt, case-stmt
    | (IDENTIFIER ':')? 'FOR' (IDENTIFIER 'AS')? plainQuery 'DO' plainQuery ';' 'END' 'FOR'
    | 'IF' IDENTIFIER 'THEN' plainQuery ';' ('ELSEIF' IDENTIFIER 'THEN' plainQuery ';')* ('ELSE' plainQuery ';')? 'END' 'IF'
    | (IDENTIFIER ':')? 'WHILE' IDENTIFIER 'DO' plainQuery ';' 'END' 'WHILE'
    | (IDENTIFIER ':')? 'REPEAT' plainQuery ';' 'UNTIL' IDENTIFIER 'END' 'REPEAT'
    | (IDENTIFIER ':')? 'LOOP' plainQuery ';' 'END' 'LOOP'
    | 'CASE' IDENTIFIER? 'WHEN' IDENTIFIER 'THEN' plainQuery ';' ('ELSE' plainQuery ';')? 'END' 'CASE'
    ;

// --- queries ---

queryStatement
    : 'SELECT' selectExpression
    | 'SELECT' '*' 'FROM' fromItem
    // sql-ref-syntax-qry-select-qualify
    | 'SELECT' IDENTIFIER 'FROM' IDENTIFIER ('WHERE' IDENTIFIER)? ('GROUP' 'BY' groupByForm)? ('HAVING' IDENTIFIER)? ('QUALIFY' IDENTIFIER)? ('WINDOW' IDENTIFIER 'AS' '(' ')')?
    // sql-ref-syntax-qry-select-cte
    | 'WITH' 'RECURSIVE' IDENTIFIER ('(' IDENTIFIER ')')? ('MAX' 'RECURSION' 'LEVEL' INTEGER_VALUE)? 'AS'? '(' plainQuery ')' plainQuery
    // sql-ref-syntax-qry-select-orderby, limit, offset
    | plainQuery 'ORDER' 'BY' ('ALL' | IDENTIFIER) ('ASC' | 'DESC')? ('NULLS' ('FIRST' | 'LAST'))? ('LIMIT' ('ALL' | INTEGER_VALUE))? ('OFFSET' INTEGER_VALUE)?
    // sql-ref-syntax-qry-pipeline, sql-ref-syntax-qry-select-pipeop
    | ('FROM' | 'TABLE') IDENTIFIER ('|>' pipeOperation)+
    ;
groupByForm : 'ALL' | IDENTIFIER ('WITH' ('ROLLUP' | 'CUBE'))? | 'GROUPING' 'SETS' '(' '(' ')' (',' IDENTIFIER)* ')' ;
pipeOperation
    : 'SELECT' IDENTIFIER
    | 'EXTEND' IDENTIFIER ('AS'? IDENTIFIER)? (',' IDENTIFIER)*
    | 'SET' IDENTIFIER '=' IDENTIFIER (',' IDENTIFIER '=' IDENTIFIER)*
    | 'DROP' IDENTIFIER (',' IDENTIFIER)*
    | 'AS' IDENTIFIER
    | 'WHERE' IDENTIFIER
    | 'LIMIT' INTEGER_VALUE ('OFFSET' INTEGER_VALUE)?
    | 'AGGREGATE' 'count' '(' '*' ')' ('AS'? IDENTIFIER)? ('GROUP' 'BY' IDENTIFIER ('AS' IDENTIFIER)?)?
    | 'ORDER' 'BY' IDENTIFIER
    | 'UNION' 'ALL' plainQuery
    | 'TABLESAMPLE' '(' INTEGER_VALUE 'ROWS' ')'
    | binByClause
    ;

// sql-ref-syntax-qry-select-table-reference
fromItem
    : objectName tableTail
    | 'STREAM' objectName ('AS'? IDENTIFIER)?
    | 'STREAM' '(' objectName ')' ('AS'? IDENTIFIER)?
    | 'STREAM' IDENTIFIER '(' STRING_LITERAL ')' ('AS'? IDENTIFIER)?
    | IDENTIFIER '(' STRING_LITERAL (',' IDENTIFIER '=>' STRING_LITERAL)* ')' ('AS'? IDENTIFIER)?
    | IDENTIFIER '(' 'TABLE' '(' objectName ')' ('PARTITION' 'BY' IDENTIFIER | 'WITH' 'SINGLE' 'PARTITION')? ('ORDER' 'BY' IDENTIFIER)? ')'
    // sql-ref-syntax-qry-select-match-recognize
    | IDENTIFIER 'MATCH_RECOGNIZE' '(' ('PARTITION' 'BY' IDENTIFIER (',' IDENTIFIER)*)? ('ORDER' 'BY' IDENTIFIER)? ('MEASURES' IDENTIFIER 'AS' IDENTIFIER (',' IDENTIFIER 'AS' IDENTIFIER)*)? ('ONE' 'ROW' 'PER' 'MATCH' | 'ALL' 'ROWS' 'PER' 'MATCH' ('SHOW' 'EMPTY' 'MATCHES')?)? ('AFTER' 'MATCH' 'SKIP' 'PAST' 'LAST' 'ROW')? 'PATTERN' '(' rowPattern ')' 'DEFINE' IDENTIFIER 'AS' IDENTIFIER (',' IDENTIFIER 'AS' IDENTIFIER)* ')'
    // sql-ref-syntax-qry-select-bin-by
    | IDENTIFIER binByClause ('AS'? IDENTIFIER)?
    // sql-ref-syntax-qry-select-nearest-by
    | IDENTIFIER ('INNER' | 'LEFT' 'OUTER'?)? 'JOIN' IDENTIFIER ('APPROX' | 'EXACT') 'NEAREST' INTEGER_VALUE? 'BY' ('DISTANCE' | 'SIMILARITY') IDENTIFIER
    // sql-ref-syntax-qry-select-watermark
    | IDENTIFIER 'WATERMARK' IDENTIFIER 'DELAY' 'OF' 'INTERVAL' INTEGER_VALUE 'MINUTE' ('AS'? IDENTIFIER)?
    // sql-ref-syntax-qry-select-lateral-view, pivot, unpivot
    | IDENTIFIER 'PIVOT' '(' 'count' '(' '*' ')' ('AS'? IDENTIFIER)? 'FOR' IDENTIFIER 'IN' '(' INTEGER_VALUE ('AS'? IDENTIFIER)? (',' INTEGER_VALUE)* ')' ')'
    | IDENTIFIER 'UNPIVOT' (('INCLUDE' | 'EXCLUDE') 'NULLS')? '(' IDENTIFIER 'FOR' IDENTIFIER 'IN' '(' IDENTIFIER (',' IDENTIFIER)* ')' ')'
    | IDENTIFIER 'CROSS' 'JOIN' 'LATERAL' IDENTIFIER '(' IDENTIFIER ')'
    ;
binByClause : 'BIN' 'BY' '(' 'RANGE' IDENTIFIER 'TO' IDENTIFIER 'BIN' 'WIDTH' 'INTERVAL' NUMBER_TEXT 'MINUTE' ('ALIGN' 'TO' IDENTIFIER)? 'DISTRIBUTE' 'UNIFORM' '(' IDENTIFIER (',' IDENTIFIER)* ')' ('BIN_START' 'AS' IDENTIFIER)? ('BIN_END' 'AS' IDENTIFIER)? ('BIN_DISTRIBUTE_RATIO' 'AS' IDENTIFIER)? ')' ;
rowPattern
    : IDENTIFIER
    | IDENTIFIER ('*' | '+' | '?')
    | IDENTIFIER '{' INTEGER_VALUE '}'
    | IDENTIFIER '{' INTEGER_VALUE ',' INTEGER_VALUE? '}'
    | IDENTIFIER '{' ',' INTEGER_VALUE '}'
    | IDENTIFIER IDENTIFIER
    | IDENTIFIER '|' IDENTIFIER
    | '(' IDENTIFIER ')'
    | 'PERMUTE' '(' IDENTIFIER ',' IDENTIFIER (',' IDENTIFIER)* ')'
    | '^' IDENTIFIER
    | IDENTIFIER '$'
    ;
// sql-ref-names: a table name's time travel and options
tableTail
    : 'TIMESTAMP' 'AS' 'OF' STRING_LITERAL
    | 'VERSION' 'AS' 'OF' INTEGER_VALUE
    | 'FOR' ('SYSTEM_TIMESTAMP' | 'SYSTEM_TIME') 'AS' 'OF' STRING_LITERAL
    | 'FOR' ('SYSTEM_VERSION' | 'VERSION') 'AS' 'OF' INTEGER_VALUE
    | 'WITH' '(' (IDENTIFIER | STRING_LITERAL) '='? STRING_LITERAL (',' BACKQUOTED_IDENTIFIER '=' STRING_LITERAL)* ')'
    ;

// Expressions the pages of functions/ and sql-ref-* add to Spark's.
selectExpression
    // functions/colonsign, sql-ref-json-path-expression
    : IDENTIFIER ':' IDENTIFIER jsonStep*
    | IDENTIFIER ':' '[' INTEGER_VALUE ']' jsonStep*
    | IDENTIFIER ':' '[' STRING_LITERAL ']' jsonStep*
    | IDENTIFIER ':' BACKQUOTED_IDENTIFIER
    | IDENTIFIER ':' IDENTIFIER '::' databricksType
    | IDENTIFIER '.' IDENTIFIER ':' IDENTIFIER
    | '(' IDENTIFIER ')' ':' IDENTIFIER
    | IDENTIFIER '(' IDENTIFIER ')' ':' IDENTIFIER
    // functions/coloncolonsign, functions/questiondoublecolonsign
    | IDENTIFIER '::' databricksType
    | IDENTIFIER '?::' databricksType
    | 'CAST' '(' IDENTIFIER 'AS' databricksType ')'
    | 'TRY_CAST' '(' IDENTIFIER 'AS' databricksType ')'
    // functions/bracketsign, functions/dotsign
    | IDENTIFIER '[' INTEGER_VALUE ']'
    // functions/filter, listagg, percentile_cont
    | 'listagg' '(' 'DISTINCT'? IDENTIFIER (',' STRING_LITERAL)? ')' ('WITHIN' 'GROUP' '(' 'ORDER' 'BY' IDENTIFIER ')')? ('FILTER' '(' 'WHERE' IDENTIFIER ')')?
    // functions/case, functions/like
    | IDENTIFIER 'NOT'? ('LIKE' | 'ILIKE') ('ANY' | 'SOME' | 'ALL') '(' STRING_LITERAL (',' STRING_LITERAL)* ')'
    // sql-ref-lambda-functions
    | 'transform' '(' IDENTIFIER ',' IDENTIFIER '->' IDENTIFIER ')'
    | 'aggregate' '(' IDENTIFIER ',' INTEGER_VALUE ',' '(' IDENTIFIER ',' IDENTIFIER ')' '->' IDENTIFIER ')'
    // sql-ref-syntax-qry-star
    | '*' 'EXCEPT' '(' IDENTIFIER (',' IDENTIFIER)* ')'
    | IDENTIFIER 'IS' 'NOT'? 'DISTINCT' 'FROM' IDENTIFIER
    | IDENTIFIER 'COLLATE' COLLATION_TEXT
    ;
jsonStep : '.' IDENTIFIER | ':' IDENTIFIER | '[' INTEGER_VALUE ']' | '[' '*' ']' | '[' STRING_LITERAL ']' ;
