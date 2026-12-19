
use crate::go_string::Str;
use crate::go_slice::Slice;
use std::rc::Rc;

pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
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

pub fn search(n: i64, mut check: impl FnMut(i64) -> bool) -> i64 {
 let (mut lo,mut hi)=(0,n);
 while lo<hi {let mid=lo+(hi-lo)/2; if check(mid){hi=mid;} else {lo=mid+1;}}
 lo
}

pub(crate) fn byte_window_index(bytes:&[u8], needle:&[u8])->Option<usize>{
    match needle {
        []=>Some(0),
        [b]=>bytes.iter().position(|x|x==b),
        _=>bytes.windows(needle.len()).position(|w| w==needle)
    }
}

pub fn bytes_index(src: Slice<u8>, needle:Slice<u8>)->i64{
    src.with_values(|bytes| needle.with_values(|pattern|byte_window_index(bytes,pattern)))
       .map_or(-1,|i|i as i64)
}

pub fn bytes_has_suffix(src:Slice<u8>, needle:Slice<u8>)->bool{
    src.with_values(|bytes|needle.with_values(|pattern|bytes.ends_with(pattern)))
}

pub fn strings_split_after(src:Str, sep:Str)->Slice<Str>{
    let bytes=src.bytes();
    let pattern=sep.bytes();
    if pattern.is_empty(){
        let mut fields=Vec::with_capacity(src.char_indices().count());
        let mut it=src.char_indices().map(|(i,_)|i).peekable();
        while let Some(start)=it.next(){
            fields.push(src.view(Some(start),Some(it.peek().copied().unwrap_or(bytes.len()))));
        }
        return Slice::literal(fields);
    }
    let mut count=1usize;
    let mut start=0usize;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        start+=relative+pattern.len();
        count+=1;
    }
    let mut fields=Vec::with_capacity(count);
    start=0;
    while let Some(relative)=byte_window_index(&bytes[start..],pattern){
        let end=start+relative+pattern.len();
        fields.push(src.view(Some(start),Some(end)));
        start=end;
    }
    fields.push(src.view(Some(start),None));
    Slice::literal(fields)
}

pub fn strings_trim_space(src: Str)->Str{
    use crate::go_string::raw_rune;
    fn space(c:i32)->bool{
      matches!(c,0x09..=0x0d|0x20|0x85|0xa0|0x1680|0x2000..=0x200a|0x2028|0x2029|0x202f|0x205f|0x3000)
    }
    let b=src.bytes();
    let mut lo=0;
    let mut hi=b.len();
    while lo<hi {
       let (c,width)=raw_rune(&b[lo..hi]);
       if !space(c){break;}
       lo+=width;
    }
    while lo<hi {
       // Find the possible lead byte of the last UTF-8 width, never
       // scanning past the (at most four-byte) candidate. If malformed
       // the final byte is RuneError and therefore not whitespace.
       let mut i=hi-1;
       while i>lo && i>hi.saturating_sub(4) && b[i]&0xc0==0x80{i-=1;}
       let (c,width)=raw_rune(&b[i..hi]);
       if i+width!=hi || !space(c){break;}
       hi=i;
    }
    if lo==hi {Str::default()} else {src.view(Some(lo),Some(hi))}
}

pub fn replace_all_bytes(src: Slice<u8>, old: Slice<u8>, new: Slice<u8>) -> Slice<u8> {
    // Go's DecodeRune advances one byte for each malformed UTF-8 encoding.
    fn rune_width(bytes: &[u8]) -> usize {
        let width = match bytes[0] {
            0..=127 => return 1,
            194..=223 => 2,
            224..=239 => 3,
            240..=244 => 4,
            _ => return 1,
        };
        if bytes.get(..width).is_some_and(|b| std::str::from_utf8(b).is_ok()) {
            width
        } else {
            1
        }
    }
    let replaced = src.with_values(|s| old.with_values(|o| new.with_values(|r| {
        if o.is_empty() {
            let mut out = Vec::new();
            let mut pos = 0;
            out.extend_from_slice(r);
            while pos < s.len() {
                let end = pos + rune_width(&s[pos..]);
                out.extend_from_slice(&s[pos..end]);
                out.extend_from_slice(r);
                pos = end;
            }
            return Some(out);
        }
        let mut hit = s.windows(o.len()).position(|w| w == o)?;
        let mut out = Vec::new();
        let mut start = 0;
        loop {
            out.extend_from_slice(&s[start..hit]);
            out.extend_from_slice(r);
            start = hit + o.len();
            let Some(next) = s[start..].windows(o.len()).position(|w| w == o) else {
                break;
            };
            hit = start + next;
        }
        out.extend_from_slice(&s[start..]);
        Some(out)
    })));
    match replaced {
        // Go uses make for at least one match: cap equals len, even when
        // replacing everything with nothing makes a non-nil empty slice.
        Some(out) => Slice::literal(out),
        // With no match Go copies with append([]byte(nil), s...), retaining
        // nil for zero bytes and using its allocator size class otherwise.
        None => Slice::<u8>::default().append_slice(src, 1, false),
    }
}

pub fn trim_suffix_bytes(src: Slice<u8>, suffix: Slice<u8>) -> Slice<u8> {
    let drop = src.with_values(|s| suffix.with_values(|x| if s.ends_with(x) {x.len()} else {0}));
    if drop == 0 {
        src
    } else {
        // Keep the original backing and capacity, even for an empty result.
        src.view(None, Some(src.len() as usize - drop), None)
    }
}
