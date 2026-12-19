package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type closedExampleFixtures struct {
	decls   map[ast.Decl]bool
	imports map[*ast.ImportSpec]bool
	rows    []benchmarkFixtureDecl
}

func exampleImportFunc(p *Package, call *ast.CallExpr) *types.Func {
	id := qualifiedGenericCallee(p.Info, call.Fun)
	if id == nil {
		return nil
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	return fn
}

func exactExampleMath(p *Package, call *ast.CallExpr) bool {
	fn := exampleImportFunc(p, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "math" || call.Ellipsis.IsValid() {
		return false
	}
	arity := map[string]int{"Copysign": 2, "Inf": 1, "NaN": 0}
	n, ok := arity[fn.Name()]
	if !ok || len(call.Args) != n || !types.Identical(p.Info.TypeOf(call), types.Typ[types.Float64]) {
		return false
	}
	for _, arg := range call.Args {
		if p.Info.Types[arg].Value == nil {
			return false
		}
	}
	return true
}

func examplePrivateGlobal(p *Package, id *ast.Ident) *types.Var {
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() || v.Exported() || v.Name() == "_" {
		return nil
	}
	return v
}

func exampleNil(p *Package, x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
}

// This proves non-execution of a temporary address-as-word fixture only.
// It does not lower a pointer or let unsafe become a native adapter.
func deadExampleAddressWord(p *Package, call *ast.CallExpr) bool {
	if !p.Info.Types[call.Fun].IsType() || !types.Identical(p.Info.TypeOf(call), types.Typ[types.Uintptr]) || len(call.Args) != 1 {
		return false
	}
	ptr, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if ptr == nil || !p.Info.Types[ptr.Fun].IsType() || !types.Identical(p.Info.TypeOf(ptr), types.Typ[types.UnsafePointer]) || len(ptr.Args) != 1 {
		return false
	}
	if exampleNil(p, ptr.Args[0]) {
		return true
	}
	addr, _ := ast.Unparen(ptr.Args[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return false
	}
	id, _ := ast.Unparen(addr.X).(*ast.Ident)
	return id != nil && examplePrivateGlobal(p, id) != nil
}

func deadExampleValue(p *Package, x ast.Expr, budget *int) bool {
	*budget -= 1
	if *budget < 0 || x == nil {
		return false
	}
	if p.Info.Types[x].Value != nil || exampleNil(p, x) {
		return true
	}
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		return examplePrivateGlobal(p, x) != nil
	case *ast.CallExpr:
		return exactExampleMath(p, x) || deadExampleAddressWord(p, x)
	case *ast.CompositeLit:
		t := p.Info.TypeOf(x)
		if t == nil {
			return false
		}
		layout := types.SizesFor("gc", "amd64")
		switch u := t.Underlying().(type) {
		case *types.Slice:
			n := layout.Sizeof(u.Elem())
			if n < 0 || n > 4096 || n != 0 && int64(len(x.Elts)) > 4096/n {
				return false
			}
		case *types.Array, *types.Struct:
			n := layout.Sizeof(t)
			if n < 0 || n > 4096 {
				return false
			}
		default:
			return false
		}
		for _, elt := range x.Elts {
			if _, keyed := elt.(*ast.KeyValueExpr); keyed || !deadExampleValue(p, elt, budget) {
				return false
			}
		}
		return true
	}
	return false
}

func boundedScalarExample(p *Package, d *ast.FuncDecl, open map[*types.Func]*openScalarGeneric) bool {
	scalar := func(x ast.Expr) bool {
		b, _ := types.Unalias(p.Info.TypeOf(x)).(*types.Basic)
		return b != nil && b.Info()&(types.IsInteger|types.IsFloat|types.IsString|types.IsBoolean) != 0
	}
	var expr func(ast.Expr) bool
	expr = func(x ast.Expr) bool {
		if !scalar(x) {
			return false
		}
		if p.Info.Types[x].Value != nil {
			return true
		}
		switch x := ast.Unparen(x).(type) {
		case *ast.Ident:
			v, _ := p.Info.ObjectOf(x).(*types.Var)
			return v != nil && v.Pkg() == p.Type && v.Parent() != p.Type.Scope()
		case *ast.CallExpr:
			if exactExampleMath(p, x) {
				return true
			}
			if open[exampleImportFunc(p, x)] == nil || x.Ellipsis.IsValid() {
				return false
			}
			for _, arg := range x.Args {
				if !expr(arg) {
					return false
				}
			}
			return true
		}
		return false
	}
	for _, raw := range d.Body.List {
		switch s := raw.(type) {
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Lhs) != len(s.Rhs) {
				return false
			}
			for i, l := range s.Lhs {
				id, _ := l.(*ast.Ident)
				if id == nil || p.Info.Defs[id] == nil || !expr(s.Rhs[i]) {
					return false
				}
			}
		case *ast.ExprStmt:
			call, _ := ast.Unparen(s.X).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() {
				return false
			}
			fn := exampleImportFunc(p, call)
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Name() != "Println" {
				return false
			}
			for _, arg := range call.Args {
				if !expr(arg) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

// A skipped API import may still initialize. Keep all bindings and use this
// extra check only to prove that an opaque non-harness stock dependency can't
// start effects which could observe the elided fixture afterwards.
func exampleNativeInputs(p GoPackage) bool {
	return len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+len(p.CXXFiles)+len(p.MFiles)+len(p.HFiles)+
		len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)+len(p.SysoFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns) != 0
}

func (c *Compiler) closedExampleOpaqueImport(path string, listed map[string]GoPackage, harness map[string]bool) bool {
	p := listed[path]
	if !p.Standard || !p.Goroot || p.ForTest != "" || p.ImportPath != path || !p.DepOnly ||
		p.Dir != filepath.Join(c.root, filepath.FromSlash(path)) || !filepath.IsAbs(p.Export) ||
		len(p.ImportMap) != 0 || exampleNativeInputs(p) {
		return false
	}
	for _, dep := range p.Imports {
		if !harness[dep] {
			return false
		}
	}
	if len(p.GoFiles) == 0 {
		return false
	}
	for _, n := range p.GoFiles {
		if filepath.Base(n) != n || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			return false
		}
		source := filepath.Join(p.Dir, n)
		info, err := os.Lstat(source)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		f, err := parser.ParseFile(token.NewFileSet(), source, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil || !closedExampleDirectives(f) || f.Name.Name != p.Name {
			return false
		}
		for _, im := range f.Imports {
			if !harness[selectedTestImport(im)] || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
				return false
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					return false
				}
			case *ast.FuncDecl:
				if d.Body == nil || d.Name.Name == "init" {
					return false
				}
			}
		}
	}
	return true
}

func (c *Compiler) closedSelectedExampleFixtures(primary, external *Package,
	omitted map[*ast.FuncDecl]bool, listed map[string]GoPackage) *closedExampleFixtures {
	if len(c.pkgs) != 2 || primary == nil || external == nil || c.files["go2rust-stock-stdlib.json"] == nil {
		return nil
	}
	if exampleNativeInputs(primary.GoPackage) || exampleNativeInputs(external.GoPackage) {
		return nil
	}
	tool := exec.Command("go", "env", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	tool.Dir = c.root
	tool.Env = append(os.Environ(), "GOWORK=off")
	version, err := tool.Output()
	if err != nil || strings.TrimSpace(string(version)) != "go1.26.3" {
		return nil
	}
	open := map[*types.Func]*openScalarGeneric{}
	for _, f := range primary.Files {
		if strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") || !closedExampleDirectives(f) ||
			len(f.Imports) != 0 {
			return nil
		}
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.GenDecl:
				if x.Tok == token.VAR {
					return nil
				}
			case *ast.FuncDecl:
				if x.Body == nil || x.Name.Name == "init" {
					return nil
				}
				fn, _ := primary.Info.Defs[x.Name].(*types.Func)
				if fn == nil {
					return nil
				}
				if g := openGenericHeader(primary, x, fn.Type().(*types.Signature)); g != nil {
					open[fn] = g
				}
			}
		}
	}
	for _, g := range open {
		if _, ok := g.render(open); !ok {
			return nil
		}
	}
	if len(open) == 0 {
		return nil
	}
	type fixture struct {
		d *ast.GenDecl
		f *ast.File
	}
	p := external
	candidates := map[*types.Var]fixture{}
	owners := map[ast.Decl]*types.Var{}
	var unsafeImports []*ast.ImportSpec
	budget := 512
	harness := nativeGoTestHarnessPackages(listed)
	for _, f := range p.Files {
		if !closedExampleDirectives(f) || !strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
			return nil
		}
		for _, im := range f.Imports {
			path := selectedTestImport(im)
			if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
				return nil
			}
			switch {
			case path == "unsafe":
				if !harness[path] || testImportObject(p, im) == nil {
					return nil
				}
				unsafeImports = append(unsafeImports, im)
			case path == primary.ImportPath || harness[path]:
			default:
				if !c.closedExampleOpaqueImport(path, listed, harness) {
					return nil
				}
			}
		}
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if !omitted[x] && (x.Recv != nil || x.Body == nil || x.Name.Name == "init" || !boundedScalarExample(p, x, open)) {
					return nil
				}
			case *ast.GenDecl:
				if x.Tok == token.IMPORT {
					continue
				}
				if x.Tok != token.VAR || len(x.Specs) != 1 {
					return nil
				}
				spec := x.Specs[0].(*ast.ValueSpec)
				if len(spec.Names) != 1 || len(spec.Values) != 1 || !deadExampleValue(p, spec.Values[0], &budget) {
					return nil
				}
				v := examplePrivateGlobal(p, spec.Names[0])
				if v == nil {
					return nil
				}
				candidates[v], owners[d] = fixture{x, f}, v
			}
		}
	}
	if len(unsafeImports) == 0 || len(candidates) == 0 {
		return nil
	}
	edges := map[*types.Var][]*types.Var{}
	var skipped, retained []*types.Var
	for _, f := range p.Files {
		for _, d := range f.Decls {
			fn, _ := d.(*ast.FuncDecl)
			ast.Inspect(d, func(n ast.Node) bool {
				id, _ := n.(*ast.Ident)
				if id == nil {
					return true
				}
				to, _ := p.Info.Uses[id].(*types.Var)
				if _, ok := candidates[to]; ok {
					if from := owners[d]; from != nil {
						edges[from] = append(edges[from], to)
					} else if omitted[fn] {
						skipped = append(skipped, to)
					} else {
						retained = append(retained, to)
					}
				}
				return true
			})
		}
	}
	reach := func(todo []*types.Var) map[*types.Var]bool {
		seen := map[*types.Var]bool{}
		for len(todo) != 0 {
			v := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if !seen[v] {
				seen[v] = true
				todo = append(todo, edges[v]...)
			}
		}
		return seen
	}
	unselected := reach(skipped)
	for v := range candidates {
		if !unselected[v] {
			retained = append(retained, v)
		}
	}
	keep := reach(retained)
	plan := &closedExampleFixtures{decls: map[ast.Decl]bool{}, imports: map[*ast.ImportSpec]bool{}}
	for v, x := range candidates {
		if !unselected[v] || keep[v] {
			continue
		}
		path, err := filepath.Rel(c.root, c.fs.File(x.f.Pos()).Name())
		if err != nil || !in(c.root, c.fs.File(x.f.Pos()).Name()) {
			return nil
		}
		plan.decls[x.d] = true
		plan.rows = append(plan.rows, benchmarkFixtureDecl{
			Go: filepath.ToSlash(path), Line: c.fs.PositionFor(x.d.Pos(), false).Line,
			Package: p.ImportPath, Name: v.Name(), Kind: "closed-example-fixture",
		})
	}
	for _, im := range unsafeImports {
		obj := testImportObject(p, im)
		live := false
		for _, f := range p.Files {
			for _, d := range f.Decls {
				fn, _ := d.(*ast.FuncDecl)
				if omitted[fn] || plan.decls[d] {
					continue
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == obj {
						live = true
					}
					return !live
				})
			}
		}
		if live {
			return nil
		}
		plan.imports[im] = true
	}
	if len(plan.decls) == 0 {
		return nil
	}
	sortClosedExampleFixtureRows(plan.rows)
	return plan
}

func sortClosedExampleFixtureRows(rows []benchmarkFixtureDecl) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Name < b.Name
	})
}

func closedExampleDirectives(f *ast.File) bool {
	for _, g := range f.Comments {
		for _, cm := range g.List {
			if strings.HasPrefix(cm.Text, "//go:") && !strings.HasPrefix(cm.Text, "//go:build ") &&
				!strings.HasPrefix(cm.Text, "//go:generate ") ||
				strings.HasPrefix(cm.Text, "//line ") || strings.HasPrefix(cm.Text, "/*line ") {
				return false
			}
		}
	}
	return true
}

func (c *Compiler) applyClosedExampleImports(p *Package, plan *closedExampleFixtures) {
	for _, f := range p.Files {
		imports := f.Imports[:0]
		for _, im := range f.Imports {
			if !plan.imports[im] {
				imports = append(imports, im)
			}
		}
		f.Imports = imports
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
				out := g.Specs[:0]
				for _, spec := range g.Specs {
					im := spec.(*ast.ImportSpec)
					if !plan.imports[im] {
						out = append(out, spec)
					}
				}
				g.Specs = out
			}
		}
	}
}
