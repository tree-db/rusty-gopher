package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A backward jump can reenter a switch and the rest of its own lexical
// block without restarting the enclosing Go loop. The exact typed label
// and full original suffix stay attached to the normal AST emitter.
type localSwitchRestart struct {
	label  *ast.LabeledStmt
	suffix []ast.Stmt
	jumps  map[*ast.BranchStmt]bool
}

func planLocalSwitchRestart(info *types.Info, fn *ast.FuncDecl) *localSwitchRestart {
	if fn.Body == nil || fn.Type.TypeParams.NumFields() != 0 {
		return nil
	}
	var target *localSwitchRestart
	multiple := false
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			for i, s := range n.List {
				label, ok := s.(*ast.LabeledStmt)
				if !ok {
					continue
				}
				if _, ok := label.Stmt.(*ast.SwitchStmt); !ok {
					continue
				}
				if target != nil {
					multiple = true
					return false
				}
				target = &localSwitchRestart{label: label, suffix: n.List[i:], jumps: make(map[*ast.BranchStmt]bool)}
			}
		}
		return !multiple
	})
	if target == nil || multiple {
		return nil
	}
	label, ok := info.Defs[target.label.Label].(*types.Label)
	if !ok {
		return nil
	}
	inside := make(map[*ast.BranchStmt]bool)
	innerLabels := make(map[*types.Label]bool)
	closed := true
	for _, stmt := range target.suffix {
		ast.Inspect(stmt, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt:
				closed = false
			case *ast.LabeledStmt:
				if l, ok := info.Defs[n.Label].(*types.Label); ok && l != label {
					innerLabels[l] = true
				}
			case *ast.BranchStmt:
				inside[n] = true
			}
			return closed
		})
		if !closed {
			return nil
		}
	}
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BranchStmt:
			l, _ := info.Uses[n.Label].(*types.Label)
			switch {
			case l == label:
				if n.Tok != token.GOTO || !inside[n] {
					closed = false
				} else {
					target.jumps[n] = true
				}
			case n.Tok == token.GOTO && innerLabels[l]:
				// A distinct jump into this generated Rust region
				// is not part of the admitted local entry.
				closed = false
			}
		}
		return closed
	})
	if !closed || len(target.jumps) == 0 {
		return nil
	}
	return target
}

func (p *localSwitchRestart) starts(stmts []ast.Stmt) bool {
	if len(stmts) != len(p.suffix) {
		return false
	}
	for i, stmt := range stmts {
		if p.suffix[i] != stmt {
			return false
		}
	}
	return true
}

func (p *localSwitchRestart) rustLabel() string {
	return fmt.Sprintf("'rg_switch_restart_%d", p.label.Pos())
}

func (e Emitter) emitLocalSwitchRestart(p *localSwitchRestart, ret types.Type) string {
	// Preserve the emitter's surrounding Go break/continue destinations.
	// Only a checked goto to this exact label can take the new edge.
	e.activeSwitchRestart = true
	e.c.usesScopedLocalControl = true
	label := p.rustLabel()
	return label + ": loop {\n" + e.stmt(p.label.Stmt, ret) + e.seq(p.suffix[1:], ret) + "break " + label + ";\n}\n"
}
