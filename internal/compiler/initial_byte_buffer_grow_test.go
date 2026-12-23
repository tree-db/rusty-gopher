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

func typecheckInitialBufferGrow(t *testing.T, source string) (*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", source, 0)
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
	if _, err := cfg.Check("example.local/buffergrow", fset, []*ast.File{f}, meta); err != nil {
		t.Fatal(err)
	}
	return f, meta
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
	src, info := typecheckInitialBufferGrow(t, string(data))
	for _, d := range src.Decls {
		f, _ := d.(*ast.FuncDecl)
		if f == nil || f.Name.Name != "ExampleBuffer_Grow" {
			continue
		}
		growth := planInitialByteBufferGrow(info, f)
		if len(growth) != 1 {
			t.Fatalf("wrong stock growth site: %d", len(growth))
		}
		for site, proof := range growth {
			view := initialByteBufferGrowExampleView(info, f, site, proof)
			if proof.count != 64 || view == nil || len(view.formats) != 1 {
				t.Fatal("original needs one retained header observed through its sole quote")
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
	for _, row := range []struct {
		name string
		src  string
		want bool
	}{
		{"ordinary conditional initial reserve", body, true},
		{"ordinary earlier buffer read", strings.Replace(body, "if active {", "_ = v.Len()\n if active {", 1), false},
		{"small repeated reserve", strings.Replace(body, "if active {", "for active {\n active = false", 1), false},
	} {
		t.Run(row.name, func(t *testing.T) {
			src, info := typecheckInitialBufferGrow(t, row.src)
			f := src.Decls[len(src.Decls)-1].(*ast.FuncDecl)
			result := planInitialByteBufferGrow(info, f)
			if (len(result) == 1) != row.want {
				t.Fatalf("%s: got %d admitted sites", row.name, len(result))
			}
		})
	}
}
