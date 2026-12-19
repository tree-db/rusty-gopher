package proof

type row struct {
	Text  string
	Left  int
	Right int
}

func Complete() row         { return row{Right: 3, Left: 2, Text: "a"} }
func PlainUnkeyed() row     { return row{"a", 2, 3} }
func NoExplicitString() row { return row{Right: 3} }
