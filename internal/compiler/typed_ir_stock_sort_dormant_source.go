package compiler

// An archived source edge can remain physically selected even though
// its only sort.Sort contact is in a never-demanded callable. This
// certificate classifies source and actual graph/IR demand only. It
// neither deletes the import nor authorizes an operation or startup.
import (
	"fmt"
	"go/ast"
	"go/types"
)

type typedIRDormantSortSourceCall struct {
	source                  *Package
	declaration             *ast.FuncDecl
	function                *types.Func
	call                    *ast.CallExpr
	qualifier               *types.PkgName
	qualifierUse, memberUse *ast.Ident
	span                    IRSpan
}
type typedIRDormantSortSourceFile struct {
	id     IRFileID
	ast    *ast.File
	digest string
}
type typedIRDormantSortSource struct {
	program      *IRProgram
	bindings     *typedIRInstanceBindings
	planner      *typedIRInterfacePlanner
	archive      *typedIROrdinaryArchivedSource
	graph        *typedIRArchivedGraph
	dep          *types.Package
	sortFunction *types.Func
	sourceDigest string
	owners       []*Package
	files        []typedIRDormantSortSourceFile
	calls        []typedIRDormantSortSourceCall
}

func (r *typedIRDormantSortSource) same(now *typedIRDormantSortSource) bool {
	if r == nil || now == nil {
		return r == now
	}
	if r.program != now.program || r.bindings != now.bindings || r.planner != now.planner || r.archive != now.archive ||
		r.graph != now.graph || r.dep != now.dep || r.sortFunction != now.sortFunction || r.sourceDigest != now.sourceDigest ||
		len(r.owners) != len(now.owners) || len(r.files) != len(now.files) || len(r.calls) != len(now.calls) {
		return false
	}
	for i, x := range r.owners {
		if x != now.owners[i] {
			return false
		}
	}
	for i, x := range r.files {
		if x != now.files[i] {
			return false
		}
	}
	for i, x := range r.calls {
		if x != now.calls[i] {
			return false
		}
	}
	return true
}

// Type contact includes hidden aliases, type parameters and embedded
// interfaces, but not the undemanded method set of a named type. The
// latter has its own explicit actual planner-demand check below.
func typedIRDormantSortTypeContact(t types.Type, dep *types.Package, seen map[types.Type]bool) bool {
	if typedIRImportOnlyAbsent(t) || seen[t] {
		return false
	}
	seen[t] = true
	here := func(o types.Object) bool {
		return !typedIRImportOnlyAbsent(o) && o.Pkg() != nil && o.Pkg().Path() == dep.Path()
	}
	check := func(t types.Type) bool { return typedIRDormantSortTypeContact(t, dep, seen) }
	args := func(a *types.TypeList) bool {
		if a != nil {
			for i := 0; i < a.Len(); i++ {
				if check(a.At(i)) {
					return true
				}
			}
		}
		return false
	}
	params := func(a *types.TypeParamList) bool {
		if a != nil {
			for i := 0; i < a.Len(); i++ {
				if check(a.At(i)) {
					return true
				}
			}
		}
		return false
	}
	switch x := t.(type) {
	case *types.Basic:
		return false
	case *types.Named:
		return here(x.Obj()) || here(x.Origin().Obj()) || args(x.TypeArgs()) || params(x.TypeParams()) || check(x.Underlying())
	case *types.Alias:
		return here(x.Obj()) || here(x.Origin().Obj()) || args(x.TypeArgs()) || params(x.TypeParams()) || check(x.Rhs())
	case *types.Pointer:
		return check(x.Elem())
	case *types.Array:
		return check(x.Elem())
	case *types.Slice:
		return check(x.Elem())
	case *types.Chan:
		return check(x.Elem())
	case *types.Map:
		return check(x.Key()) || check(x.Elem())
	case *types.Tuple:
		for i := 0; i < x.Len(); i++ {
			v := x.At(i)
			if here(v) || check(v.Type()) {
				return true
			}
		}
	case *types.Struct:
		for i := 0; i < x.NumFields(); i++ {
			v := x.Field(i)
			if here(v) || check(v.Type()) {
				return true
			}
		}
	case *types.Signature:
		return x.Recv() != nil && (here(x.Recv()) || check(x.Recv().Type())) || params(x.RecvTypeParams()) || params(x.TypeParams()) || check(x.Params()) || check(x.Results())
	case *types.Interface:
		x.Complete()
		for i := 0; i < x.NumMethods(); i++ {
			m := x.Method(i)
			if here(m) || check(m.Type()) {
				return true
			}
		}
		for i := 0; i < x.NumEmbeddeds(); i++ {
			if check(x.EmbeddedType(i)) {
				return true
			}
		}
	case *types.TypeParam:
		return here(x.Obj()) || check(x.Constraint())
	case *types.Union:
		for i := 0; i < x.Len(); i++ {
			if check(x.Term(i).Type()) {
				return true
			}
		}
	default:
		return true
	}
	return false
}

func typedIRDormantSortDeclaredCallable(src *Package, decl *ast.FuncDecl, fn *types.Func, sig *types.Signature) bool {
	if src == nil || decl == nil || decl.Name == nil || fn == nil || sig == nil || decl.Name.Name != fn.Name() || decl.Name.Pos() != fn.Pos() || src.Info.Defs[decl.Name] != fn {
		return false
	}
	if sig.Recv() == nil {
		return decl.Recv == nil && fn.Parent() == src.Type.Scope() && src.Type.Scope().Lookup(fn.Name()) == fn
	}
	if decl.Recv == nil || len(decl.Recv.List) != 1 {
		return false
	}
	t := types.Unalias(sig.Recv().Type())
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() != src.Type || named.Origin() != named || named.TypeArgs() != nil && named.TypeArgs().Len() != 0 {
		return false
	}
	for i := 0; i < named.NumMethods(); i++ {
		if named.Method(i) == fn {
			return true
		}
	}
	return false
}

func prepareTypedIRDormantSortSource(s *preparedTypedIRStock, dep *types.Package, imported map[*types.Package]bool) (*typedIRDormantSortSource, error) {
	bad := func(detail string) (*typedIRDormantSortSource, error) {
		return nil, fmt.Errorf("unproved dormant archived sort source: %s", detail)
	}
	// The caller's independent plain-archive profile and exact stock
	// startup proof remain required. These relations must also be
	// actual and current before this source-only check is useful.
	if s == nil || s.program == nil || s.owner == nil || s.owner.inventoryPending || s.owner.program != s.program ||
		s.bindings == nil || s.bindings.Program != s.program || s.bindings.Graph == nil ||
		s.profile == nil || s.program.StockProfile != s.profile || dep == nil || dep.Path() != "sort" || !dep.Complete() ||
		len(imported) == 0 {
		return bad("actual source and planner transaction")
	}
	p, b, q := s.program, s.bindings, s.owner
	g, a := b.Graph, p.archiveSource
	if p.Compiler == nil || a == nil || a.graph == nil || a.graph.checker == nil || a.graph.checker.c != p.Compiler ||
		a.graph.ownedSource != nil || a.graph.resourceForeign != nil || a.ownedAuthor ||
		a.resourceForeignUse != nil || g.manualPlan != nil || g.selectedSourceProgram != nil ||
		g.archiveCutObservation != nil || g.constantEarlyReturnProgram != nil || len(g.localResourceCallbacks) != 0 ||
		p.pureSDKDiagnostic != nil || g.expanded != len(g.instances) || len(g.order) != len(p.InitPackages) ||
		!p.StockPaths["sort"] || p.packageIDs[dep] != 0 {
		return bad("complete plain archived graph")
	}
	for i, id := range p.InitPackages {
		src := p.SourcePackage(id)
		if src == nil || src.Type == nil || src.Info == nil || g.order[i] != src || g.packages[src.Type] != src {
			return bad("actual package order")
		}
	}
	canonical, err := q.actualStockPackage("sort")
	if err != nil || canonical != dep {
		return bad("actual canonical selected stock import")
	}
	origin, ok := dep.Scope().Lookup("Sort").(*types.Func)
	iface, ifaceOK := dep.Scope().Lookup("Interface").(*types.TypeName)
	if !ok || !ifaceOK || origin.Pkg() != dep || origin.Origin() != origin || iface.Pkg() != dep {
		return bad("canonical sort declarations")
	}
	sig, ok := origin.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || typedIRParamLen(sig.TypeParams()) != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 0 || !types.Identical(sig.Params().At(0).Type(), iface.Type()) {
		return bad("canonical sort.Sort signature")
	}
	if err = p.checkSourceSnapshot(); err != nil {
		return nil, err
	}
	sourceReceipt, err := a.sourceReceipt(p)
	if err != nil || len(sourceReceipt) == 0 {
		return bad("actual archive source digest")
	}
	r := &typedIRDormantSortSource{program: p, bindings: b, planner: q, archive: a, graph: a.graph, dep: dep, sortFunction: origin, sourceDigest: externalSHA(sourceReceipt)}
	dormant := map[*types.Func]bool{}
	deadDecls := map[*ast.FuncDecl]bool{}
	deadBodies := map[*ast.BlockStmt]bool{}
	allowedQual := map[*types.PkgName]bool{}
	qualUses := map[*ast.Ident]*types.PkgName{}
	memberUses := map[*ast.Ident]bool{}
	allowedTypes := map[ast.Expr]bool{}
	owners := map[*types.Package]bool{}
	typeContact := func(t types.Type) bool { return typedIRDormantSortTypeContact(t, dep, map[types.Type]bool{}) }
	isDormant := func(fn *types.Func) bool { return fn != nil && dormant[fn.Origin()] }
	for _, row := range p.Packages[1:] {
		src := row.Source
		if src == nil || src.Type == nil || src.Info == nil || p.packageIDs[src.Type] != row.ID ||
			g.packages[src.Type] != src || len(row.Files) != len(src.Files) {
			return bad("complete checked source files")
		}
		count := 0
		for _, x := range src.Type.Imports() {
			if x == nil {
				return bad("missing checked package import")
			}
			if x.Path() == "sort" {
				if x != dep {
					return bad("foreign sort identity")
				}
				count++
			}
		}
		owns := count == 1
		if count > 1 || imported[src.Type] != owns || owns && q.standardUses[src.Type][dep] {
			return bad("different exact dormant importer roster, or active ownership")
		}
		if owns {
			owners[src.Type] = true
			r.owners = append(r.owners, src)
		}
		files := map[*ast.File]bool{}
		for _, file := range src.Files {
			if file == nil || files[file] {
				return bad("duplicate checked source file")
			}
			files[file] = true
		}
		startOwner := len(r.calls)
		for _, id := range row.Files {
			if id == 0 || int(id) >= len(p.Files) {
				return bad("actual file identifier")
			}
			file := p.Files[id]
			if file.ID != id || file.Package != row.ID || !files[file.AST] || p.fileIDs[file.AST] != id ||
				len(file.Source) == 0 || p.Compiler.fs.File(file.AST.Pos()) == nil ||
				p.Compiler.fs.File(file.AST.Pos()).Size() != len(file.Source) {
				return bad("actual checked physical source file")
			}
			delete(files, file.AST)
			if archived, exists := a.origins[file.AST]; exists {
				if src.Module == nil || src.Module.Main || archived.owner != src.ImportPath ||
					file.Path != archived.logical || file.Physical != archived.physical {
					return bad("actual archived file owner")
				}
			} else if src.Module == nil || !src.Module.Main {
				return bad("missing archived source origin")
			}
			r.files = append(r.files, typedIRDormantSortSourceFile{id, file.AST, externalSHA(file.Source)})
			if !owns {
				continue
			}
			var qualifier *types.PkgName
			for _, im := range file.AST.Imports {
				pn := src.Info.PkgNameOf(im)
				if pn == nil || pn.Pkg() != src.Type || pn.Imported() == nil {
					return bad("actual import source object")
				}
				if pn.Imported().Path() != "sort" {
					continue
				}
				if qualifier != nil || pn.Imported() != dep || pn.Name() == "_" || pn.Name() == "." {
					return bad("direct sort qualifier")
				}
				qualifier = pn
				allowedQual[pn] = true
			}
			if qualifier == nil {
				continue
			}
			for _, d := range file.AST.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok || decl.Body == nil {
					continue
				}
				begin := len(r.calls)
				ast.Inspect(decl.Body, func(n ast.Node) bool {
					if _, ok := n.(*ast.FuncLit); ok {
						return false
					} // no nested callable source authority
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					if !ok || src.Info.Selections[sel] != nil || src.Info.Uses[sel.Sel] != origin {
						return true
					}
					id, ok := ast.Unparen(sel.X).(*ast.Ident)
					if !ok || !typedIRStockSortLiveBinding(src, id, qualifier) || sel.Sel.Name != origin.Name() || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
						src.Info.TypeOf(sel) == nil || !types.Identical(src.Info.TypeOf(sel), origin.Type()) ||
						src.Info.TypeOf(call.Args[0]) == nil || !types.AssignableTo(src.Info.TypeOf(call.Args[0]), sig.Params().At(0).Type()) {
						return true // any uncovered use is rejected by the full source census
					}
					fn, ok := src.Info.Defs[decl.Name].(*types.Func)
					if !ok || fn == nil {
						return true
					}
					r.calls = append(r.calls, typedIRDormantSortSourceCall{src, decl, fn, call, qualifier, id, sel.Sel, p.SpanNode(call)})
					qualUses[id] = qualifier
					memberUses[sel.Sel] = true
					allowedTypes[sel] = true
					allowedTypes[call.Fun] = true
					return true
				})
				if len(r.calls) == begin {
					continue
				}
				fn := r.calls[begin].function
				declaration, found := g.decls[fn]
				signature, ok := fn.Type().(*types.Signature)
				if !found || declaration.p != src || declaration.decl != decl || fn.Pkg() != src.Type || fn.Origin() != fn ||
					decl.Name == nil || decl.Name.Name == "init" || decl.Type.TypeParams != nil || !ok || !typedIRDormantSortDeclaredCallable(src, decl, fn, signature) ||
					typedIRParamLen(signature.TypeParams()) != 0 || typedIRParamLen(signature.RecvTypeParams()) != 0 ||
					typeContact(signature) || len(g.byOrigin[fn]) != 0 || p.symbolIDs[fn] != 0 {
					return bad("sort contact not in an actual undemanded callable")
				}
				dormant[fn] = true
				deadDecls[decl] = true
				deadBodies[decl.Body] = true
			}
		}
		if len(files) != 0 || owns && len(r.calls) == startOwner {
			return bad("missing exact source file or dormant call")
		}
	}
	if len(owners) != len(imported) || len(r.calls) == 0 {
		return bad("complete dormant import census")
	}
	for source, present := range imported {
		if !present || !owners[source] {
			return bad("foreign or stale imported owner")
		}
	}
	contactObject := func(o types.Object) bool {
		if typedIRImportOnlyAbsent(o) {
			return false
		}
		if fn, ok := o.(*types.Func); ok && isDormant(fn) {
			return true
		}
		if pn, ok := o.(*types.PkgName); ok {
			return pn.Imported() != nil && pn.Imported().Path() == "sort"
		}
		return o.Pkg() != nil && o.Pkg().Path() == "sort" || typeContact(o.Type())
	}
	observed := map[*types.PkgName]bool{}
	for _, row := range p.Packages[1:] {
		src := row.Source
		for id, obj := range src.Info.Uses {
			if typedIRImportOnlyAbsent(obj) {
				return bad("missing checked source use")
			}
			if fn, ok := obj.(*types.Func); ok && isDormant(fn) {
				return bad("dormant callable has source demand")
			}
			if pn, ok := obj.(*types.PkgName); ok && pn.Imported() != nil && pn.Imported().Path() == "sort" {
				if !allowedQual[pn] || qualUses[id] != pn {
					return bad("unproved source sort qualifier contact")
				}
				observed[pn] = true
				continue
			}
			if obj == origin && memberUses[id] {
				continue
			}
			if contactObject(obj) {
				return bad("unproved source sort object contact")
			}
		}
		for expr, tv := range src.Info.Types {
			if typeContact(tv.Type) && !allowedTypes[expr] {
				return bad("unproved source sort type contact")
			}
		}
		for _, obj := range src.Info.Defs {
			if typedIRImportOnlyAbsent(obj) {
				continue
			}
			if fn, ok := obj.(*types.Func); ok && isDormant(fn) {
				continue
			}
			if pn, ok := obj.(*types.PkgName); ok && allowedQual[pn] {
				continue
			}
			if contactObject(obj) {
				return bad("unproved source sort declaration contact")
			}
		}
		for _, sel := range src.Info.Selections {
			if sel == nil || contactObject(sel.Obj()) || typeContact(sel.Recv()) || typeContact(sel.Type()) {
				return bad("unproved selected source method contact")
			}
		}
	}
	if len(observed) != len(allowedQual) {
		return bad("unobserved direct source import")
	}
	// The graph contains reachable function instances and callbacks,
	// not all exported declarations. Keep both the source and the
	// actual physical table independently sealed.
	for _, inst := range g.Instances() {
		if inst == nil || contactObject(inst.Origin) || deadDecls[inst.Decl] || typeContact(inst.Signature) {
			return bad("actual sort or dormant callable instance")
		}
		for _, arg := range inst.Args {
			if typeContact(arg) {
				return bad("actual sort generic contact")
			}
		}
	}
	for _, cl := range g.Closures() {
		if cl == nil || typeContact(cl.Signature) {
			return bad("actual sort closure type")
		}
		if owner, ok := cl.LexicalOwner.(*ast.FuncDecl); ok && deadDecls[owner] {
			return bad("actual dormant closure")
		}
		for _, c := range cl.Captures {
			if contactObject(c.Var) || typeContact(c.Type) {
				return bad("actual sort closure capture")
			}
		}
	}
	for id, refs := range g.refs {
		if g.Instance(id) == nil {
			return bad("actual graph reference owner")
		}
		for _, ref := range refs {
			if contactObject(ref.Origin) || typeContact(ref.Signature) || typeContact(ref.ReceiverType) || typeContact(ref.DeclaredReceiver) ||
				ref.Selection != nil && contactObject(ref.Selection.Obj()) {
				return bad("actual sort or dormant callable reference")
			}
		}
	}
	for _, typ := range p.Types[1:] {
		if typeContact(typ.Go) {
			return bad("physical sort type")
		}
		for _, field := range typ.Fields {
			if contactObject(field.Go) {
				return bad("physical sort field")
			}
		}
	}
	for _, symbol := range p.Symbols[1:] {
		if contactObject(symbol.Object) {
			return bad("physical sort or dormant callable symbol")
		}
	}
	for _, f := range p.Functions {
		if f == nil || deadDecls[f.Decl] || deadBodies[f.Body] {
			return bad("physical dormant frame")
		}
		for _, block := range f.Blocks[1:] {
			for _, i := range block.Instrs {
				if i.Symbol != 0 && (int(i.Symbol) >= len(p.Symbols) || contactObject(p.Symbols[i.Symbol].Object)) {
					return bad("physical sort or dormant operation")
				}
				if i.Instance != 0 {
					inst := g.Instance(i.Instance)
					if inst == nil || contactObject(inst.Origin) {
						return bad("physical sort or dormant callable target")
					}
				}
			}
		}
	}
	// The complete method set is metadata. Only actual boxed/demanded
	// methods or a separately demanded formatter child can execute.
	// Close both the provisional demand and final bound method roster.
	for _, d := range q.dynamic {
		if d == nil || typeContact(d.Go) {
			return bad("physical dynamic sort type")
		}
		for _, m := range d.Methods {
			if !(q.boxed[d.ID] && q.demanded[m.ID] || q.fmtNestedMethods[d.ID] == m.ID) {
				continue
			}
			if m.Selection == nil || contactObject(m.Method) || contactObject(m.Selection.Obj()) ||
				typeContact(m.Signature) || typeContact(m.Receiver) {
				return bad("actual dynamic dormant method or sort demand")
			}
		}
	}
	for sel, id := range q.methodSymbols {
		if sel == nil || contactObject(sel.Obj()) || id == 0 || int(id) >= len(p.Symbols) || contactObject(p.Symbols[id].Object) {
			return bad("bound dormant dynamic method")
		}
	}
	return r, nil
}
