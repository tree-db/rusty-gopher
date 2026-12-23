// Selected Go1.26.3 Linux/amd64 port of math/gamma.go.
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

// Cephes Math Library Release 2.8:  June, 2000
// Copyright 1984, 1987, 1989, 1992, 2000 by Stephen L. Moshier
//
// The readme file at http://netlib.sandia.gov/cephes/ says:
//    Some software in this archive may be from the book _Methods and
// Programs for Mathematical Functions_ (Prentice-Hall or Simon & Schuster
// International, 1989) or from the Cephes Mathematical Library, a
// commercial product. In either event, it is copyrighted by the author.
// What you see here may be used freely but it comes with no support or
// guarantee.
//
//   The two known misprints in the book are repaired here in the
// source listings for the gamma function and the incomplete beta
// integral.
//
//   Stephen L. Moshier
//   moshier@na-net.ornl.gov

const GAMMA_P: [f64; 7] = [
    f64::from_bits(0x3f24_fcb8_3998_2153),
    f64::from_bits(0x3f53_84e3_e686_bfab),
    f64::from_bits(0x3f85_57cd_e9db_14b0),
    f64::from_bits(0x3fa8_63d9_18c4_23d3),
    f64::from_bits(0x3fca_8da9_dcae_7d31),
    f64::from_bits(0x3fdf_a137_3993_e312),
    f64::from_bits(0x3ff0_0000_0000_0000),
];

const GAMMA_Q: [f64; 8] = [
    f64::from_bits(0xbef8_487a_8400_d3af),
    f64::from_bits(0x3f41_ae8a_2915_2573),
    f64::from_bits(0xbf72_40e4_e750_b44a),
    f64::from_bits(0x3f88_31ed_5b1b_b117),
    f64::from_bits(0x3fa2_5779_e33f_de67),
    f64::from_bits(0xbfce_071a_9d42_87c2),
    f64::from_bits(0x3fb2_4944_c9cd_3c51),
    f64::from_bits(0x3ff0_0000_0000_0000),
];

const GAMMA_S: [f64; 5] = [
    f64::from_bits(0x3f49_cc72_592d_7293),
    f64::from_bits(0xbf2e_166b_27e6_1d7c),
    f64::from_bits(0xbf65_f726_07d4_4fd7),
    f64::from_bits(0x3f6c_71c7_1b98_c5fd),
    f64::from_bits(0x3fb5_5555_5555_5986),
];

const GO_NAN: f64 = f64::from_bits(0x7ff8_0000_0000_0001);
const EULER: f64 = 0.577_215_664_901_532_860_606_512_090_082_402_431_042_159_335_939_92;
const SQRT_TWO_PI: f64 = 2.506_628_274_631_000_502_417;

fn gamma_poly(x: f64, coeff: &[f64]) -> f64 {
    let (&first, rest) = coeff.split_first().expect("fixed nonempty Go gamma polynomial");
    rest.iter().fold(first, |value, coefficient| value * x + coefficient)
}

fn stirling(
    x: f64,
    exp: &impl Fn(f64) -> f64,
    pow: &impl Fn(f64, f64) -> f64,
) -> (f64, f64) {
    if x > 200.0 {
        return (f64::INFINITY, 1.0);
    }
    let inverse = 1.0 / x;
    let correction = 1.0 + inverse * gamma_poly(inverse, &GAMMA_S);
    let exp_x = exp(x);
    let (part1, part2) = if x > 143.01608 {
        let half = pow(x, 0.5 * x - 0.25);
        (half, half / exp_x)
    } else {
        (pow(x, x - 0.5) / exp_x, 1.0)
    };
    (part1, (SQRT_TWO_PI * correction) * part2)
}

fn small_gamma(x: f64, running: f64) -> f64 {
    if x == 0.0 {
        return f64::INFINITY;
    }
    running / ((1.0 + EULER * x) * x)
}

// The owner supplies the already certified stock math providers. For Exp
// and Pow these must refer to the same installed command mode or one exact
// selected test root's early snapshot. No fallback or ambient environment
// read is performed in this kernel.
pub(crate) fn gamma(
    mut x: f64,
    exp: impl Fn(f64) -> f64,
    pow: impl Fn(f64, f64) -> f64,
    sin: fn(f64) -> f64,
) -> f64 {
    if x.is_nan() || x == f64::NEG_INFINITY || (x < 0.0 && x.trunc() == x) {
        return GO_NAN;
    }
    if x == f64::INFINITY {
        return x;
    }
    if x == 0.0 {
        return if x.is_sign_negative() { f64::NEG_INFINITY } else { f64::INFINITY };
    }

    let magnitude = x.abs();
    let mut whole = magnitude.floor();
    if magnitude > 33.0 {
        if x >= 0.0 {
            let (p, q) = stirling(x, &exp, &pow);
            return p * q;
        }
        // A finite negative noninteger is within exact conversion range;
        // beyond 2^53 every finite representable binary64 is integral.
        let sign = if (whole as i64) & 1 == 0 { -1.0 } else { 1.0 };
        let mut frac = magnitude - whole;
        if frac > 0.5 {
            whole += 1.0;
            frac = magnitude - whole;
        }
        let reflected = magnitude * sin(std::f64::consts::PI * frac);
        if reflected == 0.0 {
            return if sign < 0.0 { f64::NEG_INFINITY } else { f64::INFINITY };
        }
        let (p, q) = stirling(magnitude, &exp, &pow);
        let abs_reflected = reflected.abs();
        let denominator = (abs_reflected * p) * q;
        let value = if denominator.is_infinite() {
            ((std::f64::consts::PI / abs_reflected) / p) / q
        } else {
            std::f64::consts::PI / denominator
        };
        return sign * value;
    }

    let mut running = 1.0;
    while x >= 3.0 {
        x -= 1.0;
        running *= x;
    }
    while x < 0.0 {
        if x > -1.0e-9 {
            return small_gamma(x, running);
        }
        running /= x;
        x += 1.0;
    }
    while x < 2.0 {
        if x < 1.0e-9 {
            return small_gamma(x, running);
        }
        running /= x;
        x += 1.0;
    }
    if x == 2.0 {
        return running;
    }
    x -= 2.0;
    (running * gamma_poly(x, &GAMMA_P)) / gamma_poly(x, &GAMMA_Q)
}
