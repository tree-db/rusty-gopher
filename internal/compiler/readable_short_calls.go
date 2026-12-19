package compiler

import (
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

// A physical Rust leaf can privately import a sibling Go function via its
// parent module. Reserve the entire destination leaf, not just its call site:
// a source binding or alias elsewhere in the file must never be shadowed.
type readableShortCalls struct {
	reserved map[string]bool
	used     map[string]*types.Func
}

func (c *Compiler) readableCallsFor(p *Package, file *ast.File) *readableShortCalls {
	if c.rustLayout == nil {
		return nil
	}
	out := &readableShortCalls{
		reserved: map[string]bool{"alloc": true, "core": true, "std": true, "test": true},
		used:     make(map[string]*types.Func),
	}
	for _, n := range c.rustLayout.modules {
		out.reserved[n] = true
	}
	for _, n := range c.rustLayout.leaves {
		out.reserved[n] = true
	}
	reserve := func(o types.Object) {
		if o == nil || o.Name() == "_" {
			return
		}
		out.reserved[c.readableName(o, o.Name())] = true
		// Import aliases and unrendered bindings may not have a layout
		// entry. Keep their readable spelling reserved, too.
		if c.rustLayout.objects[o] == "" {
			base := readableSnake(o.Name())
			if readableRustKeyword(base) {
				base += "_"
			}
			out.reserved[base] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			reserve(p.Info.Implicits[x])
		case *ast.Ident:
			reserve(p.Info.Defs[x])
		case *ast.SelectorExpr:
			if s := p.Info.Selections[x]; s != nil {
				reserve(s.Obj())
			}
		}
		return true
	})
	return out
}

func (e Emitter) ordinaryDirectCallee(n *ast.CallExpr) string {
	full := e.eval(n.Fun, nil)
	plan := e.shortCalls
	if plan == nil {
		return full
	}
	id, ok := n.Fun.(*ast.Ident)
	if !ok {
		return full // Preserve selectors, imported functions and indirect callees.
	}
	fn, ok := e.p.Info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() != e.p.Type || fn.Parent() != e.p.Type.Scope() {
		return full
	}
	if _, example := e.c.testExamples[fn]; example || e.c.testRoots[fn] ||
		e.c.testHelpers[fn] != nil || e.c.benchmarkHandles[fn] != nil {
		return full
	}
	physical := e.c.fs.File(fn.Pos())
	if physical == nil || physical == e.rustSource || e.c.rustLayout.leaves[physical] == "" {
		return full
	}
	if strings.HasSuffix(physical.Name(), "_test.go") {
		// A plain same-package test helper is OK. Runner-only declarations
		// and all production-to-test edges keep their original path.
		if !e.test || looksLikeGoTest(fn.Name(), "Fuzz") {
			return full
		}
	}
	short := e.c.rustLayout.objects[fn]
	if short == "" || strings.HasPrefix(short, "go_") || strings.HasPrefix(short, "_") ||
		plan.reserved[short] || full != "crate::"+e.c.layoutPackageMember(e.p.ImportPath, fn, fn.Name()) {
		return full
	}
	if previous := plan.used[short]; previous != nil && previous != fn {
		return full
	}
	plan.used[short] = fn
	return short
}

func (p *readableShortCalls) rust() string {
	if p == nil || len(p.used) == 0 {
		return ""
	}
	names := make([]string, 0, len(p.used))
	for n := range p.used {
		names = append(names, n)
	}
	sort.Strings(names)
	if len(names) == 1 {
		return "use super::" + names[0] + ";\n\n"
	}
	return "use super::{" + strings.Join(names, ", ") + "};\n\n"
}
