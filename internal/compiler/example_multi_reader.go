package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const exampleMultiReaderFeature = "io.MultiReader and io.Copy (closed local strings.Reader inputs to captured Example stdout)"

type exampleMultiReaderPlan struct {
	local   *types.Var
	sources []*types.Var
}

func (c *Compiler) collectExampleMultiReaders() {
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
				if _, ok := c.testExamples[f]; ok {
					e.planExampleMultiReaders(d.Body)
				}
			}
		}
	}
}

func (e Emitter) exactExampleMultiReaderInit(n *ast.CallExpr, result types.Type) bool {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("MultiReader") != f ||
		n.Ellipsis.IsValid() || len(n.Args) > 64 || e.readerKind(result) != streamReader {
		return false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != 1 || s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), result) {
		return false
	}
	arg, _ := types.Unalias(s.Params().At(0).Type()).(*types.Slice)
	return arg != nil && e.readerKind(arg.Elem()) == streamReader
}

// Keep the actual concrete WriterTo only when the entire local use graph
// is known. Constructor inputs retain identity and order, including repeats.
func (e Emitter) planExampleMultiReaders(body *ast.BlockStmt) {
	parents := parentNodes(body)
	created := map[*types.Var]bool{}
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
		owner, _ := e.p.Info.Defs[id].(*types.Var)
		if owner == nil {
			continue
		}
		if e.readerKind(owner.Type()) == stringReader && e.exactExampleStringReaderInit(init, owner.Type()) {
			created[owner] = true
			continue
		}
		if !e.exactExampleMultiReaderInit(init, owner.Type()) {
			continue
		}
		plan := &exampleMultiReaderPlan{local: owner}
		components := map[*types.Var]bool{}
		captures := map[*ast.Ident]bool{}
		for _, a := range init.Args {
			source, _ := ast.Unparen(a).(*ast.Ident)
			v, _ := e.p.Info.Uses[source].(*types.Var)
			if v == nil || !created[v] {
				break
			}
			plan.sources = append(plan.sources, v)
			components[v] = true
			captures[source] = true
		}
		if len(plan.sources) != len(init.Args) {
			continue
		}
		copies := e.closedExampleMultiReaderUses(body, parents, owner, components, captures)
		if len(copies) == 0 {
			continue
		}
		if e.c.exampleMultiReaderDecls == nil {
			e.c.exampleMultiReaderDecls = map[*ast.AssignStmt]*exampleMultiReaderPlan{}
			e.c.exampleMultiReaderCopies = map[*ast.CallExpr]bool{}
		}
		if e.c.exampleStdoutUses == nil {
			e.c.exampleStdoutUses = map[*ast.Ident]bool{}
		}
		e.c.exampleMultiReaderDecls[bind] = plan
		for call, sink := range copies {
			e.c.exampleMultiReaderCopies[call] = true
			e.c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
		}
	}
}

func (e Emitter) closedExampleMultiReaderUses(
	body *ast.BlockStmt, parents map[ast.Node]ast.Node, local *types.Var,
	components map[*types.Var]bool, captures map[*ast.Ident]bool,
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
		owner, _ := e.p.Info.Uses[id].(*types.Var)
		if owner != local && !components[owner] {
			return true
		}
		// Only the exact constructor identifiers are allowed as uses of
		// component readers as values. No cross-composite or opaque alias.
		if captures[id] {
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
		switch x := parents[host].(type) {
		case *ast.CallExpr:
			if owner == local {
				sink := e.exactExampleCopyStringReader(x, host)
				if sink != nil && exampleCopyStringResultSite(x, parents) {
					copies[x] = sink
					return true
				}
			}
		case *ast.SelectorExpr:
			if e.directExampleMultiReaderRead(x, host, parents, owner, owner == local) {
				return true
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

func (e Emitter) directExampleMultiReaderRead(
	sel *ast.SelectorExpr, host ast.Node, parents map[ast.Node]ast.Node, owner *types.Var, composite bool,
) bool {
	pick := e.p.Info.Selections[sel]
	fun := fixtureOuter(sel, parents)
	call, _ := parents[fun].(*ast.CallExpr)
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 || sel.X != host ||
		call == nil || call.Fun != fun || call.Ellipsis.IsValid() || !types.Identical(pick.Recv(), owner.Type()) {
		return false
	}
	f, _ := pick.Obj().(*types.Func)
	if f == nil || f.Pkg() == nil {
		return false
	}
	if composite {
		return f.Pkg().Path() == "io" && f.Name() == "Read" && len(call.Args) == 1
	}
	return f.Pkg().Path() == "strings" &&
		(f.Name() == "Read" && len(call.Args) == 1 || f.Name() == "ReadAt" && len(call.Args) == 2)
}

func (e Emitter) defineExampleMultiReader(n *ast.AssignStmt) string {
	p := e.c.exampleMultiReaderDecls[n]
	if p == nil {
		return ""
	}
	if !e.example || !e.c.literalNumericProfile() {
		e.reject(n, exampleMultiReaderFeature+" requires the selected Example and stock Go 1.26.3 linux/amd64 v1")
	}
	e.c.usesExampleMultiReader = true
	e.markStreamIO(stringReader)
	sources := make([]string, 0, len(p.sources))
	for _, v := range p.sources {
		sources = append(sources, e.object(v, v.Name())+".clone()")
	}
	return "let " + e.object(p.local, p.local.Name()) +
		" = crate::go_io::MultiStringReader::new(vec![" + strings.Join(sources, ", ") + "]);\n"
}

func (e Emitter) exampleMultiReaderCopy(n *ast.CallExpr) string {
	if !e.c.exampleMultiReaderCopies[n] {
		return ""
	}
	if !e.example || !e.c.literalNumericProfile() {
		e.reject(n, exampleMultiReaderFeature+" requires the selected Example and stock Go 1.26.3 linux/amd64 v1")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, exampleMultiReaderFeature+" arguments mix calls with potentially trapping operands")
	}
	return "(" + e.eval(n.Args[1], nil) + ").write_to_captured_example_stdout()"
}

func (c *Compiler) checkExampleMultiReaderSources() {
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("io.MultiReader")))
	for _, pin := range [...]struct{ path, sha string }{
		{"io/io.go", "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		{"io/multi.go", "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e"},
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
	} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pin.sha {
			fail("stdlib-profile", "io.MultiReader requires pinned Go 1.26.3 "+pin.path)
		}
	}
}

// Only test-capture can be written from this retained WriterTo. Hold no
// deque borrow across a component read and release exhausted entries.
const exampleMultiReaderRuntime = `
#[cfg(test)]
#[derive(Clone)]
pub(crate) struct MultiStringReader(Rc<std::cell::RefCell<std::collections::VecDeque<StringReader>>>);

#[cfg(test)]
impl MultiStringReader {
    pub(crate) fn new(sources: Vec<StringReader>) -> Self {
        Self(Rc::new(std::cell::RefCell::new(sources.into())))
    }

    fn first(&self) -> Option<StringReader> {
        self.0.borrow().front().cloned()
    }

    pub(crate) fn read(&self, buf: Slice<u8>) -> ReadResult {
        while let Some(source) = self.first() {
            let (n, err) = source.read(buf.clone());
            let end = is_eof(&err);
            if end {
                self.0.borrow_mut().pop_front();
            }
            if n > 0 || !end {
                return (n, if end && !self.0.borrow().is_empty() { None } else { err });
            }
        }
        (0, eof())
    }

    pub(crate) fn write_to_captured_example_stdout(&self) -> (i64, GError) {
        let mut written = 0i64;
        while let Some(source) = self.first() {
            // Go's outer MultiReader and each string component take the
            // source WriterTo path. The proved capture consumes all bytes.
            written = written.wrapping_add(source.copy_to_captured_example_stdout());
            self.0.borrow_mut().pop_front();
        }
        (written, None)
    }
}
`
