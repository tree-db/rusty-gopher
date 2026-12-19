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

const nativeTickerFeature = "closed modern periodic ticker and done rendezvous"

//go:embed runtime/native_ticker.rs
var nativeTickerRuntime []byte

func tickerDefinition(p *Package, s ast.Stmt) (*types.Var, *ast.CallExpr) {
	d, ok := s.(*ast.AssignStmt)
	if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
		return nil, nil
	}
	v := workerDef(p, d.Lhs[0])
	n := regularReadCall(d.Rhs[0])
	if v == nil || n == nil {
		return nil, nil
	}
	return v, n
}

func tickerSleep(c *Compiler, p *Package, s ast.Stmt, min, max int64) (int64, bool) {
	n := workerStmtCall(s)
	if !workerStockCall(c, p, n, "time", "Sleep") || len(n.Args) != 1 {
		return 0, false
	}
	v, ok := workerConstInt(p, n.Args[0])
	return v, ok && v >= min && v <= max
}

func tickerStop(p *Package, s ast.Stmt, t *types.Var, pkg *types.Package) bool {
	n := workerStmtCall(s)
	if n == nil || len(n.Args) != 0 || n.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if sel == nil || workerUse(p, sel.X) != t {
		return false
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), t.Type()) {
		return false
	}
	f, _ := m.Obj().(*types.Func)
	want := types.NewMethodSet(t.Type()).Lookup(pkg, "Stop")
	if f == nil || f.Pkg() != pkg || f.Name() != "Stop" || want == nil || want.Obj() != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	return !sig.Variadic() && sig.Params().Len() == 0 && sig.Results().Len() == 0 &&
		sig.Recv() != nil && types.Identical(sig.Recv().Type(), t.Type())
}

func tickerRead(p *Package, stmt ast.Stmt, t *types.Var, field *types.Var, stamp types.Type) *types.Var {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	value := workerDef(p, a.Lhs[0])
	recv, _ := ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr)
	if value == nil || !types.Identical(value.Type(), stamp) || recv == nil || recv.Op != token.ARROW {
		return nil
	}
	sel, _ := ast.Unparen(recv.X).(*ast.SelectorExpr)
	if sel == nil || workerUse(p, sel.X) != t {
		return nil
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), t.Type()) ||
		m.Obj() != field {
		return nil
	}
	return value
}

func tickerReceiveLoop(c *Compiler, p *Package, s ast.Stmt, t, done, field *types.Var, stamp types.Type) (string, int64, bool) {
	spawn, _ := s.(*ast.GoStmt)
	if spawn == nil || spawn.Call.Ellipsis.IsValid() || len(spawn.Call.Args) != 0 {
		return "", 0, false
	}
	f, _ := ast.Unparen(spawn.Call.Fun).(*ast.FuncLit)
	if f == nil || f.Type.Params.NumFields() != 0 || f.Type.Results.NumFields() != 0 || len(f.Body.List) != 1 {
		return "", 0, false
	}
	loop, _ := f.Body.List[0].(*ast.ForStmt)
	if loop == nil || loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 1 {
		return "", 0, false
	}
	selectStmt, _ := loop.Body.List[0].(*ast.SelectStmt)
	if selectStmt == nil || len(selectStmt.Body.List) != 2 {
		return "", 0, false
	}
	var sawDone, sawTick bool
	var label string
	var pause int64
	for _, s := range selectStmt.Body.List {
		a := s.(*ast.CommClause)
		if receive, ok := a.Comm.(*ast.ExprStmt); ok {
			recv, _ := ast.Unparen(receive.X).(*ast.UnaryExpr)
			if sawDone || recv == nil || recv.Op != token.ARROW || workerUse(p, recv.X) != done || len(a.Body) != 1 {
				return "", 0, false
			}
			r, _ := a.Body[0].(*ast.ReturnStmt)
			if r == nil || len(r.Results) != 0 {
				return "", 0, false
			}
			sawDone = true
			continue
		}
		value := tickerRead(p, a.Comm, t, field, stamp)
		if value == nil || sawTick || (len(a.Body) != 1 && len(a.Body) != 2) {
			return "", 0, false
		}
		n := workerStmtCall(a.Body[0])
		if !workerStockCall(c, p, n, "fmt", "Println") || !plainPrintlnIdentity(c.standardImportedFunc(p, n)) ||
			len(n.Args) != 2 || workerUse(p, n.Args[1]) != value {
			return "", 0, false
		}
		var ok bool
		if label, ok = workerConstString(p, n.Args[0]); !ok || len(label) > 128 {
			return "", 0, false
		}
		if len(a.Body) == 2 {
			if pause, ok = tickerSleep(c, p, a.Body[1], 100_000, 2_000_000_000); !ok {
				return "", 0, false
			}
		}
		sawTick = true
	}
	return label, pause, sawDone && sawTick
}

func tickerCommand(c *Compiler, p *Package, m *ast.FuncDecl, pkg *types.Package) string {
	st := m.Body.List
	if len(st) != 7 && len(st) != 8 {
		return ""
	}
	tt, _ := pkg.Scope().Lookup("Ticker").(*types.TypeName)
	tm, _ := pkg.Scope().Lookup("Time").(*types.TypeName)
	td, _ := pkg.Scope().Lookup("Duration").(*types.TypeName)
	if tt == nil || tm == nil || td == nil || tt.IsAlias() || tm.IsAlias() || td.IsAlias() {
		return ""
	}
	shape, _ := tt.Type().Underlying().(*types.Struct)
	if shape == nil || shape.NumFields() != 2 {
		return ""
	}
	field := shape.Field(0)
	if field.Name() != "C" || field.Pkg() != pkg || !types.Identical(field.Type(), types.NewChan(types.RecvOnly, tm.Type())) {
		return ""
	}
	t, tick := tickerDefinition(p, st[0])
	if t == nil || !types.Identical(t.Type(), types.NewPointer(tt.Type())) || !workerStockCall(c, p, tick, "time", "NewTicker") ||
		len(tick.Args) != 1 || !exactRandomSignature(c.standardImportedFunc(p, tick), pkg, nil, t.Type(), td.Type()) {
		return ""
	}
	period, ok := workerConstInt(p, tick.Args[0])
	if !ok || period < 100_000 || period > 2_000_000_000 {
		return ""
	}
	done, makeDone := tickerDefinition(p, st[1])
	if done == nil || !types.Identical(done.Type(), types.NewChan(types.SendRecv, types.Typ[types.Bool])) ||
		workerUse(p, makeDone.Fun) != types.Universe.Lookup("make") ||
		(len(makeDone.Args) != 1 && len(makeDone.Args) != 2) || !p.Info.Types[makeDone.Args[0]].IsType() ||
		!types.Identical(p.Info.TypeOf(makeDone.Args[0]), done.Type()) {
		return ""
	}
	if len(makeDone.Args) == 2 {
		v, ok := workerConstInt(p, makeDone.Args[1])
		if !ok || v != 0 {
			return ""
		}
	}
	label, pause, ok := tickerReceiveLoop(c, p, st[2], t, done, field, tm.Type())
	wait, ok2 := tickerSleep(c, p, st[3], 100_000, 2_000_000_000)
	if !ok || !ok2 || !tickerStop(p, st[4], t, pkg) {
		return ""
	}
	i, linger := 5, int64(0)
	if len(st) == 8 {
		if linger, ok = tickerSleep(c, p, st[5], 100_000, 2_000_000_000); !ok {
			return ""
		}
		i++
	}
	send, _ := st[i].(*ast.SendStmt)
	if send == nil || workerUse(p, send.Chan) != done {
		return ""
	}
	tv := p.Info.Types[send.Value]
	if tv.Value == nil || tv.Value.Kind() != constant.Bool || !types.Identical(types.Default(tv.Type), types.Typ[types.Bool]) {
		return ""
	}
	last, ok := c.modernTimerPrint(p, st[i+1:])
	if !ok {
		return ""
	}
	return fmt.Sprintf(`pub fn g_main() {
    crate::go_modern_timer::require_modern_runtime();
    let _g_ticker = crate::go_native_ticker::Ticker::new(%du64);
    _g_ticker.spawn_receiver(%s, %du64);
    std::thread::sleep(std::time::Duration::from_nanos(%du64));
    _g_ticker.stop();
    if %du64 != 0 { std::thread::sleep(std::time::Duration::from_nanos(%du64)); }
    _g_ticker.send_done(%t);
    %s
}
`, period, rustByteLiteral(label), pause, wait, linger, linger, constant.BoolVal(tv.Value), last)
}

func (c *Compiler) collectNativeTicker() {
	if c.timedWorker != nil || len(c.pkgs) != 1 || !c.stockWorkerTime || !c.standardFmtErrors ||
		c.pkgs["time"] != nil || c.pkgs["fmt"] != nil || c.utcClock {
		return
	}
	for k, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		leaf := c.fs.File(f.Pos())
		if leaf == nil || strings.HasSuffix(leaf.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		imports := map[*ast.ImportSpec]bool{}
		var stock *types.Package
		var main *ast.FuncDecl
		var fmtSeen bool
		for _, n := range f.Decls {
			switch d := n.(type) {
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					return
				}
				for _, s := range d.Specs {
					im := s.(*ast.ImportSpec)
					b := testImportObject(p, im)
					if b == nil || b.Name() == "_" || b.Name() == "." {
						return
					}
					switch b.Imported().Path() {
					case "fmt":
						if fmtSeen {
							return
						}
						fmtSeen = true
					case "time":
						if stock != nil {
							return
						}
						stock = b.Imported()
					default:
						return
					}
					imports[im] = true
				}
			case *ast.FuncDecl:
				if main != nil || d.Recv != nil || d.Name.Name != "main" || d.Body == nil || d.Type.TypeParams != nil {
					return
				}
				main = d
			default:
				return
			}
		}
		if main == nil || stock == nil || !fmtSeen {
			return
		}
		code := tickerCommand(c, p, main, stock)
		rate := code == ""
		if rate {
			code = rateCommand(c, p, main, stock)
		}
		if code == "" {
			return
		}
		c.verifyModernTimerProfile(p, main)
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() || os.Getenv("GOCOMPILEDEBUG") != "" {
			c.bad(main.Pos(), "unsupported", nativeTickerFeature+" requires pinned stock Go1.26.3 Linux amd64-v1 without another profile")
		}
		c.recordLocalSwitchClock()
		c.recordNativeTicker()
		if rate {
			c.recordRateLimit()
		}
		c.nativeTicker = true
		c.timedWorker = &timedWorkerPlan{main: main, code: code, imports: imports}
	}
}

func (c *Compiler) recordNativeTicker() {
	out, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("ticker-profile", "cannot locate pinned Go sources")
	}
	pins := map[string]string{
		"time/tick.go":    "c25a5f521f3925d21dedab88e8829cfed90b0fe6283e9c189d30a3f12942ed81",
		"time/sleep.go":   "9ee80a355252f5b71e9066175eea7a7c67e75724a483ab45258d6e5b5f023507",
		"runtime/time.go": "38c7dde4ad56b211cda6216c67e8f4c1b1f3a3ea544ff25b62fc83126e8a5f5c",
		"time/format.go":  "f288c56858ab25828551681778f006b591ed140fc12e60122b6a9a7e35b07eb7",
	}
	for _, p := range []string{"time/tick.go", "time/sleep.go", "runtime/time.go", "time/format.go"} {
		b, err := os.ReadFile(filepath.Join(root, "src", p))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[p] {
			fail("ticker-profile", "pinned Go source differs: "+p)
		}
	}
	b, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Pins    map[string]string `json:"go_source_sha256"`
	}{nativeTickerFeature, pins}, "", "  ")
	c.files["go2rust-native-ticker-profile.json"] = append(b, '\n')
}
