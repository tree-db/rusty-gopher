package compiler

import "testing"

const typedIRUnrootedStringCaseCommand = `package main

import "strings"

func dormant(tag []byte, i int) byte { return strings.ToLower(string(tag[i]))[0] }
func wrapper(tag []byte) byte { return dormant(tag, 0) }

func main() { println(strings.Join([]string{"a", "b"}, "|")) }
`

func TestTypedIRUnrootedStringCaseCommand(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/p12/control", func(*testing.T) string {
		return typedIRUnrootedStringCaseCommand
	}, "", "a|b\n")
}

func TestTypedIRUnrootedStringCaseUnit(t *testing.T) {
	const body = `package offset
import stock "strings"
func privateCase(tag []byte, i int) byte { return stock.ToLower(string(tag[i]))[0] }
`
	const input = `package offset
import (
    . "strings"
    "testing"
)
func wrapper(tag []byte) byte { return privateCase(tag, 0) }
func TestJoin(t *testing.T) {
    if Join([]string{"a", "b"}, "|") != "a|b" { t.Fatal("join") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"two-files", body, input, ""},
	})
}
