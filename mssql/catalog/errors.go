package catalog

import "fmt"

// Error is a SQL Server catalog execution error carrying the SQL Server error
// number (matching mssql.Error.Number).
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("Msg %d: %s", e.Code, e.Message)
}

const (
	ErrSyntax                         = 102
	ErrInvalidTableDef                = 173
	ErrTypeNotFound                   = 218
	ErrTypeExists                     = 219
	ErrInvalidAliasBaseType           = 222
	ErrOperandTypeClash               = 206
	ErrInvalidColumnName              = 207
	ErrInvalidObjectName              = 208
	ErrUnknownType                    = 243
	ErrSelectStarWithoutFrom          = 263
	ErrTableTypeColumn                = 350
	ErrCollateInvalidType             = 447
	ErrInvalidCollation               = 448
	ErrObjectNotFound                 = 1088
	ErrFKComputedOnUpdate             = 1715
	ErrDropIndexFilestreamOn          = 1716
	ErrFilestreamOnNonclustered       = 1727
	ErrAddDefaultColumnNotFound       = 1752
	ErrFKCrossDatabase                = 1763
	ErrFKComputedNotPersisted         = 1764
	ErrFKComputedOnDelete             = 1765
	ErrFKInvalidRefTable              = 1767
	ErrFKColumnNotFound               = 1769
	ErrFKColumnCountMismatch          = 1774
	ErrFKNoCandidateKey               = 1776
	ErrMultiplePrimaryKeys            = 1779
	ErrColumnAlreadyHasDefault        = 1781
	ErrMultipleClusteredIndex         = 1902
	ErrDropExistingConstraintMismatch = 1907
	ErrDupIndexColumn                 = 1909
	ErrIndexColumnNotFound            = 1911
	ErrDupIndex                       = 1913
	ErrIndexInvalidObject             = 1914
	ErrIgnoreDupKeyNonunique          = 1916
	ErrInvalidFilegroup               = 1921
	ErrViewNotSchemaBound             = 1939
	ErrIndexOnViewNotAllowed          = 1940
	ErrNonUniqueClusteredOnView       = 1941
	ErrFileTableNotSupported          = 1969
	ErrIncompatibleAlterType          = 2010
	ErrDupColumn                      = 2705
	ErrSchemaNotFound                 = 2760
	ErrDupObject                      = 2714
	ErrUnknownColumnType              = 2715
	ErrTypeWidth                      = 2716
	ErrIndexNotFound                  = 2727
	ErrMultipleIdentityColumns        = 2744
	ErrIdentityColumnType             = 2749
	ErrIdentitySeed                   = 2752
	ErrIdentityIncrement              = 2753
	ErrRowguidcolType                 = 2761
	ErrCannotDropNotFound             = 3701
	ErrCannotDropWrongKind            = 3705
	ErrDropIndexReferencedByFK        = 3723
	ErrDropConstraintReferencedByFK   = 3725
	ErrDropTableReferencedByFK        = 3726
	ErrConstraintNotFound             = 3728
	ErrDropSchemaNotEmpty             = 3729
	ErrDropTypeInUse                  = 3732
	ErrOnlineDropNonClustered         = 3745
	ErrDropIndexClusteredOpt          = 3748
	ErrTruncateNotFound               = 4701
	ErrTruncateNotTable               = 4708
	ErrTruncateReferencedByFK         = 4712
	ErrAlterTableNotFound             = 4902
	ErrAlterTableNotTable             = 4909
	ErrCheckConstraintNotFound        = 4917
	ErrAlterColPersistedNonComp       = 4919
	ErrDropLastColumn                 = 4923
	ErrAlterColNotFound               = 4924
	ErrRowguidcolExists               = 4925
	ErrDropRowguidcolMissing          = 4926
	ErrAlterComputedColumn            = 4928
	ErrSwitchSameTable                = 4955
	ErrDropRowguidcolOtherColumn      = 4989
	ErrAlterColNFRNotIdentity         = 4991
	ErrColumnDependentObject          = 5074
	ErrDropPKWithXMLIndex             = 6322
	ErrXmlIndexNonXmlCol              = 6330
	ErrXmlIndexMissingPrimary         = 6333
	ErrXmlIndexNotTable               = 6334
	ErrAssemblyNotFound               = 6528
	ErrCompressionTwice               = 7711
	ErrPartitionRangeReversed         = 7728
	ErrRebuildPartitionInvalid        = 7729
	ErrXMLCompressionTwice            = 7741
	ErrXMLPartitionRangeReversed      = 7742
	ErrDropExistingIndexNotFound      = 7999
	ErrMultipleSelectIntoIdentities   = 8109
	ErrAlterTableAddIndexSyntax       = 8135
	ErrDupTargetInAlter               = 8168
	ErrDupRowguidcol                  = 8196
	ErrTriggerTargetInvalid           = 8197
	ErrFilteredIndexOnView            = 10610
	ErrNoResumableIndexOp             = 10638
	ErrAlterTableIndexDiskTable       = 10785
	ErrHashIndexDiskTable             = 10791
	ErrCheckConstraintWrongKind       = 11415
	ErrSequenceDataType               = 11702
	ErrSequenceMinGreaterThanMax      = 11703
	ErrSequenceStartOutOfRange        = 11704
	ErrSequenceInvalidBounds          = 11706
	ErrSequenceZeroIncrement          = 11717
	ErrSpatialIndexNonSpatialCol      = 12002
	ErrSystemTimeInvalidCols          = 13501
	ErrSystemVersioningNoPeriod       = 13510
	ErrPeriodAlreadyDefined           = 13597
	ErrTruncateSystemVersionedTable   = 13545
	ErrDropSystemVersionedTable       = 13552
	ErrDropPKSystemVersioned          = 13553
	ErrDropPeriodSystemVersioned      = 13554
	ErrDropPeriodColumn               = 13561
	ErrSystemVersioningNotEnabled     = 13591
	ErrDropPeriodNotDefined           = 13593
	ErrAlterColHiddenNotPeriod        = 13735
	ErrEdgeConstraintNonEdge          = 13930
	ErrSecurableNotFound              = 15151
	ErrAliasTypeFromXML               = 15226
	ErrTransferSchemaBound            = 15348
	ErrInvalidMaskingFunction         = 16006
	ErrFileTableDirectoryNonFT        = 33411
	ErrClusteredCSOnView              = 35305
	ErrClusteredCSExists              = 35372
	ErrLedgerNoVersioning             = 37349
	ErrLedgerAppendOnlyVersioned      = 37350
	ErrLedgerViewOnePart              = 37402
)

func mssqlErr(code int, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}
