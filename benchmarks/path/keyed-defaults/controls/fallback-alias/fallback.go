package trial

type ordinaryTarget struct {
	Text  string
	Count int
}
type alias = ordinaryTarget

func SameAlias() alias { return alias{Text: "a"} }
