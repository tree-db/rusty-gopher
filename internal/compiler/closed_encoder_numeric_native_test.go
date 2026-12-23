package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNativeConcreteEncoderDecimalScratchTyped(t *testing.T) {
	const src = `package p
import "strconv"
type owner struct { buf [64]byte }
var color []byte
func (*owner) write([]byte, []byte) {}
func (e *owner) direct(v int) {
	e.write(strconv.AppendInt(e.buf[:0], int64(v), 10), color)
}
func (e *owner) computed(v int) {
	e.write(strconv.AppendInt(e.buf[:0], int64(v), 10), []byte("other"))
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "encoder.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := conf.Check("example.invalid/encoder-concrete", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{standardLiteralStrconv: true, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{p: p, c: c}
	for _, raw := range f.Decls {
		d, _ := raw.(*ast.FuncDecl)
		if d == nil || d.Name.Name == "write" {
			continue
		}
		owner := info.Defs[d.Recv.List[0].Names[0]].(*types.Var)
		parents := parentNodes(d.Body)
		outer := d.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
		inner := outer.Args[0].(*ast.CallExpr)
		site := planNativeLocalDecimalScratch(e, inner, owner, parents)
		if d.Name.Name == "computed" {
			if site != nil {
				t.Fatal("a computed trailing byte expression needs its own operand-order proof")
			}
			continue
		}
		if site == nil || site.call != outer || site.value != inner || site.owner != owner || site.writerField != nil {
			t.Fatal("typed direct local scratch provenance missing")
		}
		ready := &preparedNativeBigIntProgram{program: &nativeBigIntProgram{}}
		if !ready.includeNativeLocalDecimalScratch(map[*ast.CallExpr]*nativeBigIntScratchConsumer{inner: site}) ||
			ready.program.sinks[outer] != site || ready.program.sinkCallees[outer.Fun] != site ||
			ready.writerShape != nil {
			t.Fatal("private concrete proof must keep the same native call and not invent an interface Writer")
		}
	}
}

func TestNativeCommandNumbersDoesNotClaimUnownedPanicClosure(t *testing.T) {
	owners, preview := &closedEncoderWriterPlan{}, &encoderPreviewPlan{}
	decimal, exponent := &ast.CallExpr{}, &ast.CallExpr{}
	scratch := &ast.SliceExpr{}
	unprovedBig, fallback := &ast.CallExpr{}, &ast.CallExpr{}
	status := types.NewVar(token.NoPos, nil, "status", types.Typ[types.String])
	proof := &nativeBigIntScratchConsumer{value: decimal, call: &ast.CallExpr{}, owner: status}
	d := &closedEncoderGoPanicDomain{
		owners: owners, preview: preview,
		fallback: fallback, statusSlot: status, terminalABI: true,
		required: map[ast.Node]closedEncoderEdgeKind{
			decimal: encoderEdgeNative, exponent: encoderEdgeNative,
			scratch: encoderEdgeBounds, unprovedBig: encoderEdgeNative,
			fallback: encoderEdgeExplicitDiagnostic,
		},
		confirmed: map[ast.Node]closedEncoderEdgeKind{fallback: encoderEdgeExplicitDiagnostic},
	}
	p := &preparedNativeCommandNumbers{
		native: &preparedNativeBigIntProgram{
			program: &nativeBigIntProgram{sinks: map[*ast.CallExpr]*nativeBigIntScratchConsumer{proof.call: proof}},
			writerShape: owners,
		},
		numbers: &closedEncoderNumericScratch{
			owners: owners,
			integer: map[*ast.CallExpr]*nativeBigIntScratchConsumer{decimal: proof},
			floating: map[*ast.CallExpr]*ast.SliceExpr{exponent: scratch},
			bounds: map[ast.Node]bool{scratch: true},
		},
	}
	q := p.encoderDomainWithNumbers(d)
	if q == nil || q.confirmed[decimal] != encoderEdgeNative || q.confirmed[exponent] != encoderEdgeNative ||
		q.confirmed[scratch] != encoderEdgeBounds || q.confirmed[unprovedBig] != 0 ||
		len(d.confirmed) != 1 || q.complete() {
		t.Fatal("checked decimal families cannot cover an unowned node or mutate the pending Preview proof")
	}
	other := *d
	other.owners = &closedEncoderWriterPlan{}
	if p.encoderDomainWithNumbers(&other) != nil {
		t.Fatal("numeric proof was reused for a different Writer")
	}
}
