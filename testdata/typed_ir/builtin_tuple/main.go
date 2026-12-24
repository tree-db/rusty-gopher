package main

func main() {
	dst, src := []int{1, 2}, []int{7, 8}
	deletion := map[any]int{"now": 3, "later": 4}
	oldDst, oldSrc, oldDel := dst, src, deletion
	marks := 0
	pair := func() ([]int, []int) {
		marks = marks*10 + 1
		return dst, src
	}
	key := func(s string) (map[any]int, string) {
		marks = marks*10 + 2
		return deletion, s
	}

	n := copy(pair())
	delete(key("now"))
	defer func() {
		println(oldDst[0], oldDst[1], dst[0], len(oldDel), deletion["later"], marks)
	}()
	defer copy(pair())
	defer delete(key("later"))
	println(n, marks, oldDst[0], oldDst[1], len(oldDel))
	dst, src = []int{99, 98}, []int{55, 66}
	deletion = map[any]int{"later": 42}
	oldSrc[0] = 9
}

