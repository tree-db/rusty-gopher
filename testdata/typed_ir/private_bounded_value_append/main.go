package main

func main() {
	a := gather(true)
	println("empty", a)
	b := gather(false)
	println("filled", b)
}
