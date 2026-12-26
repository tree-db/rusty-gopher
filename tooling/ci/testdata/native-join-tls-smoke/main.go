package main

import "errors"

func main() {
    err := errors.Join(errors.New("current late TLS smoke"), nil)
    println(err.Error())
}
