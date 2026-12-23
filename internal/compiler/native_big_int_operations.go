package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeBigIntOperation uint8

const (
	nativeBigIntDivMod nativeBigIntOperation = iota + 1
	nativeBigIntRem
	nativeBigIntDecimalAppend
)

// A site describes existing checked operands. It is not an import or ABI
// admission: the production scope still owns pointer provenance, surrounding
// evaluation order, threading, and the exact append profile when needed.
type nativeBigIntSite struct {
	call        *ast.CallExpr
	op          nativeBigIntOperation
	left, right ast.Expr
	window      *ast.SliceExpr
}

// Only locals/parameters of the original exact pointer type. A pointer
// obtained through a call, mutable field or interface conversion is not this
// passive operation rule.
func nativeBigIntLocal(p *Package, x ast.Expr, ptr types.Type) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || ptr == nil {
		return nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() || !types.Identical(v.Type(), ptr) {
		return nil
	}
	return v
}

func nativeBigIntConstant(p *Package, x ast.Expr, text string) bool {
	if x == nil {
		return false
	}
	v := p.Info.Types[x].Value
	return v != nil && v.Kind() == constant.Int && v.ExactString() == text
}

// The original Divide/Rem callbacks use an immediate Sign-based exit. A
// single typed binding protects the operation after the guard, with no
// intervening statement where its slot or an alias could be changed.
func nativeBigIntNonzeroExit(p *Package, big *types.Package, previous ast.Stmt, divisor *types.Var) bool {
	d, _ := previous.(*ast.IfStmt)
	if divisor == nil || d == nil || d.Init != nil || d.Else != nil || d.Body == nil || len(d.Body.List) != 1 {
		return false
	}
	if _, ok := d.Body.List[0].(*ast.ReturnStmt); !ok {
		return false
	}
	cond, _ := ast.Unparen(d.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.EQL {
		return false
	}
	lhs, rhs := cond.X, cond.Y
	if nativeBigIntConstant(p, lhs, "0") {
		lhs, rhs = rhs, lhs
	}
	sign, _ := ast.Unparen(lhs).(*ast.CallExpr)
	return sign != nil && nativeBigIntConstant(p, rhs, "0") &&
		stockBigIntWordMethod(p, sign, big) == stockBigIntSign &&
		stockBigIntReceiver(p, sign) == divisor
}

// Require the actual immediate successor of the guard in one lexical block,
// not a caller-supplied assertion or a label that can bypass the guard.
// The admitted Go receiver(s) are independently fresh new(Int) values;
// neither source operand is mutated.
func planNativeBigIntFreshDivision(p *Package, big *types.Package, block *ast.BlockStmt, at int) *nativeBigIntSite {
	if block == nil || at < 1 || at >= len(block.List) {
		return nil
	}
	ptr := stockBigIntPointer(big)
	if ptr == nil {
		return nil
	}
	var call *ast.CallExpr
	var op nativeBigIntOperation
	var name string
	var params, results []types.Type
	switch stmt := block.List[at].(type) {
	case *ast.AssignStmt:
		if stmt.Tok != token.DEFINE || len(stmt.Lhs) != 2 || len(stmt.Rhs) != 1 {
			return nil
		}
		for _, x := range stmt.Lhs {
			id, _ := x.(*ast.Ident)
			if id == nil || id.Name == "_" || p.Info.Defs[id] == nil ||
				!types.Identical(p.Info.Defs[id].Type(), ptr) {
				return nil
			}
		}
		call, _ = ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
		op, name = nativeBigIntDivMod, "DivMod"
		params, results = []types.Type{ptr, ptr, ptr}, []types.Type{ptr, ptr}
	case *ast.ReturnStmt:
		if len(stmt.Results) != 1 {
			return nil
		}
		call, _ = ast.Unparen(stmt.Results[0]).(*ast.CallExpr)
		op, name = nativeBigIntRem, "Rem"
		params, results = []types.Type{ptr, ptr}, []types.Type{ptr}
	default:
		return nil
	}
	if call == nil {
		return nil
	}
	sig := stockBigIntSelected(p, call, big, name)
	if sig == nil || !exactCallSignatureTypes(sig, params, results) {
		return nil
	}
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fresh, _ := ast.Unparen(sel.X).(*ast.CallExpr)
	if !stockBigIntNewExpr(p, fresh, big) {
		return nil
	}
	if op == nativeBigIntDivMod {
		out, _ := ast.Unparen(call.Args[2]).(*ast.CallExpr)
		if !stockBigIntNewExpr(p, out, big) {
			return nil
		}
	}
	if nativeBigIntLocal(p, call.Args[0], ptr) == nil ||
		!nativeBigIntNonzeroExit(p, big, block.List[at-1], nativeBigIntLocal(p, call.Args[1], ptr)) {
		return nil
	}
	return &nativeBigIntSite{call: call, op: op, left: call.Args[0], right: call.Args[1]}
}

// Match genuine addressable receiver scratch e.buf[:0], not a fresh byte
// array or a frozen copy. The production emitter will still require this
// actual view to be lowered with arrayFieldView and the heap-profile policy.
func planNativeBigIntDecimalAppend(p *Package, big *types.Package, call *ast.CallExpr) *nativeBigIntSite {
	if call == nil {
		return nil
	}
	sig := stockBigIntSelected(p, call, big, "Append")
	b := types.NewSlice(types.Typ[types.Uint8])
	if sig == nil || !exactCallSignatureTypes(sig, []types.Type{b, types.Typ[types.Int]}, []types.Type{b}) ||
		!nativeBigIntConstant(p, call.Args[1], "10") {
		return nil
	}
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if nativeBigIntLocal(p, sel.X, stockBigIntPointer(big)) == nil {
		return nil
	}
	window, _ := ast.Unparen(call.Args[0]).(*ast.SliceExpr)
	if window == nil || window.Slice3 || window.Low != nil || window.Max != nil ||
		!nativeBigIntConstant(p, window.High, "0") || !types.Identical(p.Info.TypeOf(window), b) {
		return nil
	}
	field, _ := ast.Unparen(window.X).(*ast.SelectorExpr)
	if field == nil || !p.Info.Types[field].Addressable() {
		return nil
	}
	chosen := p.Info.Selections[field]
	if chosen == nil || chosen.Kind() != types.FieldVal || len(chosen.Index()) != 1 {
		return nil
	}
	array, _ := chosen.Type().(*types.Array)
	owner, _ := ast.Unparen(field.X).(*ast.Ident)
	if array == nil || !types.Identical(array.Elem(), types.Typ[types.Uint8]) || owner == nil {
		return nil
	}
	v, _ := p.Info.Uses[owner].(*types.Var)
	ptr, _ := types.Unalias(chosen.Recv()).(*types.Pointer)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() || ptr == nil ||
		!types.Identical(v.Type(), chosen.Recv()) {
		return nil
	}
	record, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type || record.TypeArgs().Len() != 0 {
		return nil
	}
	return &nativeBigIntSite{call: call, op: nativeBigIntDecimalAppend, left: sel.X, window: window}
}

const nativeBigIntFreshDivisionRuntime = `
pub(crate) fn fresh_div_mod(lhs: &Handle, rhs: &Handle) -> (Handle, Handle) {
    let (mut q, mut r) = lhs.with(|a| rhs.with(|b| (a / b, a % b)));
    if r.sign() == Sign::Minus {
        rhs.with(|b| {
            if b.sign() == Sign::Minus {
                q += BigInt::from(1i32);
                r = &r - b;
            } else {
                q -= BigInt::from(1i32);
                r = &r + b;
            }
        });
    }
    (Ptr::new(q), Ptr::new(r))
}

pub(crate) fn fresh_rem(lhs: &Handle, rhs: &Handle) -> Handle {
    let remainder = lhs.with(|a| rhs.with(|b| a % b));
    Ptr::new(remainder)
}
`

const nativeBigIntDecimalAppendRuntime = `
pub(crate) fn append_decimal(value: &Handle, dst: crate::go_slice::Slice<u8>) -> crate::go_slice::Slice<u8> {
    // This is the actual selected encoder header, not a temporary Vec
    // header. Check the declared profile before touching its backing.
    if dst.len() != 0 || !(0..=4096).contains(&dst.cap()) {
        panic!("unsupported native math/big.Int decimal destination (need len=0, cap <= 4096)");
    }
    // The signed representation is one append. In particular growth cannot
    // leave a sign byte written to the caller's old shared backing storage.
    let data = native_bounded_decimal(value).into_bytes();
    dst.append_values(data, 1, false)
}
`
