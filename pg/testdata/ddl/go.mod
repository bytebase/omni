// The operation tables of each pin's source, which only the DDL corpus's
// tests read and no package builds from: this go.mod keeps them out of the
// github.com/bytebase/omni module zip, which Go caps at 500 MB.
module ddl
