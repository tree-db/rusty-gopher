package compiler

import (
	"go/ast"
	"go/types"
)

// A private emission dispatcher, not an installation shortcut. The
// command coordinator still owns the complete ordinary-data and code
// graph, original provider/Reader startup and all remaining VM arms
// before storing this ready object in the selected compiler.
type nativeVMCellEmitBundle struct {
	stack     *nativeVMStackEmitter
	scope     *nativeVMScopeStorage
	calls     *nativeVMCallResults
	input     *nativeVMCallDataPops
	index     *nativeVMIndexRender
	ret       *nativeVMReturnData
	br        *nativeVMLabeledBreakRuntime
	root      *nativeVMRootScopeSlotRender
	moves     *nativeVMCellMoves
	patch     *nativeVMNamedCodePatches
	deferCode *nativeVMDeferredCodePatchesReady
	depth     *nativeVMCompilerDepthReady
}

func prepareNativeVMCellEmitBundle(stack *nativeVMStackEmitter, scope *nativeVMScopeStorage,
	calls *nativeVMCallResults, input *nativeVMCallDataPops, index *nativeVMIndexRender,
	ret *nativeVMReturnData) *nativeVMCellEmitBundle {
	if stack == nil || stack.calls == nil || stack.calls.breakError == nil ||
		scope == nil || scope.stack != stack || calls == nil || calls.stack != stack ||
		input == nil || input.results != calls || index == nil || index.index == nil || index.index.calls != calls ||
		ret == nil || ret.source == nil || ret.source.scope != scope || ret.source.words != index.index.words ||
		stack.calls.breakError.forks != stack.forks {
		return nil
	}
	return &nativeVMCellEmitBundle{stack: stack, scope: scope, calls: calls, input: input,
		index: index, ret: ret, br: stack.calls.breakError}
}

// Join only the original Compile root on the exact command's retained
// WithVariables and normalized VM entry. Root compilation cannot be
// selected for a different caller solely because it has the same type.
func (q *nativeVMCellEmitBundle) withCompileRoot(root *nativeVMRootScopeSlotRender,
	args *nativeCLIArgumentIngress) *nativeVMCellEmitBundle {
	if q == nil || q.stack == nil || q.stack.entry == nil || q.stack.entry.owner == nil || q.stack.entry.io == nil ||
		q.scope == nil || q.index == nil || q.index.index == nil ||
		root == nil || root.owner == nil || root.addr == nil || root.buffer == nil ||
		root.buffer.entry != q.stack.entry.owner || q.patch != nil && q.patch.buffer != root.buffer ||
		q.deferCode != nil && q.deferCode.source.prefix.buffer != root.buffer ||
		q.depth != nil && q.depth.source.buffer != root.buffer ||
		args == nil || args.core == nil ||
		root.addr.role != q.scope.addr || root.owner.words != q.index.index.words ||
		root.owner.vars.source != args.cli || q.stack.entry.owner.ingress != args.core ||
		root.c != q.stack.entry.c || root.init != q.stack.entry.init ||
		root.owner.vars.retained != q.stack.entry.io.retained || q.moves != nil && q.moves.addr != root.addr {
		return nil
	}
	copy := *q
	copy.root = root
	return &copy
}

func (q *nativeVMCellEmitBundle) withCellMoves(moves *nativeVMCellMoves) *nativeVMCellEmitBundle {
	if q == nil || moves == nil || moves.addr == nil || q.scope == nil || q.index == nil ||
		q.index.index == nil || moves.stack != q.stack || moves.addr.role != q.scope.addr ||
		moves.words != q.index.index.words || q.root != nil && q.root.addr != moves.addr {
		return nil
	}
	copy := *q
	copy.moves = moves
	return &copy
}

func (q *nativeVMCellEmitBundle) withNamedCodePatches(patches *nativeVMNamedCodePatches) *nativeVMCellEmitBundle {
	if q == nil || q.root == nil || q.root.buffer == nil || patches == nil || patches.buffer != q.root.buffer {
		return nil
	}
	copy := *q
	copy.patch = patches
	return &copy
}

func (q *nativeVMCellEmitBundle) withDeferredCodePatches(d *nativeVMDeferredCodePatchesReady) *nativeVMCellEmitBundle {
	if q == nil || q.root == nil || q.root.buffer == nil || d == nil || d.source == nil ||
		d.source.prefix.buffer != q.root.buffer || d.c != q.root.c || d.init != q.root.init ||
		d.source.depth != nil && d.source.depth != q.depth {
		return nil
	}
	copy := *q
	copy.deferCode = d
	return &copy
}

func (q *nativeVMCellEmitBundle) withCompilerDepth(depth *nativeVMCompilerDepthReady) *nativeVMCellEmitBundle {
	if q == nil || q.root == nil || q.root.buffer == nil || depth == nil || depth.source == nil ||
		depth.source.buffer != q.root.buffer || depth.c != q.root.c || depth.init != q.root.init ||
		q.deferCode != nil && q.deferCode.source.depth != depth {
		return nil
	}
	copy := *q
	copy.depth = depth
	return &copy
}

func (q *nativeVMCellEmitBundle) compilerDepthFactory(e Emitter, f *types.Func) (string, string) {
	if q == nil || q.depth == nil || !q.stack.active(e.c) {
		return "", ""
	}
	return q.depth.factory(e, f)
}

func (q *nativeVMCellEmitBundle) compilerRelayFactory(e Emitter, f *types.Func) (string, string) {
	if q == nil || q.deferCode == nil || q.deferCode.source == nil || !q.stack.active(e.c) {
		return "", ""
	}
	return q.deferCode.source.relay.factory(e, f)
}

func (q *nativeVMCellEmitBundle) installCompilerDefers(c *Compiler) {
	if q != nil && q.deferCode != nil && q.stack.active(c) {
		q.deferCode.install(c)
	}
}

func (q *nativeVMCellEmitBundle) field(e Emitter, f *ast.Field) string {
	if q == nil {
		return ""
	}
	if val := q.stack.field(e, f); val != "" {
		return val
	}
	return q.scope.field(e, f)
}

func (q *nativeVMCellEmitBundle) expr(e Emitter, expr ast.Expr) string {
	if q == nil || expr == nil {
		return ""
	}
	x := ast.Unparen(expr)
	if q.stack.active(e.c) {
		if code := q.deferCode.mutableExpr(e, x); code != "" {
			return code
		}
	}
	if val := q.scope.expr(e, x); val != "" {
		return val
	}
	if val := q.index.expr(e, x); val != "" {
		return val
	}
	switch n := x.(type) {
	case *ast.TypeAssertExpr:
		return q.calls.errorTuple(e, n)
	case *ast.CallExpr:
		if val := q.stack.expr(e, n); val != "" {
			return val
		}
		if val := q.input.expr(e, n); val != "" {
			return val
		}
		if val := q.br.labelStackExpr(e, n); val != "" {
			return val
		}
		return q.ret.expr(e, n)
	}
	return ""
}

func (q *nativeVMCellEmitBundle) stmt(e Emitter, s ast.Stmt, ret types.Type) string {
	if q == nil {
		return ""
	}
	if q.root != nil && q.stack.active(e.c) {
		if code := q.root.buffer.stmt(e, s); code != "" {
			return code
		}
		if code := q.root.stmt(e, s); code != "" {
			return code
		}
		if code := q.deferCode.mutableStmt(e, s); code != "" {
			return code
		}
		if code := q.depth.stmt(e, s); code != "" {
			return code
		}
		if code := q.patch.stmt(e, s); code != "" {
			return code
		}
		if d, ok := s.(*ast.DeferStmt); ok {
			if code := q.deferCode.stmt(e, d); code != "" {
				return code
			}
		}
	}
	if code := q.moves.stmt(e, s); code != "" {
		return code
	}
	if a, ok := s.(*ast.AssignStmt); ok {
		if code := q.scope.write(e, a); code != "" {
			return code
		}
	}
	if code := q.stack.entry.emit(e, s); code != "" {
		return code
	}
	if code := q.br.labelStmt(e, s, ret); code != "" {
		return code
	}
	if code := q.calls.pushData(e, s); code != "" {
		return code
	}
	return q.index.stmt(e, s)
}

func (q *nativeVMCellEmitBundle) runtimeLeaves(c *Compiler) []nativeVMStackRuntimeLeaf {
	if q == nil {
		return nil
	}
	return q.stack.runtimeLeaves(c)
}
