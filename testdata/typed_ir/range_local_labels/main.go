package main

func seq(yield func(int) bool) {
	for i := 0; i < 5; i++ {
		if !yield(i) {
			return
		}
	}
}

func main() {
	total, visits := 0, 0
Outer:
	for x := range seq {
		visits++
		if x == 0 {
			continue Outer
		}
	Local:
		for j := 0; j < 3; j++ {
		Pick:
			switch j {
			case 0:
				continue Local
			case 1:
				total = total*10 + x
				break Pick
			default:
				break Local
			}
		}
		if x == 1 {
			goto Done
		}
		total = total*10 + 9
	Done:
	_:
		total = total*10 + 8
		if x == 3 {
			break Outer
		}
	}
	println(total, visits)

	count := 0
	for k := range seq {
	Inner:
		for z := range seq {
			count++
			if z == 1 {
				break Inner
			}
		}
		if k == 1 {
			break
		}
	}
	println(count)
}
