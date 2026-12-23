package bucket

import "fmt"

func Example() {
	b := Create[int]()
	b.Add(23)
	b.Add(-8)
	b.Visit(func(value int) {
		fmt.Println(value)
	})
	// Output:
	// 23
	// -8
}
