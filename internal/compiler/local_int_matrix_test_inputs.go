package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// One lexical input wrapper is distinct from the expected matrix. The
// record's representation is admitted only after all its uses are closed.
type localIntMatrixInput struct {
	outer    *types.Var
	named    *types.Named
	record   *types.Struct
	inner    *types.Var
	mentions map[*ast.Ident]bool
	reads    map[*types.Func]bool
}

func (e Emitter) localIntMatrixInput(root *ast.FuncDecl, lit *ast.CompositeLit, outer *types.Var) *localIntMatrixInput {
	seq, ok := lit.Type.(*ast.ArrayType)
	if !ok || seq.Len != nil {
		return nil
	}
	row, ok := seq.Elt.(*ast.StructType)
	if !ok {
		return nil
	}
	named, ok := outer.Type().(*types.Named)
	if !ok {
		return nil
	}
	info := e.p.Info
	var mention *ast.Ident
	for _, f := range row.Fields.List {
		if len(f.Names) == 1 && info.Defs[f.Names[0]] == outer {
			mention, _ = ast.Unparen(f.Type).(*ast.Ident)
			break
		}
	}
	if mention == nil || info.Uses[mention] != named.Obj() {
		return nil
	}
	for _, stmt := range root.Body.List {
		if stmt.Pos() >= lit.Pos() {
			break
		}
		d, ok := stmt.(*ast.DeclStmt)
		if !ok {
			continue
		}
		g, ok := d.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.TYPE || len(g.Specs) != 1 {
			continue
		}
		sp := g.Specs[0].(*ast.TypeSpec)
		if info.Defs[sp.Name] != named.Obj() {
			continue
		}
		n, rec := lexicalTestRecordHead(e.p, sp)
		if n != named || rec == nil || rec.NumFields() != 1 || rec.Tag(0) != "" {
			return nil
		}
		field := rec.Field(0)
		if field.Embedded() || field.Name() == "_" || intTestTableMatrixDepth(field.Type()) != 2 {
			return nil
		}
		return &localIntMatrixInput{
			outer: outer, named: named, record: rec, inner: field,
			mentions: map[*ast.Ident]bool{mention: true}, reads: map[*types.Func]bool{},
		}
	}
	return nil
}

func (p *localIntMatrixInput) literal(info *types.Info, x ast.Expr) bool {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || info.TypeOf(lit) != p.named || len(lit.Elts) != 1 {
		return false
	}
	name, ok := ast.Unparen(lit.Type).(*ast.Ident)
	if !ok || info.Uses[name] != p.named.Obj() {
		return false
	}
	x = lit.Elts[0]
	if kv, ok := x.(*ast.KeyValueExpr); ok {
		id, ok := ast.Unparen(kv.Key).(*ast.Ident)
		if !ok || info.Uses[id] != p.inner {
			return false
		}
		x = kv.Value
	}
	matrix, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || !intTestTableMatrixLiteral(info, matrix, 2) {
		return false
	}
	p.mentions[name] = true
	return true
}

func (p *localIntMatrixInput) closed(info *types.Info, body *ast.BlockStmt) bool {
	safe := true
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == p.named.Obj() && !p.mentions[id] {
			safe = false
		}
		return safe
	})
	return safe
}

func (p *localIntMatrixInput) read(proof localIntTableRead, x ast.Expr, root *types.Var) bool {
	e, up := proof.e, proof.parents
	projection, ok := up[x].(*ast.SelectorExpr)
	if !ok || projection.X != x {
		return false
	}
	field := e.p.Info.Selections[projection]
	if field == nil || field.Kind() != types.FieldVal || field.Indirect() || len(field.Index()) != 1 || field.Obj() != p.inner {
		return false
	}
	x = fixtureOuter(projection, up)
	call, ok := up[x].(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 || call.Args[0] != x {
		return false
	}
	child, _ := e.localIntMatrixTestChild(call, up, root)
	if child == nil {
		return false
	}
	value := fixtureOuter(call, up)
	assignment, ok := up[value].(*ast.AssignStmt)
	if !ok || assignment.Tok != token.DEFINE || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 || assignment.Rhs[0] != value {
		return false
	}
	dst, ok := assignment.Lhs[0].(*ast.Ident)
	if !ok || dst.Name == "_" || intTestTableMatrixDepth(e.p.Info.TypeOf(dst)) != 2 || e.p.Info.Defs[dst] == nil {
		return false
	}
	fn, _ := runeFixturePrivateFunc(e.p, call.Fun)
	if fn == nil {
		return false
	}
	if safe, checked := p.reads[fn]; checked {
		return safe
	}
	p.reads[fn] = false
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		sig.Results().Len() != 1 || intTestTableMatrixDepth(sig.Params().At(0).Type()) != 2 ||
		intTestTableMatrixDepth(sig.Results().At(0).Type()) != 2 {
		return false
	}
	decl := e.localBody(fn)
	if decl == nil {
		return false
	}
	// No input or row header can be passed on, returned, or stored.
	// At scalar depth the existing proof permits ordinary value reads.
	consumer := localIntTableRead{e: e, parents: parentNodes(decl.Body)}
	safe := consumer.uses(decl.Body, sig.Params().At(0), func(y ast.Expr) bool {
		return consumer.slice(y, 2, false)
	})
	p.reads[fn] = safe
	return safe
}
