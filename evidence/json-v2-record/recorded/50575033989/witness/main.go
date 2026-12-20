package main

import (
	"fmt"
	json "encoding/json/v2"
)

type plain struct {
	Page int
	Fruits []string
}

type tagged struct {
	Page int `json:"page"`
	Good bool `json:"ok"`
	Note string `json:"note"`
	Fruits []string `json:"fruits"`
	ignored string
}

func run(n int, good bool, note string, parts []string) {
	a := &plain{Page: n, Fruits: parts}
	x, _ := json.Marshal(a)
	fmt.Println(string(x))
	b := &tagged{Page: n, Good: good, Note: note, Fruits: parts, ignored: "not exported"}
	y, _ := json.Marshal(b)
	fmt.Println(string(y))
}

func main() {
	run(-12, true, "表<&>\n\t\"", []string{"café", "😀", "b\\\"" })
	run(0, false, "", nil)
	run(3, true, "yes", []string{"ok", "\xff", "stop"})
	run(4, false, "\xff", []string{"untouched"})
	var p *plain
	x, _ := json.Marshal(p)
	fmt.Println(string(x))
}
