package compiler

import (
    _ "embed"
    "os"
    "testing"
)

//go:embed testdata/fixture.txt
var fixture string

func TestCompilerCapacityFactsFailClosed(t *testing.T) {
    if fixture != "core fixture\n" { t.Fatal("test-only embed mismatch") }
}

// An ordinary TestMain(*testing.T), not a package entrypoint.
func TestMain(t *testing.T) {}
func TestCase2(t *testing.T) {}
func TestÉtat(t *testing.T) {}
func Test中2_١(t *testing.T) {}

func TestNested(t *testing.T) {
    t.Run("child", func(t *testing.T) {
        if os.Getenv("RG_CORE_FIXTURE_SKIP") == "1" { t.Skip("intentional fixture skip") }
    })
}

func FuzzÉtat(f *testing.F) {
    f.Add("seed")
    f.Fuzz(func(t *testing.T, s string) {})
}
