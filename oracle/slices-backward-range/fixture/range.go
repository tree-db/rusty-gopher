package backward

import rs "slices"

func Observe(input []int, stop int) (int, int) {
	total, visited := 0, 0
	for index, value := range rs.Backward(input) {
		visited++
		if index == stop {
			return total, visited
		}
		if index%2 != 0 {
			continue
		}
		total = total*31 + index + value
	}
	return total, visited
}

func AliasTrace() int {
	input := []int{10, 20, 30, 40}
	alias := input
	total := 0
	for index, value := range rs.Backward(input) {
		if index == 3 {
			alias[2] = 97
			input = []int{5}
			continue
		}
		if index == 0 {
			break
		}
		total = total*1000 + index*100 + value
	}
	return total*10 + len(input)
}

func once(calls *int, input []int) []int {
	*calls += 1
	return input
}

func ArgumentOnce(input []int) int {
	calls := 0
	for range rs.Backward(once(&calls, input)) {
		break
	}
	return calls
}

func StringTrace(input []string) string {
	witness := ""
	for _, value := range (rs.Backward[[]string, string])(input) {
		if value == "" {
			continue
		}
		witness += value
	}
	return witness
}
