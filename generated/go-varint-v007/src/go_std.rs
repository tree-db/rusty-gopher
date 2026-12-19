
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

pub fn put_uvarint(buf: Slice<u8>, mut x: u64) -> i64 {
    let mut i = 0usize;
    while x >= 128 {
        // A short destination may panic after storing its prefix; do
        // not prevalidate capacity or build a detached temporary buffer.
        buf.set(i, (x as u8) | 128);
        x >>= 7;
        i += 1;
    }
    buf.set(i, x as u8);
    (i + 1) as i64
}

pub fn uvarint(buf: Slice<u8>) -> (u64, i64) {
    buf.with_values(|b| {
        let mut x = 0;
        for (i, &v) in b.iter().enumerate() {
            if i == 10 { return (0, -11); }
            if v < 128 {
                if i == 9 && v > 1 { return (0, -10); }
                return (x | ((v as u64) << (i * 7)), (i + 1) as i64);
            }
            x |= ((v & 127) as u64) << (i * 7);
        }
        (0, 0)
    })
}

pub fn bits_len64(x: u64) -> i64 { (64 - x.leading_zeros()) as i64 }
