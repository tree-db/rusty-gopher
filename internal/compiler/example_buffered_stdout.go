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
	"strings"
)

type exampleBufferedStdoutPlan struct {
	stdout map[*ast.SelectorExpr]bool
	prints map[*ast.CallExpr]bool
	used bool
}

const exampleBufferedStdoutFeature = "bufio.NewWriter and single-string fmt.Fprint (captured Example stdout)"

func (c *Compiler) collectExampleBufferedStdout() {
	if !c.stdoutExampleSelection || !c.stockProcessOS || !c.stockRegularReadIO ||
		c.pkgs["os"] != nil || c.pkgs["bufio"] != nil || c.pkgs["io"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if _, selected := c.testExamples[fn]; !selected {
					continue
				}
				stdout, prints := e.planExampleBufferedStdout(f.Body)
				if stdout == nil {
					stdout = e.planExampleBufferedByteWrites(f.Body)
					if stdout == nil {
						continue
					}
				}
				if !c.literalNumericProfile() {
					c.bad(stdout.Pos(), "stdlib-profile", exampleBufferedStdoutFeature+" requires stock Go 1.26.3 linux/amd64 v1")
				}
				if c.exampleBufferedStdout == nil {
					c.exampleBufferedStdout = &exampleBufferedStdoutPlan{
						stdout: map[*ast.SelectorExpr]bool{}, prints: map[*ast.CallExpr]bool{},
					}
				}
				if c.exampleStdoutUses == nil {
					c.exampleStdoutUses = map[*ast.Ident]bool{}
				}
				c.exampleStdoutUses[ast.Unparen(stdout.X).(*ast.Ident)] = true
				c.exampleBufferedStdout.stdout[stdout] = true
				for call := range prints {
					c.exampleBufferedStdout.prints[call] = true
				}
			}
		}
	}
}

func exampleFprintString(t types.Type) bool {
	return types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.Typ[types.UntypedString])
}

func (e Emitter) exactExampleBufferedWriterOwner(body *ast.BlockStmt) (*types.Var, *types.Func, *ast.SelectorExpr) {
	if body == nil || len(body.List) == 0 {
		return nil, nil, nil
	}
	a, ok := body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	v, _ := e.p.Info.Defs[id].(*types.Var)
	init, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if v == nil || e.readerKind(v.Type()) != bufferedWriter || init == nil ||
		len(init.Args) != 1 || init.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	ctor := e.c.standardImportedFunc(e.p, init)
	if ctor == nil || ctor.Pkg().Path() != "bufio" || ctor.Name() != "NewWriter" ||
		ctor.Pkg().Scope().Lookup("NewWriter") != ctor {
		return nil, nil, nil
	}
	sig := ctor.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		e.readerKind(sig.Params().At(0).Type()) != streamWriter || !types.Identical(sig.Results().At(0).Type(), v.Type()) {
		return nil, nil, nil
	}
	stdout := e.exactExampleStdout(init.Args[0])
	if stdout == nil {
		return nil, nil, nil
	}
	return v, ctor, stdout
}

// Only the owned, straight-line buffered writer is captured. The local
// handle may be used in the checked writes, Buffered observations and
// Flush calls, never rebound, converted, passed on, or used by cleanup.
func (e Emitter) planExampleBufferedStdout(body *ast.BlockStmt) (*ast.SelectorExpr, map[*ast.CallExpr]bool) {
	if len(body.List) < 3 {
		return nil, nil
	}
	v, ctor, stdout := e.exactExampleBufferedWriterOwner(body)
	if stdout == nil {
		return nil, nil
	}
	known := map[*ast.Ident]bool{}
	prints := map[*ast.CallExpr]bool{}
	flush := false
	for _, stmt := range body.List[1:] {
		var x ast.Expr
		var count int
		switch s := stmt.(type) {
		case *ast.ExprStmt:
			x = s.X
			count = -1
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Rhs) != 1 {
				return nil, nil
			}
			for _, raw := range s.Lhs {
				if _, direct := raw.(*ast.Ident); !direct {
					return nil, nil
				}
			}
			x, count = s.Rhs[0], len(s.Lhs)
		default:
			return nil, nil
		}
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil {
			if count != 1 || !e.stableExamplePrintWord(x, false) {
				return nil, nil
			}
			continue
		}
		if call.Ellipsis.IsValid() {
			return nil, nil
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if s == nil {
			return nil, nil
		}
		if f := e.c.standardImportedFunc(e.p, call); f != nil && f.Pkg().Path() == "fmt" {
			switch f.Name() {
			case "Fprint":
				if count != -1 && count != 2 || len(call.Args) != 2 || !e.exactBufferedExampleFprint(f) {
					return nil, nil
				}
				writer, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
				if writer == nil || e.p.Info.Uses[writer] != v || !e.stableExamplePrintString(call.Args[1]) {
					return nil, nil
				}
				known[writer], prints[call] = true, true
			case "Print", "Println":
				if count != -1 || f.Name() == "Print" && len(call.Args) != 1 {
					return nil, nil
				}
				for _, arg := range call.Args {
					if !e.stableExamplePrintWord(arg, f.Name() == "Print") {
						return nil, nil
					}
				}
			default:
				return nil, nil
			}
			continue
		}
		receiver, _ := ast.Unparen(s.X).(*ast.Ident)
		m := e.p.Info.Selections[s]
		if receiver == nil || e.p.Info.Uses[receiver] != v || m == nil || m.Kind() != types.MethodVal ||
			len(m.Index()) != 1 || !types.Identical(m.Recv(), v.Type()) || m.Obj().Pkg() != ctor.Pkg() ||
			len(call.Args) != 0 || count != -1 && count != 1 {
			return nil, nil
		}
		sig := m.Obj().Type().(*types.Signature)
		if sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
			return nil, nil
		}
		switch m.Obj().Name() {
		case "Buffered":
			if count != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
				return nil, nil
			}
		case "Flush":
			if !goError(sig.Results().At(0).Type()) {
				return nil, nil
			}
			flush = true
		default:
			return nil, nil
		}
		known[receiver] = true
	}
	if !flush || len(prints) == 0 {
		return nil, nil
	}
	ok := true
	ast.Inspect(body, func(n ast.Node) bool {
		if name, valid := n.(*ast.Ident); valid && e.p.Info.Uses[name] == v && !known[name] {
			ok = false
		}
		return ok
	})
	if !ok {
		return nil, nil
	}
	return stdout, prints
}

func (e Emitter) exactBufferedExampleFprint(f *types.Func) bool {
	if f.Pkg().Scope().Lookup("Fprint") != f {
		return false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 2 ||
		e.readerKind(s.Params().At(0).Type()) != streamWriter ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) || !goError(s.Results().At(1).Type()) {
		return false
	}
	args, ok := s.Params().At(1).Type().(*types.Slice)
	return ok && types.Identical(args.Elem(), types.Universe.Lookup("any").Type())
}

func (e Emitter) stableExamplePrintString(x ast.Expr) bool {
	if !exampleFprintString(e.p.Info.TypeOf(x)) {
		return false
	}
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	v, _ := e.p.Info.Uses[id].(*types.Var)
	return ok && v != nil && !v.IsField() && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
}

func (e Emitter) stableExamplePrintWord(x ast.Expr, stringOnly bool) bool {
	if e.stableExamplePrintString(x) {
		return true
	}
	if stringOnly {
		return false
	}
	t, ok := e.p.Info.TypeOf(x).(*types.Basic)
	if !ok || t.Info()&(types.IsInteger|types.IsBoolean) == 0 {
		return false
	}
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	switch z := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, _ := e.p.Info.Uses[z].(*types.Var)
		return v != nil && !v.IsField() && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
	case *ast.BinaryExpr:
		id, _ := ast.Unparen(z.X).(*ast.Ident)
		v, _ := e.p.Info.Uses[id].(*types.Var)
		return (z.Op == token.EQL || z.Op == token.NEQ) && e.nilLiteral(z.Y) &&
			v != nil && goError(v.Type()) && !v.IsField() && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
	}
	return false
}

func (e Emitter) exampleBufferedStdoutValue(x ast.Expr, want types.Type) (string, bool) {
	p := e.c.exampleBufferedStdout
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if !e.example || p == nil || !p.stdout[s] || e.readerKind(want) != streamWriter {
		return "", false
	}
	p.used = true
	e.markStreamIO(streamWriter)
	return "crate::go_io::Writer::from_fn(|bytes| { let n = bytes.len(); bytes.with_values(crate::go_example::append); (n, None) })", true
}

func (e Emitter) exampleBufferedFprint(call *ast.CallExpr) string {
	p := e.c.exampleBufferedStdout
	if !e.example || p == nil || !p.prints[call] {
		return ""
	}
	p.used = true
	e.markStreamIO(bufferedWriter)
	e.c.usesSlice = true
	return "{ let _g_example_writer = " + e.eval(call.Args[0], nil) +
		"; let _g_example_text = " + e.eval(call.Args[1], types.Typ[types.String]) +
		"; _g_example_writer.write(crate::go_slice::Slice::literal(_g_example_text.bytes().to_vec())) }"
}

func (c *Compiler) verifyExampleBufferedStdout() {
	p := c.exampleBufferedStdout
	if p == nil || !p.used {
		return
	}
	cmd := exec.Command("go", "env", "GOROOT", "GOVERSION")
	cmd.Dir = c.root
	raw, err := cmd.Output()
	meta := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if err != nil || len(meta) != 2 || meta[1] != "go1.26.3" {
		fail("stdlib-profile", exampleBufferedStdoutFeature+" requires the pinned Go toolchain")
	}
	sources := map[string]string{
		"bufio/bufio.go":          "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b",
		"fmt/print.go":            "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
	}
	for _, key := range []string{"bufio/bufio.go", "fmt/print.go", "testing/run_example.go"} {
		content, err := os.ReadFile(filepath.Join(meta[0], "src", filepath.FromSlash(key)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(content)) != sources[key] {
			fail("stdlib-profile", exampleBufferedStdoutFeature+" source mismatch: "+key)
		}
	}
	stamp := struct {
		GoVersion string            `json:"go_version"`
		Sources   map[string]string `json:"sources"`
	}{meta[1], sources}
	js, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files["go2rust-example-buffered-stdout-profile.json"] = append(js, '\n')
}
