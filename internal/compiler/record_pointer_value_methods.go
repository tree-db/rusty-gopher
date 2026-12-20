package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// directPointerValueRecordSelection recognizes the one implicit receiver
// conversion needed for calling a direct T method through *T. It does not
// admit promotion, interfaces, distinct named pointers or method expressions.
// The caller still requires an actual invocation, not a bound method value.
func directPointerValueRecordSelection(s *types.Selection) *types.Named {
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || !s.Indirect() {
		return nil
	}
	p, ok := s.Recv().(*types.Pointer)
	if !ok {
		return nil
	}
	r, ok := p.Elem().(*types.Named)
	if !ok || r.TypeParams().Len() != 0 || r.TypeArgs().Len() != 0 {
		return nil
	}
	if _, ok := r.Underlying().(*types.Struct); !ok {
		return nil
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || sig.Variadic() || !types.Identical(sig.Recv().Type(), r) {
		return nil
	}
	return r
}

func (e Emitter) pointerValueMethodRecord(s *types.Selection) *types.Named {
	// Package initializers and generated generic/test helper modes have
	// different operand and capture paths. A closed stock named test has a
	// checked static body and is scanned by the same order preflight.
	if !e.checkedPointerValueMethods || e.test && !e.c.closedStockTestOnly() || e.genericName != "" {
		return nil
	}
	r := directPointerValueRecordSelection(s)
	if r == nil || e.ptrElem(s.Recv()) != r ||
		!e.plainNamedValueRecord(r) && (e.c.closedPackageInit == nil || !e.closedInitFixedByteRecord(r)) {
		return nil
	}
	return r
}

const pointerValueMethodOrder = "implicit record value receiver mixes calls or potentially trapping operands"

func (e Emitter) pointerValueMethodSnapshot(n *ast.CallExpr, sel *ast.SelectorExpr) string {
	// A Go implicit * is a possible nil trap and reads the original object.
	// Do not choose its relative position against argument side effects,
	// additional dereferences, or traps. The enclosing operand walker also
	// fences newly admitted implicit dereferences from sibling invocations.
	host := e.goOperandOrder(sel.X)
	for _, arg := range n.Args {
		f := e.goOperandOrder(arg)
		// A call obtaining the pointer can also change an otherwise
		// pure argument read. Only constants commute with that call.
		if f.call || f.unorderedEffect || f.trap != nil ||
			(host.call || host.unorderedEffect) && e.p.Info.Types[arg].Value == nil {
			e.reject(arg, pointerValueMethodOrder)
		}
	}
	// Equivalent to the existing explicit (*p) record value load. Evaluate
	// the pointer exactly once; clone the pointed record, never its slot.
	// The borrow ends before invoking the ordinary by-value method body.
	return "(" + e.eval(sel.X, nil) + ").with(|_g_record_value| _g_record_value.clone())"
}

// Preflight before any emitter can lower a formerly refused graph. The
// call may live in a helper compiled after its callers, so guarding only
// the expression that mentions a pointer receiver misses transitive effects.
func (c *Compiler) collectPointerValueMethodOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p, checkedPointerValueMethods: true}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") && !c.closedStockTestOnly() {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Type.TypeParams != nil ||
					f.Recv == nil && f.Name.Name == "init" {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if c.pointerValueMethodOrderGraph {
						return false
					}
					if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
						return false
					}
					if call, ok := n.(*ast.CallExpr); ok {
						if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok &&
							e.pointerValueMethodRecord(p.Info.Selections[sel]) != nil {
							c.pointerValueMethodOrderGraph = true
							return false
						}
					}
					return true
				})
				if c.pointerValueMethodOrderGraph {
					return
				}
			}
		}
	}
}
