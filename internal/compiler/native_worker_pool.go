package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const workerPoolProfileReason = "bounded worker pool requires stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG"

//go:embed runtime/native_worker_queue.rs
var nativeWorkerQueueRuntime []byte

// Whole-command proof: no other body, handles, effects, or close exists.
// The main job queue and result queue each receive exactly N sends, so
// capacity >= N rules out waiting on a full buffer, including any race.
func (c *Compiler) collectNativeWorkerPool() {
	if c.timedWorker != nil || len(c.pkgs) != 1 || !c.stockWorkerTime || !c.standardFmtErrors {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		file := c.fs.File(f.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, line := range g.List {
				if strings.HasPrefix(line.Text, "//go:") {
					return
				}
			}
		}
		var main, work *ast.FuncDecl
		imports := make(map[*ast.ImportSpec]bool)
		var fmtImported bool
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					return
				}
				for _, item := range d.Specs {
					im := item.(*ast.ImportSpec)
					v, err := strconv.Unquote(im.Path.Value)
					if err != nil || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
						return
					}
					switch v {
					case "fmt":
						if fmtImported {
							return
						}
						fmtImported = true
					case "time":
						if len(imports) != 0 {
							return
						}
						imports[im] = true
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil || d.Body == nil || d.Type.TypeParams != nil || d.Name.IsExported() ||
					d.Name.Name == "init" || d.Name.Name == "_" {
					return
				}
				if d.Name.Name == "main" {
					if main != nil {
						return
					}
					main = d
				} else {
					if work != nil {
						return
					}
					work = d
				}
			default:
				return
			}
		}
		if main == nil || work == nil || !fmtImported || len(imports) != 1 {
			return
		}
		start := p.Info.Defs[main.Name].(*types.Func).Type().(*types.Signature)
		if start.Params().Len() != 0 || start.Results().Len() != 0 {
			return
		}
		fn := p.Info.Defs[work.Name].(*types.Func)
		code := c.workerPoolCommand(p, main, work, fn)
		if code == "" {
			return
		}
		c.workerStockProfile(main, workerPoolProfileReason)
		c.timedWorker = &timedWorkerPlan{main: main, worker: work, code: code, imports: imports}
		c.usesWorkerPoolQueue = true
	}
}

func workerPoolChannel(t types.Type, dir types.ChanDir) bool {
	ch, ok := types.Unalias(t).(*types.Chan)
	return ok && ch.Dir() == dir && types.Identical(ch.Elem(), types.Typ[types.Int])
}

func workerPoolMake(p *Package, s ast.Stmt) (*types.Var, int64) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, 0
	}
	v := workerDef(p, a.Lhs[0])
	call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if v == nil || !workerPoolChannel(v.Type(), types.SendRecv) || !ok || call.Ellipsis.IsValid() ||
		workerUse(p, call.Fun) != types.Universe.Lookup("make") || len(call.Args) != 2 ||
		!p.Info.Types[call.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(call.Args[0]), v.Type()) {
		return nil, 0
	}
	cap, ok := workerConstInt(p, call.Args[1])
	if !ok || cap <= 0 || cap > 64 {
		return nil, 0
	}
	return v, cap
}

func workerPoolCountedLoop(p *Package, s ast.Stmt, max int64) (*types.Var, int64, []ast.Stmt) {
	loop, ok := s.(*ast.ForStmt)
	if !ok {
		return nil, 0, nil
	}
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil, 0, nil
	}
	v := workerDef(p, init.Lhs[0])
	low, lok := workerConstInt(p, init.Rhs[0])
	cond, cok := loop.Cond.(*ast.BinaryExpr)
	step, iok := loop.Post.(*ast.IncDecStmt)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) || !lok || low != 1 ||
		!cok || cond.Op != token.LEQ || workerUse(p, cond.X) != v ||
		!iok || step.Tok != token.INC || workerUse(p, step.X) != v {
		return nil, 0, nil
	}
	hi, hok := workerConstInt(p, cond.Y)
	if !hok || hi < 1 || hi > max {
		return nil, 0, nil
	}
	return v, hi, loop.Body.List
}

func (c *Compiler) workerPoolCommand(p *Package, main, work *ast.FuncDecl, fn *types.Func) string {
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 0 || len(work.Body.List) != 1 {
		return ""
	}
	id, in, out := sig.Params().At(0), sig.Params().At(1), sig.Params().At(2)
	if !types.Identical(id.Type(), types.Typ[types.Int]) || !workerPoolChannel(in.Type(), types.RecvOnly) ||
		!workerPoolChannel(out.Type(), types.SendOnly) {
		return ""
	}
	loop, ok := work.Body.List[0].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || loop.Value != nil || workerUse(p, loop.X) != in || len(loop.Body.List) != 4 {
		return ""
	}
	elem := workerDef(p, loop.Key)
	if elem == nil || !types.Identical(elem.Type(), types.Typ[types.Int]) {
		return ""
	}
	steps := loop.Body.List
	start, ok := c.workerPoolLine(p, workerStmtCall(steps[0]), id, elem, "_g_worker_id", "_g_job")
	if !ok {
		return ""
	}
	finish, ok := c.workerPoolLine(p, workerStmtCall(steps[2]), id, elem, "_g_worker_id", "_g_job")
	if !ok {
		return ""
	}
	sleep := workerStmtCall(steps[1])
	if !workerStockCall(c, p, sleep, "time", "Sleep") || len(sleep.Args) != 1 {
		return ""
	}
	delay, ok := workerConstInt(p, sleep.Args[0])
	if !ok || delay <= 0 || delay > 5_000_000_000 || stockDurationType(p.Info.TypeOf(sleep.Args[0])) == nil {
		return ""
	}
	send, ok := steps[3].(*ast.SendStmt)
	if !ok || workerUse(p, send.Chan) != out {
		return ""
	}
	product, ok := ast.Unparen(send.Value).(*ast.BinaryExpr)
	if !ok || product.Op != token.MUL || !types.Identical(p.Info.TypeOf(product), types.Typ[types.Int]) {
		return ""
	}
	term := product.Y
	if workerUse(p, product.X) != elem {
		if workerUse(p, product.Y) != elem {
			return ""
		}
		term = product.X
	}
	factor, ok := workerConstInt(p, term)
	if !ok {
		return ""
	}

	body := main.Body.List
	for len(body) > 0 {
		d, ok := body[0].(*ast.DeclStmt)
		if !ok {
			break
		}
		gen, ok := d.Decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			break
		}
		body = body[1:]
	}
	if len(body) != 6 {
		return ""
	}
	jobs, jobsCap := workerPoolMake(p, body[0])
	results, resultsCap := workerPoolMake(p, body[1])
	if jobs == nil || results == nil || jobs == results {
		return ""
	}
	wvar, numWorkers, spawn := workerPoolCountedLoop(p, body[2], 8)
	jvar, numJobs, enqueue := workerPoolCountedLoop(p, body[3], 16)
	_, numResults, dequeue := workerPoolCountedLoop(p, body[5], 16)
	if wvar == nil || jvar == nil || numJobs != numResults || numJobs > jobsCap || numJobs > resultsCap ||
		delay*numJobs > 5_000_000_000 || len(spawn) != 1 || len(enqueue) != 1 {
		return ""
	}
	goStmt, ok := spawn[0].(*ast.GoStmt)
	if !ok || goStmt.Call.Ellipsis.IsValid() || len(goStmt.Call.Args) != 3 || workerUse(p, goStmt.Call.Fun) != fn ||
		workerUse(p, goStmt.Call.Args[0]) != wvar || workerUse(p, goStmt.Call.Args[1]) != jobs ||
		workerUse(p, goStmt.Call.Args[2]) != results {
		return ""
	}
	put, ok := enqueue[0].(*ast.SendStmt)
	if !ok || workerUse(p, put.Chan) != jobs || workerUse(p, put.Value) != jvar {
		return ""
	}
	close := workerStmtCall(body[4])
	if close == nil || close.Ellipsis.IsValid() || len(close.Args) != 1 || workerUse(p, close.Fun) != types.Universe.Lookup("close") ||
		workerUse(p, close.Args[0]) != jobs {
		return ""
	}
	report, ok := c.workerPoolResults(p, dequeue, results)
	if !ok {
		return ""
	}
	// All worker stdout ends before its matching send. Once N results
	// arrive, joining may only wait for invisible exhaustion of a closed queue.
	return fmt.Sprintf(`pub fn g_main() {
    let _g_jobs = crate::go_worker_queue::Queue::<i64>::new(%d);
    let _g_results = crate::go_worker_queue::Queue::<i64>::new(%d);
    std::thread::scope(|_g_scope| {
        for _g_worker_id in 1i64..=%di64 {
            let (_g_in, _g_out) = (&_g_jobs, &_g_results);
            _g_scope.spawn(move || {
                while let Some(_g_job) = _g_in.recv() {
                    %s
                    std::thread::sleep(std::time::Duration::from_nanos(%d_u64));
                    %s
                    _g_out.send_with_proved_room(_g_job.wrapping_mul(%d_i64));
                }
            });
        }
        for _g_job in 1i64..=%di64 { _g_jobs.send_with_proved_room(_g_job); }
        _g_jobs.close();
        for _ in 1i64..=%di64 {
            let _g_answer = _g_results.recv().expect("one result per proved job");
            %s
        }
    });
}
`, jobsCap, resultsCap, numWorkers, start, delay, finish, factor, numJobs, numResults, report)
}

func workerPoolReceive(p *Package, x ast.Expr, source *types.Var) bool {
	v, ok := ast.Unparen(x).(*ast.UnaryExpr)
	return ok && v.Op == token.ARROW && workerUse(p, v.X) == source
}

func (c *Compiler) workerPoolResults(p *Package, body []ast.Stmt, source *types.Var) (string, bool) {
	if len(body) == 1 {
		r, ok := body[0].(*ast.ExprStmt)
		return "", ok && workerPoolReceive(p, r.X, source)
	}
	if len(body) != 2 {
		return "", false
	}
	a, ok := body[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		!workerPoolReceive(p, a.Rhs[0], source) {
		return "", false
	}
	v := workerDef(p, a.Lhs[0])
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return "", false
	}
	return c.workerPoolLine(p, workerStmtCall(body[1]), v, nil, "_g_answer", "")
}

// The prechecked Println operands are values already bound by the current
// worker/receive. Stage exactly one raw line and hold stdout across its write.
func (c *Compiler) workerPoolLine(p *Package, n *ast.CallExpr, a, b *types.Var, ra, rb string) (string, bool) {
	count := 2
	if b != nil {
		count = 4
	}
	if !workerStockCall(c, p, n, "fmt", "Println") || len(n.Args) != count ||
		workerUse(p, n.Args[1]) != a || b != nil && workerUse(p, n.Args[3]) != b {
		return "", false
	}
	first, ok := workerConstString(p, n.Args[0])
	if !ok || len(first) > 128 || strings.ContainsAny(first, "\r\n") {
		return "", false
	}
	var extra string
	if b != nil {
		last, ok := workerConstString(p, n.Args[2])
		if !ok || len(last) > 128 || strings.ContainsAny(last, "\r\n") {
			return "", false
		}
		extra = fmt.Sprintf("_g_line.extend_from_slice(%s); _g_line.extend_from_slice(%s.to_string().as_bytes()); ", rustByteLiteral(" "+last+" "), rb)
	}
	return fmt.Sprintf("{ use std::io::Write as _; let mut _g_line = Vec::new(); _g_line.extend_from_slice(%s); _g_line.extend_from_slice(%s.to_string().as_bytes()); %s_g_line.push(b'\\n'); let mut _g_stdout = std::io::stdout().lock(); let _ = _g_stdout.write_all(&_g_line); let _ = _g_stdout.flush(); }",
		rustByteLiteral(first+" "), ra, extra), true
}
