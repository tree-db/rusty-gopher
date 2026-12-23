package main

type Key struct {
	a [2]int
	b int
}

func main() {
	m := make(map[Key]int, 2)
	k := Key{a: [2]int{2, 5}, b: 7}
	m[k] = 11
	other := m
	other[k] = 13
	v, ok := m[k]
	missing, exists := m[Key{}]
	println(len(m), v, ok, missing, exists)
	delete(other, k)
	println(len(m), m == nil)
	var nilMap map[int]int
	println(nilMap == nil, len(nilMap), nilMap[2])

	n := map[int]int{1: 3, 2: 5, 3: 7}
	sum, count := 0, 0
	for key, value := range n {
		sum += value
		count++
		n[key] = value + 10
	}
	println(sum, count, n[1], n[2], n[3])
	keys := 0
	for key := range n {
		keys += key
	}
	println(keys)
	clear(n)
	println(len(n), n == nil)

	owned := map[int][]int{1: {3, 5}}
	shared := owned[1]
	shared[0] = 29
	println(owned[1][0], len(owned[1]))
}
