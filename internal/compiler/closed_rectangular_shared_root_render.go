package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// This renderer consumes only the already prepared finite rectangular test
// and the same checked producer tickets. It is dormant until the selected
// shared-value kernel owns this entire root. It neither selects test roots
// nor grants additional ordinary closure or reflection authority.
type rectangularRootRender struct {
	q *preparedRectangularSharedChecker
	roles rectangularSharedRoles
	plain, filled preparedSharedValueConstructor
	jagged *preparedSharedValueJagged
	record, prefix string
	locals map[*types.Var]bool
}

func (r rectangularRootRender) scope() rectangularRootRender {
	local := make(map[*types.Var]bool, len(r.locals))
	for v := range r.locals {
		local[v] = true
	}
	r.locals = local
	return r
}

func (r rectangularRootRender) variable(x ast.Expr) *types.Var {
	v, _ := r.q.p.Info.ObjectOf(closedPairIdent(x)).(*types.Var)
	if v == nil || !r.locals[v] {
		return nil
	}
	return v
}

func (r rectangularRootRender) validLocal(v *types.Var) bool {
	if v == nil || v.Name() == "_" {
		return false
	}
	t := v.Type()
	switch t {
	case types.Typ[types.Int], types.Typ[types.String], types.Typ[types.Bool]:
		return true
	}
	return types.Identical(t, r.q.row.named) || closedPlainIntPair(t) ||
		types.Identical(t, plainMatrixSeedSlice(1)) || types.Identical(t, plainMatrixSeedSlice(2))
}

func rectangularRootConstant(tv types.TypeAndValue) string {
	if tv.Value == nil || tv.Type == nil {
		return ""
	}
	switch types.Default(tv.Type) {
	case types.Typ[types.Int]:
		if tv.Value.Kind() == constant.Int {
			if n, ok := constant.Int64Val(tv.Value); ok {
				return fmt.Sprintf("%di64", n)
			}
		}
	case types.Typ[types.Bool]:
		if tv.Value.Kind() == constant.Bool {
			return fmt.Sprint(constant.BoolVal(tv.Value))
		}
	case types.Typ[types.String]:
		if tv.Value.Kind() == constant.String {
			return "crate::go_string::Str::new(" + rustByteLiteral(constant.StringVal(tv.Value)) + ")"
		}
	}
	return ""
}

func (r rectangularRootRender) expr(raw ast.Expr) string {
	if raw == nil {
		return ""
	}
	x := ast.Unparen(raw)
	info := r.q.p.Info
	if tv := info.Types[x]; tv.Value != nil {
		return rectangularRootConstant(tv)
	}
	switch n := x.(type) {
	case *ast.Ident:
		v := r.variable(n)
		if !r.validLocal(v) {
			return ""
		}
		s := name(v.Name())
		if v.Type() != types.Typ[types.Int] && v.Type() != types.Typ[types.Bool] {
			s += ".clone()"
		}
		return s
	case *ast.UnaryExpr:
		arg := r.expr(n.X)
		if arg == "" {
			return ""
		}
		if n.Op == token.NOT && info.TypeOf(n.X) == types.Typ[types.Bool] {
			return "!(" + arg + ")"
		}
		if n.Op == token.SUB && types.Default(info.TypeOf(n.X)) == types.Typ[types.Int] {
			return "(" + arg + ").wrapping_neg()"
		}
	case *ast.BinaryExpr:
		a, b := r.expr(n.X), r.expr(n.Y)
		if a == "" || b == "" {
			return ""
		}
		left, right := types.Default(info.TypeOf(n.X)), types.Default(info.TypeOf(n.Y))
		if left != right {
			return ""
		}
		if left == types.Typ[types.Int] {
			if op := map[token.Token]string{token.ADD:"wrapping_add", token.SUB:"wrapping_sub", token.MUL:"wrapping_mul"}[n.Op]; op != "" {
				return "(" + a + ")." + op + "(" + b + ")"
			}
			switch n.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				return "(" + a + " " + n.Op.String() + " " + b + ")"
			}
		}
		if left == types.Typ[types.Bool] || left == types.Typ[types.String] {
			if n.Op == token.EQL || n.Op == token.NEQ {
				return "(" + a + " " + n.Op.String() + " " + b + ")"
			}
			if left == types.Typ[types.Bool] && (n.Op == token.LAND || n.Op == token.LOR) {
				return "(" + a + " " + n.Op.String() + " " + b + ")"
			}
		}
	case *ast.IndexExpr:
		if !r.q.safeRows[n] {
			return ""
		}
		a, b := r.expr(n.X), r.expr(n.Index)
		if a != "" && b != "" {
			return "(" + a + ").get((" + b + ") as usize)"
		}
	case *ast.CallExpr:
		return r.call(n)
	}
	return ""
}

func (r rectangularRootRender) call(n *ast.CallExpr) string {
	if n == nil || n.Ellipsis.IsValid() {
		return ""
	}
	q, p := r.q, r.q.p
	if q.equalities[n] {
		return q.rowEquality(n, r.expr(n.Args[0]), r.expr(n.Args[1]))
	}
	if n == q.pairPrint || n == q.matrixPrint {
		return q.sprint(n, r.expr(n.Args[0]))
	}
	if q.invocations[n] {
		arg := r.expr(n.Args[0])
		if arg != "" && r.locals[q.helper] {
			return "{ let _g_checked_owner = " + arg + "; " + name(q.helper.Name()) + "(_g_checked_owner); }"
		}
		return ""
	}
	if rectangularTestHandleCall(p, n, q.handle, "Helper") != nil && len(n.Args) == 0 {
		return "()"
	}
	if rectangularTestHandleCall(p, n, q.handle, "Errorf") != nil {
		return r.diagnostic(n)
	}

	var target, recv string
	switch {
	case n == q.jagged && correlatedRectangularJagged(p, q.seed, n, r.jagged):
		target = r.prefix + r.jagged.symbol
	case correlatedRectangularFactory(p, q.seed.domain, n, r.plain):
		target = r.prefix + r.plain.symbol
	case correlatedRectangularFactory(p, q.seed.domain, n, r.filled):
		target = r.prefix + r.filled.symbol
	default:
		sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return ""
		}
		v := r.variable(sel.X)
		if v == nil || v != q.formal && v != q.owner {
			return ""
		}
		if v == q.formal {
			f := q.reads[n]
			if f == nil || rectangularDirectMethod(p, n, v, f) == nil {
				return ""
			}
		} else {
			owned := false
			for _, f := range []*types.Func{r.roles.copy, r.roles.set, r.roles.get, r.roles.fill} {
				if rectangularDirectMethod(p, n, v, f) != nil {
					owned = true
				}
			}
			if !owned {
				return ""
			}
		}
		target, recv = r.record + "::" + name(sel.Sel.Name), r.expr(sel.X)
		if recv == "" {
			return ""
		}
	}
	var out strings.Builder
	out.WriteString("{ ")
	var args []string
	if recv != "" {
		out.WriteString("let _g_recv = " + recv + "; ")
		args = append(args, "_g_recv")
	}
	for i, raw := range n.Args {
		arg := r.expr(raw)
		if arg == "" {
			return ""
		}
		slot := fmt.Sprintf("_g_arg%d", i)
		fmt.Fprintf(&out, "let %s = %s; ", slot, arg)
		args = append(args, slot)
	}
	out.WriteString(target+"("+strings.Join(args,", ")+") }")
	return out.String()
}

// Stage all actual operands before building the ordinary test diagnostic.
// Only the three bare formatting forms used by a checked rectangular
// scalar/slice observer are admitted, using existing live slice formatting.
func (r rectangularRootRender) diagnostic(n *ast.CallExpr) string {
	p := r.q.p
	if len(n.Args) < 1 {
		return ""
	}
	tv := p.Info.Types[ast.Unparen(n.Args[0])]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return ""
	}
	f := constant.StringVal(tv.Value)
	var pre, body strings.Builder
	pre.WriteString("{ ")
	for i, arg := range n.Args[1:] {
		code := r.expr(arg)
		if code == "" {
			return ""
		}
		fmt.Fprintf(&pre, "let _g_fmt%d = %s; ", i+1, code)
	}
	body.WriteString("let mut _g_text = Vec::<u8>::new(); ")
	next := 1
	for i:=0; i<len(f); i++ {
		if f[i] != '%' {
			fmt.Fprintf(&body, "_g_text.push(%d); ", f[i])
			continue
		}
		i++
		if i >= len(f) {
			return ""
		}
		if f[i] == '%' {
			body.WriteString("_g_text.push(37); ")
			continue
		}
		if next >= len(n.Args) {
			return ""
		}
		t := p.Info.TypeOf(n.Args[next])
		slot := fmt.Sprintf("_g_fmt%d", next)
		switch {
		case f[i] == 'd' && types.Default(t) == types.Typ[types.Int]:
			fmt.Fprintf(&body, "_g_text.extend_from_slice(%s.to_string().as_bytes()); ", slot)
		case f[i] == 's' && types.Default(t) == types.Typ[types.String]:
			fmt.Fprintf(&body, "_g_text.extend_from_slice(%s.bytes()); ", slot)
		case f[i] == 'v' && types.Identical(t, plainMatrixSeedSlice(1)) && r.q.diagnostics[n]:
			fmt.Fprintf(&body, "crate::go_slice::append_print_ints(&mut _g_text, &%s); ", slot)
		default:
			return ""
		}
		next++
	}
	if next != len(n.Args) {
		return ""
	}
	body.WriteString("_g_child.set(true); eprintln!(\"{}\", String::from_utf8_lossy(&_g_text)); }")
	return pre.String()+body.String()
}

func (r rectangularRootRender) sequence(stmts []ast.Stmt) (string, bool) {
	var out strings.Builder
	for _, s := range stmts {
		code, ok := r.statement(s)
		if !ok {
			return "", false
		}
		out.WriteString(code)
	}
	return out.String(), true
}

func (r rectangularRootRender) statement(s ast.Stmt) (string, bool) {
	q, p := r.q, r.q.p
	switch n := s.(type) {
	case *ast.ExprStmt:
		call := rectangularExprCall(n)
		if call == nil {
			return "", false
		}
		code := r.call(call)
		return code+";\n", code != ""
	case *ast.AssignStmt:
		if n == q.checkBind {
			if r.locals[q.helper] || r.locals[q.formal] {
				return "", false
			}
			child := r.scope()
			child.locals[q.formal] = true
			body, ok := child.sequence(q.check.Body.List)
			if !ok {
				return "", false
			}
			r.locals[q.helper] = true
			return "let mut "+name(q.helper.Name())+" = |"+name(q.formal.Name())+": "+r.record+"| {\n"+body+"};\n", true
		}
		if n.Tok != token.DEFINE && n.Tok != token.ASSIGN || len(n.Lhs) != len(n.Rhs) || len(n.Lhs) == 0 || len(n.Lhs) > 2 {
			return "", false
		}
		names, rhs := make([]string,len(n.Lhs)), make([]string,len(n.Rhs))
		var defs []*types.Var
		for i, value := range n.Rhs {
			rhs[i] = r.expr(value)
			id := closedPairIdent(n.Lhs[i])
			if id == nil || rhs[i] == "" {
				return "", false
			}
			if n.Tok == token.DEFINE {
				v, _ := p.Info.Defs[id].(*types.Var)
				if !r.validLocal(v) || r.locals[v] {
					return "", false
				}
				defs = append(defs,v)
				names[i] = "mut "+name(v.Name())
			} else {
				v := r.variable(id)
				if !r.validLocal(v) || v == q.seed.owner || v == q.seed.domain.width ||
					v == q.seed.domain.height || v == q.formal || v == q.seed.domain.row ||
					v.Type() != types.Typ[types.Int] && v != q.owner {
					return "", false
				}
				names[i] = name(v.Name())
			}
		}
		for _, v := range defs { r.locals[v] = true }
		if len(names) == 2 {
			names = []string{"("+strings.Join(names,", ")+")"}
			rhs = []string{"("+strings.Join(rhs,", ")+")"}
		}
		left := names[0]
		if n.Tok == token.DEFINE { left = "let "+left }
		return left+" = "+rhs[0]+";\n", true
	case *ast.RangeStmt:
		if n.Tok != token.DEFINE || n.Body == nil ||
			listIdent(p.Info,n.X) != q.seed.owner && !q.safeRows[rectangularIndex(n.X)] {
			return "",false
		}
		header := r.expr(n.X)
		if header == "" {
			return "",false
		}
		k,_ := p.Info.Defs[closedPairIdent(n.Key)].(*types.Var)
		if k == nil || k.Type() != types.Typ[types.Int] || k.Name()=="_" || r.locals[k] {
			return "",false
		}
		child := r.scope()
		child.locals[k] = true
		// Each considered row element has a fresh ordinary Go range
		// binding. The outer row index is proved immutable separately,
		// but admitted inner key/value locals can be assigned in their
		// body without changing the iterator or its captured row header.
		mutable := ""
		if q.safeRows[rectangularIndex(n.X)] {
			mutable = "mut "
		}
		binding := ""
		if n.Value != nil {
			v,_ := p.Info.Defs[closedPairIdent(n.Value)].(*types.Var)
			if !child.validLocal(v) || child.locals[v] {
				return "",false
			}
			sl, _ := p.Info.TypeOf(n.X).(*types.Slice)
			if sl == nil || !types.Identical(sl.Elem(),v.Type()) {
				return "",false
			}
			child.locals[v]=true
			binding = "let "+mutable+name(v.Name())+" = _g_range.get("+name(k.Name())+" as usize);\n"
		}
		body,ok := child.sequence(n.Body.List)
		if !ok {return "",false}
		return "{ let _g_range = "+header+"; let _g_range_end = _g_range.len(); for "+mutable+name(k.Name())+" in 0.._g_range_end {\n"+binding+body+"}\n}\n",true
	case *ast.IfStmt:
		if n.Else != nil || n.Body == nil || types.Default(p.Info.TypeOf(n.Cond)) != types.Typ[types.Bool] {
			return "",false
		}
		child:=r.scope()
		start:=""
		if n.Init != nil {
			var okay bool
			start,okay=child.statement(n.Init)
			if !okay {return "",false}
		}
		cond:=child.expr(n.Cond)
		body,ok:=child.sequence(n.Body.List)
		if cond==""||!ok {return "",false}
		return "{\n"+start+"if "+cond+" {\n"+body+"}\n}\n",true
	}
	return "",false
}

func rectangularIndex(raw ast.Expr) *ast.IndexExpr {
	x,_ := ast.Unparen(raw).(*ast.IndexExpr)
	return x
}

// Both index reads must observe the prior range row before any short-declared
// names become visible. In particular a dimension may shadow the row spelling.
func rectangularDimensionBindings(row, width, height *types.Var) string {
	r := name(row.Name())
	return "let ("+name(width.Name())+", "+name(height.Name())+") = ("+r+"[0], "+r+"[1]);\n"
}

// Emit from the actual finite table and original child statements, not
// expected fixtures. A caller must activate existing go_subtest, go_slice
// plain int/ragged printing, Go string and original producer modules.
func renderPreparedRectangularRoot(q *preparedRectangularSharedChecker, root *ast.FuncDecl,
	plain, filled preparedSharedValueConstructor, jagged *preparedSharedValueJagged,
	roles rectangularSharedRoles, bodies map[*ast.FuncDecl]preparedSharedValueSliceBody, symbol string) string {
	if q==nil||root==nil||root.Body==nil||len(root.Body.List)!=1||q.seed==nil||q.seed.domain==nil||
		root.Body.List[0]!=q.seed.domain.outer||!rectangularPreparedRoles(q.p,q.row,roles,bodies)||
		symbol==""||plain.row!=q.row||filled.row!=q.row||jagged==nil||jagged.row!=q.row {
		return ""
	}
	for _, want := range []*types.Func{roles.row,roles.span,roles.get,roles.stringer,roles.copy,roles.set,roles.fill} {
		exact := false
		for decl, body := range bodies {
			f, _ := q.p.Info.Defs[decl.Name].(*types.Func)
			if f != nil && f.Origin() == want.Origin() && strings.HasPrefix(body.code, "impl "+symbol+" {\n") {
				exact = true
			}
		}
		if !exact { return "" }
	}
	d:=q.seed.domain
	prefix:="crate::"+packageName(q.p.ImportPath)+"::"
	r:=rectangularRootRender{q:q,roles:roles,plain:plain,filled:filled,jagged:jagged,
		prefix:prefix,record:prefix+symbol,locals:map[*types.Var]bool{d.row:true}}
	caseName:=q.sprint(q.pairPrint,name(d.row.Name()))
	if caseName=="" {return ""}
	child:=r.scope()
	child.locals[d.width],child.locals[d.height],child.locals[q.seed.owner]=true,true,true
	suffix,ok:=child.sequence(d.child.Body.List[3:])
	seed:=q.seed.rust()
	if !ok||seed=="" {return ""}
	var table []string
	for _,pair:=range d.pairs {
		table=append(table,fmt.Sprintf("[%di64,%di64]",pair[0],pair[1]))
	}
	return "#[test]\nfn "+name(root.Name.Name)+"() {\nlet mut _g_failed = false;\nfor "+name(d.row.Name())+
		" in ["+strings.Join(table,",")+"] {\nlet _g_case_name = "+caseName+
		"; let _g_ok = crate::go_subtest::run(_g_case_name, |_g_child| {\n"+
		rectangularDimensionBindings(d.row,d.width,d.height)+
		seed+suffix+"}); if !_g_ok { _g_failed = true; }\n}\nassert!(!_g_failed, \"Go test reported one or more errors\");\n}\n"
}
