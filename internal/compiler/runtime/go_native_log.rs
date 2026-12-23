// Port of selected pinned Go math algorithms. Source identities are recorded
// independently alongside this dormant provider; no import is enabled here.
// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2010 The Go Authors. All rights reserved.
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

// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunPro, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.

// Pinned Go1.26.3 amd64 scalar logarithm. This does not depend on the
// FMA dispatch used by the separate exponential provider.
const SIGN: u64 = 1 << 63;
const INFINITY: u64 = 0x7ff0_0000_0000_0000;
const FRAC: u64 = (1 << 52) - 1;
const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);

pub(crate) fn log_amd64(value: f64) -> f64 {
    let bits = value.to_bits();
    if bits & !SIGN == 0 {
        return f64::NEG_INFINITY;
    }
    if bits & SIGN != 0 {
        return GO_NAN;
    }
    if bits >= INFINITY {
        return value;
    }

    // Preserve the pinned amd64 implementation's bit-based exponent split,
    // rather than substituting the portable Log path or host ln().
    let mut f = f64::from_bits((bits & FRAC) | 0x3fe0_0000_0000_0000);
    let mut k = ((bits >> 52) as i64 - 1022) as f64;
    if f <= f64::from_bits(0x3fe6_a09e_667f_3bcd) {
        k -= 1.0;
        f *= 2.0;
    }
    f -= 1.0;
    let z = f / (2.0 + f);
    let u = z * z;
    let v = u * u;
    const L: [f64; 7] = [
        f64::from_bits(0x3fe5_5555_5555_5593),
        f64::from_bits(0x3fd9_9999_9997_fa04),
        f64::from_bits(0x3fd2_4924_9422_9359),
        f64::from_bits(0x3fcc_71c5_1d8e_78af),
        f64::from_bits(0x3fc7_4664_96cb_03de),
        f64::from_bits(0x3fc3_9a09_d078_c69f),
        f64::from_bits(0x3fc2_f112_df3e_5244),
    ];
    let even = u * (L[0] + v * (L[2] + v * (L[4] + v * L[6])));
    let odd = v * (L[1] + v * (L[3] + v * L[5]));
    let half = (0.5 * f) * f;
    let inner = z * (half + (even + odd)) + k * f64::from_bits(0x3dea_39ef_3579_3c76);
    k * f64::from_bits(0x3fe6_2e42_fee0_0000) - ((half - inner) - f)
}
