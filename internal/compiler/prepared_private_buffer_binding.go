package compiler

import (
	"go/ast"
	"go/types"
	"maps"
)

// An explicit startup transaction can ask who owns a physical bytes import
// before the ordinary emitter collects this same field. Neither preparation
// nor an import-role answer installs the field, the writer, or startup itself.
type preparedPrivateBufferBinding struct {
	c *Compiler
	p *Package
	field *types.Var
	plan *privateByteBufferFieldPlan
	imports map[*ast.ImportSpec]physicalPrivateBufferImport
	helperWrites map[*ast.CallExpr]*types.Func
}

type physicalPrivateBufferImport struct {
	file *ast.File
	binding *types.PkgName
}

func privateBufferPhysicalType(info *types.Info, x ast.Expr, want *types.Named) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil || info.Uses[s.Sel] != want.Obj() ||
		!info.Types[s].IsType() || !types.Identical(info.TypeOf(s), want) {
		return nil
	}
	id, _ := s.X.(*ast.Ident)
	if id == nil {
		return nil
	}
	binding, _ := info.Uses[id].(*types.PkgName)
	if binding == nil || binding.Imported() != want.Obj().Pkg() {
		return nil
	}
	return s
}

func privateBufferPhysicalPointerType(info *types.Info, x ast.Expr, want *types.Named) *ast.SelectorExpr {
	ptr, _ := ast.Unparen(x).(*ast.StarExpr)
	if ptr == nil {
		return nil
	}
	return privateBufferPhysicalType(info, ptr.X, want)
}

func (c *Compiler) preparePrivateBufferBinding(p *Package, owner *types.Named, field *types.Var) *preparedPrivateBufferBinding {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || owner == nil || field == nil ||
		owner.Obj().Pkg() != p.Type || owner.Obj().Parent() != p.Type.Scope() || owner.Obj().Exported() ||
		owner.TypeParams().Len() != 0 || field.Pkg() != p.Type ||
		c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" ||
		c.pkgs["bytes"] != nil || c.stdlibCallAudit != nil {
		return nil
	}
	buffer := privateStockBufferPointer(field.Type())
	if buffer == nil {
		return nil
	}
	rec, _ := owner.Underlying().(*types.Struct)
	owned := false
	if rec != nil {
		for i := range rec.NumFields() {
			owned = owned || rec.Field(i) == field
		}
	}
	if !owned {
		return nil
	}
	parents := map[ast.Node]ast.Node{}
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, f := range p.Files {
		for n, q := range parentNodes(f) {
			parents[n] = q
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				if fn, _ := p.Info.Defs[fd.Name].(*types.Func); fn != nil {
					decls[fn] = fd
				}
			}
		}
	}
	plan := planPrivateByteBufferField(p, owner, field, parents, decls)
	if plan == nil {
		return nil
	}
	ready := &preparedPrivateBufferBinding{c: c, p: p, field: field, plan: plan,
		imports: map[*ast.ImportSpec]physicalPrivateBufferImport{}, helperWrites: map[*ast.CallExpr]*types.Func{}}
	info := p.Info
	roles := map[*ast.SelectorExpr]bool{}
	lends := map[*ast.Ident]bool{}
	helpers := map[*types.Func]bool{}
	add := func(sel *ast.SelectorExpr) bool {
		if sel == nil {
			return false
		}
		roles[sel] = true
		return true
	}
	seenField, seenFactory := false, false
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			switch n := n.(type) {
			case *ast.Field:
				if len(n.Names) == 1 && info.Defs[n.Names[0]] == field {
					if seenField || !add(privateBufferPhysicalPointerType(info, n.Type, buffer)) {
						return nil
					}
					seenField = true
				}
			case *ast.CompositeLit:
				if !types.Identical(info.TypeOf(n), owner) {
					continue
				}
				key := privateBufferFactoryKey(p, n, parents, owner, field)
				if key == nil {
					return nil
				}
				pair, ok := parents[key].(*ast.KeyValueExpr)
				if !ok || pair.Key != key {
					return nil
				}
				fresh := stockCopyCall(pair.Value)
				if fresh == nil || len(fresh.Args) != 1 || !add(privateBufferPhysicalType(info, fresh.Args[0], buffer)) {
					return nil
				}
				seenFactory = true
			case *ast.SelectorExpr:
				m := info.Selections[n]
				if m == nil || m.Obj() != field {
					continue
				}
				x := fixtureOuter(n, parents)
				call, _ := parents[x].(*ast.CallExpr)
				if !privateBufferWriteHelper(p, call, x, decls, buffer) {
					continue
				}
				id := ast.Unparen(call.Fun).(*ast.Ident)
				fn := info.Uses[id].(*types.Func)
				lends[id], helpers[fn] = true, true
				d := decls[fn]
				t := d.Type.Params.List[0]
				if len(t.Names) != 1 || info.Defs[t.Names[0]] != fn.Type().(*types.Signature).Params().At(0) ||
					!add(privateBufferPhysicalPointerType(info, t.Type, buffer)) {
					return nil
				}
				stmt := d.Body.List[0]
				if guarded, ok := stmt.(*ast.IfStmt); ok {
					stmt = guarded.Body.List[0]
				}
				write := stockCopyExpression(stmt)
				_, method := privateStockBufferMethod(info, write, buffer)
				if method == nil {
					return nil
				}
				ready.helperWrites[write] = method
			}
		}
	}
	if !seenField || !seenFactory {
		return nil
	}
	// These helper methods may be invoked only through the checked
	// same-field loans, not a captured value or an unrelated owner.
	for id, obj := range info.Uses {
		if fn, ok := obj.(*types.Func); ok && helpers[fn] && !lends[id] {
			return nil
		}
	}
	// All physical qualifier uses in a proposed binding must be covered.
	// Other bytes imports in the same package (for instance a Reader) are
	// separate specs and receive no permission from this field ticket.
	accounted := map[*ast.SelectorExpr]bool{}
	for _, f := range p.Files {
		for _, spec := range f.Imports {
			binding := checkedInitImport(p, spec)
			if binding == nil || binding.Imported() != buffer.Obj().Pkg() ||
				spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
				continue
			}
			var parts []*ast.SelectorExpr
			bad := false
			for n := range ast.Preorder(f) {
				id, ok := n.(*ast.Ident)
				if !ok || info.Uses[id] != binding {
					continue
				}
				s, _ := parents[id].(*ast.SelectorExpr)
				if s == nil || s.X != id || !roles[s] {
					bad = true
					break
				}
				parts = append(parts, s)
			}
			if bad || len(parts) == 0 {
				continue
			}
			for _, s := range parts {
				if accounted[s] {
					return nil
				}
				accounted[s] = true
			}
			ready.imports[spec] = physicalPrivateBufferImport{f, binding}
		}
	}
	if len(accounted) != len(roles) || !pinnedNativeStartupBufferMarshal(c.heapGoRoot) {
		return nil
	}
	return ready
}

func (q *preparedPrivateBufferBinding) ownsImport(c *Compiler, p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || q.c != c || q.p != p {
		return false
	}
	want, ok := q.imports[spec]
	return ok && want.file == f && checkedInitImport(p, spec) == want.binding
}

// This certificate is not an installation. The startup owner must still
// validate the concrete Writer consumers, ordinary data, and initializers
// before allowing the same retained body to render. After collection the
// capacity/content guard can additionally cross-check the exact sink.
func (q *preparedPrivateBufferBinding) ownsCollectedWrite(c *Compiler, p *Package, call *ast.CallExpr) bool {
	if q == nil || q.c != c || q.p != p || !c.usesByteBufferViews {
		return false
	}
	current := c.privateByteBufferFields[q.field]
	fn := q.helperWrites[call]
	if current == nil || fn == nil || !maps.Equal(q.plan.writes, current.writes) ||
		!maps.Equal(q.plan.orderReads, current.orderReads) {
		return false
	}
	_, actual := privateStockBufferMethod(p.Info, call, privateStockBufferPointer(q.field.Type()))
	return actual == fn
}

// Cross-check the same physical field and all recorded source order
// observations while the application remains uninstalled. This is the
// concrete collection from the actual ordinary compiler scanner, not a
// Boolean promise or a second bytes provider.
func (q *preparedPrivateBufferBinding) matchesPreparedCollection(c *Compiler, p *Package,
	collected *preparedPrivateByteBufferCollection,
) bool {
	if q == nil || c == nil || q.c != c || p != q.p || q.plan == nil ||
		collected == nil || collected.c != c {
		return false
	}
	active := collected.fields[q.field]
	if active == nil || !maps.Equal(q.plan.writes, active.writes) ||
		!maps.Equal(q.plan.orderReads, active.orderReads) {
		return false
	}
	for call, method := range active.writes {
		if collected.writes[call] != method { return false }
	}
	for call := range active.orderReads {
		if !collected.orderReads[call] { return false }
	}
	for call, method := range q.helperWrites {
		if collected.writes[call] != method { return false }
		_, actual := privateStockBufferMethod(p.Info, call, privateStockBufferPointer(q.field.Type()))
		if actual != method { return false }
	}
	for spec, binding := range q.imports {
		if !q.ownsImport(c,p,binding.file,spec) { return false }
	}
	return true
}
