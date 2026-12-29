package main

import "strings"

func main() {
	cat := func(s ...string) string { return strings.Join(s, "\n") }
	parts := strings.Split("a:b", ":")
	println(len(parts))
	println(cat("a", "b"))
}
