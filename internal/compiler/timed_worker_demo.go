package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"go/version"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type timedWorkerPlan struct {
	main, worker *ast.FuncDecl
	code         string
	imports      map[*ast.ImportSpec]bool
}

func workerUse(p *Package, x ast.Expr) types.Object {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		return p.Info.Uses[id]
	}
	return nil
}
func workerDef(p *Package, x ast.Expr) *types.Var {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok && id.Name != "_" {
		v, _ := p.Info.Defs[id].(*types.Var)
		return v
	}
	return nil
}
func workerStmtCall(s ast.Stmt) *ast.CallExpr {
	if x, ok := s.(*ast.ExprStmt); ok {
		call, _ := ast.Unparen(x.X).(*ast.CallExpr)
		return call
	}
	return nil
}
func workerConstInt(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}
func workerConstString(p *Package, x ast.Expr) (string, bool) {
	tv := p.Info.Types[ast.Unparen(x)]
	if !types.Identical(tv.Type, types.Typ[types.String]) && !types.Identical(tv.Type, types.Typ[types.UntypedString]) {
		return "", false
	}
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}
func workerStockCall(c *Compiler, p *Package, n *ast.CallExpr, path, name string) bool {
	if n == nil || n.Ellipsis.IsValid() {
		return false
	}
	f := c.standardImportedFunc(p, n)
	return f != nil && f.Pkg().Path() == path && f.Name() == name && f.Pkg().Scope().Lookup(name) == f
}

// The worker body is a sequence of direct literal stdout calls and at
// most two seconds of real, checked stock time.Sleep. All expressions are
// constants or the checked private integer worker parameter.
func (c *Compiler) workerEffects(p *Package, body []ast.Stmt, id *types.Var) (string, bool) {
	var b strings.Builder
	var sleep int64
	for _, s := range body {
		n := workerStmtCall(s)
		if n == nil {
			return "", false
		}
		if workerStockCall(c, p, n, "time", "Sleep") {
			if len(n.Args) != 1 {
				return "", false
			}
			delay, ok := workerConstInt(p, n.Args[0])
			if !ok || delay <= 0 || delay > 2_000_000_000-sleep {
				return "", false
			}
			sleep += delay
			fmt.Fprintf(&b, "std::thread::sleep(std::time::Duration::from_nanos(%du64));\n", delay)
			continue
		}
		if len(n.Args) == 1 {
			str, ok := workerConstString(p, n.Args[0])
			if !ok {
				return "", false
			}
			if workerStockCall(c, p, n, "fmt", "Println") {
				str += "\n"
			} else if !workerStockCall(c, p, n, "fmt", "Print") {
				return "", false
			}
			fmt.Fprintf(&b, "{use std::io::Write as _; let mut _g_stdout = std::io::stdout().lock(); let _ = _g_stdout.write_all(%s); let _ = _g_stdout.flush();}\n", rustByteLiteral(str))
			continue
		}
		if len(n.Args) != 2 || id == nil || workerUse(p, n.Args[1]) != id || !workerStockCall(c, p, n, "fmt", "Printf") {
			return "", false
		}
		form, ok := workerConstString(p, n.Args[0])
		if !ok {
			return "", false
		}
		first, last, ok := strings.Cut(form, "%d")
		if !ok || strings.Contains(first, "%") || strings.Contains(last, "%") {
			return "", false
		}
		fmt.Fprintf(&b, "{use std::io::Write as _; let mut _g_line = Vec::new(); _g_line.extend_from_slice(%s); _g_line.extend_from_slice(_g_worker_id.to_string().as_bytes()); _g_line.extend_from_slice(%s); let mut _g_stdout = std::io::stdout().lock(); let _ = _g_stdout.write_all(&_g_line); let _ = _g_stdout.flush();}\n", rustByteLiteral(first), rustByteLiteral(last))
	}
	return b.String(), true
}

const workerCaptureProfileReason = "timed WaitGroup capture requires stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG"

// Check effective go env, not merely the environment: a Go env file can
// supply gcflags or experiments even when no shell variable is exported.
// Keep this profile query local to a successfully matched WaitGroup graph.
func (c *Compiler) workerCaptureProfile(main *ast.FuncDecl) {
	c.workerStockProfile(main, workerCaptureProfileReason)
}

func (c *Compiler) workerStockProfile(main *ast.FuncDecl, reason string) {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var env map[string]string
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" || os.Getenv("GOCOMPILEDEBUG") != "" {
		c.bad(main.Pos(), "unsupported", reason)
	}
}

func (c *Compiler) collectTimedWorker() {
	if len(c.pkgs) != 1 || !c.standardFmtErrors || !c.stockWorkerTime {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		var main, worker *ast.FuncDecl
		imports := make(map[*ast.ImportSpec]bool)
		for _, g := range file.Comments {
			for _, co := range g.List {
				if strings.HasPrefix(co.Text, "//go:") {
					return
				}
			}
		}
		for _, d := range file.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, raw := range n.Specs {
					s := raw.(*ast.ImportSpec)
					path, err := strconv.Unquote(s.Path.Value)
					if err != nil || s.Name != nil && (s.Name.Name == "_" || s.Name.Name == ".") {
						return
					}
					switch path {
					case "time":
						imports[s] = true
					case "sync":
						if !c.stockWorkerSync {
							return
						}
						imports[s] = true
					case "fmt":
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if n.Body == nil || n.Recv != nil || n.Type.TypeParams != nil || n.Name.IsExported() {
					return
				}
				if n.Name.Name == "main" {
					main = n
				} else {
					if worker != nil || n.Name.Name == "init" {
						return
					}
					worker = n
				}
			default:
				return
			}
		}
		if main == nil || worker == nil || len(main.Body.List) != 3 {
			return
		}
		fn, ok := p.Info.Defs[worker.Name].(*types.Func)
		if !ok {
			return
		}
		sig := fn.Type().(*types.Signature)
		if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
			return
		}
		arg := sig.Params().At(0)
		st := main.Body.List
		var code string
		if types.Identical(arg.Type(), types.Typ[types.Int]) {
			if p.Module == nil || version.Compare("go"+p.Module.GoVersion, "go1.22") < 0 {
				return
			}
			code = c.waitTimedWorker(p, st, worker, fn, arg)
			if code != "" {
				c.workerCaptureProfile(main)
			}
		} else {
			code = c.ackTimedWorker(p, st, worker, fn, arg)
		}
		if code != "" {
			c.timedWorker = &timedWorkerPlan{main, worker, code, imports}
		}
	}
}

func (c *Compiler) waitTimedWorker(p *Package, st []ast.Stmt, worker *ast.FuncDecl, fn *types.Func, arg *types.Var) string {
	d, ok := st[0].(*ast.DeclStmt)
	if !ok {
		return ""
	}
	g, ok := d.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return ""
	}
	def, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(def.Names) != 1 || len(def.Values) != 0 {
		return ""
	}
	wg := workerDef(p, def.Names[0])
	if wg == nil {
		return ""
	}
	typ, ok := types.Unalias(wg.Type()).(*types.Named)
	if !ok || typ.Obj().Pkg() == nil || typ.Obj().Pkg().Path() != "sync" || typ.Obj().Pkg().Scope().Lookup("WaitGroup") != typ.Obj() {
		return ""
	}
	if !workerGroupMethod(p, workerStmtCall(st[2]), wg, "Wait", 0) {
		return ""
	}
	loop, ok := st[1].(*ast.ForStmt)
	if !ok || len(loop.Body.List) != 1 {
		return ""
	}
	start, ok := loop.Init.(*ast.AssignStmt)
	if !ok || start.Tok != token.DEFINE || len(start.Lhs) != 1 || len(start.Rhs) != 1 {
		return ""
	}
	id := workerDef(p, start.Lhs[0])
	if id == nil || !types.Identical(id.Type(), types.Typ[types.Int]) {
		return ""
	}
	lower, ok := workerConstInt(p, start.Rhs[0])
	if !ok || lower < 0 {
		return ""
	}
	pred, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || pred.Op != token.LEQ || workerUse(p, pred.X) != id {
		return ""
	}
	upper, ok := workerConstInt(p, pred.Y)
	if !ok || upper < lower || upper > 64 || upper-lower >= 8 {
		return ""
	}
	inc, ok := loop.Post.(*ast.IncDecStmt)
	if !ok || inc.Tok != token.INC || workerUse(p, inc.X) != id {
		return ""
	}
	spawn := workerStmtCall(loop.Body.List[0])
	if !workerGroupMethod(p, spawn, wg, "Go", 1) {
		return ""
	}
	lambda, ok := ast.Unparen(spawn.Args[0]).(*ast.FuncLit)
	if !ok || lambda.Type.Params.NumFields() != 0 || lambda.Type.Results.NumFields() != 0 || len(lambda.Body.List) != 1 {
		return ""
	}
	work := workerStmtCall(lambda.Body.List[0])
	if work == nil || len(work.Args) != 1 || work.Ellipsis.IsValid() || workerUse(p, work.Fun) != fn || workerUse(p, work.Args[0]) != id {
		return ""
	}
	output, ok := c.workerEffects(p, worker.Body.List, arg)
	if !ok {
		return ""
	}
	return fmt.Sprintf(`pub fn g_main() {
    std::thread::scope(|_g_scope| {
        for _g_worker_id in %di64..=%di64 {
            _g_scope.spawn(move || {
                %s
            });
        }
    });
}
`, lower, upper, output)
}

func workerGroupMethod(p *Package, n *ast.CallExpr, v *types.Var, name string, count int) bool {
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != count {
		return false
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || workerUse(p, sel.X) != v {
		return false
	}
	s := p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
		return false
	}
	f, ok := s.Obj().(*types.Func)
	if !ok || f.Pkg() == nil || f.Pkg().Path() != "sync" || f.Name() != name {
		return false
	}
	return types.Identical(f.Type().(*types.Signature).Recv().Type(), types.NewPointer(v.Type()))
}

func (c *Compiler) ackTimedWorker(p *Package, st []ast.Stmt, worker *ast.FuncDecl, fn *types.Func, arg *types.Var) string {
	q, ok := types.Unalias(arg.Type()).(*types.Chan)
	if !ok || q.Dir() == types.RecvOnly || !types.Identical(q.Elem(), types.Typ[types.Bool]) {
		return ""
	}
	d, ok := st[0].(*ast.AssignStmt)
	if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
		return ""
	}
	ack := workerDef(p, d.Lhs[0])
	if ack == nil {
		return ""
	}
	makeCall, ok := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
	if !ok || len(makeCall.Args) < 1 || len(makeCall.Args) > 2 || workerUse(p, makeCall.Fun) != types.Universe.Lookup("make") {
		return ""
	}
	var capacity int64
	if len(makeCall.Args) == 2 {
		capacity, ok = workerConstInt(p, makeCall.Args[1])
		if !ok || capacity < 0 || capacity > 8 {
			return ""
		}
	}
	goStmt, ok := st[1].(*ast.GoStmt)
	if !ok || len(goStmt.Call.Args) != 1 || goStmt.Call.Ellipsis.IsValid() || workerUse(p, goStmt.Call.Fun) != fn || workerUse(p, goStmt.Call.Args[0]) != ack {
		return ""
	}
	expr, ok := st[2].(*ast.ExprStmt)
	if !ok {
		return ""
	}
	take, ok := ast.Unparen(expr.X).(*ast.UnaryExpr)
	if !ok || take.Op != token.ARROW || workerUse(p, take.X) != ack {
		return ""
	}
	body := worker.Body.List
	if len(body) == 0 {
		return ""
	}
	send, ok := body[len(body)-1].(*ast.SendStmt)
	if !ok || workerUse(p, send.Chan) != arg {
		return ""
	}
	value := p.Info.Types[ast.Unparen(send.Value)].Value
	if value == nil || value.Kind() != constant.Bool {
		return ""
	}
	output, ok := c.workerEffects(p, body[:len(body)-1], nil)
	if !ok {
		return ""
	}
	return fmt.Sprintf(`pub fn g_main() {
    std::thread::scope(|_g_scope| {
        let (_g_ack_tx,_g_ack_rx) = std::sync::mpsc::sync_channel(%d);
        _g_scope.spawn(move || {
            %s
            _g_ack_tx.send(%t).expect("proved receiver");
        });
        let _ = _g_ack_rx.recv().expect("proved sender");
    });
}
`, capacity, output, constant.BoolVal(value))
}
