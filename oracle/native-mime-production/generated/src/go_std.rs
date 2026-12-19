
use crate::go_string::Str;
use crate::go_slice::Slice;
use std::rc::Rc;

pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| bytes.iter().position(|&v| v == key).map_or(-1, |n| n as i64))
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
        while matches!(b.get(i),Some(b' '|b'\r'|b'\t'|b'\n')) {i+=1;}
        let c=b.get(i).copied();
        match frame {
            Done => return c.is_none(),
            ArrayStart if c==Some(b']')=>{close!();i+=1;continue;}
            ObjectStart if c==Some(b'}')=>{close!();i+=1;continue;}
            ObjectStart|ObjectKey=>{
                if !scan_string(b,&mut i) {return false;}
                frame=ObjectColon;continue;
            }
            ObjectColon=>{
                if c!=Some(b':'){return false;}
                i+=1;frame=ObjectValue;continue;
            }
            ArrayTail=>{match c { Some(b']')=>{close!();},Some(b',')=>frame=ArrayValue,_=>return false };i+=1;continue;}
            ObjectTail=>{match c { Some(b'}')=>{close!();},Some(b',')=>frame=ObjectKey,_=>return false };i+=1;continue;}
            Root=>frame=Done,
            ArrayStart|ArrayValue=>frame=ArrayTail,
            ObjectValue=>frame=ObjectTail,
        };
        match c {
            Some(b'{'|b'[')=>{
                if depth >= 10000 {return false;}
                if depth < INLINE { inline[depth] = frame; } else { spill.push(frame); }
                depth += 1;
                frame = if c==Some(b'{') {ObjectStart} else {ArrayStart};i+=1;
            }
            Some(b'"')=>{if !scan_string(b,&mut i){return false;}}
            Some(b't'|b'f'|b'n')=>{
                let token:&[u8]=match c {Some(b't')=>b"true",Some(b'f')=>b"false",_=>b"null"};
                if b.get(i..i+token.len())!=Some(token){return false;}
                i+=token.len();
            }
            Some(b'-'|b'0'..=b'9')=>{
                if c==Some(b'-'){i+=1;}
                match b.get(i) {Some(b'0')=>i+=1,Some(b'1'..=b'9')=>{digits(b,&mut i);},_=>return false}
                if b.get(i)==Some(&b'.'){i+=1;if !digits(b,&mut i){return false;}}
                if matches!(b.get(i),Some(b'e'|b'E')){
                    i+=1;if matches!(b.get(i),Some(b'+'|b'-')){i+=1;}
                    if !digits(b,&mut i){return false;}
                }
            }
            _=>return false,
        }
    }
}

pub fn has_prefix(s: Slice<u8>, prefix: Slice<u8>) -> bool {
    if s.len() < prefix.len() {return false;}
    (0..prefix.len() as usize).all(|i|s.get(i)==prefix.get(i))
}
pub fn equal_bytes(a: Slice<u8>, b: Slice<u8>) -> bool {
    a.len()==b.len() && has_prefix(a,b)
}

pub fn bytes_has_suffix(src:Slice<u8>, needle:Slice<u8>)->bool{
    src.with_values(|bytes|needle.with_values(|pattern|bytes.ends_with(pattern)))
}

fn decode_last(raw: &[u8]) -> (i32, i64) {
    let Some(&last) = raw.last() else { return (0xfffd, 0); };
    if last.is_ascii() { return (i32::from(last), 1); }
    let tail = &raw[raw.len().saturating_sub(4)..];
    // A valid suffix must start at the most recent non-continuation
    // byte, and its checked decoding must consume the whole suffix.
    if let Some(at) = tail.iter().rposition(|&b| b & 0xc0 != 0x80) {
        let (r, n) = crate::go_string::raw_rune(&tail[at..]);
        if n == tail.len() - at { return (r, n as i64); }
    }
    (0xfffd, 1)
}

pub fn trim_right_func_bytes(src: Slice<u8>, mut discard: impl FnMut(i32) -> bool) -> Slice<u8> {
    let mut end = src.len() as usize;
    while end > 0 {
        let (r, width) = src.with_values(|raw| decode_last(&raw[..end]));
        end -= width as usize;
        // A Go callback may mutate the caller's backing. No RefCell
        // borrow survives the invocation, even if the next step panics.
        if !discard(r) {
            // Go TrimRightFunc does a fresh forward decode here; it
            // need not have the same width as the pre-callback rune.
            let live_width = src.with_values(|raw| crate::go_string::raw_rune(&raw[end..]).1);
            return src.view(None, Some(end + live_width), None);
        }
    }
    // Preserve nil, cap and backing even when keeping zero bytes.
    src.view(None, Some(0), None)
}

pub fn trim_left_bytes(src: Slice<u8>, cutset: Str) -> Slice<u8> {
    if src.len() == 0 { return Slice::default(); }
    if cutset.len() == 0 { return src; }
    let start = src.with_values(|raw| {
        let mut start = 0;
        while start < raw.len() {
            let (r, width) = crate::go_string::raw_rune(&raw[start..]);
            if !cutset.char_indices().any(|(_, q)| q == r) { break; }
            start += width;
        }
        start
    });
    // Unlike TrimRightFunc, even a nonnil empty result here is nil in Go.
    if start == src.len() as usize { Slice::default() }
    else { src.view(Some(start), None, None) }
}
