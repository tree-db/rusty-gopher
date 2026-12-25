package main

func main() {
	a := Counter{Base: 10, Step: 2}
	b := Counter{Base: 100, Step: 5}
	pointer := &a
	alias := pointer
	first := alias.Add(3)
	second := sample(pointer).Add(repoint(&pointer, &b))
	third := pointer.Add(2)
	var absent *Counter
	nilResult := absent.Add(7)
	combined := Combine(alias, 2)
	println(first, second, third, nilResult, combined)
	println(a.Base, a.Step, alias.Base, alias.Step, b.Base, b.Step, pointer.Base, pointer.Step)
	println(Scale(first), Scale(second), Scale(third))
}
