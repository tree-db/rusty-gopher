package scan

import "fmt"

func Observe(tag string, s []int64) []int64 { fmt.Println("eval", tag, len(s)); return s }
func Nested() int {
	s := []int64{3, 4, 5}
	total := 0
	for i := 0; i < 4; i++ {
		if i == 0 {
			i := 7
			if i == 7 {
				continue
			}
		}
		for j := range s {
			if j == 0 {
				continue
			}
			if j == 2 {
				break
			}
			total += i
		}
	}
	return total
}
