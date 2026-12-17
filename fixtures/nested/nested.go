package nested

func Nested() bool {
	ss := [][]string{{"before"}, nil}
	copyHeader := ss[0]
	alias := ss
	alias[0][0] = "after"
	ss[0] = nil
	cells := make([][]string, 2)
	return copyHeader[0] == "after" && alias[0] == nil && ss[1] == nil && cells[0] == nil && cells[1] == nil
}
