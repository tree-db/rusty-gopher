package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const detachedPrintProfileReason = "detached print workers require stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG"

func detachedPrintParam(sig *types.Signature) *types.Var {
	if sig == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil
	}
	p := sig.Params().At(0)
	if !types.Identical(p.Type(), types.Typ[types.String]) {
		return nil
	}
	return p
}

func (c *Compiler) detachedPrintLine(p *Package, s ast.Stmt, param, index *types.Var) (string, bool) {
	call := workerStmtCall(s)
	if !workerStockCall(c, p, call, "fmt", "Println") || len(call.Args) > 8 {
		return "", false
	}
	var b strings.Builder
	b.WriteString("{ let mut line = Vec::<u8>::new();\n")
	for i, arg := range call.Args {
		if i > 0 {
			b.WriteString("line.push(b' ');\n")
		}
		used := workerUse(p, arg)
		if param != nil && used == param {
			b.WriteString("line.extend_from_slice(arg);\n")
			continue
		}
		if index != nil && used == index {
			b.WriteString("line.extend_from_slice(idx.to_string().as_bytes());\n")
			continue
		}
		value, ok := workerConstString(p, arg)
		if !ok || len(value) > 128 {
			return "", false
		}
		fmt.Fprintf(&b, "line.extend_from_slice(%s);\n", rustByteLiteral(value))
	}
	b.WriteString("line.push(b'\\n'); let mut out = std::io::stdout().lock(); let _ = out.write_all(&line); let _ = out.flush(); }\n")
	return b.String(), true
}

func (c *Compiler) detachedPrintDelay(p *Package, s ast.Stmt) (int64, bool) {
	sleep := workerStmtCall(s)
	if !workerStockCall(c, p, sleep, "time", "Sleep") || len(sleep.Args) != 1 {
		return 0, false
	}
	ns, ok := workerConstInt(p, sleep.Args[0])
	return ns, ok && ns > 0 && ns <= 2_000_000_000
}

func (c *Compiler) detachedPrintBody(p *Package, block *ast.BlockStmt, param *types.Var) (string, bool) {
	if block == nil || len(block.List) < 1 || len(block.List) > 2 || param == nil {
		return "", false
	}
	body := block.List
	var delay string
	if len(body) == 2 {
		ns, ok := c.detachedPrintDelay(p, body[0])
		if !ok {
			return "", false
		}
		delay = fmt.Sprintf("std::thread::sleep(std::time::Duration::from_nanos(%du64));\n", ns)
		body = body[1:]
	}
	if r, ok := body[0].(*ast.RangeStmt); ok {
		if r.Tok != token.DEFINE || r.Value != nil || len(r.Body.List) != 1 {
			return "", false
		}
		idx := workerDef(p, r.Key)
		n, ok := workerConstInt(p, r.X)
		if idx == nil || !types.Identical(idx.Type(), types.Typ[types.Int]) || !ok || n < 1 || n > 16 {
			return "", false
		}
		print, ok := c.detachedPrintLine(p, r.Body.List[0], param, idx)
		return fmt.Sprintf("%sfor idx in 0i64..%di64 { %s }", delay, n, print), ok
	}
	print, ok := c.detachedPrintLine(p, body[0], param, nil)
	return delay + print, ok
}

func (c *Compiler) lowerDetachedPrint(p *Package, main, helper *ast.FuncDecl) string {
	if len(main.Body.List) < 4 || len(main.Body.List) > 8 {
		return ""
	}
	helperObj := p.Info.Defs[helper.Name].(*types.Func)
	helperSig := helperObj.Type().(*types.Signature)
	body, ok := c.detachedPrintBody(p, helper.Body, detachedPrintParam(helperSig))
	if !ok {
		return ""
	}
	st := main.Body.List
	direct := workerStmtCall(st[0])
	if direct == nil || len(direct.Args) != 1 || direct.Ellipsis.IsValid() || workerUse(p, direct.Fun) != helperObj {
		return ""
	}
	val, ok := workerConstString(p, direct.Args[0])
	if !ok || len(val) > 128 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn g_main() {\nuse std::io::Write as _;\nfn worker(arg: &[u8]) { %s }\nworker(%s);\n", body, rustByteLiteral(val))
	for _, s := range st[1 : len(st)-2] {
		g, ok := s.(*ast.GoStmt)
		if !ok || len(g.Call.Args) != 1 || g.Call.Ellipsis.IsValid() {
			return ""
		}
		arg, ok := workerConstString(p, g.Call.Args[0])
		if !ok || len(arg) > 128 {
			return ""
		}
		switch f := ast.Unparen(g.Call.Fun).(type) {
		case *ast.Ident:
			if p.Info.Uses[f] != helperObj {
				return ""
			}
			fmt.Fprintf(&b, "drop(std::thread::spawn(move || worker(%s)));\n", rustByteLiteral(arg))
		case *ast.FuncLit:
			sig, _ := p.Info.TypeOf(f).(*types.Signature)
			worker, ok := c.detachedPrintBody(p, f.Body, detachedPrintParam(sig))
			if !ok {
				return ""
			}
			fmt.Fprintf(&b, "drop(std::thread::spawn(move || { let arg: &[u8] = %s; %s }));\n", rustByteLiteral(arg), worker)
		default:
			return ""
		}
	}
	ns, ok := c.detachedPrintDelay(p, st[len(st)-2])
	if !ok {
		return ""
	}
	tail, ok := c.detachedPrintLine(p, st[len(st)-1], nil, nil)
	if !ok {
		return ""
	}
	fmt.Fprintf(&b, "std::thread::sleep(std::time::Duration::from_nanos(%du64));\n%s}\n", ns, tail)
	return b.String()
}

// This graph is closed: no goroutine captures parent state, and the only
// cross-thread observable effect is writing a bounded line to stdout. Dropping
// a Rust JoinHandle leaves the worker running; process exit need not await it.
func (c *Compiler) collectDetachedPrintWorkers() {
	if c.timedWorker != nil || !c.stockWorkerTime || !c.standardFmtErrors || len(c.pkgs) != 1 {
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
			for _, cm := range g.List {
				if strings.HasPrefix(cm.Text, "//go:") {
					return
				}
			}
		}
		imports := map[*ast.ImportSpec]bool{}
		sawFmt := false
		var main, helper *ast.FuncDecl
		for _, d := range f.Decls {
			switch a := d.(type) {
			case *ast.GenDecl:
				if a.Tok != token.IMPORT {
					return
				}
				for _, s := range a.Specs {
					im := s.(*ast.ImportSpec)
					obj := testImportObject(p, im)
					if obj == nil || obj.Name() == "_" || obj.Name() == "." {
						return
					}
					switch obj.Imported().Path() {
					case "fmt":
						if sawFmt {
							return
						}
						sawFmt = true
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
				if a.Recv != nil || a.Body == nil || a.Type.TypeParams != nil || a.Name.IsExported() || a.Name.Name == "_" || a.Name.Name == "init" {
					return
				}
				if a.Name.Name == "main" && main == nil {
					main = a
				} else if a.Name.Name != "main" && helper == nil {
					helper = a
				} else {
					return
				}
			}
		}
		if main == nil || helper == nil || !sawFmt || len(imports) != 1 {
			return
		}
		sig := p.Info.Defs[main.Name].(*types.Func).Type().(*types.Signature)
		if sig.Params().Len() != 0 || sig.Results().Len() != 0 {
			return
		}
		code := c.lowerDetachedPrint(p, main, helper)
		if code == "" {
			code = c.lowerDetachedCallSequence(p, main, helper)
		}
		if code != "" {
			c.workerStockProfile(main, detachedPrintProfileReason)
			c.timedWorker = &timedWorkerPlan{main: main, worker: helper, code: code, imports: imports}
		}
	}
}
