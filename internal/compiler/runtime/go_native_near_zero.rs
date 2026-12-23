// Rust port of the selected Go 1.26.3 non-s390x Expm1, Log1p, and
// the Log1p-based Atanh and inverse hyperbolic kernels. See GO-STOCK-NEAR-ZERO.txt for notices.
#![cfg_attr(test, allow(dead_code))]

#[cfg(not(all(target_arch = "x86_64", target_os = "linux", target_env = "gnu", not(target_feature = "fma"))))]
compile_error!("native stock near-zero math requires Linux/amd64-v1 without fused operations");

const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);
const LN_2_HI: f64 = f64::from_bits(0x3fe6_2e42_fee0_0000);
const LN_2_LO: f64 = f64::from_bits(0x3dea_39ef_3579_3c76);
const TWO_NEG_54: f64 = f64::from_bits(0x3c90_0000_0000_0000);

const EXP_OVERFLOW: f64 = f64::from_bits(0x4086_2e42_fefa_39ef);
const FIFTY_SIX_LN_2: f64 = f64::from_bits(0x4043_687a_9f1a_f2b1);
const THREE_HALF_LN_2: f64 = f64::from_bits(0x3ff0_a2b2_3f3b_ab73);
const HALF_LN_2: f64 = f64::from_bits(0x3fd6_2e42_fefa_39ef);
const INV_LN_2: f64 = f64::from_bits(0x3ff7_1547_652b_82fe);
const EXP_COEFF: [f64; 5] = [
    f64::from_bits(0xbfa1_1111_1111_10f4),
    f64::from_bits(0x3f5a_01a0_19fe_5585),
    f64::from_bits(0xbf14_ce19_9eaa_dbb7),
    f64::from_bits(0x3ed0_cfca_86e6_5239),
    f64::from_bits(0xbe8a_fdb7_6e09_c32d),
];

// Use the actual Go constant declarations, not the rounded hex hints in
// those comments: the boundary snippets differ by a binary64 ulp or two.
const SQRT_2_MINUS_1: f64 = f64::from_bits(0x3fda_8279_99fc_ef32);
const SQRT_2_HALF_MINUS_1: f64 = f64::from_bits(0xbfd2_bec3_3301_8867);
const TWO_NEG_29: f64 = f64::from_bits(0x3e20_0000_0000_0000);
const TWO_NEG_28: f64 = f64::from_bits(0x3e30_0000_0000_0000);
const TWO_53: f64 = f64::from_bits(0x4340_0000_0000_0000);
const LOG_COEFF: [f64; 7] = [
    f64::from_bits(0x3fe5_5555_5555_5593),
    f64::from_bits(0x3fd9_9999_9997_fa04),
    f64::from_bits(0x3fd2_4924_9422_9359),
    f64::from_bits(0x3fcc_71c5_1d8e_78af),
    f64::from_bits(0x3fc7_4664_96cb_03de),
    f64::from_bits(0x3fc3_9a09_d078_c69f),
    f64::from_bits(0x3fc2_f112_df3e_5244),
];

fn kernel_poly<const N: usize>(x: f64, coeff: [f64; N]) -> f64 {
    let mut r = coeff[N - 1];
    for i in (0..N-1).rev() {
        r = coeff[i] + x * r;
    }
    r
}

fn shift_exponent(value: f64, k: i32) -> f64 {
    // The stock reduction forms this field with Go uint64 arithmetic,
    // including when k is negative.
    f64::from_bits(value.to_bits().wrapping_add((k as u64) << 52))
}

pub(crate) fn expm1(mut x: f64) -> f64 {
    if x == f64::INFINITY || x.is_nan() {
        return x;
    }
    if x == f64::NEG_INFINITY {
        return -1.0;
    }
    let negative = x < 0.0;
    let magnitude = if negative { -x } else { x };
    if magnitude >= FIFTY_SIX_LN_2 {
        if negative {
            return -1.0;
        }
        if magnitude >= EXP_OVERFLOW {
            return f64::INFINITY;
        }
    }

    let (k, correction) = if magnitude > HALF_LN_2 {
        let (k, hi, lo) = if magnitude < THREE_HALF_LN_2 {
            if negative { (-1, x + LN_2_HI, -LN_2_LO) } else { (1, x - LN_2_HI, LN_2_LO) }
        } else {
            let adjusted = INV_LN_2 * x;
            let k = (if negative { adjusted - 0.5 } else { adjusted + 0.5 }) as i32;
            (k, x - f64::from(k)*LN_2_HI, f64::from(k)*LN_2_LO)
        };
        x = hi - lo;
        (k, (hi - x) - lo)
    } else if magnitude < TWO_NEG_54 {
        return x;
    } else {
        (0, 0.0)
    };

    let hx = 0.5 * x;
    let hs = x * hx;
    let poly = 1.0 + hs * kernel_poly(hs, EXP_COEFF);
    let t = 3.0 - poly * hx;
    let err = hs * ((poly - t) / (6.0 - x * t));
    if k == 0 {
        return x - (x * err - hs);
    }
    let err = (x * (err - correction) - correction) - hs;
    if k == -1 {
        return 0.5 * (x - err) - 0.5;
    }
    if k == 1 {
        if x < -0.25 {
            return -2.0 * (err - (x + 0.5));
        }
        return 1.0 + 2.0 * (x - err);
    }
    if k <= -2 || k > 56 {
        return shift_exponent(1.0 - (err - x), k) - 1.0;
    }
    if k < 20 {
        let t = f64::from_bits(0x3ff0_0000_0000_0000u64 - (0x0020_0000_0000_0000u64 >> k));
        return shift_exponent(t - (err - x), k);
    }
    let t = f64::from_bits(((1023 - k) as u64) << 52);
    let reduced = x - (err + t);
    shift_exponent(reduced + 1.0, k)
}

pub(crate) fn log1p(x: f64) -> f64 {
    if x < -1.0 || x.is_nan() {
        return GO_NAN;
    }
    if x == -1.0 {
        return f64::NEG_INFINITY;
    }
    if x == f64::INFINITY {
        return f64::INFINITY;
    }
    let magnitude = x.abs();
    let (f, k, mantissa, correction) = if magnitude < SQRT_2_MINUS_1 && magnitude < TWO_NEG_29 {
        if magnitude < TWO_NEG_54 {
            return x;
        }
        return x - (x * x) * 0.5;
    } else if magnitude < SQRT_2_MINUS_1 && x > SQRT_2_HALF_MINUS_1 {
        (x, 0, 1u64, 0.0)
    } else {
        let (u, c) = if magnitude < TWO_53 {
            let u = 1.0 + x;
            let shift = (u.to_bits() >> 52) as i32 - 1023;
            let c = if shift > 0 { 1.0 - (u - x) } else { x - (u - 1.0) };
            (u, c / u)
        } else {
            (x, 0.0)
        };
        let word = u.to_bits();
        let k = (word >> 52) as i32 - 1023;
        let mut bits = word & 0x000f_ffff_ffff_ffff;
        let (v, next) = if bits < 0x0006_a09e_667f_3bcd {
            (f64::from_bits(bits | 0x3ff0_0000_0000_0000), k)
        } else {
            let normalized = f64::from_bits(bits | 0x3fe0_0000_0000_0000);
            bits = (0x0010_0000_0000_0000 - bits) >> 2;
            (normalized, k + 1)
        };
        (v - 1.0, next, bits, c)
    };

    let hf = 0.5 * f * f;
    let kf = f64::from(k);
    if mantissa == 0 {
        if f == 0.0 {
            return if k == 0 { 0.0 } else { kf * LN_2_HI + (correction + kf * LN_2_LO) };
        }
        let r = hf * (1.0 - 0.66666666666666666 * f);
        if k == 0 {
            return f - r;
        }
        return kf * LN_2_HI - ((r - (kf * LN_2_LO + correction)) - f);
    }
    let s = f / (2.0 + f);
    let z = s * s;
    let r = z * kernel_poly(z, LOG_COEFF);
    if k == 0 {
        return f - (hf - s * (hf + r));
    }
    kf * LN_2_HI - ((hf - (s * (hf + r) + (kf * LN_2_LO + correction))) - f)
}

pub(crate) fn atanh(x: f64) -> f64 {
    if !(-1.0..=1.0).contains(&x) {
        return GO_NAN; // The stock out-of-domain rule includes NaN.
    }
    if x == 1.0 {
        return f64::INFINITY;
    }
    if x == -1.0 {
        return f64::NEG_INFINITY;
    }
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    let y = if x < TWO_NEG_28 {
        x
    } else if x < 0.5 {
        let doubled = x + x;
        0.5 * log1p(doubled + doubled * x / (1.0 - x))
    } else {
        0.5 * log1p((x + x) / (1.0 - x))
    };
    if negative { -y } else { y }
}

const INV_HYPER_LN_2: f64 = f64::from_bits(0x3fe6_2e42_fefa_39ef);
const INV_HYPER_LARGE: f64 = f64::from_bits(0x41b0_0000_0000_0000);
pub(crate) fn asinh(x: f64, log: impl Fn(f64) -> f64) -> f64 {
    if !x.is_finite() {
        return x;
    }
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    let y = if x > INV_HYPER_LARGE {
        log(x) + INV_HYPER_LN_2
    } else if x > 2.0 {
        log(2.0 * x + 1.0 / ((x * x + 1.0).sqrt() + x))
    } else if x < TWO_NEG_28 {
        x
    } else {
        log1p(x + x * x / (1.0 + (1.0 + x * x).sqrt()))
    };
    if negative { -y } else { y }
}

pub(crate) fn acosh(x: f64, log: impl Fn(f64) -> f64) -> f64 {
    if x < 1.0 || x.is_nan() {
        return GO_NAN;
    }
    if x == 1.0 {
        return 0.0;
    }
    if x >= INV_HYPER_LARGE {
        return log(x) + INV_HYPER_LN_2;
    }
    if x > 2.0 {
        return log(2.0 * x - 1.0 / (x + (x * x - 1.0).sqrt()));
    }
    let t = x - 1.0;
    log1p(t + (2.0 * t + t * t).sqrt())
}

// Cbrt uses the stock integer-bit seed and one rounded Newton
// correction. No f64::cbrt or platform libm choice is substituted.
pub(crate) fn cbrt(x: f64) -> f64 {
    if x == 0.0 || !x.is_finite() {
        return x;
    }
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    let mut t = if x < f64::MIN_POSITIVE {
        let scaled = f64::from_bits(0x4350_0000_0000_0000) * x; // 2^54
        f64::from_bits(scaled.to_bits() / 3 + (696_219_795u64 << 32))
    } else {
        f64::from_bits(x.to_bits() / 3 + (715_094_163u64 << 32))
    };
    let r = t * t / x;
    let s = f64::from_bits(0x3fe1_5f15_f15f_15f1) + r * t;
    let correction = f64::from_bits(0x3fd6_db6d_b6db_6db7)
        + f64::from_bits(0x3ff9_b6db_6db6_db6e)
            / (s + f64::from_bits(0x3ff6_a0ea_0ea0_ea0f)
                + f64::from_bits(0xbfe6_91de_2532_c834) / s);
    t *= correction;
    t = f64::from_bits((t.to_bits() & (0x0f_ffff_fffc_u64 << 28)) + (1u64 << 30));
    let s = t * t;
    let r = x / s;
    let w = t + t;
    let r = (r - t) / (w + r);
    let result = t + t * r;
    if negative { -result } else { result }
}
