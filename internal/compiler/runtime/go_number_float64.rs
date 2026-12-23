
// Copyright 2020, 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in LICENSE-Go. The Eisel-Lemire compatibility step below is adapted
// from Go 1.26.3 internal/strconv/atofeisel.go. It shares the authenticated
// pinned power table with the shortest decimal formatter.

// The checked lexer sees Go strconv syntax, not just JSON tokens. Keep the
// first significant digits and a sticky bit, rather than allocating storage
// proportional to the source. The two decimal-point positions distinguish
// Go's fast mantissa from its 800-digit decimal fallback.
struct GoFloatText {
    first: u64,
    digits: [u8; 800],
    kept: usize,
    extra: bool,
    fast_extra: bool,
    point: i64,
    power: i64,
    fast_kept: i64,
}

fn go_float_digit(b: u8, radix: u8) -> Option<u8> {
    let digit = match b {
        b'0'..=b'9' => b - b'0',
        b'a'..=b'f' => b - b'a' + 10,
        b'A'..=b'F' => b - b'A' + 10,
        _ => return None,
    };
    (digit < radix).then_some(digit)
}

fn go_float_digits(
    input: &[u8], at: &mut usize, radix: u8, mut previous: bool,
    mut digit: impl FnMut(u8),
) -> Option<usize> {
    let mut count = 0;
    while let Some(&b) = input.get(*at) {
        if let Some(d) = go_float_digit(b, radix) {
            digit(d);
            previous = true;
            count += 1;
        } else if b == b'_' {
            if !previous || !input.get(*at + 1).is_some_and(|&next| go_float_digit(next, radix).is_some()) {
                return None;
            }
            previous = false;
        } else {
            break;
        }
        *at += 1;
    }
    Some(count)
}

fn go_float_text(input: &[u8], radix: u8, mut at: usize) -> Option<GoFloatText> {
    let hexadecimal = radix == 16;
    let max_fast = if hexadecimal { 16 } else { 19 };
    let mut repr = GoFloatText {
        first: 0, digits: [0; 800], kept: 0, extra: false, fast_extra: false,
        point: 0, power: 0, fast_kept: 0,
    };
    let mut leading = 0i64;
    let mut significant = false;
    let mut read_significand = |digit: u8| {
        if !significant && digit == 0 {
            leading += 1;
            return;
        }
        significant = true;
        if repr.fast_kept < max_fast {
            repr.first = repr.first * u64::from(radix) + u64::from(digit);
            repr.fast_kept += 1;
        } else {
            repr.fast_extra |= digit != 0;
        }
        if repr.kept < repr.digits.len() {
            repr.digits[repr.kept] = b'0' + digit;
            repr.kept += 1;
        } else {
            repr.extra |= digit != 0;
        }
    };
    // Go permits an underscore just after a hexadecimal base prefix.
    let before = go_float_digits(input, &mut at, radix, hexadecimal, &mut read_significand)?;
    let after = if input.get(at) == Some(&b'.') {
        at += 1;
        go_float_digits(input, &mut at, radix, false, &mut read_significand)?
    } else {
        0
    };
    if before == 0 && after == 0 {
        return None;
    }
    let exponent_marker = if hexadecimal { b'p' } else { b'e' };
    if input.get(at).is_some_and(|b| b.to_ascii_lowercase() == exponent_marker) {
        at += 1;
        let negative = input.get(at) == Some(&b'-');
        if negative || input.get(at) == Some(&b'+') {
            at += 1;
        }
        let mut power = 0i64;
        let digits = go_float_digits(input, &mut at, 10, false, |digit| {
            // The pinned Go reader stops accumulating after crossing 10000,
            // but still consumes and validates every remaining exponent digit.
            if power < 10_000 {
                power = power * 10 + i64::from(digit);
            }
        })?;
        if digits == 0 {
            return None;
        }
        repr.power = if negative { -power } else { power };
    } else if hexadecimal {
        return None;
    }
    if at != input.len() {
        return None;
    }
    repr.point = (before as i64) - leading;
    Some(repr)
}

// Go's Eisel-Lemire acceptance affects very long strings: the exact slow
// decimal fallback has a fixed 800-digit representation. Use the same
// guarded acceptance before constructing that fallback. No table duplication.
fn go_float_try_fast(m: u64, exp: i64, negative: bool) -> Option<f64> {
    if !(-348..=347).contains(&exp) || m == 0 {
        return None;
    }
    let (p_hi, p_lo) = GO_SHORTEST_FLOAT_DBOX_TABLE[(exp + 348) as usize];
    let leading = m.leading_zeros();
    let m = m << leading;
    let mut e2 = ((exp * 108_853) >> 15) + 1 + 63 + 1023 - i64::from(leading);
    let x = u128::from(m) * u128::from(p_hi);
    let (mut high, mut low) = ((x >> 64) as u64, x as u64);
    if high & 0x1ff == 0x1ff && low.wrapping_add(m) < m {
        let y = u128::from(m) * u128::from(p_lo);
        let (new_low, carry) = low.overflowing_add((y >> 64) as u64);
        let new_high = high + u64::from(carry);
        if new_high & 0x1ff == 0x1ff && new_low == u64::MAX && (y as u64).wrapping_add(m) < m {
            return None;
        }
        high = new_high;
        low = new_low;
    }
    let msb = high >> 63;
    let mut f = high >> (9 + msb);
    e2 -= (1 ^ msb) as i64;
    if low == 0 && high & 0x1ff == 0 && f & 3 == 1 {
        return None;
    }
    f = (f + (f & 1)) >> 1;
    if f >> 53 != 0 {
        f >>= 1;
        e2 += 1;
    }
    if !(1..0x7ff).contains(&e2) {
        return None;
    }
    let bits = ((e2 as u64) << 52) | (f & ((1u64 << 52) - 1));
    Some(f64::from_bits(bits | (u64::from(negative) << 63)))
}

fn go_float_try_exact(m: u64, exp: i64, negative: bool) -> Option<f64> {
    if m >> 52 != 0 {
        return None;
    }
    const POW: [f64; 23] = [
        1., 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
        1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
    ];
    let v = if negative { -(m as f64) } else { m as f64 };
    if (-22..=0).contains(&exp) {
        return Some(v / POW[(-exp) as usize]);
    }
    if (1..=37).contains(&exp) {
        let v = v * POW[(exp - 22).max(0) as usize];
        if v.abs() <= 1e15 {
            return Some(v * POW[exp.min(22) as usize]);
        }
    }
    None
}

fn go_float_round_hex(m: u64, shift: i64, sticky: bool) -> u64 {
    if shift <= 0 {
        return m << ((-shift) as u32);
    }
    if shift > 64 {
        return 0;
    }
    let shift = shift as u32;
    let half = 1u64 << (shift - 1);
    let q = if shift < 64 { m >> shift } else { 0 };
    let low = m & (half | (half - 1));
    q + u64::from(low > half || low == half && (sticky || q & 1 != 0))
}

fn go_float_hex(x: &GoFloatText, sign: u64) -> f64 {
    let scale = x.point.saturating_sub(x.fast_kept).saturating_mul(4).saturating_add(x.power);
    let mut exp = scale.saturating_add(i64::from(63 - x.first.leading_zeros()));
    if exp > 1023 {
        return f64::from_bits(sign | f64::INFINITY.to_bits());
    }
    let subnormal = exp < -1022;
    let quantum: i64 = if subnormal { -1074 } else { exp - 52 };
    let mut f = go_float_round_hex(x.first, quantum.saturating_sub(scale), x.fast_extra);
    if subnormal {
        // A rounded subnormal can become the smallest normal number.
        return f64::from_bits(sign | f);
    }
    if f == 1u64 << 53 {
        f >>= 1;
        exp += 1;
    }
    if exp > 1023 {
        return f64::from_bits(sign | f64::INFINITY.to_bits());
    }
    f64::from_bits(sign | (((exp + 1023) as u64) << 52) | (f & ((1u64 << 52) - 1)))
}

pub(crate) fn parse_go_number_f64(input: &[u8]) -> (f64, Option<&'static [u8]>) {
    if input.eq_ignore_ascii_case(b"nan") {
        return (f64::from_bits(0x7ff8_0000_0000_0001), None);
    }
    let (skip, negative) = match input.first().copied() {
        Some(b'-') => (1, true),
        Some(b'+') => (1, false),
        _ => (0, false),
    };
    let sign = u64::from(negative) << 63;
    let unsigned = &input[skip..];
    if unsigned.eq_ignore_ascii_case(b"inf") || unsigned.eq_ignore_ascii_case(b"infinity") {
        return (f64::from_bits(sign | f64::INFINITY.to_bits()), None);
    }
    let hex = unsigned.get(..2).is_some_and(|prefix| prefix.eq_ignore_ascii_case(b"0x"));
    let Some(x) = go_float_text(input, if hex { 16 } else { 10 }, skip + if hex { 2 } else { 0 }) else {
        return (0.0, Some(b"invalid syntax"));
    };
    if x.first == 0 {
        return (f64::from_bits(sign), None);
    }
    let value = if hex {
        go_float_hex(&x, sign)
    } else {
        let fast_exp = x.point.saturating_add(x.power).saturating_sub(x.fast_kept);
        if !x.fast_extra {
            if let Some(f) = go_float_try_exact(x.first, fast_exp, negative) {
                return (f, None);
            }
        }
        if let Some(f) = go_float_try_fast(x.first, fast_exp, negative) {
            if !x.fast_extra || go_float_try_fast(x.first + 1, fast_exp, negative) == Some(f) {
                return (f, None);
            }
        }
        // Nearest-even conversion of the exact decimal fallback shape. A
        // binary64 midpoint requires fewer than 800 significant decimal
        // digits, so any positive tail after those digits is equivalent
        // for rounding. Encode Go's sticky bit as a single extra digit.
        let mut decimal = String::with_capacity(x.kept + 24);
        if negative {
            decimal.push('-');
        }
        decimal.push_str(std::str::from_utf8(&x.digits[..x.kept]).expect("checked ASCII decimal digits"));
        if x.extra {
            decimal.push('1');
        }
        let tail = if x.extra { 1 } else { 0 };
        let pow = x.point.min(800).saturating_add(x.power).saturating_sub(x.kept as i64 + tail).clamp(-4_000, 4_000);
        decimal.push('e');
        decimal.push_str(&pow.to_string());
        decimal.parse::<f64>().expect("valid decimal with a bounded exponent")
    };
    if value.is_infinite() {
        (value, Some(b"value out of range"))
    } else {
        (value, None)
    }
}
