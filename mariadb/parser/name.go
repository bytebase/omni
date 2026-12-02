package parser

import (
	nodes "github.com/bytebase/omni/mariadb/ast"
	"unicode/utf8"
)

// keywordCategory classifies MySQL 8.0 keywords into 6 categories matching
// the sql_yacc.yy grammar's identifier context rules.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/keywords.html
// Ref: mysql-server sql/sql_yacc.yy (ident, label_ident, role_ident, lvalue_ident rules)
type keywordCategory int

const (
	kwCatReserved    keywordCategory = iota // Cannot be used as identifiers without quoting
	kwCatUnambiguous                        // ident_keywords_unambiguous — allowed in all identifier contexts
	kwCatAmbiguous1                         // ident_keywords_ambiguous_1_roles_and_labels — NOT allowed as label or role
	kwCatAmbiguous2                         // ident_keywords_ambiguous_2_labels — NOT allowed as label
	kwCatAmbiguous3                         // ident_keywords_ambiguous_3_roles — NOT allowed as role
	kwCatAmbiguous4                         // ident_keywords_ambiguous_4_system_variables — NOT allowed as lvalue
)

// keywordCategories maps keyword token types to their category. Keywords not
// present in this map are not registered keywords (they lex as tokIDENT).
//
// All 65 original reserved keywords are migrated here with kwCatReserved.
// All other registered keywords default to kwCatUnambiguous and will be
// refined to their correct ambiguous category in later sections.
var keywordCategories = map[int]keywordCategory{
	kwBACKUP:             kwCatAmbiguous2,
	kwCLOSE:              kwCatAmbiguous2,
	kwCOMPRESSED:         kwCatAmbiguous2,
	kwEXCLUDE:            kwCatAmbiguous2,
	kwFOLLOWING:          kwCatAmbiguous2,
	kwHOST:               kwCatAmbiguous2,
	kwOPEN:               kwCatAmbiguous2,
	kwOPTIONS:            kwCatAmbiguous2,
	kwOTHERS:             kwCatAmbiguous2,
	kwOWNER:              kwCatAmbiguous2,
	kwPORT:               kwCatAmbiguous2,
	kwPRECEDING:          kwCatAmbiguous2,
	kwREMOVE:             kwCatAmbiguous2,
	kwREPLICA:            kwCatAmbiguous2,
	kwRESTORE:            kwCatAmbiguous2,
	kwSECURITY:           kwCatAmbiguous2,
	kwSERVER:             kwCatAmbiguous2,
	kwSOCKET:             kwCatAmbiguous2,
	kwSONAME:             kwCatAmbiguous2,
	kwTIES:               kwCatAmbiguous2,
	kwUNBOUNDED:          kwCatAmbiguous2,
	kwWRAPPER:            kwCatAmbiguous2,
	kwSELECT:             kwCatReserved,
	kwVECTOR:             kwCatReserved, // MariaDB 11.8.8 answers 1064 for `CREATE TABLE vector (vector INT)`
	kwINSERT:             kwCatReserved,
	kwUPDATE:             kwCatReserved,
	kwDELETE:             kwCatReserved,
	kwFROM:               kwCatReserved,
	kwWHERE:              kwCatReserved,
	kwCREATE:             kwCatReserved,
	kwDROP:               kwCatReserved,
	kwALTER:              kwCatReserved,
	kwTABLE:              kwCatReserved,
	kwINTO:               kwCatReserved,
	kwVALUES:             kwCatReserved,
	kwSET:                kwCatReserved,
	kwJOIN:               kwCatReserved,
	kwLEFT:               kwCatReserved,
	kwRIGHT:              kwCatReserved,
	kwINNER:              kwCatReserved,
	kwOUTER:              kwCatReserved,
	kwON:                 kwCatReserved,
	kwAND:                kwCatReserved,
	kwOR:                 kwCatReserved,
	kwNOT:                kwCatReserved,
	kwNULL:               kwCatReserved,
	kwTRUE:               kwCatReserved,
	kwFALSE:              kwCatReserved,
	kwIN:                 kwCatReserved,
	kwBETWEEN:            kwCatReserved,
	kwLIKE:               kwCatReserved,
	kwORDER:              kwCatReserved,
	kwGROUP:              kwCatReserved,
	kwBY:                 kwCatReserved,
	kwHAVING:             kwCatReserved,
	kwLIMIT:              kwCatReserved,
	kwAS:                 kwCatReserved,
	kwIS:                 kwCatReserved,
	kwEXISTS_KW:          kwCatReserved,
	kwCASE:               kwCatReserved,
	kwWHEN:               kwCatReserved,
	kwTHEN:               kwCatReserved,
	kwELSE:               kwCatReserved,
	kwEND:                kwCatAmbiguous2, // demoted from reserved — MySQL 8.0 ambiguous_2 (not label)
	kwIF:                 kwCatReserved,
	kwFOR:                kwCatReserved,
	kwWHILE:              kwCatReserved,
	kwINDEX:              kwCatReserved,
	kwKEY:                kwCatReserved,
	kwPRIMARY:            kwCatReserved,
	kwFOREIGN:            kwCatReserved,
	kwREFERENCES:         kwCatReserved,
	kwCONSTRAINT:         kwCatReserved,
	kwUNIQUE:             kwCatReserved,
	kwCHECK:              kwCatReserved,
	kwDEFAULT:            kwCatReserved,
	kwCOLUMN:             kwCatReserved,
	kwADD:                kwCatReserved,
	kwCHANGE:             kwCatReserved,
	kwRENAME:             kwCatReserved,
	kwGRANT:              kwCatReserved,
	kwREVOKE:             kwCatReserved,
	kwALL:                kwCatReserved,
	kwDISTINCT:           kwCatReserved,
	kwUNION:              kwCatReserved,
	kwINTERSECT:          kwCatReserved,
	kwEXCEPT:             kwCatReserved,
	kwACCESSIBLE:         kwCatReserved,
	kwASENSITIVE:         kwCatReserved,
	kwCUBE:               kwCatUnambiguous,
	kwCUME_DIST:          kwCatUnambiguous,
	kwDENSE_RANK:         kwCatUnambiguous,
	kwDUAL:               kwCatReserved,
	kwFIRST_VALUE:        kwCatUnambiguous,
	kwGROUPING:           kwCatUnambiguous,
	kwINSENSITIVE:        kwCatReserved,
	kwLAG:                kwCatUnambiguous,
	kwLAST_VALUE:         kwCatUnambiguous,
	kwLEAD:               kwCatUnambiguous,
	kwNTH_VALUE:          kwCatUnambiguous,
	kwNTILE:              kwCatUnambiguous,
	kwOF:                 kwCatUnambiguous,
	kwOPTIMIZER_COSTS:    kwCatUnambiguous,
	kwPERCENT_RANK:       kwCatUnambiguous,
	kwRANK:               kwCatUnambiguous,
	kwROW_NUMBER:         kwCatReserved,
	kwSENSITIVE:          kwCatReserved,
	kwSPECIFIC:           kwCatReserved,
	kwUSAGE:              kwCatReserved,
	kwVARYING:            kwCatReserved,
	kwDAY_HOUR:           kwCatReserved,
	kwDAY_MICROSECOND:    kwCatReserved,
	kwDAY_MINUTE:         kwCatReserved,
	kwDAY_SECOND:         kwCatReserved,
	kwHOUR_MICROSECOND:   kwCatReserved,
	kwHOUR_MINUTE:        kwCatReserved,
	kwHOUR_SECOND:        kwCatReserved,
	kwMINUTE_MICROSECOND: kwCatReserved,
	kwMINUTE_SECOND:      kwCatReserved,
	kwSECOND_MICROSECOND: kwCatReserved,
	kwYEAR_MONTH:         kwCatReserved,
	kwUTC_DATE:           kwCatReserved,
	kwUTC_TIME:           kwCatReserved,
	kwUTC_TIMESTAMP:      kwCatReserved,
	kwMAXVALUE:           kwCatReserved,
	kwNO_WRITE_TO_BINLOG: kwCatReserved,
	kwIO_AFTER_GTIDS:     kwCatUnambiguous,
	kwIO_BEFORE_GTIDS:    kwCatUnambiguous,
	kwSQLEXCEPTION:       kwCatReserved,
	kwSQLSTATE:           kwCatReserved,
	kwSQLWARNING:         kwCatReserved,
	kwCROSS:              kwCatReserved,
	kwNATURAL:            kwCatReserved,
	kwUSING:              kwCatReserved,
	kwASC:                kwCatReserved,
	kwDESC:               kwCatReserved,
	kwTO:                 kwCatReserved,
	kwDIV:                kwCatReserved,
	kwMOD:                kwCatReserved,
	kwXOR:                kwCatReserved,
	kwREGEXP:             kwCatReserved,
	kwBINARY:             kwCatReserved,
	kwINTERVAL:           kwCatReserved,
	kwMATCH:              kwCatReserved,
	kwCURRENT_DATE:       kwCatReserved,
	kwCURRENT_TIME:       kwCatReserved,
	kwCURRENT_TIMESTAMP:  kwCatReserved,
	kwCURRENT_USER:       kwCatReserved,
	kwDATABASE:           kwCatUnambiguous,
	kwFUNCTION:           kwCatUnambiguous,
	kwPROCEDURE:          kwCatReserved,
	kwTRIGGER:            kwCatReserved,
	kwPARTITION:          kwCatReserved,
	kwRANGE:              kwCatReserved,
	kwROW:                kwCatUnambiguous,
	kwROWS:               kwCatReserved,
	kwOVER:               kwCatReserved,
	kwWINDOW:             kwCatAmbiguous2,
	kwFORCE:              kwCatReserved,
	kwCONVERT:            kwCatReserved,
	kwCAST:               kwCatUnambiguous,
	kwWITH:               kwCatReserved,
	kwREPLACE:            kwCatReserved,
	kwIGNORE:             kwCatReserved,
	kwLOAD:               kwCatReserved,
	kwUSE:                kwCatReserved,
	kwKILL:               kwCatReserved,
	kwEXPLAIN:            kwCatReserved,
	kwSPATIAL:            kwCatReserved,
	kwFULLTEXT:           kwCatReserved,
	kwOUTFILE:            kwCatReserved,
	kwGEOMETRY:           kwCatUnambiguous,
	kwPOINT:              kwCatUnambiguous,
	kwLINESTRING:         kwCatUnambiguous,
	kwPOLYGON:            kwCatUnambiguous,
	kwMULTIPOINT:         kwCatUnambiguous,
	kwMULTILINESTRING:    kwCatUnambiguous,
	kwMULTIPOLYGON:       kwCatUnambiguous,
	kwGEOMETRYCOLLECTION: kwCatUnambiguous,
	kwSERIAL:             kwCatUnambiguous,
	kwNATIONAL:           kwCatUnambiguous,
	kwNCHAR:              kwCatUnambiguous,
	kwNVARCHAR:           kwCatUnambiguous,
	kwSIGNED:             kwCatAmbiguous2,
	kwPRECISION:          kwCatReserved,
	kwBOOL:               kwCatUnambiguous,
	kwBOOLEAN:            kwCatUnambiguous,
	kwSRID:               kwCatUnambiguous,
	kwENFORCED:           kwCatUnambiguous,
	kwLESS:               kwCatUnambiguous,
	kwTHAN:               kwCatUnambiguous,
	kwSUBPARTITIONS:      kwCatUnambiguous,
	kwLEAVES:             kwCatUnambiguous,
	kwPARSER:             kwCatAmbiguous2,
	kwCOMPRESSION:        kwCatUnambiguous,
	kwINSERT_METHOD:      kwCatUnambiguous,
	kwACTION:             kwCatUnambiguous,
	kwPARTIAL:            kwCatUnambiguous,
	kwFORMAT:             kwCatAmbiguous2,
	kwXML:                kwCatUnambiguous,
	kwCONCURRENT:         kwCatUnambiguous,
	kwWORK:               kwCatUnambiguous,
	kwXID:                kwCatUnambiguous,
	kwEXPORT:             kwCatUnambiguous,
	kwUPGRADE:            kwCatAmbiguous2,
	kwFAST:               kwCatUnambiguous,
	kwMEDIUM:             kwCatUnambiguous,
	kwCHANGED:            kwCatUnambiguous,
	kwCODE:               kwCatUnambiguous,
	kwEVENTS:             kwCatUnambiguous,
	kwINDEXES:            kwCatUnambiguous,
	kwGRANTS:             kwCatUnambiguous,
	kwTRIGGERS:           kwCatUnambiguous,
	kwSCHEMAS:            kwCatReserved,
	kwPARTITIONS:         kwCatUnambiguous,
	kwHOSTS:              kwCatUnambiguous,
	kwMUTEX:              kwCatUnambiguous,
	kwPROFILE:            kwCatUnambiguous,
	kwREPLICAS:           kwCatAmbiguous2,
	kwNAMES:              kwCatUnambiguous,
	kwACCOUNT:            kwCatUnambiguous,
	kwOPTION:             kwCatAmbiguous2,
	kwPROXY:              kwCatAmbiguous3,
	kwROUTINE:            kwCatUnambiguous,
	kwEXPIRE:             kwCatUnambiguous,
	kwNEVER:              kwCatUnambiguous,
	kwDAY:                kwCatUnambiguous,
	kwHISTORY:            kwCatUnambiguous,
	kwOVERLAPS:           kwCatUnambiguous,
	kwPORTION:            kwCatReserved,
	kwREUSE:              kwCatUnambiguous,
	kwOPTIONAL:           kwCatUnambiguous,
	kwX509:               kwCatUnambiguous,
	kwISSUER:             kwCatUnambiguous,
	kwSUBJECT:            kwCatUnambiguous,
	kwCIPHER:             kwCatUnambiguous,
	kwSCHEDULE:           kwCatUnambiguous,
	kwCOMPLETION:         kwCatUnambiguous,
	kwPRESERVE:           kwCatUnambiguous,
	kwEVERY:              kwCatUnambiguous,
	kwSTARTS:             kwCatUnambiguous,
	kwENDS:               kwCatUnambiguous,
	kwVALUE:              kwCatUnambiguous,
	kwSTACKED:            kwCatUnambiguous,
	kwUNKNOWN:            kwCatUnambiguous,
	kwWAIT:               kwCatUnambiguous,
	kwACTIVE:             kwCatUnambiguous,
	kwINACTIVE:           kwCatUnambiguous,
	kwATTRIBUTE:          kwCatUnambiguous,
	kwADMIN:              kwCatUnambiguous,
	kwDESCRIPTION:        kwCatUnambiguous,
	kwORGANIZATION:       kwCatUnambiguous,
	kwREFERENCE:          kwCatUnambiguous,
	kwDEFINITION:         kwCatUnambiguous,
	kwNAME:               kwCatUnambiguous,
	kwSYSTEM:             kwCatUnambiguous,
	kwROTATE:             kwCatUnambiguous,
	kwKEYRING:            kwCatUnambiguous,
	kwTLS:                kwCatUnambiguous,
	kwSTREAM:             kwCatUnambiguous,
	kwGENERATE:           kwCatUnambiguous,
	// Section 1.5: Ambiguous category classifications
	// Ambiguous 1 (not label, not role)
	kwEXECUTE: kwCatAmbiguous1,
	// Ambiguous 2 (not label)
	kwBEGIN:     kwCatAmbiguous2,
	kwCOMMIT:    kwCatAmbiguous2,
	kwCONTAINS:  kwCatAmbiguous2,
	kwDO:        kwCatAmbiguous2,
	kwFLUSH:     kwCatAmbiguous2,
	kwFOLLOWS:   kwCatAmbiguous2,
	kwPRECEDES:  kwCatAmbiguous2,
	kwPREPARE:   kwCatAmbiguous2,
	kwREPAIR:    kwCatAmbiguous2,
	kwRESET:     kwCatAmbiguous2,
	kwROLLBACK:  kwCatAmbiguous2,
	kwSAVEPOINT: kwCatAmbiguous2,
	kwSLAVE:     kwCatAmbiguous2,
	kwSTART:     kwCatAmbiguous2,
	kwSTOP:      kwCatAmbiguous2,
	kwTRUNCATE:  kwCatAmbiguous2,
	kwXA:        kwCatAmbiguous2,
	// Ambiguous 3 (not role)
	kwEVENT:       kwCatAmbiguous3,
	kwPROCESS:     kwCatAmbiguous3,
	kwRELOAD:      kwCatAmbiguous3,
	kwREPLICATION: kwCatAmbiguous3,
	// Ambiguous 4 (not lvalue)
	kwGLOBAL:  kwCatAmbiguous4,
	kwSESSION: kwCatAmbiguous4,
	kwLOCAL:   kwCatAmbiguous4,
	// --- 253 missing keyword categories (non-unambiguous only) ---
	kwASCII:               kwCatAmbiguous2,
	kwBIT_AND:             kwCatUnambiguous,
	kwBIT_OR:              kwCatUnambiguous,
	kwBIT_XOR:             kwCatUnambiguous,
	kwBYTE:                kwCatAmbiguous2,
	kwCURDATE:             kwCatUnambiguous,
	kwCURTIME:             kwCatUnambiguous,
	kwDATE_ADD:            kwCatUnambiguous,
	kwDATE_SUB:            kwCatUnambiguous,
	kwEXTERNAL:            kwCatUnambiguous,
	kwFILE:                kwCatAmbiguous3,
	kwFLOAT4:              kwCatReserved,
	kwFLOAT8:              kwCatReserved,
	kwINT1:                kwCatReserved,
	kwINT2:                kwCatReserved,
	kwINT3:                kwCatReserved,
	kwINT4:                kwCatReserved,
	kwINT8:                kwCatReserved,
	kwJSON_ARRAYAGG:       kwCatUnambiguous,
	kwJSON_DUALITY_OBJECT: kwCatUnambiguous,
	kwJSON_OBJECTAGG:      kwCatUnambiguous,
	kwLIBRARY:             kwCatUnambiguous,
	kwLONG:                kwCatReserved,
	kwMANUAL:              kwCatUnambiguous,
	kwMID:                 kwCatUnambiguous,
	kwMIDDLEINT:           kwCatReserved,
	kwNOW:                 kwCatUnambiguous,
	kwPARALLEL:            kwCatUnambiguous,
	kwPERSIST_ONLY:        kwCatAmbiguous4,
	kwQUALIFY:             kwCatUnambiguous,
	kwREAD_WRITE:          kwCatReserved,
	kwSETS:                kwCatUnambiguous,
	kwSTD:                 kwCatUnambiguous,
	kwSTDDEV:              kwCatUnambiguous,
	kwSTDDEV_POP:          kwCatUnambiguous,
	kwSTDDEV_SAMP:         kwCatUnambiguous,
	kwSUBSTR:              kwCatUnambiguous,
	kwSUPER:               kwCatAmbiguous3,
	kwSYSDATE:             kwCatUnambiguous,
	kwTABLESAMPLE:         kwCatUnambiguous,
	kwUNICODE:             kwCatAmbiguous2,
	kwVAR_POP:             kwCatUnambiguous,
	kwVAR_SAMP:            kwCatUnambiguous,
	kwVARCHARACTER:        kwCatReserved,
	kwVARIANCE:            kwCatUnambiguous,
	// --- Section 3.1: Missing reserved classifications ---
	kwANALYZE:             kwCatReserved,
	kwBEFORE:              kwCatReserved,
	kwBIGINT:              kwCatReserved,
	kwBLOB:                kwCatReserved,
	kwBOTH:                kwCatReserved,
	kwCALL:                kwCatReserved,
	kwCASCADE:             kwCatReserved,
	kwCHAR:                kwCatReserved,
	kwCHARACTER:           kwCatReserved,
	kwCOLLATE:             kwCatReserved,
	kwCONDITION:           kwCatReserved,
	kwCONTINUE:            kwCatReserved,
	kwCOUNT:               kwCatUnambiguous,
	kwCURSOR:              kwCatReserved,
	kwDATABASES:           kwCatReserved,
	kwDEC:                 kwCatReserved,
	kwDECIMAL:             kwCatReserved,
	kwDECLARE:             kwCatReserved,
	kwDELAYED:             kwCatReserved,
	kwDESCRIBE:            kwCatReserved,
	kwDETERMINISTIC:       kwCatReserved,
	kwDISTINCTROW:         kwCatReserved,
	kwDOUBLE:              kwCatReserved,
	kwEACH:                kwCatReserved,
	kwELSEIF:              kwCatReserved,
	kwEMPTY:               kwCatUnambiguous,
	kwENCLOSED:            kwCatReserved,
	kwESCAPED:             kwCatReserved,
	kwEXIT:                kwCatReserved,
	kwEXTRACT:             kwCatUnambiguous,
	kwFETCH:               kwCatReserved,
	kwFLOAT:               kwCatReserved,
	kwGENERATED:           kwCatUnambiguous,
	kwGET:                 kwCatAmbiguous2,
	kwGROUP_CONCAT:        kwCatUnambiguous,
	kwGROUPS:              kwCatUnambiguous,
	kwHIGH_PRIORITY:       kwCatReserved,
	kwINFILE:              kwCatReserved,
	kwINOUT:               kwCatReserved,
	kwINT:                 kwCatReserved,
	kwINTEGER:             kwCatReserved,
	kwITERATE:             kwCatReserved,
	kwJSON_TABLE:          kwCatUnambiguous,
	kwKEYS:                kwCatReserved,
	kwLEADING:             kwCatReserved,
	kwLEAVE:               kwCatReserved,
	kwLINEAR:              kwCatReserved,
	kwLINES:               kwCatReserved,
	kwLOCALTIME:           kwCatReserved,
	kwLOCALTIMESTAMP:      kwCatReserved,
	kwLOCK:                kwCatReserved,
	kwLONGBLOB:            kwCatReserved,
	kwLONGTEXT:            kwCatReserved,
	kwLOOP:                kwCatReserved,
	kwLOW_PRIORITY:        kwCatReserved,
	kwMAX:                 kwCatUnambiguous,
	kwMEDIUMBLOB:          kwCatReserved,
	kwMEDIUMINT:           kwCatReserved,
	kwMEDIUMTEXT:          kwCatReserved,
	kwMIN:                 kwCatUnambiguous,
	kwMODIFIES:            kwCatReserved,
	kwNUMERIC:             kwCatReserved,
	kwOPTIMIZE:            kwCatReserved,
	kwOPTIONALLY:          kwCatReserved,
	kwOUT:                 kwCatReserved,
	kwPOSITION:            kwCatUnambiguous,
	kwPURGE:               kwCatReserved,
	kwREAD:                kwCatReserved,
	kwREADS:               kwCatReserved,
	kwREAL:                kwCatReserved,
	kwRECURSIVE:           kwCatReserved,
	kwRELEASE:             kwCatReserved,
	kwREPEAT:              kwCatReserved,
	kwREQUIRE:             kwCatReserved,
	kwRESIGNAL:            kwCatReserved,
	kwRESTRICT:            kwCatReserved,
	kwRETURN:              kwCatReserved,
	kwRLIKE:               kwCatReserved,
	kwSCHEMA:              kwCatUnambiguous,
	kwSEPARATOR:           kwCatReserved,
	kwSHOW:                kwCatReserved,
	kwSIGNAL:              kwCatReserved,
	kwSMALLINT:            kwCatReserved,
	kwSQL:                 kwCatReserved,
	kwSQL_BIG_RESULT:      kwCatReserved,
	kwSQL_CALC_FOUND_ROWS: kwCatReserved,
	kwSQL_SMALL_RESULT:    kwCatReserved,
	kwSSL:                 kwCatReserved,
	kwSTARTING:            kwCatReserved,
	kwSTORED:              kwCatAmbiguous2,
	kwSTRAIGHT_JOIN:       kwCatReserved,
	kwSUBSTRING:           kwCatUnambiguous,
	kwSUM:                 kwCatUnambiguous,
	kwTERMINATED:          kwCatReserved,
	kwTINYBLOB:            kwCatReserved,
	kwTINYINT:             kwCatReserved,
	kwTINYTEXT:            kwCatReserved,
	kwTRAILING:            kwCatReserved,
	kwTRIM:                kwCatUnambiguous,
	kwUNDO:                kwCatReserved,
	kwUNLOCK:              kwCatReserved,
	kwUNSIGNED:            kwCatReserved,
	kwVARBINARY:           kwCatReserved,
	kwVARCHAR:             kwCatReserved,
	kwVIRTUAL:             kwCatUnambiguous,
	kwWRITE:               kwCatReserved,
	kwZEROFILL:            kwCatReserved,
	// --- Section 3.2: Missing ambiguous classifications ---
	// Ambiguous 2 (not label)
	kwBINLOG:     kwCatAmbiguous2,
	kwCACHE:      kwCatAmbiguous2,
	kwCHARSET:    kwCatAmbiguous2,
	kwCHECKSUM:   kwCatAmbiguous2,
	kwCLONE:      kwCatUnambiguous,
	kwCOMMENT:    kwCatAmbiguous2,
	kwDEALLOCATE: kwCatAmbiguous2,
	kwHANDLER:    kwCatAmbiguous2,
	kwHELP:       kwCatAmbiguous2,
	kwIMPORT:     kwCatUnambiguous,
	kwINSTALL:    kwCatAmbiguous2,
	kwLANGUAGE:   kwCatAmbiguous2,
	kwNO:         kwCatAmbiguous2,
	kwUNINSTALL:  kwCatAmbiguous2,
	// Ambiguous 1 (not label, not role)
	kwRESTART:  kwCatUnambiguous,
	kwSHUTDOWN: kwCatAmbiguous1,
	// Ambiguous 3 (not role)
	kwNONE:     kwCatAmbiguous3,
	kwRESOURCE: kwCatAmbiguous3,
	// Ambiguous 4 (not lvalue)
	kwPERSIST: kwCatAmbiguous4,

	// MariaDB sequence keywords (BYT-9135) — all non-reserved in MariaDB, so
	// usable as label/role/lvalue identifiers (the contexts that route through
	// isLabelKeyword/isRoleKeyword/isLvalueKeyword, which fail closed for tokens
	// absent here). The column-name path (parseIdent) accepts them regardless,
	// since it gates on ">= 700 && !isReserved" rather than this map.
	kwSEQUENCE:   kwCatUnambiguous,
	kwPREVIOUS:   kwCatUnambiguous,
	kwMINVALUE:   kwCatUnambiguous,
	kwCYCLE:      kwCatUnambiguous,
	kwINCREMENT:  kwCatUnambiguous,
	kwNOCACHE:    kwCatUnambiguous,
	kwNOCYCLE:    kwCatUnambiguous,
	kwNOMINVALUE: kwCatUnambiguous,
	kwNOMAXVALUE: kwCatUnambiguous,

	// MariaDB reserves RETURNING (MySQL 8.0 does not): it cannot be a column
	// name or alias. This makes the SELECT alias parser stop at RETURNING, so the
	// RETURNING clause binds to INSERT/REPLACE/single-table DELETE (BYT-9135 P2).
	kwRETURNING: kwCatReserved,

	// Unreserved on MySQL and reserved on MariaDB 11.8, measured: each is a 1064 as a bare
	// name, but for the bare assignment of offset, which parseSetVariableAssignment holds.
	kwOFFSET:             kwCatReserved,
	kwSQL_AFTER_GTIDS:    kwCatReserved,
	kwSQL_BEFORE_GTIDS:   kwCatReserved,
	kwSTATS_AUTO_RECALC:  kwCatReserved,
	kwSTATS_PERSISTENT:   kwCatReserved,
	kwSTATS_SAMPLE_PAGES: kwCatReserved,

	// Reserved on MariaDB 11.8 alone, measured: each is a 1064 as a column name,
	// an alias, a routine name and a system variable.
	kwCURRENT_ROLE:           kwCatReserved,
	kwIGNORE_DOMAIN_IDS:      kwCatReserved,
	kwMASTER_DEMOTE_TO_SLAVE: kwCatReserved,
	kwPAGE_CHECKSUM:          kwCatReserved,
	kwPARSE_VCOL_EXPR:        kwCatReserved,
}

// isReserved returns true if the token type is a reserved keyword that cannot
// be used as an unquoted identifier.
func isReserved(t int) bool {
	cat, ok := keywordCategories[t]
	return ok && cat == kwCatReserved
}

// isIdentKeyword returns true if the token type is a non-reserved keyword that
// can be used as an identifier. This covers all 5 non-reserved categories:
// unambiguous, ambiguous_1, ambiguous_2, ambiguous_3, and ambiguous_4.
func isIdentKeyword(t int) bool {
	cat, ok := keywordCategories[t]
	return ok && cat != kwCatReserved
}

// isLabelKeyword returns true if the token type is a non-reserved keyword that
// can be used as a statement label. Includes: unambiguous, ambiguous_3, ambiguous_4.
// Excludes: ambiguous_1 (not label, not role), ambiguous_2 (not label).
func isLabelKeyword(t int) bool {
	if t < 700 {
		return false
	}
	// A registered keyword with no entry is unambiguous.
	cat, ok := keywordCategories[t]
	if !ok {
		return true
	}
	return cat == kwCatUnambiguous || cat == kwCatAmbiguous3 || cat == kwCatAmbiguous4
}

// isRoleKeyword returns true if the token type is a non-reserved keyword that
// can be used as a role name. Includes: unambiguous, ambiguous_2, ambiguous_4.
// Excludes: ambiguous_1 (not label, not role), ambiguous_3 (not role).
func isRoleKeyword(t int) bool {
	cat, ok := keywordCategories[t]
	if !ok {
		return false
	}
	return cat == kwCatUnambiguous || cat == kwCatAmbiguous2 || cat == kwCatAmbiguous4
}

// isLvalueKeyword returns true if the token type is a non-reserved keyword that
// can be used as an lvalue (SET target). Includes: unambiguous, ambiguous_1, ambiguous_2, ambiguous_3.
// Excludes: ambiguous_4 (system variables like GLOBAL, SESSION, LOCAL).
func isLvalueKeyword(t int) bool {
	cat, ok := keywordCategories[t]
	if !ok {
		return false
	}
	return cat == kwCatUnambiguous || cat == kwCatAmbiguous1 || cat == kwCatAmbiguous2 || cat == kwCatAmbiguous3
}

// parseIdent parses an identifier matching MySQL's `ident` grammar rule.
// Accepts tokIDENT plus all 5 non-reserved keyword categories (unambiguous,
// ambiguous_1, ambiguous_2, ambiguous_3, ambiguous_4).
//
// Ref: mysql-server sql/sql_yacc.yy — ident rule
// Ref: https://dev.mysql.com/doc/refman/8.0/en/identifiers.html
func (p *Parser) parseIdent() (string, int, error) {
	// A name that is no valid text in the connection's character set is 1300,
	// ER_INVALID_CHARACTER_STRING, from the action that reads it.
	if !utf8.ValidString(p.cur.Str) {
		return "", 0, &ParseError{Message: "Invalid utf8mb4 character string", Position: p.cur.Loc}
	}
	if p.cur.Type == tokIDENT {
		if p.curIsVariableOrIntroducer() {
			return "", 0, p.syntaxErrorAtCur()
		}
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	// Accept non-reserved keyword tokens as identifiers.
	if p.cur.Type >= 700 && !isReserved(p.cur.Type) {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type == tokEOF {
		return "", 0, p.syntaxErrorAtCur()
	}
	return "", 0, &ParseError{
		Message:  "expected identifier",
		Position: p.cur.Loc,
	}
}

// curIsVariableOrIntroducer reports whether the identifier token at p.cur is a user
// variable or a character set introducer, neither of which is a name. The lexer scans @a
// whole as an identifier for the expression reader, and _utf8 is one word to it, but the
// server's lexer gives neither to its ident rule, so `CREATE TABLE @a (b int)`, `SELECT *
// FROM @a` and `CREATE TABLE _utf8 (b int)` are 1064s. Backquoted, `@a` and `_utf8` are
// ordinary names. A word right after a separating dot is read as a name with no charset
// lookup, so `SELECT * FROM d._utf8` names a table.
//
// Ref: MY_LEX_IDENT (get_charset_by_csname) and MY_LEX_IDENT_START in sql_lex.cc
// (mariadb-11.8.8).
func (p *Parser) curIsVariableOrIntroducer() bool {
	// The raw byte, as backtickQuotedAt reads it: inputText expands the executable comments
	// before the token, which every name would pay for.
	switch i := p.cur.Loc - p.lexer.baseOffset; {
	case i < 0 || i >= len(p.lexer.input):
		return false
	case p.lexer.input[i] == '@':
		return true
	case p.lexer.input[i] == '_':
		afterDot := p.prev.Type == '.' && p.prev.End == p.cur.Loc
		return !afterDot && isCharsetIntroducer(p.cur.Str)
	}
	return false
}

// parseIdentOrText parses MySQL's `ident_or_text` grammar rule: either an
// identifier (including non-reserved keywords) or a string literal. Used for
// aliases and other positions where MySQL accepts TEXT_STRING_sys equivalently.
//
// Ref: mysql-server sql/sql_yacc.yy — ident_or_text rule
//
//	ident_or_text:
//	    ident
//	  | TEXT_STRING_sys
func (p *Parser) parseIdentOrText() (string, int, error) {
	if p.cur.Type == tokSCONST {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	return p.parseIdent()
}

// parseIdentifier is a thin alias for parseIdent, preserved for gradual migration
// of existing call sites. New code should use parseIdent directly.
func (p *Parser) parseIdentifier() (string, int, error) {
	return p.parseIdent()
}

// parseLabelIdent parses an identifier matching MySQL's `label_ident` grammar rule.
// Accepts tokIDENT plus unambiguous, ambiguous_3, and ambiguous_4 keywords.
// Excludes ambiguous_1 (not label, not role) and ambiguous_2 (not label).
//
// Ref: mysql-server sql/sql_yacc.yy — label_ident rule
func (p *Parser) parseLabelIdent() (string, int, error) {
	if p.cur.Type == tokIDENT {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type >= 700 && isLabelKeyword(p.cur.Type) {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type == tokEOF {
		return "", 0, p.syntaxErrorAtCur()
	}
	return "", 0, &ParseError{
		Message:  "expected identifier",
		Position: p.cur.Loc,
	}
}

// parseRoleIdent parses an identifier matching MySQL's `role_ident` grammar rule.
// Accepts tokIDENT plus unambiguous, ambiguous_2, and ambiguous_4 keywords.
// Excludes ambiguous_1 (not label, not role) and ambiguous_3 (not role).
//
// Ref: mysql-server sql/sql_yacc.yy — role_ident rule
func (p *Parser) parseRoleIdent() (string, int, error) {
	if p.cur.Type == tokIDENT {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type >= 700 && isRoleKeyword(p.cur.Type) {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type == tokEOF {
		return "", 0, p.syntaxErrorAtCur()
	}
	return "", 0, &ParseError{
		Message:  "expected identifier",
		Position: p.cur.Loc,
	}
}

// parseLvalueIdent parses an identifier matching MySQL's `lvalue_ident` grammar rule.
// Accepts tokIDENT plus unambiguous, ambiguous_1, ambiguous_2, and ambiguous_3 keywords.
// Excludes ambiguous_4 (system variables like GLOBAL, SESSION, LOCAL).
//
// Ref: mysql-server sql/sql_yacc.yy — lvalue_ident rule
func (p *Parser) parseLvalueIdent() (string, int, error) {
	if p.cur.Type == tokIDENT {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type >= 700 && isLvalueKeyword(p.cur.Type) {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type == tokEOF {
		return "", 0, p.syntaxErrorAtCur()
	}
	return "", 0, &ParseError{
		Message:  "expected identifier",
		Position: p.cur.Loc,
	}
}

// parseKeywordOrIdent parses an identifier or ANY keyword token (including reserved words).
// Use this in contexts where the grammar expects a fixed enum value, action word, or
// option name that may collide with reserved keywords. Examples:
//   - ALGORITHM = DEFAULT/INSTANT/INPLACE/COPY
//   - LOCK = NONE/SHARED/EXCLUSIVE
//   - REQUIRE_TABLE_PRIMARY_KEY_CHECK = ON/OFF/STREAM/GENERATE
//   - ALTER INSTANCE action words: ROTATE/RELOAD/ENABLE/DISABLE
//   - INTERVAL units: DAY/HOUR/MINUTE/SECOND (and compound forms)
//   - EXTRACT units, EXPLAIN FORMAT values, etc.
//
// This matches MySQL's grammar behavior where specific productions explicitly
// list keyword tokens as valid alternatives (e.g., ON_SYM in option values).
func (p *Parser) parseKeywordOrIdent() (string, int, error) {
	if p.cur.Type == tokIDENT {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	// Accept ANY keyword token, including reserved words.
	if p.cur.Type >= 700 {
		tok := p.advance()
		return tok.Str, tok.Loc, nil
	}
	if p.cur.Type == tokEOF {
		return "", 0, p.syntaxErrorAtCur()
	}
	return "", 0, &ParseError{
		Message:  "expected identifier or keyword",
		Position: p.cur.Loc,
	}
}

// parseColumnRef parses a column reference, which may be qualified:
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/identifier-qualifiers.html
//
//	column_ref:
//	    identifier
//	    | identifier '.' identifier
//	    | identifier '.' identifier '.' identifier
//	    | identifier '.' '*'
//	    | identifier '.' identifier '.' '*'
func (p *Parser) parseColumnRef() (*nodes.ColumnRef, error) {
	start := p.pos()
	name, _, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	ref := &nodes.ColumnRef{
		Loc:    nodes.Loc{Start: start},
		Column: name,
	}

	// Check for dot-qualification
	if p.cur.Type == '.' {
		p.advance() // consume '.'

		// Check for table.* or schema.table.*
		if p.cur.Type == '*' {
			if err := p.refuseTriggerRowRead(name, start); err != nil {
				return nil, err
			}
			p.advance()
			ref.Table = name
			ref.Column = ""
			ref.Star = true
			ref.Loc.End = p.prev.End
			return ref, nil
		}

		name2, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		// Check for second dot: schema.table.col or schema.table.*
		if p.cur.Type == '.' {
			p.advance() // consume second '.'

			if p.cur.Type == '*' {
				p.advance()
				ref.Schema = name
				ref.Table = name2
				ref.Column = ""
				ref.Star = true
				ref.Loc.End = p.prev.End
				return ref, nil
			}

			name3, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			ref.Schema = name
			ref.Table = name2
			ref.Column = name3
			ref.Loc.End = p.prev.End
			return ref, nil
		}
		// Only a name of two parts can be NEW or OLD: in old.t.id, old is a database (mysql:8.0.46
		// and mariadb:11.8.8 take UPDATE old.t SET old.t.id = 1 in an INSERT trigger).
		if err := p.refuseTriggerRowRead(name, start); err != nil {
			return nil, err
		}

		// table.col
		ref.Table = name
		ref.Column = name2
	}

	ref.Loc.End = p.prev.End
	return ref, nil
}

// parseTableRef parses a table reference (possibly qualified with schema).
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/identifier-qualifiers.html
//
//	table_ref:
//	    identifier
//	    | identifier '.' identifier
func (p *Parser) parseTableRef() (*nodes.TableRef, error) {
	start := p.pos()
	qualified := p.peekNext().Type == '.'
	ref, err := p.parseUncheckedTableRef()
	if err != nil {
		return nil, err
	}
	return ref, refuseTableRefName(ref, qualified, start)
}

// parseUncheckedTableRef is parseTableRef for a table_ident the action does not check: a
// foreign key's parent, which the engine reads only when it runs.
func (p *Parser) parseUncheckedTableRef() (*nodes.TableRef, error) {
	start := p.pos()
	name, _, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	ref := &nodes.TableRef{
		Loc:  nodes.Loc{Start: start},
		Name: name,
	}

	// Check for schema.table
	if p.cur.Type == '.' {
		p.advance() // consume '.'

		// Completion: after "db.", offer table_ref qualified with database.
		p.checkCursor()
		if p.collectMode() {
			p.addRuleCandidate("table_ref")
			return nil, &ParseError{Message: "collecting"}
		}

		name2, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		ref.Schema = name
		ref.Name = name2
	}

	ref.Loc.End = p.prev.End
	return ref, nil
}

// parseTableRefWithAlias parses a table reference with an optional alias.
// allowSystemTime enables the FOR SYSTEM_TIME temporal suffix, which MariaDB
// accepts on SELECT/UPDATE table references but rejects in LOCK TABLES.
//
//	table_ref_alias:
//	    table_ref [PARTITION (...)] [FOR SYSTEM_TIME ...] [AS identifier | identifier]
func (p *Parser) parseTableRefWithAlias(allowSystemTime bool) (*nodes.TableRef, error) {
	ref, err := p.parseTableRef()
	if err != nil {
		return nil, err
	}

	// Optional PARTITION (p0, p1, ...)
	if p.cur.Type == kwPARTITION {
		p.advance()
		parts, err := p.parseParenIdentList()
		if err != nil {
			return nil, err
		}
		ref.Partitions = parts
		ref.Loc.End = p.prev.End
	}

	// FOR SYSTEM_TIME temporal suffix (system-versioned time travel). It attaches
	// to a base table factor BEFORE the alias — `t FOR SYSTEM_TIME ... [AS] alias`
	// (MariaDB rejects alias-first). Disambiguated from the SELECT-tail locking
	// clause (FOR UPDATE / FOR SHARE) by a single-token peek for SYSTEM_TIME.
	if allowSystemTime && p.atForSystemTime() {
		st, err := p.parseForSystemTime()
		if err != nil {
			return nil, err
		}
		ref.SystemTime = st
		ref.Loc.End = p.prev.End
	}

	// Optional AS alias
	if _, ok := p.match(kwAS); ok {
		if p.cur.Type == kwWINDOW {
			return nil, p.syntaxErrorAtCur()
		}
		alias, _, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		ref.Alias = alias
		ref.Loc.End = p.prev.End
	} else if p.isIdentToken() && p.cur.Type != kwWINDOW {
		// Alias without AS keyword — accepts non-reserved keywords and string
		// literals, matching MySQL's opt_table_alias: [AS] ident_or_text
		alias, _, _ := p.parseIdent()
		ref.Alias = alias
		ref.Loc.End = p.prev.End
	}

	// Optional index hints: USE/FORCE/IGNORE {INDEX|KEY} ...
	if p.cur.Type == kwUSE || p.cur.Type == kwFORCE || p.cur.Type == kwIGNORE {
		hints, err := p.parseIndexHints()
		if err != nil {
			return nil, err
		}
		ref.IndexHints = hints
		ref.Loc.End = p.prev.End
	}

	return ref, nil
}

// parseVariableRef parses a user variable (@var) or system variable (@@var).
// The lexer emits user variables as tokIDENT with "@" prefix,
// and system variables as tokAt2 followed by identifier/keyword tokens.
//
// Ref: https://dev.mysql.com/doc/refman/8.0/en/user-variables.html
// Ref: https://dev.mysql.com/doc/refman/8.0/en/server-system-variables.html
//
//	variable_ref:
//	    '@' identifier
//	    | '@@' [GLOBAL | SESSION | LOCAL] '.' identifier ['.' identifier ...]
//	    | '@@' identifier ['.' identifier ...]
func (p *Parser) parseVariableRef() (*nodes.VariableRef, error) {
	return p.parseVariableRefOpts(false)
}

func (p *Parser) parseVariableRefOpts(allowDefaultStruct bool) (*nodes.VariableRef, error) {
	if err := p.refusePartitionVariable(p.pos()); err != nil {
		return nil, err
	}
	if err := p.refuseStoredExprVariable(p.pos()); err != nil {
		return nil, err
	}
	// System variable: @@...
	if p.cur.Type == tokAt2 {
		at := p.cur
		start := at.Loc
		p.advance() // consume @@

		// The name touches @@: `SELECT @@ a` is a 1064.
		if p.cur.Loc != p.prev.End {
			return nil, p.syntaxErrorAtCur()
		}

		ref := &nodes.VariableRef{
			Loc:    nodes.Loc{Start: start},
			System: true,
		}

		// Check for scope prefix: @@GLOBAL.var, @@SESSION.var, @@LOCAL.var, @@PERSIST.var
		isScopeKeyword := p.cur.Type == kwGLOBAL || p.cur.Type == kwSESSION ||
			p.cur.Type == kwLOCAL || p.cur.Type == kwPERSIST ||
			p.cur.Type == kwPERSIST_ONLY
		if isScopeKeyword {
			// Look ahead for '.' to distinguish scope from plain variable name
			next := p.peekNext()
			// GLOBAL, SESSION and LOCAL right after @@ are the scope, never the
			// name: opt_var_ident_type's `GLOBAL_SYM '.'` arm takes the word
			// before the parser sees what follows it, so `SELECT @@global` is a
			// 1064.
			//
			// Ref: variable_aux's `'@' opt_var_ident_type ident_sysvar_name` in
			// MariaDB sql/sql_yacc.yy.
			if next.Type != '.' && (p.cur.Type == kwGLOBAL || p.cur.Type == kwSESSION || p.cur.Type == kwLOCAL) {
				return nil, p.syntaxErrorAtTok(at)
			}
			if next.Type == '.' {
				switch {
				case p.cur.Type == kwGLOBAL:
					ref.Scope = "GLOBAL"
				case p.cur.Type == kwSESSION:
					ref.Scope = "SESSION"
				case p.cur.Type == kwLOCAL:
					ref.Scope = "LOCAL"
				case p.cur.Type == kwPERSIST:
					ref.Scope = "PERSIST"
				default:
					ref.Scope = "PERSIST_ONLY"
				}
				p.advance() // consume scope keyword
				p.advance() // consume '.'
				// option_value_no_option_type: '@' '@' opt_var_ident_type DEFAULT '.' ident
				if allowDefaultStruct && (ref.Scope == "GLOBAL" || ref.Scope == "SESSION" || ref.Scope == "LOCAL") &&
					p.cur.Type == kwDEFAULT && p.peekNext().Type == '.' {
					defTok := p.advance() // consume DEFAULT
					p.advance()           // consume '.'
					part, _, err := p.parseIdent()
					if err != nil {
						return nil, err
					}
					ref.Name = defTok.Str + "." + part
					ref.Loc.End = p.prev.End
					return ref, nil
				}
				// Parse the variable name (may be dot-separated: comp.var)
				name, _, err := p.parseSysVarName()
				if err != nil {
					return nil, err
				}
				ref.Name = name
				ref.Loc.End = p.prev.End
				return ref, nil
			}
		}

		// option_value_no_option_type: '@' '@' opt_var_ident_type DEFAULT '.' ident
		if allowDefaultStruct && p.cur.Type == kwDEFAULT && p.peekNext().Type == '.' {
			defTok := p.advance() // consume DEFAULT
			p.advance()           // consume '.'
			part, _, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			ref.Name = defTok.Str + "." + part
			ref.Loc.End = p.prev.End
			return ref, nil
		}

		// No scope — plain @@variable_name (may be dot-separated)
		name, _, err := p.parseSysVarName()
		if err != nil {
			return nil, err
		}
		ref.Name = name
		ref.Loc.End = p.prev.End
		return ref, nil
	}

	// User variable: @name (lexer emits as tokIDENT with "@" prefix)
	if p.atQuotedUserVar() {
		at := p.advance()
		name := p.advance()
		return &nodes.VariableRef{
			Loc:  nodes.Loc{Start: at.Loc, End: name.End},
			Name: name.Str,
		}, nil
	}
	if p.cur.Type == tokIDENT && len(p.cur.Str) > 1 && p.cur.Str[0] == '@' {
		tok := p.cur
		p.advance()
		ref := &nodes.VariableRef{
			Loc:  nodes.Loc{Start: tok.Loc},
			Name: tok.Str[1:],
		}
		ref.Loc.End = p.prev.End
		return ref, nil
	}

	return nil, &ParseError{
		Message:  "expected variable reference",
		Position: p.cur.Loc,
	}
}

// parseSysVarName parses a system variable name, which may contain dots
// (e.g., "validate_password.length" or "comp.var1").
//
// Ref: ident_sysvar_name and keyword_sysvar_name in MariaDB 11.8 sql/sql_yacc.yy.
// OFFSET is reserved in MariaDB, but keyword_sysvar_name explicitly permits
// OFFSET_SYM as the first component of a @@ system variable name.
func (p *Parser) parseSysVarName() (string, int, error) {
	var name string
	var loc int
	var err error
	if p.cur.Type == kwOFFSET {
		tok := p.advance()
		name, loc = tok.Str, tok.Loc
	} else {
		name, loc, err = p.parseIdent()
		if err != nil {
			return "", 0, err
		}
	}
	// Consume additional .ident parts for component-style variable names
	for p.cur.Type == '.' {
		p.advance() // consume '.'
		part, _, err := p.parseIdent()
		if err != nil {
			return "", 0, err
		}
		name += "." + part
	}
	return name, loc, nil
}

// isIdentToken returns true if the current token can be used as an identifier.
func (p *Parser) isIdentToken() bool {
	return p.cur.Type == tokIDENT || (p.cur.Type >= 700 && !isReserved(p.cur.Type))
}

// isLabelIdentToken returns true if the current token can be used as a label identifier.
// This matches MySQL's label_ident rule: tokIDENT + unambiguous + ambiguous_3 + ambiguous_4.
// Excludes ambiguous_1 and ambiguous_2 keywords (e.g., BEGIN, COMMIT, END).
func (p *Parser) isLabelIdentToken() bool {
	return p.cur.Type == tokIDENT || (p.cur.Type >= 700 && isLabelKeyword(p.cur.Type))
}

// isLvalueIdentToken returns true if the current token can be used as an lvalue identifier.
// This matches MySQL's lvalue_ident rule: tokIDENT + unambiguous + ambiguous_1 + ambiguous_2 + ambiguous_3.
// Excludes ambiguous_4 keywords (GLOBAL, SESSION, LOCAL).
func (p *Parser) isLvalueIdentToken() bool {
	return p.cur.Type == tokIDENT || (p.cur.Type >= 700 && isLvalueKeyword(p.cur.Type))
}

// atQuotedUserVar reports whether p.cur starts @'name' or @"name", which ANSI_QUOTES reads
// as an identifier. The lexer gives the @ alone,
// since 'user'@'host' takes the same text: a string directly after it is the name, and a
// space makes it something else. An empty name is a 1064 here, where MySQL parses it.
func (p *Parser) atQuotedUserVar() bool {
	if p.cur.Type != tokIDENT || p.cur.Str != "@" {
		return false
	}
	next := p.peekNext()
	return (next.Type == tokSCONST || p.ansiQuotedAt(next)) && next.Loc == p.cur.End && next.Str != ""
}

// atUserVar reports whether p.cur starts a named user variable, `'@' ident_or_text`:
// @name or @'name', not @@name.
func (p *Parser) atUserVar() bool {
	return p.cur.Type == tokIDENT && len(p.cur.Str) > 1 && p.cur.Str[0] == '@' && !p.backtickQuotedAt(p.cur.Loc) || p.atQuotedUserVar()
}

// isVariableRef returns true if the current token is a variable reference.
func (p *Parser) isVariableRef() bool {
	// System variable: @@...
	if p.cur.Type == tokAt2 {
		return true
	}
	// User variable: @name (lexer emits as tokIDENT with "@" prefix)
	if p.cur.Type != tokIDENT {
		return false
	}
	// A quoted name that starts with @ is a column.
	return len(p.cur.Str) > 0 && p.cur.Str[0] == '@' && !p.backtickQuotedAt(p.cur.Loc)
}

// indexOf returns the index of the first occurrence of ch in s, or -1.
func indexOf(s string, ch byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == ch {
			return i
		}
	}
	return -1
}

// eqFold reports whether s and t are equal under Unicode case-folding (ASCII only).
func eqFold(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	for i := 0; i < len(s); i++ {
		a, b := s[i], t[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// ansiQuotedAt reports whether tok is an identifier quoted in '"' under ANSI_QUOTES.
func (p *Parser) ansiQuotedAt(tok Token) bool {
	return tok.Type == tokIDENT && p.lexer.ansiQuotes && p.byteAt(tok.Loc) == '"'
}
