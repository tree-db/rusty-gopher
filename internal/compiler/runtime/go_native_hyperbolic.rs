// Based on Go 1.26.3 src/math/sinh.go and src/math/tanh.go (non-s390x).
// The caller supplies the exact startup-selected stock Exp provider.
const HALF_TANH_MAX_LOG: f64 = 0.5 * f64::from_bits(0x4056_01e6_78fc_457b);
const SINH_P: [f64; 4] = [
    f64::from_bits(0xc123_3fde_ba64_bb4f),
    f64::from_bits(0xc0f5_f38b_8605_d22d),
    f64::from_bits(0xc0a6_9c6c_36da_2dfb),
    f64::from_bits(0xc03a_4e3d_e854_0779),
];
const SINH_Q: [f64; 3] = [
    f64::from_bits(0xc123_3fde_ba64_bb4f),
    f64::from_bits(0x40cd_b796_3eae_91e1),
    f64::from_bits(0xc065_b5b9_fcd0_03bb),
];
const TANH_P: [f64; 3] = [
    f64::from_bits(0xbfee_dc5b_aafd_6f4b),
    f64::from_bits(0xc058_d26a_0e26_682d),
    f64::from_bits(0xc099_3ac0_3058_0563),
];
const TANH_Q: [f64; 3] = [
    f64::from_bits(0x405c_33f2_8a58_1b86),
    f64::from_bits(0x40a1_76fa_0e55_35fa),
    f64::from_bits(0x40b2_ec10_2442_040c),
];

fn quiet_input_nan(x: f64) -> f64 {
    f64::from_bits(x.to_bits() | 0x0008_0000_0000_0000)
}

pub(crate) fn sinh(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    if x.is_nan() {
        return quiet_input_nan(x);
    }
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    let y = if x > 21.0 {
        exp(x) * 0.5
    } else if x > 0.5 {
        let e = exp(x);
        (e - 1.0 / e) * 0.5
    } else {
        let sq = x * x;
        let p = SINH_P;
        let q = SINH_Q;
        let num = (((p[3] * sq + p[2]) * sq + p[1]) * sq + p[0]) * x;
        num / (((sq + q[2]) * sq + q[1]) * sq + q[0])
    };
    if negative { -y } else { y }
}

pub(crate) fn cosh(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    let x = x.abs();
    if x.is_nan() {
        return quiet_input_nan(x);
    }
    if x > 21.0 {
        return exp(x) * 0.5;
    }
    let e = exp(x);
    (e + 1.0 / e) * 0.5
}

pub(crate) fn tanh(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    if x.is_nan() {
        return quiet_input_nan(x);
    }
    let z = x.abs();
    if z > HALF_TANH_MAX_LOG {
        return if x < 0.0 { -1.0 } else { 1.0 };
    }
    if z >= 0.625 {
        let e = exp(2.0 * z);
        let y = 1.0 - 2.0 / (e + 1.0);
        return if x < 0.0 { -y } else { y };
    }
    if x == 0.0 {
        return x;
    }
    let sq = x * x;
    let p = TANH_P;
    let q = TANH_Q;
    x + x * sq * ((p[0] * sq + p[1]) * sq + p[2]) / (((sq + q[0]) * sq + q[1]) * sq + q[2])
}
