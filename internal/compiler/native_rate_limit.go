package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

//go:embed runtime/native_rate_limit.rs
var rateRuntime []byte

func (c *Compiler) tickerRuntimeBytes() []byte {
	if _, ok := c.files[rateProfileFile]; ok {
		return append(append([]byte(nil), nativeTickerRuntime...), rateRuntime...)
	}
	return nativeTickerRuntime
}

const rateProfileFile = "go2rust-rate-limit.json"

func (c *Compiler) recordRateLimit() {
	out, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("rate-limit-profile", "cannot locate pinned Go sources")
	}
	pins := map[string]string{
		"time/time.go":               "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a",
		"runtime/time_linux_amd64.s": "328970a6fb6973b917bc914931bb32d001f698b6a399b4d8d5f7c1939051f612",
	}
	for _, path := range []string{"time/time.go", "runtime/time_linux_amd64.s"} {
		b, err := os.ReadFile(filepath.Join(root, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[path] {
			fail("rate-limit-profile", "pinned Go clock source differs: "+path)
		}
	}
	b, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Pins    map[string]string `json:"go_source_sha256"`
	}{"bounded-token-bucket-realtime-then-monotonic", pins}, "", "  ")
	c.files[rateProfileFile] = append(b, '\n')
}

type rateQ struct {
	i             int
	kind          string
	cap, count    int64
	closed, spawn bool
}

// Recognize successive operations rather than matching a fixed example: queue
// creation, checked filling/close, tick reads and autonomous bounded refill.
// All timestamps sent into a channel are unobservable: every receive of a
// time value is a discard. Printed time.Now() is separately sampled live.
func rateCommand(c *Compiler, p *Package, m *ast.FuncDecl, pkg *types.Package) string {
	tm := pkg.Scope().Lookup("Time")
	if tm == nil {
		return ""
	}
	duration := pkg.Scope().Lookup("Duration")
	if duration == nil {
		return ""
	}
	tab := map[types.Object]*rateQ{}
	var out strings.Builder
	served := false
	out.WriteString("pub fn g_main() {\nlet boot=std::time::Instant::now();\ncrate::go_modern_timer::require_modern_runtime();\n")
	period := func(call *ast.CallExpr) (int64, bool) {
		if !workerStockCall(c, p, call, "time", "Tick") || len(call.Args) != 1 || !exactRandomSignature(c.standardImportedFunc(p, call), pkg, nil, types.NewChan(types.RecvOnly, tm.Type()), duration.Type()) {
			return 0, false
		}
		x, ok := workerConstInt(p, call.Args[0])
		return x, ok && x >= 100_000 && x <= 2_000_000_000
	}
	now := func(x ast.Expr) bool {
		call := regularReadCall(x)
		return workerStockCall(c, p, call, "time", "Now") && len(call.Args) == 0 && types.Identical(p.Info.TypeOf(x), tm.Type())
	}
	for _, s := range m.Body.List {
		switch st := s.(type) {
		case *ast.AssignStmt:
			v, call := tickerDefinition(p, st)
			if v == nil || len(tab) >= 32 {
				return ""
			}
			q := &rateQ{i: len(tab)}
			tab[v] = q
			if per, ok := period(call); ok {
				q.kind = "tick"
				fmt.Fprintf(&out, "let q%d=crate::go_native_ticker::Ticker::new(%d);\n", q.i, per)
				continue
			}
			if workerUse(p, call.Fun) != types.Universe.Lookup("make") || len(call.Args) != 2 || call.Ellipsis.IsValid() || !p.Info.Types[call.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(call.Args[0]), v.Type()) {
				return ""
			}
			cap, ok := workerConstInt(p, call.Args[1])
			if !ok || cap < 1 || cap > 64 {
				return ""
			}
			q.cap = cap
			ty := "()"
			if workerPoolChannel(v.Type(), types.SendRecv) {
				q.kind = "int"
				ty = "i64"
			} else if types.Identical(v.Type(), types.NewChan(types.SendRecv, tm.Type())) {
				q.kind = "tokens"
			} else {
				return ""
			}
			fmt.Fprintf(&out, "let (s%d,r%d)=std::sync::mpsc::sync_channel::<%s>(%d);\n", q.i, q.i, ty, cap)
		case *ast.ForStmt:
			idx, n, body := workerPoolCountedLoop(p, s, 64)
			if idx == nil || len(body) != 1 {
				return ""
			}
			send, ok := body[0].(*ast.SendStmt)
			if !ok {
				return ""
			}
			q := tab[workerUse(p, send.Chan)]
			if q == nil || q.kind != "int" || q.closed || q.count+n > q.cap || workerUse(p, send.Value) != idx {
				return ""
			}
			q.count += n
			fmt.Fprintf(&out, "for i in 1..=%di64 {s%d.send(i).unwrap();}\n", n, q.i)
		case *ast.ExprStmt:
			call := workerStmtCall(s)
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || workerUse(p, call.Fun) != types.Universe.Lookup("close") {
				return ""
			}
			q := tab[workerUse(p, call.Args[0])]
			if q == nil || q.kind != "int" || q.closed {
				return ""
			}
			q.closed = true
			fmt.Fprintf(&out, "drop(s%d);\n", q.i)
		case *ast.GoStmt:
			if len(st.Call.Args) != 0 || st.Call.Ellipsis.IsValid() {
				return ""
			}
			f, ok := ast.Unparen(st.Call.Fun).(*ast.FuncLit)
			if !ok || f.Type.Params.NumFields() != 0 || f.Type.Results.NumFields() != 0 || len(f.Body.List) != 1 {
				return ""
			}
			rng, ok := f.Body.List[0].(*ast.RangeStmt)
			if !ok || rng.Tok != token.DEFINE || rng.Value != nil || len(rng.Body.List) != 1 {
				return ""
			}
			i := workerDef(p, rng.Key)
			per, ok := period(regularReadCall(rng.X))
			if !ok || i == nil {
				return ""
			}
			send, ok := rng.Body.List[0].(*ast.SendStmt)
			if !ok || workerUse(p, send.Value) != i {
				return ""
			}
			q := tab[workerUse(p, send.Chan)]
			if q == nil || q.kind != "tokens" || q.spawn {
				return ""
			}
			q.spawn = true
			fmt.Fprintf(&out, "std::thread::spawn(move || {let tick=crate::go_native_ticker::Ticker::new(%d);loop {tick.rate_wait();if s%d.send(()).is_err(){break;}}});\n", per, q.i)
		case *ast.RangeStmt:
			if st.Key == nil && st.Value == nil && st.Tok == token.ILLEGAL && len(st.Body.List) == 1 {
				n, ok := workerConstInt(p, st.X)
				if !ok || n < 0 || n > 64 {
					return ""
				}
				send, ok := st.Body.List[0].(*ast.SendStmt)
				if !ok || !now(send.Value) {
					return ""
				}
				q := tab[workerUse(p, send.Chan)]
				if q == nil || q.kind != "tokens" || q.spawn || q.count+n > q.cap {
					return ""
				}
				q.count += n
				fmt.Fprintf(&out, "for _ in 0..%d {s%d.send(()).unwrap();}\n", n, q.i)
				continue
			}
			q := tab[workerUse(p, st.X)]
			if q == nil || q.kind != "int" || !q.closed || st.Tok != token.DEFINE || st.Value != nil || len(st.Body.List) != 2 {
				return ""
			}
			id := workerDef(p, st.Key)
			r, ok := st.Body.List[0].(*ast.ExprStmt)
			if id == nil || !ok {
				return ""
			}
			rx, ok := ast.Unparen(r.X).(*ast.UnaryExpr)
			if !ok || rx.Op != token.ARROW {
				return ""
			}
			t := tab[workerUse(p, rx.X)]
			if t == nil || (t.kind != "tick" && t.kind != "tokens") {
				return ""
			}
			call := workerStmtCall(st.Body.List[1])
			if !workerStockCall(c, p, call, "fmt", "Println") || len(call.Args) != 3 || workerUse(p, call.Args[1]) != id || !now(call.Args[2]) {
				return ""
			}
			label, ok := workerConstString(p, call.Args[0])
			if !ok {
				return ""
			}
			fmt.Fprintf(&out, "for item in r%d.iter() {", q.i)
			if t.kind == "tick" {
				fmt.Fprintf(&out, "q%d.rate_wait();", t.i)
			} else {
				if !t.spawn && t.count < q.count {
					return ""
				}
				if !t.spawn {
					t.count -= q.count
				}
				fmt.Fprintf(&out, "r%d.recv().unwrap();", t.i)
			}
			fmt.Fprintf(&out, "crate::go_native_ticker::rate_print(%s,item,boot);}\n", rustByteLiteral(label))
			q.count = 0
			served = true
		default:
			return ""
		}
	}
	if !served {
		return ""
	}
	out.WriteString("}\n")
	return out.String()
}
