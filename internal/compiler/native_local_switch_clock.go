package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const localSwitchClockFeature = "stock local clock hour and weekday"

//go:embed runtime/native_local_switch_clock.rs
var localSwitchClockRuntime []byte

type localSwitchClockValue struct {
	local   *types.Var // nil only for direct time.Now()
	weekday bool
}

type localSwitchClockPlan struct {
	imports  map[*ast.ImportSpec]bool
	decls    map[*ast.AssignStmt]*types.Var
	values   map[*ast.CallExpr]localSwitchClockValue
	switches map[*ast.SwitchStmt]bool
}

func localClockOwner(node ast.Node, up map[ast.Node]ast.Node, main *ast.FuncDecl) bool {
	for n := node; n != nil; n = up[n] {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			return x == main
		}
	}
	return false
}

func localClockMethod(p *Package, now, weekday types.Type, n *ast.CallExpr, pkg *types.Package) (*ast.SelectorExpr, bool, bool) {
	if n.Ellipsis.IsValid() || len(n.Args) != 0 {
		return nil, false, false
	}
	sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil, false, false
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 || !types.Identical(m.Recv(), now) {
		return nil, false, false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != pkg || (f.Name() != "Hour" && f.Name() != "Weekday") {
		return nil, false, false
	}
	lookup := types.NewMethodSet(now).Lookup(pkg, f.Name())
	if lookup == nil || lookup.Obj() != f {
		return nil, false, false
	}
	signature := f.Type().(*types.Signature)
	kind := f.Name() == "Weekday"
	want := types.Type(types.Typ[types.Int])
	if kind {
		want = weekday
	}
	ok := signature.Recv() != nil && types.Identical(signature.Recv().Type(), now) && !signature.Variadic() &&
		signature.Params().Len() == 0 && signature.Results().Len() == 1 && types.Identical(signature.Results().At(0).Type(), want)
	return sel, kind, ok
}

func localClockCase(x ast.Expr, up map[ast.Node]ast.Node) (*ast.CaseClause, bool) {
	outer := fixtureOuter(x, up)
	c, ok := up[outer].(*ast.CaseClause)
	if !ok {
		return nil, false
	}
	for _, item := range c.List {
		if item == outer {
			return c, true
		}
	}
	return nil, false
}

func (c *Compiler) localClockPrint(p *Package, x ast.Expr, up map[ast.Node]ast.Node) bool {
	parent := fixtureOuter(x, up)
	call, ok := up[parent].(*ast.CallExpr)
	return ok && !call.Ellipsis.IsValid() && len(call.Args) == 1 && call.Args[0] == parent &&
		plainPrintlnIdentity(c.standardImportedFunc(p, call))
}

func (c *Compiler) collectStockLocalSwitchClock() {
	if len(c.pkgs) != 1 || c.pkgs["time"] != nil || c.pkgs["fmt"] != nil || !c.stockWorkerTime || !c.standardFmtErrors || c.utcClock {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		surface := c.fs.File(file.Pos())
		if surface == nil || strings.HasSuffix(surface.Name(), "_test.go") {
			return
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		var stock *types.Package
		var timeBind *types.PkgName
		plan := &localSwitchClockPlan{
			imports: map[*ast.ImportSpec]bool{}, decls: map[*ast.AssignStmt]*types.Var{},
			values: map[*ast.CallExpr]localSwitchClockValue{}, switches: map[*ast.SwitchStmt]bool{},
		}
		for _, spec := range file.Imports {
			im := testImportObject(p, spec)
			if im == nil || im.Name() == "." || im.Name() == "_" {
				return
			}
			switch im.Imported().Path() {
			case "time":
				if stock != nil {
					return
				}
				stock, timeBind = im.Imported(), im
				plan.imports[spec] = true
			case "fmt":
			default:
				return
			}
		}
		if stock == nil {
			return
		}
		var main *ast.FuncDecl
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == "main" && f.Recv == nil {
				main = f
			}
		}
		if main == nil || main.Body == nil {
			return
		}
		t, _ := stock.Scope().Lookup("Time").(*types.TypeName)
		w, _ := stock.Scope().Lookup("Weekday").(*types.TypeName)
		now, _ := stock.Scope().Lookup("Now").(*types.Func)
		if t == nil || t.IsAlias() || w == nil || w.IsAlias() || now == nil ||
			!types.Identical(w.Type().Underlying(), types.Typ[types.Int]) ||
			!exactRandomSignature(now, stock, nil, t.Type()) {
			return
		}
		up := parentNodes(file)
		nowSites := map[*ast.CallExpr]bool{} // every direct Now must be discharged
		weekdayConstants := map[*ast.SelectorExpr]bool{}
		locals := map[*types.Var]bool{}
		knownIDs := map[*ast.Ident]bool{}
		valid := true
		ast.Inspect(file, func(node ast.Node) bool {
			if !valid {
				return false
			}
			id, ok := node.(*ast.Ident)
			if !ok || p.Info.Uses[id] != timeBind {
				return true
			}
			s, ok := up[id].(*ast.SelectorExpr)
			if !ok || s.X != id || !localClockOwner(s, up, main) {
				valid = false
				return false
			}
			obj := p.Info.Uses[s.Sel]
			if obj == nil || obj.Pkg() != stock || stock.Scope().Lookup(obj.Name()) != obj {
				valid = false
				return false
			}
			if obj == now {
				outer := fixtureOuter(s, up)
				call, ok := up[outer].(*ast.CallExpr)
				if !ok || call.Fun != outer || call.Ellipsis.IsValid() || len(call.Args) != 0 ||
					!types.Identical(p.Info.TypeOf(call), t.Type()) {
					valid = false
					return false
				}
				nowSites[call] = false
				if decl, ok := up[fixtureOuter(call, up)].(*ast.AssignStmt); ok && decl.Tok == token.DEFINE &&
					len(decl.Rhs) == 1 && decl.Rhs[0] == fixtureOuter(call, up) && len(decl.Lhs) == 1 {
					v := workerDef(p, decl.Lhs[0])
					if v == nil || !types.Identical(v.Type(), t.Type()) {
						valid = false
						return false
					}
					locals[v] = true
					plan.decls[decl] = v
					nowSites[call] = true
				}
				return true
			}
			con, ok := obj.(*types.Const)
			if !ok || !types.Identical(con.Type(), w.Type()) {
				valid = false
				return false
			}
			expected := map[string]int64{"Sunday": 0, "Monday": 1, "Tuesday": 2, "Wednesday": 3, "Thursday": 4, "Friday": 5, "Saturday": 6}
			want, present := expected[con.Name()]
			actual, sane := constant.Int64Val(con.Val())
			if !present || !sane || actual != want {
				valid = false
				return false
			}
			weekdayConstants[s] = true
			return true
		})
		if !valid || len(nowSites) == 0 {
			return
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if !valid {
				return false
			}
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			s, weekday, ok := localClockMethod(p, t.Type(), w.Type(), call, stock)
			if !ok {
				return true
			}
			if !localClockOwner(s, up, main) {
				valid = false
				return false
			}
			v := localSwitchClockValue{weekday: weekday}
			switch recv := ast.Unparen(s.X).(type) {
			case *ast.CallExpr:
				used, ok := nowSites[recv]
				if !ok || used {
					valid = false
					return false
				}
				nowSites[recv] = true
			case *ast.Ident:
				v.local, _ = p.Info.Uses[recv].(*types.Var)
				if !locals[v.local] {
					valid = false
					return false
				}
				knownIDs[recv] = true
			default:
				valid = false
				return false
			}
			outer := fixtureOuter(call, up)
			if weekday {
				switch host := up[outer].(type) {
				case *ast.SwitchStmt:
					if host.Tag != outer || switchHasFallthrough(host) {
						valid = false
						return false
					}
					plan.switches[host] = true
				case *ast.CallExpr:
					// The fixture can expose numeric Weekday without
					// introducing a general Rust representation for it.
					if workerUse(p, host.Fun) != types.Universe.Lookup("int") || !p.Info.Types[host.Fun].IsType() ||
						host.Ellipsis.IsValid() || len(host.Args) != 1 || host.Args[0] != outer ||
						!c.localClockPrint(p, host, up) {
						valid = false
						return false
					}
					plan.values[host] = v
				default:
					valid = false
					return false
				}
			} else if !c.localClockPrint(p, call, up) {
				cmp, ok := up[outer].(*ast.BinaryExpr)
				if !ok || (cmp.Op != token.LSS && cmp.Op != token.LEQ && cmp.Op != token.EQL &&
					cmp.Op != token.NEQ && cmp.Op != token.GTR && cmp.Op != token.GEQ) {
					valid = false
					return false
				}
				sibling := cmp.X
				if cmp.X == outer {
					sibling = cmp.Y
				}
				threshold, exact := workerConstInt(p, sibling)
				if !exact || threshold < 0 || threshold > 24 {
					valid = false
					return false
				}
				clause, ok := localClockCase(cmp, up)
				if !ok {
					valid = false
					return false
				}
				block, _ := up[clause].(*ast.BlockStmt)
				host, _ := up[block].(*ast.SwitchStmt)
				if host == nil || host.Tag != nil || switchHasFallthrough(host) {
					valid = false
					return false
				}
			}
			plan.values[call] = v
			return true
		})
		if !valid || len(plan.values) == 0 {
			return
		}
		for _, handled := range nowSites {
			if !handled {
				return
			}
		}
		for id, obj := range p.Info.Uses {
			if v, ok := obj.(*types.Var); ok && locals[v] && !knownIDs[id] {
				return
			}
		}
		// Method values or references to the time package cannot be
		// smuggled in through a skipped generic/closure or a dead operand.
		for _, field := range p.Info.Selections {
			if types.Identical(field.Recv(), t.Type()) && field.Kind() != types.MethodVal {
				return
			}
		}
		for sw := range plan.switches {
			for _, stmt := range sw.Body.List {
				item := stmt.(*ast.CaseClause)
				for _, expr := range item.List {
					sel, _ := ast.Unparen(expr).(*ast.SelectorExpr)
					if !weekdayConstants[sel] {
						return
					}
					delete(weekdayConstants, sel)
				}
			}
		}
		if len(weekdayConstants) != 0 {
			return
		}
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
			c.bad(main.Pos(), "unsupported", localSwitchClockFeature+" requires stock Go1.26.3 Linux amd64-v1 and no alternate profile")
		}
		c.recordLocalSwitchClock()
		c.localSwitchClock = plan
	}
}

func (e Emitter) localClockExpr(x ast.Expr) string {
	plan := e.c.localSwitchClock
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if plan == nil || n == nil {
		return ""
	}
	v, ok := plan.values[n]
	if !ok {
		return ""
	}
	stamp := "crate::go_local_switch_clock::Stamp::now()"
	if v.local != nil {
		stamp = e.object(v.local, v.local.Name())
	}
	if v.weekday {
		return "(" + stamp + ").weekday()"
	}
	return "(" + stamp + ").hour()"
}

func (c *Compiler) recordLocalSwitchClock() {
	out, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("local-clock-profile", "cannot locate pinned Go sources")
	}
	pins := map[string]string{
		"src/time/time.go":          "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a",
		"src/time/zoneinfo.go":      "03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c",
		"src/time/zoneinfo_read.go": "47e6cc315fbf5ba3eea95043fe7ec5e982d14b98574e60da22ac9b4f774f254b",
		"src/time/zoneinfo_unix.go": "d2001a2351a080f1a47ebb3999be74f99caceb4a8f1ea6369a3c843fa0442f08",
		"lib/time/zoneinfo.zip":     "8f55634d05f8bca1f7bc7c69c5933428c69357e0bdf565e5ba224e3f88ff12e8",
	}
	for _, p := range []string{"src/time/time.go", "src/time/zoneinfo.go", "src/time/zoneinfo_read.go", "src/time/zoneinfo_unix.go", "lib/time/zoneinfo.zip"} {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[p] {
			fail("local-clock-profile", "pinned Go data differs: "+p)
		}
	}
	b, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Pins    map[string]string `json:"go_source_sha256"`
	}{localSwitchClockFeature, pins}, "", "  ")
	c.files["go2rust-local-clock-profile.json"] = append(b, '\n')
}

func (c *Compiler) emitLocalSwitchClock(out *strings.Builder) {
	if c.localSwitchClock == nil && !c.nativeTicker {
		return
	}
	out.WriteString("mod go_local_switch_clock;\n")
	c.files["src/go_local_switch_clock.rs"] = localSwitchClockRuntime
}
