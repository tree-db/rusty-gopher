// Adapted from Go 1.26.3 math/exp.go, stock amd64 generic Exp2.
// The same go_ieee_scalar::ldexp module serves original direct Ldexp uses.

const LN_2_HI: f64 = f64::from_bits(0x3fe6_2e42_fee0_0000);
const LN_2_LO: f64 = f64::from_bits(0x3dea_39ef_3579_3c76);

pub(crate) fn exp2(x: f64) -> f64 {
    if x.is_nan() {
        return x;
    }
    if x > f64::from_bits(0x408f_ffff_ffff_ffff) {
        return f64::INFINITY;
    }
    if x < -1074.0 {
        return 0.0;
    }
    let k = if x > 0.0 { (x + 0.5) as i32 } else if x < 0.0 { (x - 0.5) as i32 } else { 0 };
    let residual = x - f64::from(k);
    let hi = residual * LN_2_HI;
    let lo = -residual * LN_2_LO;
    let reduced = hi - lo;
    let squared = reduced * reduced;
    let coefficients = [
        f64::from_bits(0x3fc5_5555_5555_5555),
        f64::from_bits(0xbf66_c16c_16be_bd93),
        f64::from_bits(0x3f11_566a_af25_de2c),
        f64::from_bits(0xbebb_bd41_c5d2_6bf1),
        f64::from_bits(0x3e66_3769_72be_a4d0),
    ];
    let correction = reduced - squared * (coefficients[0] + squared * (coefficients[1] + squared *
        (coefficients[2] + squared * (coefficients[3] + squared * coefficients[4]))));
    let rounded = 1.0 - ((lo - (reduced * correction) / (2.0 - correction)) - hi);
    crate::go_ieee_scalar::ldexp(rounded, i64::from(k))
}
