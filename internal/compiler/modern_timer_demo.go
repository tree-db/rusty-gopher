package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Only the ordinary modern timer profile is represented by this module.
const modernTimerProfileReason = "modern timer demos require stock Go 1.26.3, module Go >=1.23, no legacy timer default, and empty effective GOFLAGS and GOEXPERIMENT"

func (c *Compiler) verifyModernTimerProfile(p *Package, main *ast.FuncDecl) {
	modern := true
	for _, opt := range strings.Split(p.DefaultGODEBUG, ",") {
		if key, val, ok := strings.Cut(opt, "="); ok && key == "asynctimerchan" {
			modern = val == "0"
		}
	}
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var env map[string]string
	if !modern || p.Module == nil || version.Compare("go"+p.Module.GoVersion, "go1.23") < 0 || err != nil ||
		json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" || env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" {
		c.bad(main.Pos(), "unsupported", modernTimerProfileReason)
	}
}
func (c *Compiler) modernTimerPrint(p *Package, body []ast.Stmt) (string, bool) {
	for _, st := range body {
		f := workerStmtCall(st)
		if !workerStockCall(c, p, f, "fmt", "Print") && !workerStockCall(c, p, f, "fmt", "Println") {
			return "", false
		}
		if len(f.Args) != 1 {
			return "", false
		}
		s, ok := workerConstString(p, f.Args[0])
		if !ok || len(s) > 128 {
			return "", false
		}
	}
	return c.workerEffects(p, body, nil)
}
func (c *Compiler) typedNewTimer(p *Package, s ast.Stmt) (*types.Var, int64) {
	d, ok := s.(*ast.AssignStmt)
	if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
		return nil, 0
	}
	timer := workerDef(p, d.Lhs[0])
	if timer == nil {
		return nil, 0
	}
	ptr, ok := types.Unalias(timer.Type()).(*types.Pointer)
	if !ok {
		return nil, 0
	}
	t, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || t.Obj().Pkg() == nil || t.Obj().Pkg().Path() != "time" || t.Obj().Pkg().Scope().Lookup("Timer") != t.Obj() {
		return nil, 0
	}
	call, ok := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
	if !ok || !workerStockCall(c, p, call, "time", "NewTimer") || len(call.Args) != 1 {
		return nil, 0
	}
	n, ok := workerConstInt(p, call.Args[0])
	if !ok || n <= 0 || n > 2_000_000_000 {
		return nil, 0
	}
	return timer, n
}
func modernTimerReceive(p *Package, st ast.Stmt, t *types.Var) bool {
	expr, ok := st.(*ast.ExprStmt)
	if !ok {
		return false
	}
	recv, ok := ast.Unparen(expr.X).(*ast.UnaryExpr)
	if !ok || recv.Op != token.ARROW {
		return false
	}
	selector, ok := ast.Unparen(recv.X).(*ast.SelectorExpr)
	if !ok || workerUse(p, selector.X) != t {
		return false
	}
	sel := p.Info.Selections[selector]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || !types.Identical(sel.Recv(), t.Type()) {
		return false
	}
	field, ok := sel.Obj().(*types.Var)
	if !ok || field.Pkg() == nil || field.Pkg().Path() != "time" || field.Name() != "C" {
		return false
	}
	ch, ok := types.Unalias(field.Type()).(*types.Chan)
	if !ok || ch.Dir() != types.RecvOnly {
		return false
	}
	elem, ok := types.Unalias(ch.Elem()).(*types.Named)
	return ok && elem.Obj().Pkg() == field.Pkg() && elem.Obj().Pkg().Scope().Lookup("Time") == elem.Obj()
}
func modernTimerStop(p *Package, st ast.Stmt, t *types.Var) *types.Var {
	d, ok := st.(*ast.AssignStmt)
	if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
		return nil
	}
	result := workerDef(p, d.Lhs[0])
	if result == nil || !types.Identical(result.Type(), types.Typ[types.Bool]) {
		return nil
	}
	call, ok := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil
	}
	method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || workerUse(p, method.X) != t {
		return nil
	}
	sel := p.Info.Selections[method]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 || !types.Identical(sel.Recv(), t.Type()) {
		return nil
	}
	obj, ok := sel.Obj().(*types.Func)
	if !ok || obj.Pkg() == nil || obj.Pkg().Path() != "time" || obj.Name() != "Stop" {
		return nil
	}
	sig := obj.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), t.Type()) || sig.Params().Len() != 0 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), result.Type()) {
		return nil
	}
	return result
}

func (c *Compiler) modernTwoTimers(p *Package, main *ast.FuncDecl) string {
	st := main.Body.List
	if len(st) != 8 {
		return ""
	}
	first, firstDelay := c.typedNewTimer(p, st[0])
	if first == nil || !modernTimerReceive(p, st[1], first) {
		return ""
	}
	firstPrint, ok := c.modernTimerPrint(p, st[2:3])
	if !ok {
		return ""
	}
	later, laterDelay := c.typedNewTimer(p, st[3])
	if later == nil {
		return ""
	}
	spawn, ok := st[4].(*ast.GoStmt)
	if !ok || len(spawn.Call.Args) != 0 || spawn.Call.Ellipsis.IsValid() {
		return ""
	}
	body, ok := ast.Unparen(spawn.Call.Fun).(*ast.FuncLit)
	if !ok || body.Type.Params.NumFields() != 0 || body.Type.Results.NumFields() != 0 || len(body.Body.List) != 2 || !modernTimerReceive(p, body.Body.List[0], later) {
		return ""
	}
	receivedPrint, ok := c.modernTimerPrint(p, body.Body.List[1:])
	if !ok {
		return ""
	}
	stopped := modernTimerStop(p, st[5], later)
	if stopped == nil {
		return ""
	}
	branch, ok := st[6].(*ast.IfStmt)
	if !ok || branch.Init != nil || branch.Else != nil || workerUse(p, branch.Cond) != stopped || len(branch.Body.List) != 1 {
		return ""
	}
	stopPrint, ok := c.modernTimerPrint(p, branch.Body.List)
	if !ok {
		return ""
	}
	sleep := workerStmtCall(st[7])
	if !workerStockCall(c, p, sleep, "time", "Sleep") || len(sleep.Args) != 1 {
		return ""
	}
	tailDelay, ok := workerConstInt(p, sleep.Args[0])
	if !ok || tailDelay <= 0 || tailDelay > 2_000_000_000 {
		return ""
	}
	return fmt.Sprintf(`pub fn g_main() {
    crate::go_modern_timer::require_modern_runtime();
    let _g_owner = crate::go_modern_timer::MainOwner::default();
    let _g_first = _g_owner.0.timer(std::time::Duration::from_nanos(%du64));
    assert!(_g_owner.0.take_timer(_g_first));
    %s
    let _g_later = _g_owner.0.timer(std::time::Duration::from_nanos(%du64));
    {
        let _g_hub = _g_owner.0.clone();
        std::thread::spawn(move || {
            if _g_hub.take_timer(_g_later) {
                _g_hub.only_while_running(|| { %s });
            }
        });
    }
    if _g_owner.0.stop(_g_later) { %s }
    std::thread::sleep(std::time::Duration::from_nanos(%du64));
}
`, firstDelay, firstPrint, laterDelay, receivedPrint, stopPrint, tailDelay)
}

// Whole selected package must consist of one ordinary main and exact stock
// fmt/time imports. Unknown aliases, tests, directives and other effects
// never obtain an opaque time import exemption.
func (c *Compiler) collectModernTimerDemo() {
	if c.timedWorker != nil || len(c.pkgs) != 1 || !c.standardFmtErrors || !c.stockWorkerTime {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		physical := c.fs.File(f.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, t := range g.List {
				if strings.HasPrefix(t.Text, "//go:") {
					return
				}
			}
		}
		imports := map[*ast.ImportSpec]bool{}
		var main *ast.FuncDecl
		for _, d := range f.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, spec := range n.Specs {
					im := spec.(*ast.ImportSpec)
					path, err := strconv.Unquote(im.Path.Value)
					if err != nil || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
						return
					}
					switch path {
					case "time":
						imports[im] = true
					case "fmt":
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if main != nil || n.Name.Name != "main" || n.Recv != nil || n.Type.TypeParams != nil || n.Body == nil {
					return
				}
				main = n
			default:
				return
			}
		}
		if main == nil {
			return
		}
		code := c.modernTwoTimers(p, main)
		isTimeout := false
		if code == "" {
			code = c.modernTwoTimeouts(p, main)
			isTimeout = code != ""
			if !isTimeout {
				return
			}
		}
		c.verifyModernTimerProfile(p, main)
		c.usesModernTimerDemo = true
		c.usesModernTimeoutDemo = isTimeout
		c.timedWorker = &timedWorkerPlan{main: main, code: code, imports: imports}
	}
}
