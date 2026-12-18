package main

import "fmt"

func less(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func liveRow(n int) int {
	row := make([]int, n+1)
	prev := 4
	for j := 1; j <= n; j++ {
		row[j] = j * 3
		prev = less(less(row[j-1]+1, prev+1), row[j]+1)
		row[j-1] = prev + 2
	}
	return prev + row[n]
}

func snapshot(s, t string) {
	a := []rune(s)
	b := []rune(t)
	oldA := a
	if len(a) > len(b) {
		a, b = b, a
	}
	fmt.Println(len(oldA), len(a), len(b), a == nil, b == nil)
	for i, r := range a {
		fmt.Println(i, r, a[i])
	}
	for _, r := range oldA {
		fmt.Println(r)
	}
}

func main() {
	snapshot("\x00\xff\xff", "\xc3\xa9")
	snapshot("\xe2\x82", "")
	snapshot("e\u0301", "é")
	for _, n := range []int{0, 1, 2, 5, 33, 127} {
		fmt.Println(n, liveRow(n))
	}
}
