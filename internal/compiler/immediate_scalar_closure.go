package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func directVoidFunctionLiteral(call *ast.CallExpr) *ast.FuncLit {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if lit == nil || len(lit.Type.Params.List) != 0 || lit.Type.Results != nil || lit.Body == nil {
		return nil
	}
	return lit
}

// A nonescaping zero-argument/zero-result literal with no nonlocal exits can
// reuse the enclosing scalar bindings for the duration of one lexical block.
// Unlike a stored closure, there is no lifetime beyond this statement.
func (e Emitter) immediateScalarVoidStatement(stmt *ast.ExprStmt) string {
	call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	lit := directVoidFunctionLiteral(call)
	if lit == nil {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(lit, "immediate scalar closure requires ordinary production code")
	}
	if n, detail := e.immediateScalarVoidIssue(lit); n != nil {
		e.reject(n, detail)
	}
	// The lexical block shares Go storage, but must never inherit the
	// surrounding function's return state or break/continue targets.
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	// Install only the exact consumed calls in this validated lexical block.
	// No explicit cast is enabled outside these typed receiver occurrences.
	child.immediateFreshInterfaceCalls = child.planImmediateFreshInterfaceCalls(lit)
	return "{\n" + child.seq(lit.Body.List, nil) + "}\n"
}

type freshInterfaceIIFECall struct {
	call      *ast.CallExpr
	selector  *ast.SelectorExpr
	selection *types.Selection
	iface     *scalarInterfacePlan
	cast      *ast.CallExpr
	address   *ast.UnaryExpr
}

// A fresh literal passed directly through the existing closed interface
// dispatch is not an address of a binding in the enclosing lexical scope.
// The concrete method has no usable receiver name, argument, or result,
// so the freshly boxed pointer cannot be passed back or retained by it.
func (e Emitter) immediateFreshInterfaceReceiver(stmt ast.Stmt) *freshInterfaceIIFECall {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, _ := ast.Unparen(expr.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selector == nil {
		return nil
	}
	info := e.p.Info
	sel := info.Selections[selector]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 {
		return nil
	}
	plan := e.scalarIface(sel.Recv())
	if plan == nil || plan.goType.Obj().Pkg() != e.p.Type || plan.set.NumMethods() != 1 {
		return nil
	}
	member, _ := sel.Obj().(*types.Func)
	if member != plan.set.Method(0) {
		return nil
	}
	sig := member.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return nil
	}
	cast, _ := ast.Unparen(selector.X).(*ast.CallExpr)
	if cast == nil || len(cast.Args) != 1 || cast.Ellipsis.IsValid() || !info.Types[cast.Fun].IsType() {
		return nil
	}
	if want, _ := info.TypeOf(cast).(*types.Named); want != plan.goType ||
		!types.Identical(info.TypeOf(cast.Fun), want) {
		return nil
	}
	address, _ := ast.Unparen(cast.Args[0]).(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND {
		return nil
	}
	literal, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if literal == nil || literal.Type == nil || len(literal.Elts) != 0 {
		return nil
	}
	got := info.TypeOf(address)
	named := e.ptrElem(got)
	if named == nil || named.Obj().Pkg() != e.p.Type || named.TypeArgs().Len() != 0 ||
		named.TypeParams().Len() != 0 || !e.productionObject(named.Obj()) ||
		!types.Identical(info.TypeOf(literal), named) || !types.Implements(got, plan.set) {
		return nil
	}
	record, _ := named.Underlying().(*types.Struct)
	if record == nil {
		return nil
	}
	for i := 0; i < record.NumFields(); i++ {
		if !scalarInterfacePrimitive(record.Field(i).Type()) {
			return nil
		}
	}
	object, path, _ := types.LookupFieldOrMethod(got, false, member.Pkg(), member.Name())
	impl, _ := object.(*types.Func)
	if len(path) != 1 || impl == nil || impl.Pkg() != e.p.Type || !e.productionObject(impl) {
		return nil
	}
	receiver := impl.Type().(*types.Signature).Recv()
	if receiver == nil || !types.Identical(receiver.Type(), got) ||
		receiver.Name() != "" && receiver.Name() != "_" {
		return nil
	}
	return &freshInterfaceIIFECall{
		call: call, selector: selector, selection: sel, iface: plan, cast: cast, address: address,
	}
}

func (e Emitter) planImmediateFreshInterfaceCalls(lit *ast.FuncLit) map[*ast.CallExpr]*freshInterfaceIIFECall {
	var calls map[*ast.CallExpr]*freshInterfaceIIFECall
	for _, stmt := range lit.Body.List {
		if plan := e.immediateFreshInterfaceReceiver(stmt); plan != nil {
			if calls == nil {
				calls = make(map[*ast.CallExpr]*freshInterfaceIIFECall)
			}
			calls[plan.call] = plan
		}
	}
	return calls
}

const immediateScalarVoidDepth = 64

func (e Emitter) immediateScalarVoidIssue(lit *ast.FuncLit) (ast.Node, string) {
	return e.immediateScalarVoidIssueAt(lit, immediateScalarVoidDepth)
}

func (e Emitter) immediateScalarVoidIssueAt(lit *ast.FuncLit, remaining int) (ast.Node, string) {
	if remaining == 0 {
		return lit, "immediate scalar closure nesting exceeds the lexical proof"
	}
	var fresh map[*ast.UnaryExpr]bool
	if calls := e.planImmediateFreshInterfaceCalls(lit); len(calls) != 0 {
		fresh = make(map[*ast.UnaryExpr]bool, len(calls))
		for _, plan := range calls {
			fresh[plan.address] = true
		}
	}
	var invalid ast.Node
	var detail string
	reject := func(n ast.Node, why string) { invalid, detail = n, why }
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if invalid != nil {
			return false
		}
		switch x := n.(type) {
		case *ast.ExprStmt:
			call, _ := ast.Unparen(x.X).(*ast.CallExpr)
			if inner := directVoidFunctionLiteral(call); inner != nil {
				// Prove the nested lexical scope separately. Its call has no
				// operands, and other function-literal uses stay excluded.
				if bad, why := e.immediateScalarVoidIssueAt(inner, remaining-1); bad != nil {
					reject(bad, why)
				}
				return false
			}
		case *ast.FuncLit, *ast.ReturnStmt, *ast.DeferStmt, *ast.GoStmt, *ast.LabeledStmt:
			reject(x, "immediate scalar closure requires a simple local body")
		case *ast.UnaryExpr:
			if x.Op == token.ARROW || x.Op == token.AND && !fresh[x] {
				reject(x, "immediate scalar closure does not admit address-taking or channel receive")
			}
		case *ast.BranchStmt:
			if x.Label != nil {
				reject(x, "immediate scalar closure does not admit labeled branches")
			}
		case *ast.CallExpr:
			if e.recoverBuiltin(x, "panic", 1) {
				_, numeric := e.c.terminalIntegerPanicSites[x]
				text := e.c.terminalTextPanicSites[x] != nil && !e.c.unprovedTextPanicSites[x]
				_, closureText := e.c.immediateScalarStringPanics[x]
				if !numeric && !text && !closureText {
					reject(x, "immediate scalar closure panic requires a proved terminal lowering")
				}
			}
		case *ast.Ident:
			obj := e.p.Info.Uses[x]
			if obj == types.Universe.Lookup("recover") {
				reject(x, "immediate scalar closure does not admit recover")
			}
			v, ok := obj.(*types.Var)
			if !ok || v.IsField() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
				return true
			}
			if q := e.ownedLexicalRecords; q != nil && q.places[x] && !e.slots[v] && e.recursiveBorrow[v] == "" {
				return true
			}
			b, ok := types.Unalias(v.Type()).(*types.Basic)
			if !ok || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
				v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.slots[v] {
				reject(x, "immediate scalar closure requires a non-addressed enclosing local scalar")
			}
		}
		return true
	})
	return invalid, detail
}

// Ordinary callers can reach closure effects through other functions or
// files. Select the sibling order fence before rendering any function.
func (c *Compiler) collectImmediateScalarVoidOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		if !e.production() {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Type.TypeParams != nil {
					continue
				}
				obj, ok := p.Info.Defs[f.Name].(*types.Func)
				if !ok || obj.Type().(*types.Signature).RecvTypeParams().Len() != 0 {
					continue
				}
				probe := e
				probe.ownedLexicalRecords = c.lexicalOwnedRecords[f]
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if c.immediateScalarVoidOrder {
						return false
					}
					// Other supported emitters can execute an inline literal
					// with child.seq (for example, a sort.Search predicate).
					// Discover the same typed statement there without admitting
					// any previously unsupported closure by itself.
					stmt, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
					if lit := directVoidFunctionLiteral(call); lit != nil {
						if bad, _ := probe.immediateScalarVoidIssue(lit); bad == nil {
							// The emitter repeats the proof with address-slot
							// information before emitting the lexical block.
							c.immediateScalarVoidOrder = true
						}
					}
					return !c.immediateScalarVoidOrder
				})
				if c.immediateScalarVoidOrder {
					return
				}
			}
		}
	}
}

// A stock closure1 assertion contains panic even though it is not reached.
// Keep the statement and lower it as a terminal panic, not as Rust panic!.
// This path only accepts constant printable strings with a closed command
// that cannot unwind through a defer or recover or reach an unproved panic.
func (c *Compiler) collectImmediateScalarStringPanics() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil || c.heapProfileName != "" {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		if !e.standaloneTextErrorGraph() {
			return
		}
		sites := map[*ast.CallExpr]string{}
		main := false
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
					continue
				}
				main = main || f.Name.Name == "main"
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					stmt, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
					lit := directVoidFunctionLiteral(call)
					if lit == nil {
						return true
					}
					ast.Inspect(lit.Body, func(n ast.Node) bool {
						if _, nested := n.(*ast.FuncLit); nested {
							return false
						}
						stmt, ok := n.(*ast.ExprStmt)
						if !ok {
							return true
						}
						q, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
						if !ok || !e.recoverBuiltin(q, "panic", 1) {
							return true
						}
						arg := p.Info.Types[ast.Unparen(q.Args[0])]
						if arg.Type == nil || arg.Value == nil || arg.Value.Kind() != constant.String ||
							!types.Identical(types.Default(types.Unalias(arg.Type)), types.Typ[types.String]) {
							return true
						}
						v := constant.StringVal(arg.Value)
						for i := 0; i < len(v); i++ {
							if v[i] < 0x20 || v[i] > 0x7e {
								return true
							}
						}
						sites[q] = v
						return true
					})
					return true
				})
			}
		}
		if !main || len(sites) == 0 || !c.literalNumericProfile() {
			return
		}
		for _, file := range p.Files {
			unproved := false
			ast.Inspect(file, func(n ast.Node) bool {
				if q, ok := n.(*ast.CallExpr); ok && e.recoverBuiltin(q, "panic", 1) {
					_, printable := sites[q]
					_, numeric := c.terminalIntegerPanicSites[q]
					// ast.Inspect still visits siblings after a false return.
					unproved = unproved || (!printable && !numeric && c.terminalTextPanicSites[q] == nil)
				}
				return !unproved
			})
			if unproved {
				return
			}
		}
		c.immediateScalarStringPanics = sites
	}
}

func (e Emitter) immediateScalarStringPanic(n *ast.CallExpr) string {
	v, ok := e.c.immediateScalarStringPanics[n]
	if !ok {
		return ""
	}
	if !e.production() || e.example || e.genericName != "" {
		e.reject(n, "immediate scalar closure panic requires an ordinary production command site")
	}
	e.c.usesTerminalTextPanic = true
	return "crate::go_terminal_text_panic::raise(" + rustByteLiteral(v) + ")"
}
