//! Pure stock strconv.ParseUint numeric core for the generic typed IR.
//! Behavior follows Go 1.26.3 src/internal/strconv/atoi.go (Go Authors,
//! BSD-style LICENSE-Go), with Rust checked unsigned arithmetic.
//! This module does not itself create Go error/interface values. The
//! canonical exported strconv.NumError and its live Err field and
//! singleton causes must be supplied by the actual typed provider.

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum ParseUintFault {
    Syntax,
    Range,
    Base(i64),
    BitSize(i64),
}

// This classification is for the final base-zero separator check only.
// The main loop separately checks each actual digit against its radix
// and returns immediately on the same range/syntax events as Go.
fn underscore_ok(mut text: &[u8]) -> bool {
    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Last { Beginning, Digit, Underscore, Other }
    let mut last = Last::Beginning;
    let mut hex = false;
    if matches!(text.first().copied(), Some(b'-' | b'+')) {
        text = &text[1..];
    }
    if text.len() >= 2 && text[0] == b'0' {
        match text[1].to_ascii_lowercase() {
            b'b' | b'o' | b'x' => {
                hex = text[1].to_ascii_lowercase() == b'x';
                text = &text[2..];
                last = Last::Digit;
            }
            _ => {}
        }
    }
    for &byte in text {
        if byte.is_ascii_digit() || (hex && matches!(byte.to_ascii_lowercase(), b'a'..=b'f')) {
            last = Last::Digit;
        } else if byte == b'_' {
            if last != Last::Digit {
                return false;
            }
            last = Last::Underscore;
        } else {
            if last == Last::Underscore {
                return false;
            }
            last = Last::Other;
        }
    }
    last != Last::Underscore
}

// Exact Go linux/amd64 IntSize=64. Return the numeric result and the
// original internal error category, including original configuration
// arguments for the exported wrapper's distinct fresh causes. Callers
// must not replace Some(fault) with nil, a text-only error or a panic.
// No Unicode conversion, extra allocation, backing alias, or unsafe.
pub(crate) fn parse_uint(
    original: &[u8],
    base_arg: i64,
    bit_size_arg: i64,
) -> (u64, Option<ParseUintFault>) {
    if original.is_empty() {
        return (0, Some(ParseUintFault::Syntax));
    }
    let base_zero = base_arg == 0;
    let mut digits = original;
    let base: u64 = match base_arg {
        2..=36 => base_arg as u64,
        0 => {
            if original[0] != b'0' {
                10
            } else {
                // Go recognizes the two-byte explicit prefix only
                // when at least one further byte remains. Otherwise
                // the old leading-zero octal rule consumes one byte.
                let prefix = if original.len() >= 3 {
                    original[1].to_ascii_lowercase()
                } else {
                    0
                };
                match prefix {
                    b'b' => { digits = &original[2..]; 2 }
                    b'o' => { digits = &original[2..]; 8 }
                    b'x' => { digits = &original[2..]; 16 }
                    _ => { digits = &original[1..]; 8 }
                }
            }
        }
        _ => return (0, Some(ParseUintFault::Base(base_arg))),
    };
    let width: u32 = match bit_size_arg {
        0 => 64,
        1..=64 => bit_size_arg as u32,
        _ => return (0, Some(ParseUintFault::BitSize(bit_size_arg))),
    };
    let max_value = if width == 64 { u64::MAX } else { (1u64 << width) - 1 };
    let mut number = 0u64;
    let mut underscores = false;
    for &byte in digits {
        let digit = match byte {
            b'_' if base_zero => {
                underscores = true;
                continue;
            }
            b'0'..=b'9' => u64::from(byte - b'0'),
            b'a'..=b'z' => u64::from(byte - b'a') + 10,
            b'A'..=b'Z' => u64::from(byte - b'A') + 10,
            _ => return (0, Some(ParseUintFault::Syntax)),
        };
        if digit >= base {
            return (0, Some(ParseUintFault::Syntax));
        }
        // The original Go cutoff guards n*base before addition.
        // Checked multiplication expresses exactly that boundary
        // without wrapping. Then check the addition and the narrower
        // bit-size maximum, before inspecting the next input byte.
        let shifted = match number.checked_mul(base) {
            Some(value) => value,
            None => return (max_value, Some(ParseUintFault::Range)),
        };
        number = match shifted.checked_add(digit) {
            Some(value) if value <= max_value => value,
            _ => return (max_value, Some(ParseUintFault::Range)),
        };
    }
    // Like the pinned source, do not move this check ahead of any
    // earlier range error from the actual digit loop.
    if underscores && !underscore_ok(original) {
        return (0, Some(ParseUintFault::Syntax));
    }
    (number, None)
}

// Exact Go 1.26.3 internal/strconv.ParseInt for the pinned 64-bit
// target. The unsigned delegate owns base/prefix/digit/underscore
// validation and the first error. Only ErrRange reaches the signed
// cutoff checks; preserve that ordering even for bitSize=1.
pub(crate) fn parse_int(
    original: &[u8],
    base_arg: i64,
    bit_size_arg: i64,
) -> (i64, Option<ParseUintFault>) {
    if original.is_empty() {
        return (0, Some(ParseUintFault::Syntax));
    }
    let (negative, digits) = match original[0] {
        b'+' => (false, &original[1..]),
        b'-' => (true, &original[1..]),
        _ => (false, original),
    };
    let (unsigned, fault) = parse_uint(digits, base_arg, bit_size_arg);
    match fault {
        Some(error) if error != ParseUintFault::Range => return (0, Some(error)),
        _ => {}
    }
    // Reaching here proves width is either 0 or 1..=64.
    let width = if bit_size_arg == 0 { 64 } else { bit_size_arg as u32 };
    let cutoff = 1u64 << (width - 1);
    if !negative && unsigned >= cutoff {
        return ((cutoff - 1) as i64, Some(ParseUintFault::Range));
    }
    if negative && unsigned > cutoff {
        return ((cutoff as i64).wrapping_neg(), Some(ParseUintFault::Range));
    }
    let number = unsigned as i64;
    (if negative { number.wrapping_neg() } else { number }, None)
}

// Exact strconv.ParseBool byte spellings from Go 1.26.3
// src/internal/strconv/atob.go. All other byte sequences return false
// and the same syntax category as the ordinary parse error carrier.
pub(crate) fn parse_bool(input: &[u8]) -> (bool, Option<ParseUintFault>) {
    match input {
        b"1" | b"t" | b"T" | b"true" | b"TRUE" | b"True" => (true, None),
        b"0" | b"f" | b"F" | b"false" | b"FALSE" | b"False" => (false, None),
        _ => (false, Some(ParseUintFault::Syntax)),
    }
}
