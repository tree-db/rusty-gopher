package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const namedTextElementSnapshotFeature = "named byte/rune element text snapshots"

// An unnamed []DefinedByte or []DefinedRune has the existing u8 or i32
// backing representation, but is not identical to []byte or []rune.
func (e Emitter) namedTextElementSnapshotKind(n *ast.CallExpr) types.BasicKind {
	info := e.p.Info
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || !info.Types[n.Fun].IsType() ||
		!types.Identical(info.TypeOf(n), types.Typ[types.String]) {
		return types.Invalid
	}
	id, _ := ast.Unparen(n.Args[0]).(*ast.Ident)
	if id == nil {
		return types.Invalid
	}
	v, _ := info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
		return types.Invalid
	}
	s, ok := types.Unalias(v.Type()).(*types.Slice)
	if !ok {
		return types.Invalid
	}
	named := e.nominalScalar(types.Unalias(s.Elem()))
	if named == nil || named.Obj().Pkg() != e.p.Type {
		return types.Invalid
	}
	basic, _ := named.Underlying().(*types.Basic)
	if basic != nil && (basic.Kind() == types.Uint8 || basic.Kind() == types.Int32) {
		return basic.Kind()
	}
	return types.Invalid
}

// Plan only ordinary production assignments. The named element is not a
// slice-header conversion, and none of its adapter or capacity allowances
// apply. The planned frontend row independently activates the shared
// ordering and dynamic byte-capacity checks even for byte-only programs.
func (c *Compiler) collectNamedTextElementSnapshots() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			src := c.fs.File(file.Pos())
			if src == nil || strings.HasSuffix(src.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					a, ok := n.(*ast.AssignStmt)
					if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
						(a.Tok != token.ASSIGN && a.Tok != token.DEFINE) {
						return true
					}
					if _, ok := ast.Unparen(a.Lhs[0]).(*ast.Ident); !ok {
						return true
					}
					call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
					if !ok {
						return true
					}
					if kind := e.namedTextElementSnapshotKind(call); kind != types.Invalid {
						if c.namedTextElementSnapshots == nil {
							c.namedTextElementSnapshots = map[*ast.CallExpr]types.BasicKind{}
						}
						c.namedTextElementSnapshots[call] = kind
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitNamedTextElementSnapshot(n *ast.CallExpr) string {
	kind := e.namedTextElementSnapshotKind(n)
	if kind == types.Invalid || !e.production() || e.genericName != "" {
		return ""
	}
	if e.c.namedTextElementSnapshots[n] != kind {
		e.reject(n, namedTextElementSnapshotFeature+" requires a separate simple production assignment")
	}
	e.c.usesSlice = true
	if kind == types.Uint8 {
		return "(" + e.eval(n.Args[0], nil) + ").with_values(crate::go_string::Str::new)"
	}
	e.c.usesRuneSliceText = true
	return "crate::go_string::rune_slice_text(" + e.eval(n.Args[0], nil) + ")"
}
