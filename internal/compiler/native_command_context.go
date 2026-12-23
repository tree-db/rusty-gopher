package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// This role is only for a closed command. The same source's public API
// may accept custom contexts when it is used as a library; that profile
// must not reuse this command proof.
type nativeCommandContextPlan struct {
	compiler *Compiler
	goRoot   string
	provider *types.Package
	typ      *types.Named
	imports  map[*ast.ImportSpec]nativeContextImport
	bg       map[*ast.CallExpr]*Package
	err      map[*ast.CallExpr]*Package
	done     map[*ast.CallExpr]*Package
	eq       map[*ast.BinaryExpr]*Package
	receive  map[*ast.UnaryExpr]*Package
	selects  map[*ast.SelectStmt]nativeContextSelect
	param    map[*types.Var]bool
	funcs    map[*types.Func][]nativeContextParameter
	fields   map[*types.Var]*types.Named
	records  map[*types.TypeName]*types.Named
	values   map[ast.Expr]bool
	fnUses   map[*ast.Ident]bool
	flow     map[*types.Var][]*types.Var // nil is the exact stock Background call
	built    map[*types.Var]bool
}

type nativeContextImport struct {
	p    *Package
	f    *ast.File
	bind *types.PkgName
}

type nativeContextParameter struct {
	at       int
	variable *types.Var
}

type nativeContextSelect struct {
	p      *Package
	recv   ast.Expr
	active []ast.Stmt
	idle   []ast.Stmt
}

func (q *nativeCommandContextPlan) kind(t types.Type) bool {
	return q != nil && q.typ != nil && t != nil && types.Identical(t, q.typ)
}

func (q *nativeCommandContextPlan) ownsImport(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	if q == nil || c == nil || q.compiler != c || q.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		p == nil || p.Info == nil || im == nil {
		return false
	}
	row, ok := q.imports[im]
	return ok && row.p == p && row.f == f && row.bind == checkedInitImport(p, im)
}

func (q *nativeCommandContextPlan) discoverImports(c *Compiler, order []*Package) bool {
	for _, p := range order {
		if p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" ||
			c.testOnly[p.ImportPath] || len(p.Files) != len(p.GoFiles) {
			return false
		}
		for at, f := range p.Files {
			if f == nil {
				return false
			}
			for _, im := range f.Imports {
				b := checkedInitImport(p, im)
				if b == nil || b.Imported() == nil || b.Imported().Path() != "context" {
					continue
				}
				if b.Pkg() != p.Type || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") ||
					!c.explicitInitSelectedFile(p, at, f) || q.provider != nil && q.provider != b.Imported() {
					return false
				}
				q.provider = b.Imported()
				ct, _ := q.provider.Scope().Lookup("Context").(*types.TypeName)
				if ct == nil || ct.IsAlias() {
					return false
				}
				q.typ, _ = ct.Type().(*types.Named)
				if q.typ == nil {
					return false
				}
				if _, ok := q.typ.Underlying().(*types.Interface); !ok {
					return false
				}
				q.imports[im] = nativeContextImport{p, f, b}
			}
		}
	}
	return len(q.imports) != 0
}

func (q *nativeCommandContextPlan) discoverDecls(p *Package, f *ast.File) bool {
	for _, raw := range f.Decls {
		switch d := raw.(type) {
		case *ast.FuncDecl:
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig := fn.Type().(*types.Signature)
			for i := 0; i < sig.Results().Len(); i++ {
				if q.kind(sig.Results().At(i).Type()) {
					return false // no context-bearing result can escape a closed relay
				}
			}
			for i := 0; i < sig.Params().Len(); i++ {
				v := sig.Params().At(i)
				if q.kind(v.Type()) {
					if d.Body == nil || d.Name.Name == "init" || d.Type.TypeParams != nil || sig.RecvTypeParams().Len() != 0 ||
						i == sig.Params().Len()-1 && sig.Variadic() {
						return false
					}
					q.param[v] = true
					q.funcs[fn] = append(q.funcs[fn], nativeContextParameter{i, v})
				}
			}
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, raw := range d.Specs {
				ts := raw.(*ast.TypeSpec)
				obj, _ := p.Info.Defs[ts.Name].(*types.TypeName)
				if obj == nil || obj.IsAlias() || ts.TypeParams != nil {
					continue
				}
				rt, _ := obj.Type().(*types.Named)
				if rt == nil {
					continue
				}
				st, _ := rt.Underlying().(*types.Struct)
				if st == nil {
					continue
				}
				for i := 0; i < st.NumFields(); i++ {
					f := st.Field(i)
					if q.kind(f.Type()) {
						if f.Embedded() || f.Name() == "_" || st.Tag(i) != "" || obj.Pkg() != p.Type {
							return false
						}
						q.fields[f], q.records[obj] = rt, rt
					}
				}
			}
		}
	}
	return true
}

func (q *nativeCommandContextPlan) discoverQualifiers(p *Package, f *ast.File, parents map[ast.Node]ast.Node) bool {
	aliases := map[*types.PkgName]bool{}
	for _, im := range f.Imports {
		row := q.imports[im]
		if row.bind != nil {
			aliases[row.bind] = true
		}
	}
	left := map[*types.PkgName]int{}
	for id, obj := range p.Info.Uses {
		name, _ := obj.(*types.PkgName)
		if aliases[name] {
			left[name]++
			if parents[id] == nil {
				return false
			}
		}
	}
	for n := range ast.Preorder(f) {
		id, _ := n.(*ast.Ident)
		if id == nil {
			continue
		}
		b, _ := p.Info.Uses[id].(*types.PkgName)
		if !aliases[b] {
			continue
		}
		left[b]--
		s, _ := localContextPosition(id, parents).(*ast.SelectorExpr)
		if s == nil || ast.Unparen(s.X) != id || p.Info.Selections[s] != nil {
			return false
		}
		obj := p.Info.Uses[s.Sel]
		if obj == nil || obj != q.provider.Scope().Lookup(obj.Name()) {
			return false
		}
		switch obj {
		case q.typ.Obj():
			fd, _ := localContextPosition(s, parents).(*ast.Field)
			if fd == nil || len(fd.Names) == 0 || ast.Unparen(fd.Type) != s || fd.Tag != nil {
				return false
			}
			for _, n := range fd.Names {
				v, _ := p.Info.Defs[n].(*types.Var)
				if !q.param[v] && q.fields[v] == nil {
					return false
				}
			}
		case q.provider.Scope().Lookup("Background"):
			call, _ := localContextPosition(s, parents).(*ast.CallExpr)
			if call == nil || ast.Unparen(call.Fun) != s || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
				!q.kind(p.Info.TypeOf(call)) {
				return false
			}
			q.bg[call] = p
		default:
			return false
		}
	}
	for b, n := range left {
		if n != 0 || !aliases[b] {
			return false
		}
	}
	for b := range aliases {
		if _, used := left[b]; !used {
			return false
		}
	}
	return true
}

// nil is the Background source, not a Go nil context value. No literal
// nil, cast, closure result, or untyped interface becomes a context seed.
func (q *nativeCommandContextPlan) value(p *Package, raw ast.Expr) (*types.Var, bool) {
	x := ast.Unparen(raw)
	if x == nil || !q.kind(p.Info.TypeOf(x)) {
		return nil, false
	}
	var v *types.Var
	switch x := x.(type) {
	case *ast.Ident:
		v, _ = p.Info.Uses[x].(*types.Var)
		if !q.param[v] {
			return nil, false
		}
	case *ast.SelectorExpr:
		s := p.Info.Selections[x]
		if s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 {
			return nil, false
		}
		v, _ = s.Obj().(*types.Var)
		owner := q.fields[v]
		if owner == nil || !types.Identical(s.Recv(), types.NewPointer(owner)) {
			return nil, false
		}
	case *ast.CallExpr:
		if q.bg[x] != p {
			return nil, false
		}
	default:
		return nil, false
	}
	q.values[x] = true
	return v, true
}

func nativeContextDirect(p *Package, call *ast.CallExpr) (*types.Func, *ast.Ident) {
	switch s := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ := p.Info.Uses[s].(*types.Func)
		return fn, s
	case *ast.SelectorExpr:
		if pick := p.Info.Selections[s]; pick != nil && (pick.Kind() != types.MethodVal || len(pick.Index()) != 1) {
			return nil, nil
		}
		fn, _ := p.Info.Uses[s.Sel].(*types.Func)
		return fn, s.Sel
	}
	return nil, nil
}

func (q *nativeCommandContextPlan) method(p *Package, call *ast.CallExpr, name string) ast.Expr {
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	sel := p.Info.Selections[s]
	want, path, _ := types.LookupFieldOrMethod(q.typ, false, q.provider, name)
	if want == nil || len(path) != 1 || sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 ||
		!q.kind(sel.Recv()) || sel.Obj() != want {
		return nil
	}
	return s.X
}

// At most one receive and one default. Their bodies remain original, and
// no Go break/continue/goto can cross a Rust if's changed control boundary.
func (q *nativeCommandContextPlan) selectReady(p *Package, s *ast.SelectStmt) bool {
	if s.Body == nil || len(s.Body.List) != 2 {
		return false
	}
	var active, idle *ast.CommClause
	var recv *ast.UnaryExpr
	var invocation *ast.CallExpr
	var base ast.Expr
	for _, raw := range s.Body.List {
		clause, _ := raw.(*ast.CommClause)
		if clause == nil {
			return false
		}
		if clause.Comm == nil && idle == nil {
			idle = clause
		} else {
			expr, _ := clause.Comm.(*ast.ExprStmt)
			if active != nil || expr == nil {
				return false
			}
			recv, _ = ast.Unparen(expr.X).(*ast.UnaryExpr)
			if recv == nil || recv.Op != token.ARROW {
				return false
			}
			call, _ := ast.Unparen(recv.X).(*ast.CallExpr)
			if call == nil {
				return false
			}
			base = q.method(p, call, "Done")
			if _, ok := q.value(p, base); base == nil || !ok {
				return false
			}
			active, invocation = clause, call
		}
		for _, stmt := range clause.Body {
			for n := range ast.Preorder(stmt) {
				if _, branch := n.(*ast.BranchStmt); branch {
					return false
				}
			}
		}
	}
	if active == nil || idle == nil {
		return false
	}
	q.selects[s] = nativeContextSelect{p, base, active.Body, idle.Body}
	q.receive[recv], q.done[invocation] = p, p
	return true
}

func (q *nativeCommandContextPlan) collectUses(p *Package, f *ast.File, parents map[ast.Node]ast.Node) bool {
	for node := range ast.Preorder(f) {
		switch n := node.(type) {
		case *ast.CallExpr:
			fn, id := nativeContextDirect(p, n)
			if params := q.funcs[fn]; len(params) != 0 {
				for _, param := range params {
					if param.at >= len(n.Args) {
						return false
					}
					from, ok := q.value(p, n.Args[param.at])
					if !ok {
						return false
					}
					q.flow[param.variable] = append(q.flow[param.variable], from)
				}
				q.fnUses[id] = true
			} else if sig, _ := p.Info.TypeOf(n.Fun).(*types.Signature); sig != nil {
				// Even an imported or interface-invoked method cannot feed
				// an unaccounted Context argument into the selected graph.
				for i := 0; i < sig.Params().Len(); i++ {
					if q.kind(sig.Params().At(i).Type()) {
						return false
					}
				}
			}
			if base := q.method(p, n, "Err"); base != nil {
				if _, ok := q.value(p, base); !ok {
					return false
				}
				q.err[n] = p
			}
		case *ast.BinaryExpr:
			if !q.kind(p.Info.TypeOf(n.X)) && !q.kind(p.Info.TypeOf(n.Y)) {
				continue
			}
			if n.Op != token.EQL && n.Op != token.NEQ {
				return false
			}
			left, lok := q.value(p, n.X)
			right, rok := q.value(p, n.Y)
			if !lok || !rok || left != nil && right != nil {
				return false
			}
			q.eq[n] = p
		case *ast.SelectStmt:
			// Only this context form can be claimed. A separate native
			// role must prove any other receive or select in the graph.
			q.selectReady(p, n)
		case *ast.CompositeLit:
			t, _ := p.Info.TypeOf(n).(*types.Named)
			if t == nil || q.records[t.Obj()] != t {
				continue
			}
			addr, _ := localContextPosition(n, parents).(*ast.UnaryExpr)
			if addr == nil || addr.Op != token.AND {
				return false
			}
			seen := make(map[*types.Var]bool)
			for _, raw := range n.Elts {
				kv, ok := raw.(*ast.KeyValueExpr)
				if !ok {
					return false
				}
				key, _ := kv.Key.(*ast.Ident)
				slot, _ := p.Info.Uses[key].(*types.Var)
				if q.fields[slot] != t {
					continue
				}
				from, ok := q.value(p, kv.Value)
				if !ok || seen[slot] {
					return false
				}
				q.flow[slot], seen[slot], q.built[slot] = append(q.flow[slot], from), true, true
			}
			for slot, t2 := range q.fields {
				if t2 == t && !seen[slot] {
					return false
				}
			}
		}
	}
	return true
}

// Every recognized type/value identity is used only at the inspected
// boundaries. Untracked func values, alias/default holder construction and
// foreign methods cannot smuggle another context into the command.
func (q *nativeCommandContextPlan) accountUses(p *Package, f *ast.File, parents map[ast.Node]ast.Node) bool {
	for n := range ast.Preorder(f) {
		if call, ok := n.(*ast.CallExpr); ok && q.method(p, call, "Done") != nil && q.done[call] != p {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			switch obj := p.Info.Uses[id].(type) {
			case *types.Func:
				if len(q.funcs[obj]) != 0 && !q.fnUses[id] {
					return false
				}
			case *types.TypeName:
				if q.records[obj] != nil {
					switch x := localContextPosition(id, parents).(type) {
					case *ast.StarExpr:
						if !p.Info.Types[x].IsType() {
							return false
						}
					case *ast.CompositeLit:
						if ast.Unparen(x.Type) != id {
							return false
						}
					default:
						return false
					}
				}
			}
			if p.Info.Defs[id] != nil {
				continue
			}
			if sel, _ := parents[id].(*ast.SelectorExpr); sel != nil && sel.Sel == id {
				continue
			}
			if kv, _ := parents[id].(*ast.KeyValueExpr); kv != nil && kv.Key == id {
				continue
			}
		}
		if x, ok := n.(ast.Expr); ok && q.kind(p.Info.TypeOf(x)) && !p.Info.Types[x].IsType() {
			if !q.values[ast.Unparen(x)] {
				return false
			}
			inBody := false
			for at := parents[x]; at != nil; at = parents[at] {
				switch d := at.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					return false
				case *ast.FuncDecl:
					inBody = d.Body != nil && d.Name.Name != "init" &&
						x.Pos() > d.Body.Lbrace && x.End() <= d.Body.Rbrace
				}
			}
			if !inBody {
				return false
			}
		}
	}
	return true
}

func (q *nativeCommandContextPlan) closeValueFlow() bool {
	known := map[*types.Var]bool{nil: true}
	for changed := true; changed; {
		changed = false
		for to, from := range q.flow {
			if known[to] {
				continue
			}
			for _, src := range from {
				if known[src] {
					known[to], changed = true, true
					break
				}
			}
		}
	}
	for v := range q.param {
		if !known[v] {
			return false
		}
	}
	for v := range q.fields {
		if !known[v] || !q.built[v] {
			return false
		}
	}
	return true
}

func (c *Compiler) prepareNativeCommandContext(command *Package, order []*Package, tests string) *nativeCommandContextPlan {
	if c == nil || command == nil || command.Name != "main" || command.Type == nil || !c.stockSignalContext ||
		c.pkgs["context"] != nil || c.localContext != nil || c.closedPackageInit != nil || tests != "omit" ||
		c.heapProfileName != heapMode || c.heapClasses == "" ||
		!filepath.IsAbs(c.heapGoRoot) || c.stdlibCallAudit != nil || c.rustLayout != nil ||
		len(order) == 0 || order[len(order)-1] != command || len(order) != len(c.pkgs) {
		return nil
	}
	q := newNativeCommandContextPlan(c, c.heapGoRoot)
	if !q.discoverImports(c, order) {
		return nil
	}
	seen := map[*Package]bool{}
	parents := map[*ast.File]map[ast.Node]ast.Node{}
	for _, p := range order {
		if seen[p] || c.selectedInitPackage(p.Type) != p {
			return nil
		}
		seen[p] = true
		for _, f := range p.Files {
			if !q.discoverDecls(p, f) {
				return nil
			}
			parents[f] = parentNodes(f)
		}
	}
	for _, p := range order {
		for _, f := range p.Files {
			if !q.discoverQualifiers(p, f, parents[f]) {
				return nil
			}
		}
	}
	for _, p := range order {
		for _, f := range p.Files {
			if !q.collectUses(p, f, parents[f]) || !q.accountUses(p, f, parents[f]) {
				return nil
			}
		}
	}
	if len(q.bg) == 0 || len(q.selects) == 0 || !q.closeValueFlow() || !pinnedNativeContextProvider(c.heapGoRoot) {
		return nil
	}
	return q
}

func newNativeCommandContextPlan(c *Compiler, goRoot string) *nativeCommandContextPlan {
	return &nativeCommandContextPlan{
		compiler: c, goRoot: goRoot, imports: map[*ast.ImportSpec]nativeContextImport{},
		bg: map[*ast.CallExpr]*Package{}, err: map[*ast.CallExpr]*Package{}, done: map[*ast.CallExpr]*Package{},
		eq: map[*ast.BinaryExpr]*Package{}, receive: map[*ast.UnaryExpr]*Package{},
		selects: map[*ast.SelectStmt]nativeContextSelect{}, param: map[*types.Var]bool{},
		funcs: map[*types.Func][]nativeContextParameter{}, fields: map[*types.Var]*types.Named{},
		records: map[*types.TypeName]*types.Named{}, values: map[ast.Expr]bool{},
		fnUses: map[*ast.Ident]bool{}, flow: map[*types.Var][]*types.Var{}, built: map[*types.Var]bool{},
	}
}

func pinnedNativeContextProvider(root string) bool {
	const size = 25036
	const digest = "765f99f7cc0710b0117ffa183e432524f429c21496fcbad9b63fb9886fdbaac7"
	dir := filepath.Join(root, "src", "context")
	files, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	var selected os.FileInfo
	for _, f := range files {
		if strings.HasSuffix(f.Name(), "_test.go") && f.Type().IsRegular() {
			continue
		}
		if f.Name() != "context.go" || !f.Type().IsRegular() || selected != nil {
			return false
		}
		selected, err = f.Info()
		if err != nil || !selected.Mode().IsRegular() || selected.Size() != size {
			return false
		}
	}
	if selected == nil {
		return false
	}
	f, err := os.Open(filepath.Join(dir, "context.go"))
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !os.SameFile(selected, st) || !st.Mode().IsRegular() || st.Size() != size {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(f, size+1))
	sum := sha256.Sum256(data)
	return err == nil && len(data) == size && hex.EncodeToString(sum[:]) == digest
}

// Pending admission hooks: only the exact physical select and its one
// discarded receive are certified. Background is the only erased-effect
// call here (it has no arguments and no user code); its value is still
// emitted, including when a potentially trapping receiver is compared.
func (q *nativeCommandContextPlan) permitsControl(p *Package, n ast.Node) bool {
	if q == nil || p == nil {
		return false
	}
	switch n := n.(type) {
	case *ast.SelectStmt:
		return q.selects[n].p == p
	case *ast.UnaryExpr:
		return q.receive[n] == p
	}
	return false
}

func (q *nativeCommandContextPlan) backgroundIsInert(p *Package, n *ast.CallExpr) bool {
	return q != nil && p != nil && q.bg[n] == p
}

func (q *nativeCommandContextPlan) allowed(e Emitter) bool {
	return q != nil && e.c != nil && q.compiler == e.c && q.goRoot == e.c.heapGoRoot &&
		e.c.heapProfileName == heapMode && e.p != nil &&
		e.c.closedPackageInit != nil && e.c.closedPackageInit.scalarInitTasks != nil &&
		!e.c.closedPackageInit.stockTestOnly && e.production() && e.genericName == ""
}

// The exact original Go context value is evaluated, even for a closed
// Background command. Err reuses the local Context's actual error slot,
// including allocation identity if a checked future profile adds Cancel.
func (q *nativeCommandContextPlan) emitCall(e Emitter, call *ast.CallExpr) string {
	if !q.allowed(e) {
		return ""
	}
	if q.bg[call] == e.p {
		return "crate::go_native_context::Context::background()"
	}
	if q.err[call] != e.p {
		return ""
	}
	recv := q.method(e.p, call, "Err")
	if recv == nil {
		e.reject(call, "native context lost the checked Err receiver")
	}
	out := "(" + e.eval(recv, nil) + ").err()"
	if e.c.usesErrorValues() {
		out += ".map(crate::go_error::Value::Text)"
	}
	return out
}

func (q *nativeCommandContextPlan) emitComparison(e Emitter, n *ast.BinaryExpr) string {
	if !q.allowed(e) || q.eq[n] != e.p {
		return ""
	}
	op := ""
	if n.Op == token.NEQ {
		op = "!"
	}
	return "{ let _g_context_left = " + e.eval(n.X, nil) + "; let _g_context_right = " + e.eval(n.Y, nil) +
		"; " + op + "_g_context_left.same(&_g_context_right) }"
}

func (q *nativeCommandContextPlan) emitSelect(e Emitter, n *ast.SelectStmt, ret types.Type) string {
	if !q.allowed(e) {
		return ""
	}
	site, found := q.selects[n]
	if !found || site.p != e.p {
		return ""
	}
	// Exactly one original Done evaluation and no receive-value binding.
	// Both original clause bodies, including the live Err call, stay in
	// their respective Rust arms with no cross-select branch control.
	return "{ let _g_context_ready = (" + e.eval(site.recv, nil) + ").done_ready();\n" +
		"if _g_context_ready {\n" + e.seq(site.active, ret) + "} else {\n" + e.seq(site.idle, ret) + "}\n}\n"
}

func (q *nativeCommandContextPlan) emitRuntime(c *Compiler) string {
	if q == nil || c == nil || q.compiler != c || q.goRoot != c.heapGoRoot ||
		c.heapProfileName != heapMode || c.closedPackageInit == nil || c.closedPackageInit.scalarInitTasks == nil || c.closedPackageInit.stockTestOnly {
		return ""
	}
	c.files["src/go_native_context.rs"] = []byte(localContextRuntime + nativeCommandContextRuntime)
	return "mod go_native_context;\n"
}

const nativeCommandContextRuntime = `
impl Context {
    pub(crate) fn same(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (State::Background, State::Background) | (State::Nil, State::Nil) => true,
            (State::Leaf(a), State::Leaf(b)) => Arc::ptr_eq(a, b),
            _ => false,
        }
    }

    pub(crate) fn done_ready(&self) -> bool {
        match &self.0 {
            State::Background => false,
            State::Leaf(flag) => flag.load(Ordering::Acquire),
            State::Nil => panic!("nil Go context interface"),
        }
    }
}
`
