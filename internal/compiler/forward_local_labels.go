package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Forward continuations at the function's outer block can be expressed as
// nested exits. A label's suffix begins just outside its corresponding
// Rust block, so its predecessor naturally falls through to that suffix.
type forwardLocalLabel struct {
	index int
	label *ast.LabeledStmt
}

type forwardLocalLabels struct {
	body   []ast.Stmt
	cut    int
	labels []forwardLocalLabel
	jumps  map[*ast.BranchStmt]*ast.LabeledStmt
}

func planForwardLocalLabels(info *types.Info, fn *ast.FuncDecl) *forwardLocalLabels {
	if fn.Body == nil || fn.Type.TypeParams.NumFields() != 0 {
		return nil
	}
	body := fn.Body.List
	destinations := make(map[*types.Label]forwardLocalLabel)
	for i, stmt := range body {
		l, ok := stmt.(*ast.LabeledStmt)
		if !ok {
			continue
		}
		// Preserve existing labeled loop control, and do not confuse a
		// forward-entry target with a label on a switch or another label.
		switch l.Stmt.(type) {
		case *ast.AssignStmt, *ast.IncDecStmt, *ast.ReturnStmt, *ast.ExprStmt:
			if target, ok := info.Defs[l.Label].(*types.Label); ok {
				destinations[target] = forwardLocalLabel{i, l}
			}
		}
	}
	if len(destinations) == 0 {
		return nil
	}
	plan := &forwardLocalLabels{body: body, cut: len(body), jumps: make(map[*ast.BranchStmt]*ast.LabeledStmt)}
	reached := make(map[*ast.LabeledStmt]bool)
	valid := true
	for i, root := range body {
		ast.Inspect(root, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BranchStmt:
				label, _ := info.Uses[n.Label].(*types.Label)
				if target, ok := destinations[label]; ok {
					if n.Tok != token.GOTO || target.index <= i {
						valid = false
						break
					}
					plan.cut = min(plan.cut, i)
					plan.jumps[n] = target.label
					reached[target.label] = true
				}
			}
			return valid
		})
		if !valid {
			return nil
		}
	}
	if len(plan.jumps) == 0 {
		return nil
	}
	for i, stmt := range body[plan.cut:] {
		if l, ok := stmt.(*ast.LabeledStmt); ok {
			if reached[l] {
				plan.labels = append(plan.labels, forwardLocalLabel{plan.cut + i, l})
				stmt = l.Stmt
			} else if _, ok := destinations[checkedForwardLabel(info, l)]; ok {
				// No partially claimed target with independent entry or
				// lifetime rules; the normal unsupported gate remains.
				return nil
			}
		}
		switch n := stmt.(type) {
		case *ast.DeclStmt:
			return nil
		case *ast.AssignStmt:
			// Rust suffixes cannot see an earlier block's local. Keep
			// every top-level declaration in the emitted function prefix.
			if n.Tok == token.DEFINE {
				return nil
			}
		}
		ast.Inspect(stmt, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt, *ast.SelectStmt:
				valid = false
			}
			return valid
		})
		if !valid {
			return nil
		}
	}
	return plan
}

func checkedForwardLabel(info *types.Info, l *ast.LabeledStmt) *types.Label {
	v, _ := info.Defs[l.Label].(*types.Label)
	return v
}

func (p *forwardLocalLabels) matchesBody(stmts []ast.Stmt) bool {
	if len(stmts) != len(p.body) {
		return false
	}
	for i, stmt := range stmts {
		if stmt != p.body[i] {
			return false
		}
	}
	return true
}

func forwardLocalRustLabel(l *ast.LabeledStmt) string {
	return fmt.Sprintf("'rg_local_forward_%d", l.Pos())
}

func (e Emitter) emitForwardLocalLabels(p *forwardLocalLabels, ret types.Type) string {
	e.c.usesScopedLocalControl = true
	var b strings.Builder
	b.WriteString(e.seq(p.body[:p.cut], ret))
	child := e
	child.activeForwardLocalLabels = true
	for i := len(p.labels) - 1; i >= 0; i-- {
		b.WriteString(forwardLocalRustLabel(p.labels[i].label) + ": {\n")
	}
	at := p.cut
	for _, entry := range p.labels {
		b.WriteString(child.seq(p.body[at:entry.index], ret))
		b.WriteString("}\n")
		b.WriteString(child.stmt(entry.label.Stmt, ret))
		at = entry.index + 1
	}
	b.WriteString(child.seq(p.body[at:], ret))
	return b.String()
}
