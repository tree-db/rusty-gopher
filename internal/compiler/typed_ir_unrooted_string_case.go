package compiler

import (
	"go/ast"
	"go/types"
	"maps"
)

// This receipt belongs only to the checked source census. In particular,
// its origin and SDK proof cannot authorize a physical string operation.
type typedIRUnrootedStringCase struct {
	origin *types.Func
	sites  map[*ast.Ident]typedIRUnrootedCaseCall
	decls  map[*types.Func]*ast.FuncDecl
	edges  map[*ast.Ident]typedIRUnrootedCaseCall
	source typedIRStringCaseSource
}

type typedIRUnrootedCaseCall struct {
	caller    *types.Func
	callee    *types.Func
	expr      *ast.CallExpr
	qualifier *types.PkgName
	argument  ast.Expr // exact ToLower argument, nil on local call edges
}

func (proof *typedIRUnrootedStringCase) sameCensus(actual *typedIRUnrootedStringCase) bool {
	if proof == nil || actual == nil {
		return proof == actual
	}
	return proof.origin == actual.origin && maps.Equal(proof.sites, actual.sites) &&
		maps.Equal(proof.decls, actual.decls) && maps.Equal(proof.edges, actual.edges)
}

// Check the entire selected package inventory, including unlowered files,
// declarations and initializers. If any object fact is absent, an apparently
// unreferenced declaration cannot serve as a seed for the proof.
func (s *typedIRStringIndexProvider) unrootedStringCase(checked map[*ast.Ident]bool) (*typedIRUnrootedStringCase, *ast.Ident) {
	p := s.program
	if len(p.Packages) != 2 {
		return nil, nil
	}
	source := p.Packages[1].Source
	if source == nil || source.Info == nil || source.Type == nil || !s.owners[source.Type] {
		return nil, nil
	}
	info := source.Info
	lower, _ := s.origin.Pkg().Scope().Lookup("ToLower").(*types.Func)
	if !typedIRStringCaseSignature(lower) {
		return nil, nil
	}

	// Most graphs have no unproved case use. Walk the active AST to detect
	// a missing binding as well as an unclaimed checked use.
	var first, missing *ast.Ident
	for _, file := range source.Files {
		if file == nil {
			continue
		}
		for n := range ast.Preorder(file) {
			id, ok := n.(*ast.Ident)
			if !ok || id.Name != lower.Name() || checked[id] {
				continue
			}
			if info.Uses[id] == lower {
				first = earlierTypedIRStringUse(first, id)
			} else if info.Uses[id] == nil {
				if _, defined := info.Defs[id]; !defined {
					missing = earlierTypedIRStringUse(missing, id)
				}
			}
		}
	}
	if first == nil || missing != nil {
		return nil, missing
	}

	if s.bindings == nil || s.bindings.Program != p || s.bindings.Graph == nil {
		return nil, nil
	}
	g := s.bindings.Graph
	if g.expanded != len(g.instances) || g.packages[source.Type] != source ||
		!typedIRUnrootedCaseInventory(p, source) {
		return nil, nil
	}
	physical := map[*types.Func]bool{}
	for _, fn := range p.Functions {
		if fn == nil {
			return nil, nil
		}
		if obj, ok := s.symbol(fn.Symbol).(*types.Func); ok {
			physical[obj.Origin()] = true
		}
	}
	for _, instance := range g.instances {
		if instance == nil || instance.Origin == nil && !instance.InitOwner {
			return nil, nil
		}
		if instance.Origin != nil {
			physical[instance.Origin.Origin()] = true
		}
	}
	for _, root := range p.TestRoots {
		if root.Object == nil {
			return nil, nil
		}
		physical[root.Object.Origin()] = true
	}

	candidates := map[*types.Func]*ast.FuncDecl{}
	for _, file := range source.Files {
		for _, declaration := range file.Decls {
			decl, ok := declaration.(*ast.FuncDecl)
			if !ok || decl.Recv != nil || decl.Body == nil {
				continue
			}
			fn, _ := info.Defs[decl.Name].(*types.Func)
			if fn == nil || fn.Origin() != fn || fn.Pkg() != source.Type || fn.Exported() ||
				fn.Name() == "_" || fn.Name() == "init" || fn.Name() == "main" ||
				source.Type.Scope().Lookup(fn.Name()) != fn || physical[fn] || len(g.byOrigin[fn]) != 0 {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.Recv() != nil || typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 {
				continue
			}
			if g.decls[fn] != (typedIRDeclaration{p: source, decl: decl}) || candidates[fn] != nil {
				return nil, nil
			}
			candidates[fn] = decl
		}
	}

	direct := map[*ast.Ident]typedIRUnrootedCaseCall{}
	for fn, decl := range candidates {
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
				// Uses in these bodies are still in the package census.
				return false
			case *ast.CallExpr:
				ident, row := typedIRUnrootedCaseDirectCall(info, fn, n, lower, candidates)
				if ident != nil {
					direct[ident] = row
				}
			}
			return true
		})
	}

	// Zero-incoming nodes can seed dormancy. Release each subsequent
	// candidate only after all its exact incoming calls are proved
	// dormant. An unproved caller, an escape, or a cycle cannot release it.
	incoming := map[*types.Func][]*ast.Ident{}
	outgoing := map[*types.Func][]*types.Func{}
	pending := map[*types.Func]int{}
	blocked := map[*types.Func]bool{}
	for id, obj := range info.Uses {
		fn, ok := obj.(*types.Func)
		if !ok || candidates[fn.Origin()] == nil {
			continue
		}
		target := fn.Origin()
		row, ok := direct[id]
		if !ok || row.callee != target {
			blocked[target] = true
			continue
		}
		incoming[target] = append(incoming[target], id)
		outgoing[row.caller] = append(outgoing[row.caller], target)
		pending[target]++
	}
	var queue []*types.Func
	for fn := range candidates {
		if !blocked[fn] && pending[fn] == 0 {
			queue = append(queue, fn)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, target := range outgoing[queue[i]] {
			pending[target]--
			if pending[target] == 0 && !blocked[target] {
				queue = append(queue, target)
			}
		}
	}
	closed := map[*types.Func]bool{}
	for _, fn := range queue {
		closed[fn] = true
	}

	proof := &typedIRUnrootedStringCase{
		origin: lower,
		sites:  map[*ast.Ident]typedIRUnrootedCaseCall{},
		decls:  map[*types.Func]*ast.FuncDecl{},
		edges:  map[*ast.Ident]typedIRUnrootedCaseCall{},
	}
	// Retain only the declarations and incoming call edges needed by a
	// certified case use. Sealing checks edge identities even if all
	// callers on a newly added edge would independently be dormant.
	var needed []*types.Func
	for id, row := range direct {
		if row.callee == lower && closed[row.caller] && !checked[id] {
			proof.sites[id] = row
			needed = append(needed, row.caller)
		}
	}
	if len(needed) == 0 {
		return nil, nil
	}
	for i := 0; i < len(needed); i++ {
		fn := needed[i]
		if proof.decls[fn] != nil {
			continue
		}
		proof.decls[fn] = candidates[fn]
		for _, use := range incoming[fn] {
			edge := direct[use]
			proof.edges[use] = edge
			needed = append(needed, edge.caller)
		}
	}
	return proof, nil
}

func earlierTypedIRStringUse(first, current *ast.Ident) *ast.Ident {
	if current != nil && (first == nil || current.Pos() < first.Pos()) {
		return current
	}
	return first
}

func typedIRUnrootedCaseInventory(p *IRProgram, source *Package) bool {
	files := p.Packages[1].Files
	if len(files) == 0 || len(files) != len(source.Files) {
		return false
	}
	selected := map[*ast.File]bool{}
	for _, id := range files {
		if id == 0 || int(id) >= len(p.Files) {
			return false
		}
		file := p.Files[id]
		if file.ID != id || file.Package != p.Packages[1].ID || file.AST == nil || selected[file.AST] {
			return false
		}
		selected[file.AST] = true
	}

	info := source.Info
	uses := map[*ast.Ident]bool{}
	for _, file := range source.Files {
		if !selected[file] {
			return false
		}
		delete(selected, file)
		for n := range ast.Preorder(file) {
			id, ok := n.(*ast.Ident)
			if !ok {
				continue
			}
			if obj := info.Uses[id]; obj != nil {
				if uses[id] || obj.Name() != id.Name {
					return false
				}
				uses[id] = true
			} else if _, defined := info.Defs[id]; !defined && id.Name != "_" {
				return false
			}
		}
	}
	return len(uses) == len(info.Uses)
}

func typedIRUnrootedCaseDirectCall(info *types.Info, caller *types.Func, call *ast.CallExpr,
	lower *types.Func, candidates map[*types.Func]*ast.FuncDecl) (*ast.Ident, typedIRUnrootedCaseCall) {
	var id *ast.Ident
	row := typedIRUnrootedCaseCall{caller: caller, expr: call}
	switch target := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = target
	case *ast.SelectorExpr:
		qualifier, ok := ast.Unparen(target.X).(*ast.Ident)
		if !ok || info.Selections[target] != nil {
			return nil, row
		}
		row.qualifier, _ = info.Uses[qualifier].(*types.PkgName)
		if row.qualifier == nil || row.qualifier.Imported() != lower.Pkg() {
			return nil, row
		}
		id = target.Sel
	default:
		return nil, row
	}

	callee, _ := info.Uses[id].(*types.Func)
	callType := info.TypeOf(call.Fun)
	if callee == nil || callType == nil || !types.Identical(callType, callee.Type()) {
		return nil, row
	}
	row.callee = callee
	if callee == lower {
		resultType := info.TypeOf(call)
		if call.Ellipsis.IsValid() || len(call.Args) != 1 || resultType == nil || !types.Identical(resultType, types.Typ[types.String]) {
			return nil, row
		}
		row.argument = ast.Unparen(call.Args[0])
		argType := info.TypeOf(row.argument)
		if argType == nil || !types.Identical(argType, types.Typ[types.String]) && !types.Identical(argType, types.Typ[types.UntypedString]) {
			return nil, row
		}
	} else if row.qualifier != nil || candidates[callee] == nil {
		return nil, row
	}
	return id, row
}
