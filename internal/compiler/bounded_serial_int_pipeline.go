package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A serial pipeline has one source and one live receive capability at each
// step. Stages move that capability into a scoped worker, never duplicate it.
type serialIntPipeline struct {
	a             *boundedChannels
	code          map[*ast.FuncDecl]string
	owner         *types.Var
	stages, items int
	body          strings.Builder
}

// emitInput accepts the currently owned channel or emits a direct call
// which yields a channel. Recursing into the operand implements nesting in
// Go evaluation order. Fixed limits match the bounded worker profile.
func (p *serialIntPipeline) emitInput(x ast.Expr, depth int) bool {
	if depth == 0 || !pipeIntChan(p.a.tv(x), true) {
		return false
	}
	if v := p.a.v(x, false); v != nil {
		if p.owner != v {
			return false
		}
		p.owner = nil
		return true
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := p.a.pipeCall(call)
	if fn == nil {
		return false
	}
	decl := p.a.funcs[fn]
	member := "crate::" + p.a.e.c.layoutPackageMember(p.a.e.p.ImportPath, fn, fn.Name())
	if fn.Type().(*types.Signature).Variadic() {
		if p.stages != 0 || len(call.Args) > 4096 {
			return false
		}
		gen, ok := p.a.pipeGenerator(fn)
		if !ok {
			return false
		}
		values := make([]string, 0, len(call.Args))
		for _, arg := range call.Args {
			n, ok := workerConstInt(p.a.e.p, arg)
			if !ok {
				return false
			}
			values = append(values, fmt.Sprintf("%di64", n))
		}
		p.code[decl] = gen
		fmt.Fprintf(&p.body, "let receiver_0 = %s(scope, vec![%s]);\n", member, strings.Join(values, ", "))
		p.stages, p.items = 1, len(values)
		return true
	}
	if len(call.Args) != 1 {
		return false
	}
	mapper, ok := p.a.pipeMapper(fn)
	if !ok || !p.emitInput(call.Args[0], depth-1) || p.stages >= 8 {
		return false
	}
	p.code[decl] = mapper
	fmt.Fprintf(&p.body, "let receiver_%d = %s(scope, crate::go_int_pipeline::Input::Owned(receiver_%d));\n", p.stages, member, p.stages-1)
	p.stages++
	return true
}

func (a *boundedChannels) serialPrint(st ast.Stmt) ast.Expr {
	print := closeWorkerCall(st)
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
		!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, print)) {
		return nil
	}
	return print.Args[0]
}

// The sink must receive exactly as many items as the source emits, or drain
// through closure. Every admitted mapper consumes and sends one item at a
// time; therefore every worker terminates before the Rust scope joins.
func (a *boundedChannels) bindSerialIntPipeline(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	if len(a.funcs) < 3 || len(a.funcs) > 9 || len(main.Body.List) == 0 ||
		len(main.Body.List) > 4104 {
		return nil
	}
	p := serialIntPipeline{a: a, code: map[*ast.FuncDecl]string{}}
	st := main.Body.List
	i := 0
	for ; i < len(st); i++ {
		bound, call := a.pipeBinding(st[i])
		if bound == nil {
			break
		}
		if !p.emitInput(call, 8) {
			return nil
		}
		p.owner = bound
	}
	if i == len(st) {
		return nil
	}
	if sink, ok := st[i].(*ast.RangeStmt); ok && i+1 == len(st) {
		if sink.Tok != token.DEFINE || sink.Value != nil || len(sink.Body.List) != 1 {
			return nil
		}
		item := a.v(sink.Key, true)
		value := a.serialPrint(sink.Body.List[0])
		if item == nil || value == nil || a.v(value, false) != item || !p.emitInput(sink.X, 8) {
			return nil
		}
		fmt.Fprintf(&p.body, "for value in receiver_%d {\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n}\n", p.stages-1)
	} else {
		if p.owner == nil || p.items != len(st)-i {
			return nil
		}
		for _, stmt := range st[i:] {
			value := a.serialPrint(stmt)
			if value == nil {
				return nil
			}
			recv := closeWorkerRecv(value)
			if recv == nil || a.v(recv.X, false) != p.owner {
				return nil
			}
			fmt.Fprintf(&p.body, "let value = receiver_%d.recv().expect(\"proved serial pipeline item\");\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n", p.stages-1)
		}
	}
	if p.stages < 2 || p.code[main] != "" || len(p.code)+1 != len(a.funcs) {
		return nil
	}
	mainName := a.e.c.readableName(a.e.p.Info.Defs[main.Name], main.Name.Name)
	p.code[main] = fmt.Sprintf("pub fn %s() {\nuse std::io::Write as _;\nstd::thread::scope(|scope| {\n%s});\n}\n", mainName, p.body.String())
	return p.code
}
