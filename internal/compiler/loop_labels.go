package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Emitter values are copied when entering a body. This immutable chain keeps
// enclosing loop and restart destinations, by their Go object identities.
type loopLabelTarget struct {
	label      *types.Label
	exit, next string
	restart    string
	jumps      map[*ast.BranchStmt]bool
	outer      *loopLabelTarget
}

// A readable for statement records only branches actually rendered to its
// constructed targets. Nested emitters inherit the chain. Each destination
// is local to its syntax position, and switch breaks use their own target.
type forLabelUse struct {
	outer               *forLabelUse
	exit, next          string
	breakUsed, nextUsed bool
}

func (e Emitter) noteForLabelUse(tok token.Token, dest string) {
	for target := e.forLabelUses; target != nil; target = target.outer {
		if tok == token.BREAK && target.exit == dest {
			target.breakUsed = true
			return
		}
		if tok == token.CONTINUE && target.next == dest {
			target.nextUsed = true
			return
		}
	}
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
	if n.Tok == token.GOTO && e.activeSwitchRestart && e.localSwitchRestart != nil && e.localSwitchRestart.jumps[n] {
		return "continue " + e.localSwitchRestart.rustLabel() + ";\n"
	}
	if n.Tok == token.GOTO && e.activeForwardLocalLabels && e.forwardLocalLabels != nil {
		if target := e.forwardLocalLabels.jumps[n]; target != nil {
			return "break " + forwardLocalRustLabel(target) + ";\n"
		}
	}
	if n.Tok == token.GOTO && n.Label != nil {
		want, _ := e.p.Info.Uses[n.Label].(*types.Label)
		for target := e.loopLabels; want != nil && target != nil; target = target.outer {
			if _, checked := target.jumps[n]; target.label == want && checked {
				target.jumps[n] = true
				return target.restart + ";\n"
			}
		}
	}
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
			e.noteForLabelUse(n.Tok, exit)
			return exit + ";\n"
		}
		if n.Tok == token.CONTINUE && next != "" {
			e.noteForLabelUse(n.Tok, next)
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
	var use *forLabelUse
	if e.c.rustLayout != nil {
		use = &forLabelUse{outer: child.forLabelUses, exit: child.loopExit, next: child.loopNext}
		child.forLabelUses = use
	}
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
	if use == nil || use.breakUsed {
		syntax = loop + ": " + syntax
	}
	if use == nil || use.nextUsed {
		bodyCode = body + ": {\n" + bodyCode + "}\n"
	} else if n.Post != nil {
		// Keep the Go body's scope separate from the post. A body
		// declaration can shadow a binding from the loop init.
		bodyCode = "{\n" + bodyCode + "}\n"
	}
	fallback := init + syntax + " {\n" + bodyCode + post + "}\n"
	if use == nil || n.Init != nil {
		fallback = "{\n" + fallback + "}\n"
	}
	if binding != nil {
		return fallback
	}
	return e.emitMarkedByteSearch(n, ret, fallback)
}
