package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const nativeSignalContextFeature = "closed POSIX signal cancellation"
const nativeSignalTarget = `all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")`

type nativeSignalContextPlan struct {
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
}

type signalContextLowerer struct {
	c    *Compiler
	p    *Package
	pkgs map[string]*types.Package
}

func (l signalContextLowerer) stock(call *ast.CallExpr, pkg, name string) bool {
	if !workerStockCall(l.c, l.p, call, pkg, name) || l.pkgs[pkg] == nil {
		return false
	}
	return l.pkgs[pkg].Scope().Lookup(name) == l.c.standardImportedFunc(l.p, call)
}

func (l signalContextLowerer) packageType(pkg, name string) types.Type {
	t, _ := l.pkgs[pkg].Scope().Lookup(name).(*types.TypeName)
	if t == nil || t.IsAlias() {
		return nil
	}
	return t.Type()
}

func (l signalContextLowerer) signal(x ast.Expr) (int64, bool) {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil {
		return 0, false
	}
	pkg, _ := workerUse(l.p, sel.X).(*types.PkgName)
	con, _ := l.p.Info.Uses[sel.Sel].(*types.Const)
	if pkg == nil || con == nil || pkg.Imported() != l.pkgs["syscall"] ||
		l.pkgs["syscall"].Scope().Lookup(con.Name()) != con ||
		!types.Identical(con.Type(), l.packageType("syscall", "Signal")) {
		return 0, false
	}
	sig, ok := workerConstInt(l.p, x)
	return sig, ok && (sig == 2 && con.Name() == "SIGINT" || sig == 15 && con.Name() == "SIGTERM")
}

func (l signalContextLowerer) isDone(x ast.Expr, ctx *types.Var) bool {
	receive, _ := ast.Unparen(x).(*ast.UnaryExpr)
	if receive == nil || receive.Op != token.ARROW {
		return false
	}
	call := regularReadCall(receive.X)
	if call == nil || len(call.Args) != 0 {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || workerUse(l.p, sel.X) != ctx {
		return false
	}
	m := l.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), ctx.Type()) {
		return false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != l.pkgs["context"] || f.Name() != "Done" {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Params().Len() == 0 && s.Results().Len() == 1 &&
		types.Identical(s.Results().At(0).Type(), types.NewChan(types.RecvOnly, types.NewStruct(nil, nil)))
}

func (l signalContextLowerer) body(main *ast.FuncDecl) string {
	list := main.Body.List
	if len(list) < 5 || len(list) > 32 {
		return ""
	}
	a, _ := list[0].(*ast.AssignStmt)
	d, _ := list[1].(*ast.DeferStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 || d == nil ||
		d.Call.Ellipsis.IsValid() || len(d.Call.Args) != 0 {
		return ""
	}
	ctx, stop := workerDef(l.p, a.Lhs[0]), workerDef(l.p, a.Lhs[1])
	if ctx == nil || stop == nil || !types.Identical(ctx.Type(), l.packageType("context", "Context")) ||
		!types.Identical(stop.Type(), l.packageType("context", "CancelFunc")) || workerUse(l.p, d.Call.Fun) != stop {
		return ""
	}
	notify := regularReadCall(a.Rhs[0])
	if !l.stock(notify, "os/signal", "NotifyContext") || len(notify.Args) < 2 || len(notify.Args) > 3 {
		return ""
	}
	parent := regularReadCall(notify.Args[0])
	if !l.stock(parent, "context", "Background") || len(parent.Args) != 0 {
		return ""
	}
	seen := map[int64]bool{}
	numbers := make([]string, 0, 2)
	for _, arg := range notify.Args[1:] {
		sig, ok := l.signal(arg)
		if !ok || seen[sig] {
			return ""
		}
		seen[sig] = true
		numbers = append(numbers, fmt.Sprintf("%di32", sig))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#[cfg(%s)]\npub fn g_main() {\nuse crate::go_signal_context::{self, Wait};\n", nativeSignalTarget)
	fmt.Fprintf(&b, "let _g_wait = Wait::subscribe(&[%s]);\n", strings.Join(numbers, ","))
	waited, cause := false, false
	ready := 0
	for _, st := range list[2:] {
		n, ok := st.(*ast.ExprStmt)
		if !ok {
			return ""
		}
		if l.isDone(n.X, ctx) {
			if waited || ready == 0 {
				return ""
			}
			waited = true
			b.WriteString("let _g_cause = _g_wait.receive();\n")
			continue
		}
		call := regularReadCall(n.X)
		if !l.stock(call, "fmt", "Println") || !plainPrintlnIdentity(l.c.standardImportedFunc(l.p, call)) || len(call.Args) > 1 {
			return ""
		}
		if len(call.Args) == 1 {
			if c := regularReadCall(call.Args[0]); l.stock(c, "context", "Cause") {
				if !waited || cause || len(c.Args) != 1 || workerUse(l.p, c.Args[0]) != ctx {
					return ""
				}
				cause = true
				b.WriteString("go_signal_context::line(_g_cause);\n")
				continue
			}
		}
		text := ""
		if len(call.Args) == 1 {
			var ok bool
			text, ok = workerConstString(l.p, call.Args[0])
			if !ok || len(text) > 4096 {
				return ""
			}
		}
		fmt.Fprintf(&b, "go_signal_context::line(%s);\n", rustByteLiteral(text))
		if !waited {
			ready++
		}
	}
	if !waited || !cause {
		return ""
	}
	b.WriteString("_g_wait.restore();\n}\n")
	fmt.Fprintf(&b, "#[cfg(not(%s))]\npub fn g_main() {}\n", nativeSignalTarget)
	return b.String()
}

func (c *Compiler) collectNativeSignalContext() {
	if len(c.pkgs) != 1 || !c.stockSignalContext || !c.stockSignalOS || !c.stockSignalSyscall ||
		!c.standardFmtErrors {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, comments := range file.Comments {
			for _, comment := range comments.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		l := signalContextLowerer{c: c, p: p, pkgs: map[string]*types.Package{}}
		plan := &nativeSignalContextPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, item := range file.Decls {
			switch decl := item.(type) {
			case *ast.GenDecl:
				if decl.Tok != token.IMPORT {
					return
				}
				for _, spec := range decl.Specs {
					im := spec.(*ast.ImportSpec)
					obj := testImportObject(p, im)
					if obj == nil || obj.Name() == "." || obj.Name() == "_" {
						return
					}
					ip := obj.Imported().Path()
					if l.pkgs[ip] != nil || c.pkgs[ip] != nil {
						return
					}
					switch ip {
					case "context", "fmt", "os/signal", "syscall":
					default:
						return
					}
					l.pkgs[ip], plan.imports[im] = obj.Imported(), true
				}
			case *ast.FuncDecl:
				if plan.main != nil || decl.Name.Name != "main" || decl.Recv != nil || decl.Type.TypeParams != nil || decl.Body == nil {
					return
				}
				plan.main = decl
			default:
				return
			}
		}
		if plan.main == nil || len(l.pkgs) != 4 {
			return
		}
		plan.body = l.body(plan.main)
		if plan.body == "" {
			return
		}
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeSignalContextFeature+" requires stock Go1.26.3 Linux amd64-v1 without another profile")
		}
		c.recordNativeSignalContext()
		c.nativeSignalContext = plan
	}
}

func (c *Compiler) recordNativeSignalContext() {
	out, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("signal-context-profile", "cannot locate pinned Go sources")
	}
	pins := map[string]string{
		"context/context.go":             "765f99f7cc0710b0117ffa183e432524f429c21496fcbad9b63fb9886fdbaac7",
		"os/signal/signal.go":            "dd39b1ca50e39b728d5d579e977d867ff0490f4a69df1debb28c32986c16de03",
		"os/signal/signal_unix.go":       "f0f15b42aa5d147baad17a03d1417a65cdae9df997e0589b1e6e104f54d052f4",
		"syscall/zerrors_linux_amd64.go": "2d96a92f48c420b427f48090663c854672433142fe7c6f7d67638e1e7113a173",
		"fmt/print.go":                   "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
	}
	for _, path := range []string{"context/context.go", "os/signal/signal.go", "os/signal/signal_unix.go", "syscall/zerrors_linux_amd64.go", "fmt/print.go"} {
		b, err := os.ReadFile(filepath.Join(root, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[path] {
			fail("signal-context-profile", "pinned source differs: "+path)
		}
	}
	raw, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Pins    map[string]string `json:"go_source_sha256"`
	}{nativeSignalContextFeature, pins}, "", "  ")
	c.files["go2rust-signal-context-profile.json"] = append(raw, '\n')
}

func (c *Compiler) emitNativeSignalContext(out *strings.Builder) {
	if c.nativeSignalContext == nil {
		return
	}
	fmt.Fprintf(out, "#[cfg(%s)]\nmod go_signal_context;\n", nativeSignalTarget)
	fmt.Fprintf(out, "#[cfg(not(%s))]\ncompile_error!(\"native signal cancellation requires Linux x86_64 GNU LP64\");\n", nativeSignalTarget)
	c.files["src/go_signal_context.rs"] = []byte(nativeSignalContextRuntime)
}
