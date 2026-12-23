// Port of the pinned Go1.26.3 Linux/amd64 math/log10.go and math/logb.go.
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

use crate::go_ieee_scalar::frexp;
use crate::go_native_log::log_amd64;

// Go rounds the exact untyped reciprocal of Ln10/Ln2 once to binary64.
// Do not divide rounded rustc f64 logarithm constants here.
const INV_LN10: f64 = f64::from_bits(0x3fdb_cb7b_1526_e50e);
const INV_LN2: f64 = f64::from_bits(0x3ff7_1547_652b_82fe);

pub(crate) fn log10(x: f64) -> f64 {
    log_amd64(x) * INV_LN10
}

pub(crate) fn log2(x: f64) -> f64 {
    let (fraction, exponent) = frexp(x);
    if fraction == 0.5 {
        return (exponent - 1) as f64;
    }
    // Stock Go Linux/amd64 v1 does not contract this ordinary multiply/add
    // into an FMA: its AMD64 compiler rule requires GOAMD64 >= 3.
    log_amd64(fraction) * INV_LN2 + exponent as f64
}

pub(crate) fn logb(x: f64) -> f64 {
    if x == 0.0 {
        return f64::NEG_INFINITY;
    }
    if x.is_infinite() {
        return f64::INFINITY;
    }
    if x.is_nan() {
        return x;
    }
    // The exponent of the absolute value is exactly Frexp's exponent
    // minus one, including Go's normalized subnormal inputs.
    (frexp(x).1 - 1) as f64
}
