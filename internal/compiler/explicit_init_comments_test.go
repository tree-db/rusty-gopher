package compiler

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"
)

func TestExplicitInitPhysicalComments(t *testing.T) {
	for _, test := range []struct {
		name, prefix, tail string
		accept             bool
	}{
		{"loader build and inert source", "//go:build !special\n\n//line grammar.go.y:2\n", "\n//go:generate ignored\n//line generated:19:2\nvar x int\n", true},
		{"linked pragma held", "", "\n//go:linkname x other\nvar x int\n", false},
		{"embedded pragma held", "", "\n//go:embed file\nvar x int\n", false},
		{"file language version held", "//go:build go1.24\n\n", "", false},
		{"nonlocal location held", "//line ../grammar.go.y:2\n", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "compiled.go")
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, path, test.prefix+"package p\n"+test.tail, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			conf := types.Config{}
			typed, err := conf.Check("example.invalid/p", fs, []*ast.File{f}, nil)
			if err != nil {
				t.Fatal(err)
			}
			input := GoPackage{Dir: dir, ImportPath: typed.Path(), GoFiles: []string{"compiled.go"}}
			if err := json.Unmarshal([]byte(`{"Module":{"Main":true}}`), &input); err != nil {
				t.Fatal(err)
			}
			input.Module.Dir = dir
			p := &Package{GoPackage: input, Type: typed, State: 2, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, root: dir, pkgs: map[string]*Package{typed.Path(): p}}
			if got := c.checkExplicitInitComments(p, 0, f); got != test.accept {
				t.Fatalf("physical comment gate = %v, want %v", got, test.accept)
			}
			if test.accept {
				if actual := fs.PositionFor(f.Package, false).Filename; actual != path ||
					fs.PositionFor(f.Package, true).Filename == path {
					t.Fatal("line directive must change a diagnostic position, not the actual loaded file")
				}
				p.GoFiles[0] = "different.go"
				if c.checkExplicitInitComments(p, 0, f) {
					t.Fatal("adjusted location must never manufacture a physical input")
				}
			}
		})
	}
}
