package main

func main() {
	a := []int{1, 2, 3, 4}
	view := a[1:3:3]
	view[0] = 20
	grown := append(view, 30)
	grown[0] = 99
	println(a[1], view[0], grown[0], len(grown), cap(view))

	n := copy(a[1:], a[:3])
	println(n, a[0], a[1], a[2], a[3])

	var absent []int
	empty := make([]int, 0)
	println(absent == nil, empty == nil, len(absent), cap(empty))

	b := make([]int, 2, 4)
	b[0], b[1] = 8, 9
	old := b
	b = append(b, 10, 11)
	full := old[:4]
	println(len(old), cap(old), len(b), full[2], full[3])
	clear(old)
	println(full[0], full[1], full[2], full[3])
}
