package main

import (
    "errors"
    "strconv"
)

type unwrapper interface {
    Unwrap() error
}

func valid() string { return "0x2a" }

func main() {
    value, parseErr := strconv.ParseUint(valid(), 0, 16)
    println(value, parseErr == nil)

    first := errors.New("first")
    second := errors.New("second")
    record := &strconv.NumError{Func: "Manual", Num: "café\n\"q", Err: first}
    var err error = record
    selected := err.(*strconv.NumError)
    println(selected == record, err == error(selected), selected.Unwrap() == first)

    observed, ok := err.(unwrapper)
    println(ok, observed.Unwrap() == first)
    oldError := err.Error
    oldUnwrap := record.Unwrap
    println(record.Error())

    record.Func = "Again"
    record.Num = "line\tend"
    record.Err = second
    println(oldError())
    println(observed.Unwrap() == second, oldUnwrap() == second, selected.Err == second)

    rangeOne := strconv.ErrRange
    rangeTwo := strconv.ErrRange
    syntax := strconv.ErrSyntax
    println(rangeOne == rangeTwo, rangeOne != syntax)
}
