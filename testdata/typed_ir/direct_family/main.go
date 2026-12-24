package main

import "fmt"

type Mark uint16

func relay(x any) (int, any) {
	return 7, x
}

func named(x any) (out any) {
	out = x
	return
}

func chain(x any) any {
	_, value := relay(x)
	return named(value)
}

func choose(first bool) any {
	if first {
		return Mark(42)
	}
	return "other"
}

func typedNil() any {
	var value *Mark
	return value
}

func main() {
	count, value := relay("relay")
	fmt.Printf("%d:%v|%T\n", count, value, value)
	fmt.Println(chain("chain"), named(17), choose(true), choose(false))
	fmt.Printf("%T %T %T\n", choose(true), choose(false), typedNil())
}
