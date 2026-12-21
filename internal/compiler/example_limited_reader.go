package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
)

const stringLimitReaderFeature = "io.LimitReader (concrete strings.Reader)"
const exampleLimitReaderCopyFeature = "io.Copy (closed LimitedReader to captured Example stdout)"

func (e Emitter) exactStringLimitReader(n *ast.CallExpr, f *types.Func) bool {
	if !e.c.stockRegularReadIO || !e.c.stockStringByte || f == nil || f.Pkg() == nil ||
		f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("LimitReader") != f ||
		n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && !s.Variadic() && s.TypeParams().Len() == 0 &&
		s.Params().Len() == 2 && s.Results().Len() == 1 &&
		e.readerKind(s.Params().At(0).Type()) == streamReader &&
		e.readerKind(s.Results().At(0).Type()) == streamReader &&
		types.Identical(s.Params().At(1).Type(), types.Typ[types.Int64]) &&
		e.readerKind(e.p.Info.TypeOf(n.Args[0])) == stringReader
}

// Capture is restricted to the selected test harness. It is never a process
// stdout writer, an erased ReaderFrom dispatch, or a general LimitedReader
// assertion. The ordinary Copy/CopyBuffer planner remains unchanged.
func (c *Compiler) collectExampleLimitedReaderCopies() {
	if !c.stdoutExampleSelection || !c.stockProcessOS || !c.stockRegularReadIO || !c.stockStringByte ||
		c.pkgs["os"] != nil || c.pkgs["io"] != nil || c.pkgs["strings"] != nil {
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
				if _, ok := c.testExamples[f]; !ok {
					continue
				}
				for call, sink := range e.planExampleLimitedReaderCopies(d.Body) {
					if c.exampleLimitedReaderCopies == nil {
						c.exampleLimitedReaderCopies = map[*ast.CallExpr]bool{}
					}
					if c.exampleStdoutUses == nil {
						c.exampleStdoutUses = map[*ast.Ident]bool{}
					}
					c.exampleLimitedReaderCopies[call] = true
					c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
				}
			}
		}
	}
}

// Admit named objects through their single exact constructors and require
// all retained uses to be synchronous, concrete reads or the proved copy.
func (e Emitter) planExampleLimitedReaderCopies(body *ast.BlockStmt) map[*ast.CallExpr]*ast.SelectorExpr {
	parents := parentNodes(body)
	defs := map[*types.Var]*ast.CallExpr{}
	out := map[*ast.CallExpr]*ast.SelectorExpr{}
	for _, stmt := range body.List {
		bind, ok := stmt.(*ast.AssignStmt)
		if !ok || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
		init, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
		if id == nil || init == nil || id.Name == "_" {
			continue
		}
		dst, _ := e.p.Info.Defs[id].(*types.Var)
		if dst == nil {
			continue
		}
		defs[dst] = init
		if !e.exactStringLimitReader(init, e.c.standardImportedFunc(e.p, init)) {
			continue
		}
		from, _ := ast.Unparen(init.Args[0]).(*ast.Ident)
		src, _ := e.p.Info.Uses[from].(*types.Var)
		created := defs[src]
		if created == nil || created.Pos() >= init.Pos() || !e.exactExampleStringReaderInit(created, src.Type()) {
			continue
		}
		if e.readerKind(dst.Type()) != streamReader {
			continue
		}
		for call, sink := range e.closedExampleLimitReadUses(body, parents, init, src, dst) {
			out[call] = sink
		}
	}
	return out
}

func (e Emitter) closedExampleLimitReadUses(
	body *ast.BlockStmt, parents map[ast.Node]ast.Node, init *ast.CallExpr, src, dst *types.Var,
) map[*ast.CallExpr]*ast.SelectorExpr {
	copies := map[*ast.CallExpr]*ast.SelectorExpr{}
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id == nil {
			return true
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if v != src && v != dst {
			return true
		}
		host := fixtureOuter(id, parents)
		for anc := parents[host]; anc != nil; anc = parents[anc] {
			switch anc.(type) {
			case *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
				valid = false
				return false
			}
		}
		switch parent := parents[host].(type) {
		case *ast.CallExpr:
			if v == src && parent == init && host == init.Args[0] {
				return true
			}
			if v == dst {
				// This shared validator checks the exact Copy signature and
				// captured stdout object; the source is established separately.
				sink := e.exactExampleCopyStringReader(parent, host)
				if sink != nil && exampleCopyStringResultSite(parent, parents) {
					copies[parent] = sink
					return true
				}
			}
		case *ast.SelectorExpr:
			sel := e.p.Info.Selections[parent]
			base := fixtureOuter(parent, parents)
			call, _ := parents[base].(*ast.CallExpr)
			if sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 &&
				parent.X == host && call != nil && call.Fun == base && types.Identical(sel.Recv(), v.Type()) {
				f, _ := sel.Obj().(*types.Func)
				if f != nil && f.Pkg() != nil &&
					(v == src && f.Pkg().Path() == "strings" && (f.Name() == "Read" || f.Name() == "ReadAt") ||
						v == dst && f.Pkg().Path() == "io" && f.Name() == "Read") {
					return true
				}
			}
		}
		valid = false
		return false
	})
	if !valid {
		return nil
	}
	return copies
}

func (e Emitter) exampleLimitedReaderCopyCall(n *ast.CallExpr) string {
	if !e.c.exampleLimitedReaderCopies[n] {
		return ""
	}
	if !e.example || !e.c.literalNumericProfile() {
		e.reject(n, exampleLimitReaderCopyFeature+" requires the selected Example and stock Go 1.26.3 linux/amd64 v1")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, exampleLimitReaderCopyFeature+" arguments mix calls with potentially trapping operands")
	}
	e.markStreamIO(streamReader)
	return "crate::go_io::copy_limited_to_captured_example_stdout(" + e.eval(n.Args[1], nil) + ")"
}

func (c *Compiler) appendStringLimitReader(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesStringLimitReader {
		return rt, provided
	}
	source, err := os.ReadFile(c.pinnedIOPath("io.LimitReader"))
	if err != nil || !isPinnedIOSource(source) {
		fail("stdlib-profile", "io.LimitReader requires pinned Go 1.26.3 io/io.go")
	}
	rt = append(rt, stringLimitReaderRuntime...)
	provided = append(provided, stringLimitReaderFeature)
	if len(c.exampleLimitedReaderCopies) != 0 {
		rt = append(rt, exampleLimitReaderCopyRuntime...)
		provided = append(provided, exampleLimitReaderCopyFeature)
	}
	return rt, provided
}

const stringLimitReaderRuntime = `
// LimitedReader holds its own quota while sharing the original reader cursor.
// The window is a two-index reslice, so it retains the caller's original cap.
pub fn limit_string_reader(source: Reader, n: i64) -> Reader {
    let remaining = std::cell::Cell::new(n);
    Reader::from_fn(move |mut buf| {
        let count = remaining.get();
        if count <= 0 {
            return (0, eof());
        }
        if buf.len() > count {
            buf = buf.view(None, Some(count as usize), None);
        }
        let (n, err) = source.read(buf);
        remaining.set(remaining.get().wrapping_sub(n));
        (n, err)
    })
}
`

const exampleLimitReaderCopyRuntime = `
// Stock Linux File.ReadFrom falls back to buffered reads for this bounded
// in-memory source. Only its emitted bytes and live cursor are observable;
// no user Reader/Writer can observe the internal chunk size.
#[cfg(test)]
pub(crate) fn copy_limited_to_captured_example_stdout(source: Reader) -> (i64, GError) {
    let buf = Slice::make(1024, None);
    let mut copied = 0i64;
    loop {
        let (n, err) = source.read(buf.clone());
        if n > 0 {
            buf.view(None, Some(n as usize), None).with_bytes(crate::go_example::append);
            copied += n;
        }
        if err.is_some() {
            return (copied, if is_eof(&err) { None } else { err });
        }
    }
}
`
