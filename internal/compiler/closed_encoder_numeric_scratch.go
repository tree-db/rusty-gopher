package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// These facts account for concrete writer operands and observable Go bounds.
// They are not permission to install the native Float or Writer runtimes.
type closedEncoderNumericScratch struct {
	owners   *closedEncoderWriterPlan
	integer  map[*ast.CallExpr]*nativeBigIntScratchConsumer
	floating map[*ast.CallExpr]*ast.SliceExpr
	bounds   map[ast.Node]bool
}

// Return the proven e.buf[:0] of the exact original receiver binding.
func encoderNumericScratchWindow(p *Package, owners *closedEncoderWriterPlan,
	owner *types.Var, x ast.Expr) *ast.SliceExpr {
	s, _ := ast.Unparen(x).(*ast.SliceExpr)
	if s == nil || s.Slice3 || s.Low != nil || s.Max != nil || !nativeBigIntConstant(p, s.High, "0") {
		return nil
	}
	f, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
	if f == nil || !p.Info.Types[f].Addressable() || nativeBigIntLocal(p, f.X, owner.Type()) != owner {
		return nil
	}
	pick := p.Info.Selections[f]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 ||
		pick.Obj() != owners.scratch || !types.Identical(pick.Recv(), owner.Type()) ||
		!goBytes(p.Info.TypeOf(s)) {
		return nil
	}
	return s
}

func exactEncoderAppendNumber(p *Package, call *ast.CallExpr, method string, params ...types.Type) bool {
	f := exactEncoderForeignFunc(p.Info, call, "strconv", method)
	if f == nil || f.Origin() != f || len(call.Args) != len(params) {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	return sig != nil && sig.Recv() == nil &&
		exactCallSignatureTypes(sig, params, []types.Type{types.NewSlice(types.Typ[types.Uint8])})
}

func encoderNumericLocal(p *Package, x ast.Expr, def bool) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	obj := p.Info.Uses[id]
	if def {
		obj = p.Info.Defs[id]
	}
	v, _ := obj.(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

func encoderNumericOp(x ast.Expr, op token.Token) *ast.BinaryExpr {
	n, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if n == nil || n.Op != op {
		return nil
	}
	return n
}

func encoderNumericAssign(s ast.Stmt, op token.Token) *ast.AssignStmt {
	n, _ := s.(*ast.AssignStmt)
	if n == nil || n.Tok != op || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil
	}
	return n
}

func encoderNumericTerms(x ast.Expr) []ast.Expr {
	if n := encoderNumericOp(x, token.LAND); n != nil {
		return append(encoderNumericTerms(n.X), encoderNumericTerms(n.Y)...)
	}
	return []ast.Expr{x}
}

func encoderNumericOffset(p *Package, x ast.Expr, n *types.Var, offset string) bool {
	b := encoderNumericOp(x, token.SUB)
	return b != nil && encoderNumericLocal(p, b.X, false) == n && nativeBigIntConstant(p, b.Y, offset)
}

func encoderNumericIndex(p *Package, x ast.Expr, bytes, n *types.Var, offset string) *ast.IndexExpr {
	i, _ := ast.Unparen(x).(*ast.IndexExpr)
	if i != nil && encoderNumericLocal(p, i.X, false) == bytes && encoderNumericOffset(p, i.Index, n, offset) {
		return i
	}
	return nil
}

// Check the exact original shortening of e-09 to e-9 on the live byte
// header. A single len, no intervening mutation and the first short-circuit
// guard prove every n-k read/store and the final [:n-1] against that header.
func encoderNumericExponentCleanup(p *Package, next ast.Stmt, buf, format *types.Var) map[ast.Node]bool {
	form, _ := next.(*ast.IfStmt)
	if form == nil || form.Init != nil || form.Else != nil || len(form.Body.List) != 1 {
		return nil
	}
	exp := encoderNumericOp(form.Cond, token.EQL)
	if exp == nil || encoderNumericLocal(p, exp.X, false) != format ||
		!nativeBigIntConstant(p, exp.Y, "101") { // 'e'
		return nil
	}
	clean, _ := form.Body.List[0].(*ast.IfStmt)
	if clean == nil || clean.Else != nil || len(clean.Body.List) != 2 {
		return nil
	}
	init := encoderNumericAssign(clean.Init, token.DEFINE)
	if init == nil {
		return nil
	}
	n := encoderNumericLocal(p, init.Lhs[0], true)
	count, _ := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if n == nil || !types.Identical(n.Type(), types.Typ[types.Int]) ||
		count == nil || count.Ellipsis.IsValid() || len(count.Args) != 1 ||
		encoderNumericLocal(p, count.Args[0], false) != buf {
		return nil
	}
	length, _ := ast.Unparen(count.Fun).(*ast.Ident)
	if length == nil || p.Info.Uses[length] != types.Universe.Lookup("len") {
		return nil
	}
	terms := encoderNumericTerms(clean.Cond)
	if len(terms) != 4 {
		return nil
	}
	lower := encoderNumericOp(terms[0], token.GEQ)
	if lower == nil || encoderNumericLocal(p, lower.X, false) != n ||
		!nativeBigIntConstant(p, lower.Y, "4") {
		return nil
	}
	edges := map[ast.Node]bool{}
	for k, row := range [][2]string{{"4", "101"}, {"3", "45"}, {"2", "48"}} {
		b := encoderNumericOp(terms[k+1], token.EQL)
		if b == nil || !nativeBigIntConstant(p, b.Y, row[1]) {
			return nil
		}
		index := encoderNumericIndex(p, b.X, buf, n, row[0])
		if index == nil {
			return nil
		}
		edges[index] = true
	}
	move := encoderNumericAssign(clean.Body.List[0], token.ASSIGN)
	cut := encoderNumericAssign(clean.Body.List[1], token.ASSIGN)
	if move == nil || cut == nil || encoderNumericLocal(p, cut.Lhs[0], false) != buf {
		return nil
	}
	dst := encoderNumericIndex(p, move.Lhs[0], buf, n, "2")
	src := encoderNumericIndex(p, move.Rhs[0], buf, n, "1")
	view, _ := ast.Unparen(cut.Rhs[0]).(*ast.SliceExpr)
	if dst == nil || src == nil || view == nil || view.Slice3 || view.Low != nil || view.Max != nil ||
		encoderNumericLocal(p, view.X, false) != buf || !encoderNumericOffset(p, view.High, n, "1") {
		return nil
	}
	edges[dst], edges[src], edges[view] = true, true, true
	return edges
}

// acceptsFloat must be the actual native AppendFloat planner on the same
// checked AST and same retained slice. It can be absent in a shape-only audit,
// in which case no float runtime or cleanup facts are authorized.
func planClosedEncoderNumericScratch(p *Package, owners *closedEncoderWriterPlan,
	acceptsFloat func(*ast.BlockStmt, *ast.CallExpr, *ast.SliceExpr) bool) *closedEncoderNumericScratch {
	if p == nil || p.Info == nil || p.Type == nil || owners == nil || owners.owner == nil ||
		owners.owner.Obj().Pkg() != p.Type || owners.scratch == nil {
		return nil
	}
	byteSlice := types.NewSlice(types.Typ[types.Uint8])
	out := &closedEncoderNumericScratch{owners: owners, integer: make(map[*ast.CallExpr]*nativeBigIntScratchConsumer),
		floating: make(map[*ast.CallExpr]*ast.SliceExpr), bounds: make(map[ast.Node]bool)}
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Body == nil || f.Recv == nil || len(f.Recv.List) != 1 || len(f.Recv.List[0].Names) != 1 {
				continue
			}
			owner, _ := p.Info.Defs[f.Recv.List[0].Names[0]].(*types.Var)
			if owner == nil || !encoderOwnedPtr(owner.Type(), owners.owner) {
				continue
			}
			parents := parentNodes(f.Body)
			ast.Inspect(f.Body, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit:
					return false
				case *ast.CallExpr:
					if !exactEncoderAppendNumber(p, n, "AppendInt", byteSlice, types.Typ[types.Int64], types.Typ[types.Int]) ||
						!nativeBigIntConstant(p, n.Args[2], "10") || !nativeBigIntWordOperand(p, n.Args[1], types.Typ[types.Int64]) {
						break
					}
					scratch := encoderNumericScratchWindow(p, owners, owner, n.Args[0])
					sink := planNativeDecimalScratchConsumer(p, n, scratch, parents)
					if nativeBigIntOwnedScratch(sink, owners) && sink.writerField != nil {
						out.integer[n], out.bounds[scratch] = sink, true
					}
				case *ast.BlockStmt:
					if acceptsFloat == nil {
						break
					}
					for i := 0; i+1 < len(n.List); i++ {
						bind := encoderNumericAssign(n.List[i], token.DEFINE)
						if bind == nil {
							continue
						}
						buf := encoderNumericLocal(p, bind.Lhs[0], true)
						call, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
						if buf == nil || !goBytes(buf.Type()) || call == nil ||
							!exactEncoderAppendNumber(p, call, "AppendFloat", byteSlice, types.Typ[types.Float64],
								types.Typ[types.Uint8], types.Typ[types.Int], types.Typ[types.Int]) ||
							!nativeBigIntConstant(p, call.Args[3], "-1") || !nativeBigIntConstant(p, call.Args[4], "64") {
							continue
						}
						win := encoderNumericScratchWindow(p, owners, owner, call.Args[0])
						mode := encoderNumericLocal(p, call.Args[2], false)
						if win == nil || mode == nil || !types.Identical(mode.Type(), types.Typ[types.Uint8]) ||
							!acceptsFloat(f.Body, call, win) {
							continue
						}
						if bounds := encoderNumericExponentCleanup(p, n.List[i+1], buf, mode); bounds != nil {
							out.floating[call], out.bounds[win] = win, true
							for node := range bounds {
								out.bounds[node] = true
							}
						}
					}
				}
				return true
			})
		}
	}
	return out
}

// Stage the real signed decimal writer envelopes in the same private C
// program used by the startup order proof. Do not install an ABI or commit
// either runtime. Afterward the same mandatory matchesOwnedWriter check
// covers this role and the big.Int appends before any shared mutation.
func (p *preparedNativeBigIntProgram) includeEncoderDecimalScratch(c *closedEncoderNumericScratch) bool {
	if p == nil || p.program == nil || c == nil || c.owners == nil ||
		(p.writerShape != nil && p.writerShape != c.owners) {
		return false
	}
	for call, site := range c.integer {
		if site == nil || site.value != call || !nativeBigIntOwnedScratch(site, c.owners) ||
			p.program.sinks[site.call] != nil || p.program.sinkCallees[site.call.Fun] != nil {
			return false
		}
	}
	if len(c.integer) == 0 {
		return true
	}
	if p.program.sinks == nil {
		p.program.sinks = make(map[*ast.CallExpr]*nativeBigIntScratchConsumer)
	}
	if p.program.sinkCallees == nil {
		p.program.sinkCallees = make(map[ast.Expr]*nativeBigIntScratchConsumer)
	}
	p.writerShape = c.owners
	for _, site := range c.integer {
		p.program.sinks[site.call], p.program.sinkCallees[site.call.Fun] = site, site
	}
	return true
}
