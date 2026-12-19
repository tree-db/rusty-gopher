package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

func TestDirectKeyedRecordOmissions(t *testing.T) {
	const program = `package proof
type plain struct { First string; Tail []byte; Counter int; Last string }
type namedString string
type namedField struct { Word namedString; Counter int }
type aliasedString = string
type aliasField struct { Word aliasedString; Counter int }
type generic[T any] struct { Word string; Other T }
type alias = plain
type accented struct { Résultat string; Zéro int; Mémoire []byte }
type arrayField struct { Word string; Tail [4]byte }
type blankField struct { Word string; _ int; Counter int }
type taggedField struct { Word string ` + "`json:\"word\"`" + `; Counter int }
type embedded struct { plain; Word string }
type nested struct { Word string; Other plain }
type mapField struct { Word string; Tally map[int]int }
type pointerField struct { Word string; Other *int }
func mark(s string) string { return s }
func reversed() plain { return plain{Last: mark("last"), First: mark("first")} }
func partlyFull() plain { return plain{Last:"tail", Tail:nil, First:"head"} }
func directOne() plain { return plain{First:"head"} }
func accent() accented { return accented{Résultat:"head"} }
func noString() plain { return plain{Counter:9, Tail:nil} }
func full() plain { return plain{Counter:9, First:"", Last:"", Tail:nil} }
func empty() plain { return plain{} }
func unkeyed() plain { return plain{"x",nil,0,"y"} }
func aliasCtor() alias { return alias{First:"a"} }
func aliasMember() aliasField { return aliasField{Word:"a"} }
func namedMember() namedField { return namedField{Word:"a"} }
func genericCtor() generic[int] { return generic[int]{Word:"a"} }
func arrays() arrayField { return arrayField{Word:"a"} }
func blank() blankField { return blankField{Word:"a"} }
func tagged() taggedField { return taggedField{Word:"a"} }
func embed() embedded { return embedded{Word:"a"} }
func nestedRecord() nested { return nested{Word:"a"} }
func mapRecord() mapField { return mapField{Word:"a"} }
func pointerRecord() pointerField { return pointerField{Word:"a"} }
func anonymous() struct{Word string; Counter int} { return struct{Word string; Counter int}{Word:"a"} }
func inferred() []plain { return []plain{{First:"a"}} }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "proof.go", program, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	cfg := types.Config{}
	typed, err := cfg.Check("proof", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: info, Type: typed}
	want := map[string][]string{
		"reversed":   {"Tail", "Counter"},
		"partlyFull": {"Counter"},
		"directOne":  {"Tail", "Counter", "Last"},
		"accent":     {"Zéro", "Mémoire"},
	}
	verified := 0
	for _, raw := range file.Decls {
		fn, ok := raw.(*ast.FuncDecl)
		if !ok || fn.Name.Name == "mark" {
			continue
		}
		t.Run(fn.Name.Name, func(t *testing.T) {
			var got []string
			var eligible *ast.CompositeLit
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				rec, ok := info.TypeOf(lit).(*types.Named)
				if !ok {
					return true
				}
				for _, f := range directKeyedRecordOmissions(p, lit, rec) {
					got = append(got, f.Name())
					eligible = lit
				}
				return true
			})
			if !slices.Equal(got, want[fn.Name.Name]) {
				t.Fatalf("omitted fields got=%v want=%v", got, want[fn.Name.Name])
			}
			if eligible != nil {
				verified++
				// The proof relies on the typed field object, not spelling.
				id := eligible.Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident)
				saved := info.Uses[id]
				f := saved.(*types.Var)
				info.Uses[id] = types.NewField(f.Pos(), f.Pkg(), f.Name(), f.Type(), false)
				rec := info.TypeOf(eligible).(*types.Named)
				if directKeyedRecordOmissions(p, eligible, rec) != nil {
					t.Fatal("same spelling but wrong field identity admitted")
				}
				info.Uses[id] = saved
			}
		})
	}
	if verified != 4 {
		t.Fatalf("did not exercise all positives: got %d", verified)
	}
}
