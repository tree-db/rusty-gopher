package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// recursiveRangeWalk is a typed suspension point, not a graph pattern. A void
// invocation contains a single top-level slice range. Each iteration makes
// exactly one direct self-call. Nothing else can enter a recursive invocation.
// A parameter tuple and the range cursor are sufficient to resume the parent.
type recursiveRangeWalk struct {
	before, after []ast.Stmt
	loop          *ast.RangeStmt
	call          *ast.CallExpr
}

func (e Emitter) planRecursiveRangeWalk(p *recursiveLocal) *recursiveRangeWalk {
	ii := e.p.Info
	body := p.body.Body.List
	var sole *ast.CallExpr
	ok := true
	ast.Inspect(p.body.Body, func(n ast.Node) bool {
		if c, isCall := n.(*ast.CallExpr); isCall {
			if id, isID := ast.Unparen(c.Fun).(*ast.Ident); isID && ii.Uses[id] == p.v {
				ok = sole == nil
				sole = c
			}
		}
		return ok
	})
	if !ok || sole == nil {
		return nil
	}
	for i, s := range body {
		r, ok := s.(*ast.RangeStmt)
		if !ok || len(r.Body.List) != 1 || (r.Key != nil && r.Tok != token.DEFINE) {
			continue
		}
		stmt, ok := r.Body.List[0].(*ast.ExprStmt)
		if !ok || ast.Unparen(stmt.X) != sole {
			continue
		}
		t := ii.TypeOf(r.X)
		if e.nominalSlice(t) != nil {
			t = t.Underlying()
		}
		if _, ok := t.(*types.Slice); !ok {
			continue
		}
		// Prefix locals are live in Enter only, including when evaluating
		// the range operand. Resume can use parameters, shared captures or
		// freshly rebound iteration variables, but not a prefix local. Use
		// Go object identity so an unrelated same-spelled local is harmless.
		crosses := func(root ast.Node) bool {
			found := false
			ast.Inspect(root, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := ii.Uses[id].(*types.Var); ok && !v.IsField() &&
						p.body.Body.Lbrace < v.Pos() && v.Pos() < r.Pos() {
						found = true
					}
				}
				return !found
			})
			return found
		}
		if crosses(sole) {
			return nil
		}
		for _, s := range body[i+1:] {
			if crosses(s) {
				return nil
			}
		}
		return &recursiveRangeWalk{body[:i], body[i+1:], r, sole}
	}
	return nil
}

func rustRecursiveTuple(items []string) string {
	if len(items) == 1 {
		return "(" + items[0] + ",)"
	}
	return "(" + strings.Join(items, ", ") + ")"
}

func (e Emitter) recursiveRangeBody(p *recursiveLocal, names, typ []string) string {
	w := p.rangeWalk
	// A bare Go return completes just the active invocation. Prior
	// invocations are continuations on the heap; no Rust call resumes them.
	e.recursiveResume = "'go_recursive_work"
	e.typedRecover = nil
	params, paramTypes := rustRecursiveTuple(names), rustRecursiveTuple(typ)
	bind := make([]string, len(names))
	for i, n := range names {
		bind[i] = "mut " + n
	}
	pattern := rustRecursiveTuple(bind)

	var b strings.Builder
	fmt.Fprintf(&b, "enum _GoRecursiveFrame { Enter(%s), Resume(%s, %s, i64, i64), }\n", paramTypes, paramTypes, e.valueType(e.p.Info.TypeOf(w.loop.X), w.loop.X))
	// Each suspended invocation has exactly one heap frame. Enter runs
	// its prefix, Resume either defers the next iteration and enters one
	// child, or runs its suffix. Popping returns to the nearest parent.
	// Leaf invocations and outer calls that return early need no frames.
	b.WriteString("let mut _g_recursive_stack = Vec::new();\n")
	fmt.Fprintf(&b, "let mut _g_recursive_next = Some(_GoRecursiveFrame::Enter(%s));\n", params)
	b.WriteString("'go_recursive_work: while let Some(_g_recursive_frame) = _g_recursive_next.take().or_else(|| _g_recursive_stack.pop()) {\nmatch _g_recursive_frame {\n")
	fmt.Fprintf(&b, "_GoRecursiveFrame::Enter(%s) => {\n", pattern)
	b.WriteString(e.seq(w.before, nil))
	source := ""
	if v := e.globalVar(w.loop.X); v != nil && e.recordTable(v.Type(), w.loop.X) {
		source = e.evalTableRead(w.loop.X)
	} else {
		source = e.eval(w.loop.X, nil)
	}
	fmt.Fprintf(&b, "let _g_recursive_slice = %s;\nlet _g_recursive_len = _g_recursive_slice.len();\n", source)
	fmt.Fprintf(&b, "_g_recursive_next = Some(_GoRecursiveFrame::Resume(%s, _g_recursive_slice, 0, _g_recursive_len));\n}\n", params)
	fmt.Fprintf(&b, "_GoRecursiveFrame::Resume(%s, _g_recursive_slice, _g_recursive_index, _g_recursive_len) => {\n", pattern)
	b.WriteString("if _g_recursive_index < _g_recursive_len {\n")
	// Read each child from the saved header just before its call. Child
	// code can mutate later entries through an alias, but cannot replace
	// this range's header nor extend its snapshotted iteration count.
	// The inner block also keeps range variables from shadowing frame
	// parameters when ownership is moved into the deferred parent frame.
	b.WriteString("let _g_recursive_child = {\n")
	if v, _ := w.loop.Key.(*ast.Ident); v != nil && v.Name != "_" {
		fmt.Fprintf(&b, "let %s = _g_recursive_index;\n", e.lhs(v))
	}
	if v, _ := w.loop.Value.(*ast.Ident); v != nil && v.Name != "_" {
		fmt.Fprintf(&b, "let %s = _g_recursive_slice.get(_g_recursive_index as usize);\n", e.lhs(v))
	}
	args := e.recursiveArgs(&b, w.call, p)
	fmt.Fprintf(&b, "%s\n};\n", rustRecursiveTuple(args))
	fmt.Fprintf(&b, "_g_recursive_stack.push(_GoRecursiveFrame::Resume(%s, _g_recursive_slice, _g_recursive_index + 1, _g_recursive_len));\n", params)
	b.WriteString("_g_recursive_next = Some(_GoRecursiveFrame::Enter(_g_recursive_child));\n")
	b.WriteString("} else {\n")
	b.WriteString(e.seq(w.after, nil))
	b.WriteString("}\n}\n}\n}\n")
	return b.String()
}
