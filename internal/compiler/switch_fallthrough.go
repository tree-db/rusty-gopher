package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func caseFallthrough(c *ast.CaseClause) ([]ast.Stmt, bool) {
	for i := len(c.Body) - 1; i >= 0; i-- {
		if _, empty := c.Body[i].(*ast.EmptyStmt); empty {
			continue
		}
		if b, ok := c.Body[i].(*ast.BranchStmt); ok && b.Tok == token.FALLTHROUGH && b.Label == nil {
			return c.Body[:i], true
		}
		break
	}
	return c.Body, false
}

func switchHasFallthrough(s *ast.SwitchStmt) bool {
	for _, raw := range s.Body.List {
		if _, yes := caseFallthrough(raw.(*ast.CaseClause)); yes {
			return true
		}
	}
	return false
}

// Go chooses the first matching case without running later case
// predicates. Default is the dispatch fallback, but its physical position
// matters to a fallthrough. The selected case number never changes while
// running the bodies: a body may reach a later body only by omitting its
// implicit switch break. Each case retains a separate lexical scope.
func (e Emitter) switchFallthrough(n *ast.SwitchStmt, ret types.Type) string {
	label := fmt.Sprintf("'go_switch_%d", n.Pos())
	child := e
	child.loopExit = "break " + label
	var b strings.Builder
	b.WriteString(label + ": {\n")
	if n.Init != nil {
		b.WriteString(e.stmt(n.Init, ret))
	}
	var tag types.Type
	if n.Tag != nil {
		e.checkSiblingTrapOrder([]ast.Expr{n.Tag}, "fallthrough switch tag mixes calls with potentially trapping operands")
		tag = types.Default(e.p.Info.TypeOf(n.Tag))
		fmt.Fprintf(&b, "let _g_switch_tag: %s = %s;\n", e.basic(tag, n.Tag), e.eval(n.Tag, tag))
	}
	fallback := len(n.Body.List)
	clauses := 0
	b.WriteString("let _g_switch_entry: usize = ")
	for i, raw := range n.Body.List {
		c := raw.(*ast.CaseClause)
		if len(c.List) == 0 {
			fallback = i
			continue
		}
		if clauses > 0 {
			b.WriteString(" else ")
		}
		clauses++
		// Case expressions are short-circuited left to right; only
		// siblings within each separately evaluated expression can mix.
		for _, x := range c.List {
			e.checkSiblingTrapOrder([]ast.Expr{x}, "fallthrough switch case mixes calls with potentially trapping operands")
		}
		fmt.Fprintf(&b, "if %s { %d }", e.switchCaseCondition(c, tag), i)
	}
	if clauses > 0 {
		fmt.Fprintf(&b, " else { %d };\n", fallback)
	} else {
		fmt.Fprintf(&b, "%d;\n", fallback)
	}
	for i, raw := range n.Body.List {
		c := raw.(*ast.CaseClause)
		body, falls := caseFallthrough(c)
		if falls && i+1 == len(n.Body.List) {
			e.reject(c, "final switch case cannot fall through")
		}
		op := "<="
		if i == 0 {
			op = "=="
		}
		fmt.Fprintf(&b, "if _g_switch_entry %s %d {\n", op, i)
		b.WriteString(child.seq(body, ret))
		if !falls {
			b.WriteString("break " + label + ";\n")
		}
		b.WriteString("}\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func (e Emitter) switchCaseCondition(c *ast.CaseClause, tag types.Type) string {
	predicates := make([]string, len(c.List))
	for i, x := range c.List {
		if tag == nil {
			predicates[i] = "(" + e.eval(x, types.Typ[types.Bool]) + ")"
		} else if code := e.emitEffectfulByteCase(c, x, tag); code != "" {
			predicates[i] = "(_g_switch_tag == (" + code + "))"
		} else {
			predicates[i] = "(_g_switch_tag == (" + e.eval(x, tag) + "))"
		}
	}
	return strings.Join(predicates, " || ")
}
