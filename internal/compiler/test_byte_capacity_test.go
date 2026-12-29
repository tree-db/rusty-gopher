package compiler

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOrdinaryIndexedByteArgument(t *testing.T) {
	for _, tc := range []struct {
		body                     string
		readOnly, capacityHidden bool
	}{
		{"return (b)[0]", true, true},
		{"b[0] = 1; return b[0]", false, true},
		{"(b)[0] += 2; return b[0]", false, true},
		{"b[0]++; return b[0]", false, true},
		{"b[0]++; return b[:2][1]", false, false},
		{"saved := b; return byte(cap(saved))", false, false},
		{"p := &(b[0]); return *p", false, false},
		{"b = nil; return b[0]", false, false},
		{"return append(b, 0)[0]", false, false},
		{"return func() byte { return b[0] }()", false, false},
		{"return peek(b)", false, false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := `package sample
func peek(x []byte) byte { return x[0] }
func probe(b []byte) byte { ` + tc.body + ` }
func check(s string) byte { return probe(([]byte(s))) }
`
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "probe.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{},
				Uses:  map[*ast.Ident]types.Object{},
				Defs:  map[*ast.Ident]types.Object{},
			}
			pkg, err := (&types.Config{}).Check("sample", files, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{pkgs: map[string]*Package{"sample": p}}
			probe := pkg.Scope().Lookup("probe").(*types.Func)
			if got := c.indexedByteFormal(p, probe, 0, false); got != tc.readOnly {
				t.Errorf("indexed read-only proof = %v, want %v", got, tc.readOnly)
			}
			body := file.Decls[2].(*ast.FuncDecl).Body
			call := body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			conv := ast.Unparen(call.Args[0]).(*ast.CallExpr)
			if got := c.ordinaryIndexedByteArgument(p, conv, []ast.Node{call, call.Args[0]}); got != tc.capacityHidden {
				t.Errorf("capacity proof = %v, want %v", got, tc.capacityHidden)
			}
		})
	}
}

func TestCompilerCapacityFactsFailClosed(t *testing.T) {
	p := &ast.CallExpr{}
	root := t.TempDir()
	sites := []testByteCapSite{{p, filepath.Join(root, "native_test.go"), 12, 10, 19}}
	local := "native_test.go:12:14: ([]byte)(row.s) does not escape\n"
	zero := "./native_test.go:12:14: zero-copy string->[]byte conversion\n"
	heap := "native_test.go:12:15: ([]byte)(row.s) escapes to heap\n"
	inline := "native_test.go:12:11: inlining call to fn\n"
	wrong := "native_test.go:12:19: ([]byte)(row.s) does not escape\n"
	other := "/other/native_test.go:12:14: ([]byte)(row.s) does not escape\n"
	for _, x := range []struct {
		name, text string
		want       testByteCapMode
	}{
		{"only native temporary", local, testByteStackTemp},
		{"native zero-copy", local + zero, testByteCopiesLength},
		{"missing", "", ""},
		{"zero copy with no allocation classification", zero, ""},
		{"wrong column", wrong, ""},
		{"wrong source", other, ""},
		{"conflicting escape", local + heap, ""},
		{"possible inline instance", local + inline, ""},
		{"duplicate nonescaping", local + local, ""},
		{"duplicate zero-copy", local + zero + zero, ""},
	} {
		t.Run(x.name, func(t *testing.T) {
			got := parseTestByteCapacityFacts(root, []byte(x.text), sites)[p].capMode()
			if got != x.want {
				t.Fatalf("got %q, want %q", got, x.want)
			}
		})
	}
}

func TestCompilerCapacitySnapshot(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	c := Compiler{root: root, fs: token.NewFileSet(), parsedByteCapInputs: map[string][]byte{}}
	selected := map[string]string{
		"go.mod":          "module example.org/snapshot\n\ngo 1.26.3\n",
		"dependency/d.go": "package dependency\nconst N = 7\n",
		"probe/p.go":      "package probe\nimport \"example.org/snapshot/dependency\"\nconst N = dependency.N\n",
		"probe/p_test.go": "package probe\nimport \"testing\"\nfunc TestProbe(t *testing.T) {}\n",
	}
	write := func(rel, text string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for rel, text := range selected {
		write(rel, text)
	}
	write("probe/ignored_windows.go", "package probe\nconst Windows = 1\n")
	write("unselected/other.go", "package unselected\n")
	for _, rel := range []string{"go.mod", "go.sum"} {
		path := filepath.Join(root, rel)
		raw, err := readTestByteCapInput(path)
		if err != nil {
			t.Fatal(err)
		}
		c.parsedByteCapInputs[path] = raw
	}
	for _, rel := range []string{"dependency/d.go", "probe/p.go", "probe/p_test.go"} {
		if _, err := c.parseGoFile(filepath.Join(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	flag := "-gcflags=example.org/snapshot/probe=-d=variablemakethreshold=0 -m=1"
	cmd, err := c.prepareTestByteCapCommand(context.Background(), stage, "./probe", flag)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Dir != filepath.Join(stage, "module") || !slices.Equal(cmd.Args[1:], []string{
		"test", "-c", "-p=1", "-vet=off", "-buildvcs=false", "-mod=readonly", "-o", filepath.Join(stage, "unused.test"), heapBuildFlag, flag, "./probe",
	}) {
		t.Fatalf("unexpected native command directory %q or args %q", cmd.Dir, cmd.Args)
	}
	got := 0
	if err := filepath.WalkDir(cmd.Dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(cmd.Dir, path)
		if err != nil {
			return err
		}
		want, included := selected[rel]
		raw, err := os.ReadFile(path)
		if err != nil || !included || string(raw) != want {
			t.Fatalf("unexpected native file %q, bytes %q, err %v", rel, raw, err)
		}
		got++
		return nil
	}); err != nil || got != len(selected) {
		t.Fatalf("snapshot has %d files, want %d; walk error %v", got, len(selected), err)
	}
	p := &ast.CallExpr{}
	sites := []testByteCapSite{{p, filepath.Join(root, "probe/p_test.go"), 12, 10, 19}}
	native := c.testByteCapNativeSites(cmd.Dir, sites)
	diag := "probe/p_test.go:12:14: ([]byte)(s) does not escape\n" +
		filepath.Join(cmd.Dir, "probe/p_test.go") + ":12:14: zero-copy string->[]byte conversion\n"
	if got := parseTestByteCapacityFacts(cmd.Dir, []byte(diag), native)[p].capMode(); got != testByteCopiesLength {
		t.Fatalf("snapshot diagnostics resolved to %q", got)
	}
	if sites[0].file != filepath.Join(root, "probe/p_test.go") {
		t.Fatal("original provenance was replaced by snapshot location")
	}
}

func TestOrdinaryFreshByteIndex(t *testing.T) {
	for _, tc := range []struct {
		body string
		want bool
	}{
		{"return []byte(s)[0]", true},
		{"return (([]byte(s))[i])", true},
		{"b := []byte(s); (b)[i]++; return b[i]", true},
		{"b := []byte(s); b[i] = 1; return b[i]", true},
		{"p := &(([]byte(s))[i]); return *p", false},
		{"([]byte(s))[i]++; return 1", false},
		{"b := []byte(s); p := &b[i]; return *p", false},
		{"b := []byte(s); b = nil; return b[i]", false},
		{"b := []byte(s); b[i]++; return b[:2][1]", false},
		{"b := []byte(s); return func() byte { return b[i] }()", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := "package sample; func probe(s string, i int) byte { " + tc.body + " }"
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "probe.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{},
				Uses:  map[*ast.Ident]types.Object{},
				Defs:  map[*ast.Ident]types.Object{},
			}
			pkg, err := (&types.Config{}).Check("sample", files, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			var parents []ast.Node
			checked := 0
			ast.Inspect(file, func(n ast.Node) bool {
				if n == nil {
					parents = parents[:len(parents)-1]
					return true
				}
				if call, ok := n.(*ast.CallExpr); ok && dynamicStringBytes(info, call) {
					checked++
					if got := localStringByteUse(p, call, parents, true); got != tc.want {
						t.Errorf("ordinary scalar use = %v, want %v", got, tc.want)
					}
					if localStringByteUse(p, call, parents, false) {
						t.Error("len-only proof admitted indexing")
					}
				}
				parents = append(parents, n)
				return true
			})
			if checked != 1 {
				t.Fatalf("checked %d conversions", checked)
			}
		})
	}
}
