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

// Notes for the generated provider: pinned Go1.26.3 Linux/amd64 math,
// using the operation order of log_amd64.s and exp_amd64.s and the ordinary
// Go pow sequence. A caller supplies the Go-compatible FMA dispatch choice;
// this module does not infer a process's startup CPU settings.
//
// The amd64 exponential approximation is Go's adaptation of Naoki
// Shibata's SLEEF algorithm. Source implementation lineage is recorded in
// the provider manifest and the Go BSD notice copied beside this runtime.

use crate::go_ieee_scalar::{frexp, ldexp, modf};

use crate::go_native_log::log_amd64;

const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);

#[derive(Clone, Copy)]
pub(crate) enum ExpArithmetic {
    Split,
    Fused,
}

impl ExpArithmetic {
    #[inline]
    fn prod_sum(self, x: f64, y: f64, z: f64) -> f64 {
        match self {
            Self::Split => x * y + z,
            Self::Fused => x.mul_add(y, z),
        }
    }
}

pub(crate) fn exp_amd64(value: f64, arithmetic: ExpArithmetic) -> f64 {
    if value == f64::NEG_INFINITY {
        return 0.0;
    }
    if !value.is_finite() {
        return value;
    }
    if value > 7.097_827_128_933_84e2 {
        return f64::INFINITY;
    }

    let scale = (value * 1.442_695_040_888_963_4).round_ties_even();
    // CVTSD2SL produces the indefinite signed word for overflowing inputs.
    // With the positive overflow handled above, it reaches the underflow
    // arm without overflowing the ordinary signed arithmetic here.
    let shift = if scale < i32::MIN as f64 || scale > i32::MAX as f64 {
        i32::MIN
    } else {
        scale as i32
    };
    let k = shift as f64;
    const LN_HI: f64 = 0.693_147_180_559_663;
    const LN_LO: f64 = 2.823_529_056_303_157_7e-13;
    let reduced = match arithmetic {
        ExpArithmetic::Split => (value - k * LN_HI) - k * LN_LO,
        ExpArithmetic::Fused => (-k).mul_add(LN_LO, (-k).mul_add(LN_HI, value)),
    } * 0.0625;

    const TERMS: [f64; 7] = [
        0.000_198_412_698_412_698_4,
        0.001_388_888_888_888_889,
        0.008_333_333_333_333_333,
        0.041_666_666_666_666_664,
        0.166_666_666_666_666_66,
        0.5,
        1.0,
    ];
    let mut poly = 0.000_024_801_587_301_587_3;
    for a in TERMS {
        poly = arithmetic.prod_sum(poly, reduced, a);
    }
    let mut f = reduced * poly;
    for _ in 0..3 {
        f *= f + 2.0;
    }
    f = arithmetic.prod_sum(f, f + 2.0, 1.0);

    let bias = shift + 1023;
    if bias >= 0x7ff {
        return f64::INFINITY;
    }
    if bias <= 0 {
        if bias < -52 {
            return 0.0;
        }
        f *= f64::from_bits(((bias + 1022) as u64) << 52);
        return f * f64::MIN_POSITIVE;
    }
    f * f64::from_bits((bias as u64) << 52)
}

// Supply a byte-accurate GODEBUG snapshot captured before any translated
// package initializer. Do not call this lazily on the current environment.
// Other Go runtime debug options and diagnostics belong to their own owner.
pub(crate) struct ExpStartupMode(ExpArithmetic);

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum ExpStartupRefusal {
    UnprovedCPUOptions,
    RequestedUnsupportedFeature,
}

impl ExpStartupMode {
    // This is the first statement in a sole selected closed Example.
    // The admitted scope has no Go package initialization.
    pub(crate) fn capture_example_start() -> Self {
        use std::os::unix::ffi::OsStrExt;
        let initial = std::env::var_os("GODEBUG");
        let bytes = initial.as_deref().map(|s| s.as_bytes()).unwrap_or(b"");
        Self::from_snapshot(bytes).expect("unsupported CPU options for the native stock math profile")
    }

    pub(crate) fn from_snapshot(godebug: &[u8]) -> Result<Self, ExpStartupRefusal> {
        // Rust's runtime x86 feature checks include the OS extended-state
        // requirement; Go also requires resulting AVX support for FMA.
        let avx = std::is_x86_feature_detected!("avx");
        let fma = avx && std::is_x86_feature_detected!("fma");
        Self::from_checked_hardware(godebug, avx, fma)
    }

    fn from_checked_hardware(godebug: &[u8], avx: bool, fma: bool) -> Result<Self, ExpStartupRefusal> {
        let mut want_avx = None;
        let mut want_fma = None;
        for field in godebug.split(|byte| *byte == b',') {
            if !field.starts_with(b"cpu.") {
                continue;
            }
            match field {
                b"cpu.all=off" => {
                    want_avx = Some(false);
                    want_fma = Some(false);
                }
                b"cpu.avx=on" => want_avx = Some(true),
                b"cpu.avx=off" => want_avx = Some(false),
                b"cpu.fma=on" => want_fma = Some(true),
                b"cpu.fma=off" => want_fma = Some(false),
                // GODEBUG cpu.all=on and other options can have observable
                // warnings and other effects. No compatibility fallback.
                _ => return Err(ExpStartupRefusal::UnprovedCPUOptions),
            }
        }

        let fma = avx && fma;
        if (want_avx == Some(true) && !avx) || (want_fma == Some(true) && !fma) {
            return Err(ExpStartupRefusal::RequestedUnsupportedFeature);
        }
        // Go records the final requested value and applies options after the
        // complete scan. Do not use a previously overridden virtual state as
        // if it were the underlying hardware capability.
        let enabled = want_avx.unwrap_or(avx) && want_fma.unwrap_or(fma);
        Ok(Self(if enabled { ExpArithmetic::Fused } else { ExpArithmetic::Split }))
    }

    pub(crate) fn exp(&self, x: f64) -> f64 {
        exp_amd64(x, self.0)
    }

    pub(crate) fn pow(&self, x: f64, y: f64) -> f64 {
        pow_amd64(x, y, self.0)
    }
}

fn odd_int(value: f64) -> bool {
    if value.abs() >= 9_007_199_254_740_992.0 {
        return false;
    }
    let (i, f) = modf(value);
    f == 0.0 && (i as i64) & 1 != 0
}

pub(crate) fn pow_amd64(x: f64, y: f64, arithmetic: ExpArithmetic) -> f64 {
    if y == 0.0 || x == 1.0 {
        return 1.0;
    }
    if y == 1.0 {
        return x;
    }
    if x.is_nan() || y.is_nan() {
        return GO_NAN;
    }
    if x == 0.0 {
        let negative = x.is_sign_negative() && odd_int(y);
        return if y < 0.0 {
            if negative { f64::NEG_INFINITY } else { f64::INFINITY }
        } else if negative {
            x
        } else {
            0.0
        };
    }
    if y.is_infinite() {
        return if x == -1.0 {
            1.0
        } else if (x.abs() < 1.0) == y.is_sign_positive() {
            0.0
        } else {
            f64::INFINITY
        };
    }
    if x.is_infinite() {
        if x.is_sign_negative() {
            return pow_amd64(-0.0, -y, arithmetic);
        }
        return if y < 0.0 { 0.0 } else { f64::INFINITY };
    }
    if y == 0.5 {
        return x.sqrt();
    }
    if y == -0.5 {
        return 1.0 / x.sqrt();
    }

    let (mut integer, mut frac) = modf(y.abs());
    if frac != 0.0 && x < 0.0 {
        return GO_NAN;
    }
    if integer >= 9_223_372_036_854_775_808.0 {
        return if x == -1.0 {
            1.0
        } else if (x.abs() < 1.0) == (y > 0.0) {
            0.0
        } else {
            f64::INFINITY
        };
    }
    let mut answer = 1.0;
    let mut exponent = 0i64;
    if frac != 0.0 {
        if frac > 0.5 {
            frac -= 1.0;
            integer += 1.0;
        }
        answer = exp_amd64(frac * log_amd64(x), arithmetic);
    }

    let (mut factor, mut power) = frexp(x);
    let mut count = integer as i64;
    while count != 0 {
        if !(-4096..=4096).contains(&power) {
            exponent += power;
            break;
        }
        if count & 1 != 0 {
            answer *= factor;
            exponent += power;
        }
        factor *= factor;
        power <<= 1;
        if factor < 0.5 {
            factor += factor;
            power -= 1;
        }
        count >>= 1;
    }
    if y < 0.0 {
        answer = 1.0 / answer;
        exponent = -exponent;
    }
    ldexp(answer, exponent)
}
