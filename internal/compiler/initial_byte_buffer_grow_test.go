package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func typecheckInitialBufferGrow(t *testing.T, source string) (*ast.File, *types.Info, *token.FileSet, *types.Package) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	meta := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	cfg := &types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check("example.local/buffergrow", fset, []*ast.File{f}, meta)
	if err != nil {
		t.Fatal(err)
	}
	return f, meta, fset, pkg
}

func TestInitialByteBufferGrowPinnedStockShape(t *testing.T) {
	if runtime.Version() != "go1.26.3" {
		t.Skip("stock Go 1.26.3 source")
	}
	const size = 16932
	const want = "5423424678a6c51d355f97cb9089e6c571f034cd8e6021f408818f0b4277a60f"
	file, err := os.Open(filepath.Join(runtime.GOROOT(), "src", "bytes", "example_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, size+1))
	if err != nil || len(data) != size || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
		t.Fatalf("wrong exact Go bytes example file: %d bytes, %v", len(data), err)
	}
	src, info, fset, pkg := typecheckInitialBufferGrow(t, string(data))
	for _, d := range src.Decls {
		f, _ := d.(*ast.FuncDecl)
		if f == nil || f.Name.Name != "ExampleBuffer_Grow" {
			continue
		}
		growth := planInitialByteBufferGrow(info, f)
		if len(growth) != 1 {
			t.Fatalf("wrong stock growth site: %d", len(growth))
		}
		// Use the original declaration's objects and exact body within
		// the selected compiler metadata view, without running the Example.
		selected := *src
		selected.Decls = []ast.Decl{f}
		p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{&selected}}
		c := &Compiler{fs: fset, pkgs: map[string]*Package{pkg.Path(): p},
			heapProfileName: heapMode, heapClasses: "checked metadata only"}
		c.collectInitialByteBufferGrow(false)
		if len(c.initialByteBufferGrowCalls) != 0 {
			t.Fatal("production pass claimed a test declaration")
		}
		c.collectTestExamples()
		if len(c.testExamples) != 1 {
			t.Fatal("the selected original must be registered before its Grow pass")
		}
		c.collectInitialByteBufferGrow(true)
		for site, proof := range growth {
			view := initialByteBufferGrowExampleView(info, f, site, proof)
			if proof.count != 64 || view == nil || len(view.formats) != 1 {
				t.Fatal("original needs one retained header observed through its sole quote")
			}
			if c.initialByteBufferGrowCalls[site].owner != proof.owner || !c.localTestBufferReads[view.view] ||
				!c.initialByteBufferGrowQuotes[view.formats[0]] {
				t.Fatal("selected Example did not register its real addressable Grow, Bytes and quote sites")
			}
			e := Emitter{c: c, p: p, test: true, example: true}
			owned, _ := e.planOwnedBuffers(f)
			if owned[proof.owner] {
				t.Fatal("proved shared view must never use the terminal owned Bytes transfer")
			}
		}
		return
	}
	t.Fatal("missing exact stock ExampleBuffer_Grow")
}

func TestInitialByteBufferGrowTypedGuard(t *testing.T) {
	const body = `package source
import b "bytes"
func initBuffer(active bool) string {
	const block = 16 * 1024
	var v b.Buffer
	if active {
		v.Grow(block)
	}
	return v.String()
}
`
	switchDefault := func(head, next string) string {
		method := strings.Replace(body, "active bool)", "active bool, ready <-chan bool)", 1)
		method = strings.Replace(method, "if active {", head+"\n default:", 1)
		return strings.Replace(method, "v.Grow(block)\n\t}", "v.Grow(block)\n "+next+"\n\t}", 1)
	}
	for _, row := range []struct {
		name string
		src  string
		want bool
	}{
		{"ordinary conditional initial reserve", body, true},
		{"ordinary earlier buffer read", strings.Replace(body, "if active {", "_ = v.Len()\n if active {", 1), false},
		{"small repeated reserve", strings.Replace(body, "if active {", "for active {\n active = false", 1), false},
		// These valid competing clauses are typechecked only. Their
		// selectors are ordinary and never alter the buffer.
		{"value switch default before matching case", switchDefault("switch {", "case active:"), false},
		{"type switch default before matching case", switchDefault("switch any(active).(type) {", "case bool:"), false},
		{"select default before communication clause", switchDefault("select {", "case <-ready:"), false},
	} {
		t.Run(row.name, func(t *testing.T) {
			src, info, _, _ := typecheckInitialBufferGrow(t, row.src)
			f := src.Decls[len(src.Decls)-1].(*ast.FuncDecl)
			result := planInitialByteBufferGrow(info, f)
			if (len(result) == 1) != row.want {
				t.Fatalf("%s: got %d admitted sites", row.name, len(result))
			}
		})
	}
}
