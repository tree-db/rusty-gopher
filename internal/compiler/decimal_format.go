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

// Only the checked standard unary conversion with a total scalar operand
// is transparent to ordering. Do not make strconv a pure package or hide
// an invocation/trap in an effectful argument behind this rule.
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
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	local, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || local.Pkg() != e.p.Type || local.Parent() == nil ||
		local.Parent() == e.p.Type.Scope() || e.slotVar(id) != nil {
		return nil
	}
	return x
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
