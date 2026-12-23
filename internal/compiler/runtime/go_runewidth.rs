// Native projection of the original, startup-default POSIX StringWidth call.
// Data/license pins: audits/gojq-original/runewidth-source.json.
// Not rune-by-rune wcwidth, uniseg.StringWidth, or a general Condition API.

include!("go_runewidth_data.rs");

#[inline]
fn raw_rune(bytes: &[u8]) -> (i32, usize) {
    let first = bytes[0];
    if first < 128 {
        return (i32::from(first), 1);
    }
    let width = match first {
        194..=223 => 2,
        224..=239 => 3,
        240..=244 => 4,
        _ => 0,
    };
    if let Some(c) = bytes.get(..width)
        .and_then(|s| std::str::from_utf8(s).ok())
        .and_then(|s| s.chars().next())
    {
        (c as i32, width)
    } else {
        (0xfffd, 1)
    }
}

fn includes(table: &[(i32, i32)], r: i32) -> bool {
    let at = table.partition_point(|&(_, hi)| hi < r);
    table.get(at).is_some_and(|&(lo, _)| lo <= r)
}

fn grapheme_property(r: i32) -> usize {
    // These are uniseg's exact ASCII fast paths. Printable ASCII uses prAny,
    // while an unlisted Unicode code point uses prXX.
    match r {
        0x20..=0x7e => return 1,
        0x0a => return 4,
        0x0d => return 3,
        0x00..=0x1f | 0x7f => return 5,
        _ => {}
    }
    // All 798 alternating LV/LVT ranges in the authenticated table are exact
    // instances of this formula (checked by the data generator).
    if (0xac00..=0xd7a3).contains(&r) {
        return if (r - 0xac00) % 28 == 0 { HANGUL_LV } else { HANGUL_LVT };
    }
    let at = GRAPHEME.partition_point(|&(_, hi, _)| hi < r);
    GRAPHEME.get(at).filter(|&&(lo, _, _)| lo <= r).map_or(0, |&(_, _, p)| p)
}

pub(crate) fn walk_grapheme_runes(input: &[u8], mut visit: impl FnMut(usize, i32, bool)) {
    let mut state = 0;
    let mut at = 0;
    while at < input.len() {
        let (r, n) = raw_rune(&input[at..]);
        let edge = TRANSITION[state][grapheme_property(r)];
        visit(at, r, at == 0 || edge & 16 != 0);
        state = usize::from(edge & 15);
        at += n;
    }
}

fn rune_width(r: i32, east_asian: bool) -> i64 {
    if !east_asian {
        if r < 0x20 || (0x7f..=0x9f).contains(&r) || r == 0xad {
            return 0;
        }
        if r < 0x300 || includes(NARROW, r) {
            return 1;
        }
        if includes(NONPRINT, r) || includes(COMBINING, r) {
            return 0;
        }
    } else {
        if includes(NONPRINT, r) || includes(COMBINING, r) {
            return 0;
        }
        if includes(NARROW, r) {
            return 1;
        }
        if includes(AMBIGUOUS, r) {
            return 2;
        }
    }
    if includes(DOUBLEWIDTH, r) { 2 } else { 1 }
}

// The original POSIX regex has an ASCII prefix and never captures a newline.
// A malformed byte is a non-newline RuneError to Go regexp, and the original
// substring (not a reconstructed Unicode string) is passed to ToLower.
fn locale_charset(locale: &[u8]) -> &[u8] {
    let mut i = locale.iter().take(3).take_while(|b| b.is_ascii_lowercase()).count();
    if i < 2 {
        return locale;
    }
    if locale.get(i) == Some(&b'_') {
        if !locale.get(i + 1).is_some_and(u8::is_ascii_uppercase)
            || !locale.get(i + 2).is_some_and(u8::is_ascii_uppercase)
        {
            return locale;
        }
        i += 3;
    }
    if locale.get(i) != Some(&b'.') {
        return locale;
    }
    let rest = &locale[i + 1..];
    let end = rest.iter().position(|&b| b == b'\n').unwrap_or(rest.len());
    if end == 0 { locale } else { &rest[..end] }
}

fn locale_east_asian(locale: &[u8]) -> bool {
    if locale == b"POSIX" || locale == b"C" || locale.starts_with(b"C.") || locale.starts_with(b"C-") {
        return false;
    }

    // Each comparison after Go ToLower observes only ASCII. A non-ASCII
    // lower result cannot match any byte in an allowed token, including '@'.
    // The two non-ASCII -> ASCII mappings come from pinned Go CaseRanges.
    let mut charset = Vec::new();
    let mut raw = locale_charset(locale);
    while !raw.is_empty() {
        let (r, n) = raw_rune(raw);
        let b = if r < 128 {
            (r as u8).to_ascii_lowercase()
        } else {
            NON_ASCII_LOWER_TO_ASCII.iter().find(|&&(from, _)| from == r).map_or(0xff, |&(_, b)| b)
        };
        charset.push(b);
        raw = &raw[n..];
    }

    if charset.ends_with(b"@cjk_narrow") {
        return false;
    }
    let enc = charset.split(|&b| b == b'@').next().unwrap_or_default();
    match enc {
        b"utf-8" | b"utf8" => locale.starts_with(b"ja") || locale.starts_with(b"ko") || locale.starts_with(b"zh"),
        b"jis" | b"eucjp" | b"euckr" | b"euccn" | b"sjis" | b"cp932" | b"cp51932" |
        b"cp936" | b"cp949" | b"cp950" | b"big5" | b"gbk" | b"gb2312" => true,
        _ => false,
    }
}

#[derive(Clone, Copy)]
pub(crate) struct StartupWidth {
    east_asian: bool,
}

impl StartupWidth {
    // Call once at the owning package's original init phase, not lazily
    // during StringWidth: later changes to os.Environ do not call handleEnv.
    #[cfg(all(target_os = "linux", target_arch = "x86_64"))]
    pub(crate) fn capture_posix() -> Self {
        use std::os::unix::ffi::OsStrExt;

        let value = |key| std::env::var_os(key).filter(|s| !s.is_empty());
        let east_asian = if let Some(v) = value("RUNEWIDTH_EASTASIAN") {
            v.as_os_str().as_bytes() == b"1"
        } else {
            let locale = ["LC_ALL", "LC_CTYPE", "LANG"].into_iter().find_map(value);
            locale.as_deref().is_some_and(|s| locale_east_asian(s.as_bytes()))
        };
        Self { east_asian }
    }

    pub(crate) fn string_width(self, input: &[u8]) -> i64 {
        let mut width = 0_i64;
        let mut recorded = false;
        walk_grapheme_runes(input, |_, r, start| {
            if start {
                recorded = false;
            }
            if !recorded {
                let next = rune_width(r, self.east_asian);
                if next > 0 {
                    width = width.wrapping_add(next);
                    recorded = true;
                }
            }
        });
        width
    }
}
