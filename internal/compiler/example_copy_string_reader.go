package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const exampleCopyStringReaderFeature = "io.Copy (strings.Reader WriterTo to captured Example stdout)"

// In Go, Copy tests source WriterTo before destination ReaderFrom.
// Here the only admitted source runtime identity is a non-rebound local
// created by strings.NewReader, and the only sink is the selected Example's
// redirected stdout. Neither endpoint is an arbitrary I/O interface.
func (c *Compiler) collectExampleCopyStringReaders() {
	if !c.stdoutExampleSelection || !c.stockProcessOS || !c.stockRegularReadIO || !c.stockStringByte ||
		c.pkgs["os"] != nil || c.pkgs["io"] != nil || c.pkgs["strings"] != nil {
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
				for call, sink := range e.planExampleCopyStringReaders(d.Body) {
					if c.exampleCopyStringReaders == nil {
						c.exampleCopyStringReaders = map[*ast.CallExpr]bool{}
					}
					if c.exampleStdoutUses == nil {
						c.exampleStdoutUses = map[*ast.Ident]bool{}
					}
					c.exampleCopyStringReaders[call] = true
					c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
					if !first.IsValid() || call.Pos() < first {
						first = call.Pos()
					}
				}
			}
		}
	}
	if first.IsValid() && !c.literalNumericProfile() {
		c.bad(first, "stdlib-profile", exampleCopyStringReaderFeature+" requires stock Go 1.26.3 linux/amd64 v1")
	}
}

// Look through identifiers rather than guessing a concrete dynamic type
// from io.Reader. Reject a substitution, an alias/escape, method value, or
// any use in deferred, asynchronous or nested code.
func (e Emitter) planExampleCopyStringReaders(body *ast.BlockStmt) map[*ast.CallExpr]*ast.SelectorExpr {
	parents := parentNodes(body)
	scratch := e.planExampleCopyBufferScratch(body, parents)
	out := map[*ast.CallExpr]*ast.SelectorExpr{}
	for _, s := range body.List {
		bind, ok := s.(*ast.AssignStmt)
		if !ok || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
		init, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
		if id == nil || id.Name == "_" || init == nil {
			continue
		}
		owner, _ := e.p.Info.Defs[id].(*types.Var)
		if owner == nil || e.readerKind(owner.Type()) != stringReader || !e.exactExampleStringReaderInit(init, owner.Type()) {
			continue
		}
		valid := true
		var copies = map[*ast.CallExpr]*ast.SelectorExpr{}
		ast.Inspect(body, func(n ast.Node) bool {
			if !valid {
				return false
			}
			use, ok := n.(*ast.Ident)
			if !ok || e.p.Info.Uses[use] != owner {
				return true
			}
			host := fixtureOuter(use, parents)
			for anc := parents[host]; anc != nil; anc = parents[anc] {
				switch anc.(type) {
				case *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
					valid = false
					return false
				}
			}
			switch enclosing := parents[host].(type) {
			case *ast.CallExpr:
				sink := e.exactExampleCopyStringReader(enclosing, host)
				if sink == nil && len(enclosing.Args) == 3 {
					buf, _ := ast.Unparen(enclosing.Args[2]).(*ast.Ident)
					if buf != nil {
						v, _ := e.p.Info.Uses[buf].(*types.Var)
						if scratch[v] > 0 {
							sink = e.exactExampleCapturedCopy(enclosing, host, "CopyBuffer", 3)
						}
					}
				}
				if sink != nil && exampleCopyStringResultSite(enclosing, parents) {
					copies[enclosing] = sink
					return true
				}
			case *ast.SelectorExpr:
				sel := e.p.Info.Selections[enclosing]
				base := fixtureOuter(enclosing, parents)
				call, _ := parents[base].(*ast.CallExpr)
				if sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 &&
					enclosing.X == host && call != nil && call.Fun == base &&
					types.Identical(sel.Recv(), owner.Type()) {
					fn, _ := sel.Obj().(*types.Func)
					if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "strings" &&
						(fn.Name() == "Read" || fn.Name() == "ReadAt" || e.exactStringReaderSeek(call, fn)) {
						return true
					}
				}
			}
			valid = false
			return false
		})
		if valid {
			for call, sink := range copies {
				out[call] = sink
			}
		}
	}
	return out
}

func (e Emitter) exactExampleStringReaderInit(n *ast.CallExpr, want types.Type) bool {
	fn := e.c.standardImportedFunc(e.p, n)
	if fn == nil || fn.Pkg().Path() != "strings" || fn.Pkg().Scope().Lookup("NewReader") != fn ||
		n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return false
	}
	sig := fn.Type().(*types.Signature)
	return sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
		types.Identical(sig.Results().At(0).Type(), want)
}

func (e Emitter) exactExampleCopyStringReader(n *ast.CallExpr, arg ast.Node) *ast.SelectorExpr {
	return e.exactExampleCapturedCopy(n, arg, "Copy", 2)
}

func (e Emitter) exactExampleCapturedCopy(n *ast.CallExpr, arg ast.Node, name string, arity int) *ast.SelectorExpr {
	fn := e.c.standardImportedFunc(e.p, n)
	if fn == nil || fn.Pkg().Path() != "io" || fn.Pkg().Scope().Lookup(name) != fn ||
		n.Ellipsis.IsValid() || len(n.Args) != arity || n.Args[1] != arg {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != arity || sig.Results().Len() != 2 ||
		e.readerKind(sig.Params().At(0).Type()) != streamWriter ||
		e.readerKind(sig.Params().At(1).Type()) != streamReader ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) ||
		!goError(sig.Results().At(1).Type()) {
		return nil
	}
	if arity == 3 && !types.Identical(sig.Params().At(2).Type(), types.NewSlice(types.Typ[types.Byte])) {
		return nil
	}
	return e.exactExampleStdout(n.Args[0])
}

// No overlapping operands that could reorder the output around an address
// or another call. A Go if-initializer is just a normal assignment here.
func exampleCopyStringResultSite(n *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	host := fixtureOuter(n, parents)
	switch s := parents[host].(type) {
	case *ast.ExprStmt:
		return s.X == host
	case *ast.AssignStmt:
		if (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) || len(s.Rhs) != 1 || s.Rhs[0] != host || len(s.Lhs) != 2 {
			return false
		}
		for _, target := range s.Lhs {
			if _, ok := ast.Unparen(target).(*ast.Ident); !ok {
				return false
			}
		}
		return true
	}
	return false
}

func (e Emitter) exampleCopyStringReaderCall(n *ast.CallExpr) string {
	if !e.c.exampleCopyStringReaders[n] {
		return ""
	}
	feature := exampleCopyStringReaderFeature
	if len(n.Args) == 3 {
		feature = exampleCopyBufferWriterToFeature
	}
	if !e.example {
		e.reject(n, feature+" requires the selected Example body")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, feature+" arguments mix calls with potentially trapping operands")
	}
	e.markStreamIO(stringReader)
	if len(n.Args) == 3 {
		// The typed scratch proof establishes the pre-dispatch nonempty
		// check already. Evaluate the header once, but WriterTo never
		// consumes its backing store.
		return "{ let _g_example_copy_source = " + e.eval(n.Args[1], nil) +
			"; let _g_example_copy_buffer = " + e.eval(n.Args[2], nil) +
			"; let _g_copied = _g_example_copy_source.copy_to_captured_example_stdout(); " +
			"let _g_example_copy_error: " + e.errorType() + " = None; (_g_copied, _g_example_copy_error) }"
	}
	return "{ let _g_copied = (" + e.eval(n.Args[1], nil) + ").copy_to_captured_example_stdout(); " +
		"let _g_example_copy_error: " + e.errorType() + " = None; (_g_copied, _g_example_copy_error) }"
}

// Only the capture is called under this private borrow, never Go callbacks
// or general Writers. The admitted Read, ReadAt and Seek cannot observe prevRune.
const exampleCopyStringReaderRuntime = `
impl StringReader {
    #[cfg(test)]
    pub(crate) fn copy_to_captured_example_stdout(&self) -> i64 {
        self.0.with_mut(|state| {
            let remaining = state.remaining();
            if remaining.is_empty() {
                return 0;
            }
            crate::go_example::append(remaining);
            let n = remaining.len() as i64;
            state.pos += n;
            n
        })
    }
}
`
