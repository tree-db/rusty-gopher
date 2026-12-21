package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const localIntMatrixTestTableFeature = "local read-only integer matrix test table"

func intTestTableMatrixDepth(t types.Type) int {
	s, ok := t.(*types.Slice)
	if !ok {
		return 0
	}
	if s.Elem() == types.Typ[types.Int] {
		return 1
	}
	if row, ok := s.Elem().(*types.Slice); ok && row.Elem() == types.Typ[types.Int] {
		return 2
	}
	return 0
}

// Compile-time scalars and fresh literal slice rows only. In particular the
// anonymous test record never acquires a matrix alias from another binding.
func intTestTableMatrixLiteral(info *types.Info, x ast.Expr, depth int) bool {
	x = ast.Unparen(x)
	if id, ok := x.(*ast.Ident); ok && info.Uses[id] == types.Universe.Lookup("nil") {
		return true
	}
	lit, ok := x.(*ast.CompositeLit)
	if !ok || intTestTableMatrixDepth(info.TypeOf(lit)) != depth {
		return false
	}
	for _, item := range lit.Elts {
		if depth == 2 {
			if !intTestTableMatrixLiteral(info, item, 1) {
				return false
			}
		} else if v := info.Types[item].Value; v == nil || v.Kind() != constant.Int {
			return false
		}
	}
	return true
}

func (e Emitter) intTestTableLiteral(root *ast.FuncDecl, lit *ast.CompositeLit) (*types.Struct, *types.Var, *localIntMatrixInput) {
	info := e.p.Info
	table, ok := info.TypeOf(lit).(*types.Slice)
	if !ok || len(lit.Elts) == 0 {
		return nil, nil, nil
	}
	row, ok := table.Elem().(*types.Struct)
	if !ok {
		return nil, nil, nil
	}
	var matrix *types.Var
	var input *localIntMatrixInput
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil, nil, nil
		}
		switch f.Type() {
		case types.Typ[types.Bool], types.Typ[types.Int], types.Typ[types.String]:
		default:
			if intTestTableMatrixDepth(f.Type()) == 2 {
				if matrix != nil {
					return nil, nil, nil
				}
				matrix = f
			} else {
				if input != nil {
					return nil, nil, nil
				}
				input = e.localIntMatrixInput(root, lit, f)
				if input == nil {
					return nil, nil, nil
				}
			}
		}
	}
	if matrix == nil {
		return nil, nil, nil
	}
	for _, item := range lit.Elts {
		entry, ok := ast.Unparen(item).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(entry), row) {
			return nil, nil, nil
		}
		inputFound := false
		for i, x := range entry.Elts {
			var field *types.Var
			if kv, keyed := x.(*ast.KeyValueExpr); keyed {
				id, ok := kv.Key.(*ast.Ident)
				if !ok {
					return nil, nil, nil
				}
				field, _ = info.Uses[id].(*types.Var)
				x = kv.Value
			} else {
				field = row.Field(i)
			}
			if field == matrix {
				if !intTestTableMatrixLiteral(info, x, 2) {
					return nil, nil, nil
				}
			} else if input != nil && field == input.outer {
				if inputFound || !input.literal(info, x) {
					return nil, nil, nil
				}
				inputFound = true
			} else if field == nil || info.Types[x].Value == nil {
				return nil, nil, nil
			}
		}
		if input != nil && !inputFound {
			return nil, nil, nil
		}
	}
	return row, matrix, input
}

type localIntTableRead struct {
	e       Emitter
	parents map[ast.Node]ast.Node
	inTest  bool
}

// Verify each use of the exact binding. A fresh range slot is checked in its
// own body before its source can be admitted; no slice aliases are inferred.
func (p localIntTableRead) uses(body ast.Node, v *types.Var, read func(ast.Expr) bool) bool {
	info := p.e.p.Info
	safe := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !safe {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == v {
			x := fixtureOuter(id, p.parents)
			if p.inTest {
				safe = p.e.mixedFixtureBodyUse(x, p.parents)
			} else {
				safe = runeFixtureScoped(x, p.parents)
			}
			safe = safe && read(x)
		}
		return safe
	})
	return safe
}

func (p localIntTableRead) freshRange(r *ast.RangeStmt, x ast.Expr, read func(ast.Expr) bool) bool {
	info := p.e.p.Info
	if !runeFixtureFreshRange(info, r, x) {
		return false
	}
	id, ok := r.Value.(*ast.Ident)
	if !ok || id.Name == "_" {
		return true
	}
	v, _ := info.Defs[id].(*types.Var)
	return v != nil && p.uses(r.Body, v, read)
}

func (p localIntTableRead) slice(x ast.Expr, depth int, directCall bool) bool {
	if depth == 0 {
		return runeFixtureValueRead(x, p.parents)
	}
	switch n := p.parents[x].(type) {
	case *ast.IndexExpr:
		return n.X == x && p.slice(fixtureOuter(n, p.parents), depth-1, false)
	case *ast.RangeStmt:
		return p.freshRange(n, x, func(y ast.Expr) bool { return p.slice(y, depth-1, false) })
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() || len(n.Args) != 1 || n.Args[0] != x {
			return false
		}
		if fixtureBuiltin(p.e.p, n, "len") {
			return true
		}
		if !directCall || !p.inTest || depth != 2 {
			return false
		}
		fn, _ := runeFixturePrivateFunc(p.e.p, n.Fun)
		if fn == nil {
			return false
		}
		s := fn.Type().(*types.Signature)
		if s.Variadic() || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Params().Len() != 1 ||
			intTestTableMatrixDepth(s.Params().At(0).Type()) != 2 || s.Results().Len() != 1 {
			return false
		}
		result := s.Results().At(0).Type()
		if result != types.Typ[types.Int] && result != types.Typ[types.Bool] {
			return false
		}
		f := p.e.localBody(fn)
		if f == nil {
			return false
		}
		consumer := localIntTableRead{e: p.e, parents: parentNodes(f.Body)}
		return consumer.uses(f.Body, s.Params().At(0), func(y ast.Expr) bool { return consumer.slice(y, 2, false) })
	}
	return false
}

func (e Emitter) localIntMatrixTestTables(f *ast.FuncDecl) []*types.Struct {
	var accepted []*types.Struct
	var proof localIntTableRead
	var root *types.Var
	if testingParam(e.p, f, "T") {
		root = e.p.Info.Defs[f.Name].Type().(*types.Signature).Params().At(0)
	}
	for _, stmt := range f.Body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, ident := a.Lhs[0].(*ast.Ident)
		lit, literal := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
		if !ident || id.Name == "_" || !literal {
			continue
		}
		table, _ := e.p.Info.Defs[id].(*types.Var)
		row, matrix, input := e.intTestTableLiteral(f, lit)
		if table == nil || row == nil {
			continue
		}
		if proof.parents == nil {
			proof = localIntTableRead{e: e, parents: parentNodes(f.Body), inTest: true}
		}
		matrixRead, inputRead := false, false
		var sinks map[*ast.CallExpr]localIntMatrixRowSink
		if proof.uses(f.Body, table, func(x ast.Expr) bool {
			r, ok := proof.parents[x].(*ast.RangeStmt)
			return ok && proof.freshRange(r, x, func(y ast.Expr) bool {
				sel, ok := proof.parents[y].(*ast.SelectorExpr)
				if !ok || sel.X != y {
					return false
				}
				s := e.p.Info.Selections[sel]
				if s == nil || s.Kind() != types.FieldVal || s.Indirect() || len(s.Index()) != 1 {
					return false
				}
				z := fixtureOuter(sel, proof.parents)
				if s.Obj() == matrix {
					if proof.slice(z, 2, true) {
						matrixRead = true
						return true
					}
					call, sink := e.checkLocalIntMatrixRowSink(z, proof.parents, root, row)
					if call == nil {
						return false
					}
					if sinks == nil {
						sinks = map[*ast.CallExpr]localIntMatrixRowSink{}
					}
					sinks[call], matrixRead = sink, true
					return true
				}
				if input != nil && s.Obj() == input.outer {
					if !input.read(proof, z, root) {
						return false
					}
					inputRead = true
					return true
				}
				return runeFixtureValueRead(z, proof.parents)
			})
		}) && matrixRead && (input == nil || inputRead && input.closed(e.p.Info, f.Body)) {
			accepted = append(accepted, row)
			if input != nil {
				if e.c.localIntMatrixInputRecords == nil {
					e.c.localIntMatrixInputRecords = map[*types.Named]*types.Struct{}
				}
				e.c.localIntMatrixInputRecords[input.named] = input.record
			}
			for call, sink := range sinks {
				if e.c.localIntMatrixRowSinks == nil {
					e.c.localIntMatrixRowSinks = map[*ast.CallExpr]localIntMatrixRowSink{}
				}
				e.c.localIntMatrixRowSinks[call] = sink
			}
		}
	}
	return accepted
}

func (c *Compiler) collectLocalIntMatrixTestTables() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil || !testingParam(p, f, "T") {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if !c.testRoots[fn] {
					continue
				}
				for _, row := range e.localIntMatrixTestTables(f) {
					if c.localIntMatrixTestRows == nil {
						c.localIntMatrixTestRows = map[*types.Struct]bool{}
					}
					c.localIntMatrixTestRows[row] = true
				}
			}
		}
	}
}
