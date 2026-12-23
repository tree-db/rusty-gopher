// Binary64 Sin, Cos and Tan from the pinned Go 1.26.3 non-s390x kernels.
// Derived from Go's math/sin.go, math/tan.go and math/trig_reduce.go.
// Copyright 2010, 2011, 2018 The Go Authors. See licenses/GO-STOCK-TRIG.txt.
// The original Cephes coefficients are by Stephen L. Moshier:
// Copyright 1984, 1987, 1989, 1992, 2000. See the accompanying notices.
// Do not substitute the host libm or fuse multiply/add rounding steps.

#[cfg(any(
    not(all(target_os = "linux", target_arch = "x86_64", target_pointer_width = "64", target_env = "gnu")),
    target_feature = "fma"
))]
compile_error!("pinned Go stock trig requires Linux GNU amd64-v1 and unfused binary64 arithmetic");

const GO_NAN: u64 = 0x7ff8_0000_0000_0001;
const PI4: f64 = f64::from_bits(0x3fe9_21fb_5444_2d18);
const FOUR_OVER_PI: f64 = f64::from_bits(0x3ff4_5f30_6dc9_c883);
const PI4_HIGH: f64 = f64::from_bits(0x3fe9_21fb_4000_0000);
const PI4_MIDDLE: f64 = f64::from_bits(0x3e64_442d_0000_0000);
const PI4_LOW: f64 = f64::from_bits(0x3ce8_4698_98cc_5170);
const EXPR_BOUND: f64 = 536870912.0;

const SINE: [f64; 6] = [
    f64::from_bits(0x3de5_d8fd_1fd1_9ccd),
    f64::from_bits(0xbe5a_e5e5_a929_1f5d),
    f64::from_bits(0x3ec7_1de3_567d_48a1),
    f64::from_bits(0xbf2a_01a0_19bf_df03),
    f64::from_bits(0x3f81_1111_1110_f7d0),
    f64::from_bits(0xbfc5_5555_5555_5548),
];
const COSINE: [f64; 6] = [
    f64::from_bits(0xbda8_fa49_a086_1a9b),
    f64::from_bits(0x3e21_ee9d_7b4e_3f05),
    f64::from_bits(0xbe92_7e4f_7eac_4bc6),
    f64::from_bits(0x3efa_01a0_19c8_44f5),
    f64::from_bits(0xbf56_c16c_16c1_4f91),
    f64::from_bits(0x3fa5_5555_5555_554b),
];
const TAN_NUM: [f64; 3] = [
    f64::from_bits(0xc0c9_92d8_d24f_3f38),
    f64::from_bits(0x4131_99ec_a5fc_9ddd),
    f64::from_bits(0xc171_1fea_d329_9176),
];
const TAN_DEN: [f64; 4] = [
    f64::from_bits(0x40ca_b8a5_eeb3_6572),
    f64::from_bits(0xc134_27bc_582a_bc96),
    f64::from_bits(0x4177_d98f_c2ea_d8ef),
    f64::from_bits(0xc189_afe0_3cbe_5a31),
];

// Digits of 4/pi, including the leading bit and the complete table
// needed for maximum finite binary64, in the order the Go reducer reads.
const RECIP_PI4: [u64; 20] = [
    0x0000_0000_0000_0001, 0x45f3_06dc_9c88_2a53,
    0xf84e_afa3_ea69_bb81, 0xb6c5_2b32_7887_2083,
    0xfca2_c757_bd77_8ac3, 0x6e48_dc74_849b_a5c0,
    0x0c92_5dd4_13a3_2439, 0xfc3b_d639_6253_4e7d,
    0xd104_6bea_5d76_8909, 0xd338_e04d_68be_fc82,
    0x7323_ac73_06a6_73e9, 0x3908_bf17_7bf2_5076,
    0x3ff1_2fff_bc0b_301f, 0xde5e_2316_b414_da3e,
    0xda6c_fd9e_4f96_136e, 0x9e8c_7ecd_3cbf_d45a,
    0xea4f_758f_d7cb_e2f6, 0x7a0e_73ef_14a5_25d4,
    0xd7f6_bf62_3f1a_ba10, 0xac06_608d_f8f6_d757,
];

fn shl_go(value: u64, amount: u32) -> u64 {
    value.checked_shl(amount).unwrap_or(0)
}

fn shr_go(value: u64, amount: u32) -> u64 {
    value.checked_shr(amount).unwrap_or(0)
}

fn reduce_large(x: f64) -> (u64, f64) {
    let x_bits = x.to_bits();
    let exponent = ((x_bits >> 52) & 2047) as i32 - 1023 - 52;
    let mantissa = (x_bits & ((1u64 << 52) - 1)) | (1u64 << 52);
    let first = (exponent + 61) as u32;
    let word = (first / 64) as usize;
    let shift = first % 64;
    let digit = |offset: usize| {
        (RECIP_PI4[word + offset] << shift)
            | shr_go(RECIP_PI4[word + offset + 1], 64 - shift)
    };
    let mid = u128::from(digit(1)) * u128::from(mantissa);
    let bottom_high = ((u128::from(digit(2)) * u128::from(mantissa)) >> 64) as u64;
    let (low, carry) = (mid as u64).overflowing_add(bottom_high);
    let high = digit(0).wrapping_mul(mantissa)
        .wrapping_add((mid >> 64) as u64)
        .wrapping_add(u64::from(carry));
    let mut octant = high >> 61;
    let fraction = (high << 3) | (low >> 61);
    let restore = fraction.leading_zeros() + 1;
    // The Go shifts yield zero at or above word size, including when
    // 64-restore wraps for an all-zero high fraction.
    let below = 64u32.checked_sub(restore).map_or(0, |n| shr_go(low, n));
    let significand = (shl_go(fraction, restore) | below) >> 12;
    let bits = significand | (u64::from(1023 - restore) << 52);
    let mut remainder = f64::from_bits(bits);
    if octant & 1 != 0 {
        octant = (octant + 1) & 7;
        remainder -= 1.0;
    }
    (octant, remainder * PI4)
}

fn reduced(x: f64) -> (u64, f64) {
    if x >= EXPR_BOUND {
        return reduce_large(x);
    }
    let mut octant = (x * FOUR_OVER_PI) as u64;
    let mut integer = octant as f64;
    if octant & 1 != 0 {
        octant += 1;
        integer += 1.0;
    }
    let residual_high = x - integer * PI4_HIGH;
    let residual_mid = residual_high - integer * PI4_MIDDLE;
    (octant & 7, residual_mid - integer * PI4_LOW)
}

fn poly<const N: usize>(x: f64, coefficients: [f64; N]) -> f64 {
    let mut r = coefficients[0];
    for c in coefficients.into_iter().skip(1) {
        r = r * x + c;
    }
    r
}

fn on_sine(x: f64, xx: f64) -> f64 {
    x + (x * xx) * poly(xx, SINE)
}

fn on_cosine(xx: f64) -> f64 {
    (1.0 - 0.5 * xx) + (xx * xx) * poly(xx, COSINE)
}

pub(crate) fn sin(x: f64) -> f64 {
    if x == 0.0 || x.is_nan() {
        return x;
    }
    if x.is_infinite() {
        return f64::from_bits(GO_NAN);
    }
    let magnitude = f64::from_bits(x.to_bits() & 0x7fff_ffff_ffff_ffff);
    let (octant, residual) = reduced(magnitude);
    let negative = x.is_sign_negative() ^ (octant > 3);
    let phase = octant & 3;
    let rr = residual * residual;
    let result = if phase == 1 || phase == 2 { on_cosine(rr) } else { on_sine(residual, rr) };
    if negative { -result } else { result }
}

pub(crate) fn cos(x: f64) -> f64 {
    if !x.is_finite() {
        return f64::from_bits(GO_NAN);
    }
    let magnitude = f64::from_bits(x.to_bits() & 0x7fff_ffff_ffff_ffff);
    let (octant, residual) = reduced(magnitude);
    let phase = octant & 3;
    let negative = (octant > 3) ^ (phase > 1);
    let rr = residual * residual;
    let result = if phase == 1 || phase == 2 { on_sine(residual, rr) } else { on_cosine(rr) };
    if negative { -result } else { result }
}

pub(crate) fn tan(x: f64) -> f64 {
    if x == 0.0 || x.is_nan() {
        return x;
    }
    if x.is_infinite() {
        return f64::from_bits(GO_NAN);
    }
    let magnitude = f64::from_bits(x.to_bits() & 0x7fff_ffff_ffff_ffff);
    let (octant, residual) = reduced(magnitude);
    let rr = residual * residual;
    let mut result = residual;
    if rr > 1.0e-14 {
        let numerator = rr * poly(rr, TAN_NUM);
        let denominator = ((rr + TAN_DEN[0]) * rr + TAN_DEN[1]) * rr + TAN_DEN[2];
        let denominator = denominator * rr + TAN_DEN[3];
        result = residual + residual * (numerator / denominator);
    }
    if octant & 2 != 0 {
        result = -1.0 / result;
    }
    if x.is_sign_negative() { -result } else { result }
}

// Sincos intentionally does not call Sin and Cos separately. In particular
// the paired Go entry canonicalizes both NaN results, unlike Sin's input
// payload propagation; finite inputs reduce once before the quadrant swap.
pub(crate) fn sincos(x: f64) -> (f64, f64) {
    if x == 0.0 {
        return (x, 1.0);
    }
    if !x.is_finite() {
        let nan = f64::from_bits(GO_NAN);
        return (nan, nan);
    }
    let magnitude = f64::from_bits(x.to_bits() & 0x7fff_ffff_ffff_ffff);
    let (octant, residual) = reduced(magnitude);
    let phase = octant & 3;
    let sin_negative = x.is_sign_negative() ^ (octant > 3);
    let cos_negative = (octant > 3) ^ (phase > 1);
    let rr = residual * residual;
    let mut c = on_cosine(rr);
    let mut s = on_sine(residual, rr);
    if phase == 1 || phase == 2 {
        (s, c) = (c, s);
    }
    if cos_negative {
        c = -c;
    }
    if sin_negative {
        s = -s;
    }
    (s, c)
}

// Inverse kernels from the same pinned Go stock math implementation,
// math/asin.go, math/atan.go and math/atan2.go (Copyright 2009 The Go
// Authors; Cephes atan coefficients by Stephen L. Moshier).
const PI2: f64 = f64::from_bits(0x3ff9_21fb_5444_2d18);
const PI: f64 = f64::from_bits(0x4009_21fb_5444_2d18);
const PI3_OVER_4: f64 = f64::from_bits(0x4002_d97c_7f33_21d2);

const ATAN_NUM: [f64; 5] = [
    f64::from_bits(0xbfec_007f_a1f7_2594),
    f64::from_bits(0xc030_2854_5b6b_807a),
    f64::from_bits(0xc052_c08c_3688_0273),
    f64::from_bits(0xc05e_b8bf_2d05_ba25),
    f64::from_bits(0xc050_3669_fd28_ec8e),
];
const ATAN_DEN: [f64; 5] = [
    f64::from_bits(0x4038_dbc4_5b14_603c),
    f64::from_bits(0x4064_a0dd_43b8_fa25),
    f64::from_bits(0x407b_0e18_d2e2_be3b),
    f64::from_bits(0x407e_563f_13b0_49ea),
    f64::from_bits(0x4068_519e_fbbd_62ec),
];
const PI2_TRAIL: f64 = f64::from_bits(0x3c91_a626_3314_5c07);
const TAN_3PI8: f64 = f64::from_bits(0x4003_504f_333f_9de6);

fn quiet_same_payload(x: f64) -> f64 {
    // The pinned AMD64 arithmetic on a single input NaN quiets its
    // payload. Preserve its sign rather than using the host NaN literal.
    f64::from_bits(x.to_bits() | 0x0008_0000_0000_0000)
}

fn copy_sign(magnitude: f64, sign: f64) -> f64 {
    f64::from_bits((magnitude.to_bits() & 0x7fff_ffff_ffff_ffff) | (sign.to_bits() & 0x8000_0000_0000_0000))
}

fn small_atan(x: f64) -> f64 {
    let xx = x * x;
    let num = xx * poly(xx, ATAN_NUM);
    let q = ATAN_DEN;
    let den = ((((xx + q[0]) * xx + q[1]) * xx + q[2]) * xx + q[3]) * xx + q[4];
    let ratio = num / den;
    x * ratio + x
}

fn reduce_atan(x: f64) -> f64 {
    if x <= 0.66 {
        return small_atan(x);
    }
    if x > TAN_3PI8 {
        return (PI2 - small_atan(1.0 / x)) + PI2_TRAIL;
    }
    (PI4 + small_atan((x - 1.0) / (x + 1.0))) + 0.5 * PI2_TRAIL
}

pub(crate) fn atan(x: f64) -> f64 {
    if x == 0.0 {
        return x;
    }
    if x.is_nan() {
        return quiet_same_payload(x);
    }
    if x > 0.0 { reduce_atan(x) } else { -reduce_atan(-x) }
}

pub(crate) fn asin(x: f64) -> f64 {
    if x == 0.0 {
        return x;
    }
    if x.is_nan() {
        return quiet_same_payload(x);
    }
    let ax = f64::from_bits(x.to_bits() & 0x7fff_ffff_ffff_ffff);
    if ax > 1.0 {
        return f64::from_bits(GO_NAN);
    }
    // The Go AMD64-v1 *finite nonnegative* Sqrt here is the
    // IEEE binary64 square-root instruction, not an imported libm asin.
    let term = (1.0 - ax * ax).sqrt();
    let result = if ax > 0.7 { PI2 - reduce_atan(term / ax) } else { reduce_atan(ax / term) };
    if x.is_sign_negative() { -result } else { result }
}

pub(crate) fn acos(x: f64) -> f64 {
    if x.is_nan() {
        return quiet_same_payload(x);
    }
    if x > 1.0 || x < -1.0 {
        return f64::from_bits(GO_NAN);
    }
    PI2 - asin(x)
}

pub(crate) fn atan2(y: f64, x: f64) -> f64 {
    if y.is_nan() || x.is_nan() {
        return f64::from_bits(GO_NAN);
    }
    if y == 0.0 {
        return copy_sign(if x >= 0.0 && !x.is_sign_negative() { 0.0 } else { PI }, y);
    }
    if x == 0.0 {
        return copy_sign(PI2, y);
    }
    if x.is_infinite() {
        let result = if x > 0.0 {
            if y.is_infinite() { PI4 } else { 0.0 }
        } else if y.is_infinite() {
            PI3_OVER_4
        } else {
            PI
        };
        return copy_sign(result, y);
    }
    if y.is_infinite() {
        return copy_sign(PI2, y);
    }

    // Use Go's quotient and its comparison, not y's sign. They can
    // differ when the quotient has rounded to a signed zero.
    let q = atan(y / x);
    if x < 0.0 {
        if q <= 0.0 { q + PI } else { q - PI }
    } else {
        q
    }
}
