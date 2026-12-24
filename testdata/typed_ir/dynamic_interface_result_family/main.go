package main

import (
	"errors"
	"fmt"

	"example.com/dynamic-call-result-family/route"
)

func main() {
	cause := errors.New("root")
	fmt.Println(route.Result(true, true, cause), route.Result(true, false, cause))
	fmt.Println(route.Result(false, true, cause), route.Result(false, false, cause))
}
