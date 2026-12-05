package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

var _ analysis.DatabaseLinker = Engine

func (engine) SelectDatabaseLink(name string, links []*metadata.LinkedDatabaseMetadata) (*metadata.LinkedDatabaseMetadata, bool) {
	return SelectDatabaseLink(name, links)
}

func (engine) LinkTarget(connectString string) (analysis.LinkTarget, bool) {
	target, ok := ParseConnectString(connectString)
	if !ok {
		return nil, false
	}
	return target, true
}

// SelectDatabaseLink picks the link a statement names out of the definitions
// synced from ALL_DB_LINKS, comparing names case-insensitively. Oracle appends
// the domain of the database's global name to `@REMOTE` and looks up that name
// only: `REMOTE` without a domain, `REMOTE.WORLD` under the domain WORLD. The
// domain is not synced, so the name, its domained forms and a public and
// private link of one name are all candidates, and they resolve only when they
// agree on host and user; otherwise the statement could reach either, and
// nothing is returned. A connection qualifier follows the domain
// (`REMOTE.WORLD@Q`) and names a different link, so it must match. found
// reports whether any definition carried the name.
func SelectDatabaseLink(name string, links []*metadata.LinkedDatabaseMetadata) (link *metadata.LinkedDatabaseMetadata, found bool) {
	base, qualifier, _ := strings.Cut(name, "@")
	for _, candidate := range links {
		candidateBase, candidateQualifier, _ := strings.Cut(candidate.GetName(), "@")
		if !strings.EqualFold(candidateQualifier, qualifier) {
			continue
		}
		domained := len(candidateBase) > len(base)+1 && strings.EqualFold(candidateBase[:len(base)+1], base+".")
		if !domained && !strings.EqualFold(candidateBase, base) {
			continue
		}
		found = true
		if link == nil {
			link = candidate
			continue
		}
		if !strings.EqualFold(link.GetHost(), candidate.GetHost()) || !strings.EqualFold(link.GetUsername(), candidate.GetUsername()) {
			return nil, true
		}
	}
	return link, found
}
