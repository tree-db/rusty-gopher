package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A backward jump to a top-level for label restarts the *statement*, not
// its current iteration. In particular it skips the for post and can
// originate in the suffix after the loop. Keep the exact typed sites so
// neither a same-spelling label nor a nested callable inherits the target.
type lexicalLoopRestart struct {
	label *types.Label
	first *ast.LabeledStmt
	at    int
	jumps map[*ast.BranchStmt]bool
}

func planLexicalLoopRestart(info *types.Info, body *ast.BlockStmt) *lexicalLoopRestart {
	if info == nil || body == nil {
		return nil
	}
	type target struct {
		stmt *ast.LabeledStmt
		at   int
	}
	labels := map[*types.Label]target{}
	for i, stmt := range body.List {
		n, ok := stmt.(*ast.LabeledStmt)
		if !ok {
			continue
		}
		if _, loop := n.Stmt.(*ast.ForStmt); !loop {
			continue
		}
		if l, _ := info.Defs[n.Label].(*types.Label); l != nil {
			labels[l] = target{n, i}
		}
	}
	if len(labels) == 0 {
		return nil
	}
	parents := parentNodes(body)
	var plan *lexicalLoopRestart
	valid := true
	ast.Inspect(body, func(node ast.Node) bool {
		if !valid {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit:
			return false // no branch crosses a Go function frame
		case *ast.BranchStmt:
			if n.Tok != token.GOTO {
				return true
			}
			label, _ := info.Uses[n.Label].(*types.Label)
			dest, ok := labels[label]
			if !ok || n.Pos() <= dest.stmt.Pos() || (plan != nil && label != plan.label) ||
				!lexicalRestartBranchPath(body, n, parents) {
				valid = false // unknown, forward or mixed goto keeps the existing refusal
				return false
			}
			if plan == nil {
				plan = &lexicalLoopRestart{label, dest.stmt, dest.at, map[*ast.BranchStmt]bool{}}
			}
			plan.jumps[n] = false
		}
		return true
	})
	if !valid {
		return nil
	}
	return plan
}

// Only enter the original block/if/for/switch emitters. A range can be
// emitted as a Rust callback, which cannot jump to this outer Rust loop.
func lexicalRestartBranchPath(root *ast.BlockStmt, n *ast.BranchStmt, parents map[ast.Node]ast.Node) bool {
	for node := parents[n]; node != root; node = parents[node] {
		switch node.(type) {
		case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.LabeledStmt,
			*ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.CaseClause:
		default:
			return false
		}
	}
	return true
}

func (e Emitter) emitLexicalLoopRestart(body *ast.BlockStmt, ret types.Type) string {
	if !e.production() || e.genericName != "" || e.c.stdlibCallAudit != nil {
		return ""
	}
	plan := planLexicalLoopRestart(e.p.Info, body)
	if plan == nil {
		return ""
	}
	label := fmt.Sprintf("'go_restart_%d", plan.first.Pos())
	child := e
	child.loopLabels = &loopLabelTarget{
		label: plan.label, restart: "continue " + label, jumps: plan.jumps, outer: e.loopLabels,
	}
	// Keep pre-label bindings outside the restart frame. Bindings created
	// in the tail (including for init) are created afresh on each arrival.
	// The inner ordinary for still owns Go break and continue independently.
	prefix := e.seq(body.List[:plan.at], ret)
	ending := "break " + label + ";\n"
	if ret != nil {
		// The checked Go function has no reachable fall-through. Never
		// turn an unexpected missing return into a Rust restart.
		ending = "unreachable!(\"checked Go result function cannot fall through\");\n"
	}
	suffix := child.seq(body.List[plan.at:], ret)
	var missing *ast.BranchStmt
	for n, emitted := range plan.jumps {
		if !emitted && (missing == nil || n.Pos() < missing.Pos()) {
			missing = n
		}
	}
	if missing != nil {
		e.reject(missing, "lexical loop restart lost a checked branch during emission")
	}
	return prefix + label + ": loop {\n" + suffix + ending + "}\n"
}
