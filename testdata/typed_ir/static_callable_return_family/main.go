package main

import (
	"errors"
	"fmt"

	"example.com/call-result-family/kit"
)

func main() {
	value := kit.Marker[int]{Value: 3}
	ptr := &kit.Marker[string]{Value: "sample"}
	cause := errors.New("root")
	fmt.Println(value.Choose(true, 12), value.Choose(false, 12))
	fmt.Println(ptr.Message(true, cause), ptr.Message(false, cause))

	marker := "keep"
	fmt.Println(func(keep bool, input error) error {
		if keep && marker == "keep" {
			return input
		}
		return errors.New("closure alternate")
	}(true, cause))
}
