//! Generic raw-byte string and Linux lexical basename operations.
//! All Go strings are immutable bytes, not Rust UTF-8 strings.
//! This leaf does not grant a standard-library member, Unicode table,
//! filesystem operation, or source profile. The compiler must bind the
//! actual canonical checked declarations, source/effect inventory and
//! direct physical calls before emitting it. The selected Go whitespace
//! table is supplied by the same authenticated translation transaction.

#![forbid(unsafe_code)]

/// The selected Linux lexical filepath.Base operation, not a file
/// lookup, filepath.Clean or platform-dependent std::path operation.
pub(crate) fn base(raw: &[u8]) -> Vec<u8> {
    if raw.is_empty() {
        return b".".to_vec();
    }
    let Some(last) = raw.iter().rposition(|&byte| byte != b'/') else {
        return b"/".to_vec();
    };
    let head = &raw[..=last];
    let first = head.iter().rposition(|&byte| byte == b'/')
        .map_or(0, |index| index + 1);
    head[first..].to_vec()
}

/// Linux filepath.FromSlash is a byte-preserving identity. The selected
/// source proves Separator == '/'; this does not admit other platforms.
pub(crate) fn from_slash(raw: &[u8]) -> Vec<u8> {
    raw.to_vec()
}

/// Linux lexical filepath.Dir: select the prefix through the final
/// slash, then clean it without inspecting the filesystem or UTF-8.
pub(crate) fn dir(raw: &[u8]) -> Vec<u8> {
    let end = raw.iter().rposition(|&b| b == b'/').map_or(0, |i| i + 1);
    clean_linux(&raw[..end])
}

fn clean_linux(path: &[u8]) -> Vec<u8> {
    let rooted = path.first() == Some(&b'/');
    let mut out = Vec::with_capacity(path.len().max(1));
    if rooted {
        out.push(b'/');
    }
    // Prefix that a subsequent .. component may not erase: '/' for
    // rooted paths or the accumulated leading '..' elements otherwise.
    let mut dotdot = out.len();
    for part in path.split(|&b| b == b'/') {
        if part.is_empty() || part == b"." {
            continue;
        }
        if part == b".." {
            if out.len() > dotdot {
                let cut = out.iter().rposition(|&b| b == b'/').unwrap_or(0);
                out.truncate(cut.max(dotdot));
            } else if !rooted {
                if !out.is_empty() {
                    out.push(b'/');
                }
                out.extend_from_slice(b"..");
                dotdot = out.len();
            }
        } else {
            if !out.is_empty() && !(rooted && out.len() == 1) {
                out.push(b'/');
            }
            out.extend_from_slice(part);
        }
    }
    if out.is_empty() {
        out.push(b'.');
    }
    out
}

pub(crate) fn has_prefix(raw: &[u8], prefix: &[u8]) -> bool {
    raw.starts_with(prefix)
}

pub(crate) fn has_suffix(raw: &[u8], suffix: &[u8]) -> bool {
    raw.ends_with(suffix)
}

pub(crate) fn trim_prefix(raw: &[u8], prefix: &[u8]) -> Vec<u8> {
    raw.strip_prefix(prefix).unwrap_or(raw).to_vec()
}

pub(crate) fn trim_suffix(raw: &[u8], suffix: &[u8]) -> Vec<u8> {
    raw.strip_suffix(suffix).unwrap_or(raw).to_vec()
}

pub(crate) fn index_byte(raw: &[u8], value: u8) -> i64 {
    raw.iter().position(|&byte| byte == value).map_or(-1, |index| {
        i64::try_from(index).expect("Go string index overflow")
    })
}

// Same bounded raw-byte decoding rule as the existing typed scalar
// formatter. Rust checks only the candidate prefix encoding, never
// supplies a Unicode property or uses a lossy string conversion. Each
// malformed prefix is U+FFFD of width one; a legitimately encoded
// U+FFFD has width three. The caller always provides a nonempty tail.
fn raw_rune(raw: &[u8]) -> (u32, usize) {
    let first = raw[0];
    if first < 128 {
        return (u32::from(first), 1);
    }
    let width = match first {
        0xc2..=0xdf => 2,
        0xe0..=0xef => 3,
        0xf0..=0xf4 => 4,
        _ => 0,
    };
    if width != 0 {
        if let Some(rune) = raw.get(..width)
            .and_then(|candidate| std::str::from_utf8(candidate).ok())
            .and_then(|text| text.chars().next())
        {
            return (rune as u32, width);
        }
    }
    (0xfffd, 1)
}

// Supplied ranges must be the actual selected Go unicode.IsSpace
// property intervals, in ascending nonoverlapping order. No Rust
// char::is_whitespace or other host Unicode-version dependency.
fn in_space_ranges(rune: u32, spaces: &[(u32, u32)]) -> bool {
    spaces.binary_search_by(|&(lo, hi)| {
        if hi < rune {
            std::cmp::Ordering::Less
        } else if lo > rune {
            std::cmp::Ordering::Greater
        } else {
            std::cmp::Ordering::Equal
        }
    }).is_ok()
}

/// Remove only the leading and trailing actual Go whitespace runes.
/// Preserve every intervening byte, malformed byte and valid encoded
/// RuneError. The selected compiler supplies exactly one authenticated
/// constant table; no caller-selected runtime property or locale.
pub(crate) fn trim_space(raw: &[u8], spaces: &[(u32, u32)]) -> Vec<u8> {
    let mut first = None;
    let mut end = 0;
    let mut index = 0;
    while index < raw.len() {
        let (rune, width) = raw_rune(&raw[index..]);
        if !in_space_ranges(rune, spaces) {
            if first.is_none() {
                first = Some(index);
            }
            end = index + width;
        }
        index += width;
    }
    match first {
        Some(start) => raw[start..end].to_vec(),
        None => Vec::new(),
    }
}

// Neutral pure kernel source units. The table supplied here is
// deliberately a tiny internal property fixture, not an assertion
// that it is the complete selected Go table. Actual source-bound
// emitted table equality and native/Rust differential qualification
// belong to the independent provider transaction.
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn lexical_basename_and_byte_prefix_suffix() {
        assert_eq!(base(b""), b".");
        assert_eq!(base(b"///"), b"/");
        assert_eq!(base(b"/plain//"), b"plain");
        assert_eq!(base(b"a/../"), b"..");
        assert_eq!(base(b"a\\b"), b"a\\b");
        assert_eq!(base(&[b'/', 0xff, b'/', 0x80, b'/']), [0x80]);
        let raw = [0xff, b'a', 0x80];
        assert!(has_prefix(&raw, &[]));
        assert!(has_suffix(&raw, &[0x80]));
        assert!(!has_prefix(&raw, &[0xff, b'a', 0x80, b'x']));
        assert!(!has_suffix(&raw, &[b'a', b'z']));
        assert_eq!(trim_prefix(&raw, &[0xff]), [b'a', 0x80]);
        assert_eq!(trim_suffix(&raw, &[0x80]), [0xff, b'a']);
        assert_eq!(trim_prefix(&raw, &[b'x']), raw);
        assert_eq!(trim_suffix(&raw, &[]), raw);
        assert_eq!(index_byte(&raw, 0x80), 2);
        assert_eq!(index_byte(&raw, b'z'), -1);
        assert_eq!(index_byte("éx".as_bytes(), 0xa9), 1);
    }

    #[test]
    fn linux_dir_is_raw_lexical_and_from_slash_is_identity() {
        let cases: &[(&[u8], &[u8])] = &[
            (b"", b"."), (b".", b"."), (b"..", b"."),
            (b"/", b"/"), (b"////", b"/"), (b"a", b"."),
            (b"a/", b"a"), (b"a//", b"a"), (b"a/b", b"a"),
            (b"/a/b", b"/a"), (b"//a///b", b"/a"),
            (b"../a", b".."), (b"../../a", b"../.."),
            (b"../a/../b", b".."), (b"../a/../../b", b"../.."),
            (b"/../../a", b"/"), (b"/a/../../b", b"/"),
            (b"a/./b", b"a"), (b"a/../b", b"."),
            (b"a/../../b", b".."), (b"a/.../b", b"a/..."),
            (b"a\\b/c", b"a\\b"), (b"a\\b", b"."),
            (&[b'/', 0xff, b'/', b'a'], &[b'/', 0xff]),
            (&[b'a', 0, b'/', b'.'], &[b'a', 0]),
            (b"//server/share", b"/server"),
        ];
        for &(input, expected) in cases {
            assert_eq!(dir(input), expected, "input: {:?}", input);
            assert_eq!(from_slash(input), input);
        }
    }

    #[test]
    fn selected_property_trimming_preserves_raw_interior() {
        // Tiny test-only property; actual Go source table is supplied
        // by the authenticated compiler, not inferred from this unit.
        let spaces = [(0x09, 0x0d), (0x20, 0x20), (0x2000, 0x200a)];
        assert_eq!(trim_space(b" ", &spaces), b"");
        assert_eq!(trim_space(b"", &spaces), b"");
        assert_eq!(trim_space("\u{2001}\tA B\u{200a}".as_bytes(), &spaces), b"A B");
        assert_eq!(trim_space(&[b' ', 0xff, b' ', 0x80, b' '], &spaces), [0xff, b' ', 0x80]);
        assert_eq!(trim_space(" \u{fffd} ".as_bytes(), &spaces), "\u{fffd}".as_bytes());
        assert_eq!(trim_space(" \u{200b} ".as_bytes(), &spaces), "\u{200b}".as_bytes());
    }
}
