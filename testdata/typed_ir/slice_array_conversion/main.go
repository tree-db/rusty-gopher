package main

type values []int
type pair [2]int

func main() {
	base := [4]int{2, 3, 5, 7}
	view := values(base[:])
	value := pair(view[1:])
	ptr := (*pair)(view[1:])
	full := (*[4]int)(view)
	ptr[0] = 13
	println(base[1], value[0])
	*ptr = pair{17, 19}
	again := (*pair)(view[1:3])
	reslice := (*pair)(ptr[:])
	println(full == &base, ptr == again, ptr == reslice, &ptr[1] == &view[2])
	println(base[0], base[1], base[2], base[3], value[0], value[1])

	old := []int{10, 20, 30, 40}
	tail := (*[3]int)(old[1:])
	nested := (*[2]int)(tail[1:])
	direct := (*[2]int)(old[2:])
	println(nested == direct, &nested[0] == &old[2])
	saved := old
	old = []int{8, 9}
	nested[1] = 31
	println(saved[2], saved[3], old[0])

	held := 7
	refs := []*int{&held, &held}
	copied := [1]*int(refs)
	refs[0] = nil
	*copied[0] = 9
	println(held, refs[0] == nil, copied[0] == &held)

	var nils []int
	zero := [0]int(nils)
	nilPtr := (*[0]int)(nils)
	empty := make([]int, 0)
	nonNilPtr := (*[0]int)(empty)
	println(len(zero), nilPtr == nil, nonNilPtr != nil)
}
