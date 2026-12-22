package compiler

import (
	"go/ast"
	"go/importer"
	"go/types"
	"testing"
)

func TestStringReaderSeekTypedAdmission(t *testing.T) {
	source := sectionReaderAdmissionSource(t)
	stock := importer.Default()
	for _, tc := range []struct {
		label    string
		stock    bool
		expected int
	}{
		{"both exact stock Seek calls and subsequent Copies", true, 2},
		{"missing stock Reader provenance", false, 0},
	} {
		t.Run(tc.label, func(t *testing.T) {
			// Only the unchanged Go file is parsed and typed. Exercise the
			// real call planner with and without trusted package metadata.
			// No edited Go or Rust inputs are emitted or executed.
			f := newExampleCopyBufferFacts(t, source, stock, "ExampleSeeker_Seek")
			e := f.emitter
			e.c.stockStringByte = tc.stock
			accepted := 0
			ast.Inspect(f.body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if selection := e.p.Info.Selections[sel]; selection != nil {
					method, _ := selection.Obj().(*types.Func)
					if e.exactStringReaderSeek(call, method) {
						accepted++
					}
				}
				return true
			})
			if accepted != tc.expected {
				t.Fatalf("exact Seek sites: got %d, want %d", accepted, tc.expected)
			}
			if exact := e.planExampleCopyStringReaders(f.body); len(exact) != tc.expected {
				t.Fatalf("closed subsequent Copy sites: got %d, want %d", len(exact), tc.expected)
			}
		})
	}
}
