package main

func main() {
	a := gatherPair(false, false, false, true)
	println("empty-prefix", a)
	b := gatherPair(true, true, true, true)
	println("both-phases", b)
	c := gatherPair(false, true, true, false)
	println("late-only-left", c)
}
