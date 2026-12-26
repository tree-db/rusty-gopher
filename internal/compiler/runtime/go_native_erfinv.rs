// Ported from Go 1.26.3 src/math/erfinv.go (BSD-3-Clause; retain the Go license).
// The 48 original polynomial constants and branch constants are rounded
// from the pinned decimal values to binary64, verified against both adjacent
// exactly represented rational values. No automatic fused multiply-add.
const A: [f64; 8] = [
    f64::from_bits(0x3ff32917a42157d1),
    f64::from_bits(0x4047894dd814bfa3),
    f64::from_bits(0x4085c88056b01502),
    f64::from_bits(0x40b2f6e30b2ec51e),
    f64::from_bits(0x40cfb5ee66e5a285),
    f64::from_bits(0x40d73982a6012afb),
    f64::from_bits(0x40c715bf25ff1d11),
    f64::from_bits(0x408bb8c0a7936704),
];
const B: [f64; 8] = [
    f64::from_bits(0x3ff0000000000000),
    f64::from_bits(0x4045281b386e1ab5),
    f64::from_bits(0x4085797efdc8b3f7),
    f64::from_bits(0x40b512322e75c89f),
    f64::from_bits(0x40d4b772d5d65266),
    f64::from_bits(0x40e3317caa64f4be),
    f64::from_bits(0x40dc0e457cb1ae76),
    f64::from_bits(0x40b46a7eca984b69),
];
const C: [f64; 8] = [
    f64::from_bits(0x3ff6c665fde9526a),
    f64::from_bits(0x4012857748cab19b),
    f64::from_bits(0x401713f71462256a),
    f64::from_bits(0x400d2ecb1a3d02c4),
    f64::from_bits(0x3ff453cc085375b2),
    f64::from_bits(0x3fcef2abb9b85c37),
    f64::from_bits(0x3f9744eb6c45ec67),
    f64::from_bits(0x3f49615ac0b7ace9),
];
const D: [f64; 8] = [
    f64::from_bits(0x3ff6a09e667f3bcd),
    f64::from_bits(0x40073aad9bca5405),
    f64::from_bits(0x4002f7543ff6ba47),
    f64::from_bits(0x3fef371e4f4de1a0),
    f64::from_bits(0x3fcacf476a756d3d),
    f64::from_bits(0x3f960290af9f12bc),
    f64::from_bits(0x3f496042ab9205be),
    f64::from_bits(0x3e19876e6013e192),
];
const E: [f64; 8] = [
    f64::from_bits(0x401aa1b1c13ee526),
    f64::from_bits(0x4015daea6e875003),
    f64::from_bits(0x3ffc8ea6461fa445),
    f64::from_bits(0x3fd2fad9315255cf),
    f64::from_bits(0x3f9b2b41193b4ee7),
    f64::from_bits(0x3f545c1908425345),
    f64::from_bits(0x3efc6ec6cc59e02a),
    f64::from_bits(0x3e8afb74d693bf93),
];
const F: [f64; 8] = [
    f64::from_bits(0x3ff6a09e667f3bcd),
    f64::from_bits(0x3feb2532d5cd90e5),
    f64::from_bits(0x3fc8c975f4d2f24b),
    f64::from_bits(0x3f958ab4fd6bcd50),
    f64::from_bits(0x3f523b6cf8ec177a),
    f64::from_bits(0x3efb61164a01861a),
    f64::from_bits(0x3e8afb693c174d20),
    f64::from_bits(0x3cea0a3fb665cb0a),
];
const LN2: f64 = f64::from_bits(0x3fe62e42fefa39ef);
const CENTRAL: f64 = f64::from_bits(0x3fc71eb851eb851f);
const THRESHOLD: f64 = f64::from_bits(0x3feb333333333333);
const SHIFT: f64 = f64::from_bits(0x3ff999999999999a);
const TAIL: f64 = f64::from_bits(0x4014000000000000);
const QUARTER: f64 = f64::from_bits(0x3fd0000000000000);

#[inline]
fn horner(r: f64, c: &[f64; 8]) -> f64 {
    let mut v = c[7];
    for i in (0..7).rev() {
        v = v * r + c[i];
    }
    v
}

// The log callback is the exact independently qualified stock amd64 Log;
// sqrt is the ordinary binary64 square root on a positive finite value.
pub(crate) fn erfinv(mut x: f64, log: fn(f64) -> f64) -> f64 {
    if x.is_nan() || x <= -1.0 || x >= 1.0 {
        if x == -1.0 { return f64::NEG_INFINITY; }
        if x == 1.0 { return f64::INFINITY; }
        return f64::from_bits(0x7ff8000000000001);
    }
    let negative = x < 0.0;
    if negative { x = -x; }
    let ans = if x <= THRESHOLD {
        let r = CENTRAL - (QUARTER * x) * x;
        let z1 = horner(r, &A);
        let z2 = horner(r, &B);
        (x * z1) / z2
    } else {
        let mut r = (LN2 - log(1.0 - x)).sqrt();
        let (z1, z2) = if r <= TAIL {
            r -= SHIFT;
            (horner(r, &C), horner(r, &D))
        } else {
            r -= TAIL;
            (horner(r, &E), horner(r, &F))
        };
        z1 / z2
    };
    if negative { -ans } else { ans }
}

pub(crate) fn erfcinv(x: f64, log: fn(f64) -> f64) -> f64 {
    erfinv(1.0 - x, log)
}
