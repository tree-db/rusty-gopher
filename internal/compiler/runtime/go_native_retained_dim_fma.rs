// Candidate retained scalar binary64 route for Linux/amd64 v1. This
// file is not installed by the translator until the real selected Go
// function-value code and the separate raw-bit witness are qualified.
// The explicit destination preserves the source operand order even when
// the result is NaN; ordinary Rust floating arithmetic does not promise
// a particular NaN sign or payload.
#[cfg(target_arch = "x86_64")]
#[inline]
fn sub_first(mut left: f64, right: f64) -> f64 {
    // SAFETY: SSE2 is baseline x86_64, these operands are scalar values,
    // the instruction writes only the declared destination and FP status;
    // it neither accesses memory nor the stack.
    unsafe {
        core::arch::asm!(
            "subsd {left}, {right}",
            left = inout(xmm_reg) left,
            right = in(xmm_reg) right,
            options(nomem, nostack),
        );
    }
    left
}

#[cfg(target_arch = "x86_64")]
#[inline]
fn mul_first(mut left: f64, right: f64) -> f64 {
    // SAFETY: as above, both operands are register-owned binary64 values.
    unsafe {
        core::arch::asm!(
            "mulsd {left}, {right}",
            left = inout(xmm_reg) left,
            right = in(xmm_reg) right,
            options(nomem, nostack),
        );
    }
    left
}

#[cfg(target_arch = "x86_64")]
#[inline]
fn add_first(mut left: f64, right: f64) -> f64 {
    // SAFETY: as above; keep a separate addition, not a contracted FMA.
    unsafe {
        core::arch::asm!(
            "addsd {left}, {right}",
            left = inout(xmm_reg) left,
            right = in(xmm_reg) right,
            options(nomem, nostack),
        );
    }
    left
}

#[cfg(target_arch = "x86_64")]
#[inline]
pub fn dim(x: f64, y: f64) -> f64 {
    let v = sub_first(x, y);
    if v <= 0.0 { 0.0 } else { v }
}

#[cfg(target_arch = "x86_64")]
#[inline]
pub fn fma(x: f64, y: f64, z: f64) -> f64 {
    // Original portable Go FMA branches, not the direct host intrinsic.
    const EXP: u64 = 0x7ff0_0000_0000_0000;
    let (bx, by, bz) = (x.to_bits(), y.to_bits(), z.to_bits());
    if x == 0.0 || y == 0.0 || bx & EXP == EXP || by & EXP == EXP {
        return add_first(mul_first(x, y), z);
    }
    if z == 0.0 {
        return mul_first(x, y);
    }
    if bz & EXP == EXP {
        return z;
    }
    // All three operands are finite and nonzero; reuse the existing
    // single-rounding numerical kernel instead of a second implementation.
    crate::go_native_mod_fma::fma(x, y, z)
}
