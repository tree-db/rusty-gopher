package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type byteRangeCount struct {
	src, dst *types.Var
	needle   uint64
}

// Fuse a typed, effect-free byte count into one read-only borrow. Restrict
// the initial proof to a plain by-value parameter observed only by len and
// this range, and a nonescaping ordinary int accumulator. The original loop
// still emits on every other shape; this does not admit any new Go code.
func (e Emitter) planByteRangeCounts(f *ast.FuncDecl, sig *types.Signature) map[*ast.RangeStmt]byteRangeCount {
	if !e.production() || e.example || e.genericName != "" || e.mutableRecordEmission ||
		e.c.stdlibCallAudit != nil || f.Body == nil || sig.Recv() != nil || sig.Variadic() ||
		sig.TypeParams().Len() != 0 {
		return nil
	}
	info := e.p.Info
	params := make(map[*types.Var]bool)
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if types.Identical(v.Type(), types.NewSlice(types.Typ[types.Byte])) && !e.slots[v] {
			params[v] = true
		}
	}
	if len(params) == 0 {
		return nil
	}
	var found map[*ast.RangeStmt]byteRangeCount
	ast.Inspect(f.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
		r, ok := node.(*ast.RangeStmt)
		if !ok || r.Tok != token.DEFINE || len(r.Body.List) != 1 {
			return true
		}
		key, keyOK := r.Key.(*ast.Ident)
		value, valueOK := r.Value.(*ast.Ident)
		host, hostOK := ast.Unparen(r.X).(*ast.Ident)
		if !keyOK || key.Name != "_" || !valueOK || value.Name == "_" || !hostOK {
			return true
		}
		src, _ := info.Uses[host].(*types.Var)
		b, _ := info.Defs[value].(*types.Var)
		if !params[src] || b == nil || !types.Identical(b.Type(), types.Typ[types.Byte]) {
			return true
		}
		branch, ok := r.Body.List[0].(*ast.IfStmt)
		if !ok || branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 {
			return true
		}
		cmp, ok := ast.Unparen(branch.Cond).(*ast.BinaryExpr)
		if !ok || cmp.Op != token.EQL {
			return true
		}
		needle := cmp.Y
		if !sameByteHeader(e.p, cmp.X, b) {
			if !sameByteHeader(e.p, cmp.Y, b) {
				return true
			}
			needle = cmp.X
		}
		n := info.Types[needle].Value
		if n == nil || n.Kind() != constant.Int {
			return true
		}
		k, ok := constant.Uint64Val(n)
		if !ok || k > 255 {
			return true
		}
		inc, ok := branch.Body.List[0].(*ast.IncDecStmt)
		if !ok || inc.Tok != token.INC {
			return true
		}
		id, ok := ast.Unparen(inc.X).(*ast.Ident)
		if !ok {
			return true
		}
		dst, ok := info.Uses[id].(*types.Var)
		if !ok || dst.Pkg() != e.p.Type || dst.Parent() == e.p.Type.Scope() ||
			!types.Identical(dst.Type(), types.Typ[types.Int]) || e.slots[dst] ||
			!byteHeaderDoesNotEscape(e.p, f.Body, dst) ||
			!onlyByteRangeCountSourceUses(e.p, f.Body, src, host) {
			return true
		}
		if found == nil {
			found = make(map[*ast.RangeStmt]byteRangeCount)
		}
		found[r] = byteRangeCount{src: src, dst: dst, needle: k}
		return true
	})
	return found
}

func onlyByteRangeCountSourceUses(p *Package, body *ast.BlockStmt, v *types.Var, rangeInput *ast.Ident) bool {
	if !byteHeaderDoesNotEscape(p, body, v) {
		return false
	}
	allowed := map[*ast.Ident]bool{rangeInput: true}
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return true
		}
		fn, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok || p.Info.Uses[fn] != types.Universe.Lookup("len") {
			return true
		}
		if id, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok && p.Info.Uses[id] == v {
			allowed[id] = true
		}
		return true
	})
	good := true
	ast.Inspect(body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && p.Info.Uses[id] == v && !allowed[id] {
			good = false
		}
		return good
	})
	return good
}

func (e Emitter) emitByteRangeCount(r *ast.RangeStmt) string {
	p, ok := e.byteRangeCounts[r]
	if !ok {
		return ""
	}
	src := e.object(p.src, p.src.Name())
	dst := e.object(p.dst, p.dst.Name())
	target := r.Body.List[0].(*ast.IfStmt).Body.List[0].(*ast.IncDecStmt).X
	if e.eval(r.X, nil) != "("+src+").clone()" || e.eval(target, nil) != dst {
		return ""
	}
	// Empty input (nil or nonnil) never borrowed in the old zero-trip
	// loop. Accumulate with modular Go int arithmetic, including seeds
	// close to the signed limit. The borrow ends before the scalar write.
	return fmt.Sprintf("{ let _g_byte_count = if %s.len() == 0 { 0i64 } else { "+
		"%s.with_values(|bytes| bytes.iter().filter(|&&b| b == %du8).count() as i64) }; "+
		"%s = %s.wrapping_add(_g_byte_count); }\n", src, src, p.needle, dst, dst)
}
