package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

const exampleSectionCopyFeature = "io.Copy (closed strings-backed SectionReader to captured Example stdout)"

type exampleSectionReaderPlan struct {
	copies map[*ast.CallExpr]*ast.SelectorExpr
	seeks  map[*ast.CallExpr]int64
}

func newExampleSectionReaderPlan() exampleSectionReaderPlan {
	return exampleSectionReaderPlan{
		copies: map[*ast.CallExpr]*ast.SelectorExpr{},
		seeks:  map[*ast.CallExpr]int64{},
	}
}

func (c *Compiler) collectExampleSectionReaderCopies() {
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
				if _, ok := c.testExamples[f]; !ok {
					continue
				}
				plan := e.planExampleSectionReaders(d.Body)
				for call, relative := range plan.seeks {
					if c.exampleSectionReaderSeeks == nil {
						c.exampleSectionReaderSeeks = map[*ast.CallExpr]int64{}
					}
					c.exampleSectionReaderSeeks[call] = relative
				}
				for call, sink := range plan.copies {
					if c.exampleSectionReaderCopies == nil {
						c.exampleSectionReaderCopies = map[*ast.CallExpr]bool{}
					}
					if c.exampleStdoutUses == nil {
						c.exampleStdoutUses = map[*ast.Ident]bool{}
					}
					c.exampleSectionReaderCopies[call] = true
					c.exampleStdoutUses[ast.Unparen(sink.X).(*ast.Ident)] = true
				}
			}
		}
	}
}

func (e Emitter) exactExampleSectionReaderInit(call *ast.CallExpr, result types.Type) bool {
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("NewSectionReader") != f ||
		call.Ellipsis.IsValid() || len(call.Args) != 3 || e.readerKind(result) != sectionReader {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && !s.Variadic() && s.TypeParams().Len() == 0 &&
		s.Params().Len() == 3 && s.Results().Len() == 1 &&
		e.readerKind(s.Params().At(0).Type()) == offsetReader &&
		types.Identical(s.Params().At(1).Type(), types.Typ[types.Int64]) &&
		types.Identical(s.Params().At(2).Type(), types.Typ[types.Int64]) &&
		types.Identical(s.Results().At(0).Type(), result)
}

func (e Emitter) planExampleSectionReaders(body *ast.BlockStmt) exampleSectionReaderPlan {
	parents := parentNodes(body)
	lengths := map[*types.Var]int64{}
	out := newExampleSectionReaderPlan()
	for _, stmt := range body.List {
		bind, ok := stmt.(*ast.AssignStmt)
		if !ok || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
			continue
		}
		id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
		init, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
		if id == nil || id.Name == "_" || init == nil {
			continue
		}
		owner, _ := e.p.Info.Defs[id].(*types.Var)
		if owner == nil {
			continue
		}
		if e.readerKind(owner.Type()) == stringReader && e.exactExampleStringReaderInit(init, owner.Type()) {
			if value, exact := workerConstString(e.p, init.Args[0]); exact {
				lengths[owner] = int64(len(value))
			}
			continue
		}
		if !e.exactExampleSectionReaderInit(init, owner.Type()) {
			continue
		}
		from, _ := ast.Unparen(init.Args[0]).(*ast.Ident)
		source, _ := e.p.Info.Uses[from].(*types.Var)
		knownLength, rooted := lengths[source]
		off, knownOff := workerConstInt(e.p, init.Args[1])
		size, knownSize := workerConstInt(e.p, init.Args[2])
		// Admit only known ordinary sections wholly inside the constant
		// backing text. Subtract before comparing to avoid overflow.
		if !rooted || !knownOff || !knownSize || off < 0 || size < 0 || off > knownLength || size > knownLength-off {
			continue
		}
		plan := e.closedExampleSectionReaderUses(body, parents, init, source, owner, size)
		for call, sink := range plan.copies {
			out.copies[call] = sink
		}
		for call, relative := range plan.seeks {
			out.seeks[call] = relative
		}
	}
	return out
}

func (e Emitter) closedExampleSectionReaderUses(
	body *ast.BlockStmt, parents map[ast.Node]ast.Node, init *ast.CallExpr, source, section *types.Var, size int64,
) exampleSectionReaderPlan {
	valid := true
	plan := newExampleSectionReaderPlan()
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id == nil {
			return true
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if v != source && v != section {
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
			if v == source && parent == init && host == init.Args[0] {
				return true
			}
			if v == section {
				sink := e.exactExampleCopyStringReader(parent, host)
				if sink != nil && exampleCopyStringResultSite(parent, parents) {
					plan.copies[parent] = sink
					return true
				}
			}
		case *ast.SelectorExpr:
			sel := e.p.Info.Selections[parent]
			fun := fixtureOuter(parent, parents)
			call, _ := parents[fun].(*ast.CallExpr)
			if sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 &&
				parent.X == host && call != nil && call.Fun == fun && !call.Ellipsis.IsValid() &&
				types.Identical(sel.Recv(), v.Type()) {
				f, _ := sel.Obj().(*types.Func)
				if f != nil && f.Pkg() != nil &&
					(v == source && f.Pkg().Path() == "strings" && (f.Name() == "Read" || f.Name() == "ReadAt") ||
						v == section && f.Pkg().Path() == "io" &&
							(f.Name() == "Read" || f.Name() == "ReadAt" || f.Name() == "Size")) {
					return true
				}
				if v == section {
					if relative, ok := e.closedExampleSectionSeekOffset(call, f, size); ok {
						plan.seeks[call] = relative
						return true
					}
				}
			}
		}
		valid = false
		return false
	})
	if !valid {
		return exampleSectionReaderPlan{}
	}
	return plan
}

func (e Emitter) exampleSectionReaderCopy(n *ast.CallExpr) string {
	if !e.c.exampleSectionReaderCopies[n] {
		return ""
	}
	if !e.example || !e.c.literalNumericProfile() {
		e.reject(n, exampleSectionCopyFeature+" requires the selected Example and stock Go 1.26.3 linux/amd64 v1")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, exampleSectionCopyFeature+" arguments mix calls with potentially trapping operands")
	}
	e.c.usesExampleSectionReaderCopy = true
	e.markStreamIO(streamWriter)
	return "crate::go_io::copy_section_to_captured_example_stdout(" + e.eval(n.Args[1], nil) + ")"
}

// Linux File.ReadFrom falls back to the ordinary Copy loop for this
// SectionReader. The documented test capture is the only lowered sink.
func (c *Compiler) checkExampleSectionReaderCopySources() {
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("io.Copy")))
	for _, pin := range [...]struct{ path, sha string }{
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		{"os/file.go", "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"},
		{"os/zero_copy_linux.go", "6cada0ec33a15bc5be2710cf5404977d774525dc5150071d08f1e05f104c5e61"},
	} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pin.sha {
			fail("stdlib-profile", exampleSectionCopyFeature+" requires pinned Go 1.26.3 "+pin.path)
		}
	}
}

const exampleSectionReaderCopyRuntime = `
#[cfg(test)]
pub(crate) fn copy_section_to_captured_example_stdout(source: SectionReader) -> (i64, GError) {
    let output = Writer::from_fn(|bytes| {
        let n = bytes.len();
        bytes.with_bytes(crate::go_example::append);
        (n, None)
    });
    copy_buffer(output, source.as_reader(), Slice::<u8>::default())
}
`
