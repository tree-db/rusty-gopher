package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const exampleWriteStringFeature = "io.WriteString (captured Example stdout)"

// The Go Example harness replaces os.Stdout by a drained capture pipe.
// This plan targets that sink only, not the os.File value or process stdout.
// It does not run Reader/Writer dispatch or remove a supported error arm.
func (c *Compiler) collectExampleWriteStrings() {
	if !c.stdoutExampleSelection || !c.stockProcessOS || !c.stockRegularReadIO ||
		c.pkgs["os"] != nil || c.pkgs["io"] != nil {
		return
	}
	var first token.Pos
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if _, ok := c.testExamples[f]; !ok {
					continue
				}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
						return false
					case *ast.CallExpr:
						sink := e.exactExampleWriteString(x)
						if sink == nil {
							break
						}
						if c.exampleWriteStrings == nil {
							c.exampleWriteStrings = map[*ast.CallExpr]bool{}
						}
						if c.exampleStdoutUses == nil {
							c.exampleStdoutUses = map[*ast.Ident]bool{}
						}
						c.exampleWriteStrings[x] = true
						c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
						if !first.IsValid() || x.Pos() < first {
							first = x.Pos()
						}
					}
					return true
				})
			}
		}
	}
	if first.IsValid() && !c.literalNumericProfile() {
		c.bad(first, "stdlib-profile", exampleWriteStringFeature+" requires stock Go 1.26.3 linux/amd64 v1")
	}
}

func (e Emitter) exactExampleWriteString(n *ast.CallExpr) *ast.SelectorExpr {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("WriteString") != f ||
		n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 2 || s.Results().Len() != 2 ||
		e.readerKind(s.Params().At(0).Type()) != streamWriter ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) ||
		!goError(s.Results().At(1).Type()) {
		return nil
	}
	return e.exactExampleStdout(n.Args[0])
}

func (e Emitter) exampleWriteStringCall(n *ast.CallExpr) string {
	if !e.c.exampleWriteStrings[n] {
		return ""
	}
	if !e.example {
		e.reject(n, exampleWriteStringFeature+" requires the selected Example body")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, exampleWriteStringFeature+" arguments mix calls with potentially trapping operands")
	}
	// The source string is evaluated once. The existing test sink
	// records raw bytes without inserting a newline or formatting.
	// For that capture only, the complete write returns (len(s), nil).
	return "{ let _g_example_write_string = " + e.eval(n.Args[1], types.Typ[types.String]) +
		"; crate::go_example::append(_g_example_write_string.bytes()); " +
		"let _g_example_write_error: " + e.errorType() + " = None; " +
		"(_g_example_write_string.bytes().len() as i64, _g_example_write_error) }"
}
