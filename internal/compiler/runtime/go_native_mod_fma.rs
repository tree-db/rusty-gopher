const SIGN: u64 = 1 << 63;
const INFINITY: u64 = 0x7ff0_0000_0000_0000;
const FRACTION: u64 = (1 << 52) - 1;
const GO_NAN: u64 = 0x7ff8_0000_0000_0001;

// A positive, finite, nonzero binary64 is m * 2^(e-52), with
// 2^52 <= m < 2^53, even when the input is subnormal.
fn normalized(bits: u64) -> (u64, i32) {
    let biased = (bits >> 52) as i32;
    let m = bits & FRACTION;
    if biased != 0 {
        (m | (1 << 52), biased - 1023)
    } else {
        let shift = m.leading_zeros() - 11;
        (m << shift, -1022 - shift as i32)
    }
}

pub fn modulo(x: f64, y: f64) -> f64 {
    let xb = x.to_bits();
    let ax = xb & !SIGN;
    let ay = y.to_bits() & !SIGN;
    if ay == 0 || ax >= INFINITY || ay > INFINITY {
        return f64::from_bits(GO_NAN);
    }
    if ax < ay {
        return x; // includes a finite x with an infinite divisor and both zeros
    }
    let (mx, ex) = normalized(ax);
    let (my, ey) = normalized(ay);
    let mut r = mx % my;
    let mut delta = ex - ey;
    // Binary long reduction of mx*2^delta by my. The (at most) 53-bit
    // remainder can be shifted by eleven inside one unsigned 64-bit word.
    while r != 0 && delta != 0 {
        let step = delta.min(11);
        r = (r << step) % my;
        delta -= step;
    }
    let sign = xb & SIGN;
    if r == 0 {
        return f64::from_bits(sign);
    }
    let shift = r.leading_zeros() - 11;
    let m = r << shift;
    let e = ey - shift as i32;
    let bits = if e >= -1022 {
        ((e + 1023) as u64) << 52 | (m & FRACTION)
    } else {
        // The result is exactly a multiple of 2^-1074: no discarded bit
        // is set, and a nonzero result shifts by at most 52.
        m >> (-1022 - e)
    };
    f64::from_bits(sign | bits)
}

pub fn fma(x: f64, y: f64, z: f64) -> f64 {
    // IEEE-754 fusedMultiplyAdd: one round of the exact product plus z,
    // including cancellation, overflow and gradual underflow. The
    // numerical binary64 profile does not make NaN payload/sign promises.
    x.mul_add(y, z)
}
