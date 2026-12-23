package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

const indexedSortSliceFeature = "typed sort.Slice live indexed callback"

type indexedSortSliceSite struct {
	data  *types.Var
	less  *ast.FuncLit
	index [2]*types.Var
}

func (c *Compiler) collectIndexedSortSlices() {
	if c.pkgs["sort"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		hasSort := false
		for _, imp := range p.Type.Imports() {
			hasSort = hasSort || imp.Path() == "sort"
		}
		if !hasSort {
			continue
		}
		for _, f := range p.Files {
			for _, decl := range f.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || d.Body == nil || d.Name.Name == "init" || d.Type.TypeParams != nil {
					continue
				}
				sites := map[*ast.CallExpr]*indexedSortSliceSite{}
				proved := map[*ast.FuncLit]bool{}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					if _, closure := n.(*ast.FuncLit); closure {
						return false
					}
					s, _ := n.(*ast.ExprStmt)
					if s == nil {
						return true
					}
					call, _ := ast.Unparen(s.X).(*ast.CallExpr)
					if call == nil {
						return true
					}
					if c.exactIndexedSortSlice(p, call) {
						if site := e.proveIndexedSortSlice(call); site != nil {
							sites[call], proved[site.less] = site, true
						}
					}
					return true
				})
				if len(sites) == 0 {
					continue
				}
				unsafe := blockedIndexedSortData(p, d.Body, sites, proved)
				for call, site := range sites {
					if unsafe[site.data] {
						continue
					}
					if c.indexedSortSlices == nil {
						c.indexedSortSlices = make(map[*ast.CallExpr]*indexedSortSliceSite)
					}
					c.indexedSortSlices[call] = site
				}
			}
		}
	}
}

func (c *Compiler) exactIndexedSortSlice(p *Package, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Slice" {
		return false
	}
	fn := c.standardImportedFunc(p, call)
	return fn != nil && fn.Pkg().Path() == "sort" && fn.Pkg().Scope().Lookup("Slice") == fn
}

// Other closures sharing the variable might rebind it or hold a mutable
// borrow of its header; aliasing copies of the already-evaluated slice value
// are fine. Do not infer anything about an unproved nested closure.
func blockedIndexedSortData(p *Package, body *ast.BlockStmt, sites map[*ast.CallExpr]*indexedSortSliceSite, proved map[*ast.FuncLit]bool) map[*types.Var]bool {
	targets := make(map[*types.Var]bool)
	for _, site := range sites {
		targets[site.data] = true
	}
	bad := make(map[*types.Var]bool)
	mark := func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, _ := p.Info.ObjectOf(id).(*types.Var); targets[v] {
				bad[v] = true
			}
		}
		return true
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			if !proved[x] {
				ast.Inspect(x.Body, mark)
			}
			return false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				ast.Inspect(x.X, mark)
				return false
			}
		}
		return true
	})
	return bad
}

func (e Emitter) proveIndexedSortSlice(call *ast.CallExpr) *indexedSortSliceSite {
	p := e.p
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	id, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	less, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if id == nil || less == nil {
		return nil
	}
	data, _ := p.Info.ObjectOf(id).(*types.Var)
	if data == nil || data.Pkg() != p.Type || data.Parent() == nil || data.Parent() == p.Type.Scope() {
		return nil
	}
	slice, ok := data.Type().(*types.Slice)
	if !ok || !e.indexedSortSliceElement(slice.Elem()) {
		return nil // no dynamic interface, pointer, or named slice adapter
	}
	sig, _ := p.Info.TypeOf(less).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil
	}
	s := &indexedSortSliceSite{data: data, less: less}
	for i := 0; i < 2; i++ {
		v := sig.Params().At(i)
		if v.Name() == "" || v.Name() == "_" || !types.Identical(v.Type(), types.Typ[types.Int]) {
			return nil
		}
		s.index[i] = v
	}
	budget := 128
	if !s.body(p, less.Body.List, nil, e.exactBytesLexCompare, &budget) {
		return nil
	}
	return s
}

// Reuse only element representations already proved by their owning emitter.
func (e Emitter) indexedSortSliceElement(t types.Type) bool {
	if testPrintScalar(t) != nil {
		return true
	}
	n, ok := t.(*types.Named)
	if !ok || n.Obj().Pkg() != e.p.Type || n.TypeParams().Len() != 0 {
		return false
	}
	if e.c.lexicalTestByteRecords[n] != nil {
		return true
	}
	r := testPrintRecord(n)
	return n.Obj().Parent() == e.p.Type.Scope() && r != nil && r.NumFields() > 0 && r.NumFields() <= 16 &&
		types.NewMethodSet(types.NewPointer(n)).Len() == 0
}

func (s *indexedSortSliceSite) row(p *Package, x ast.Expr) bool {
	idx, _ := ast.Unparen(x).(*ast.IndexExpr)
	if idx == nil {
		return false
	}
	host, _ := ast.Unparen(idx.X).(*ast.Ident)
	at, _ := ast.Unparen(idx.Index).(*ast.Ident)
	return host != nil && at != nil && p.Info.ObjectOf(host) == s.data &&
		(p.Info.ObjectOf(at) == s.index[0] || p.Info.ObjectOf(at) == s.index[1])
}

// Shape proof, not execution during translation. The only free variable is
// the slice whose backing sort is changing. Indices always originate from
// pdqsort; no offset arithmetic, callbacks, address-taking, dereferencing or
// user effects can be smuggled into a comparison.
func (s *indexedSortSliceSite) expr(p *Package, x ast.Expr, local *types.Var, byteCompare func(*ast.CallExpr) bool, budget *int) bool {
	*budget -= 1
	if *budget < 0 {
		return false
	}
	t := types.Unalias(p.Info.TypeOf(x))
	plain := testPrintScalar(t) != nil
	if p.Info.Types[x].Value != nil {
		return plain
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		return plain && local != nil && p.Info.ObjectOf(n) == local
	case *ast.IndexExpr:
		return (plain || goBytes(t)) && s.row(p, n)
	case *ast.SelectorExpr:
		sel := p.Info.Selections[n]
		return (plain || goBytes(t)) && sel != nil && sel.Kind() == types.FieldVal &&
			!sel.Indirect() && len(sel.Index()) == 1 && s.row(p, n.X)
	case *ast.UnaryExpr:
		return n.Op == token.NOT && s.expr(p, n.X, local, byteCompare, budget)
	case *ast.BinaryExpr:
		switch n.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return s.expr(p, n.X, local, byteCompare, budget) && s.expr(p, n.Y, local, byteCompare, budget)
		}
	case *ast.CallExpr:
		// Only the existing exact byte comparator, applied to live typed
		// byte slice fields. Even named callbacks aren't admitted here.
		return byteCompare != nil && byteCompare(n) &&
			goBytes(p.Info.TypeOf(n.Args[0])) && goBytes(p.Info.TypeOf(n.Args[1])) &&
			s.expr(p, n.Args[0], local, byteCompare, budget) && s.expr(p, n.Args[1], local, byteCompare, budget)
	}
	return false
}

func (s *indexedSortSliceSite) body(p *Package, body []ast.Stmt, local *types.Var, byteCompare func(*ast.CallExpr) bool, budget *int) bool {
	if len(body) == 0 || len(body) > 2 {
		return false
	}
	if len(body) == 2 {
		test, _ := body[0].(*ast.IfStmt)
		if test == nil || test.Else != nil || local != nil {
			return false
		}
		var tmp *types.Var
		if test.Init != nil {
			a, _ := test.Init.(*ast.AssignStmt)
			if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
				!s.expr(p, a.Rhs[0], nil, byteCompare, budget) {
				return false
			}
			id, _ := a.Lhs[0].(*ast.Ident)
			tmp, _ = p.Info.Defs[id].(*types.Var)
			t, ok := p.Info.TypeOf(a.Rhs[0]).(*types.Basic)
			if tmp == nil || tmp.Name() == "_" || !ok || t.Info()&types.IsInteger == 0 {
				return false
			}
		}
		if len(test.Body.List) != 1 || !s.expr(p, test.Cond, tmp, byteCompare, budget) || !s.body(p, test.Body.List, tmp, byteCompare, budget) {
			return false
		}
	}
	ret, _ := body[len(body)-1].(*ast.ReturnStmt)
	return ret != nil && len(ret.Results) == 1 && s.expr(p, ret.Results[0], local, byteCompare, budget)
}

func (e Emitter) emitIndexedSortSlice(n *ast.CallExpr, s *indexedSortSliceSite) string {
	if e.slots[s.data] || e.slots[s.index[0]] || e.slots[s.index[1]] ||
		e.genericName != "" || e.typedRecover != nil || e.recursiveResume != "" {
		e.reject(n, "sort.Slice requires a plain local receiver and a bounded read-only comparator over its live indexed elements")
	}
	e.c.usesSlice, e.c.usesIndexedSortSlices = true, true
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	// The copied header has the same live backing/window as the comparator's
	// typed capture. The closure reads it anew on each Less. The separate
	// Swap holds a mutable borrow only for that single swap operation.
	return "{ let _g_indexed_sorted = " + e.eval(n.Args[0], s.data.Type()) +
		"; crate::go_sort_interface::sort(_g_indexed_sorted.len(), |" +
		e.object(s.index[0], s.index[0].Name()) + ": i64, " + e.object(s.index[1], s.index[1].Name()) + ": i64| -> bool {\n" +
		child.seq(s.less.Body.List, types.Typ[types.Bool]) +
		"}, |i, j| _g_indexed_sorted.sort_swap(i as usize, j as usize)); }"
}

var indexedSortSliceSources = map[string]string{
	"src/sort/slice.go":                   "842b1095d5a97a239e0d88726de1e7a7bbcf5bb7417e2d6a4dd7706dd6645ae9",
	"src/sort/zsortfunc.go":               "35cdbcbc3a63372e12eebc815c249adfd420e9d783a99b0405998a7ccb00ac1a",
	"src/sort/zsortinterface.go":          "8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b",
	"src/internal/reflectlite/swapper.go": "9e94a5d672db8bf6e0b3a4dba575e0345e069a0d2fefafc7c98ac9a93e126f64",
}

func (c *Compiler) indexedSortSliceProfile() {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" {
		fail("sort-profile", "sort.Slice requires Go 1.26.3 linux/amd64")
	}
	sources := indexedSortSliceSources
	if w := c.closedEncoderWriterEmission; w != nil && w.panics != nil && w.panics.mapSnapshot != nil {
		sources = make(map[string]string, len(indexedSortSliceSources)+len(encoderMapSnapshotRuntimeSources))
		for path, sha := range indexedSortSliceSources {
			sources[path] = sha
		}
		for path, sha := range encoderMapSnapshotRuntimeSources {
			sources[path] = sha
		}
	}
	paths := make([]string, 0, len(sources))
	for path := range sources {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		src, err := os.ReadFile(filepath.Join(env["GOROOT"], path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != sources[path] {
			fail("sort-profile", "toolchain source differs: "+path)
		}
	}
	receipt, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", sources}, "", "  ")
	if err != nil {
		fail("sort-profile", err.Error())
	}
	c.files["go2rust-go-sort-slice-profile.json"] = append(receipt, '\n')
}
