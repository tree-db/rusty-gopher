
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

// Decode exactly one Go UTF-8 rune. An invalid sequence consumes one byte.
fn bytes_decode_unit(src: &[u8]) -> (i32, usize) {
    let width = match src[0] {
        b @ 0..=127 => return (i32::from(b), 1),
        194..=223 => 2,
        224..=239 => 3,
        240..=244 => 4,
        _ => 1,
    };
    if width > 1 {
        if let Some(unit) = src.get(..width).and_then(|v| std::str::from_utf8(v).ok()) {
            return (unit.chars().next().unwrap() as i32, width);
        }
    }
    (0xfffd, 1)
}

pub(crate) fn byte_window_index(bytes:&[u8], needle:&[u8])->Option<usize>{
    match needle {
        []=>Some(0),
        [b]=>bytes.iter().position(|x|x==b),
        _=>bytes.windows(needle.len()).position(|w| w==needle)
    }
}

pub fn replace_bytes(src: Slice<u8>, old: Slice<u8>, new: Slice<u8>, limit: i64) -> Slice<u8> {
    if limit == 0 { return Slice::<u8>::default().append_slice(src, 1, false); }
    let mut left = if limit < 0 { usize::MAX } else { limit as usize };
    let replaced = src.with_values(|s| old.with_values(|o| new.with_values(|r| {
        if o.is_empty() {
            let mut out = Vec::new();
            let mut pos = 0;
            out.extend_from_slice(r);
            left -= 1;
            while pos < s.len() && left != 0 {
                let end = pos + bytes_decode_unit(&s[pos..]).1;
                out.extend_from_slice(&s[pos..end]);
                out.extend_from_slice(r);
                pos = end;
                left -= 1;
            }
            out.extend_from_slice(&s[pos..]);
            return Some(out);
        }
        let mut hit = byte_window_index(s, o)?;
        let mut out = Vec::new();
        let mut start = 0;
        loop {
            out.extend_from_slice(&s[start..hit]);
            out.extend_from_slice(r);
            start = hit + o.len();
            left -= 1;
            if left == 0 { break; }
            let Some(next) = byte_window_index(&s[start..], o) else { break; };
            hit = start + next;
        }
        out.extend_from_slice(&s[start..]);
        Some(out)
    })));
    match replaced {
        Some(out) => Slice::literal(out),
        None => Slice::<u8>::default().append_slice(src, 1, false),
    }
}

pub fn split_bytes(src: Slice<u8>, sep: Slice<u8>) -> Slice<Slice<u8>> {
    src.with_values(|s| sep.with_values(|p| {
        let mut start = 0;
        let mut parts = Vec::new();
        if p.is_empty() {
            // Go makes len(src) slots for explode, even if multiple
            // bytes form one rune. The unused slots must be nil, and
            // the last slot retains its original capacity if reached.
            while start < s.len() {
                if parts.len() + 1 == s.len() {
                    parts.push(src.view(Some(start), None, None));
                    break;
                }
                let end = start + bytes_decode_unit(&s[start..]).1;
                parts.push(src.view(Some(start), Some(end), Some(end)));
                start = end;
            }
            let used = parts.len();
            parts.resize(s.len(), Slice::default());
            Slice::literal(parts).view(None, Some(used), None)
        } else {
            while let Some(match_at) = byte_window_index(&s[start..], p) {
                let end = start + match_at;
                parts.push(src.view(Some(start), Some(end), Some(end)));
                start = end + p.len();
            }
            parts.push(src.view(Some(start), None, None));
            Slice::literal(parts)
        }
    }))
}

pub fn join_bytes(parts: Slice<Slice<u8>>, sep: Slice<u8>) -> Slice<u8> {
    parts.with_values(|rows| match rows {
        [] => Slice::literal(Vec::new()),
        [only] => Slice::<u8>::default().append_slice(only.clone(), 1, false),
        _ => sep.with_values(|p| {
            let gaps = rows.len() - 1;
            if !p.is_empty() && p.len() >= (i64::MAX as usize) / gaps {
                panic!("bytes: Join output length overflow");
            }
            let total = rows.iter().try_fold(p.len() * gaps, |n, r| {
                n.checked_add(r.len() as usize).filter(|&m| m <= i64::MAX as usize)
            }).expect("bytes: Join output length overflow");
            let mut out = Vec::with_capacity(total);
            for (i, row) in rows.iter().enumerate() {
                if i != 0 { out.extend_from_slice(p); }
                row.with_values(|r| out.extend_from_slice(r));
            }
            Slice::literal(out)
        }),
    })
}

pub fn trim_space_bytes(src: Slice<u8>) -> Slice<u8> {
    let (lo,hi) = src.with_values(|s| {
        let mut pos = 0;
        let mut first = None;
        let mut last = 0;
        while pos < s.len() {
            let (c,w) = bytes_decode_unit(&s[pos..]);
            if !(matches!(c, 0x09..=0x0d | 0x20 | 0x85 | 0xa0 | 0x1680 | 0x2000..=0x200a
            | 0x2028 | 0x2029 | 0x202f | 0x205f | 0x3000)) {
                if first.is_none() { first = Some(pos); }
                last = pos + w;
            }
            pos += w;
        }
        (first,last)
    });
    match lo {
        Some(first) => src.view(Some(first), Some(hi), None),
        None => Slice::default(),
    }
}
