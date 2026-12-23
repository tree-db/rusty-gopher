package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeReplacerConstructedValue struct {
	call     *ast.CallExpr
	fn       *types.Func
	first    *types.Var
	init     *types.Initializer
	spread   *nativeReplacerSpread
	maxValue int
}

type nativeReplacerCaseValues struct {
	pkg        *Package
	table      *nativeReplacerCaseTable
	binding    *types.PkgName
	constructs map[*ast.CallExpr]*nativeReplacerConstructedValue
	lengths    *nativeReplacerRowLengths
	maxOutput  int
}

// This closes all pointer values that the immutable row table can read.
// The original constructor and its operands remain live. Original prior
// package initialization and the full writer/readback error path still
// need the ordinary translation transaction, not a skipped test body.
func (c *Compiler) prepareNativeReplacerCaseValues(p *Package, file *ast.File, root *ast.FuncDecl, table *nativeReplacerCaseTable, stock *types.Package, spreads *nativeReplacerSpreadPlan) *nativeReplacerCaseValues {
	if p == nil || p.Info == nil || file == nil || root == nil || root.Body == nil || table == nil ||
		stock == nil || stock.Path() != "strings" || spreads == nil || spreads.binding == nil ||
		spreads.binding.Imported() != stock {
		return nil
	}
	binding := spreads.binding
	body := root.Body.List
	inFile := false
	for _, d := range file.Decls {
		inFile = inFile || d == root
	}
	if !inFile {
		return nil
	}
	lexical := buildNativeIEEESignProof(Emitter{c: c, p: p, test: true})
	if lexical == nil || lexical.hasGoto[root] {
		return nil
	}
	lengths := &nativeReplacerRowLengths{binding: binding}
	for i := 2; i < len(body); i++ {
		lengths.noteFixedByteVector(p, root, lexical, body[i-2], body[i-1], body[i])
	}
	out := &nativeReplacerCaseValues{pkg: p, table: table, binding: binding, lengths: lengths,
		constructs: make(map[*ast.CallExpr]*nativeReplacerConstructedValue)}
	providers := map[*types.Var]*nativeReplacerConstructedValue{}

	resolve := func(expr ast.Expr) *nativeReplacerConstructedValue {
		var call *ast.CallExpr
		var slot *types.Var
		var eager *types.Initializer
		switch x := ast.Unparen(expr).(type) {
		case *ast.CallExpr:
			call = x
		case *ast.Ident:
			slot, _ = p.Info.Uses[x].(*types.Var)
			if slot == nil || slot.Pkg() != p.Type || lexical.unstable[slot] {
				return nil
			}
			if existing := providers[slot]; existing != nil {
				return existing
			}
			if slot.Parent() == p.Type.Scope() {
				for _, i := range p.Info.InitOrder {
					if len(i.Lhs) != 1 || i.Lhs[0] != slot {
						continue
					}
					if eager != nil {
						return nil
					}
					eager = i
					call, _ = ast.Unparen(i.Rhs).(*ast.CallExpr)
				}
			} else {
				for _, st := range body {
					a, _ := st.(*ast.AssignStmt)
					if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						continue
					}
					id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
					if id != nil && p.Info.Defs[id] == slot {
						call, _ = ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
						break
					}
				}
			}
		}
		if call == nil || call.Pos() < file.Pos() || call.End() > file.End() {
			return nil
		}
		if memo := out.constructs[call]; memo != nil {
			if memo.first != slot {
				return nil
			}
			return memo
		}
		f := spreads.stockCall(p, call, "NewReplacer")
		if f == nil || !nativeReplacerCtorSignature(f, stock) {
			return nil
		}
		v := &nativeReplacerConstructedValue{call: call, fn: f, first: slot, init: eager}
		if call.Ellipsis.IsValid() {
			v.spread = spreads.spreads[call]
			if v.spread == nil || eager != nil || len(call.Args) != 1 ||
				v.spread.length < 0 || v.spread.length%2 != 0 {
				return nil
			}
			v.maxValue = v.spread.maxValue
		} else {
			if len(call.Args)%2 != 0 || len(call.Args) > 256 {
				return nil
			}
			for j, arg := range call.Args {
				n, ok := lengths.bytes(p, arg, 8)
				if !ok || n > 4096 {
					return nil
				}
				if j%2 == 1 {
					v.maxValue = max(v.maxValue, n)
				}
			}
		}
		out.constructs[call] = v
		if slot != nil {
			providers[slot] = v
		}
		return v
	}
	owned := map[*ast.Ident]bool{}
	for _, sites := range table.rows {
		for _, row := range sites {
			v := resolve(row.handle)
			if v == nil {
				return nil
			}
			if id, _ := ast.Unparen(row.handle).(*ast.Ident); id != nil {
				owned[id] = true
			}
			in, ok := lengths.bytes(p, row.text[0], 8)
			if !ok {
				return nil
			}
			if _, ok := lengths.bytes(p, row.text[1], 8); !ok {
				return nil
			}
			// At most len(input)+1 zero-width winners and len(input)
			// nonempty winners. Preserve both classes without assuming
			// UTF-8 validity or measuring the chosen fixture output.
			const limit = 32 << 20
			if v.maxValue != 0 && 2*in+1 > (limit-in)/v.maxValue {
				return nil
			}
			out.maxOutput = max(out.maxOutput, in+(2*in+1)*v.maxValue)
		}
	}
	for use, obj := range p.Info.Uses {
		v, _ := obj.(*types.Var)
		if providers[v] == nil || owned[use] {
			continue
		}
		// An omitted original test may refer to a package global. Reject
		// all other uses inside the actual selected root; the separate
		// complete initializer census must handle the rest of the graph.
		if v.Parent() != p.Type.Scope() || (root.Pos() <= use.Pos() && use.End() <= root.End()) {
			return nil
		}
	}
	return out
}
