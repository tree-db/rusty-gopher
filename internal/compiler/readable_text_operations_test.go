package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

const readableTextUnitSource = `package main
import ("fmt"; text "unicode/utf8")
func printText(s string) {
	fmt.Println("byte count:", len(s))
	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i])
	}
	fmt.Println("runes:", text.RuneCountInString(s))
	for index, runeValue := range s {
		fmt.Printf("%#U starts at %d\n", runeValue, index)
	}
	for index, width := 0, 0; index < len(s); index += width {
		runeValue, size := text.DecodeRuneInString(s[index:])
		fmt.Printf("%#U starts at %d\n", runeValue, index)
		width = size
	}
}
func main() { printText("a雪") }
`

func TestReadableTextUsesExistingExactStockPaths(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "text_strides.go", readableTextUnitSource, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
	}
	conf := types.Config{Importer: importer.Default()}
	files := []*ast.File{f}
	tp, err := conf.Check("example.invalid/text-strides", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: tp, Info: info, Files: files, GoPackage: GoPackage{ImportPath: tp.Path(), Name: tp.Name()}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{tp.Path(): p}, standardFmtErrors: true, hasStandardAuditUTF8: true}
	plan := c.planReadableTextOperations(p, f)
	if len(plan.calls) != 5 || !plan.imports[f.Imports[1]] {
		t.Fatalf("missing exact fmt/UTF-8 proof: calls=%d import=%v", len(plan.calls), plan.imports[f.Imports[1]])
	}
	var offsets, suffixes, ranges int
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpr:
			if readableTextIndex(p, n) {
				offsets++
			}
		case *ast.SliceExpr:
			if readableTextSlice(p, n) {
				suffixes++
			}
		case *ast.RangeStmt:
			if readableTextRange(p, n) {
				ranges++
			}
		}
		return true
	})
	if offsets != 1 || suffixes != 1 || ranges != 1 {
		t.Fatal("not the expected byte, suffix, and rune range shapes")
	}
	// A synthetic retained use is a compile-time ledger test, not another
	// input program and not an unsupported translation or execution.
	unknown := ast.NewIdent("untrackedText")
	info.Uses[unknown] = info.Defs[f.Imports[1].Name]
	if c.planReadableTextOperations(p, f).imports[f.Imports[1]] {
		t.Fatal("untracked use must not admit the import")
	}
	delete(info.Uses, unknown)
	c.hasStandardAuditUTF8 = false
	if c.planReadableTextOperations(p, f).imports[f.Imports[1]] {
		t.Fatal("an unverified standard origin must not admit the import")
	}
}
