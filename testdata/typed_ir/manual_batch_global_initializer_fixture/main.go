package main

var state int

func init() {
	go println()
	state = 7
}

func Plain(value int) int {
	return value + 1
}

func main() {
	println(Plain(state))
}
