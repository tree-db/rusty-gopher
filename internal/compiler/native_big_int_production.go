package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// The caller installs this only for the complete production contour, with all
// pointer values from the checked canonical role, all enclosing operand order
// cases discharged, and no Rust borrow spanning a Go-level effect.
func (q *nativeBigIntProgram) rustPointer(p *Package, t types.Type) string {
	if q.pointerOrigin(p, t) == nil {
		return ""
	}
	return "crate::go_big_int::Handle"
}

func (e Emitter) renderNativeBigIntProgramCall(q *nativeBigIntProgram, shapes *nativeBigIntShapes, n *ast.CallExpr) string {
	if q == nil || shapes == nil || n == nil || e.c.closedPackageInit == nil {
		return ""
	}
	fact, ok := q.calls[n]
	if !ok || fact.pkg != e.p || shapes.calls[n] != fact {
		return ""
	}
	ptr := stockBigIntPointer(fact.provider)
	if q.rustPointer(e.p, ptr) == "" {
		return ""
	}
	ref := func(x ast.Expr) string { return "&(" + e.eval(x, ptr) + ")" }
	qual := "crate::go_big_int::"
	if fact.target == nil {
		return qual + "new_zero()"
	}
	if fact.target == fact.provider.Scope().Lookup("NewInt") {
		return qual + "new_i64(" + e.eval(n.Args[0], types.Typ[types.Int64]) + ")"
	}
	selector, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if selector == nil {
		return ""
	}
	name := fact.target.Name()
	switch name {
	case "Abs", "Neg", "Add", "Sub", "Mul":
		refs := []string{ref(selector.X)}
		for _, arg := range n.Args {
			refs = append(refs, ref(arg))
		}
		return qual + strings.ToLower(name) + "(" + strings.Join(refs, ", ") + ")"
	case "DivMod", "Rem":
		site := shapes.division[n]
		if site == nil {
			return ""
		}
		f := "fresh_div_mod"
		if site.op == nativeBigIntRem {
			f = "fresh_rem"
		}
		return qual + f + "(" + ref(site.left) + ", " + ref(site.right) + ")"
	case "Append":
		site := shapes.scratch[n]
		owner := shapes.consumers[n]
		if owner == nil || q.sinks[owner.call] != owner {
			return ""
		}
		if site == nil || e.c.heapProfileName != heapMode || e.c.heapGoRoot == "" || e.c.heapClasses == "" {
			return ""
		}
		if field := e.arrayFieldSelector(site.window.X); field != nil {
			return qual + "append_decimal(" + ref(site.left) + ", " + e.arrayFieldView(field, site.window) + ")"
		}
		return ""
	case "Cmp":
		return qual + "native_cmp(" + ref(selector.X) + ", " + ref(n.Args[0]) + ")"
	case "SetString":
		return qual + "fresh_decimal((" + e.eval(n.Args[0], types.Typ[types.String]) + ").bytes())"
	case "SetUint64":
		return qual + "new_u64(" + e.eval(n.Args[0], types.Typ[types.Uint64]) + ")"
	case "Int64":
		return qual + "checked_i64(" + ref(selector.X) + ")"
	case "IsInt64":
		return qual + "is_i64(" + ref(selector.X) + ")"
	case "Sign":
		return qual + "sign(" + ref(selector.X) + ")"
	case "String":
		return "crate::go_string::Str::new(" + qual + "native_bounded_decimal(" + ref(selector.X) + ").as_bytes())"
	}
	return ""
}

const nativeBigIntOrdinaryMathRuntime = `
// Each aliased source is read under shared borrows. The destination only
// acquires a mutable borrow after the entire supported operation completes.
fn publish(z: &Handle, result: BigInt) -> Handle {
    z.with_mut(|dst| *dst = result);
    z.clone()
}

pub(crate) fn add(z: &Handle, x: &Handle, y: &Handle) -> Handle {
    let value = x.with(|a| y.with(|b| a + b));
    publish(z, value)
}

pub(crate) fn sub(z: &Handle, x: &Handle, y: &Handle) -> Handle {
    let value = x.with(|a| y.with(|b| a - b));
    publish(z, value)
}

pub(crate) fn mul(z: &Handle, x: &Handle, y: &Handle) -> Handle {
    let value = x.with(|a| y.with(|b| a * b));
    publish(z, value)
}

pub(crate) fn neg(z: &Handle, x: &Handle) -> Handle {
    let value = x.with(|a| -a);
    publish(z, value)
}

pub(crate) fn abs(z: &Handle, x: &Handle) -> Handle {
    let value = x.with(|a| if a.sign() == Sign::Minus { -a } else { a.clone() });
    publish(z, value)
}

// Go's exact pointer-equality case runs before either numeric value is read.
// Two absent handles are therefore equal in Cmp, but a typed nil must never
// be collapsed to the distinct nil-interface tag by a caller.
pub(crate) fn native_cmp(lhs: &Handle, rhs: &Handle) -> i64 {
    if lhs.is_nil() && rhs.is_nil() { return 0; }
    cmp(lhs, rhs)
}
`

// The existing verified dev-dependency manifest stays byte-identical for
// closed stock examples. Do not overwrite another production manifest or
// silently discard an independently selected dependency profile.
func nativeBigIntProductionCargo(base []byte) ([]byte, []byte, bool) {
	const ordinary = "[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n"
	if string(base) != ordinary {
		return nil, nil, false
	}
	return []byte(ordinary + "\n[dependencies]\nnum-bigint = \"=0.4.6\"\n"), []byte(stockBigIntLock), true
}

// Compose only after the atomic checked production role is installed. The
// append adapter is selected only when its real slice runtime is available.
func nativeBigIntProductionRuntime(usesScratch bool) string {
	out := stockBigIntRuntime + nativeBigIntOrdinaryMathRuntime + nativeBigIntFreshDivisionRuntime + nativeBigIntBoundedDecimalRuntime
	if usesScratch {
		out += nativeBigIntDecimalAppendRuntime
	}
	return out
}

const nativeBigIntBoundedDecimalRuntime = `
// Native decimal profile (not a limit on the stock/example implementation):
// up to eight 64-bit magnitude limbs. The pinned Go base-10 path has no
// recursive divisor/scratch at these sizes; even with sign, at most 156
// ASCII bytes. Unsupported extreme inputs are NOT a Go panic payload.
const NATIVE_DECIMAL_MAX_BITS: u64 = 512;

pub(crate) fn native_bounded_decimal(value: &Handle) -> String {
    if value.is_nil() {
        return "<nil>".into();
    }
    value.with(|n| {
        if n.bits() > NATIVE_DECIMAL_MAX_BITS {
            panic!("unsupported native math/big.Int decimal magnitude (maximum 512 bits)");
        }
        n.to_str_radix(10)
    })
}
`
