package parser

// cachedCollect runs the given function to collect candidates.
// The cache is intentionally disabled because FIRST sets can depend on parser
// state that varies between Collect calls (e.g., cursor position relative to
// nested expressions), causing stale cache entries to return incomplete results.
func (p *Parser) cachedCollect(_ string, fn func()) bool {
	fn()
	return false
}
