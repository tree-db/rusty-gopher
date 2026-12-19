package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const returnedFormatBytesFeature = "escaping readonly-source formatted byte returns"
const returnedFormatBytesProfile = "direct returned fmt.Sprintf bytes require the pinned no-inline append profile"

// Under the pinned no-inline compiler, this exact direct return is a
// heap-escaping slice copy, never an indexed mutable ref or a stack temp.
// The Sprintf result cannot fold to an AST constant or use the compiler's
// special concatenation conversion. Its already approved formatter supplies
// only the original Go string; the existing stored-byte runtime supplies the
// observed capacity and the zeroed tail.
func (c *Compiler) collectReturnedFormatBytes() {
	// Identify the shape in every profile. Otherwise the ordinary literal
	// copy would silently clamp an escaping slice to len without proving
	// that Go spare capacity is unobservable by all possible callers.
	if c.pkgs["fmt"] != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 ||
					sig.Results().Len() != 1 || !goBytes(sig.Results().At(0).Type()) {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					switch x := node.(type) {
					case *ast.FuncLit:
						return false
					case *ast.ReturnStmt:
						if len(x.Results) != 1 {
							return false
						}
						conversion, ok := ast.Unparen(x.Results[0]).(*ast.CallExpr)
						if !ok || !goBytes(p.Info.TypeOf(conversion)) || !dynamicStringBytes(p.Info, conversion) {
							return false
						}
						format, ok := ast.Unparen(conversion.Args[0]).(*ast.CallExpr)
						if !ok || format.Ellipsis.IsValid() || len(format.Args) == 0 {
							return false
						}
						t := p.Info.Types[format.Args[0]]
						f := c.standardImportedFunc(p, format)
						if t.Value != nil && t.Value.Kind() == constant.String && f != nil &&
							f.Pkg().Path() == "fmt" && f.Pkg().Scope().Lookup("Sprintf") == f {
							if !c.heapNoInline {
								c.bad(conversion.Pos(), "byte-heap-profile", returnedFormatBytesProfile)
							}
							c.requireStringHeapCopy(conversion)
							c.returnedFormatBytes = true
						}
						return false
					}
					return true
				})
			}
		}
	}
}
