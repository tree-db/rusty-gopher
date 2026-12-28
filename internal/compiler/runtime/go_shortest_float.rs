
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in LICENSE-Go. This is a narrow Rust adaptation of Go 1.26.3's
// internal/strconv/ftoadbox.go, selected only for shortest decimal output.

fn go_short_dbox_trim(mut digits: u64, mut power: i32) -> (u64, i32) {
    while digits != 0 && digits % 10 == 0 {
        digits /= 10;
        power += 1;
    }
    (digits, power)
}

fn go_short_dbox_power(k: i32, e: i32) -> ((u64, u64), u32) {
    (GO_SHORTEST_FLOAT_DBOX_TABLE[(k + 348) as usize], (e + ((k * 108853) >> 15)) as u32)
}

fn go_short_dbox_power32(k: i32, e: i32) -> (u64, u32) {
    let ((hi, _), beta) = go_short_dbox_power(k, e);
    (hi.wrapping_add(u64::from(!(0..=27).contains(&k))), beta)
}

fn go_short_dbox_power64(k: i32, e: i32) -> ((u64, u64), u32) {
    let ((hi, lo), beta) = go_short_dbox_power(k, e);
    ((hi, lo.wrapping_add(u64::from(!(0..=55).contains(&k)))), beta)
}

fn go_short_dbox_parity32(n: u32, power: u64, beta: u32) -> (bool, bool) {
    let product = u64::from(n).wrapping_mul(power);
    ((product >> (64 - beta)) & 1 != 0, (product >> (32 - beta)) as u32 == 0)
}

// Full 64-by-128 multiplication in three 64-bit words. The intermediate
// sum is at most (2^64-1)^2 + (2^64-1); it fits in u128.
fn go_short_dbox_mul64(n: u64, power: (u64, u64)) -> (u64, u64, u64) {
    let lo = u128::from(n) * u128::from(power.1);
    let hi = u128::from(n) * u128::from(power.0) + (lo >> 64);
    ((hi >> 64) as u64, hi as u64, lo as u64)
}

fn go_short_dbox_parity64(n: u64, power: (u64, u64), beta: u32) -> (bool, bool) {
    let (_, mid, lo) = go_short_dbox_mul64(n, power);
    ((mid >> (64 - beta)) & 1 != 0, ((mid << beta) | (lo >> (64 - beta))) == 0)
}

fn go_short_dbox_short32(m: u32, e: i32, denorm: bool) -> (u64, i32) {
    if m == 1 << 23 && !denorm {
        // Asymmetric shorter interval at normal powers of two. Preserve
        // Go's exact conditional rounding; general ties-to-even differs.
        let k = -((e * 631305 - 261663) >> 21);
        let (p, beta) = go_short_dbox_power32(k, e);
        let mut xi = ((p - (p >> 25)) >> (40 - beta)) as u32;
        let zi = (p.wrapping_add(p >> 24) >> (40 - beta)) as u32;
        if e != 2 && e != 3 { xi += 1; }
        let q = zi / 10;
        if xi <= 10 * q { return go_short_dbox_trim(u64::from(q), -k + 1); }
        let mut rounded = ((p >> (39 - beta)) as u32 + 1) / 2;
        if e == -77 && rounded % 2 != 0 { rounded -= 1; }
        else if rounded < xi { rounded += 1; }
        return (u64::from(rounded), -k);
    }
    let k = -((e * 78913) >> 18);
    let (p, beta) = go_short_dbox_power32(1 + k, e);
    let u = ((m * 2 + 1) << beta) as u128;
    let hi = ((u * u128::from(p)) >> 32) as u64;
    let zi = (hi >> 32) as u32;
    let exact = hi as u32 == 0;
    let (mut s, mut r) = (zi / 100, zi % 100);
    let delta = (p >> (63 - beta)) as u32;
    if r < delta {
        if r != 0 || !exact || m % 2 == 0 {
            return go_short_dbox_trim(u64::from(s), -k + 1);
        }
        s -= 1;
        r = 100;
    } else if r == delta {
        let (parity, exact) = go_short_dbox_parity32(m * 2 - 1, p, beta);
        if parity || (exact && m % 2 == 0) {
            return go_short_dbox_trim(u64::from(s), -k + 1);
        }
    }
    let d = r + 5 - delta / 2;
    let mut rounded = 10 * s + d / 10;
    if d % 10 == 0 {
        let (parity, exact) = go_short_dbox_parity32(m * 2, p, beta);
        if parity != (d.wrapping_sub(5) % 2 != 0) || (exact && rounded % 2 != 0) {
            rounded -= 1;
        }
    }
    (u64::from(rounded), -k)
}

fn go_short_dbox_short64(m: u64, e: i32, denorm: bool) -> (u64, i32) {
    if m == 1 << 52 && !denorm {
        let k = -((e * 631305 - 261663) >> 21);
        let ((p, _), beta) = go_short_dbox_power64(k, e);
        let mut xi = (p - (p >> 54)) >> (11 - beta);
        let zi = p.wrapping_add(p >> 53) >> (11 - beta);
        if e != 2 && e != 3 { xi += 1; }
        let q = zi / 10;
        if xi <= 10 * q { return go_short_dbox_trim(q, -k + 1); }
        let mut rounded = ((p >> (10 - beta)) + 1) / 2;
        if e == -77 && rounded % 2 != 0 { rounded -= 1; }
        else if rounded < xi { rounded += 1; }
        return (rounded, -k);
    }
    let k = -((e * 78913) >> 18);
    let (p, beta) = go_short_dbox_power64(2 + k, e);
    let (zi, fraction, _) = go_short_dbox_mul64((m * 2 + 1) << beta, p);
    let (mut s, mut r) = (zi / 1000, (zi % 1000) as u32);
    let delta = (p.0 >> (63 - beta)) as u32;
    if r < delta {
        if r != 0 || fraction != 0 || m % 2 == 0 {
            return go_short_dbox_trim(s, -k + 1);
        }
        s -= 1;
        r = 1000;
    } else if r == delta {
        let (parity, exact) = go_short_dbox_parity64(m * 2 - 1, p, beta);
        if parity || (exact && m % 2 == 0) { return go_short_dbox_trim(s, -k + 1); }
    }
    let d = r + 50 - delta / 2;
    let mut rounded = 10 * s + u64::from(d / 100);
    if d % 100 == 0 {
        let (parity, exact) = go_short_dbox_parity64(m * 2, p, beta);
        if parity != (d.wrapping_sub(50) % 2 != 0) || (exact && rounded % 2 != 0) {
            rounded -= 1;
        }
    }
    (rounded, -k)
}

#[derive(Clone, Copy)]
enum GoShortestLayout { General, Fixed, ScientificLower, ScientificUpper }

fn go_short_dbox_write(out: &mut Vec<u8>, neg: bool, mantissa: u64, power: i32, layout: GoShortestLayout) {
    use std::io::Write as _;
    if neg { out.push(b'-'); }
    let digits = mantissa.to_string();
    let ds = digits.as_bytes();
    let place = ds.len() as i32 + power;
    let exp = place - 1;
    // General notation switches at the Go shortest cutoffs; fixed always
    // pads with zeros, scientific always emits the exponent.
    if matches!(layout, GoShortestLayout::Fixed) || (matches!(layout, GoShortestLayout::General) && (-4..6).contains(&exp)) {
        if place <= 0 {
            out.extend_from_slice(b"0.");
            out.extend(std::iter::repeat_n(b'0', (-place) as usize));
            out.extend_from_slice(ds);
        } else {
            let place = place as usize;
            if place >= ds.len() {
                out.extend_from_slice(ds);
                out.extend(std::iter::repeat_n(b'0', place - ds.len()));
            } else {
                out.extend_from_slice(&ds[..place]);
                out.push(b'.');
                out.extend_from_slice(&ds[place..]);
            }
        }
    } else {
        out.push(ds[0]);
        if ds.len() > 1 { out.push(b'.'); out.extend_from_slice(&ds[1..]); }
        if matches!(layout, GoShortestLayout::ScientificUpper) {
            write!(out, "E{}{:02}", if exp < 0 {'-'} else {'+'}, exp.abs()).unwrap();
        } else {
            write!(out, "e{}{:02}", if exp < 0 {'-'} else {'+'}, exp.abs()).unwrap();
        }
    }
}

// Keep raw significant digits and decimal place separate from layout.
// Native AppendFloat needs them to preserve the original append boundaries.
enum GoShortestDecimal {
    Special(&'static [u8]),
    Finite { neg: bool, digits: u64, power: i32 },
}

fn go_shortest_decimal_f32(x: f32) -> GoShortestDecimal {
    let bits = x.to_bits();
    let neg = bits >> 31 != 0;
    let biased = ((bits >> 23) & 0xff) as i32;
    let frac = bits & ((1 << 23) - 1);
    if biased == 0xff {
        return GoShortestDecimal::Special(if frac != 0 { b"NaN" } else if neg { b"-Inf" } else { b"+Inf" });
    }
    let (digits, power) = if biased == 0 && frac == 0 { (0, 0) }
        else { go_short_dbox_short32(frac | if biased == 0 {0} else {1 << 23}, biased.max(1) - 127 - 23, biased == 0) };
    GoShortestDecimal::Finite { neg, digits, power }
}

fn go_shortest_decimal_f64(x: f64) -> GoShortestDecimal {
    let bits = x.to_bits();
    let neg = bits >> 63 != 0;
    let biased = ((bits >> 52) & 0x7ff) as i32;
    let frac = bits & ((1 << 52) - 1);
    if biased == 0x7ff {
        return GoShortestDecimal::Special(if frac != 0 { b"NaN" } else if neg { b"-Inf" } else { b"+Inf" });
    }
    let (digits, power) = if biased == 0 && frac == 0 { (0, 0) }
        else { go_short_dbox_short64(frac | if biased == 0 {0} else {1 << 52}, biased.max(1) - 1023 - 52, biased == 0) };
    GoShortestDecimal::Finite { neg, digits, power }
}

fn append_go_shortest_layout(out: &mut Vec<u8>, value: GoShortestDecimal, layout: GoShortestLayout) {
    match value {
        GoShortestDecimal::Special(bytes) => out.extend_from_slice(bytes),
        GoShortestDecimal::Finite { neg, digits, power } => go_short_dbox_write(out, neg, digits, power, layout),
    }
}

pub(crate) fn append_go_shortest_f32(out: &mut Vec<u8>, x: f32) {
    append_go_shortest_layout(out, go_shortest_decimal_f32(x), GoShortestLayout::General);
}

pub(crate) fn append_go_shortest_f64(out: &mut Vec<u8>, x: f64) {
    append_go_shortest_layout(out, go_shortest_decimal_f64(x), GoShortestLayout::General);
}

pub(crate) fn append_go_shortest_fixed_f64(out: &mut Vec<u8>, x: f64) {
    append_go_shortest_layout(out, go_shortest_decimal_f64(x), GoShortestLayout::Fixed);
}

pub(crate) fn format_stock_shortest_float(x: f64, mode: u8, bits: u8) -> Vec<u8> {
    let value = match bits {
        32 => go_shortest_decimal_f32(x as f32),
        64 => go_shortest_decimal_f64(x),
        _ => unreachable!("unproved stock shortest float width"),
    };
    let layout = match mode {
        b'e' => GoShortestLayout::ScientificLower,
        b'E' => GoShortestLayout::ScientificUpper,
        b'g' => GoShortestLayout::General,
        _ => unreachable!("unproved stock shortest float layout"),
    };
    let mut out = Vec::new();
    append_go_shortest_layout(&mut out, value, layout);
    out
}
