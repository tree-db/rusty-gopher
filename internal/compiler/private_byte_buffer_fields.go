package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"io"
	"os"
	"path/filepath"
)

// A private record can retain a pointer to a fresh Buffer without turning
// the field into a value Buffer or copying its backing on each method call.
// All new authorization is keyed to checked record fields and call nodes.
type privateByteBufferFieldPlan struct {
	writes     map[*ast.CallExpr]*types.Func
	orderReads map[*ast.CallExpr]bool
}

type privateByteBufferUse struct {
	receiver *types.Var
	method   *types.Func
}

func privateStockBufferPointer(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	q, _ := types.Unalias(t).(*types.Pointer)
	if q == nil {
		return nil
	}
	return initialStockBuffer(q.Elem())
}

func privateStockBufferMethod(info *types.Info, call *ast.CallExpr, buf *types.Named) (*ast.SelectorExpr, *types.Func) {
	if call == nil || call.Ellipsis.IsValid() {
		return nil, nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := info.Selections[s]
	want := types.NewPointer(buf)
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), want) {
		return nil, nil
	}
	fn, _ := m.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != buf.Obj().Pkg() {
		return nil, nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), want) ||
		sig.Variadic() || sig.Params().Len() != len(call.Args) {
		return nil, nil
	}
	return s, fn
}

func privateBufferFieldReceiver(info *types.Info, s *ast.SelectorExpr, owner *types.Named) *types.Var {
	if s == nil {
		return nil
	}
	f := info.Selections[s]
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	if f == nil || id == nil || f.Kind() != types.FieldVal || len(f.Index()) != 1 ||
		!types.Identical(f.Recv(), types.NewPointer(owner)) {
		return nil
	}
	v, _ := info.Uses[id].(*types.Var)
	return v
}

func privateBufferOwnerMethod(info *types.Info, s *ast.SelectorExpr, parent map[ast.Node]ast.Node, owner *types.Named) *types.Var {
	recv := privateBufferFieldReceiver(info, s, owner)
	if recv == nil {
		return nil
	}
	for n := parent[s]; n != nil; n = parent[n] {
		switch f := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			return nil
		case *ast.FuncDecl:
			fn, _ := info.Defs[f.Name].(*types.Func)
			if fn == nil || fn.Pkg() != owner.Obj().Pkg() {
				return nil
			}
			sig := fn.Type().(*types.Signature)
			if sig.Recv() != recv || !types.Identical(recv.Type(), types.NewPointer(owner)) {
				return nil
			}
			return recv
		}
	}
	return nil
}

func privateBufferFactoryKey(p *Package, literal *ast.CompositeLit, parent map[ast.Node]ast.Node, owner *types.Named, field *types.Var) *ast.Ident {
	address, _ := parent[fixtureOuter(literal, parent)].(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND {
		return nil
	}
	ret, _ := parent[fixtureOuter(address, parent)].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	body, _ := parent[ret].(*ast.BlockStmt)
	if body == nil || len(body.List) != 1 {
		return nil
	}
	decl, _ := parent[body].(*ast.FuncDecl)
	if decl == nil {
		return nil
	}
	fn, _ := p.Info.Defs[decl.Name].(*types.Func)
	if fn == nil || fn.Exported() || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.NewPointer(owner)) {
		return nil
	}
	for _, elem := range literal.Elts {
		kv, ok := elem.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		id, _ := kv.Key.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != field {
			continue
		}
		call, _ := ast.Unparen(kv.Value).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
			!types.Identical(p.Info.TypeOf(call), field.Type()) {
			return nil
		}
		f, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if f == nil || p.Info.Uses[f] != types.Universe.Lookup("new") || !p.Info.Types[call.Args[0]].IsType() ||
			initialStockBuffer(p.Info.TypeOf(call.Args[0])) != privateStockBufferPointer(field.Type()) {
			return nil
		}
		// All elements were type checked; require keyed form even for
		// siblings after the Buffer field.
		for _, item := range literal.Elts {
			if _, ok := item.(*ast.KeyValueExpr); !ok {
				return nil
			}
		}
		return id
	}
	return nil
}

// A same-package helper may consume the live Buffer without retaining it.
// Accept only a plain, optionally conditional, direct Write of the other
// byte-slice parameter. The condition is still emitted; it is not assumed
// false, and its sealed body has no additional use of the Buffer parameter.
func privateBufferWriteHelper(p *Package, call *ast.CallExpr, arg ast.Expr, decls map[*types.Func]*ast.FuncDecl, buf *types.Named) bool {
	if call == nil || len(call.Args) != 2 || call.Args[0] != arg || call.Ellipsis.IsValid() {
		return false
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil {
		return false
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	d := decls[f]
	if d == nil || d.Body == nil || f.Exported() || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() ||
		len(d.Body.List) != 1 {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 0 || privateStockBufferPointer(sig.Params().At(0).Type()) != buf ||
		!goBytes(sig.Params().At(1).Type()) {
		return false
	}
	stmt := d.Body.List[0]
	if branch, ok := stmt.(*ast.IfStmt); ok {
		if branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 {
			return false
		}
		stmt = branch.Body.List[0]
	}
	ex, _ := stmt.(*ast.ExprStmt)
	if ex == nil {
		return false
	}
	write, _ := ast.Unparen(ex.X).(*ast.CallExpr)
	s, m := privateStockBufferMethod(p.Info, write, buf)
	if s == nil || m.Name() != "Write" || len(write.Args) != 1 {
		return false
	}
	recv, _ := ast.Unparen(s.X).(*ast.Ident)
	bytes, _ := ast.Unparen(write.Args[0]).(*ast.Ident)
	if recv == nil || p.Info.Uses[recv] != sig.Params().At(0) ||
		bytes == nil || p.Info.Uses[bytes] != sig.Params().At(1) {
		return false
	}
	for node := range ast.Preorder(d.Body) {
		x, _ := node.(*ast.Ident)
		if x != nil && p.Info.Uses[x] == sig.Params().At(0) && x != recv {
			return false
		}
	}
	return true
}

// Only these exact, enclosing one-sink expressions may treat a stock
// Bytes/Len call as read-only. Field/Buffer nil traps and slice bounds
// remain modeled; no arbitrary operand call is reclassified.
func privateBufferOrderReads(p *Package, owner *types.Named, use map[*ast.CallExpr]privateByteBufferUse, parent map[ast.Node]ast.Node) map[*ast.CallExpr]bool {
	out := map[*ast.CallExpr]bool{}
	info := p.Info
	for call, u := range use {
		switch u.method.Name() {
		case "Write":
			if _, ok := parent[fixtureOuter(call, parent)].(*ast.ExprStmt); !ok || len(call.Args) != 1 {
				continue
			}
			v, _ := ast.Unparen(call.Args[0]).(*ast.SliceExpr)
			if v == nil || v.Low == nil || v.High != nil || v.Max != nil || v.Slice3 {
				continue
			}
			low, _ := ast.Unparen(v.Low).(*ast.BinaryExpr)
			b, _ := ast.Unparen(v.X).(*ast.CallExpr)
			if low == nil || low.Op != token.SUB || b == nil {
				continue
			}
			k, _ := ast.Unparen(low.X).(*ast.CallExpr)
			id, _ := ast.Unparen(low.Y).(*ast.Ident)
			if k == nil || id == nil {
				continue
			}
			width, _ := info.Uses[id].(*types.Var)
			br, lr := use[b], use[k]
			if width == nil || width.Parent() == p.Type.Scope() || !types.Identical(width.Type(), types.Typ[types.Int]) ||
				br.receiver != u.receiver || lr.receiver != u.receiver ||
				br.method.Name() != "Bytes" || lr.method.Name() != "Len" {
				continue
			}
			out[b], out[k] = true, true
		case "Bytes":
			// Preserve the receiver load and the actual live byte view
			// for another exact field of the same private pointer owner.
			arg := fixtureOuter(call, parent)
			sink, _ := parent[arg].(*ast.CallExpr)
			if sink == nil || sink.Ellipsis.IsValid() || len(sink.Args) != 1 || sink.Args[0] != arg {
				continue
			}
			decl, _ := parent[fixtureOuter(sink, parent)].(*ast.AssignStmt)
			if decl == nil || decl.Tok != token.DEFINE || len(decl.Lhs) != 2 || len(decl.Rhs) != 1 {
				continue
			}
			first, _ := decl.Lhs[0].(*ast.Ident)
			second, _ := decl.Lhs[1].(*ast.Ident)
			if first == nil || first.Name != "_" || second == nil || info.Defs[second] == nil {
				continue
			}
			s, _ := ast.Unparen(sink.Fun).(*ast.SelectorExpr)
			if s == nil {
				continue
			}
			field, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
			if privateBufferFieldReceiver(info, field, owner) != u.receiver {
				continue
			}
			w := info.TypeOf(field)
			n, _ := types.Unalias(w).(*types.Named)
			m := info.Selections[s]
			if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "io" ||
				n.Obj().Pkg().Scope().Lookup("Writer") != n.Obj() || m == nil ||
				m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), n) {
				continue
			}
			fn, _ := m.Obj().(*types.Func)
			if fn != nil && fn.Pkg() == n.Obj().Pkg() && fn.Name() == "Write" {
				out[call] = true
			}
		}
	}
	return out
}

func planPrivateByteBufferField(p *Package, owner *types.Named, field *types.Var, parent map[ast.Node]ast.Node, decls map[*types.Func]*ast.FuncDecl) *privateByteBufferFieldPlan {
	buf := privateStockBufferPointer(field.Type())
	if buf == nil || field.Embedded() || field.Exported() || field.Pkg() != p.Type {
		return nil
	}
	keys := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		for node := range ast.Preorder(file) {
			lit, _ := node.(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), owner) {
				continue
			}
			key := privateBufferFactoryKey(p, lit, parent, owner, field)
			if key == nil {
				return nil
			}
			keys[key] = true
		}
	}
	if len(keys) == 0 {
		return nil
	}
	use := map[*ast.CallExpr]privateByteBufferUse{}
	writes := map[*ast.CallExpr]*types.Func{}
	for id, obj := range p.Info.Uses {
		if obj != field || keys[id] {
			continue
		}
		s, _ := parent[id].(*ast.SelectorExpr)
		if s == nil || s.Sel != id {
			return nil
		}
		recv := privateBufferOwnerMethod(p.Info, s, parent, owner)
		if recv == nil {
			return nil
		}
		base := fixtureOuter(s, parent)
		if m, ok := parent[base].(*ast.SelectorExpr); ok && m.X == base {
			fun := fixtureOuter(m, parent)
			call, _ := parent[fun].(*ast.CallExpr)
			if call == nil || call.Fun != fun {
				return nil
			}
			ms, method := privateStockBufferMethod(p.Info, call, buf)
			if ms != m {
				return nil
			}
			switch method.Name() {
			case "WriteByte", "WriteString":
				if _, ok := parent[fixtureOuter(call, parent)].(*ast.ExprStmt); !ok {
					return nil
				}
				writes[call] = method
			case "Bytes", "Len", "Reset", "Write":
				// Existing concrete methods and their result contracts.
			default:
				return nil
			}
			use[call] = privateByteBufferUse{receiver: recv, method: method}
		} else {
			call, _ := parent[base].(*ast.CallExpr)
			if !privateBufferWriteHelper(p, call, base, decls, buf) {
				return nil
			}
		}
	}
	if len(writes) == 0 {
		return nil
	}
	return &privateByteBufferFieldPlan{writes: writes, orderReads: privateBufferOrderReads(p, owner, use, parent)}
}

// The retained provider is the same pinned Go Buffer as the existing heap
// model. Do not enable owned fields on another provider, or on a local bytes
// package that happens to have the same type and method spellings.
// A physical source collection may be prepared before the original
// closed command startup is committed. Its data are the same field,
// method and ordering facts used by the ordinary compiler, not a
// permission to install Writer/Decoder or any other startup role.
type preparedPrivateByteBufferCollection struct {
	c *Compiler
	fields map[*types.Var]*privateByteBufferFieldPlan
	writes map[*ast.CallExpr]*types.Func
	orderReads map[*ast.CallExpr]bool
}

func (c *Compiler) preparePrivateByteBufferCollection() *preparedPrivateByteBufferCollection {
	if c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" ||
		c.pkgs["bytes"] != nil || c.stdlibCallAudit != nil {
		return nil
	}
	plans := map[*types.Var]*privateByteBufferFieldPlan{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Type == nil || p.Info == nil {
			continue
		}
		parent := map[ast.Node]ast.Node{}
		decls := map[*types.Func]*ast.FuncDecl{}
		for _, f := range p.Files {
			for n, q := range parentNodes(f) {
				parent[n] = q
			}
			for _, raw := range f.Decls {
				if d, ok := raw.(*ast.FuncDecl); ok {
					if fn, _ := p.Info.Defs[d.Name].(*types.Func); fn != nil {
						decls[fn] = d
					}
				}
			}
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, _ := d.(*ast.GenDecl)
				if g == nil || g.Tok != token.TYPE {
					continue
				}
				for _, spec := range g.Specs {
					t := spec.(*ast.TypeSpec)
					if t.Name.IsExported() || t.Assign.IsValid() || t.TypeParams != nil {
						continue
					}
					obj, _ := p.Info.Defs[t.Name].(*types.TypeName)
					if obj == nil || obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() {
						continue
					}
					owner, _ := obj.Type().(*types.Named)
					st, _ := t.Type.(*ast.StructType)
					if owner == nil || st == nil {
						continue
					}
					for _, a := range st.Fields.List {
						if len(a.Names) != 1 || a.Tag != nil {
							continue
						}
						v, _ := p.Info.Defs[a.Names[0]].(*types.Var)
						if v != nil {
							if plan := planPrivateByteBufferField(p, owner, v, parent, decls); plan != nil {
								plans[v] = plan
							}
						}
					}
				}
			}
		}
	}
	if len(plans) == 0 || !pinnedPrivateByteBufferProvider(c.heapGoRoot) {
		return nil
	}
	ready := &preparedPrivateByteBufferCollection{c: c, fields: plans,
		writes: map[*ast.CallExpr]*types.Func{}, orderReads: map[*ast.CallExpr]bool{}}
	for _, plan := range plans {
		for w, f := range plan.writes {
			ready.writes[w] = f
		}
		for r := range plan.orderReads {
			ready.orderReads[r] = true
		}
	}
	return ready
}

// The sole ordinary collector and the composed transaction both install
// an already authenticated concrete collection. No fallible check here.
func (c *Compiler) commitPrivateByteBufferCollection(ready *preparedPrivateByteBufferCollection) {
	c.privateByteBufferFields = ready.fields
	c.privateByteBufferWrites = ready.writes
	c.privateByteBufferOrderReads = ready.orderReads
	c.usesByteBufferViews = true
}

// Preserve the exact installed plan pointers when a later ordinary
// collection independently rederives identical physical source facts.
func (q *preparedPrivateByteBufferCollection) sameFactsInstalled(c *Compiler) bool {
	if q == nil || c == nil || q.c != c || !c.usesByteBufferViews ||
		len(q.fields) != len(c.privateByteBufferFields) || !maps.Equal(q.writes, c.privateByteBufferWrites) ||
		!maps.Equal(q.orderReads, c.privateByteBufferOrderReads) {
		return false
	}
	for field, plan := range q.fields {
		installed := c.privateByteBufferFields[field]
		if plan == nil || installed == nil || !maps.Equal(plan.writes, installed.writes) ||
			!maps.Equal(plan.orderReads, installed.orderReads) { return false }
	}
	return true
}

func (c *Compiler) collectPrivateByteBufferFields() {
	if ready := c.preparePrivateByteBufferCollection(); ready != nil && !ready.sameFactsInstalled(c) {
		c.commitPrivateByteBufferCollection(ready)
	}
}

func pinnedPrivateByteBufferProvider(root string) bool {
	const size = 16922
	f, err := os.Open(filepath.Join(root, "src", ownedBufferPath))
	if err != nil {
		return false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != size {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(f, size+1))
	return err == nil && len(b) == size && fmt.Sprintf("%x", sha256.Sum256(b)) == ownedBufferHash
}

func (e Emitter) privateByteBufferField(f *ast.Field) bool {
	if len(f.Names) != 1 {
		return false
	}
	v, _ := e.p.Info.Defs[f.Names[0]].(*types.Var)
	return e.c.privateByteBufferFields[v] != nil
}
