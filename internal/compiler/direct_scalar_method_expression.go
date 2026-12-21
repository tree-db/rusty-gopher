package compiler

import (
	"go/ast"
	"go/types"
)

// This is an unbound method expression: argument zero is the receiver.
// Admit only direct value methods on a statically known, ordinary named
// record. There is no function handle or bound receiver to store.
type directScalarMethodExpression struct {
	call     *ast.CallExpr
	receiver *types.Named
	method   *types.Func
}

func resolveDirectScalarMethodExpression(p *Package, expr ast.Expr) *directScalarMethodExpression {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	selection := p.Info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodExpr || len(selection.Index()) != 1 ||
		selection.Indirect() {
		return nil
	}
	receiver, _ := types.Unalias(p.Info.TypeOf(call.Args[0])).(*types.Named)
	if receiver == nil || receiver.TypeParams().Len() != 0 || receiver.Obj().Pkg() != p.Type ||
		receiver.Obj().Parent() != p.Type.Scope() {
		return nil
	}
	if _, ok := receiver.Underlying().(*types.Struct); !ok {
		return nil
	}
	declared, _ := selection.Obj().(*types.Func)
	if declared == nil || declared.Pkg() != p.Type {
		return nil
	}
	// The method set decides the unexported name's package and the actual
	// implementation. A spelling match or a promoted path is not a proof.
	obj, path, indirect := types.LookupFieldOrMethod(receiver, false, declared.Pkg(), declared.Name())
	fn, _ := obj.(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || len(path) != 1 || indirect {
		return nil
	}
	if iface, ok := selection.Recv().Underlying().(*types.Interface); ok {
		if iface.NumEmbeddeds() != 0 || !types.Implements(receiver, iface) {
			return nil
		}
	} else if !types.Identical(selection.Recv(), receiver) || fn != declared {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	b, _ := p.Info.TypeOf(call).(*types.Basic)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), receiver) ||
		sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!genericScalar(b) || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
		!types.Identical(b, sig.Results().At(0).Type()) {
		return nil
	}
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && d.Body != nil && p.Info.Defs[d.Name] == fn {
				return &directScalarMethodExpression{call: call, receiver: receiver, method: fn}
			}
		}
	}
	return nil
}

func (e Emitter) emitDirectScalarMethodExpression(plan *directScalarMethodExpression) string {
	target := e.receiverType(plan.receiver, plan.call) + "::" + name(plan.method.Name())
	if flat := e.flatReceiver(plan.receiver); flat != nil {
		target = "crate::" + packageName(flat.Obj().Pkg().Path()) + "::" + flatMethodName(flat, plan.method.Name())
	}
	// Calling the concrete implementation still evaluates its ordinary
	// explicit receiver before the real method body; it is not constant-folded.
	return target + "(" + e.eval(plan.call.Args[0], plan.receiver) + ")"
}
