// Stock Go 1.26.3 strings.Trim/Left/Right/Prefix/Suffix byte semantics.
// The compiler installs this leaf only for canonical typed string items.
// The emitted helper decode_last is shared with the existing UTF-8 suffix
// adapter; malformed UTF-8 always consumes one byte as U+FFFD.
use crate::go_string::{raw_rune, Str};

fn contains_rune(mut set: &[u8], wanted: i32) -> bool {
    while !set.is_empty() {
        let (r, n) = raw_rune(set);
        if r == wanted {
            return true;
        }
        set = &set[n..];
    }
    false
}

fn trim_runes<const LEFT: bool, const RIGHT: bool>(s: Str, cutset: Str) -> Str {
    let raw = s.bytes();
    let set = cutset.bytes();
    if raw.is_empty() || set.is_empty() {
        return s;
    }
    let mut low = 0;
    let mut high = raw.len();
    if set.iter().all(u8::is_ascii) {
        let mut ascii = [false; 128];
        for &b in set {
            ascii[usize::from(b)] = true;
        }
        if RIGHT {
            while low < high && raw[high - 1].is_ascii() && ascii[usize::from(raw[high - 1])] {
                high -= 1;
            }
        }
        if LEFT {
            while low < high && raw[low].is_ascii() && ascii[usize::from(raw[low])] {
                low += 1;
            }
        }
    } else {
        if RIGHT {
            while low < high {
                let (r, n) = decode_last(&raw[low..high]);
                if !contains_rune(set, r) {
                    break;
                }
                high -= n as usize;
            }
        }
        if LEFT {
            while low < high {
                let (r, n) = raw_rune(&raw[low..high]);
                if !contains_rune(set, r) {
                    break;
                }
                low += n;
            }
        }
    }
    if low == 0 && high == raw.len() {
        s
    } else {
        s.view(Some(low), Some(high))
    }
}

pub(crate) fn trim(s: Str, cutset: Str) -> Str {
    trim_runes::<true, true>(s, cutset)
}

pub(crate) fn trim_left(s: Str, cutset: Str) -> Str {
    trim_runes::<true, false>(s, cutset)
}

pub(crate) fn trim_right(s: Str, cutset: Str) -> Str {
    trim_runes::<false, true>(s, cutset)
}

pub(crate) fn trim_prefix(s: Str, prefix: Str) -> Str {
    if !prefix.bytes().is_empty() && s.bytes().starts_with(prefix.bytes()) {
        s.view(Some(prefix.len()), None)
    } else {
        s
    }
}

pub(crate) fn trim_suffix(s: Str, suffix: Str) -> Str {
    if !suffix.bytes().is_empty() && s.bytes().ends_with(suffix.bytes()) {
        s.view(None, Some(s.len() - suffix.len()))
    } else {
        s
    }
}
