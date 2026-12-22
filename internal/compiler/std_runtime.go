package compiler

const stdRuntime = `
use crate::go_string::Str;
use crate::go_slice::Slice;
use std::rc::Rc;

` + scalarIndexByteRuntime + `pub fn valid_utf8(src: Slice<u8>) -> bool {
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
    if src.bytes().is_empty() { return (0, err(&src,b"invalid syntax")); }
    for &b in src.bytes() {
        let k=match b {
            b'0'..=b'9' => b-b'0', b'a'..=b'f' => b-b'a'+10, b'A'..=b'F' => b-b'A'+10,
            _ => return (0,err(&src,b"invalid syntax")),
        };
        n = n*16+k as u64;
        if n > 65535 { return (65535,err(&src,b"value out of range")); }
    }
    (n,None)
}

pub fn valid_json(src: Slice<u8>) -> bool { src.with_values(valid_json_bytes) }
pub fn valid_json_bytes(b: &[u8]) -> bool {
    json_value_end(b).is_some_and(|end| b[end..].iter().all(|&c| matches!(c, b' ' | b'\r' | b'\t' | b'\n')))
}

// Return the first complete value's end without consuming a following value.
// Stream decoder callers retain any read-ahead and know when EOF arrives.
pub(crate) fn json_value_end(b: &[u8]) -> Option<usize> {
    #[derive(Clone,Copy)] enum Frame { Root, Done, ArrayStart, ArrayValue, ArrayTail, ObjectStart, ObjectKey, ObjectColon, ObjectValue, ObjectTail }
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
            frame = if depth < INLINE { inline[depth] } else { spill.pop().unwrap() };
        }};
    }
    let mut i = 0;
    fn scan_string(b:&[u8], i:&mut usize) -> bool {
        if b.get(*i) != Some(&b'"') { return false; }
        *i += 1;
        while let Some(&c) = b.get(*i) {
            *i += 1;
            match c {
                b'"' => return true,
                b'\\' => {
                    let Some(&esc)=b.get(*i) else { return false; }; *i+=1;
                    match esc {
                        b'"'|b'\\'|b'/'|b'b'|b'f'|b'n'|b'r'|b't'=> {},
                        b'u' => {
                            let Some(h)=b.get(*i..*i+4) else {return false;};
                            if !h.iter().all(u8::is_ascii_hexdigit) {return false;}
                            *i+=4;
                        }
                        _=>return false,
                    }
                }
                0..=31=>return false,
                _=>{},
            }
        }
        false
    }
    fn digits(b:&[u8], i:&mut usize) -> bool {
        let start=*i; while matches!(b.get(*i),Some(b'0'..=b'9')) {*i+=1}; start!=*i
    }
    loop {
        let previous_end = i;
        while matches!(b.get(i),Some(b' '|b'\r'|b'\t'|b'\n')) {i+=1;}
        let c=b.get(i).copied();
        match frame {
            Done => return Some(previous_end),
            ArrayStart if c==Some(b']')=>{close!();i+=1;continue;}
            ObjectStart if c==Some(b'}')=>{close!();i+=1;continue;}
            ObjectStart|ObjectKey=>{
                if !scan_string(b,&mut i) {return None;}
                frame=ObjectColon;continue;
            }
            ObjectColon=>{
                if c!=Some(b':'){return None;}
                i+=1;frame=ObjectValue;continue;
            }
            ArrayTail=>{match c { Some(b']')=>{close!();},Some(b',')=>frame=ArrayValue,_=>return None };i+=1;continue;}
            ObjectTail=>{match c { Some(b'}')=>{close!();},Some(b',')=>frame=ObjectKey,_=>return None };i+=1;continue;}
            Root=>frame=Done,
            ArrayStart|ArrayValue=>frame=ArrayTail,
            ObjectValue=>frame=ObjectTail,
        };
        match c {
            Some(b'{'|b'[')=>{
                if depth >= 10000 {return None;}
                if depth < INLINE { inline[depth] = frame; } else { spill.push(frame); }
                depth += 1;
                frame = if c==Some(b'{') {ObjectStart} else {ArrayStart};i+=1;
            }
            Some(b'"')=>{if !scan_string(b,&mut i){return None;}}
            Some(b't'|b'f'|b'n')=>{
                let token:&[u8]=match c {Some(b't')=>b"true",Some(b'f')=>b"false",_=>b"null"};
                if b.get(i..i+token.len())!=Some(token){return None;}
                i+=token.len();
            }
            Some(b'-'|b'0'..=b'9')=>{
                if c==Some(b'-'){i+=1;}
                match b.get(i) {Some(b'0')=>i+=1,Some(b'1'..=b'9')=>{digits(b,&mut i);},_=>return None}
                if b.get(i)==Some(&b'.'){i+=1;if !digits(b,&mut i){return None;}}
                if matches!(b.get(i),Some(b'e'|b'E')){
                    i+=1;if matches!(b.get(i),Some(b'+'|b'-')){i+=1;}
                    if !digits(b,&mut i){return None;}
                }
            }
            _=>return None,
        }
    }
}
`

const endianRuntime = `
macro_rules! byte_order {
    ($read:ident, $put:ident, $ty:ty, $width:expr, $from:ident, $to:ident) => {
        pub fn $read(src: Slice<u8>) -> $ty {
            assert!(src.len() >= $width);
            src.with_values(|bytes| {
                let word = bytes[..$width as usize].try_into().expect("checked endian width");
                <$ty>::$from(word)
            })
        }
        pub fn $put(dst: Slice<u8>, value: $ty) {
            // Go checks the last index before the first store.
            assert!(dst.len() >= $width);
            for (i, b) in value.$to().into_iter().enumerate() { dst.set(i, b); }
        }
    }
}
byte_order!(read_be16, put_be16, u16, 2, from_be_bytes, to_be_bytes);
byte_order!(read_be32, put_be32, u32, 4, from_be_bytes, to_be_bytes);
byte_order!(read_be64, put_be64, u64, 8, from_be_bytes, to_be_bytes);
byte_order!(read_le16, put_le16, u16, 2, from_le_bytes, to_le_bytes);
byte_order!(read_le32, put_le32, u32, 4, from_le_bytes, to_le_bytes);
byte_order!(read_le64, put_le64, u64, 8, from_le_bytes, to_le_bytes);
`

const searchRuntime = `
pub fn search(n: i64, mut check: impl FnMut(i64) -> bool) -> i64 {
 let (mut lo,mut hi)=(0,n);
 while lo<hi {let mid=lo+(hi-lo)/2; if check(mid){hi=mid;} else {lo=mid+1;}}
 lo
}
`
const containsRuntime = `
pub fn strings_contains(src: Str, sub: Str) -> bool {
 let needle = sub.bytes();
 needle.is_empty() || src.bytes().windows(needle.len()).any(|w| w == needle)
}
`

const joinRuntime = `
// Pinned Go 1.26.3 uses signed 64-bit int. The separator guard is
// intentionally >= (not just checked multiplication): equality falls
// on the overflow path in the original Go implementation as well.
fn strings_join_size(gaps: usize, sep_len: usize, lengths: impl IntoIterator<Item=usize>) -> usize {
    const GO_MAX_INT: usize = i64::MAX as usize;
    debug_assert!(gaps != 0);
    if sep_len != 0 && sep_len >= GO_MAX_INT / gaps {
        panic!("strings: Join output length overflow");
    }
    let mut n = sep_len * gaps;
    for len in lengths {
        if len > GO_MAX_INT - n {
            panic!("strings: Join output length overflow");
        }
        n += len;
    }
    n
}

pub fn strings_join(src: Slice<Str>, sep: Str) -> Str {
    // Both actual arguments have already been evaluated. This scoped
    // immutable borrow is only the visible slice window, and calls no
    // Go code. A returned single string is its immutable byte view.
    src.with_values(|items| match items {
        [] => Str::default(),
        [one] => one.clone(),
        [first, rest @ ..] => {
            let sep = sep.bytes();
            let n = strings_join_size(rest.len(), sep.len(), items.iter().map(Str::len));
            let mut bytes = Vec::with_capacity(n);
            bytes.extend_from_slice(first.bytes());
            for item in rest {
                bytes.extend_from_slice(sep);
                bytes.extend_from_slice(item.bytes());
            }
            Str::from_vec(bytes)
        }
    })
}
`

const bytesCompareRuntime = `
pub fn has_prefix(s: Slice<u8>, prefix: Slice<u8>) -> bool {
    if s.len() < prefix.len() {return false;}
    (0..prefix.len() as usize).all(|i|s.get(i)==prefix.get(i))
}
pub fn equal_bytes(a: Slice<u8>, b: Slice<u8>) -> bool {
    a.len()==b.len() && has_prefix(a,b)
}
`

const bytesRepeatRuntime = `
pub fn repeat_bytes(src: Slice<u8>, count: i64) -> Slice<u8> {
    assert!(count >= 0, "bytes: negative Repeat count");
    // The native Go int profile is amd64. Reject product overflow before
    // reserving storage, and return a fresh, non-nil header even for zero.
    let n = src.len().checked_mul(count).expect("bytes: Repeat output length overflow");
    if n == 0 { return Slice::literal(Vec::new()); }
    let data = src.to_vec();
    let count = usize::try_from(count).expect("bytes: Repeat output length overflow");
    Slice::literal(if count == 1 { data } else { data.repeat(count) })
}
`

// Fallback to the original Go-compatible parser for all errors and for long
// inputs. The hot path accepts only one to four ASCII hexadecimal digits.
const parseUintHexBytesRuntime = `
pub fn parse_uint16_hex_bytes(src: &[u8]) -> (u64, Option<Rc<Str>>) {
    if (1..=4).contains(&src.len()) {
        let mut n = 0u64;
        for &b in src {
            let digit = match b {
                b'0'..=b'9' => b-b'0',
                b'A'..=b'F' => b-b'A'+10,
                b'a'..=b'f' => b-b'a'+10,
                _ => return parse_uint16_hex(Str::new(src)),
            };
            // At most four hexadecimal digits fit u16 without overflow.
            n = (n << 4) | u64::from(digit);
        }
        return (n, None);
    }
    parse_uint16_hex(Str::new(src))
}
`

const scalarIndexByteRuntime = `pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| bytes.iter().position(|&v| v == key).map_or(-1, |n| n as i64))
}
`

const wordIndexByteRuntime = `pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| {
        for (i, &value) in bytes.iter().take(24).enumerate() {
            if value == key {
                return i as i64;
            }
        }
        let Some(tail) = bytes.get(24..) else { return -1; };
        index_byte_tail(tail, key).map_or(-1, |i| (24 + i) as i64)
    })
}

#[inline(never)]
fn index_byte_tail(bytes: &[u8], key: u8) -> Option<usize> {
    const LO: u128 = u128::MAX / 255;
    const HI: u128 = LO << 7;
    let needle = u128::from_le_bytes([key; 16]);
    let mut blocks = bytes.chunks_exact(16);
    for (i, block) in blocks.by_ref().enumerate() {
        let x = u128::from_le_bytes(block.try_into().unwrap()) ^ needle;
        let matches = x.wrapping_sub(LO) & !x & HI;
        if matches != 0 {
            // Borrow may set later mask bits, never one before the
            // first true zero. Little endian makes that the first byte.
            return Some(i * 16 + matches.trailing_zeros() as usize / 8);
        }
    }
    let tail = blocks.remainder();
    tail.iter().position(|&v| v == key).map(|i| bytes.len() - tail.len() + i)
}
`
