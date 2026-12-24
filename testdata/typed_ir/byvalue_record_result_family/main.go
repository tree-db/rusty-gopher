package main

import (
	"errors"
	"fmt"

	"example.com/record-result-family/bundle"
)

func main() {
	tag, original := bundle.Build("payload", errors.New("first"), 31)
	changed := bundle.Relay(original)
	fmt.Println(tag, bundle.Cause(changed, true), bundle.Cause(changed, false))
	fmt.Println(bundle.Value(original), bundle.Value(changed))
}
