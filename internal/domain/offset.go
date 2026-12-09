package domain

// PageOffset returns how many rows come before the given page.
func PageOffset(page, perPage int) int {
	return page * perPage
}
