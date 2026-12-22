package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

// One selected source file per package, no globals, opaque imports or other
// functions: the sorted-ready package sequence is the whole initialization
// sequence. Do not implicitly choose an order for multiple files/init bodies.
func (c *Compiler) literalInitSequence(order []*Package, command *Package, tests string, profileOK func() bool) *closedPackageInitPlan {
	if len(order) < 2 || tests != "omit" {
		return nil
	}
	p := &closedPackageInitPlan{literalInits: map[*Package]*ast.FuncDecl{}}
	for _, q := range order {
		if len(q.Files) != 1 || q.ForTest != "" || c.testOnly[q.ImportPath] {
			return nil
		}
		f := q.Files[0]
		if strings.HasSuffix(c.fs.Position(f.Pos()).Filename, "_test.go") {
			return nil
		}
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
					return nil
				}
			}
		}
		for _, im := range f.Imports {
			if im.Name == nil || im.Name.Name != "_" || !c.closedInitLocalImport(q, im) {
				return nil
			}
		}
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
				continue
			}
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				return nil
			}
			if q == command && fn.Name.Name == "main" && len(fn.Body.List) == 0 {
				continue
			}
			if fn.Name.Name != "init" || p.literalInits[q] != nil || len(fn.Body.List) == 0 {
				return nil
			}
			for _, s := range fn.Body.List {
				st, ok := s.(*ast.ExprStmt)
				if !ok {
					return nil
				}
				call, ok := ast.Unparen(st.X).(*ast.CallExpr)
				if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					return nil
				}
				id, ok := ast.Unparen(call.Fun).(*ast.Ident)
				if !ok || q.Info.ObjectOf(id) != types.Universe.Lookup("println") {
					return nil
				}
				arg, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
				if !ok || arg.Kind != token.STRING {
					return nil
				}
				tv := q.Info.Types[arg]
				if tv.Value == nil || tv.Value.Kind() != constant.String {
					return nil
				}
			}
			p.literalInits[q] = fn
		}
	}
	if len(p.literalInits) == 0 {
		return nil
	}
	if !profileOK() {
		fail(closedPackageInitFeature, "literal init tasks require stock Go 1.26.3 Linux/amd64 v1, empty GOEXPERIMENT and GOFLAGS")
	}
	return c.scheduleLiteralInitTasks(p, order, command)
}

// Go 1.26.3's pkginit.MakeTask emits a task for main and for each package
// with an init body or a direct import that has an init task. The already
// checked all-package order supplies a dependency-first pass to discover
// those nodes, but is not their execution order.
func (c *Compiler) scheduleLiteralInitTasks(p *closedPackageInitPlan, order []*Package, command *Package) *closedPackageInitPlan {
	deps := make(map[*Package][]*Package)
	var tasks []*Package
	for _, q := range order {
		var imports []*Package
		for _, imp := range q.Type.Imports() {
			dep := c.selectedInitPackage(imp)
			if _, ok := deps[dep]; ok {
				imports = append(imports, dep)
			}
		}
		if q == command || p.literalInits[q] != nil || len(imports) != 0 {
			deps[q] = imports
			tasks = append(tasks, q)
		}
	}

	// The linker orders actual symbol names, including the escaped package
	// prefix and suffix. Carrier tasks constrain readiness but emit no call.
	symbols := make(map[*Package]string, len(tasks))
	owners := make(map[string]*Package, len(tasks))
	for _, q := range tasks {
		path := q.ImportPath
		if q == command {
			path = "main"
		}
		symbol := testLinknameSymbol(path, ".inittask")
		if owners[symbol] != nil {
			fail(closedPackageInitFeature, "duplicate Go init task symbol: "+symbol)
		}
		owners[symbol], symbols[q] = q, symbol
	}
	sort.Slice(tasks, func(i, j int) bool { return symbols[tasks[i]] < symbols[tasks[j]] })
	done := make(map[*Package]bool, len(tasks))
	for len(done) < len(tasks) {
		var next *Package
		for _, q := range tasks {
			if done[q] {
				continue
			}
			ready := true
			for _, dep := range deps[q] {
				if !done[dep] {
					ready = false
					break
				}
			}
			if ready {
				next = q
				break
			}
		}
		if next == nil {
			return nil
		}
		done[next] = true
		if p.literalInits[next] != nil {
			p.units = append(p.units, closedPackageInitUnit{pkg: next})
		}
	}
	return p
}

func (e Emitter) literalInitBody(d *ast.FuncDecl) string {
	if p := e.c.closedPackageInit; p == nil || p.literalInits[e.p] != d {
		return ""
	}
	var out strings.Builder
	out.WriteString("pub(crate) fn __rg_literal_init() {\n")
	for _, s := range d.Body.List {
		// The plan checked the underlying builtin identifier. Emit that same
		// callee; general call emission distinguishes parenthesized syntax.
		// Keep all source AST nodes and typed arguments unchanged.
		st := *s.(*ast.ExprStmt)
		call := *ast.Unparen(st.X).(*ast.CallExpr)
		call.Fun = ast.Unparen(call.Fun)
		st.X = &call
		out.WriteString(e.stmt(&st, nil))
	}
	out.WriteString("}\n")
	return out.String()
}
