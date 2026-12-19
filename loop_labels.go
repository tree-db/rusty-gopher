package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Emitter values are copied when entering a body. This immutable chain keeps
// only enclosing, directly labeled loops, by their Go object identities.
type loopLabelTarget struct {
	label      *types.Label
	exit, next string
	outer      *loopLabelTarget
}

func (e Emitter) loopChild(label *types.Label, exit, next string) Emitter {
	e.loopExit, e.loopNext = exit, next
	if label != nil {
		e.loopLabels = &loopLabelTarget{label: label, exit: exit, next: next, outer: e.loopLabels}
	}
	return e
}

func (e Emitter) labeledLoop(n *ast.LabeledStmt, ret types.Type) string {
	label, _ := e.p.Info.Defs[n.Label].(*types.Label)
	if label == nil {
		e.reject(n.Label, "loop label requires a checked Go label")
	}
	switch s := n.Stmt.(type) {
	case *ast.ForStmt:
		e.c.usesLoopLabels = true
		return e.forStmt(s, ret, label)
	case *ast.RangeStmt:
		e.c.usesLoopLabels = true
		return e.rangeStmt(s, ret, label)
	}
	e.reject(n, "only labels directly on for or range loops are lowered")
	return ""
}

func (e Emitter) loopBranch(n *ast.BranchStmt) string {
	if n.Tok == token.BREAK || n.Tok == token.CONTINUE {
		exit, next := e.loopExit, e.loopNext
		if n.Label != nil {
			want, _ := e.p.Info.Uses[n.Label].(*types.Label)
			exit, next = "", ""
			for target := e.loopLabels; want != nil && target != nil; target = target.outer {
				if target.label == want {
					exit, next = target.exit, target.next
					break
				}
			}
			if exit == "" {
				e.reject(n.Label, "branch requires an enclosing labeled for or range loop")
			}
		}
		if n.Tok == token.BREAK && exit != "" {
			return exit + ";\n"
		}
		if n.Tok == token.CONTINUE && next != "" {
			return next + ";\n"
		}
	}
	e.reject(n, "unsupported branch "+n.Tok.String())
	return ""
}

func (e Emitter) forStmt(n *ast.ForStmt, ret types.Type, binding *types.Label) string {
	e.checkArrayForInitViews(n)
	init, post, cond := "", "", "true"
	if n.Init != nil {
		init = e.stmt(n.Init, ret)
	}
	if n.Post != nil {
		post = e.stmt(n.Post, ret)
	}
	if n.Cond != nil {
		cond = e.eval(n.Cond, nil)
	}
	loop := fmt.Sprintf("'go_loop_%d", n.Pos())
	body := fmt.Sprintf("'go_body_%d", n.Pos())
	// Continue exits the iteration's body block, not the Rust loop:
	// Go executes the target loop's post exactly once before retesting.
	child := e.loopChild(binding, "break "+loop, "break "+body)
	syntax := "while " + cond
	if n.Cond == nil {
		syntax = "loop"
	}
	bodyCode := ""
	if p := e.privateAdjacentRows[n]; p != nil {
		bodyCode = child.seq(n.Body.List[:2], ret)
		// Preserve all the ordinary statement-level admission checks and
		// bookkeeping; the alternative is only an emitted representation.
		_ = child.seq(n.Body.List[2:], ret)
		bodyCode += child.emitPrivateAdjacentRow(p)
	} else {
		bodyCode = child.seq(n.Body.List, ret)
	}
	fallback := "{\n" + init + loop + ": " + syntax + " {\n" + body + ": {\n" + bodyCode + "}\n" + post + "}\n}\n"
	if binding != nil {
		return fallback
	}
	return e.emitMarkedByteSearch(n, ret, fallback)
}
