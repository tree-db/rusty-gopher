package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestNativeSHA256OwnsPhysicalLocalSites(t *testing.T) {
	const input = `package main
import ("crypto/sha256"; "fmt")
func main() {
	h := sha256.New()
	text := "ordinary bytes"
	h.Write([]byte(text))
	got := h.Sum(nil)
	fmt.Printf("digest %x\n", got)
}`
	fs := token.NewFileSet()
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	for _, x := range []struct {
		name, old, next string
		want bool
	}{
		{"local", "", "", true},
		{"retains-hasher", "got := h.Sum(nil)", "saved := h; got := saved.Sum(nil)", false},
		{"non-nil-prefix", "h.Sum(nil)", "h.Sum([]byte{1})", false},
		{"unclosed-digest-storage", "fmt.Printf", "_ = cap(got); fmt.Printf", false},
		{"wrong-format", "digest %x", "digest %s", false},
		{"write-result-observed", "h.Write([]byte(text))", "n, _ := h.Write([]byte(text)); _ = n", false},
	} {
		t.Run(x.name, func(t *testing.T) {
			src := input
			if x.old != "" {
				src = strings.Replace(src, x.old, x.next, 1)
			}
			f, err := parser.ParseFile(fs, "main.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				Implicits: map[ast.Node]types.Object{},
			}
			pkg, err := conf.Check("example.invalid/native-sha256", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{}, standardFmtErrors: true}
			plan := c.planNativeSHA256File(p, f, f.Imports[0])
			if got := plan != nil; got != x.want {
				t.Fatalf("whole physical SHA-256 role = %t, want %t", got, x.want)
			}
			if plan != nil && (len(plan.starts) != 1 || len(plan.writes) != 1 ||
				len(plan.sums) != 1 || len(plan.prints) != 1) {
				t.Fatal("did not retain the actual native owner and its three consumers")
			}
		})
	}
}
