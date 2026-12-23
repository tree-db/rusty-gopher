// Derived from pinned Go 1.26.3 math/erf.go. The exact Go amd64 branch uses
// these split binary64 expressions and passes both tail arguments to math.Exp.
// This module takes the already selected Exp provider; it never picks one.
//
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
// Developed at SunPro, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this software is freely
// granted, provided that this notice is preserved.
//
// Copyright 2009 The Go Authors.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//    * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//    * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//    * Neither the name of Google LLC nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

const ERX: f64 = f64::from_bits(0x3feb_0ac1_6000_0000);
const EFX: f64 = f64::from_bits(0x3fc0_6eba_8214_db69);
const EFX_EIGHT: f64 = f64::from_bits(0x3ff0_6eba_8214_db69);
const VERY_TINY: f64 = f64::from_bits(0x0080_0000_0000_0000);
const SMALL: f64 = f64::from_bits(0x3e30_0000_0000_0000); // 2^-28
const TINY: f64 = f64::from_bits(0x3c70_0000_0000_0000); // 2^-56
const TAIL_SPLIT: f64 = f64::from_bits(0x4006_db6d_b6db_6db7); // typed binary64 1/0.35
const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);

const SMALL_P: [f64; 5] = [
    f64::from_bits(0x3fc0_6eba_8214_db68),
    f64::from_bits(0xbfd4_cd7d_691c_b913),
    f64::from_bits(0xbf9d_2a51_dbd7_194f),
    f64::from_bits(0xbf77_a291_2366_68e4),
    f64::from_bits(0xbef8_ead6_1200_16ac),
];
const SMALL_Q: [f64; 6] = [
    1.0,
    f64::from_bits(0x3fd9_7779_cdda_dc09),
    f64::from_bits(0x3fb0_a54c_5536_ceba),
    f64::from_bits(0x3f74_d022_c4d3_6b0f),
    f64::from_bits(0x3f21_5dc9_221c_1a10),
    f64::from_bits(0xbed0_9c43_42a2_6120),
];
const MIDDLE_P: [f64; 7] = [
    f64::from_bits(0xbf63_59b8_bef7_7538),
    f64::from_bits(0x3fda_8d00_ad92_b34d),
    f64::from_bits(0xbfd7_d240_fbb8_c3f1),
    f64::from_bits(0x3fd4_5fca_8051_20e4),
    f64::from_bits(0xbfbc_6398_3d3e_28ec),
    f64::from_bits(0x3fa2_2a36_5997_95eb),
    f64::from_bits(0xbf61_bf38_0a96_073f),
];
const MIDDLE_Q: [f64; 7] = [
    1.0,
    f64::from_bits(0x3fbb_3e66_18ee_e323),
    f64::from_bits(0x3fe1_4af0_92eb_6f33),
    f64::from_bits(0x3fb2_635c_d99f_e9a7),
    f64::from_bits(0x3fc0_2660_e763_351f),
    f64::from_bits(0x3f8b_edc2_6b51_dd1c),
    f64::from_bits(0x3f88_8b54_5735_151d),
];
const TAIL_A_P: [f64; 8] = [
    f64::from_bits(0xbf84_3412_600d_6435),
    f64::from_bits(0xbfe6_3416_e4ba_7360),
    f64::from_bits(0xc025_1e04_41b0_e726),
    f64::from_bits(0xc04f_300a_e4cb_a38d),
    f64::from_bits(0xc064_4cb1_8428_2266),
    f64::from_bits(0xc067_135c_ebcc_abb2),
    f64::from_bits(0xc054_5265_57e4_d2f2),
    f64::from_bits(0xc023_a0ef_c69a_c25c),
];
const TAIL_A_Q: [f64; 9] = [
    1.0,
    f64::from_bits(0x4033_a6b9_bd70_7687),
    f64::from_bits(0x4061_350c_526a_e721),
    f64::from_bits(0x407b_290d_d58a_1a71),
    f64::from_bits(0x4084_2b19_21ec_2868),
    f64::from_bits(0x407a_d021_5770_0314),
    f64::from_bits(0x405b_28a3_ee48_ae2c),
    f64::from_bits(0x401a_47ef_8e48_4a93),
    f64::from_bits(0xbfae_eff2_ee74_9a62),
];
const TAIL_B_P: [f64; 7] = [
    f64::from_bits(0xbf84_3412_39e8_6f4a),
    f64::from_bits(0xbfe9_93ba_70c2_85de),
    f64::from_bits(0xc031_c209_555f_995a),
    f64::from_bits(0xc064_145d_43c5_ed98),
    f64::from_bits(0xc083_ec88_1375_f228),
    f64::from_bits(0xc090_0461_6a2e_5992),
    f64::from_bits(0xc07e_384e_9bdc_383f),
];
const TAIL_B_Q: [f64; 8] = [
    1.0,
    f64::from_bits(0x403e_568b_261d_5190),
    f64::from_bits(0x4074_5cae_221b_9f0a),
    f64::from_bits(0x4098_02eb_189d_5118),
    f64::from_bits(0x40a8_ffb7_688c_246a),
    f64::from_bits(0x40a3_f219_cedf_3be6),
    f64::from_bits(0x407d_a874_e79f_e763),
    f64::from_bits(0xc036_70e2_4271_2d62),
];

#[inline]
fn polynomial(z: f64, terms: &[f64]) -> f64 {
    let (last, others) = terms.split_last().expect("private nonempty polynomial");
    let mut value = *last;
    for coefficient in others.iter().rev() {
        value = *coefficient + z * value;
    }
    value
}

#[inline]
fn small_ratio(x: f64) -> f64 {
    let z = x * x;
    polynomial(z, &SMALL_P) / polynomial(z, &SMALL_Q)
}

#[inline]
fn middle_ratio(x: f64) -> f64 {
    let z = x - 1.0;
    polynomial(z, &MIDDLE_P) / polynomial(z, &MIDDLE_Q)
}

#[inline]
fn tail_numerator(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    let z = f64::from_bits(x.to_bits() & 0xffff_ffff_0000_0000);
    let reciprocal = 1.0 / (x * x);
    let (p, q) = if x < TAIL_SPLIT {
        (polynomial(reciprocal, &TAIL_A_P), polynomial(reciprocal, &TAIL_A_Q))
    } else {
        (polynomial(reciprocal, &TAIL_B_P), polynomial(reciprocal, &TAIL_B_Q))
    };
    exp(-z * z - 0.5625) * exp((z - x) * (z + x) + p / q)
}

pub(crate) fn erf_with_exp(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    if x.is_nan() {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return 1.0;
    }
    if x == f64::NEG_INFINITY {
        return -1.0;
    }
    // This is an ordered comparison, not a sign-bit check: -0 stays -0.
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    if x < 0.84375 {
        let value = if x < SMALL {
            if x < VERY_TINY {
                0.125 * (8.0 * x + EFX_EIGHT * x)
            } else {
                x + EFX * x
            }
        } else {
            x + x * small_ratio(x)
        };
        return if negative { -value } else { value };
    }
    if x < 1.25 {
        let ratio = middle_ratio(x);
        return if negative { -ERX - ratio } else { ERX + ratio };
    }
    if x >= 6.0 {
        return if negative { -1.0 } else { 1.0 };
    }
    let numerator = tail_numerator(x, exp);
    if negative { numerator / x - 1.0 } else { 1.0 - numerator / x }
}

pub(crate) fn erfc_with_exp(x: f64, exp: impl Fn(f64) -> f64) -> f64 {
    if x.is_nan() {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return 0.0;
    }
    if x == f64::NEG_INFINITY {
        return 2.0;
    }
    let negative = x < 0.0;
    let x = if negative { -x } else { x };
    if x < 0.84375 {
        let value = if x < TINY {
            x
        } else {
            let product = x * small_ratio(x);
            if x < 0.25 { x + product } else { 0.5 + (product + (x - 0.5)) }
        };
        return if negative { 1.0 + value } else { 1.0 - value };
    }
    if x < 1.25 {
        let ratio = middle_ratio(x);
        return if negative { 1.0 + ERX + ratio } else { 1.0 - ERX - ratio };
    }
    if x < 28.0 {
        if negative && x > 6.0 {
            return 2.0;
        }
        let numerator = tail_numerator(x, exp);
        return if negative { 2.0 - numerator / x } else { numerator / x };
    }
    if negative { 2.0 } else { 0.0 }
}
