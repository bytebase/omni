// The DDL corpus's cases and recorded answers, which only TestDDLCorpus
// reads and no package builds from: this go.mod keeps them out of the
// github.com/bytebase/omni module zip, which Go caps at 500 MB.
module exec
