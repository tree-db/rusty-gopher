package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Numeric uintptr admits ordinary helpers with no generic byte reads in
// the selected graph. Discover typed uses before emitting any function:
// a sibling call can reach such a helper without exposing uintptr in
// its signature. Only selected source, not merely type-checked tests,
// can activate this guard.
func (c *Compiler) collectNumericUintptrOrder() {
	sizeof := types.Unsafe.Scope().Lookup("Sizeof")
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.numericUintptrOrder {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					// Certified Go ABI-layout witnesses are unevaluated
					// and already lower their outer cast, not uintptr.
					if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && p.Info.Uses[sel.Sel] == sizeof {
						return false
					}
				}
				if x, ok := n.(ast.Expr); ok {
					if t := p.Info.TypeOf(x); t != nil {
						if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.Uintptr {
							c.numericUintptrOrder = true
						}
					}
				}
				return !c.numericUintptrOrder
			})
			if c.numericUintptrOrder {
				return
			}
		}
	}
}

// A newly admitted declaration unlocks the whole selected package graph,
// even when an unsequenced caller does not show the new type or name.
func (c *Compiler) collectWordRecordsAndGroupedGlobals() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, ok := raw.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, item := range d.Specs {
					switch d.Tok {
					case token.VAR:
						c.groupedZeroGlobalOrder = c.groupedZeroGlobalOrder || c.groupedZeroScalarGlobals(item.(*ast.ValueSpec), p.Info)
					case token.TYPE:
						t := item.(*ast.TypeSpec)
						if !t.Assign.IsValid() && t.TypeParams == nil && t.Name.Name != "_" {
							c.numericWordRecordOrder = c.numericWordRecordOrder || c.numericWordRecord(p.Info.TypeOf(t.Name))
						}
					}
					if c.groupedZeroGlobalOrder && c.numericWordRecordOrder {
						return
					}
				}
			}
		}
	}
}
