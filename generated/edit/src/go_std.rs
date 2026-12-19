use crate::go_slice::Slice;
use crate::go_string::Str;
use std::rc::Rc;

pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| {
        bytes
            .iter()
            .position(|&v| v == key)
            .map_or(-1, |n| n as i64)
    })
}
pub fn valid_utf8(src: Slice<u8>) -> bool {
    src.with_values(|bytes| std::str::from_utf8(bytes).is_ok())
}
pub fn parse_uint16_hex(src: Str) -> (u64, Option<Rc<Str>>) {
    fn err(src: &Str, why: &[u8]) -> Option<Rc<Str>> {
        let mut out = b"strconv.ParseUint: parsing ".to_vec();
        out.extend(crate::go_string::go_quote(src));
        out.extend_from_slice(b": ");
        out.extend_from_slice(why);
        Some(Rc::new(Str::new(&out)))
    }
    let mut n = 0u64;
    if src.bytes().is_empty() {
        return (0, err(&src, b"invalid syntax"));
    }
    for &b in src.bytes() {
        let k = match b {
            b'0'..=b'9' => b - b'0',
            b'a'..=b'f' => b - b'a' + 10,
            b'A'..=b'F' => b - b'A' + 10,
            _ => return (0, err(&src, b"invalid syntax")),
        };
        n = n * 16 + k as u64;
        if n > 65535 {
            return (65535, err(&src, b"value out of range"));
        }
    }
    (n, None)
}

pub fn valid_json(src: Slice<u8>) -> bool {
    src.with_values(valid_json_bytes)
}
pub fn valid_json_bytes(b: &[u8]) -> bool {
    #[derive(Clone, Copy)]
    enum Frame {
        Root,
        Done,
        ArrayStart,
        ArrayValue,
        ArrayTail,
        ObjectStart,
        ObjectKey,
        ObjectColon,
        ObjectValue,
        ObjectTail,
    }
    use Frame::*;
    const INLINE: usize = 16;
    // Keep the active frame in a local. Only suspended parents are stored:
    // inline up to INLINE, then in the spill vector until closing unwinds it.
    let mut frame = Root;
    let mut inline = [Root; INLINE];
    let mut spill = Vec::new();
    let mut depth = 0;
    macro_rules! close {
        () => {{
            // Only closing a nested container reaches this point; Root and
            // Done are never popped. The old Vec always kept its root frame.
            depth -= 1;
            frame = if depth < INLINE {
                inline[depth]
            } else {
                spill.pop().unwrap()
            };
        }};
    }
    let mut i = 0;
    fn scan_string(b: &[u8], i: &mut usize) -> bool {
        if b.get(*i) != Some(&b'"') {
            return false;
        }
        *i += 1;
        while let Some(&c) = b.get(*i) {
            *i += 1;
            match c {
                b'"' => return true,
                b'\\' => {
                    let Some(&esc) = b.get(*i) else {
                        return false;
                    };
                    *i += 1;
                    match esc {
                        b'"' | b'\\' | b'/' | b'b' | b'f' | b'n' | b'r' | b't' => {}
                        b'u' => {
                            let Some(h) = b.get(*i..*i + 4) else {
                                return false;
                            };
                            if !h.iter().all(u8::is_ascii_hexdigit) {
                                return false;
                            }
                            *i += 4;
                        }
                        _ => return false,
                    }
                }
                0..=31 => return false,
                _ => {}
            }
        }
        false
    }
    fn digits(b: &[u8], i: &mut usize) -> bool {
        let start = *i;
        while matches!(b.get(*i), Some(b'0'..=b'9')) {
            *i += 1
        }
        start != *i
    }
    loop {
        while matches!(b.get(i), Some(b' ' | b'\r' | b'\t' | b'\n')) {
            i += 1;
        }
        let c = b.get(i).copied();
        match frame {
            Done => return c.is_none(),
            ArrayStart if c == Some(b']') => {
                close!();
                i += 1;
                continue;
            }
            ObjectStart if c == Some(b'}') => {
                close!();
                i += 1;
                continue;
            }
            ObjectStart | ObjectKey => {
                if !scan_string(b, &mut i) {
                    return false;
                }
                frame = ObjectColon;
                continue;
            }
            ObjectColon => {
                if c != Some(b':') {
                    return false;
                }
                i += 1;
                frame = ObjectValue;
                continue;
            }
            ArrayTail => {
                match c {
                    Some(b']') => {
                        close!();
                    }
                    Some(b',') => frame = ArrayValue,
                    _ => return false,
                };
                i += 1;
                continue;
            }
            ObjectTail => {
                match c {
                    Some(b'}') => {
                        close!();
                    }
                    Some(b',') => frame = ObjectKey,
                    _ => return false,
                };
                i += 1;
                continue;
            }
            Root => frame = Done,
            ArrayStart | ArrayValue => frame = ArrayTail,
            ObjectValue => frame = ObjectTail,
        };
        match c {
            Some(b'{' | b'[') => {
                if depth >= 10000 {
                    return false;
                }
                if depth < INLINE {
                    inline[depth] = frame;
                } else {
                    spill.push(frame);
                }
                depth += 1;
                frame = if c == Some(b'{') {
                    ObjectStart
                } else {
                    ArrayStart
                };
                i += 1;
            }
            Some(b'"') => {
                if !scan_string(b, &mut i) {
                    return false;
                }
            }
            Some(b't' | b'f' | b'n') => {
                let token: &[u8] = match c {
                    Some(b't') => b"true",
                    Some(b'f') => b"false",
                    _ => b"null",
                };
                if b.get(i..i + token.len()) != Some(token) {
                    return false;
                }
                i += token.len();
            }
            Some(b'-' | b'0'..=b'9') => {
                if c == Some(b'-') {
                    i += 1;
                }
                match b.get(i) {
                    Some(b'0') => i += 1,
                    Some(b'1'..=b'9') => {
                        digits(b, &mut i);
                    }
                    _ => return false,
                }
                if b.get(i) == Some(&b'.') {
                    i += 1;
                    if !digits(b, &mut i) {
                        return false;
                    }
                }
                if matches!(b.get(i), Some(b'e' | b'E')) {
                    i += 1;
                    if matches!(b.get(i), Some(b'+' | b'-')) {
                        i += 1;
                    }
                    if !digits(b, &mut i) {
                        return false;
                    }
                }
            }
            _ => return false,
        }
    }
}

// Adapted from Go 1.26.3 sort.Stable and zsortinterface.go.
// Copyright 2009, 2022 The Go Authors. All rights reserved.
// BSD-style license: see Go third-party notices.
type SortLess<'a> = dyn Fn(i64, i64) -> bool + 'a;
type SortSwap<'a> = dyn Fn(i64, i64) + 'a;
fn sort_mid(a: i64, b: i64) -> i64 {
    ((a.wrapping_add(b) as u64) >> 1) as i64
}
fn sort_insertion(l: &SortLess, s: &SortSwap, a: i64, b: i64) {
    for i in a.wrapping_add(1)..b {
        let mut j = i;
        while j > a && l(j, j.wrapping_sub(1)) {
            s(j, j.wrapping_sub(1));
            j = j.wrapping_sub(1);
        }
    }
}
fn sort_swap_range(s: &SortSwap, a: i64, b: i64, n: i64) {
    for i in 0..n {
        s(a.wrapping_add(i), b.wrapping_add(i));
    }
}
fn sort_rotate(s: &SortSwap, a: i64, m: i64, b: i64) {
    let (mut i, mut j) = (m.wrapping_sub(a), b.wrapping_sub(m));
    while i != j {
        if i > j {
            sort_swap_range(s, m.wrapping_sub(i), m, j);
            i = i.wrapping_sub(j);
        } else {
            sort_swap_range(s, m.wrapping_sub(i), m.wrapping_add(j).wrapping_sub(i), i);
            j = j.wrapping_sub(i);
        }
    }
    sort_swap_range(s, m.wrapping_sub(i), m, i);
}
fn sort_sym_merge(l: &SortLess, s: &SortSwap, a: i64, m: i64, b: i64) {
    if m.wrapping_sub(a) == 1 {
        let (mut i, mut j) = (m, b);
        while i < j {
            let h = sort_mid(i, j);
            if l(h, a) {
                i = h.wrapping_add(1)
            } else {
                j = h
            }
        }
        for k in a..i.wrapping_sub(1) {
            s(k, k.wrapping_add(1));
        }
        return;
    }
    if b.wrapping_sub(m) == 1 {
        let (mut i, mut j) = (a, m);
        while i < j {
            let h = sort_mid(i, j);
            if !l(m, h) {
                i = h.wrapping_add(1)
            } else {
                j = h
            }
        }
        let mut k = m;
        while k > i {
            s(k, k.wrapping_sub(1));
            k = k.wrapping_sub(1);
        }
        return;
    }
    let mid = sort_mid(a, b);
    let n = mid.wrapping_add(m);
    let (mut start, mut r) = if m > mid {
        (n.wrapping_sub(b), mid)
    } else {
        (a, m)
    };
    let p = n.wrapping_sub(1);
    while start < r {
        let c = sort_mid(start, r);
        if !l(p.wrapping_sub(c), c) {
            start = c.wrapping_add(1)
        } else {
            r = c
        }
    }
    let end = n.wrapping_sub(start);
    if start < m && m < end {
        sort_rotate(s, start, m, end);
    }
    if a < start && start < mid {
        sort_sym_merge(l, s, a, start, mid);
    }
    if mid < end && end < b {
        sort_sym_merge(l, s, mid, end, b);
    }
}
pub fn sort_stable(n: i64, l: impl Fn(i64, i64) -> bool, s: impl Fn(i64, i64)) {
    let mut block = 20i64;
    let (mut a, mut b) = (0, block);
    while b <= n {
        sort_insertion(&l, &s, a, b);
        a = b;
        b = b.wrapping_add(block);
    }
    sort_insertion(&l, &s, a, n);
    while block < n {
        let step = block.wrapping_mul(2);
        a = 0;
        b = step;
        while b <= n {
            sort_sym_merge(&l, &s, a, a.wrapping_add(block), b);
            a = b;
            b = b.wrapping_add(step);
        }
        let m = a.wrapping_add(block);
        if m < n {
            sort_sym_merge(&l, &s, a, m, n);
        }
        block = step;
    }
}
