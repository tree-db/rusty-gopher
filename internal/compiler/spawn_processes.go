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

type spawnPlan struct {
	main    *ast.FuncDecl
	imports map[*ast.ImportSpec]bool
	asType  map[*ast.CallExpr]*ast.Ident
	body    string
}

//go:embed runtime/spawn_processes.rs
var spawnProcessesRuntime string

func (c *Compiler) emitSpawnProcesses(top *strings.Builder) {
	if c.nativeSpawn != nil {
		top.WriteString("mod go_spawn_processes;\n")
		c.files["src/go_spawn_processes.rs"] = []byte(withStdoutSigpipe(spawnProcessesRuntime) + c.spawnSignalText())
	}
}

type spawnLocal struct {
	kind, name string
	consumed   bool
}
type spawnLower struct {
	c              *Compiler
	p              *Package
	plan           *spawnPlan
	vars           map[types.Object]*spawnLocal
	out            strings.Builder
	next, commands int
}

func (l *spawnLower) bind(o types.Object, k string) string {
	l.next++
	n := fmt.Sprintf("process_%s_%d", k, l.next)
	l.vars[o] = &spawnLocal{kind: k, name: n}
	return n
}
func (l *spawnLower) varOf(x ast.Expr, k string) *spawnLocal {
	v := l.vars[workerUse(l.p, x)]
	if v == nil || v.kind != k {
		return nil
	}
	return v
}
func (l *spawnLower) command(n *ast.CallExpr) string {
	if !workerStockCall(l.c, l.p, n, "os/exec", "Command") || len(n.Args) == 0 || len(n.Args) > 65 {
		return ""
	}
	vals := make([]string, len(n.Args))
	for i, a := range n.Args {
		v, ok := workerConstString(l.p, a)
		if !ok || len(v) > 4096 || i == 0 && (v == "" || v == "." || v == ".." || len(v) > 255 || strings.ContainsAny(v, "/\x00")) {
			return ""
		}
		vals[i] = v
	}
	args := make([]string, len(vals))
	for i, a := range vals {
		args[i] = rustLiteralByteString(a)
	}
	l.commands++
	return fmt.Sprintf("crate::go_spawn_processes::CheckedCommand::new(%s, %s, &[%s])", args[0], rustLiteralByteString("exec: "+strconv.Quote(vals[0])+": "), strings.Join(args, ", "))
}
func (l *spawnLower) method(n *ast.CallExpr, pkg, method string, num int) ast.Expr {
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != num {
		return nil
	}
	s, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	sel := l.p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || sel.Obj().Pkg() == nil || sel.Obj().Pkg().Path() != pkg || sel.Obj().Name() != method {
		return nil
	}
	return s.X
}
func (l *spawnLower) callResult(s ast.Stmt) bool {
	a, ok := s.(*ast.AssignStmt)
	if !ok || len(a.Rhs) != 1 || len(a.Lhs) != 2 || (a.Tok != token.DEFINE && a.Tok != token.ASSIGN) {
		return false
	}
	o := l.method(urlLexCall(a.Rhs[0]), "os/exec", "Output", 0)
	if o == nil {
		return false
	}
	var cmd string
	if v := l.varOf(o, "cmd"); v != nil && !v.consumed {
		v.consumed = true
		cmd = v.name
	} else {
		cmd = l.command(urlLexCall(o))
		if cmd == "" {
			return false
		}
	}
	lhs := []string{"_", "_"}
	var replaced []string
	for i, k := range []string{"out", "err"} {
		if urlLexBlank(a.Lhs[i]) {
			continue
		}
		var obj types.Object
		if a.Tok == token.DEFINE {
			v := workerDef(l.p, a.Lhs[i])
			if v != nil {
				obj = v
			} else if prior := l.varOf(a.Lhs[i], k); prior != nil {
				// In a mixed short declaration, Go reassigns the old
				// object while defining the other result in the same scope.
				obj = workerUse(l.p, a.Lhs[i])
			}
		} else if v := l.varOf(a.Lhs[i], k); v != nil {
			obj = workerUse(l.p, a.Lhs[i])
		}
		if obj == nil {
			return false
		}
		if prior := l.vars[obj]; prior != nil {
			replaced = append(replaced, prior.name)
		}
		lhs[i] = l.bind(obj, k)
	}
	fmt.Fprintf(&l.out, "let (%s, %s) = %s.output();\n", lhs[0], lhs[1], cmd)
	// This closed grammar cannot escape or alias command results: stdout is
	// only converted to a string for an immediate print, and error borrows
	// end at the checked if. Old bindings remain live while the RHS runs.
	for _, prev := range replaced {
		fmt.Fprintf(&l.out, "drop(%s);\n", prev)
	}
	return true
}
func (l *spawnLower) sameMethod(s ast.Stmt, pkg, method string, num int, rcv types.Object) *ast.CallExpr {
	n := workerStmtCall(s)
	x := l.method(n, pkg, method, num)
	if x == nil || workerUse(l.p, x) != rcv {
		return nil
	}
	return n
}
func (l *spawnLower) inlinePipes(b []ast.Stmt) bool {
	if len(b) < 7 {
		return false
	}
	var in, out, cmdObj types.Object
	var cmd *spawnLocal
	var stdinFirst bool
	// The two separate os.File handles must belong to one checked command.
	for i := 0; i < 2; i++ {
		a := urlLexDefine(b[i], 2)
		if a == nil || !urlLexBlank(a.Lhs[1]) {
			return false
		}
		v := workerDef(l.p, a.Lhs[0])
		if v == nil {
			return false
		}
		n := urlLexCall(a.Rhs[0])
		x := l.method(n, "os/exec", "StdinPipe", 0)
		if x != nil && in == nil {
			in = v
			stdinFirst = i == 0
		} else {
			x = l.method(n, "os/exec", "StdoutPipe", 0)
			if x == nil || out != nil {
				return false
			}
			out = v
		}
		rcv := workerUse(l.p, x)
		if i == 0 {
			cmdObj = rcv
			cmd = l.varOf(x, "cmd")
		}
		if cmd == nil || cmd.consumed || rcv != cmdObj {
			return false
		}
	}
	if in == nil || out == nil || l.sameMethod(b[2], "os/exec", "Start", 0, cmdObj) == nil {
		return false
	}
	write := l.sameMethod(b[3], "io", "Write", 1, in)
	if write == nil || l.sameMethod(b[4], "io", "Close", 0, in) == nil || l.sameMethod(b[6], "os/exec", "Wait", 0, cmdObj) == nil {
		return false
	}
	conv := urlLexCall(write.Args[0])
	if conv == nil || len(conv.Args) != 1 || !l.p.Info.Types[conv.Fun].IsType() || !goBytes(l.p.Info.TypeOf(conv)) {
		return false
	}
	input, ok := workerConstString(l.p, conv.Args[0])
	if !ok || len(input) > 4096 {
		return false
	}
	a := urlLexDefine(b[5], 2)
	if a == nil || !urlLexBlank(a.Lhs[1]) {
		return false
	}
	v := workerDef(l.p, a.Lhs[0])
	read := urlLexCall(a.Rhs[0])
	if v == nil || !workerStockCall(l.c, l.p, read, "io", "ReadAll") || len(read.Args) != 1 || workerUse(l.p, read.Args[0]) != out {
		return false
	}
	cmd.consumed = true
	order := "StdoutFirst"
	if stdinFirst {
		order = "StdinFirst"
	}
	fmt.Fprintf(&l.out, "let %s = %s.pipe_input_output(%s, crate::go_spawn_processes::PipeOrder::%s);\n", l.bind(v, "out"), cmd.name, rustLiteralByteString(input), order)
	return true
}
func (l *spawnLower) print(n *ast.CallExpr, branch errorsSpawnBranch, codeObj types.Object) bool {
	if !workerStockCall(l.c, l.p, n, "fmt", "Println") || len(n.Args) > 16 {
		return false
	}
	var vals []string
	for _, a := range n.Args {
		if v, ok := workerConstString(l.p, a); ok {
			vals = append(vals, rustLiteralByteString(v))
			continue
		}
		if v := workerUse(l.p, a); v != nil && v == branch.result {
			vals = append(vals, "process_failure.text().as_slice()")
			continue
		} else if v != nil && v == codeObj {
			vals = append(vals, "process_status.to_string().as_bytes()")
			continue
		}
		s := urlLexCall(a)
		if s == nil || s.Ellipsis.IsValid() || !l.p.Info.Types[s.Fun].IsType() || !types.Identical(l.p.Info.TypeOf(s), types.Typ[types.String]) || len(s.Args) != 1 {
			return false
		}
		v := l.varOf(s.Args[0], "out")
		if v == nil {
			return false
		}
		vals = append(vals, v.name+".as_slice()")
	}
	fmt.Fprintf(&l.out, "crate::go_spawn_processes::print_line(&[%s]);\n", strings.Join(vals, ", "))
	return true
}

type errorsSpawnBranch struct {
	result types.Object
	label  string
}

func (l *spawnLower) classify(ifStmt *ast.IfStmt, err types.Object) (errorsSpawnBranch, bool) {
	var kind errorsSpawnBranch
	a := urlLexDefine(ifStmt.Init, 2)
	if a == nil {
		return kind, false
	}
	n := urlLexCall(a.Rhs[0])
	if n == nil {
		return kind, false
	}
	id := l.c.exactImportedGenericArity(l.p, n, "errors", "AsType", 1)
	if id == nil || !l.c.standardErrorQueries || workerUse(l.p, n.Args[0]) != err {
		return kind, false
	}
	b := workerDef(l.p, a.Lhs[1])
	v := workerDef(l.p, a.Lhs[0])
	if b == nil || v == nil || workerUse(l.p, ifStmt.Cond) != b {
		return kind, false
	}
	inst := l.p.Info.Instances[id]
	if inst.TypeArgs.Len() != 1 {
		return kind, false
	}
	t, ok := types.Unalias(inst.TypeArgs.At(0)).(*types.Pointer)
	if !ok {
		return kind, false
	}
	x, ok := types.Unalias(t.Elem()).(*types.Named)
	if !ok || x.Obj().Pkg() == nil || x.Obj().Pkg().Path() != "os/exec" || x.Obj().Pkg().Scope().Lookup(x.Obj().Name()) != x.Obj() || !types.Identical(v.Type(), t) {
		return kind, false
	}
	switch x.Obj().Name() {
	case "Error":
		kind.label = "is_lookup"
	case "ExitError":
		kind.label = "is_exit"
	default:
		return kind, false
	}
	kind.result = v
	l.plan.asType[n] = id
	return kind, true
}
func (l *spawnLower) panicOf(s ast.Stmt, err types.Object) bool {
	n := workerStmtCall(s)
	return n != nil && len(n.Args) == 1 && !n.Ellipsis.IsValid() && workerUse(l.p, n.Fun) == types.Universe.Lookup("panic") && workerUse(l.p, n.Args[0]) == err
}
func (l *spawnLower) emitAsBranch(s ast.Stmt, err types.Object, depth int) bool {
	if b, ok := s.(*ast.BlockStmt); ok {
		if len(b.List) != 1 || !l.panicOf(b.List[0], err) {
			return false
		}
		l.out.WriteString("{ crate::go_spawn_processes::panic_error(process_failure); }\n")
		return true
	}
	no, ok := s.(*ast.IfStmt)
	if !ok || depth >= 2 || len(no.Body.List) == 0 {
		return false
	}
	branch, ok := l.classify(no, err)
	if !ok {
		return false
	}
	fmt.Fprintf(&l.out, "if process_failure.%s() {\n", branch.label)
	var codeObj types.Object
	for _, bs := range no.Body.List {
		if a := urlLexDefine(bs, 1); a != nil && branch.label == "is_exit" && codeObj == nil {
			if v := workerDef(l.p, a.Lhs[0]); v != nil && types.Identical(v.Type(), types.Typ[types.Int]) &&
				workerUse(l.p, l.method(urlLexCall(a.Rhs[0]), "os", "ExitCode", 0)) == branch.result {
				codeObj = v
				l.out.WriteString("let process_status = process_failure.exit_code();\n")
				continue
			}
		}
		if !l.print(workerStmtCall(bs), branch, codeObj) {
			return false
		}
	}
	l.out.WriteString("}\n")
	if no.Else != nil {
		l.out.WriteString("else ")
		if !l.emitAsBranch(no.Else, err, depth+1) {
			return false
		}
	}
	return true
}
func (l *spawnLower) errorGuard(s *ast.IfStmt) bool {
	if s.Init != nil || s.Else != nil || len(s.Body.List) != 1 {
		return false
	}
	n, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
	if !ok || n.Op != token.NEQ {
		return false
	}
	ident, x := n.X, n.Y
	if workerUse(l.p, ident) == types.Universe.Lookup("nil") {
		ident, x = x, ident
	}
	v := l.varOf(ident, "err")
	if v == nil || workerUse(l.p, x) != types.Universe.Lookup("nil") {
		return false
	}
	err := workerUse(l.p, ident)
	fmt.Fprintf(&l.out, "if let Some(process_failure) = &%s {\n", v.name)
	if l.panicOf(s.Body.List[0], err) {
		l.out.WriteString("crate::go_spawn_processes::panic_error(process_failure);\n")
	} else if !l.emitAsBranch(s.Body.List[0], err, 0) {
		return false
	}
	l.out.WriteString("}\n")
	return true
}
func (l *spawnLower) lower() string {
	l.out.WriteString("pub fn g_main() {\n")
	b := l.plan.main.Body.List
	if len(b) < 2 || len(b) > 64 {
		return ""
	}
	for i := 0; i < len(b); i++ {
		switch s := b[i].(type) {
		case *ast.EmptyStmt:
		case *ast.AssignStmt:
			if a := urlLexDefine(s, 1); a != nil {
				v := workerDef(l.p, a.Lhs[0])
				if v == nil {
					return ""
				}
				c := l.command(urlLexCall(a.Rhs[0]))
				if c == "" {
					return ""
				}
				fmt.Fprintf(&l.out, "let %s = %s;\n", l.bind(v, "cmd"), c)
			} else if l.inlinePipes(b[i:]) {
				i += 6
			} else if !l.callResult(s) {
				return ""
			}
		case *ast.IfStmt:
			if !l.errorGuard(s) {
				return ""
			}
		case *ast.ExprStmt:
			if !l.print(workerStmtCall(s), errorsSpawnBranch{}, nil) {
				return ""
			}
		default:
			return ""
		}
	}
	if l.commands == 0 {
		return ""
	}
	for _, v := range l.vars {
		if v.kind == "cmd" && !v.consumed {
			return ""
		}
	}
	l.out.WriteString("}\n")
	return l.out.String()
}

func (c *Compiler) collectSpawnProcesses() {
	if len(c.pkgs) != 1 || !c.stockExecPath || !c.standardFmtErrors {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 || strings.Contains(p.DefaultGODEBUG, "execerrdot=") {
			return
		}
		f := p.Files[0]
		for _, g := range f.Comments {
			for _, co := range g.List {
				if strings.HasPrefix(co.Text, "//go:") {
					return
				}
			}
		}
		plan := &spawnPlan{imports: map[*ast.ImportSpec]bool{}, asType: map[*ast.CallExpr]*ast.Ident{}}
		for _, im := range f.Imports {
			v := testImportObject(p, im)
			if v == nil || v.Name() == "_" || v.Name() == "." {
				return
			}
			path := v.Imported().Path()
			if c.pkgs[path] != nil || (path != "os/exec" && path != "fmt" && path != "io" && path != "errors") {
				return
			}
			plan.imports[im] = true
		}
		for _, d := range f.Decls {
			switch n := d.(type) {
			case *ast.FuncDecl:
				if plan.main != nil || n.Name.Name != "main" || n.Recv != nil || n.Body == nil {
					return
				}
				plan.main = n
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
			default:
				return
			}
		}
		if plan.main == nil {
			return
		}
		l := &spawnLower{c: c, p: p, plan: plan, vars: map[types.Object]*spawnLocal{}}
		plan.body = l.lower()
		if plan.body == "" {
			return
		}
		c.workerStockProfile(plan.main, "process spawning requires pinned stock Go 1.26.3 with no compiler experiments")
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "process spawning requires pinned Linux amd64-v1; default append profile")
		}
		c.nativeSpawn = plan
	}
}
