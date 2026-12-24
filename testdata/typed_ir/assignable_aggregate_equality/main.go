package main

type NamedArray [3]int
type NamedRecord struct {
	Key int
	_ uint8
	Row [2]int
	Ptr *int
	Box any
}
type RecordArray [2]NamedRecord
type EmptyArray [0]int
type EmptyRecord struct{}

func left(calls *int, p *int) NamedRecord {
	*calls += 1
	return NamedRecord{Key: 7, Row: [2]int{3, 4}, Ptr: p, Box: 9}
}

func right(calls *int, p *int) struct {
	Key int
	_ uint8
	Row [2]int
	Ptr *int
	Box any
} {
	*calls += 1
	return struct {
		Key int
		_ uint8
		Row [2]int
		Ptr *int
		Box any
	}{Key: 7, Row: [2]int{3, 4}, Ptr: p, Box: 9}
}

func main() {
	a := NamedArray{2, 3, 5}
	b := [3]int{2, 3, 5}
	println(a == b, b == a, a != b, b != a)
	b[1] = 7
	println(a == b, b == a, a != b, b != a)
	switch a {
	case [3]int{2, 3, 5}:
		println("same array case")
	}

	p := new(int)
	q := new(int)
	*p, *q = 10, 10
	calls := 0
	same := left(&calls, p) == right(&calls, p)
	println(same, calls)
	n := left(&calls, p)
	u := right(&calls, p)
	println(n == u, u == n, n != u, u != n)
	u.Row[1] = 6
	println(n != u, u != n)
	u.Row[1] = 4
	u.Ptr = q
	println(n == u, n != u)
	u.Ptr = p
	u.Box = int64(9)
	println(n == u, n != u)
	u.Box = 9
	println(n == u, u == n)
	aa := RecordArray{n, n}
	ab := [2]NamedRecord{n, n}
	println(aa == ab, ab == aa)
	ab[1].Key = 11
	println(aa != ab, ab != aa)

	var empty EmptyArray
	var ordinary [0]int
	println(empty == ordinary, ordinary == empty)
	println(EmptyRecord{} == struct{}{}, struct{}{} == EmptyRecord{})
}
