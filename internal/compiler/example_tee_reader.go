package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
)

const exampleTeeReaderFeature = "io.TeeReader (closed strings-backed reader to captured Example stdout)"

func (c *Compiler) collectExampleTeeReaders() {
	if !c.stdoutExampleSelection || !c.stockProcessOS || !c.stockRegularReadIO || !c.stockStringByte ||
		c.pkgs["io"] != nil || c.pkgs["os"] != nil || c.pkgs["strings"] != nil {
		return
	}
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
				if _, selected := c.testExamples[f]; !selected {
					continue
				}
				for call, sink := range e.planExampleTeeReaders(d.Body) {
					if c.exampleTeeReaders == nil {
						c.exampleTeeReaders = map[*ast.CallExpr]bool{}
					}
					if c.exampleStdoutUses == nil {
						c.exampleStdoutUses = map[*ast.Ident]bool{}
					}
					c.exampleTeeReaders[call] = true
					c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
				}
			}
		}
	}
}

// Match a unique direct rebind of a block-local, stock Reader whose only
// initial value is a fresh concrete strings.Reader over one fixed string.
// It may already have been read. The adapter will capture the current
// reader handle, not reconstruct that source or reset its cursor.
func (e Emitter) planExampleTeeReaders(body *ast.BlockStmt) map[*ast.CallExpr]*ast.SelectorExpr {
	parents := parentNodes(body)
	owned := map[*types.Var]bool{}
	plans := map[*ast.CallExpr]*ast.SelectorExpr{}
	for _, stmt := range body.List {
		switch x := stmt.(type) {
		case *ast.DeclStmt:
			decl, _ := x.Decl.(*ast.GenDecl)
			if decl == nil || decl.Tok != token.VAR || len(decl.Specs) != 1 {
				continue
			}
			spec := decl.Specs[0].(*ast.ValueSpec)
			if len(spec.Names) != 1 || len(spec.Values) != 1 {
				continue
			}
			v, _ := e.p.Info.Defs[spec.Names[0]].(*types.Var)
			init, _ := ast.Unparen(spec.Values[0]).(*ast.CallExpr)
			if v == nil || init == nil || e.readerKind(v.Type()) != streamReader ||
				e.readerKind(e.p.Info.TypeOf(init)) != stringReader ||
				!e.exactExampleStringReaderInit(init, e.p.Info.TypeOf(init)) {
				continue
			}
			if _, constant := workerConstString(e.p, init.Args[0]); constant {
				owned[v] = true
			}
		case *ast.AssignStmt:
			if x.Tok != token.ASSIGN || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				continue
			}
			left, _ := ast.Unparen(x.Lhs[0]).(*ast.Ident)
			v, _ := e.p.Info.Uses[left].(*types.Var)
			if !owned[v] {
				continue
			}
			call, _ := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
			if call == nil || !e.exactExampleTeeReaderCall(call, v.Type()) {
				continue
			}
			right, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
			if e.p.Info.Uses[right] != v {
				continue
			}
			sink := e.exactExampleStdout(call.Args[1])
			if sink != nil && e.closedExampleTeeReaderUses(body, parents, v, x, call) {
				plans[call] = sink
			}
		}
	}
	return plans
}

func (e Emitter) exactExampleTeeReaderCall(call *ast.CallExpr, receiver types.Type) bool {
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("TeeReader") != f ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && !s.Variadic() && s.TypeParams().Len() == 0 &&
		s.Params().Len() == 2 && s.Results().Len() == 1 &&
		e.readerKind(s.Params().At(0).Type()) == streamReader &&
		e.readerKind(s.Params().At(1).Type()) == streamWriter &&
		types.Identical(s.Params().At(0).Type(), receiver) &&
		types.Identical(s.Results().At(0).Type(), receiver)
}

func (e Emitter) closedExampleTeeReaderUses(
	body *ast.BlockStmt, parents map[ast.Node]ast.Node, owner *types.Var,
	assign *ast.AssignStmt, tee *ast.CallExpr,
) bool {
	closed := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !closed {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id == nil || e.p.Info.Uses[id] != owner {
			return true
		}
		host := fixtureOuter(id, parents)
		for anc := parents[host]; anc != nil; anc = parents[anc] {
			switch anc.(type) {
			case *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
				closed = false
				return false
			}
		}
		switch parent := parents[host].(type) {
		case *ast.AssignStmt:
			if parent == assign && host == assign.Lhs[0] {
				return true
			}
		case *ast.CallExpr:
			if parent == tee && host == tee.Args[0] {
				return true
			}
			if len(parent.Args) != 0 && parent.Args[0] == host && !parent.Ellipsis.IsValid() {
				fn := e.c.standardImportedFunc(e.p, parent)
				if fn != nil && fn.Pkg().Path() == "io" && fn.Pkg().Scope().Lookup(fn.Name()) == fn &&
					(fn.Name() == "ReadAll" || fn.Name() == "ReadFull") {
					return true
				}
			}
		case *ast.SelectorExpr:
			sel := e.p.Info.Selections[parent]
			fun := fixtureOuter(parent, parents)
			read, _ := parents[fun].(*ast.CallExpr)
			if sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 && parent.X == host &&
				read != nil && read.Fun == fun && len(read.Args) == 1 && !read.Ellipsis.IsValid() &&
				types.Identical(sel.Recv(), owner.Type()) {
				if fn, ok := sel.Obj().(*types.Func); ok && fn.Pkg() != nil &&
					fn.Pkg().Path() == "io" && fn.Name() == "Read" {
					return true
				}
			}
		}
		closed = false
		return false
	})
	return closed
}

func (e Emitter) emitExampleTeeReader(call *ast.CallExpr) string {
	if !e.c.exampleTeeReaders[call] || !e.example || !e.c.literalNumericProfile() {
		e.reject(call, exampleTeeReaderFeature+" requires a selected stock Go 1.26.3 Example with a closed local Reader rebind")
	}
	e.checkSiblingTrapOrder(call.Args, exampleTeeReaderFeature+" arguments mix calls with potentially trapping operands")
	e.c.usesReaderIO, e.c.usesExampleTeeReader = true, true
	return "crate::go_io::tee_to_captured_example_stdout(" + e.eval(call.Args[0], nil) + ")"
}

func (c *Compiler) appendExampleTeeReader(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesExampleTeeReader {
		return rt, provided
	}
	source, err := os.ReadFile(c.pinnedIOPath("io.TeeReader"))
	if err != nil || !isPinnedIOSource(source) {
		fail("stdlib-profile", exampleTeeReaderFeature+" requires pinned Go 1.26.3 io/io.go")
	}
	return append(rt, exampleTeeReaderRuntime...), append(provided, exampleTeeReaderFeature)
}

const exampleTeeReaderRuntime = `
#[cfg(test)]
pub(crate) fn tee_to_captured_example_stdout(source: Reader) -> Reader {
    Reader::from_fn(move |buf| {
        // The closed source satisfies Read's count contract; the redirected
        // Example capture writes all bytes synchronously and cannot fail.
        let (n, err) = source.read(buf.clone());
        if n > 0 {
            buf.view(None, Some(n as usize), None).with_bytes(crate::go_example::append);
        }
        (n, err)
    })
}
`
