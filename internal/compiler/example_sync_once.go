package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const (
	exampleOnceMaxWorkers = 16
	exampleOnceMaxGroups  = 8
	exampleOnceMaxPrint   = 8192
)

// A group owns a fresh, unbuffered Boolean rendezvous. Its one launch site
// is admitted only with the paired, identical count of receives. Worker
// bodies do one typed Once.Do followed by exactly one completion send.
type exampleOnceGroup struct {
	cell   int
	count  int
	launch *ast.GoStmt
	print  string
}

type exampleOncePlan struct {
	cells   int
	groups  []exampleOnceGroup
	syncIDs []*ast.Ident
}

func (q *exampleOncePlan) containsLaunch(g *ast.GoStmt) bool {
	if q != nil {
		for _, b := range q.groups {
			if b.launch == g {
				return true
			}
		}
	}
	return false
}

func (c *Compiler) collectExampleOncePlans() {
	if !c.stdoutExampleSelection || !c.stockSync || !c.standardFmtErrors ||
		c.pkgs["sync"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest == "" {
			continue
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				x, ok := d.(*ast.FuncDecl)
				if !ok || x.Body == nil {
					continue
				}
				obj, _ := p.Info.Defs[x.Name].(*types.Func)
				if _, selected := c.testExamples[obj]; !selected {
					continue
				}
				if plan := c.proveExampleOnce(p, x.Body); plan != nil {
					if c.exampleOncePlans == nil {
						c.exampleOncePlans = map[*types.Func]*exampleOncePlan{}
						c.exampleOnceFiles = map[*ast.File]bool{}
					}
					c.exampleOncePlans[obj] = plan
					c.exampleOnceFiles[f] = true
				}
			}
		}
	}
}

func exampleOnceCell(p *Package, s ast.Stmt) (*types.Var, *ast.Ident) {
	v := atomVar(p, s, "sync", "Once")
	if v == nil {
		return nil, nil
	}
	g := s.(*ast.DeclStmt).Decl.(*ast.GenDecl)
	spec := g.Specs[0].(*ast.ValueSpec)
	ref, ok := ast.Unparen(spec.Type).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	id, _ := ast.Unparen(ref.X).(*ast.Ident)
	pkg, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "sync" ||
		p.Info.Uses[ref.Sel] != pkg.Imported().Scope().Lookup("Once") ||
		p.Info.Uses[ref.Sel] != types.Unalias(v.Type()).(*types.Named).Obj() {
		return nil, nil
	}
	return v, id
}

func exampleOnceBinding(p *Package, s ast.Stmt) (*types.Var, ast.Expr) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	v := workerDef(p, a.Lhs[0])
	if v == nil {
		return nil, nil
	}
	return v, ast.Unparen(a.Rhs[0])
}

func exampleOnceVoid(t types.Type) bool {
	s, ok := t.(*types.Signature)
	return ok && s.Recv() == nil && !s.Variadic() && s.Params().Len() == 0 && s.Results().Len() == 0
}

func (c *Compiler) exampleOncePrint(p *Package, x *ast.FuncLit) (string, bool) {
	if !exampleOnceVoid(p.Info.TypeOf(x)) || x.Body == nil || len(x.Body.List) == 0 || len(x.Body.List) > 8 {
		return "", false
	}
	var output strings.Builder
	for _, s := range x.Body.List {
		call := atomCall(s)
		if !workerStockCall(c, p, call, "fmt", "Println") || len(call.Args) > 8 {
			return "", false
		}
		for i, arg := range call.Args {
			value, ok := workerConstString(p, arg)
			if !ok || len(value) > exampleOnceMaxPrint-output.Len() {
				return "", false
			}
			if i != 0 {
				output.WriteByte(' ')
			}
			output.WriteString(value)
		}
		output.WriteByte('\n')
		if output.Len() > exampleOnceMaxPrint {
			return "", false
		}
	}
	return output.String(), true
}

func exampleOnceNewDone(p *Package, v *types.Var, n *ast.CallExpr) bool {
	t, ok := v.Type().(*types.Chan)
	if !ok || t.Dir() != types.SendRecv || !types.Identical(t.Elem(), types.Typ[types.Bool]) ||
		n.Ellipsis.IsValid() || len(n.Args) != 1 || workerUse(p, n.Fun) != types.Universe.Lookup("make") {
		return false
	}
	first := p.Info.Types[ast.Unparen(n.Args[0])]
	return first.IsType() && types.Identical(first.Type, t) && types.Identical(p.Info.TypeOf(n), t)
}

// These loops have no externally visible counter. All uses inside the two
// bodies are exhaustively matched below, so neither counter can be captured.
func exampleOnceLoop(p *Package, s ast.Stmt) (int, *ast.BlockStmt) {
	if n, body := atomLoop(p, s, exampleOnceMaxWorkers); body != nil && n > 0 {
		return int(n), body
	}
	r, ok := s.(*ast.ForStmt)
	if !ok {
		return 0, nil
	}
	v, x := exampleOnceBinding(p, r.Init)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return 0, nil
	}
	begin, exact := workerConstInt(p, x)
	if !exact || begin != 0 {
		return 0, nil
	}
	b, ok := ast.Unparen(r.Cond).(*ast.BinaryExpr)
	up, increment := r.Post.(*ast.IncDecStmt)
	if !ok || b.Op != token.LSS || workerUse(p, b.X) != v ||
		!increment || up.Tok != token.INC || workerUse(p, up.X) != v {
		return 0, nil
	}
	count, exact := workerConstInt(p, b.Y)
	if !exact || count < 1 || count > exampleOnceMaxWorkers {
		return 0, nil
	}
	return int(count), r.Body
}

func exampleOnceWorker(p *Package, launch *ast.BlockStmt, count int, done *types.Var,
	cells map[*types.Var]int, callbacks map[*types.Var]string) (exampleOnceGroup, bool) {
	if launch == nil || len(launch.List) != 1 {
		return exampleOnceGroup{}, false
	}
	g, ok := launch.List[0].(*ast.GoStmt)
	if !ok || g.Call.Ellipsis.IsValid() || len(g.Call.Args) != 0 {
		return exampleOnceGroup{}, false
	}
	fn, ok := ast.Unparen(g.Call.Fun).(*ast.FuncLit)
	if !ok || !exampleOnceVoid(p.Info.TypeOf(fn)) || fn.Body == nil || len(fn.Body.List) != 2 {
		return exampleOnceGroup{}, false
	}
	call := atomCall(fn.Body.List[0])
	if call == nil {
		return exampleOnceGroup{}, false
	}
	method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return exampleOnceGroup{}, false
	}
	owner, _ := workerUse(p, method.X).(*types.Var)
	cell, owned := cells[owner]
	if !owned || !atomMethod(p, call, owner, "Do", 1) {
		return exampleOnceGroup{}, false
	}
	sig := p.Info.Selections[method].Obj().Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
		!exampleOnceVoid(sig.Params().At(0).Type()) {
		return exampleOnceGroup{}, false
	}
	callback, _ := workerUse(p, call.Args[0]).(*types.Var)
	output, known := callbacks[callback]
	send, sends := fn.Body.List[1].(*ast.SendStmt)
	if !known || !sends || workerUse(p, send.Chan) != done ||
		workerUse(p, send.Value) != types.Universe.Lookup("true") {
		return exampleOnceGroup{}, false
	}
	return exampleOnceGroup{cell: cell, count: count, launch: g, print: output}, true
}

func exampleOnceDrain(p *Package, body *ast.BlockStmt, done *types.Var) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}
	s, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	r, ok := ast.Unparen(s.X).(*ast.UnaryExpr)
	return ok && r.Op == token.ARROW && workerUse(p, r.X) == done
}

// Seal the complete function before the caller records any import or
// goroutine admission. Only zero-value, uncopied stdlib cells; immutable
// callback bindings with constant stdout; and isolated completed groups.
func (c *Compiler) proveExampleOnce(p *Package, body *ast.BlockStmt) *exampleOncePlan {
	cells := map[*types.Var]int{}
	callbacks := map[*types.Var]string{}
	q := &exampleOncePlan{}
	for i := 0; i < len(body.List); i++ {
		s := body.List[i]
		if v, id := exampleOnceCell(p, s); v != nil {
			if len(cells) == exampleOnceMaxGroups {
				return nil
			}
			cells[v] = len(cells)
			q.syncIDs = append(q.syncIDs, id)
			continue
		}
		v, rhs := exampleOnceBinding(p, s)
		switch n := rhs.(type) {
		case *ast.FuncLit:
			out, ok := c.exampleOncePrint(p, n)
			if !ok || len(callbacks) == exampleOnceMaxGroups {
				return nil
			}
			callbacks[v] = out
		case *ast.CallExpr:
			if i+2 >= len(body.List) || len(q.groups) == exampleOnceMaxGroups || !exampleOnceNewDone(p, v, n) {
				return nil
			}
			waiters, launch := exampleOnceLoop(p, body.List[i+1])
			drains, receive := exampleOnceLoop(p, body.List[i+2])
			group, ok := exampleOnceWorker(p, launch, waiters, v, cells, callbacks)
			if !ok || waiters != drains || !exampleOnceDrain(p, receive, v) {
				return nil
			}
			q.groups = append(q.groups, group)
			i += 2
		default:
			return nil
		}
	}
	if len(q.groups) == 0 {
		return nil
	}
	q.cells = len(cells)
	return q
}

func (e Emitter) exampleOnceSyncImport(f *ast.File, im *ast.ImportSpec) bool {
	if !e.c.exampleOnceFiles[f] {
		return false
	}
	o := testImportObject(e.p, im)
	if o == nil || o.Imported().Path() != "sync" {
		return false
	}
	admitted := map[*ast.Ident]bool{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		obj, _ := e.p.Info.Defs[fn.Name].(*types.Func)
		if q := e.c.exampleOncePlans[obj]; q != nil {
			for _, id := range q.syncIDs {
				if e.p.Info.Uses[id] == o {
					admitted[id] = true
				}
			}
		}
	}
	if len(admitted) == 0 {
		return false
	}
	complete := true
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && e.p.Info.Uses[id] == o && !admitted[id] {
			complete = false
		}
		return complete
	})
	return complete
}

// An untouched external example file can retain unrelated private doc
// scaffolding after root selection. An unread local empty record has no
// initializer or observable mutation. Preserve its zero declaration using
// the existing private Rust global representation; never omit the Go file.
func (e Emitter) unusedZeroExampleRecord(v *types.Var, s *ast.ValueSpec) bool {
	if !e.test || e.p.ForTest == "" || len(e.c.exampleOnceFiles) == 0 || v.Exported() ||
		len(s.Values) != 0 || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() {
		return false
	}
	t, ok := types.Unalias(v.Type()).(*types.Named)
	if !ok || t.Obj().Pkg() != e.p.Type {
		return false
	}
	r, ok := t.Underlying().(*types.Struct)
	if !ok || r.NumFields() != 0 {
		return false
	}
	inProvedFile := false
	for _, f := range e.p.Files {
		if e.c.exampleOnceFiles[f] && f.Pos() <= s.Pos() && s.End() <= f.End() {
			inProvedFile = true
		}
		unused := true
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && e.p.Info.Uses[id] == v {
				unused = false
			}
			return unused
		})
		if !unused {
			return false
		}
	}
	// Keep non-AST variable references outside this admission.
	for _, p := range e.c.pkgs {
		if len(p.CgoFiles)+len(p.SFiles)+len(p.SysoFiles)+len(p.CFiles)+len(p.CXXFiles)+
			len(p.MFiles)+len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles) != 0 {
			return false
		}
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") && !strings.HasPrefix(comment.Text, "//go:build ") {
						return false
					}
				}
			}
		}
	}
	return inProvedFile
}

func (q *exampleOncePlan) rust() string {
	var b strings.Builder
	b.WriteString("let _g_once_out = std::sync::Mutex::new(Vec::<u8>::new());\n")
	for i := 0; i < q.cells; i++ {
		fmt.Fprintf(&b, "let _g_once_%d = std::sync::Once::new();\n", i)
	}
	for _, group := range q.groups {
		b.WriteString("std::thread::scope(|scope| {\n")
		b.WriteString("let (_g_done_tx, _g_done_rx) = std::sync::mpsc::sync_channel::<bool>(0);\n")
		b.WriteString("let _g_once_buf = &_g_once_out;\n")
		fmt.Fprintf(&b, "let _g_once_cell = &_g_once_%d;\n", group.cell)
		fmt.Fprintf(&b, "for _ in 0..%d {\n", group.count)
		b.WriteString("let _g_done_tx = _g_done_tx.clone();\n")
		b.WriteString("scope.spawn(move || {\n_g_once_cell.call_once(|| {\n")
		fmt.Fprintf(&b, "_g_once_buf.lock().unwrap_or_else(|e| e.into_inner()).extend_from_slice(%s);\n", rustByteLiteral(group.print))
		b.WriteString("});\nlet _ = _g_done_tx.send(true);\n});\n}\n")
		fmt.Fprintf(&b, "for _ in 0..%d { let _ = _g_done_rx.recv(); }\n", group.count)
		b.WriteString("});\n")
	}
	// The Example harness capture is thread-local. Only its original
	// thread transfers the actual worker output, after every scope joins.
	b.WriteString("let _g_once_bytes = _g_once_out.into_inner().unwrap_or_else(|e| e.into_inner());\n")
	b.WriteString("crate::go_example::append(&_g_once_bytes);\n")
	return b.String()
}
