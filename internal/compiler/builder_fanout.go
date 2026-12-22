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

// Keep the concrete StringWriter only where the complete use graph is
// visible. An erased io.Writer does not establish this optional method.
type builderFanoutPlan struct {
	local    *types.Var
	builders []*types.Var
}

func (c *Compiler) collectBuilderFanouts() {
	if c.pkgs["io"] != nil || c.pkgs["strings"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Body != nil && fn.Recv == nil && fn.Type.TypeParams == nil {
					e.collectBuilderFanout(fn.Body)
				}
			}
		}
	}
}

func (e Emitter) fanoutStockCall(n *ast.CallExpr, pkg, name string) bool {
	f := e.c.standardImportedFunc(e.p, n)
	return f != nil && f.Pkg() != nil && f.Pkg().Path() == pkg && f.Name() == name && f.Pkg().Scope().Lookup(name) == f
}

func builderFanoutIdent(x ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id
}

func (e Emitter) collectBuilderFanout(body *ast.BlockStmt) {
	info := e.p.Info
	zero := map[*types.Var]token.Pos{}
	readers := map[*types.Var]bool{}
	type candidate struct {
		decl *ast.AssignStmt
		ctor *ast.CallExpr
		v    *types.Var
	}
	var candidates []candidate
	for _, stmt := range body.List {
		switch x := stmt.(type) {
		case *ast.DeclStmt:
			decl, ok := x.Decl.(*ast.GenDecl)
			if !ok || decl.Tok != token.VAR {
				continue
			}
			for _, spec := range decl.Specs {
				s := spec.(*ast.ValueSpec)
				if s.Type == nil || len(s.Values) != 0 || !e.stringBuilderValue(info.TypeOf(s.Type)) {
					continue
				}
				for _, id := range s.Names {
					if v, ok := info.Defs[id].(*types.Var); ok && id.Name != "_" {
						zero[v] = s.End()
					}
				}
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				continue
			}
			id := builderFanoutIdent(x.Lhs[0])
			call, ok := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
			if !ok || id == nil || id.Name == "_" || call.Ellipsis.IsValid() {
				continue
			}
			v, ok := info.Defs[id].(*types.Var)
			if !ok {
				continue
			}
			if e.fanoutStockCall(call, "strings", "NewReader") && len(call.Args) == 1 && e.readerKind(v.Type()) == stringReader {
				readers[v] = true
			}
			if e.fanoutStockCall(call, "io", "MultiWriter") && len(call.Args) > 0 && e.readerKind(v.Type()) == streamWriter {
				candidates = append(candidates, candidate{x, call, v})
			}
		}
	}
	if len(candidates) == 0 {
		return
	}

	parent := map[ast.Node]ast.Node{}
	uses := map[*types.Var][]*ast.Ident{}
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if len(stack) != 0 {
			parent[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				uses[v] = append(uses[v], id)
			}
		}
		return true
	})
	outer := func(n ast.Node) ast.Node {
		for {
			if _, ok := parent[n].(*ast.ParenExpr); !ok {
				return parent[n]
			}
			n = parent[n]
		}
	}
	ordinary := func(n ast.Node) bool {
		for ; n != nil; n = parent[n] {
			switch n.(type) {
			case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
				return false
			}
		}
		return true
	}
	method := func(id *ast.Ident, owner readerKind) string {
		sel, ok := outer(id).(*ast.SelectorExpr)
		if !ok || builderFanoutIdent(sel.X) != id {
			return ""
		}
		call, ok := outer(sel).(*ast.CallExpr)
		if !ok || ast.Unparen(call.Fun) != sel || call.Ellipsis.IsValid() || !ordinary(call) {
			return ""
		}
		pick := info.Selections[sel]
		if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
			return ""
		}
		f, ok := pick.Obj().(*types.Func)
		if !ok {
			return ""
		}
		sig := f.Type().(*types.Signature)
		if sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != owner {
			return ""
		}
		if owner == stringReader && f.Name() == "Seek" && !e.exactStringReaderSeek(call, f) {
			return ""
		}
		return f.Name()
	}
	for _, x := range candidates {
		plan := &builderFanoutPlan{local: x.v}
		allowed := map[*ast.Ident]bool{}
		for _, arg := range x.ctor.Args {
			u, ok := ast.Unparen(arg).(*ast.UnaryExpr)
			if !ok || u.Op != token.AND {
				break
			}
			id := builderFanoutIdent(u.X)
			v, ok := info.Uses[id].(*types.Var)
			if !ok || !zero[v].IsValid() || zero[v] >= x.decl.Pos() || e.readerKind(info.TypeOf(u)) != stringBuilder {
				break
			}
			plan.builders = append(plan.builders, v)
			allowed[id] = true
		}
		if len(plan.builders) != len(x.ctor.Args) {
			continue
		}
		valid := true
		for _, v := range plan.builders {
			for _, id := range uses[v] {
				if allowed[id] {
					continue
				}
				switch method(id, stringBuilder) {
				case "String", "Len", "Write", "WriteByte", "WriteString", "WriteRune":
				default:
					valid = false
				}
			}
		}
		if !valid {
			continue
		}
		copies := map[*ast.CallExpr]bool{}
		readerUses := map[*ast.Ident]bool{}
		readerVars := map[*types.Var]bool{}
		for _, id := range uses[x.v] {
			if method(id, streamWriter) == "Write" {
				continue
			}
			call, ok := outer(id).(*ast.CallExpr)
			if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() || builderFanoutIdent(call.Args[0]) != id ||
				!ordinary(call) || !e.fanoutStockCall(call, "io", "Copy") {
				valid = false
				break
			}
			r := builderFanoutIdent(call.Args[1])
			v, ok := info.Uses[r].(*types.Var)
			if !ok || !readers[v] {
				valid = false
				break
			}
			copies[call], readerUses[r], readerVars[v] = true, true, true
		}
		for v := range readerVars {
			for _, id := range uses[v] {
				if readerUses[id] {
					continue
				}
				switch method(id, stringReader) {
				case "Read", "ReadAt", "Seek":
				default:
					valid = false
				}
			}
		}
		if !valid || len(copies) == 0 {
			continue
		}
		if e.c.builderFanoutDecls == nil {
			e.c.builderFanoutDecls = map[*ast.AssignStmt]*builderFanoutPlan{}
			e.c.builderFanoutCopies = map[*ast.CallExpr]*builderFanoutPlan{}
		}
		e.c.builderFanoutDecls[x.decl] = plan
		for call := range copies {
			e.c.builderFanoutCopies[call] = plan
		}
	}
}

func (e Emitter) defineBuilderFanout(n *ast.AssignStmt) string {
	p := e.c.builderFanoutDecls[n]
	if p == nil {
		return ""
	}
	e.c.usesBuilderFanout = true
	e.markStreamIO(stringBuilder)
	e.markStreamIO(stringReader)
	args := make([]string, 0, len(p.builders))
	for _, v := range p.builders {
		args = append(args, e.object(v, v.Name())+".clone()")
	}
	return "let " + e.object(p.local, p.local.Name()) + " = crate::go_io::BuilderFanout::new(vec![" + strings.Join(args, ", ") + "]);\n"
}

func (e Emitter) emitBuilderFanoutCopy(n *ast.CallExpr) string {
	p := e.c.builderFanoutCopies[n]
	if p == nil {
		return ""
	}
	return e.object(p.local, p.local.Name()) + ".copy_from(&(" + e.eval(n.Args[1], nil) + "))"
}

func (c *Compiler) checkBuilderFanoutSources() {
	source := filepath.Dir(filepath.Dir(c.pinnedIOPath("io.MultiWriter")))
	for _, pin := range [...]struct{ path, sha string }{
		{"io/io.go", "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		{"io/multi.go", "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e"},
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		{"strings/builder.go", "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"},
	} {
		b, err := os.ReadFile(filepath.Join(source, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pin.sha {
			fail("stdlib-profile", "io.MultiWriter requires pinned Go 1.26.3 "+pin.path)
		}
	}
}

// Go chooses strings.Reader.WriteTo before optional destination dispatch.
// Its io.WriteString chooses multiWriter.WriteString. Every admitted
// endpoint is the concrete StringBuilder whose append always consumes all
// bytes. Borrow from one retained Str snapshot; neither the shared cursor
// nor any endpoint changes identity, and duplicate destinations stay ordered.
const builderFanoutRuntime = `
#[derive(Clone)]
pub struct BuilderFanout(Rc<Vec<StringBuilder>>);

impl BuilderFanout {
    pub fn new(builders: Vec<StringBuilder>) -> Self {
        Self(Rc::new(builders))
    }

    fn append(&self, bytes: &[u8]) -> WriteResult {
        for out in self.0.iter() {
            out.0.with_mut(|s| s.append_raw(bytes));
        }
        (bytes.len() as i64, None)
    }

    pub fn write(&self, src: Slice<u8>) -> WriteResult {
        src.with_bytes(|bytes| self.append(bytes))
    }

    pub fn copy_from(&self, src: &StringReader) -> WriteResult {
        let (data, start) = src.0.with(|s| (s.data.clone(), s.remaining_offset()));
        let Some(start) = start else { return (0, None); };
        let result = self.append(&data.bytes()[start..]);
        src.0.with_mut(|s| s.pos = data.len() as i64);
        result
    }
}
`
