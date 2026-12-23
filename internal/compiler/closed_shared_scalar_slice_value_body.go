package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type sharedValueKind uint8

const (
	sharedValueNone sharedValueKind = iota
	sharedValueInt
	sharedValueBool
	sharedValueItem
	sharedValueSlice
	sharedValueOwner
	sharedValueString
)

type sharedValueExpr struct {
	code string
	kind sharedValueKind
}

type preparedSharedValueSliceBody struct {
	code        string
	panicsText  bool
	builderText bool
	builderByte bool
}

type preparedSharedValueSliceHelper struct {
	symbol string
	body   preparedSharedValueSliceBody
}

type sharedValueLeaf struct {
	e      Emitter
	row    *concreteSharedScalarSliceValue
	formal *types.TypeParam
	recv   *types.Var
	locals map[*types.Var]sharedValueKind
	result sharedValueKind
	symbol string
	ready       map[*types.Func]preparedSharedValueSliceBody
	helpers     map[*types.Func]preparedSharedValueSliceHelper
	smallMake   *ast.CallExpr
	builder     *types.Var
	prints      map[*ast.ExprStmt]localBuilderFormat
	panic       bool
	builderText bool
	builderByte bool
}

func (b *sharedValueLeaf) kind(t types.Type) sharedValueKind {
	switch {
	case t == nil:
	case types.Identical(t, b.formal):
		return sharedValueItem
	case types.Identical(types.Default(t), types.Typ[types.Int]):
		return sharedValueInt
	case types.Identical(types.Default(t), types.Typ[types.Bool]):
		return sharedValueBool
	case types.Identical(types.Default(t), types.Typ[types.String]):
		return sharedValueString
	default:
		if s, ok := t.(*types.Slice); ok && types.Identical(s.Elem(), b.formal) {
			return sharedValueSlice
		}
		if n, ok := t.(*types.Named); ok && n.Origin() == b.row.named.Origin() &&
			n.TypeArgs().Len() == 1 && types.Identical(n.TypeArgs().At(0), b.formal) {
			return sharedValueOwner
		}
	}
	return sharedValueNone
}

func (b *sharedValueLeaf) rust(k sharedValueKind) string {
	elem := "i64"
	if b.row.element.Kind() == types.Uint8 {
		elem = "u8"
	}
	switch k {
	case sharedValueInt:
		return "i64"
	case sharedValueBool:
		return "bool"
	case sharedValueItem:
		return elem
	case sharedValueSlice:
		return "crate::go_slice::Slice<" + elem + ">"
	case sharedValueOwner:
		return b.symbol
	case sharedValueString:
		return "crate::go_string::Str"
	}
	return ""
}

func (b *sharedValueLeaf) local(raw ast.Expr) *types.Var {
	id, _ := ast.Unparen(raw).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := b.e.p.Info.Uses[id].(*types.Var)
	return v
}

func (b *sharedValueLeaf) field(n *ast.SelectorExpr) string {
	s := b.e.p.Info.Selections[n]
	if b.recv == nil || b.local(n.X) != b.recv || s == nil || s.Kind() != types.FieldVal || s.Indirect() ||
		len(s.Index()) != 1 || !types.Identical(s.Recv(), b.recv.Type()) {
		return ""
	}
	v, ok := s.Obj().(*types.Var)
	i := s.Index()[0]
	if !ok || i < 0 || i >= b.row.record.NumFields() {
		return ""
	}
	f := b.row.record.Field(i)
	if v.Origin() != f.Origin() || (i == b.row.sliceSlot && b.kind(s.Type()) != sharedValueSlice) ||
		(i != b.row.sliceSlot && b.kind(s.Type()) != sharedValueInt) {
		return ""
	}
	code := name(b.recv.Name()) + "." + name(f.Name())
	if i == b.row.sliceSlot {
		code += ".clone()"
	}
	return code
}

func (b *sharedValueLeaf) index(x *ast.IndexExpr) (seq, idx string) {
	s, i := b.expr(x.X), b.expr(x.Index)
	if s.kind != sharedValueSlice || i.kind != sharedValueInt || b.kind(b.e.p.Info.TypeOf(x)) != sharedValueItem {
		return "", ""
	}
	return s.code, i.code
}

func (b *sharedValueLeaf) expr(raw ast.Expr) sharedValueExpr {
	n := ast.Unparen(raw)
	info := b.e.p.Info
	k := b.kind(info.TypeOf(n))
	if k == sharedValueNone {
		return sharedValueExpr{}
	}
	if tv := info.Types[n]; tv.Value != nil {
		if k == sharedValueInt && tv.Value.Kind() == constant.Int {
			if v, ok := constant.Int64Val(tv.Value); ok {
				return sharedValueExpr{fmt.Sprintf("%di64", v), k}
			}
		}
		if k == sharedValueBool && tv.Value.Kind() == constant.Bool {
			return sharedValueExpr{tv.Value.ExactString(), k}
		}
		return sharedValueExpr{}
	}
	var code string
	switch x := n.(type) {
	case *ast.Ident:
		if v := b.local(x); v != nil && b.locals[v] == k {
			code = name(v.Name())
			if k == sharedValueSlice || k == sharedValueString {
				code += ".clone()"
			}
		}
	case *ast.SelectorExpr:
		code = b.field(x)
	case *ast.BinaryExpr:
		left, right := b.expr(x.X), b.expr(x.Y)
		if left.kind == sharedValueNone || left.kind != right.kind {
			break
		}
		l, r := left.code, right.code
		switch x.Op {
		case token.ADD, token.SUB, token.MUL:
			if k == sharedValueInt && left.kind == sharedValueInt {
				h := map[token.Token]string{token.ADD: "wrapping_add", token.SUB: "wrapping_sub", token.MUL: "wrapping_mul"}[x.Op]
				if strings.HasPrefix(l, "-") {
					l = "(" + l + ")"
				}
				code = l + "." + h + "(" + r + ")"
			}
		case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
			if k == sharedValueBool && left.kind == sharedValueInt {
				code = "(" + l + " " + x.Op.String() + " " + r + ")"
			}
		case token.LAND, token.LOR:
			if k == sharedValueBool && left.kind == sharedValueBool {
				code = "(" + l + " " + x.Op.String() + " " + r + ")"
			}
		}
	case *ast.IndexExpr:
		if seq, idx := b.index(x); seq != "" {
			code = seq + ".get(" + idx + " as usize)"
		}
	case *ast.SliceExpr:
		seq := b.expr(x.X)
		if seq.kind != sharedValueSlice || x.Slice3 || x.Max != nil || k != sharedValueSlice {
			break
		}
		var ends []string
		for _, bound := range []ast.Expr{x.Low, x.High} {
			if bound == nil {
				ends = append(ends, "None")
			} else if n := b.expr(bound); n.kind == sharedValueInt {
				ends = append(ends, "Some(" + n.code + " as usize)")
			}
		}
		if len(ends) == 2 {
			code = seq.code + ".view(" + strings.Join(ends, ", ") + ", None)"
		}
	case *ast.CallExpr:
		if k == sharedValueString && b.builderMethod(x, "String") {
			b.builderText = true
			code = name(b.builder.Name()) + ".string()"
		}
		if code == "" {
			code = b.sliceBuiltin(x, k)
		}
		if code == "" {
			code = b.readyCall(x, k)
		}
	case *ast.CompositeLit:
		if k == sharedValueOwner {
			code = b.recordLiteral(x)
		}
	}
	if code != "" {
		return sharedValueExpr{code, k}
	}
	return sharedValueExpr{}
}

func (b *sharedValueLeaf) builtin(n *ast.CallExpr, id string, count int) bool {
	fn, ok := ast.Unparen(n.Fun).(*ast.Ident)
	return ok && len(n.Args) == count && !n.Ellipsis.IsValid() &&
		b.e.p.Info.Uses[fn] == types.Universe.Lookup(id)
}

func (b *sharedValueLeaf) sliceBuiltin(call *ast.CallExpr, kind sharedValueKind) string {
	if kind == sharedValueInt && b.builtin(call, "len", 1) {
		if v := b.expr(call.Args[0]); v.kind == sharedValueSlice {
			return v.code + ".len()"
		}
	}
	if kind == sharedValueSlice && b.builtin(call, "make", 2) &&
		b.kind(b.e.p.Info.TypeOf(call.Args[0])) == sharedValueSlice {
		// Copy uses a length from a live header. A constructor can mark
		// its one original size expression with a separate all-call proof.
		n, _ := ast.Unparen(call.Args[1]).(*ast.CallExpr)
		if call == b.smallMake || n != nil && b.builtin(n, "len", 1) {
			if v := b.expr(call.Args[1]); v.kind == sharedValueInt {
				return "<" + b.rust(kind) + ">::make(" + v.code + " as usize, None)"
			}
		}
	}
	return ""
}

func (b *sharedValueLeaf) recordLiteral(x *ast.CompositeLit) string {
	if len(x.Elts) != b.row.record.NumFields() || b.kind(b.e.p.Info.TypeOf(x)) != sharedValueOwner {
		return ""
	}
	seen := map[*types.Var]bool{}
	var fields []string
	var prefix strings.Builder
	prefix.WriteString("{ ")
	for i, item := range x.Elts {
		pair, ok := item.(*ast.KeyValueExpr)
		if !ok {
			return ""
		}
		id, ok := pair.Key.(*ast.Ident)
		if !ok {
			return ""
		}
		f, ok := b.e.p.Info.Uses[id].(*types.Var)
		if !ok || !f.IsField() || seen[f.Origin()] {
			return ""
		}
		ord := -1
		for ord0 := range b.row.record.NumFields() {
			if f.Origin() == b.row.record.Field(ord0).Origin() {
				ord = ord0
				break
			}
		}
		v := b.expr(pair.Value)
		if ord < 0 || ord == b.row.sliceSlot && v.kind != sharedValueSlice ||
			ord != b.row.sliceSlot && v.kind != sharedValueInt {
			return ""
		}
		seen[f.Origin()] = true
		ref := fmt.Sprintf("_g_field_%d", i)
		fmt.Fprintf(&prefix, "let %s = %s; ", ref, v.code)
		fields = append(fields, name(f.Name())+": "+ref)
	}
	return prefix.String() + b.symbol + " { " + strings.Join(fields, ", ") + " } }"
}

// Calls can only target already-proved same-value leaves. The first pass
// supplies no ready callees; the second admits forwarding without a cycle.
func (b *sharedValueLeaf) readyCall(n *ast.CallExpr, result sharedValueKind) string {
	pick, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || b.recv == nil || n.Ellipsis.IsValid() || b.local(pick.X) != b.recv {
		return ""
	}
	s := b.e.p.Info.Selections[pick]
	if s == nil || s.Kind() != types.MethodVal || s.Indirect() || len(s.Index()) != 1 ||
		!types.Identical(s.Recv(), b.recv.Type()) {
		return ""
	}
	f, ok := s.Obj().(*types.Func)
	if !ok || f.Pkg() != b.e.p.Type {
		return ""
	}
	method := b.ready[f.Origin()]
	sig, ok := s.Type().(*types.Signature)
	if method.code == "" || !ok || sig.Variadic() || sig.Params().Len() != len(n.Args) ||
		result == sharedValueNone && sig.Results().Len() != 0 ||
		result != sharedValueNone && (sig.Results().Len() != 1 || b.kind(sig.Results().At(0).Type()) != result) {
		return ""
	}
	var before strings.Builder
	fmt.Fprintf(&before, "{ let _g_self_snapshot = %s.clone(); ", name(b.recv.Name()))
	args := []string{"_g_self_snapshot"}
	for i, x := range n.Args {
		v := b.expr(x)
		if v.kind == sharedValueNone || v.kind != b.kind(sig.Params().At(i).Type()) {
			return ""
		}
		id := fmt.Sprintf("_g_method_arg_%d", i)
		fmt.Fprintf(&before, "let %s = %s; ", id, v.code)
		args = append(args, id)
	}
	b.panic = b.panic || method.panicsText
	b.builderText = b.builderText || method.builderText
	b.builderByte = b.builderByte || method.builderByte
	return before.String() + b.symbol + "::" + name(f.Name()) + "(" + strings.Join(args, ", ") + ") }"
}

func (b *sharedValueLeaf) helperCall(n *ast.CallExpr) string {
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || n.Ellipsis.IsValid() || len(n.Args) != 2 {
		return ""
	}
	fn, _ := b.e.p.Info.Uses[id].(*types.Func)
	if fn == nil {
		return ""
	}
	helper := b.helpers[fn.Origin()]
	instance, ok := b.e.p.Info.Instances[id]
	if helper.symbol == "" || !ok || instance.TypeArgs.Len() != 1 ||
		!types.Identical(instance.TypeArgs.At(0), b.formal) {
		return ""
	}
	sig, ok := instance.Type.(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 0 ||
		b.kind(sig.Params().At(0).Type()) != sharedValueSlice || b.kind(sig.Params().At(1).Type()) != sharedValueItem {
		return ""
	}
	slice, item := b.expr(n.Args[0]), b.expr(n.Args[1])
	if slice.kind != sharedValueSlice || item.kind != sharedValueItem {
		return ""
	}
	b.panic = b.panic || helper.body.panicsText
	return "{ let _g_fill_view = " + slice.code + "; let _g_fill_item = " + item.code +
		"; " + helper.symbol + "(_g_fill_view, _g_fill_item); }\n"
}

func (b *sharedValueLeaf) checkedFormatPanic(s *ast.ExprStmt) string {
	if !b.e.c.standardFmtErrors || b.e.p.rebuiltFmt != nil {
		return ""
	}
	call, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return ""
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || b.e.p.Info.Uses[id] != types.Universe.Lookup("panic") {
		return ""
	}
	format, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || format.Ellipsis.IsValid() || len(format.Args) < 2 {
		return ""
	}
	f := b.e.c.standardImportedFunc(b.e.p, format)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Sprintf" || f.Pkg().Scope().Lookup("Sprintf") != f {
		return ""
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return ""
	}
	tv := b.e.p.Info.Types[ast.Unparen(format.Args[0])]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return ""
	}
	text := constant.StringVal(tv.Value)
	lit := strings.Split(text, "%d")
	if len(text) > 4096 || len(lit) != len(format.Args) {
		return ""
	}
	var code strings.Builder
	code.WriteString("{ ")
	parts := []string{rustByteLiteral(lit[0])}
	if strings.Contains(lit[0], "%") {
		return ""
	}
	for i, operand := range format.Args[1:] {
		v := b.expr(operand)
		if v.kind != sharedValueInt || strings.Contains(lit[i+1], "%") {
			return ""
		}
		id := fmt.Sprintf("_g_dimension_%d", i)
		fmt.Fprintf(&code, "let %s = crate::go_string::display(%s); ", id, v.code)
		parts = append(parts, id+".bytes()", rustByteLiteral(lit[i+1]))
	}
	fmt.Fprintf(&code, "let _g_parts: [&[u8]; %d] = [%s]; ", len(parts), strings.Join(parts, ", "))
	code.WriteString("crate::go_typed_panic::panic_builtin_str(crate::go_string::Str::new(&_g_parts.concat())); }\n")
	b.panic = true
	return code.String()
}

func (b *sharedValueLeaf) builderMethod(n *ast.CallExpr, method string) bool {
	fn, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || b.builder == nil || b.local(fn.X) != b.builder || fn.Sel.Name != method || n.Ellipsis.IsValid() {
		return false
	}
	pick := b.e.p.Info.Selections[fn]
	return pick != nil && pick.Kind() == types.MethodVal && len(pick.Index()) == 1 &&
		pick.Obj().Pkg() != nil && pick.Obj().Pkg().Path() == "strings" && types.Identical(pick.Recv(), b.builder.Type())
}

func (b *sharedValueLeaf) renderBuilder(s *ast.ExprStmt) string {
	call, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok {
		return ""
	}
	if p, ok := b.prints[s]; ok && p.owner == b.builder && p.typ == b.row.element &&
		p.left == "" && p.right == "" && stockLocalBuilderFprint(b.e.c.standardImportedFunc(b.e.p, call)) {
		if value := b.expr(p.value); value.kind == sharedValueItem {
			b.builderText = true
			return "{ let _g_builder_scalar = " + value.code + "; let _ = " + name(b.builder.Name()) +
				".write_string(crate::go_string::display(_g_builder_scalar)); }\n"
		}
	}
	if len(call.Args) == 1 && b.builderMethod(call, "WriteByte") {
		v := b.e.p.Info.Types[ast.Unparen(call.Args[0])].Value
		if v != nil && v.Kind() == constant.Int {
			if n, exact := constant.Uint64Val(v); exact && n <= 255 {
				b.builderByte = true
				return fmt.Sprintf("let _ = %s.write_byte(%du8);\n", name(b.builder.Name()), n)
			}
		}
	}
	return ""
}

func sharedValueCondition(code string) string {
	if strings.HasPrefix(code, "(") && strings.HasSuffix(code, ")") {
		return code[1 : len(code)-1]
	}
	return code
}

func (b *sharedValueLeaf) countedLoop(n *ast.ForStmt) string {
	init, ok := n.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 || n.Cond == nil {
		return ""
	}
	id, ok := init.Lhs[0].(*ast.Ident)
	first := b.expr(init.Rhs[0])
	if !ok || id.Name == "_" || first.kind != sharedValueInt {
		return ""
	}
	v, ok := b.e.p.Info.Defs[id].(*types.Var)
	if !ok || b.kind(v.Type()) != sharedValueInt {
		return ""
	}
	b.locals[v] = sharedValueInt
	defer delete(b.locals, v)
	stride := ""
	switch post := n.Post.(type) {
	case *ast.IncDecStmt:
		if post.Tok == token.INC && b.local(post.X) == v {
			stride = "1i64"
		}
	case *ast.AssignStmt:
		if post.Tok == token.ADD_ASSIGN && len(post.Lhs) == 1 && len(post.Rhs) == 1 && b.local(post.Lhs[0]) == v {
			if n := b.expr(post.Rhs[0]); n.kind == sharedValueInt {
				stride = n.code
			}
		}
	}
	if stride == "" {
		return ""
	}
	c := b.expr(n.Cond)
	seq, ok := b.block(n.Body)
	if c.kind != sharedValueBool || !ok {
		return ""
	}
	i := name(v.Name())
	return "{ let mut " + i + " = " + first.code + "; while " + sharedValueCondition(c.code) +
		" {\n{\n" + seq + "}\n" + i + " = " + i + ".wrapping_add(" + stride + ");\n}\n}\n"
}

func (b *sharedValueLeaf) stmt(n ast.Stmt) string {
	switch s := n.(type) {
	case *ast.ReturnStmt:
		if b.result == sharedValueNone && len(s.Results) == 0 {
			return "return;\n"
		}
		if b.result != sharedValueNone && len(s.Results) == 1 {
			if v := b.expr(s.Results[0]); v.kind == b.result {
				return "return " + v.code + ";\n"
			}
		}
	case *ast.DeclStmt:
		g, ok := s.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
			break
		}
		v, ok := g.Specs[0].(*ast.ValueSpec)
		if ok && b.builder != nil && len(v.Names) == 1 && len(v.Values) == 0 &&
			b.e.p.Info.Defs[v.Names[0]] == b.builder {
			return "let " + name(b.builder.Name()) + " = crate::go_io::StringBuilder::new();\n"
		}
	case *ast.ForStmt:
		return b.countedLoop(s)
	case *ast.ExprStmt:
		if code := b.renderBuilder(s); code != "" {
			return code
		}
		if call, ok := ast.Unparen(s.X).(*ast.CallExpr); ok {
			if b.builtin(call, "copy", 2) {
				dst, src := b.expr(call.Args[0]), b.expr(call.Args[1])
				if dst.kind == sharedValueSlice && src.kind == sharedValueSlice {
					return "{ let _g_copy_destination = " + dst.code + "; let _g_copy_source = " + src.code +
						"; let _ = _g_copy_destination.copy_from(_g_copy_source); }\n"
				}
			}
			if v := b.readyCall(call, sharedValueNone); v != "" {
				return v + ";\n"
			}
			if v := b.helperCall(call); v != "" {
				return v
			}
		}
		return b.checkedFormatPanic(s)
	case *ast.IfStmt:
		if s.Init == nil && s.Else == nil {
			c := b.expr(s.Cond)
			if c.kind == sharedValueBool {
				if body, ok := b.block(s.Body); ok {
					return "if " + sharedValueCondition(c.code) + " {\n" + body + "}\n"
				}
			}
		}
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			id, _ := s.Lhs[0].(*ast.Ident)
			value := b.expr(s.Rhs[0])
			if id != nil && id.Name != "_" && value.kind == sharedValueSlice {
				v, _ := b.e.p.Info.Defs[id].(*types.Var)
				if v != nil && b.kind(v.Type()) == value.kind {
					b.locals[v] = sharedValueSlice
					return "let " + name(v.Name()) + " = " + value.code + ";\n"
				}
			}
		}
		if s.Tok != token.ASSIGN || len(s.Lhs) != len(s.Rhs) {
			break
		}
		if len(s.Lhs) == 1 {
			at, _ := ast.Unparen(s.Lhs[0]).(*ast.IndexExpr)
			value := b.expr(s.Rhs[0])
			if at != nil && value.kind == sharedValueItem {
				if seq, idx := b.index(at); seq != "" {
					return "{ let _g_destination = " + seq + "; let _g_index = " + idx +
						"; let _g_item = " + value.code + "; _g_destination.set(_g_index as usize, _g_item); }\n"
				}
			}
		}
		if len(s.Lhs) == 2 {
			a, z := b.local(s.Lhs[0]), b.local(s.Lhs[1])
			u, v := b.expr(s.Rhs[0]), b.expr(s.Rhs[1])
			if a != nil && z != nil && a != z && b.locals[a] == sharedValueInt && b.locals[z] == sharedValueInt &&
				u.kind == sharedValueInt && v.kind == sharedValueInt {
				return "{ let _g_first = " + u.code + "; let _g_second = " + v.code +
					"; " + name(a.Name()) + " = _g_first; " + name(z.Name()) + " = _g_second; }\n"
			}
		}
	}
	return ""
}

func (b *sharedValueLeaf) block(n *ast.BlockStmt) (string, bool) {
	var body strings.Builder
	for _, s := range n.List {
		stmt := b.stmt(s)
		if stmt == "" {
			return "", false
		}
		body.WriteString(stmt)
	}
	return body.String(), true
}

// These bodies use a dedicated renderer after a typed shape proof. Check
// the same operand groups as ordinary emission before installing that
// body. Statement staging omits the final destination bounds check,
// which still occurs in the store phase after RHS evaluation.
func (e Emitter) preparedSharedSliceOrder(body *ast.BlockStmt) bool {
	memo := map[ast.Expr]operandOrder{}
	order := true
	check := func(group []ast.Expr) {
		if order && len(group) > 1 && e.immediateSiblingTrap(group, memo) != nil {
			order = false
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if !order {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			var operands []ast.Expr
			for _, lhs := range x.Lhs {
				if dst, ok := ast.Unparen(lhs).(*ast.IndexExpr); ok {
					operands = append(operands, dst.X, dst.Index)
				}
			}
			check(append(operands, x.Rhs...))
		case ast.Expr:
			e.walkSiblingTrapGroups([]ast.Expr{x}, nil, check)
			return false
		}
		return order
	})
	return order
}

// Render a whole original leaf body or no code. A selected caller must still
// own the layout and install the slice/optional string panic runtime. This
// helper does not register a method, claim the whole type, or admit recover.
func (e Emitter) prepareSharedValueSliceLeaf(row *concreteSharedScalarSliceValue, n *ast.FuncDecl, symbol string,
	ready map[*types.Func]preparedSharedValueSliceBody, helpers map[*types.Func]preparedSharedValueSliceHelper,
) preparedSharedValueSliceBody {
	if e.c == nil || e.p == nil || e.p.Info == nil || row == nil || n == nil || n.Body == nil ||
		symbol == "" || n.Name.Name == "_" {
		return preparedSharedValueSliceBody{}
	}
	f, ok := e.p.Info.Defs[n.Name].(*types.Func)
	if !ok || f.Pkg() != e.p.Type || f.Pkg() != row.named.Obj().Pkg() {
		return preparedSharedValueSliceBody{}
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || sig.Variadic() || sig.RecvTypeParams().Len() != 1 || sig.Results().Len() > 1 {
		return preparedSharedValueSliceBody{}
	}
	recv := sig.Recv()
	t, _ := recv.Type().(*types.Named)
	formal := sig.RecvTypeParams().At(0)
	if t == nil || recv.Name() == "" || recv.Name() == "_" || t.Origin() != row.named.Origin() ||
		t.TypeArgs().Len() != 1 || !types.Identical(t.TypeArgs().At(0), formal) {
		return preparedSharedValueSliceBody{}
	}
	body := &sharedValueLeaf{e: e, row: row, formal: formal, recv: recv, symbol: symbol,
		ready: ready, helpers: helpers, locals: map[*types.Var]sharedValueKind{}}
	// This local plan does not install global sites for another
	// instantiation of the same callable original source leaf.
	concrete := e
	concrete.genericActual = map[*types.TypeParam]types.Type{formal: row.element}
	body.prints = concrete.prepareConcreteLocalBuilderFormats(n)
	for _, site := range body.prints {
		if body.builder != nil && body.builder != site.owner {
			return preparedSharedValueSliceBody{}
		}
		body.builder = site.owner
	}
	args := []string{"mut " + name(recv.Name()) + ": Self"}
	for i := range sig.Params().Len() {
		v := sig.Params().At(i)
		k := body.kind(v.Type())
		if v.Name() == "" || v.Name() == "_" || k == sharedValueNone || k == sharedValueOwner {
			return preparedSharedValueSliceBody{}
		}
		body.locals[v] = k
		args = append(args, "mut "+name(v.Name())+": "+body.rust(k))
	}
	ret := ""
	if sig.Results().Len() == 1 {
		out := sig.Results().At(0)
		if out.Name() != "" || len(n.Body.List) == 0 {
			return preparedSharedValueSliceBody{}
		}
		if _, lastReturn := n.Body.List[len(n.Body.List)-1].(*ast.ReturnStmt); !lastReturn {
			return preparedSharedValueSliceBody{}
		}
		body.result = body.kind(out.Type())
		if body.result == sharedValueNone {
			return preparedSharedValueSliceBody{}
		}
		ret = " -> " + body.rust(body.result)
	}
	rust, ok := body.block(n.Body)
	if !ok || !concrete.preparedSharedSliceOrder(n.Body) {
		return preparedSharedValueSliceBody{}
	}
	vis := "pub"
	if !f.Exported() {
		vis = "pub(crate)"
	}
	code := "impl " + symbol + " {\n#[allow(unused_mut)]\n" + vis + " fn " + name(f.Name()) + "(" +
		strings.Join(args, ", ") + ")" + ret + " {\n" + rust + "}\n}\n"
	return preparedSharedValueSliceBody{code: code, panicsText: body.panic,
		builderText: body.builderText, builderByte: body.builderByte}
}

// Helpers use the same live Slice ABI. They get no callable providers of
// their own, so a recursive helper cannot be smuggled in by a call with the
// expected name or signature.
func (e Emitter) prepareSharedValueSliceHelpers(row *concreteSharedScalarSliceValue, symbol string) map[*types.Func]preparedSharedValueSliceHelper {
	helpers := map[*types.Func]preparedSharedValueSliceHelper{}
	if e.c == nil || e.p == nil || e.p.Info == nil || row == nil || symbol == "" {
		return helpers
	}
	for _, file := range e.p.Files {
		for _, item := range file.Decls {
			n, ok := item.(*ast.FuncDecl)
			if !ok || n.Recv != nil || n.Body == nil || n.Name.IsExported() || n.Name.Name == "_" {
				continue
			}
			f, ok := e.p.Info.Defs[n.Name].(*types.Func)
			if !ok || f.Pkg() != e.p.Type {
				continue
			}
			sig := f.Type().(*types.Signature)
			if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 || sig.Params().Len() != 2 || sig.Results().Len() != 0 {
				continue
			}
			formal := sig.TypeParams().At(0)
			if !unconstrainedParam(formal) {
				continue
			}
			b := &sharedValueLeaf{e: e, row: row, formal: formal, symbol: symbol, locals: map[*types.Var]sharedValueKind{}}
			left, cell := sig.Params().At(0), sig.Params().At(1)
			if left.Name() == "" || left.Name() == "_" || cell.Name() == "" || cell.Name() == "_" ||
				b.kind(left.Type()) != sharedValueSlice || b.kind(cell.Type()) != sharedValueItem {
				continue
			}
			b.locals[left], b.locals[cell] = sharedValueSlice, sharedValueItem
			rust, ok := b.block(n.Body)
			if !ok || !e.preparedSharedSliceOrder(n.Body) {
				continue
			}
			s := "__rg_shared_value_" + name(f.Name()) + "_" + symbol
			code := fmt.Sprintf("#[allow(non_snake_case, unused_mut)]\npub(crate) fn %s(mut %s: %s, mut %s: %s) {\n%s}\n",
				s, name(left.Name()), b.rust(sharedValueSlice), name(cell.Name()), b.rust(sharedValueItem), rust)
			helpers[f.Origin()] = preparedSharedValueSliceHelper{symbol: s,
				body: preparedSharedValueSliceBody{code: code, panicsText: b.panic}}
		}
	}
	return helpers
}

// Returns only complete individual source bodies after a bounded preparation;
// the caller may not install a public type from this partial map. Omitted
// methods, construction and all instantiated caller uses still need proof.
func (e Emitter) prepareSharedValueSliceBodies(row *concreteSharedScalarSliceValue, symbol string) map[*ast.FuncDecl]preparedSharedValueSliceBody {
	body := map[*ast.FuncDecl]preparedSharedValueSliceBody{}
	known := map[*types.Func]preparedSharedValueSliceBody{}
	if row == nil || e.p == nil || e.p.Info == nil {
		return body
	}
	helpers := e.prepareSharedValueSliceHelpers(row, symbol)
	var missed []*ast.FuncDecl
	for _, file := range e.p.Files {
		for _, item := range file.Decls {
			n, ok := item.(*ast.FuncDecl)
			if !ok || n.Recv == nil {
				continue
			}
			v := e.prepareSharedValueSliceLeaf(row, n, symbol, nil, helpers)
			if v.code == "" {
				missed = append(missed, n)
				continue
			}
			f := e.p.Info.Defs[n.Name].(*types.Func)
			known[f.Origin()], body[n] = v, v
		}
	}
	for _, n := range missed {
		if v := e.prepareSharedValueSliceLeaf(row, n, symbol, known, helpers); v.code != "" {
			body[n] = v
		}
	}
	return body
}
