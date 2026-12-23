// Port of selected pinned Go math algorithms. Source identities are recorded
// independently alongside this dormant provider; no import is enabled here.
// Copyright 2010 The Go Authors. All rights reserved.
// ====================================================
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunPro, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================
/* Go source BSD notice:
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/

// Derived from pinned Go1.26.3 math/lgamma.go. Use the same decimal
// coefficient values and operation grouping. Consumer supplies the stock
// trigonometric providers; this is not an approximation via host gamma.
use crate::go_ieee_scalar::modf;
use crate::go_native_log::log_amd64;

const A: [f64; 12] = [
    f64::from_bits(0x3fb3_c467_e37d_b0c8),
    f64::from_bits(0x3fd4_a34c_c4a6_0fad),
    f64::from_bits(0x3fb1_3e00_1a55_62a7),
    f64::from_bits(0x3f95_1322_ac92_547b),
    f64::from_bits(0x3f7e_404f_b68f_efe8),
    f64::from_bits(0x3f67_add8_ccb7_926b),
    f64::from_bits(0x3f53_8a94_116f_3f5d),
    f64::from_bits(0x3f40_b6c6_89b9_9c00),
    f64::from_bits(0x3f2c_f2ec_ed10_e54d),
    f64::from_bits(0x3f1c_5088_987d_fb07),
    f64::from_bits(0x3efa_7074_428c_fa52),
    f64::from_bits(0x3f07_858e_90a4_5837),
];

const R: [f64; 7] = [
    f64::from_bits(0x3ff0_0000_0000_0000),
    f64::from_bits(0x3ff6_45a7_62c4_ab74),
    f64::from_bits(0x3fe7_1a18_93d3_dcdc),
    f64::from_bits(0x3fc6_01ed_ccfb_df27),
    f64::from_bits(0x3f93_17ea_742e_d475),
    f64::from_bits(0x3f49_7dda_ca41_a95b),
    f64::from_bits(0x3ede_baf7_a5b3_8140),
];

const S: [f64; 7] = [
    f64::from_bits(0xbfb3_c467_e37d_b0c8),
    f64::from_bits(0x3fcb_848b_36e2_0878),
    f64::from_bits(0x3fd4_d98f_4f13_9f59),
    f64::from_bits(0x3fc2_bb9c_bee5_f2f7),
    f64::from_bits(0x3f9b_481c_7e93_9961),
    f64::from_bits(0x3f5e_26b6_7368_f239),
    f64::from_bits(0x3f00_bfec_dd17_e945),
];

const T: [f64; 15] = [
    f64::from_bits(0x3fde_f72b_c8ee_38a2),
    f64::from_bits(0xbfc2_e427_8dc6_c509),
    f64::from_bits(0x3fb0_8b42_94d5_419b),
    f64::from_bits(0xbfa0_c9a8_df35_b713),
    f64::from_bits(0x3f92_66e7_970a_f9ec),
    f64::from_bits(0xbf85_1f9f_ba91_ec6a),
    f64::from_bits(0x3f78_fce0_e370_e344),
    f64::from_bits(0xbf6e_2eff_b3e9_14d7),
    f64::from_bits(0x3f62_82d3_2e15_c915),
    f64::from_bits(0xbf56_fe8e_bf2d_1af1),
    f64::from_bits(0x3f4c_df0c_ef61_a8e9),
    f64::from_bits(0xbf41_a610_9c73_e0ec),
    f64::from_bits(0x3f34_af6d_6c0e_bbf7),
    f64::from_bits(0xbf34_7f24_ecc3_8c38),
    f64::from_bits(0x3f35_fd3e_e8c2_d3f4),
];

const U: [f64; 6] = [
    f64::from_bits(0xbfb3_c467_e37d_b0c8),
    f64::from_bits(0x3fe4_401e_8b00_5dff),
    f64::from_bits(0x3ff7_475c_d119_bd6f),
    f64::from_bits(0x3fef_4976_44ea_8450),
    f64::from_bits(0x3fcd_4eae_f601_0924),
    f64::from_bits(0x3f8b_678b_bf2b_ab09),
];

const V: [f64; 6] = [
    f64::from_bits(0x3ff0_0000_0000_0000),
    f64::from_bits(0x4003_a5d7_c2bd_619c),
    f64::from_bits(0x4001_0725_a42b_18f5),
    f64::from_bits(0x3fe8_9dfb_e450_50af),
    f64::from_bits(0x3fba_ae55_d653_7c88),
    f64::from_bits(0x3f6a_5abb_57d0_cf61),
];

const W: [f64; 7] = [
    f64::from_bits(0x3fda_cfe3_90c9_7d69),
    f64::from_bits(0x3fb5_5555_5555_553b),
    f64::from_bits(0xbf66_c16c_16b0_2e5c),
    f64::from_bits(0x3f4a_019f_98cf_38b6),
    f64::from_bits(0xbf43_80cb_8c0f_e741),
    f64::from_bits(0x3f4b_67ba_4cda_d5d1),
    f64::from_bits(0xbf5a_b89d_0b9e_43e4),
];

#[inline]
fn series(q: &[f64], first: usize, step: usize, value: f64) -> f64 {
    let last = first + ((q.len() - 1 - first) / step) * step;
    let mut sum = q[last];
    let mut i = last;
    while i != first {
        i -= step;
        sum = q[i] + value * sum;
    }
    sum
}

// The caller only uses a positive magnitude below 2^52. The original
// stock reduction of the inexact x modulo two is exact in this envelope.
fn reduced_sine(mut x: f64, sin: fn(f64) -> f64, cos: fn(f64) -> f64) -> f64 {
    const PI: f64 = std::f64::consts::PI;
    if x < 0.25 {
        return -sin(PI * x);
    }
    let (integer, frac) = modf(x);
    let odd = ((integer as u64) & 1) as f64;
    x = odd + frac;
    let quadrant = (x * 4.0) as i64;
    let angle = match quadrant {
        0 => sin(PI * x),
        1 | 2 => cos(PI * (0.5 - x)),
        3 | 4 => sin(PI * (1.0 - x)),
        5 | 6 => -cos(PI * (x - 1.5)),
        _ => sin(PI * (x - 2.0)),
    };
    -angle
}

pub(crate) fn lgamma(
    value: f64,
    sin: fn(f64) -> f64,
    cos: fn(f64) -> f64,
) -> (f64, i64) {
    const TWO52: f64 = f64::from_bits(0x4330_0000_0000_0000);
    const TWO58: f64 = f64::from_bits(0x4390_0000_0000_0000);
    const TINY: f64 = f64::from_bits(0x3b90_0000_0000_0000);
    const TC: f64 = f64::from_bits(0x3ff7_62d8_6356_be3f);
    const TC_MINUS_ONE: f64 = f64::from_bits(0x3fdd_8b61_8d5a_f8fc);
    const TF: f64 = f64::from_bits(0xbfbf_19b9_bcc3_8a42);
    const TT: f64 = f64::from_bits(0xbc50_c7ca_a48a_971f);
    if !value.is_finite() {
        return (value, 1);
    }
    if value == 0.0 {
        return (f64::INFINITY, 1);
    }

    let neg = value < 0.0;
    let x = value.abs();
    if x < TINY {
        return (-log_amd64(x), if neg { -1 } else { 1 });
    }
    let mut sign = 1;
    let reflection = if neg {
        if x >= TWO52 {
            return (f64::INFINITY, 1);
        }
        let t = reduced_sine(x, sin, cos);
        if t == 0.0 {
            return (f64::INFINITY, 1);
        }
        if t < 0.0 {
            sign = -1;
        }
        log_amd64(std::f64::consts::PI / (t * x).abs())
    } else {
        0.0
    };

    if x == 1.0 || x == 2.0 {
        return (0.0, sign);
    }
    let answer = if x < 2.0 {
        let (offset, y, interval) = if x <= 0.9 {
            // The four cuts and Tc-1 are Go untyped constant expressions.
            // Store their rounded values, not runtime binary64 re-evaluation.
            let offset = -log_amd64(x);
            if x >= f64::from_bits(0x3fe7_6987_d0ea_ed22) {
                (offset, 1.0 - x, 0)
            } else if x >= f64::from_bits(0x3fc8_8766_f1c0_2f69) {
                (offset, x - TC_MINUS_ONE, 1)
            } else {
                (offset, x, 2)
            }
        } else if x >= f64::from_bits(0x3ffb_b4c3_e875_7691) {
            (0.0, 2.0 - x, 0)
        } else if x >= f64::from_bits(0x3ff3_10ec_de38_05ed) {
            (0.0, x - TC, 1)
        } else {
            (0.0, x - 1.0, 2)
        };
        let correction = match interval {
            0 => {
                let z = y * y;
                let p = y * series(&A, 0, 2, z) + z * series(&A, 1, 2, z);
                p - 0.5 * y
            }
            1 => {
                let z = y * y;
                let w = z * y;
                let p1 = series(&T, 0, 3, w);
                let p2 = series(&T, 1, 3, w);
                let p3 = series(&T, 2, 3, w);
                TF + (z * p1 - (TT - w * (p2 + y * p3)))
            }
            _ => {
                let p = y * series(&U, 0, 1, y);
                let q = 1.0 + y * series(&V, 1, 1, y);
                -0.5 * y + p / q
            }
        };
        offset + correction
    } else if x < 8.0 {
        let i = x as u64;
        let y = x - i as f64;
        let p = y * series(&S, 0, 1, y);
        let q = 1.0 + y * series(&R, 1, 1, y);
        let mut answer = 0.5 * y + p / q;
        if i >= 3 {
            let mut product = 1.0;
            for j in (2..i).rev() {
                product *= y + j as f64;
            }
            answer += log_amd64(product);
        }
        answer
    } else if x < TWO58 {
        let t = log_amd64(x);
        let z = 1.0 / x;
        let y = z * z;
        let w = W[0] + z * (W[1] + y * series(&W, 2, 1, y));
        (x - 0.5) * (t - 1.0) + w
    } else {
        x * (log_amd64(x) - 1.0)
    };

    (if neg { reflection - answer } else { answer }, sign)
}
