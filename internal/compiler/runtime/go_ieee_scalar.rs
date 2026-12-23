// Stock Go binary64 operations for the authenticated Linux/amd64 profile.
// An emitted call never treats an arbitrary NaN payload as a separately
// certified bit producer. Inputs return their bits where Go returns f itself.
const SIGN: u64 = 1 << 63;
const FRACTION: u64 = (1 << 52) - 1;
const INFINITY: u64 = 0x7ff0_0000_0000_0000;
const QUIET: u64 = 1 << 51;
const BIAS: i64 = 1023;

#[inline]
pub(crate) fn copysign(value: f64, sign: f64) -> f64 {
    f64::from_bits((value.to_bits() & !SIGN) | (sign.to_bits() & SIGN))
}

// Input is a strictly positive finite magnitude, including subnormals.
// The integer significand has exactly 53 bits and the real value is
// significand * 2^(exponent - 52).
fn finite_parts(magnitude: u64) -> (u64, i64) {
    let exponent = (magnitude >> 52) as i64;
    let fraction = magnitude & FRACTION;
    if exponent != 0 {
        ((1 << 52) | fraction, exponent - BIAS)
    } else {
        let normal_shift = fraction.leading_zeros() - 11;
        (fraction << normal_shift, -1022 - i64::from(normal_shift))
    }
}

pub(crate) fn frexp(value: f64) -> (f64, i64) {
    let bits = value.to_bits();
    let magnitude = bits & !SIGN;
    if magnitude == 0 || magnitude >= INFINITY {
        return (value, 0);
    }
    let (sig, exponent) = finite_parts(magnitude);
    let fraction = (bits & SIGN) | (1022u64 << 52) | (sig & FRACTION);
    (f64::from_bits(fraction), exponent + 1)
}

pub(crate) fn ldexp(value: f64, exponent: i64) -> f64 {
    let bits = value.to_bits();
    let sign = bits & SIGN;
    let magnitude = bits & !SIGN;
    if magnitude == 0 || magnitude >= INFINITY {
        return value;
    }
    let (sig, old_exponent) = finite_parts(magnitude);
    // In stock Go this is an int addition, even for MinInt and MaxInt.
    let effective = exponent.wrapping_add(old_exponent);
    if effective < -1075 {
        return f64::from_bits(sign);
    }
    if effective > 1023 {
        return f64::from_bits(sign | INFINITY);
    }
    if effective >= -1022 {
        return f64::from_bits(sign | (((effective + BIAS) as u64) << 52) | (sig & FRACTION));
    }

    // Stock Go's final subnormal multiplication rounds once. Apply the
    // same nearest-even rule explicitly, including zero and minimum normal.
    let shift = (-1022 - effective) as u32;
    let mid = 1u64 << (shift - 1);
    let high = sig >> shift;
    let low = sig & ((mid << 1) - 1);
    let round = if low > mid || (low == mid && high & 1 != 0) {
        1
    } else {
        0
    };
    f64::from_bits(sign | (high + round))
}

pub(crate) fn modf(value: f64) -> (f64, f64) {
    let bits = value.to_bits();
    let sign = bits & SIGN;
    let magnitude = bits & !SIGN;
    if magnitude >= INFINITY {
        // Trunc retains the input on this stock platform; the fractional
        // result is NaN with the original sign. Payload observation is
        // not granted for this arithmetic by the compiler's float profile.
        return (value, f64::from_bits(bits | QUIET));
    }
    let exponent = (magnitude >> 52) as i64 - BIAS;
    if exponent < 0 {
        return (f64::from_bits(sign), value);
    }
    if exponent >= 52 {
        return (value, f64::from_bits(sign));
    }
    let integer = f64::from_bits(bits & !((1u64 << (52 - exponent)) - 1));
    // The subtraction of two finite values of this size and sign is exact.
    (integer, copysign(value - integer, value))
}
