package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type ownedBufferSeed struct {
	local    *types.Var
	capacity ast.Expr
}

func (e Emitter) emptyBufferCapacity(x ast.Expr) ast.Expr {
	makeCall, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 3 {
		return nil
	}
	id, ok := ast.Unparen(makeCall.Fun).(*ast.Ident)
	if !ok || e.p.Info.Uses[id] != types.Universe.Lookup("make") || !goBytes(e.p.Info.TypeOf(makeCall)) {
		return nil
	}
	length := e.p.Info.Types[makeCall.Args[1]].Value
	if length == nil || constant.Sign(length) != 0 {
		return nil
	}
	cap := makeCall.Args[2]
	t := e.p.Info.TypeOf(cap)
	if t == types.Typ[types.Int] || t == types.Typ[types.UntypedInt] {
		return cap
	}
	return nil
}

func (e Emitter) checkedBufferConstructor(x ast.Expr) *ast.CallExpr {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, _ := e.p.Info.Uses[id].(*types.PkgName)
	fn, _ := e.p.Info.Uses[sel.Sel].(*types.Func)
	if pkg == nil || pkg.Imported().Path() != "bytes" || e.c.pkgs["bytes"] != nil ||
		fn == nil || fn.Pkg() != pkg.Imported() || fn.Name() != "NewBuffer" {
		return nil
	}
	return call
}

// The ordinary bytes.NewBuffer bridge may share storage and is read-only
// as before. Specialize the fresh cap-bearing empty allocation only when
// its only use is a direct adjacent constructor. Adjacency in one lexical
// statement list makes creation/consumption repeat together in a loop;
// counting exact Go object uses rules out a second view/capture or a move
// hidden in later syntax. No declaration, package or variable spelling is
// a condition of the proof.
func (c *Compiler) collectOwnedBufferSeeds() {
	if c.pkgs["bytes"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		stdBytes := false
		for _, imp := range p.Type.Imports() {
			if imp.Path() == "bytes" {
				stdBytes = true
				break
			}
		}
		if !stdBytes {
			continue
		}
		e := Emitter{c: c, p: p}
		type candidate struct {
			assignment  *ast.AssignStmt
			constructor *ast.CallExpr
			seed        ownedBufferSeed
		}
		var candidates []candidate
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				block, ok := node.(*ast.BlockStmt)
				if !ok {
					return true
				}
				for i, stmt := range block.List {
					src, ok := stmt.(*ast.AssignStmt)
					if !ok || src.Tok != token.DEFINE || len(src.Lhs) != 1 || len(src.Rhs) != 1 || i+1 >= len(block.List) {
						continue
					}
					id, ok := src.Lhs[0].(*ast.Ident)
					if !ok {
						continue
					}
					v, ok := p.Info.Defs[id].(*types.Var)
					if !ok {
						continue
					}
					capacity := e.emptyBufferCapacity(src.Rhs[0])
					dst, ok := block.List[i+1].(*ast.AssignStmt)
					if capacity == nil || !ok || dst.Tok != token.DEFINE || len(dst.Lhs) != 1 || len(dst.Rhs) != 1 {
						continue
					}
					call := e.checkedBufferConstructor(dst.Rhs[0])
					if call == nil {
						continue
					}
					use, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
					if !ok || p.Info.Uses[use] != v {
						continue
					}
					candidates = append(candidates, candidate{src, call, ownedBufferSeed{v, capacity}})
				}
				return true
			})
		}
		if len(candidates) == 0 {
			continue
		}
		uses := make(map[*types.Var]int, len(candidates))
		for _, item := range candidates {
			uses[item.seed.local] = 0
		}
		for _, obj := range p.Info.Uses {
			if v, ok := obj.(*types.Var); ok {
				if seen, candidate := uses[v]; candidate {
					uses[v] = seen + 1
				}
			}
		}
		for _, item := range candidates {
			if uses[item.seed.local] != 1 {
				continue
			}
			if c.ownedBufferSeeds == nil {
				c.ownedBufferSeeds = map[*ast.AssignStmt]ownedBufferSeed{}
				c.ownedBufferConsumes = map[*ast.CallExpr]*types.Var{}
			}
			c.ownedBufferSeeds[item.assignment] = item.seed
			c.ownedBufferConsumes[item.constructor] = item.seed.local
		}
	}
}

func (e Emitter) ownedEmptyBuffer(capacity ast.Expr) string {
	e.markStreamIO(byteBuffer)
	e.c.usesOwnedBufferSeed = true
	e.checkSiblingTrapOrder([]ast.Expr{capacity}, "owned buffer capacity mixes calls with potentially trapping operands")
	return "crate::go_io::new_owned_empty_buffer(" + e.eval(capacity, types.Typ[types.Int]) + ")"
}

func (e Emitter) ownedBufferSeedDecl(seed ownedBufferSeed) string {
	return "let " + e.object(seed.local, seed.local.Name()) + " = " + e.ownedEmptyBuffer(seed.capacity) + ";\n"
}

const freshOwnedBufferRuntime = `
pub fn new_owned_empty_buffer(capacity: i64) -> BytesBuffer {
    let n = usize::try_from(capacity).expect("Go byte-slice capacity is negative");
    BytesBuffer(Ptr::new(BufferState { data: Vec::with_capacity(n), ..BufferState::default() }))
}
`
