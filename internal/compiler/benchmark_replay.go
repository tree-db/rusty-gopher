package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

type benchmarkRoot struct {
	Go          string `json:"go"`
	Package     string `json:"package"`
	Name        string `json:"name"`
	RustTest    string `json:"rust_test"`
	ResetTimers int    `json:"reset_timer_markers"`
}

func (c *Compiler) collectBenchmarks() {
	c.benchmarkHandles = map[*types.Func]*types.Var{}
	c.benchmarkLoopHandles = map[*types.Var]bool{}
	type found struct {
		e Emitter
		f *ast.FuncDecl
	}
	var list []found
	var labels []string
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				n, ok := decl.(*ast.FuncDecl)
				if !ok || n.Recv != nil || !looksLikeGoTest(n.Name.Name, "Benchmark") {
					continue
				}
				if !goTestSyntax(n, "B") || !testingParam(p, n, "B") {
					c.bad(n.Pos(), "benchmark-replay", "only standard BenchmarkX(*testing.B) roots supported")
				}
				fn := p.Info.Defs[n.Name].(*types.Func)
				h := fn.Type().(*types.Signature).Params().At(0)
				c.benchmarkHandles[fn] = h
				if p.ForTest != "" && c.testOnly[k] {
					c.usesExternalBenchmarks = true
				}
				list = append(list, found{Emitter{c: c, p: p, benchmark: h}, n})
				labels = append(labels, p.ImportPath+"."+n.Name.Name)
			}
		}
	}
	if len(list) == 0 {
		if c.benchmarkN != 0 {
			fail("benchmark-replay", "no original benchmark roots in the selected Go tests")
		}
		return
	}
	if c.benchmarkN == 0 {
		c.bad(list[0].f.Pos(), "benchmark-replay",
			"original benchmark roots require explicit --bench-replay, or an explicitly different test selection: "+strings.Join(labels, ", "))
	}
	for _, k := range c.keys() {
		// A Rust test root is callable only through its own harness. Do not
		// silently reinterpret references to an ordinary Go benchmark function.
		p := c.pkgs[k]
		var refs []*ast.Ident
		for id, obj := range p.Info.Uses {
			if fn, ok := obj.(*types.Func); ok && c.benchmarkHandles[fn] != nil {
				refs = append(refs, id)
			}
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Pos() < refs[j].Pos() })
		if len(refs) != 0 {
			c.bad(refs[0].Pos(), "benchmark-replay", "benchmark roots must be invoked by the replay harness")
		}
	}
	rows := make([]benchmarkRoot, 0, len(list))
	for _, item := range list {
		p, f := item.e.p, item.f
		physical := c.fs.File(f.Pos())
		rel, _ := filepath.Rel(c.root, physical.Name())
		rel = filepath.ToSlash(rel)
		fn := p.Info.Defs[f.Name].(*types.Func)
		rows = append(rows, benchmarkRoot{rel, p.ImportPath, fn.Name(),
			c.layoutPackage(p.ImportPath) + "::" + c.layoutLeaf(physical, rel) + "::" + c.readableName(fn, fn.Name()),
			item.e.checkBenchmarkBody(f)})
	}
	data, err := json.MarshalIndent(struct {
		Schema     string          `json:"schema"`
		Iterations int64           `json:"iterations"`
		Scope      string          `json:"scope"`
		Run        string          `json:"run"`
		Roots      []benchmarkRoot `json:"roots"`
	}{
		"go2rust-benchmark-replay/v1", c.benchmarkN,
		"fixed-count workload only; no timing, allocation metrics, warm-up, calibration or subsampling",
		"cargo test --offline --locked --lib -- --ignored", rows,
	}, "", "  ")
	if err != nil {
		fail("benchmark-replay", err.Error())
	}
	c.files["go2rust-benchmark-replay.json"] = append(data, '\n')
}

func (e Emitter) benchmarkHandle(x ast.Expr) *ast.Ident {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || e.benchmark == nil || e.p.Info.ObjectOf(id) != e.benchmark {
		return nil
	}
	return id
}
func (e Emitter) benchmarkMember(x ast.Expr) (*ast.Ident, *types.Selection) {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	id := e.benchmarkHandle(s.X)
	m := e.p.Info.Selections[s]
	if id == nil || m == nil || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" {
		return nil, nil
	}
	return id, m
}

func (e Emitter) checkBenchmarkBody(f *ast.FuncDecl) int {
	const unsupported = "benchmark replay supports only direct read-only B.N, ResetTimer(), and Fatal(string), or one direct outer for B.Loop()"
	allowed := map[*ast.Ident]bool{}
	// Replay the body and its surrounding setup/teardown exactly once.
	// Go's adaptive benchmark scheduling, internal timer and no-inline
	// treatment of functions are intentionally not timing promises here.
	for _, stmt := range f.Body.List {
		loop, ok := stmt.(*ast.ForStmt)
		if !ok || loop.Init != nil || loop.Post != nil || loop.Cond == nil {
			continue
		}
		call, ok := ast.Unparen(loop.Cond).(*ast.CallExpr)
		if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
			continue
		}
		id, method := e.benchmarkMember(call.Fun)
		if method == nil || method.Kind() != types.MethodVal || method.Obj().Name() != "Loop" {
			continue
		}
		sig, ok := method.Obj().Type().(*types.Signature)
		if !ok || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
			continue
		}
		if e.c.benchmarkLoopHandles[e.benchmark] {
			e.c.bad(id.Pos(), "benchmark-replay", "fixed-count replay permits exactly one B.Loop() per root")
		}
		e.c.benchmarkLoopHandles[e.benchmark] = true
		allowed[id] = true
	}
	usingLoop := e.c.benchmarkLoopHandles[e.benchmark]
	markers := 0
	denyPlace := func(x ast.Expr) {
		if x == nil {
			return
		}
		if _, sel := e.benchmarkMember(x); sel != nil && sel.Obj().Name() == "N" {
			e.c.bad(x.Pos(), "benchmark-replay", "benchmark replay treats B.N as read-only")
		}
	}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if id, s := e.benchmarkMember(n); s != nil && s.Kind() == types.FieldVal &&
				s.Obj().Name() == "N" && types.Identical(s.Obj().Type(), types.Typ[types.Int]) {
				if usingLoop {
					e.c.bad(n.Pos(), "benchmark-replay", "fixed-count B.Loop replay cannot also observe B.N")
				}
				allowed[id] = true
			}
		case *ast.ExprStmt:
			call, ok := ast.Unparen(n.X).(*ast.CallExpr)
			if !ok {
				return true
			}
			id, s := e.benchmarkMember(call.Fun)
			if s == nil || s.Kind() != types.MethodVal || call.Ellipsis.IsValid() {
				return true
			}
			switch s.Obj().Name() {
			case "ResetTimer":
				if len(call.Args) == 0 {
					allowed[id] = true
					markers++
				}
			case "Fatal":
				if len(call.Args) == 1 {
					bt, ok := types.Unalias(e.p.Info.TypeOf(call.Args[0])).(*types.Basic)
					if ok && goStr(bt) {
						allowed[id] = true
					}
				}
			}
		case *ast.AssignStmt:
			for _, dst := range n.Lhs {
				denyPlace(dst)
			}
		case *ast.IncDecStmt:
			denyPlace(n.X)
		case *ast.ReturnStmt:
			if usingLoop {
				e.c.bad(n.Pos(), "benchmark-replay", "fixed-count B.Loop replay must exhaust the loop without explicit return")
			}
		case *ast.BranchStmt:
			if usingLoop && (n.Tok == token.BREAK || n.Tok == token.GOTO) {
				e.c.bad(n.Pos(), "benchmark-replay", "fixed-count B.Loop replay does not model break or goto")
			}
		case *ast.RangeStmt:
			denyPlace(n.Key)
			denyPlace(n.Value)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				denyPlace(n.X)
			}
		case *ast.FuncLit:
			ast.Inspect(n.Body, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok && e.benchmarkHandle(id) != nil {
					e.c.bad(id.Pos(), "benchmark-replay", "benchmark handle cannot be captured")
				}
				return true
			})
			return false
		}
		return true
	})
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && e.benchmarkHandle(id) != nil && !allowed[id] {
			e.c.bad(id.Pos(), "benchmark-replay", unsupported)
		}
		return true
	})
	return markers
}

func (e Emitter) benchmarkExpr(x ast.Expr) string {
	switch n := ast.Unparen(x).(type) {
	case *ast.SelectorExpr:
		if _, s := e.benchmarkMember(n); s != nil && s.Obj().Name() == "N" {
			return "_g_bench_n"
		}
	case *ast.CallExpr:
		if _, s := e.benchmarkMember(n.Fun); s != nil {
			switch s.Obj().Name() {
			case "Loop":
				if e.c.benchmarkLoopHandles[e.benchmark] {
					return "if _g_bench_left == 0 { false } else { _g_bench_left -= 1; true }"
				}
			case "ResetTimer":
				// This is a certified metric-only marker in workload replay.
				return "()"
			case "Fatal":
				e.checkTestPrintOrder(n)
				return e.testFailure("("+e.eval(n.Args[0], types.Typ[types.String])+").bytes().to_vec()", true, "Go benchmark Fatal")
			}
		}
	}
	return ""
}

func (e Emitter) benchmarkPrelude() string {
	if e.c.benchmarkLoopHandles[e.benchmark] {
		return fmt.Sprintf("let mut _g_bench_left: i64 = %di64;\n", e.c.benchmarkN)
	}
	return fmt.Sprintf("let _g_bench_n: i64 = %di64;\n", e.c.benchmarkN)
}

