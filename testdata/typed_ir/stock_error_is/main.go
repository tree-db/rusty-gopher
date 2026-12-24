package main

import (
    "errors"
    "fmt"
)

type Check struct {
    name string
    target error
    next error
    log *string
}

func (c *Check) Error() string { return "check" }

func (c *Check) Is(target error) bool {
    *c.log += c.name
    return c.target == target
}

func (c *Check) Unwrap() error {
    *c.log += "u(" + c.name + ")"
    return c.next
}

func main() {
    base := errors.New("leaf")
    sameText := errors.New("leaf")
    inner := fmt.Errorf("inner: %w", base)
    outer := fmt.Errorf("outer: %w", inner)
    fmt.Println(errors.Is(outer, base), errors.Is(outer, sameText))

    log := ""
    last := &Check{name: "b", target: base, log: &log}
    first := &Check{name: "a", target: sameText, next: last, log: &log}
    matched := errors.Is(first, base)
    fmt.Println(matched, log)

    log = ""
    same := errors.Is(first, first)
    fmt.Println(same, log == "")

    fmt.Println(errors.Is(nil, nil), errors.Is(base, nil))
}
