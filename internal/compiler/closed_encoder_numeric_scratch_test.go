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

const encoderNumericScratchFixture = `package fixture
import ("io"; "strconv")
type holder struct { w io.Writer; buf [64]byte }
func (h *holder) number(v int, f float64) {
	h.w.Write(strconv.AppendInt(h.buf[:0], int64(v), 10))
	mode := byte('f')
	if f < 0 { mode = 'e' }
	buf := strconv.AppendFloat(h.buf[:0], f, mode, -1, 64)
	if mode == 'e' {
		if n := len(buf); n >= BOUND && buf[n-4] == 'e' && buf[n-3] == '-' && buf[n-2] == '0' {
			buf[n-2] = buf[n-1]
			buf = buf[:n-1]
		}
	}
	h.w.Write(buf)
}
`

// Check typed sites only. A stronger but different safe bound is not the
// admitted exact contour, and a bare writer shape cannot activate Preview.
func TestClosedEncoderNumericScratchTyped(t *testing.T) {
	for _, bound := range []string{"4", "5"} {
		t.Run(bound, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "numeric.go", strings.ReplaceAll(encoderNumericScratchFixture, "BOUND", bound), parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := conf.Check("example.invalid/encoder-numeric", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			holder := pkg.Scope().Lookup("holder").Type().(*types.Named)
			fields := holder.Underlying().(*types.Struct)
			owners := &closedEncoderWriterPlan{owner: holder, writer: fields.Field(0), scratch: fields.Field(1),
				calls: make(map[*ast.CallExpr]encoderWriterCall)}
			var intCall, floatCall *ast.CallExpr
			body := f.Decls[len(f.Decls)-1].(*ast.FuncDecl).Body
			for n := range ast.Preorder(body) {
				call, _ := n.(*ast.CallExpr)
				if call == nil {
					continue
				}
				if exactEncoderForeignFunc(info, call, "strconv", "AppendInt") != nil {
					intCall = call
				}
				if exactEncoderForeignFunc(info, call, "strconv", "AppendFloat") != nil {
					floatCall = call
				}
				if sel, _ := call.Fun.(*ast.SelectorExpr); sel != nil && info.Selections[sel] != nil {
					if field, _ := sel.X.(*ast.SelectorExpr); field != nil && info.Selections[field] != nil &&
						info.Selections[field].Obj() == owners.writer {
						method := info.Selections[sel].Obj().(*types.Func)
						owners.calls[call] = encoderWriterCall{field: field, receiver: field.X, method: method}
					}
				}
			}
			if intCall == nil || floatCall == nil || len(owners.calls) != 2 {
				t.Fatal("typed number fixture lost its binding")
			}
			shape := planClosedEncoderNumericScratch(p, owners, nil)
			proof := planClosedEncoderNumericScratch(p, owners, func(b *ast.BlockStmt, x *ast.CallExpr, win *ast.SliceExpr) bool {
				return b == body && x == floatCall && win == floatCall.Args[0]
			})
			wantBounds := 1
			if bound == "4" {
				wantBounds += 7 // floating input, five index sites, final reslice
			}
			if shape == nil || len(shape.floating) != 0 || proof == nil || len(proof.integer) != 1 ||
				proof.integer[intCall] == nil || (proof.floating[floatCall] != nil) != (bound == "4") ||
				len(proof.bounds) != wantBounds {
				t.Fatalf("numeric binding or bounded cleanup lost: %#v", proof)
			}
			ready := &preparedNativeBigIntProgram{program: &nativeBigIntProgram{}}
			sink := proof.integer[intCall]
			if !ready.includeEncoderDecimalScratch(proof) || ready.program.sinks[sink.call] != sink ||
				ready.program.sinkCallees[sink.call.Fun] != sink || ready.matchesOwnedWriter(nil) ||
				ready.matchesOwnedWriter(&closedEncoderWriterEmission{p: p, owners: owners}) {
				t.Fatal("private operand proof must not authorize partial Writer")
			}
		})
	}
}
