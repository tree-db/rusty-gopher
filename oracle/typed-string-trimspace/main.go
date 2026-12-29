package main

import "strings"

func trim(data []byte, start, width int) string {
	return strings.TrimSpace(string(data[start : start+width]))
}
func main() {
	println(strings.Replace("id:x", "id:", "id:v.", -1))
	println(trim([]byte(" \tx\n "), 0, 5))
}
