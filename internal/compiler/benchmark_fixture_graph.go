package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

type benchmarkFixtureDecl struct {
	Go      string `json:"go"`
	Line    int    `json:"line"`
	Package string `json:"package"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
}

type benchmarkFixtureVertex struct {
	edges []*benchmarkFixtureVertex
}

func plainBenchmarkDeclDoc(doc *ast.CommentGroup) bool {
	if doc != nil {
		for _, cm := range doc.List {
			if strings.HasPrefix(cm.Text, "//go:") {
				return false
			}
		}
	}
	return true
}

// The full Go build and types were checked before selection. Only ordinary
// private test functions and private named test structs plus their declared
// methods can be erased here; globals (including blank bindings), init, and
// all other declarations can keep the graph live. A struct and its methods
// are one vertex: a retained value might use an interface or a promoted
// method without spelling that implementation's name.
func (c *Compiler) omittedBenchmarkFixtureGraph(packages []*Package, bench map[*ast.FuncDecl]bool,
	omitted map[*ast.FuncDecl]bool) (map[ast.Decl]bool, []benchmarkFixtureDecl) {
	if len(bench) == 0 {
		return nil, nil
	}
	for _, k := range c.keys() {
		for _, f := range c.pkgs[k].Files {
			for _, g := range f.Comments {
				for _, cm := range g.List {
					if strings.HasPrefix(cm.Text, "//go:linkname") {
						return nil, nil // A linker reference need not have a typed Go use.
					}
				}
			}
		}
	}
	type testFile struct {
		p    *Package
		f    *ast.File
		name string
	}
	var testFiles []testFile
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, f := range p.Files {
			at := c.fs.File(f.Pos())
			if at == nil || !strings.HasSuffix(at.Name(), "_test.go") || !in(c.root, at.Name()) {
				continue
			}
			rel, err := filepath.Rel(c.root, at.Name())
			if err == nil {
				testFiles = append(testFiles, testFile{p, f, filepath.ToSlash(rel)})
			}
		}
	}
	byDecl := map[ast.Decl]*benchmarkFixtureVertex{}
	byObj := map[types.Object]*benchmarkFixtureVertex{}
	rows := map[ast.Decl]benchmarkFixtureDecl{}
	bind := func(f testFile, d ast.Decl, name, kind string, obj types.Object, vertex *benchmarkFixtureVertex) {
		byDecl[d], byObj[obj] = vertex, vertex
		rows[d] = benchmarkFixtureDecl{f.name, c.fs.PositionFor(d.Pos(), false).Line, f.p.ImportPath, name, kind}
	}
	for _, f := range testFiles {
		for _, d := range f.f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE || len(g.Specs) != 1 || !plainBenchmarkDeclDoc(g.Doc) {
				continue
			}
			spec := g.Specs[0].(*ast.TypeSpec)
			if spec.Assign.IsValid() || spec.TypeParams != nil || !plainBenchmarkDeclDoc(spec.Doc) ||
				ast.IsExported(spec.Name.Name) || spec.Name.Name == "_" {
				continue
			}
			if _, ok := spec.Type.(*ast.StructType); !ok {
				continue
			}
			obj, ok := f.p.Info.Defs[spec.Name].(*types.TypeName)
			if ok {
				bind(f, d, obj.Name(), "benchmark-type", obj, &benchmarkFixtureVertex{})
			}
		}
	}
	for _, f := range testFiles {
		for _, d := range f.f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil || omitted[fn] || fn.Name.Name == "init" || fn.Name.Name == "_" ||
				fn.Type.TypeParams != nil || !plainBenchmarkDeclDoc(fn.Doc) {
				continue
			}
			obj, ok := f.p.Info.Defs[fn.Name].(*types.Func)
			if !ok {
				continue
			}
			sig := obj.Type().(*types.Signature)
			if sig.Recv() == nil {
				if !obj.Exported() {
					bind(f, d, obj.Name(), "benchmark-helper", obj, &benchmarkFixtureVertex{})
				}
				continue
			}
			t := types.Unalias(sig.Recv().Type())
			if ptr, ok := t.(*types.Pointer); ok {
				t = types.Unalias(ptr.Elem())
			}
			if n, ok := t.(*types.Named); ok && n.TypeArgs().Len() == 0 && byObj[n.Obj()] != nil {
				bind(f, d, n.Obj().Name()+"."+obj.Name(), "benchmark-method", obj, byObj[n.Obj()])
			}
		}
	}
	if len(byDecl) == 0 {
		return nil, nil
	}
	var retainedSeeds, benchmarkSeeds []*benchmarkFixtureVertex
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				fn, _ := d.(*ast.FuncDecl)
				owner := byDecl[d]
				ast.Inspect(d, func(n ast.Node) bool {
					id, ok := n.(*ast.Ident)
					if !ok {
						return true
					}
					to := byObj[p.Info.Uses[id]]
					if to == nil || to == owner {
						return true
					}
					switch {
					case owner != nil:
						owner.edges = append(owner.edges, to)
					case bench[fn]:
						benchmarkSeeds = append(benchmarkSeeds, to)
					default:
						retainedSeeds = append(retainedSeeds, to)
					}
					return true
				})
			}
		}
	}
	reached := func(todo []*benchmarkFixtureVertex) map[*benchmarkFixtureVertex]bool {
		seen := map[*benchmarkFixtureVertex]bool{}
		for len(todo) != 0 {
			v := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if !seen[v] {
				seen[v] = true
				todo = append(todo, v.edges...)
			}
		}
		return seen
	}
	benchGraph := reached(benchmarkSeeds)
	// An otherwise unused private declaration remains in the emitted
	// source. Preserve anything it refers to, even if a benchmark also
	// needs that dependency.
	for _, v := range byDecl {
		if !benchGraph[v] {
			retainedSeeds = append(retainedSeeds, v)
		}
	}
	retainedGraph := reached(retainedSeeds)
	dropped := map[ast.Decl]bool{}
	var receipt []benchmarkFixtureDecl
	for d, v := range byDecl {
		if benchGraph[v] && !retainedGraph[v] {
			dropped[d] = true
			receipt = append(receipt, rows[d])
		}
	}
	sort.Slice(receipt, func(i, j int) bool {
		a, b := receipt[i], receipt[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Name < b.Name
	})
	return dropped, receipt
}
