package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type encoderWriterFamily uint8

const (
	encoderWriterBuffer encoderWriterFamily = iota + 1
	encoderWriterBuilder
	encoderWriterLocal
)

type encoderWriterBinding struct {
	expression ast.Expr
	family     encoderWriterFamily
	concrete   *types.Named
}

type encoderWriterCall struct {
	field    *ast.SelectorExpr
	receiver ast.Expr
	method   *types.Func
}

// This is only typed ownership and dispatch readiness. In particular,
// cataloguing the local Writer cannot authorize its Panic/Recover paths
// or convert its dynamic value to a standard Buffer.
type closedEncoderWriterPlan struct {
	owner   *types.Named
	writer  *types.Var
	scratch *types.Var
	local   *types.Named
	boxes   map[*ast.CompositeLit]encoderWriterBinding
	calls   map[*ast.CallExpr]encoderWriterCall
}

func canonicalEncoderForeignType(t types.Type, path, name string) *types.Named {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != path ||
		n.Obj().Pkg().Scope().Lookup(name) != n.Obj() {
		return nil
	}
	return n
}

func encoderWriterInterface(t types.Type) *types.Interface {
	if t == nil {
		return nil
	}
	// This path certifies the actual embedded stock declarations, not
	// another interface that happens to have the same structural methods.
	i, _ := types.Unalias(t).(*types.Interface)
	if i == nil || i.NumExplicitMethods() != 0 || i.NumEmbeddeds() != 3 || i.NumMethods() != 3 {
		return nil
	}
	names := map[string]bool{"Writer": true, "ByteWriter": true, "StringWriter": true}
	for index := 0; index < i.NumEmbeddeds(); index++ {
		n, _ := types.Unalias(i.EmbeddedType(index)).(*types.Named)
		if n == nil || !names[n.Obj().Name()] || canonicalEncoderForeignType(n, "io", n.Obj().Name()) != n {
			return nil
		}
		delete(names, n.Obj().Name())
	}
	return i
}

func encoderWriterRecordFields(owner *types.Named) (*types.Var, *types.Var) {
	st, _ := owner.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 2 {
		return nil, nil
	}
	var writer, scratch *types.Var
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Exported() || f.Embedded() || st.Tag(i) != "" {
			return nil, nil
		}
		if encoderWriterInterface(f.Type()) != nil {
			writer = f
		} else if a, _ := types.Unalias(f.Type()).(*types.Array); a != nil && a.Len() > 0 &&
			types.Identical(a.Elem(), types.Typ[types.Byte]) {
			scratch = f
		}
	}
	return writer, scratch
}

func encoderWriterBox(info *types.Info, p *types.Package, writer *types.Var, expr ast.Expr) encoderWriterBinding {
	t := info.TypeOf(expr)
	if t == nil {
		return encoderWriterBinding{}
	}
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil {
		return encoderWriterBinding{}
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.TypeParams().Len() != 0 || !types.Implements(ptr, encoderWriterInterface(writer.Type())) {
		return encoderWriterBinding{}
	}
	var family encoderWriterFamily
	switch {
	case canonicalEncoderForeignType(n, "bytes", "Buffer") == n:
		family = encoderWriterBuffer
	case canonicalEncoderForeignType(n, "strings", "Builder") == n:
		family = encoderWriterBuilder
	case n.Obj().Pkg() == p && n.Obj().Parent() == p.Scope() && !n.Obj().Exported():
		st, _ := n.Underlying().(*types.Struct)
		if st == nil || st.NumFields() != 2 || st.Field(0).Embedded() || st.Field(1).Embedded() ||
			st.Field(0).Exported() || st.Field(1).Exported() || st.Tag(0) != "" || st.Tag(1) != "" ||
			!goBytes(st.Field(0).Type()) || !types.Identical(st.Field(1).Type(), types.Typ[types.Int]) {
			return encoderWriterBinding{}
		}
		family = encoderWriterLocal
	default:
		return encoderWriterBinding{}
	}
	return encoderWriterBinding{expression: expr, family: family, concrete: n}
}

func encoderOwnedPtr(t types.Type, owner *types.Named) bool {
	if t == nil {
		return false
	}
	ptr, _ := types.Unalias(t).(*types.Pointer)
	return ptr != nil && types.Unalias(ptr.Elem()) == owner
}

func encoderOwnerTypeUse(id *ast.Ident, parents map[ast.Node]ast.Node, owner *types.Named, info *types.Info) bool {
	host := fixtureOuter(id, parents)
	switch q := parents[host].(type) {
	case *ast.CompositeLit:
		return q.Type == host && types.Identical(info.TypeOf(q), owner)
	case *ast.StarExpr:
		if q.X != host {
			return false
		}
		base := fixtureOuter(q, parents)
		field, _ := parents[base].(*ast.Field)
		if field == nil || field.Type != base {
			return false
		}
		list, _ := parents[field].(*ast.FieldList)
		if list == nil {
			return false
		}
		method, _ := parents[list].(*ast.FuncDecl)
		return method != nil && method.Recv == list
	default:
		return false
	}
}

func encoderWriterCallThroughOwner(info *types.Info, selector *ast.SelectorExpr, parents map[ast.Node]ast.Node, owner *types.Named) bool {
	s := info.Selections[selector]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
		return false
	}
	f, _ := s.Obj().(*types.Func)
	if f == nil || f.Exported() || f.Pkg() != owner.Obj().Pkg() {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !encoderOwnedPtr(sig.Recv().Type(), owner) {
		return false
	}
	fun := fixtureOuter(selector, parents)
	call, _ := parents[fun].(*ast.CallExpr)
	return call != nil && call.Fun == fun && !call.Ellipsis.IsValid()
}

func planClosedEncoderWriter(p *Package, owner *types.Named) *closedEncoderWriterPlan {
	if p == nil || p.Info == nil || p.Type == nil || owner == nil || owner.Obj().Pkg() != p.Type ||
		owner.Obj().Parent() != p.Type.Scope() || owner.Obj().Exported() || owner.TypeParams().Len() != 0 {
		return nil
	}
	w, scratch := encoderWriterRecordFields(owner)
	if w == nil || scratch == nil {
		return nil
	}
	info := p.Info
	plan := &closedEncoderWriterPlan{
		owner: owner, writer: w, scratch: scratch,
		boxes: make(map[*ast.CompositeLit]encoderWriterBinding),
		calls: make(map[*ast.CallExpr]encoderWriterCall),
	}
	iface := encoderWriterInterface(w.Type())
	methods := make(map[*types.Func]bool)
	for i := 0; i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		methods[m] = true
	}
	families := make(map[encoderWriterFamily]bool)
	methodSeen := make(map[*types.Func]bool)
	receivers := make(map[*types.Var]bool)
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Recv == nil {
				continue
			}
			fn, _ := info.Defs[f.Name].(*types.Func)
			if fn == nil {
				return nil
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig != nil && sig.Recv() != nil && encoderOwnedPtr(sig.Recv().Type(), owner) {
				if fn.Exported() {
					return nil
				}
				receivers[sig.Recv()] = true
			}
		}
	}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			switch q := n.(type) {
			case *ast.Ident:
				obj := info.Uses[q]
				if obj == owner.Obj() && !encoderOwnerTypeUse(q, parents, owner, info) {
					return nil
				}
				if v, _ := obj.(*types.Var); v != nil && encoderOwnedPtr(v.Type(), owner) {
					if !receivers[v] {
						return nil
					}
					host := fixtureOuter(q, parents)
					selector, _ := parents[host].(*ast.SelectorExpr)
					if selector == nil || selector.X != host {
						return nil
					}
					s := info.Selections[selector]
					if s == nil || s.Obj() != w && s.Obj() != scratch && !encoderWriterCallThroughOwner(info, selector, parents, owner) {
						return nil
					}
				}
			case *ast.CompositeLit:
				if t := info.TypeOf(q); t == nil || !types.Identical(t, owner) {
					continue
				}
				// Only the single explicitly boxed writer and the zero
				// scratch in a fresh addressed encoder are in scope.
				host := fixtureOuter(q, parents)
				addr, _ := parents[host].(*ast.UnaryExpr)
				if addr == nil || addr.Op != token.AND || addr.X != host || len(q.Elts) != 1 {
					return nil
				}
				ptr := fixtureOuter(addr, parents)
				invoke, _ := parents[ptr].(*ast.SelectorExpr)
				if invoke == nil || invoke.X != ptr || !encoderWriterCallThroughOwner(info, invoke, parents, owner) {
					return nil
				}
				init, _ := q.Elts[0].(*ast.KeyValueExpr)
				if init == nil {
					return nil
				}
				key, _ := ast.Unparen(init.Key).(*ast.Ident)
				if key == nil || info.Uses[key] != w {
					return nil
				}
				box := encoderWriterBox(info, p.Type, w, init.Value)
				if box.family == 0 || box.family == encoderWriterLocal && plan.local != nil && plan.local != box.concrete {
					return nil
				}
				if box.family == encoderWriterLocal {
					plan.local = box.concrete
				}
				plan.boxes[q] = box
				families[box.family] = true
			case *ast.SelectorExpr:
				s := info.Selections[q]
				if s == nil || s.Obj() != w {
					continue
				}
				if s.Kind() != types.FieldVal || len(s.Index()) != 1 || !encoderOwnedPtr(info.TypeOf(q.X), owner) {
					return nil
				}
				base := fixtureOuter(q, parents)
				m, _ := parents[base].(*ast.SelectorExpr)
				if m == nil || m.X != base {
					return nil
				}
				ms := info.Selections[m]
				if ms == nil || ms.Kind() != types.MethodVal || len(ms.Index()) != 1 {
					return nil
				}
				method, _ := ms.Obj().(*types.Func)
				if !methods[method] {
					return nil
				}
				fn := fixtureOuter(m, parents)
				call, _ := parents[fn].(*ast.CallExpr)
				if call == nil || call.Fun != fn || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					return nil
				}
				callSite := fixtureOuter(call, parents)
				if _, statement := parents[callSite].(*ast.ExprStmt); !statement {
					return nil
				}
				plan.calls[call] = encoderWriterCall{field: q, receiver: q.X, method: method}
				methodSeen[method] = true
			}
		}
	}
	if !families[encoderWriterBuffer] || !families[encoderWriterBuilder] || !families[encoderWriterLocal] ||
		len(methodSeen) != len(methods) {
		return nil
	}
	return plan
}

const encoderViewedBufferWrites = `
// Appended only for a read-free Encoder sink over the admitted pinned
// Buffer view layout. Do not route opaque []byte or arbitrary io.Writer
// through this known stock Buffer arm.
impl BytesBuffer {
    pub(crate) fn write_closed_encoder_byte(&self, value: u8) -> GError {
        self.0.with_mut(|b| {
            let at = b.reserve_write(1);
            b.data.set(at, value);
        });
        None
    }

    pub(crate) fn write_closed_encoder_string(&self, text: Str) -> WriteResult {
        self.0.with_mut(|b| {
            let at = b.reserve_write(text.bytes().len());
            let copied = b.data.view(Some(at), None, None).write_prefix(text.bytes());
            (copied, None)
        })
    }
}
`
