package main

type Meter int
type IntAlias = int

func Keep[B any](v B) B { return v }

func F[A any](outer A) {
	type Cell[B any] struct {
		Outer A
		Value B
	}
	type Shape[B any] struct{ Marker int }
	type IntCell = Cell[int]
	var a Cell[int]
	var b Cell[Meter]
	var c IntCell
	a.Outer, a.Value = outer, 11
	b.Outer, b.Value = outer, 23
	c = a
	c.Value = 37
	var x Shape[int]
	var y Shape[Meter]
	x.Marker, y.Marker = 41, 43
	a = Keep(a)
	c = Keep(c)
	x = Keep(x)
	y = Keep(y)
	println(a.Value, int(b.Value), c.Value, x.Marker, y.Marker)
}

func main() {
	F[int](7)
	F[Meter](8)
	F[IntAlias](9)
}
