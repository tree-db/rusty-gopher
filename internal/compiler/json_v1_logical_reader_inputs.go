package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Whole producer-side input route proof for the exact owned pull. The five
// original factory choices remain genuine source operations; proving their
// input provenance does not implement those operations or select one option.
type logicalDecoderReaderInputs struct {
	pull        *logicalDecoderFieldTicket
	holder      *liveFileOrTeePlan
	files       *nativeInputOriginLedger
	chooser     *ast.FuncDecl
	choice      *types.Var
	alternates  map[*ast.AssignStmt]*types.Func
	localText   map[*ast.CallExpr]*ast.CallExpr
	lease       map[*ast.CallExpr]provedInputSeed
	openRoute   map[*ast.CallExpr]*types.Func
	inherited   *ast.CallExpr
	forwarded   *ast.CallExpr
	// The same Reader constructor also feeds another genuine frontend.
	// No JSON runtime proof discharges that frontend's own requirement.
	additionalHolders map[*types.Func]*ast.CallExpr
}

func logicalDecoderFactoryAssign(info *types.Info, stmt ast.Stmt, slot *types.Var, pkg *types.Package) (*ast.AssignStmt, *types.Func) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		logicalID(info, a.Lhs[0], false) != slot {
		return nil, nil
	}
	f, _ := logicalID(info, a.Rhs[0], false).(*types.Func)
	if f == nil || f.Pkg() != pkg || f.Exported() || !types.Identical(f.Type(), slot.Type()) {
		return nil, nil
	}
	return a, f
}

func logicalDecoderChooserCases(p *Package, s *ast.SwitchStmt, target *types.Var) map[*ast.AssignStmt]*types.Func {
	if s == nil || s.Init != nil || s.Tag != nil || s.Body == nil {
		return nil
	}
	rows := map[*ast.AssignStmt]*types.Func{}
	fallback := false
	var use func(ast.Stmt, bool) bool
	use = func(q ast.Stmt, allowSplit bool) bool {
		if a, fn := logicalDecoderFactoryAssign(p.Info, q, target, p.Type); a != nil {
			rows[a] = fn
			return true
		}
		cond, _ := q.(*ast.IfStmt)
		if !allowSplit || cond == nil || cond.Init != nil || cond.Body == nil || len(cond.Body.List) != 1 {
			return false
		}
		alt, _ := cond.Else.(*ast.BlockStmt)
		return alt != nil && len(alt.List) == 1 &&
			use(cond.Body.List[0], false) && use(alt.List[0], false)
	}
	for _, stmt := range s.Body.List {
		arm, _ := stmt.(*ast.CaseClause)
		if arm == nil || len(arm.Body) != 1 || !use(arm.Body[0], true) {
			return nil
		}
		if len(arm.List) == 0 {
			if fallback {
				return nil
			}
			fallback = true
		}
	}
	if !fallback {
		return nil
	}
	return rows
}

func logicalDecoderKnownLease(info *types.Info, x ast.Expr, known map[*ast.SelectorExpr]provedInputSeed) provedInputSeed {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || logicalNominal(info.TypeOf(s), "io", "Reader") == nil {
		return 0
	}
	role := known[s]
	if role & ^(inputInheritedLease|inputClosedMemoryReader) != 0 {
		return 0
	}
	return role
}

// Supply the preflight facts from the same checked source graph: both the
// File-or-Tee readers and the borrowed stdio binding must already be exact.
// This does not grant Reader closure to arbitrary locals or direct inputs.
func proveLogicalDecoderReaderInputs(p *Package, field *logicalDecoderFieldTicket, holder *liveFileOrTeePlan,
	files *nativeInputOriginLedger, known map[*ast.SelectorExpr]provedInputSeed) *logicalDecoderReaderInputs {
	if p == nil || p.Info == nil || p.Type == nil || field == nil || field.readerCtor == nil || len(field.producers) != 2 ||
		holder == nil || holder.owner != field.reader || holder.fileResult == nil || holder.teeResult == nil ||
		files == nil || files.factory == nil || files.readerFactory == nil || len(files.seed) == 0 || len(known) == 0 {
		return nil
	}
	info := p.Info
	out := &logicalDecoderReaderInputs{pull: field, holder: holder, files: files,
		localText: make(map[*ast.CallExpr]*ast.CallExpr), lease: make(map[*ast.CallExpr]provedInputSeed),
		openRoute: make(map[*ast.CallExpr]*types.Func), additionalHolders: make(map[*types.Func]*ast.CallExpr)}
	parents := make(map[ast.Node]ast.Node)
	for _, f := range p.Files {
		for node, up := range parentNodes(f) {
			parents[node] = up
		}
	}
	ownerOf := func(n ast.Node) *ast.FuncDecl {
		for ; n != nil; n = parents[n] {
			if d, ok := n.(*ast.FuncDecl); ok {
				return d
			}
		}
		return nil
	}
	owner := ownerOf(holder.fileResult)
	if owner == nil || ownerOf(holder.teeResult) != owner || info.Defs[owner.Name] != field.readerCtor {
		return nil
	}
	for fn, s := range field.producers {
		for _, id := range s.factoryUses {
			if info.Uses[id] != fn {
				return nil
			}
			host := fixtureOuter(id, parents)
			switch use := parents[host].(type) {
			case *ast.CallExpr:
				if use.Ellipsis.IsValid() {
					return nil
				}
				if use.Fun == host && len(use.Args) == 2 {
					constructor := logicalCall(use.Args[0])
					if logicalStockFunc(info, constructor, "strings", "NewReader") == nil ||
						len(constructor.Args) != 1 || !liveFileStockPtr(info.TypeOf(constructor), "strings", "Reader") ||
						!types.Identical(info.TypeOf(constructor.Args[0]), types.Typ[types.String]) {
						return nil
					}
					out.localText[use] = constructor
				} else if logicalID(info, use.Fun, false) == files.factory &&
					len(use.Args) == 3 && use.Args[0] == host {
					role, seen := files.seed[use]
					if !seen {
						return nil
					}
					out.openRoute[use], out.lease[use] = fn, role
				} else {
					return nil
				}
			case *ast.AssignStmt:
				if use.Tok != token.ASSIGN || len(use.Lhs) != 1 || len(use.Rhs) != 1 || use.Rhs[0] != host {
					return nil
				}
				v, _ := logicalID(info, use.Lhs[0], false).(*types.Var)
				if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
					!types.Identical(v.Type(), files.readerFactory.Type()) || out.choice != nil && out.choice != v {
					return nil
				}
				out.choice = v
			default:
				return nil
			}
		}
	}
	if out.choice == nil {
		return nil
	}
	var decl *ast.FuncDecl
	for id, obj := range info.Defs {
		if obj == out.choice {
			for n := ast.Node(id); n != nil; n = parents[n] {
				if f, ok := n.(*ast.FuncDecl); ok {
					decl = f
					break
				}
			}
			break
		}
	}
	if decl == nil || decl.Body == nil || len(decl.Body.List) < 4 {
		return nil
	}
	choice, _ := decl.Body.List[1].(*ast.SwitchStmt)
	out.alternates = logicalDecoderChooserCases(p, choice, out.choice)
	if len(out.alternates) == 0 {
		return nil
	}
	matched := map[*types.Func]bool{}
	allowed := map[*ast.Ident]bool{}
	for bind, fn := range out.alternates {
		id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
		if id == nil || info.Uses[id] != out.choice || matched[fn] {
			return nil
		}
		matched[fn], allowed[id] = true, true
	}
	for fn := range field.producers {
		if !matched[fn] {
			return nil
		}
	}
	for id, obj := range info.Uses {
		if obj != out.choice || allowed[id] {
			continue
		}
		host := fixtureOuter(id, parents)
		call, _ := parents[host].(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() {
			return nil
		}
		switch {
		case call.Fun == host && len(call.Args) == 2 && out.inherited == nil:
			role := logicalDecoderKnownLease(info, call.Args[0], known)
			if role == 0 {
				return nil
			}
			out.inherited, out.lease[call] = call, role
		case logicalID(info, call.Fun, false) == files.factory && len(call.Args) == 3 &&
			call.Args[0] == host && out.forwarded == nil:
			role, seen := files.seed[call]
			if !seen || role == 0 || logicalDecoderKnownLease(info, call.Args[2], known) != role {
				return nil
			}
			out.forwarded, out.lease[call] = call, role
		default:
			return nil
		}
	}
	if out.inherited == nil || out.forwarded == nil || len(out.lease) != len(files.seed)+1 {
		return nil
	}
	for call := range files.seed {
		if _, ok := out.lease[call]; !ok {
			return nil
		}
	}
	// Both direct and retained factory calls receive the same typed stdin
	// field identity, not two reconstructed readers or file descriptions.
	_, direct := logicalSelector(info, out.inherited.Args[0], types.FieldVal, nil)
	_, retained := logicalSelector(info, out.forwarded.Args[2], types.FieldVal, nil)
	if direct == nil || retained == nil || direct.Obj() != retained.Obj() ||
		out.lease[out.inherited] != out.lease[out.forwarded] {
		return nil
	}
	for _, id := range field.readerUses {
		if info.Uses[id] != field.readerCtor {
			return nil
		}
		binding := fixtureOuter(id, parents)
		call, _ := parents[binding].(*ast.CallExpr)
		container := ownerOf(binding)
		if call == nil || call.Fun != binding || call.Ellipsis.IsValid() || len(call.Args) != 1 || container == nil {
			return nil
		}
		f, _ := info.Defs[container.Name].(*types.Func)
		if f == nil || !matched[f] {
			return nil
		}
		if row := field.producers[f]; row != nil {
			if row.newReader != call {
				return nil
			}
		} else {
			sig, _ := f.Type().(*types.Signature)
			if sig == nil || sig.Params().Len() != 2 || logicalID(info, call.Args[0], false) != sig.Params().At(0) ||
				out.additionalHolders[f] != nil {
				return nil
			}
			out.additionalHolders[f] = call
		}
	}
	out.chooser = decl
	return out
}
