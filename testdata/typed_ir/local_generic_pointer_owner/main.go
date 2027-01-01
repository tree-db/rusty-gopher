package main

func keep[A any](v A) A {
	type Unused[B any] struct{ V B }
	return v
}

func main() {
	type Node[A any] struct{ P *A }
	type Alias = Node[int]

	x, y := keep(7), keep[int](19)
	n := Node[int]{P: &x}
	var aliased Alias = n
	copied := n
	*copied.P = 11
	n.P = &y
	*n.P = 23
	*aliased.P = 13
	if x != 13 || y != 23 || *n.P != 23 || *copied.P != 13 ||
		*aliased.P != 13 || copied.P != aliased.P || n.P == copied.P {
		panic("integer pointer ownership")
	}
	println(x, y, *n.P, *copied.P, *aliased.P)

	text, alternate := keep[string]("blue"), "green"
	s := Node[string]{P: &text}
	saved := s
	*saved.P = "red"
	s.P = &alternate
	*s.P = "black"
	if text != "red" || alternate != "black" || *saved.P != "red" ||
		*s.P != "black" || s.P == saved.P {
		panic("string pointer ownership")
	}
	println(text, alternate, *saved.P, *s.P)

	{
		type Node[A any] struct{ P *A }
		z := 31
		shadow := Node[int]{P: &z}
		*shadow.P = 37
		if z != 37 || *shadow.P != 37 || *copied.P != 13 {
			panic("shadowed nominal owner")
		}
		println(z, *shadow.P)
	}
}
