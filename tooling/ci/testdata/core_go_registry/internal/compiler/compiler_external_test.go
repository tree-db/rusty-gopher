package compiler_test

import (
    _ "embed"
    "fmt"
    "testing"
)

//go:embed testdata/external.txt
var external string

func Test外(t *testing.T) {
    if external != "external fixture\n" { t.Fatal("external test-only embed mismatch") }
}

func Example() {
    fmt.Println("fixture")
    // Output: fixture
}
