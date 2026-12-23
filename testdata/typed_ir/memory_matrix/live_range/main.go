package main

func main() {
	a := [3]int{2, 3, 5}
	for i, value := range a {
		if i == 0 {
			a[1] = 13
		}
		println(i, value)
	}
	for i, value := range &a {
		if i == 0 {
			a[1] = 17
		}
		println(i, value)
	}
	s := a[:]
	for i, value := range s {
		if i == 0 {
			s[1] = 19
			s = s[:1]
		}
		println(i, value)
	}
	keys := 0
	for i := range a {
		keys += i
	}
	println(keys)
}
