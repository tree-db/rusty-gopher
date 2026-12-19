package trial

type held struct {
	Text   string
	Values [2]int
}

func SameArray() held { return held{Text: "a"} }
