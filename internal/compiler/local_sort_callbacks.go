package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const localSortCallbackFeature = "lexical slices.SortFunc callbacks and records"

func (c *Compiler) sortFuncExtensionGraph() bool {
	return len(c.sortClosureRefs) != 0 || len(c.sortLocalRecords) != 0
}

func localSortRecord(t types.Type, p *Package) *types.Named {
	n, ok := t.(*types.Named)
	if !ok || n.TypeParams().Len() != 0 || n.TypeArgs().Len() != 0 {
		return nil
	}
	o := n.Obj()
	if o.Pkg() != p.Type || o.Parent() == p.Type.Scope() || testPrintRecord(n) == nil ||
		types.NewMethodSet(types.NewPointer(n)).Len() != 0 {
		return nil
	}
	return n
}

func (c *Compiler) collectLocalSortCallbacks() {
	if c.pkgs["slices"] != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.ForTest != "" || c.testOnly[path] {
			continue
		}
		hasSlices := false
		for _, imp := range p.Type.Imports() {
			hasSlices = hasSlices || imp.Path() == "slices"
		}
		if !hasSlices {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				c.collectSortWithinFunction(p, fn)
			}
		}
	}
}

func (c *Compiler) collectSortWithinFunction(p *Package, fn *ast.FuncDecl) {
	// Binders are local immutable short declarations in this function,
	// never function parameters, nested closures, fields, or package slots.
	// The existing closure plan checks all uses and catches any rebind,
	// escape, capture-shadowing or aliased slot it cannot lower.
	bound := make(map[*types.Var]*ast.FuncLit)
	recs := make(map[*types.Named]bool)
	for _, s := range fn.Body.List {
		switch d := s.(type) {
		case *ast.AssignStmt:
			if d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
				continue
			}
			id, ok := d.Lhs[0].(*ast.Ident)
			lit, exact := ast.Unparen(d.Rhs[0]).(*ast.FuncLit)
			if ok && exact {
				if v, ok := p.Info.Defs[id].(*types.Var); ok {
					bound[v] = lit
				}
			}
		case *ast.DeclStmt:
			g, ok := d.Decl.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE || len(g.Specs) != 1 {
				continue
			}
			s := g.Specs[0].(*ast.TypeSpec)
			if _, direct := s.Type.(*ast.StructType); !direct || s.Assign.IsValid() || s.TypeParams != nil {
				continue
			}
			if n := localSortRecord(p.Info.Defs[s.Name].Type(), p); n != nil {
				recs[n] = true
			}
		}
	}

	ast.Inspect(fn.Body, func(x ast.Node) bool {
		if _, nested := x.(*ast.FuncLit); nested {
			return false
		}
		s, ok := x.(*ast.ExprStmt)
		if !ok {
			return true
		}
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() {
			return true
		}
		id := standardExactSlices(p, call)
		if id == nil || id.Name != "SortFunc" {
			return true
		}
		obj, ok := p.Info.Uses[id].(*types.Func)
		inst, instantiated := p.Info.Instances[id]
		if !ok || obj.Pkg().Scope().Lookup("SortFunc") != obj || !instantiated || inst.TypeArgs.Len() != 2 {
			return true
		}
		sl, ok := types.Unalias(inst.TypeArgs.At(0)).(*types.Slice)
		elem := inst.TypeArgs.At(1)
		if !ok || !types.Identical(sl.Elem(), elem) {
			return true
		}
		record, _ := elem.(*types.Named)
		scalar := types.Identical(elem, types.Typ[types.Int]) || types.Identical(elem, types.Typ[types.String])
		if !scalar && !recs[record] {
			return true
		}
		x = ast.Unparen(call.Args[1])
		lit, literal := x.(*ast.FuncLit)
		ref, isRef := x.(*ast.Ident)
		if isRef {
			v, _ := p.Info.ObjectOf(ref).(*types.Var)
			lit = bound[v]
		}
		if lit == nil || !isRef && !literal || !exactLocalSortSignature(p.Info.TypeOf(lit), elem) {
			return true
		}
		if isRef {
			if c.sortClosureRefs == nil {
				c.sortClosureRefs = make(map[*ast.Ident]*ast.CallExpr)
			}
			c.sortClosureRefs[ref] = call
		}
		if recs[record] {
			if c.sortRecordCalls == nil {
				c.sortRecordCalls = make(map[*ast.CallExpr]*types.Named)
				c.sortLocalRecords = make(map[*types.Named]bool)
			}
			c.sortRecordCalls[call] = record
			c.sortLocalRecords[record] = true
		}
		return true
	})
}

func exactLocalSortSignature(t, elem types.Type) bool {
	s, ok := t.(*types.Signature)
	if !ok || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
		return false
	}
	for i := 0; i < 2; i++ {
		p := s.Params().At(i)
		if p.Name() == "" || p.Name() == "_" || !types.Identical(p.Type(), elem) {
			return false
		}
	}
	return true
}

func (e Emitter) isLocalSortClosureRef(id *ast.Ident) bool {
	return e.production() && e.genericName == "" && e.c.sortClosureRefs[id] != nil
}

func (e Emitter) emitBoundSortClosure(call *ast.CallExpr, st types.Type) string {
	id, ok := ast.Unparen(call.Args[1]).(*ast.Ident)
	if !ok || !e.isLocalSortClosureRef(id) || e.c.sortClosureRefs[id] != call {
		return ""
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	if lit := e.closures[v]; lit == nil || !exactLocalSortSignature(e.p.Info.TypeOf(lit), st.Underlying().(*types.Slice).Elem()) {
		e.reject(id, "slices.SortFunc bound comparator must be a checked local closure")
	}
	e.c.usesSlicesSort, e.c.usesLocalSortExtension = true, true
	// Hold the staged copy of the Go slice header, not a Rust borrow of
	// its backing. A short mutable borrow of the existing Rust closure
	// preserves one callback object across multiple sorts and direct calls.
	return "{ let _g_sort_slice = " + e.eval(call.Args[0], st) + "; crate::go_slices::sort_func(_g_sort_slice, &mut " + e.object(v, v.Name()) + "); }"
}

func (e Emitter) sortLocalRecord(t types.Type) *types.Named {
	n, ok := t.(*types.Named)
	if ok && e.production() && e.genericName == "" && e.c.sortLocalRecords[n] {
		return n
	}
	return nil
}

func (e Emitter) sortLocalTypeDecl(g *ast.GenDecl) bool {
	if len(g.Specs) != 1 {
		return false
	}
	d := g.Specs[0].(*ast.TypeSpec)
	return e.sortLocalRecord(e.p.Info.Defs[d.Name].Type()) != nil
}

func (e Emitter) emitSortRecordPrint(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.genericName != "" || len(n.Args) != 1 || n.Ellipsis.IsValid() ||
		!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, n)) {
		return ""
	}
	t := e.p.Info.TypeOf(n.Args[0])
	sl, ok := t.(*types.Slice)
	if !ok || e.sortLocalRecord(sl.Elem()) == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "{ let _g_record_values = %s; let mut _g_record_out = vec![b'[' ]; ", e.eval(n.Args[0], t))
	b.WriteString("_g_record_values.with_values(|_g_values| { for (_g_i, _g_record) in _g_values.iter().enumerate() { if _g_i != 0 { _g_record_out.push(b' '); } ")
	recordStdoutRow(&b, sl.Elem().Underlying().(*types.Struct))
	b.WriteString("} }); _g_record_out.extend_from_slice(b\"]\\n\"); use std::io::Write as _; let _ = std::io::stdout().lock().write_all(&_g_record_out); }\n")
	return b.String()
}
