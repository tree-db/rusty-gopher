package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalReadCloserTypedBoundary(t *testing.T) {
	// Definitions and ordinary calls are parsed/typechecked only; this test
	// neither emits nor executes any of these source snippets.
	const source = `package local
import "io"
type leaf struct { offset int }
func (*leaf) Read(p []byte) (int, error) { return len(p), nil }
func (*leaf) Close() error { return nil }
func (*leaf) helper() {}

type promoted struct { leaf }

type extra struct{}
func (*extra) Read(p []byte) (int, error) { return len(p), nil }
func (*extra) Close() error { return nil }
func (*extra) ReadByte() (byte, error) { return 0, nil }

type retaining struct { reader io.Reader }
func (*retaining) Read(p []byte) (int, error) { return len(p), nil }
func (*retaining) Close() error { return nil }

type valueReceiver struct{}
func (valueReceiver) Read(p []byte) (int, error) { return len(p), nil }
func (valueReceiver) Close() error { return nil }

func operations(r io.ReadCloser, p []byte) {
	_, _ = r.Read(p)
	_ = r.Close()
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "typed.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	stock := importer.Default()
	cfg := types.Config{Importer: stock, GoVersion: "go1.26"}
	pkg, err := cfg.Check("example.invalid/readcloser-plan", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	iface := pkg.Scope().Lookup("operations").Type().(*types.Signature).Params().At(0).Type()
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"leaf", true},
		{"promoted", false},
		{"extra", false},
		{"retaining", false},
		{"valueReceiver", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from := types.NewPointer(pkg.Scope().Lookup(tc.name).Type())
			if !types.AssignableTo(from, iface) {
				t.Fatal("the source type must still implement the real Go interface")
			}
			read, close, ok := localReadCloserTargets(from, iface, pkg)
			if ok != tc.want {
				t.Fatalf("typed admission = %v, want %v", ok, tc.want)
			}
			if ok && (read.Name() != "Read" || close.Name() != "Close") {
				t.Fatal("concrete methods were not retained")
			}
		})
	}
	seen := map[string]bool{}
	for _, sel := range info.Selections {
		if method := readCloserDirectMethod(sel); method != "" {
			seen[method] = true
		}
	}
	if len(seen) != 2 || !seen["read"] || !seen["close"] {
		t.Fatalf("actual stock embedded methods not retained: %v", seen)
	}
}
