package main
import("errors";"fmt")
var wrapped=fmt.Errorf("outer: %w",root)
var root=errors.New("same-text")
var other=errors.New("same-text")
var wrapped2=fmt.Errorf("slot %d: %w",7,root)
func main(){println(errors.Is(wrapped,root),errors.Is(wrapped,other),errors.Is(errors.Unwrap(wrapped2),root));println(wrapped2.Error())}
