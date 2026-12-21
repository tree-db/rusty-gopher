package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func directFixedFloatArguments(p *Package, n *ast.CallExpr) (int64, bool) {
	if len(n.Args) != 4 || n.Ellipsis.IsValid() {
		return 0, false
	}
	f, prec, bits := p.Info.Types[n.Args[1]].Value, p.Info.Types[n.Args[2]].Value, p.Info.Types[n.Args[3]].Value
	if f == nil || prec == nil || bits == nil || f.Kind() != constant.Int || prec.Kind() != constant.Int || bits.Kind() != constant.Int {
		return 0, false
	}
	form, fok := constant.Int64Val(f)
	nprec, pok := constant.Int64Val(prec)
	width, bok := constant.Int64Val(bits)
	return nprec, fok && pok && bok && form == 'f' && width == 64 && nprec >= -1 && nprec <= 32
}

func (e Emitter) emitFixedFloatString(n *ast.CallExpr) string {
	f := e.c.standardImportedFunc(e.p, n)
	precision, good := directFixedFloatArguments(e.p, n)
	if f == nil || f.Pkg().Path() != "strconv" || f.Name() != "FormatFloat" ||
		f.Pkg().Scope().Lookup(f.Name()) != f || !good {
		e.reject(n, "strconv.FormatFloat requires direct binary64 fixed formatting, constant precision 0..32 or -1 for shortest fixed")
	}
	e.markFloat()
	if precision == -1 {
		e.c.usesGoShortestFloat, e.c.usesShortestFixedFloatString = true, true
		return fmt.Sprintf("{ let v:f64=%s; let mut out=Vec::new(); crate::go_string::append_go_shortest_fixed_f64(&mut out, v); crate::go_string::Str::from_vec(out) }", e.eval(n.Args[0], types.Typ[types.Float64]))
	}
	e.c.usesFixedFloatString = true
	return fmt.Sprintf("{ let v:f64=%s; if v.is_nan() { crate::go_string::Str::new(b\"NaN\") } else if v==f64::INFINITY { crate::go_string::Str::new(b\"+Inf\") } else if v==f64::NEG_INFINITY { crate::go_string::Str::new(b\"-Inf\") } else { crate::go_string::Str::new(format!(\"{:.%d}\",v).as_bytes()) } }", e.eval(n.Args[0], types.Typ[types.Float64]), precision)
}

// Admit a by-value String method only when its output is built from
// constants, typed fixed binary64 formatting, and pure receiver-derived
// expressions. No pointers, interface dispatch, package state, indexing
// or side effects can execute inside fmt's implicit method call.
func (e Emitter) staticFixedFloatStringer(t types.Type) *types.Func {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.TypeParams().Len() != 0 ||
		!e.plainNamedValueRecord(n) && (e.nominalScalar(n) == nil || !goFloat64(n)) {
		return nil
	}
	p := e.c.pkgs[n.Obj().Pkg().Path()]
	if p == nil || p.Type != n.Obj().Pkg() {
		return nil
	}
	set := types.NewMethodSet(n)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil || set.Lookup(nil, "GoString") != nil {
		return nil
	}
	m := set.Lookup(nil, "String")
	if m == nil || m.Indirect() || len(m.Index()) != 1 {
		return nil
	}
	fn := m.Obj().(*types.Func)
	sig := fn.Type().(*types.Signature)
	if !types.Identical(sig.Recv().Type(), n) || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	child := e
	child.p = p
	r := child.fixedFloatSingleReturn(fn)
	budget := 128
	if r == nil || !child.fixedFloatPureString(r, sig.Recv(), &budget) {
		return nil
	}
	return fn
}

func (e Emitter) fixedFloatSingleReturn(fn *types.Func) ast.Expr {
	d, _ := e.staticFormatBody(fn, e.production())
	if d == nil || len(d.Body.List) != 1 {
		return nil
	}
	if r, ok := d.Body.List[0].(*ast.ReturnStmt); ok && len(r.Results) == 1 {
		return r.Results[0]
	}
	return nil
}

func (e Emitter) fixedFloatPureString(x ast.Expr, receiver *types.Var, budget *int) bool {
	*budget--
	if *budget < 0 || !goStr(e.p.Info.TypeOf(x)) {
		return false
	}
	v := e.p.Info.Types[x].Value
	if v != nil && v.Kind() == constant.String {
		return true
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		return v.Op == token.ADD && e.fixedFloatPureString(v.X, receiver, budget) && e.fixedFloatPureString(v.Y, receiver, budget)
	case *ast.CallExpr:
		f := e.c.standardImportedFunc(e.p, v)
		if f == nil || f.Pkg().Path() != "strconv" || f.Name() != "FormatFloat" || f.Pkg().Scope().Lookup(f.Name()) != f {
			return false
		}
		precision, good := directFixedFloatArguments(e.p, v)
		// This is a separate admission surface from a direct FormatFloat call.
		return good && precision >= 0 && e.fixedFloatPureNumber(v.Args[0], receiver, budget)
	}
	return false
}

func (e Emitter) fixedFloatPureNumber(x ast.Expr, receiver *types.Var, budget *int) bool {
	*budget--
	if *budget < 0 || !goFloat64(e.p.Info.TypeOf(x)) {
		return false
	}
	if e.p.Info.Types[x].Value != nil || e.staticReceiverProjection(x, receiver) {
		return true
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.UnaryExpr:
		return (v.Op == token.ADD || v.Op == token.SUB) && e.fixedFloatPureNumber(v.X, receiver, budget)
	case *ast.BinaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			return e.fixedFloatPureNumber(v.X, receiver, budget) && e.fixedFloatPureNumber(v.Y, receiver, budget)
		}
	case *ast.CallExpr:
		if v.Ellipsis.IsValid() {
			return false
		}
		if e.p.Info.Types[v.Fun].IsType() {
			return len(v.Args) == 1 && e.fixedFloatPureNumber(v.Args[0], receiver, budget)
		}
		sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr)
		if !ok || len(v.Args) != 0 || !e.staticReceiverProjection(sel.X, receiver) {
			return false
		}
		m := e.p.Info.Selections[sel]
		if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 {
			return false
		}
		fn, ok := m.Obj().(*types.Func)
		if !ok || fn.Pkg() != e.p.Type {
			return false
		}
		sig := fn.Type().(*types.Signature)
		if !types.Identical(sig.Recv().Type(), e.p.Info.TypeOf(sel.X)) ||
			sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
			return false
		}
		r := e.fixedFloatSingleReturn(fn)
		return r != nil && e.fixedFloatPureNumber(r, sig.Recv(), budget)
	}
	return false
}

// Rust and Go choose different digits at some exact decimal midpoints.
// Keep Rust's shortest renderer, correcting only its odd upper choice
// when the even lower decimal still round-trips. This is exact integer
// factorization of the binary64 and decimal candidates, not an epsilon.
const shortFloatTestRuntime = `
#[cfg(test)]
pub(crate) fn append_test_short_f64(out: &mut Vec<u8>, x:f64) {
    use std::io::Write as _;
    if x.is_nan() { out.extend_from_slice(b"NaN"); return; }
    if x == f64::INFINITY { out.extend_from_slice(b"+Inf"); return; }
    if x == f64::NEG_INFINITY { out.extend_from_slice(b"-Inf"); return; }
    if x.is_sign_negative() { out.push(b'-'); }
    let x = x.abs();
    let text = format!("{:e}", x);
    let (digits, exp) = text.split_once('e').unwrap();
    let exp: i32 = exp.parse().unwrap();
    let mut n = 0u32;
    let mut d = 0u64;
    for byte in digits.bytes().filter(|&byte| byte != b'.') {
        n += 1;
        d = 10*d + u64::from(byte - b'0');
    }
    let q = exp - (n as i32 - 1);
    // The only candidate requiring correction has an odd upper digit.
    // More than 24 factors of five cannot divide either odd integer
    // involved (they have at most 18 decimal digits).
    if d > 1 && d & 1 != 0 && q.abs() <= 24 {
        let bits = x.to_bits();
        let biased = ((bits >> 52) & 0x7ff) as i32;
        let mantissa = (bits & ((1u64 << 52) - 1)) | (if biased == 0 {0} else {1u64 << 52});
        let tz = mantissa.trailing_zeros() as i32;
        let exponent = biased.max(1) - 1023 - 52 + tz;
        if exponent == q - 1 {
            let mut m = mantissa >> tz;
            let mut midpoint = 2*d - 1;
            let factor = 5u64.pow(q.unsigned_abs());
            let tied = if q >= 0 {
                let ok = m % factor == 0;
                m /= factor;
                ok
            } else {
                let ok = midpoint % factor == 0;
                midpoint /= factor;
                ok
            };
            if tied && m == midpoint &&
                format!("{}e{}", d - 1, q).parse::<f64>().ok() == Some(x) {
                d -= 1;
            }
        }
    }
    let mut digits = d.to_string();
    while digits.len() > 1 && digits.ends_with('0') { digits.pop(); }
    let ds = digits.as_bytes();
    if (-4..6).contains(&exp) {
        let place = 1+exp;
        if place <= 0 {
            out.extend_from_slice(b"0.");
            out.extend(std::iter::repeat_n(b'0', (-place) as usize));
            out.extend_from_slice(ds);
        } else {
            let place = place as usize;
            if place >= ds.len() {
                out.extend_from_slice(ds);
                out.extend(std::iter::repeat_n(b'0', place-ds.len()));
            } else {
                out.extend_from_slice(&ds[..place]);
                out.push(b'.');
                out.extend_from_slice(&ds[place..]);
            }
        }
    } else {
        out.push(ds[0]);
        if ds.len() > 1 { out.push(b'.'); out.extend_from_slice(&ds[1..]); }
        write!(out,"e{}{:02}", if exp<0 {'-'} else {'+'}, exp.abs()).unwrap();
    }
}
`
