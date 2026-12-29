package main

import "strings"

func split(s string) []string {
	return strings.Split(s, "\n")
}
func main() {
	println(strings.TrimSpace(" a\u00a0"))
	lines := split("alpha\nbeta\n")
	println(len(lines), lines[1])
}
