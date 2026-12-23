package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// FormatInt's entire accepted contract here is signed int64 to ASCII
// decimal. Nonconstant and other bases must not silently use this adapter.
func (e Emitter) formatInt10(n *ast.CallExpr, s *ast.SelectorExpr, pkg *types.Package) string {
	f, ok := e.p.Info.Uses[s.Sel].(*types.Func)
	if !ok || f.Pkg() != pkg || f.Name() != "FormatInt" || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "expected exact standard strconv.FormatInt call")
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		e.reject(n, "unexpected standard strconv.FormatInt signature")
	}
	x := e.p.Info.Types[n.Args[1]].Value
	if x == nil || x.Kind() != constant.Int || x.ExactString() != "10" {
		e.reject(n.Args[1], "strconv.FormatInt requires constant decimal base 10")
	}
	e.checkSiblingTrapOrder(n.Args, "FormatInt arguments mix calls with potentially trapping operands")
	e.c.usesFormatInt10 = true
	return "crate::go_string::format_i64_decimal(" + e.eval(n.Args[0], types.Typ[types.Int64]) + ")"
}

// Only this checked standard unary conversion is transparent to ordering.
// The operand walk still visits every original field, including a possibly
// nil pointer, and all participating subexpressions. No strconv package or
// arbitrary callback is treated as pure.
func (e Emitter) decimalItoaArg(n *ast.CallExpr) ast.Expr {
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || e.genericName != "" {
		return nil
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "strconv" || f != f.Pkg().Scope().Lookup("Itoa") {
		return nil
	}
	sig, ok := f.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	x := n.Args[0]
	v := e.p.Info.Types[x]
	if !types.Identical(v.Type, types.Typ[types.Int]) {
		return nil
	}
	if v.Value != nil && v.Value.Kind() == constant.Int {
		return x
	}
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		local, ok := e.p.Info.ObjectOf(id).(*types.Var)
		if !ok || local.Pkg() != e.p.Type || local.Parent() == nil ||
			local.Parent() == e.p.Type.Scope() || e.slotVar(id) != nil {
			return nil
		}
		return x
	}
	if plan := e.c.closedPackageInit; plan != nil && plan.scalarInitTasks != nil &&
		!plan.stockTestOnly && e.production() && e.closedStartupItoaOperand(x) {
		return x
	}
	return nil
}

// The explicit command profile can format an already representable direct
// field, or len of a direct slice field. No new pointee, escape, or method
// representation is admitted by the formatting adapter.
func (e Emitter) closedStartupItoaOperand(x ast.Expr) bool {
	if e.closedStartupItoaField(x, 1) {
		return true
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	builtin, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if builtin == nil || e.p.Info.Uses[builtin] != types.Universe.Lookup("len") {
		return false
	}
	arg := e.p.Info.TypeOf(call.Args[0])
	if arg == nil {
		return false
	}
	_, slice := types.Unalias(arg).(*types.Slice)
	return slice && e.closedStartupItoaField(call.Args[0], 2)
}

func (e Emitter) closedStartupItoaField(x ast.Expr, depth int) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || depth <= 0 {
		return false
	}
	pick := e.p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return false
	}
	rec := types.Unalias(pick.Recv())
	ptr, throughPtr := rec.(*types.Pointer)
	if throughPtr {
		if e.ptrElem(pick.Recv()) == nil {
			return false
		}
		rec = types.Unalias(ptr.Elem())
	}
	named, _ := rec.(*types.Named)
	if named == nil || named.Obj().Pkg() != e.p.Type || named.TypeParams().Len() != 0 {
		return false
	}
	if named.Obj().Parent() != e.p.Type.Scope() &&
		(!throughPtr || e.ownedLexicalRecords == nil || e.ownedLexicalRecords.ptrType != named) {
		return false
	}
	fields, _ := named.Underlying().(*types.Struct)
	if fields == nil || fields.Field(pick.Index()[0]) != pick.Obj() {
		return false
	}
	if id, _ := ast.Unparen(s.X).(*ast.Ident); id != nil {
		root, _ := e.p.Info.Uses[id].(*types.Var)
		return root != nil && root.Pkg() == e.p.Type && root.Parent() != nil &&
			root.Parent() != e.p.Type.Scope() && types.Identical(root.Type(), pick.Recv()) && e.slotVar(id) == nil
	}
	// A receiver-producing call or computed index would not be passive.
	return throughPtr && e.closedStartupItoaField(s.X, depth-1)
}

func (c *Compiler) collectItoaOrder() {
	// A called helper can hide the new format in another file. Prescan
	// the checked graph; the actual emitter also checks its slot plan.
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if d, ok := n.(*ast.FuncDecl); ok && d.Type.TypeParams != nil {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && e.decimalItoaArg(call) != nil {
					c.itoaOrder = true
				}
				return !c.itoaOrder
			})
			if c.itoaOrder {
				return
			}
		}
	}
}

func (e Emitter) emitDecimalItoa(n *ast.CallExpr) string {
	x := e.decimalItoaArg(n)
	if x == nil {
		e.reject(n, "strconv.Itoa requires a checked int constant or a non-addressed local int")
	}
	e.c.usesItoa = true
	return "crate::go_string::format_i64_decimal(" + e.eval(x, types.Typ[types.Int]) + ")"
}

func (c *Compiler) emitFormatInt10() {
	if c.usesFormatInt10 || c.usesItoa {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], []byte(formatInt10Runtime)...)
	}
	if c.usesFormatInt10 {
		c.files["go2rust-formatint.json"] = []byte("{\n  \"stdlib\": \"strconv.FormatInt\",\n  \"argument\": \"int64\",\n  \"constant_base\": 10,\n  \"encoding\": \"ASCII decimal\"\n}\n")
	}
	if c.usesItoa {
		c.files["go2rust-itoa.json"] = []byte("{\n  \"stdlib\": \"strconv.Itoa\",\n  \"argument\": \"int (amd64)\",\n  \"encoding\": \"ASCII decimal\"\n}\n")
	}
}

const formatInt10Runtime = `
pub(crate) fn format_i64_decimal(value: i64) -> Str {
    // A signed decimal i64 has at most nineteen digits plus its sign.
    // Use unsigned magnitude so i64::MIN is exact, with no scratch heap String.
    let mut digits = [0u8; 20];
    let mut at = digits.len();
    let mut n = value.unsigned_abs();
    loop {
        at -= 1;
        digits[at] = b'0' + (n % 10) as u8;
        n /= 10;
        if n == 0 {
            break;
        }
    }
    if value < 0 {
        at -= 1;
        digits[at] = b'-';
    }
    Str::new(&digits[at..])
}
`
