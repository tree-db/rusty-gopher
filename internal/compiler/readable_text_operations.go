package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type readableTextOperations struct {
	imports map[*ast.ImportSpec]bool
	calls   map[*ast.CallExpr]bool
}

func readableTextString(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

func readableTextInteger(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() != types.Uintptr && b.Info()&types.IsInteger != 0
}

// The ordinary emitter continues to perform exact byte indexing and
// slicing, range decoding, operand-order checks and Go bounds behavior.
func readableTextIndex(p *Package, n *ast.IndexExpr) bool {
	return readableTextString(p.Info.TypeOf(n.X)) && readableTextInteger(p.Info.TypeOf(n.Index))
}

func readableTextSlice(p *Package, n *ast.SliceExpr) bool {
	return !n.Slice3 && readableTextString(p.Info.TypeOf(n.X)) &&
		(n.Low == nil || readableTextInteger(p.Info.TypeOf(n.Low))) &&
		(n.High == nil || readableTextInteger(p.Info.TypeOf(n.High)))
}

func readableTextRange(p *Package, n *ast.RangeStmt) bool {
	if !readableTextString(p.Info.TypeOf(n.X)) || n.Key != nil && n.Tok != token.DEFINE {
		return false
	}
	for _, binding := range []ast.Expr{n.Key, n.Value} {
		if binding != nil {
			if _, ok := binding.(*ast.Ident); !ok {
				return false
			}
		}
	}
	return true
}

func (c *Compiler) readableStockUTF8Call(p *Package, n *ast.CallExpr) bool {
	if !c.hasStandardAuditUTF8 || c.pkgs["unicode/utf8"] != nil || len(n.Args) != 1 || n.Ellipsis.IsValid() ||
		!readableTextString(p.Info.TypeOf(n.Args[0])) {
		return false
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "unicode/utf8" || f != f.Pkg().Scope().Lookup(f.Name()) {
		return false
	}
	switch f.Name() {
	case "DecodeRuneInString":
		return (Emitter{c: c, p: p}).stringCursorFor(f) == decodeRuneFromString
	case "RuneCountInString":
		sig := f.Type().(*types.Signature)
		return sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 && sig.Params().Len() == 1 &&
			types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) && sig.Results().Len() == 1 &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])
	default:
		return false
	}
}

// Admit only physical production uses that existing opaque standard
// lowerings own. The fmt formatter is unchanged: it still checks its
// format conversions and argument evaluation order before emission.
func (c *Compiler) planReadableTextOperations(p *Package, f *ast.File) readableTextOperations {
	if p.Info == nil || p.ForTest != "" || c.testOnly[p.ImportPath] {
		return readableTextOperations{}
	}
	physical := c.fs.File(f.Pos())
	if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
		return readableTextOperations{}
	}
	out := readableTextOperations{imports: map[*ast.ImportSpec]bool{}, calls: map[*ast.CallExpr]bool{}}
	textAliases := map[*ast.Ident]bool{}
	e := Emitter{c: c, p: p}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if _, closure := node.(*ast.FuncLit); closure {
				return false
			}
			if stmt, ok := node.(*ast.ExprStmt); ok && p.Name == "main" && c.standardFmtErrors {
				if n, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && len(n.Args) > 0 &&
					!n.Ellipsis.IsValid() && p.Info.Types[n.Args[0]].Value != nil && e.nativePrintfBinding(n) {
					scalar := true
					for _, a := range n.Args[1:] {
						scalar = scalar && (readableTextString(p.Info.TypeOf(a)) || readableTextInteger(p.Info.TypeOf(a)))
					}
					out.calls[n] = scalar
				}
			}
			n, ok := node.(*ast.CallExpr)
			if !ok || !c.readableStockUTF8Call(p, n) {
				return true
			}
			sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
				out.calls[n], textAliases[id] = true, true
			}
			return true
		})
	}
	for _, im := range f.Imports {
		if c.readableImportPath(im) != "unicode/utf8" {
			continue
		}
		var pkg *types.PkgName
		if im.Name == nil {
			pkg, _ = p.Info.Implicits[im].(*types.PkgName)
		} else {
			pkg, _ = p.Info.Defs[im.Name].(*types.PkgName)
		}
		if pkg == nil || pkg.Name() == "_" || pkg.Name() == "." {
			continue
		}
		active, complete := false, true
		for id, used := range p.Info.Uses {
			if used != pkg {
				continue
			}
			active, complete = true, complete && textAliases[id]
		}
		if active && complete {
			out.imports[im] = true
		}
	}
	return out
}
