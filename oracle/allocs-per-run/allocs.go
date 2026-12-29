package allocs

//go:noinline
func makeCell(value int64) *int64 {
	return &value
}
