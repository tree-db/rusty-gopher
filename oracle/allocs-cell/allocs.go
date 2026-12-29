package cellsink

var sink *int64

//go:noinline
func makeCell(value int64) *int64 {
	return &value
}
