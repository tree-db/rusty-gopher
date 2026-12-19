package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"syscall"
)

// A closed scalar plan, not blanket adapters for os/exec, syscall, or arbitrary commands.
// Go expressions accepted below have no side effects beyond the three named operations.
type execReplacePlan struct {
	main    *ast.FuncDecl
	imports map[*ast.ImportSpec]bool
	file    string
	argv    []string
}

//go:embed runtime/exec_replacement.rs
var execReplaceRuntime string

func (plan *execReplacePlan) render(entry string) string {
	args := make([]string, len(plan.argv))
	for i, v := range plan.argv {
		args[i] = rustLiteralByteString(v)
	}
	return fmt.Sprintf("pub fn %s() {\n    crate::go_exec_replace::replace(%s, %s, &[%s]);\n}\n",
		entry, rustLiteralByteString(plan.file), rustLiteralByteString("exec: "+strconv.Quote(plan.file)+": "), strings.Join(args, ", "))
}

func (c *Compiler) emitExecReplacement(top *strings.Builder) {
	if c.nativeExecReplace == nil && c.nativeSpawn == nil {
		return
	}
	top.WriteString("mod go_env_command;\nmod go_exec_replace;\n")
	// Share the byte-preserving os.Environ implementation while keeping other
	// commands' runtime and emitted bytes unchanged.
	c.files["src/go_env_command.rs"] = []byte(nativeEnvRuntime + "\nimpl Environment { pub(crate) fn into_records(self) -> Vec<Vec<u8>> { self.records } }\n")
	var errs strings.Builder
	errs.WriteString("\npub(crate) fn errno_text(x: i32) -> Vec<u8> { match x {\n")
	for i := 1; i <= 133; i++ {
		fmt.Fprintf(&errs, "%d => %s.to_vec(),\n", i, rustLiteralByteString(syscall.Errno(i).Error()))
	}
	errs.WriteString("_ => format!(\"errno {}\", x).into_bytes(),\n} }\n")
	c.files["src/go_exec_replace.rs"] = []byte(execReplaceRuntime + errs.String())
}

func execReplaceErrorGuard(p *Package, s ast.Stmt, err *types.Var) bool {
	n, ok := s.(*ast.IfStmt)
	if !ok || err == nil || !goError(err.Type()) || n.Init != nil || n.Else != nil || len(n.Body.List) != 1 {
		return false
	}
	cond, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ {
		return false
	}
	nilObj := types.Universe.Lookup("nil")
	a, b := workerUse(p, cond.X), workerUse(p, cond.Y)
	if !(a == err && b == nilObj || a == nilObj && b == err) {
		return false
	}
	call := workerStmtCall(n.Body.List[0])
	return call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 && workerUse(p, call.Fun) == types.Universe.Lookup("panic") && workerUse(p, call.Args[0]) == err
}

// Recognize by typed operations rather than the source spelling or layout.
// A constant argv and the environment snapshot can appear in either order,
// before or after lookup. Nothing in the closed region can mutate either.
func (c *Compiler) matchExecReplacement(p *Package, fn *ast.FuncDecl, imports map[*ast.ImportSpec]bool) *execReplacePlan {
	var body []ast.Stmt
	for _, s := range fn.Body.List {
		if _, empty := s.(*ast.EmptyStmt); !empty {
			body = append(body, s)
		}
	}
	var pathVar, argsVar, envVar *types.Var
	out := &execReplacePlan{main: fn, imports: imports}
	for i := 0; i < len(body); i++ {
		if a := urlLexDefine(body[i], 2); a != nil {
			n := urlLexCall(a.Rhs[0])
			if pathVar != nil || !workerStockCall(c, p, n, "os/exec", "LookPath") || len(n.Args) != 1 {
				return nil
			}
			file, ok := workerConstString(p, n.Args[0])
			if !ok || len(file) == 0 || len(file) > 255 || file == "." || file == ".." || strings.ContainsAny(file, "/\x00") {
				return nil
			}
			out.file = file
			pathVar = workerDef(p, a.Lhs[0])
			i++
			if pathVar == nil || i >= len(body) || !execReplaceErrorGuard(p, body[i], workerDef(p, a.Lhs[1])) {
				return nil
			}
			continue
		}
		a := urlLexDefine(body[i], 1)
		if a == nil || workerDef(p, a.Lhs[0]) == nil {
			return nil
		}
		v := workerDef(p, a.Lhs[0])
		if lit, ok := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit); ok {
			if argsVar != nil || !types.Identical(p.Info.TypeOf(lit), types.NewSlice(types.Typ[types.String])) || len(lit.Elts) == 0 || len(lit.Elts) > 256 {
				return nil
			}
			for _, e := range lit.Elts {
				s, ok := workerConstString(p, e)
				if !ok || len(s) > 4096 {
					return nil
				}
				out.argv = append(out.argv, s)
			}
			argsVar = v
			continue
		}
		n := urlLexCall(a.Rhs[0])
		if workerStockCall(c, p, n, "os", "Environ") && len(n.Args) == 0 && envVar == nil {
			envVar = v
			continue
		}
		if !workerStockCall(c, p, n, "syscall", "Exec") || len(n.Args) != 3 || pathVar == nil || argsVar == nil || envVar == nil ||
			workerUse(p, n.Args[0]) != pathVar || workerUse(p, n.Args[1]) != argsVar || workerUse(p, n.Args[2]) != envVar ||
			i+2 != len(body) || !execReplaceErrorGuard(p, body[i+1], v) {
			return nil
		}
		return out
	}
	return nil
}

func (c *Compiler) collectExecReplacement() {
	if len(c.pkgs) != 1 || !c.stockProcessOS || !c.stockExecPath || !c.stockSignalSyscall {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 || strings.Contains(p.DefaultGODEBUG, "execerrdot=") {
			return
		}
		f := p.Files[0]
		file := c.fs.File(f.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, co := range g.List {
				if strings.HasPrefix(co.Text, "//go:") {
					return
				}
			}
		}
		imports := map[*ast.ImportSpec]bool{}
		for _, im := range f.Imports {
			v := testImportObject(p, im)
			if v == nil || v.Name() == "_" || v.Name() == "." {
				return
			}
			path := v.Imported().Path()
			if c.pkgs[path] != nil || (path != "os" && path != "os/exec" && path != "syscall") {
				return
			}
			imports[im] = true
		}
		var fn *ast.FuncDecl
		for _, d := range f.Decls {
			switch n := d.(type) {
			case *ast.FuncDecl:
				if fn != nil || n.Name.Name != "main" || n.Recv != nil || n.Body == nil {
					return
				}
				fn = n
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
			default:
				return
			}
		}
		if fn == nil {
			return
		}
		plan := c.matchExecReplacement(p, fn, imports)
		if plan == nil {
			return
		}
		c.workerStockProfile(fn, "process replacement requires pinned stock Go 1.26.3 with no compiler experiments")
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(fn.Pos(), "unsupported", "process replacement requires pinned Linux amd64-v1; default append profile")
		}
		c.nativeExecReplace = plan
	}
}
