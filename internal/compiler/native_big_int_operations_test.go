package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNativeBigIntOriginalOperationShapes(t *testing.T) {
	const source = `package role
import mb "math/big"
type encoder struct { buf [64]byte }
func validDiv(l, r *mb.Int) (*mb.Int,*mb.Int) {
	if r.Sign() == 0 { return nil,nil }
	q,m := new(mb.Int).DivMod(l,r,new(mb.Int))
	return q,m
}
func validRem(l, r *mb.Int) *mb.Int {
	if 0 == r.Sign() { return nil }
	return new(mb.Int).Rem(l,r)
}
func otherGuard(l, r *mb.Int) *mb.Int {
	if l.Sign() == 0 { return nil }
	return new(mb.Int).Rem(l,r)
}
func earlierGuard(l, r *mb.Int) *mb.Int {
	if r.Sign() == 0 { return nil }
	r.SetUint64(7)
	return new(mb.Int).Rem(l,r)
}
func retainedDst(l, r,m *mb.Int) (*mb.Int,*mb.Int) {
	if r.Sign() == 0 { return nil,nil }
	q, rem := new(mb.Int).DivMod(l,r,m)
	return q,rem
}
func (e *encoder) stock(value *mb.Int) []byte { return value.Append(e.buf[:0], 10) }
func (e *encoder) otherBase(value *mb.Int) []byte { return value.Append(e.buf[:0], 16) }
func (e *encoder) otherWindow(value *mb.Int) []byte { return value.Append(e.buf[:1], 10) }
func localByteSlice(input []byte, value *mb.Int) []byte { return value.Append(input[:0], 10) }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "role.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := conf.Check("example.invalid/big-int-native", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	big := testImportObject(p, f.Imports[0]).Imported()
	var accepted int
	for _, stmt := range f.Decls {
		d, _ := stmt.(*ast.FuncDecl)
		if d == nil {
			continue
		}
		if d.Name.Name == "localByteSlice" || d.Recv != nil {
			call := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			plan := planNativeBigIntDecimalAppend(p, big, call)
			if plan != nil {
				if d.Name.Name != "stock" || plan.call != call || plan.window != call.Args[0] {
					t.Fatalf("%s: append touched a different source shape", d.Name.Name)
				}
				accepted++
			} else if d.Name.Name == "stock" {
				t.Fatal("did not prove the original addressable byte array window shape")
			}
			continue
		}
		want := map[string]nativeBigIntOperation{"validDiv": nativeBigIntDivMod, "validRem": nativeBigIntRem}[d.Name.Name]
		for i := range d.Body.List {
			plan := planNativeBigIntFreshDivision(p, big, d.Body, i)
			if plan != nil {
				if i != 1 || want == 0 || plan.op != want {
					t.Fatalf("%s: incorrectly covered an unguarded or aliased operation", d.Name.Name)
				}
				accepted++
			}
		}
	}
	if accepted != 3 {
		t.Fatalf("proved %d sites; expected two guarded fresh arithmetic operations and one array window", accepted)
	}
}
