package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathAllocationRangeCallback(t *testing.T) {
	const src = `package sample

type renamedRecord struct { other, chosen string }
var stored = []renamedRecord{
	{"x", "prefix"},
	{chosen: "/a", other: "y"},
	{other: "z", chosen: "prefix"},
}
func keep(s string) string { return s }
func get() string { return "prefix" }
func observe(int, func()) {}
func root() {
	for _, entry := range stored {
		observe(100, func() { keep(entry.chosen) })
		_ = entry.other
	}
}
`
	cases := []struct {
		name, old, new string
		reject         bool
	}{
		{name: "identity with repeated and reordered fields"},
		{"mutation", "_ = entry.other", `(entry.chosen) = "changed"`, true},
		{"address taken", "_ = entry.other", "_ = &entry.chosen", true},
		{"row escape", "_ = entry.other", "_ = &entry", true},
		{"closure escape", "_ = entry.other", "_ = func() string { return entry.chosen }", true},
		{"table alias", "func root() {", "func root() { _ = stored", true},
		{"dynamic field", `other: "z", chosen: "prefix"`, `other: "z", chosen: get()`, true},
		{"wrong field type", "keep(entry.chosen)", "keep(string(len(entry.chosen)))", true},
		{"indirect callee", "observe(100,", "f := keep; observe(100,", true},
		{"slice result", "return s }", "return s[1:] }", true},
		{"other effects", "return s }", "println(s); return s }", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := src
			if tc.old != "" {
				input = strings.Replace(input, tc.old, tc.new, 1)
			}
			if tc.name == "indirect callee" {
				input = strings.Replace(input, "keep(entry.chosen)", "f(entry.chosen)", 1)
			}
			fs := token.NewFileSet()
			c := &Compiler{fs: fs, rangeAllocationSources: &rangeAllocationSources{parsed: make(map[*ast.File][32]byte)}}
			file, err := c.parseRangeAllocationInput("sample_test.go", []byte(input))
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			owner, err := (&types.Config{}).Check("example.invalid/range", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: owner, Files: []*ast.File{file}, Info: info}
			c.pkgs = map[string]*Package{owner.Path(): p}
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			for n := range ast.Preorder(root.Body) {
				call, ok := n.(*ast.CallExpr)
				if !ok || allocationFunction(p, call.Fun) != owner.Scope().Lookup("observe") {
					continue
				}
				plan := c.planAllocationTestCall(p, root, call, true, false)
				if rejected := plan.refusal != ""; rejected != tc.reject {
					t.Fatalf("rejected=%t, wanted %t, diagnostic: %q", rejected, tc.reject, plan.refusal)
				}
				return
			}
			t.Fatal("missing checked observation site")
		})
	}
}

func TestPathAllocationSourceDriftAbortsPublication(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input_test.go")
	raw := []byte("package sample\nconst value = \"first\"\n")
	c := &Compiler{
		fs: token.NewFileSet(), files: map[string][]byte{"manifest.json": []byte("{}")},
		rangeAllocationSources: &rangeAllocationSources{parsed: make(map[*ast.File][32]byte)},
	}
	file, err := c.parseRangeAllocationInput(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	if !c.sealRangeAllocationSources([]*ast.File{file}, nil) {
		t.Fatal("could not seal the exact parser input")
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), "first", "other", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "translated")
	if err := c.publishFilesChecked(out, "none", c.checkRangeAllocationSources); err == nil ||
		!strings.Contains(err.Error(), "allocation callback source no longer matches its parsed input") {
		t.Fatalf("wrong publication result: %v", err)
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Fatalf("refusal published output: %v", err)
	}
	if staged, err := filepath.Glob(filepath.Join(dir, ".go2rust-stage-*")); err != nil || len(staged) != 0 {
		t.Fatalf("refusal left staging: %v, %v", staged, err)
	}
}

func TestPathAllocationCleanFixedPoints(t *testing.T) {
	for _, good := range []string{".", "/", "..", "../..", "../../leaf", "a/b", "/mounted", "å/\xff", "a/..."} {
		if !allocationCleanFixedPoint(good) {
			t.Errorf("missing fixed point %q", good)
		}
	}
	for _, bad := range []string{"", "a/", "/./a", "a//b", "a/..", "/../a", "a/../b", "..//b", "/a/.."} {
		if allocationCleanFixedPoint(bad) {
			t.Errorf("accepted a rewritten path %q", bad)
		}
	}
}
