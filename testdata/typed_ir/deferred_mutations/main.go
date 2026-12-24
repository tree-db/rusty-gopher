package main

func mutations() {
	dst, src := []int{4, 5, 6}, []int{1, 2, 3}
	oldDst, oldSrc := dst, src
	deletion := map[string]int{"a": 10, "b": 20}
	oldDel := deletion
	clearing := map[int]int{1: 11, 2: 22}
	oldClear := clearing
	key := "a"
	marks := 0
	markSlice := func(s []int, n int) []int {
		marks = marks*10 + n
		return s
	}
	markKey := func(s string, n int) string {
		marks = marks*10 + n
		return s
	}

	defer func() {
		println(oldDst[0], oldDst[1], oldDst[2], dst[0], src[0])
		println(oldDel["a"], oldDel["b"], deletion["a"], len(oldClear), len(clearing), marks)
	}()
	defer clear(markSlice(dst[1:2], 1))
	defer copy(markSlice(dst, 2), markSlice(src, 3))
	defer delete(deletion, markKey(key, 4))
	defer clear(clearing)

	dst = []int{90, 91, 92}
	src = []int{80, 81, 82}
	deletion = map[string]int{"a": 99}
	clearing = map[int]int{4: 44}
	key = "b"
	oldSrc[0] = 7
	oldClear[3] = 33
	println(marks, oldDst[0], oldDst[1], oldDst[2])
}

func main() {
	mutations()
}
