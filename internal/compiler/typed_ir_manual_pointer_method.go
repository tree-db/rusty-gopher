package compiler

// First explicit pointer-receiver body boundary. Keep the canonical named
// referent and the actual original pointer signature separate; the receiver
// never becomes an ordinary owned argument or a native-resource handle.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

const typedIRManualPointerReceiverMode = "pointer_receiver_readwrite_borrow"

func typedIRManualPointerMethodSignature(sig *types.Signature, receiver *types.Named, modes []typedIRManualArgMode) error {
	if sig == nil || receiver == nil || receiver.Obj() == nil ||
		typedIRManualValueReceiverType(receiver.Obj().Pkg(), receiver.Obj().Name()) != receiver ||
		sig.Recv() == nil || sig.Recv().Name() == "" || sig.Recv().Name() == "_" ||
		sig.Variadic() || typedIRParamLen(sig.TypeParams()) != 0 ||
		typedIRParamLen(sig.RecvTypeParams()) != 0 || modes == nil {
		return fmt.Errorf("manual pointer method needs an ordinary concrete owned referent")
	}
	pointer, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer)
	if !ok || pointer.Elem() != receiver {
		return fmt.Errorf("different actual manual pointer receiver")
	}
	for _, mode := range modes {
		if mode != typedIRManualValueArg {
			return fmt.Errorf("manual pointer method requires ordinary owned arguments")
		}
	}
	ordinary := types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), false)
	return typedIRManualSignature(ordinary, modes)
}

func typedIRManualMethodSignature(sig *types.Signature, receiver *types.Named, modes []typedIRManualArgMode, mode string) error {
	switch mode {
	case typedIRManualValueReceiverMode:
		return typedIRManualValueMethodSignature(sig, receiver, modes)
	case typedIRManualPointerReceiverMode:
		return typedIRManualPointerMethodSignature(sig, receiver, modes)
	default:
		return fmt.Errorf("unsupported explicit manual receiver mode")
	}
}

func typedIRManualPointerMethodSelection(receiver *types.Named, origin *types.Func) *types.Selection {
	if receiver == nil || origin == nil || origin.Origin() != origin ||
		receiver.Obj() == nil || origin.Pkg() != receiver.Obj().Pkg() {
		return nil
	}
	sig, _ := origin.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return nil
	}
	pointer, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer)
	if !ok || pointer.Elem() != receiver {
		return nil
	}
	selection := types.NewMethodSet(pointer).Lookup(origin.Pkg(), origin.Name())
	if selection == nil || selection.Kind() != types.MethodVal || selection.Obj() != origin ||
		!types.Identical(selection.Recv(), pointer) || len(selection.Index()) != 1 {
		return nil
	}
	return selection
}

func typedIRManualMethodSelection(receiver *types.Named, origin *types.Func, mode string) *types.Selection {
	switch mode {
	case typedIRManualValueReceiverMode:
		return typedIRManualValueMethodSelection(receiver, origin)
	case typedIRManualPointerReceiverMode:
		return typedIRManualPointerMethodSelection(receiver, origin)
	default:
		return nil
	}
}

func typedIRManualPointerMethodOrigin(p *IRProgram, packagePath, receiverType, function string) (*types.Func, error) {
	return typedIRManualMethodOrigin(p, packagePath, receiverType, function, typedIRManualPointerReceiverMode)
}

func typedIRManualPointerMethodSource(p *IRProgram, spec typedIRManualEntry) (*Package, IRFileID, *types.Func, *ast.FuncDecl, *types.Signature, *types.Named, error) {
	return typedIRManualMethodSource(p, spec, typedIRManualPointerReceiverMode)
}

// The original receiver formal is not present in the generated handwritten
// body's graph. Prove its actual source uses here from checker object identity,
// before omitting that body. An owned read or write through the receiver is
// permitted; a receiver header, address of its interior, array slice, method
// value/invocation on a projected place, or lexical capture is not. No
// receiver-wide alias or arbitrary pointer-return permission follows.
func typedIRManualPointerReceiverLocalUses(info *types.Info, decl *ast.FuncDecl, sig *types.Signature) bool {
	if info == nil || decl == nil || decl.Body == nil || sig == nil || sig.Recv() == nil {
		return false
	}
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	var uses []*ast.Ident
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == sig.Recv() {
			uses = append(uses, id)
		}
		return true
	})
	parens := func(n ast.Expr) ast.Expr {
		for {
			p, ok := parents[n].(*ast.ParenExpr)
			if !ok || p.X != n {
				return n
			}
			n = p
		}
	}
	field := func(s *ast.SelectorExpr, base ast.Expr) bool {
		sel := info.Selections[s]
		if s.X != base || sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
			return false
		}
		v, ok := sel.Obj().(*types.Var)
		return ok && v.IsField() && info.Uses[s.Sel] == v &&
			typedIRManualValueType(info.TypeOf(s), map[types.Type]bool{})
	}
	for _, id := range uses {
		for n := ast.Node(id); n != nil && n != decl.Body; n = parents[n] {
			if _, captured := n.(*ast.FuncLit); captured {
				return false
			}
		}
		root := parens(id)
		// The bare pointer is usable only for the checked nil test.
		if comparison, ok := parents[root].(*ast.BinaryExpr); ok &&
			(comparison.Op == token.EQL || comparison.Op == token.NEQ) {
			other := comparison.X
			if other == root {
				other = comparison.Y
			} else if comparison.Y != root {
				return false
			}
			if info.Types[ast.Unparen(other)].IsNil() {
				continue
			}
			return false
		}
		var owned ast.Expr
		switch next := parents[root].(type) {
		case *ast.StarExpr:
			if next.X != root {
				return false
			}
			owned = next
		case *ast.SelectorExpr:
			if !field(next, root) {
				return false
			}
			owned = next
		default:
			return false
		}
		for {
			owned = parens(owned)
			t := info.TypeOf(owned)
			if t == nil || !typedIRManualValueType(t, map[types.Type]bool{}) {
				return false
			}
			switch next := parents[owned].(type) {
			case *ast.SelectorExpr:
				if !field(next, owned) {
					return false
				}
				owned = next
				continue
			case *ast.IndexExpr:
				if next.X == owned {
					if _, ok := t.Underlying().(*types.Array); !ok {
						return false
					}
					owned = next
					continue
				}
			case *ast.UnaryExpr:
				if next.Op == token.AND {
					return false
				}
			case *ast.SliceExpr:
				if next.X == owned {
					return false
				}
			}
			break // the terminal expression is a finite owned value/place
		}
	}
	return true
}

func typedIRManualPointerMethodRefMatches(ref typedIRCallableRef, own *typedIRManualBinding) bool {
	if own == nil || own.decl == nil || own.function == nil || own.decl.receiver == nil {
		return false
	}
	d := own.decl
	sel := ref.Selection
	if (d.spec.ReceiverMode != typedIRManualPointerReceiverMode && !(d.lifecycle!=nil&&d.spec.ReceiverMode==typedIROwnedV7ReceiverMode)) || d.signature == nil ||
		d.signature.Recv() == nil || typedIRManualPointerMethodSelection(d.receiver, d.origin) == nil {
		return false
	}
	pointer := d.signature.Recv().Type()
	if ref.Kind != typedIRBoundMethod || ref.Origin != d.origin ||
		ref.Instance != own.function.Instance || ref.Closure != 0 ||
		ref.DynamicInterface || ref.ReceiverMode != typedIRPointerReceiver ||
		ref.ReceiverBase == nil || len(ref.ReceiverPath) != 0 ||
		sel == nil || sel.Kind() != types.MethodVal || sel.Obj() != d.origin ||
		ref.Indirect != sel.Indirect() || len(sel.Index()) != 1 ||
		!typedIRMethodSiteIdentical(sel.Recv(), pointer) ||
		!typedIRMethodSiteIdentical(ref.ReceiverType, pointer) ||
		!typedIRMethodSiteIdentical(ref.DeclaredReceiver, pointer) ||
		ref.Signature == nil || ref.Signature.Recv() != nil {
		return false
	}
	ordinary := typedIRSignatureWithoutReceiver(d.signature)
	return ordinary != nil && types.Identical(ref.Signature, ordinary)
}
