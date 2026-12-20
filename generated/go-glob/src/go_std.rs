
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

pub fn strings_index(src: Str, needle: Str) -> i64 {
    let bytes=src.bytes();
    let pattern=needle.bytes();
    match pattern {
        [] => 0,
        [b] => bytes.iter().position(|x| x==b).map_or(-1, |i| i as i64),
        _ if bytes.len()>=514 => strings_index_sparse_then_long(bytes, pattern).map_or(-1, |i| i as i64),
        _ => bytes.windows(pattern.len()).position(|window| window==pattern)
            .map_or(-1, |i| i as i64),
    }
}

// Keep the general long matcher as a separate, unchanged hot loop.
// The sparse prefix pays for itself only after four full lead-free blocks.
#[inline(always)]
fn strings_index_sparse_then_long(bytes: &[u8], pattern: &[u8]) -> Option<usize> {
    let lead = pattern[0];
    let count = bytes.len().checked_sub(pattern.len())? + 1;
    if count <= 512 || bytes[0] == lead {
        return strings_index_long::<true>(bytes, pattern);
    }
    let mut skipped = strings_index_skip_no_lead(&bytes[..count], lead);
    if skipped < 128 {
        // An isolated early lead can stop the bulk scan even when most of
        // the remaining subject is lead-free. Certify its whole candidate
        // block first, then try the fast skip once more after that block.
        let next = skipped + 32;
        let rest = &bytes[next..count]; // count > 512, skipped < 128
        if rest[..128].contains(&lead) {
            return strings_index_long::<true>(bytes, pattern);
        }
        let tail = pattern.len() - 1;
        if let Some(found) = strings_index_long::<false>(&bytes[skipped..next + tail], pattern) {
            return Some(skipped + found);
        }
        skipped = next + 128 + strings_index_skip_no_lead(&rest[128..], lead);
    }
    if skipped == count {
        return None;
    }
    // A rebased tail is not early in the original search. Keep its
    // word filter active even if the first probes collide.
    strings_index_long::<false>(&bytes[skipped..], pattern).map(|found| skipped + found)
}

// Skip only whole blocks that cannot contain the first byte. A nonzero
// mask is never interpreted as a byte index: subtraction can borrow a
// bit into a neighboring lane, but cannot hide the first zero lane.
#[inline(never)]
fn strings_index_skip_no_lead(bytes: &[u8], lead: u8) -> usize {
    #[inline(always)]
    fn hit(word: &[u8], repeated: u64) -> u64 {
        let x = u64::from_le_bytes(word.try_into().expect("eight scan bytes")) ^ repeated;
        x.wrapping_sub(0x0101010101010101) & !x & 0x8080808080808080
    }

    let repeated = u64::from_le_bytes([lead; 8]);
    let mut skipped = 0;
    for block in bytes.chunks_exact(32) {
        let any = hit(&block[..8], repeated)
            | hit(&block[8..16], repeated)
            | hit(&block[16..24], repeated)
            | hit(&block[24..], repeated);
        if any != 0 {
            break;
        }
        skipped += 32;
    }
    skipped
}

#[inline(never)]
fn strings_index_long<const ALLOW_EARLY_DENSE: bool>(bytes: &[u8], pattern: &[u8]) -> Option<usize> {
    const PREFIX: usize = 16;
    let count = bytes.len().checked_sub(pattern.len())?+1;
    let prefix = if ALLOW_EARLY_DENSE { PREFIX } else { 0 };
    if ALLOW_EARLY_DENSE {
        let mut windows = bytes.windows(pattern.len());
        if count<=512 {return windows.position(|w| w==pattern);}
        if let Some(found) = windows.take(PREFIX).position(|w| w==pattern) {
            return Some(found);
        }
    }
    let tail = pattern.len() - 1;
    let center = pattern.len() / 2;
    let mut false_hits = 0;
    let mut i = prefix;
    let words = u64::from_le_bytes([pattern[0]; 8]);
    let centers = u64::from_le_bytes([pattern[center]; 8]);
    let ends = u64::from_le_bytes([pattern[tail]; 8]);
    // Set the high bit of each byte lane that is exactly zero. Masking
    // the input high bit prevents carries crossing byte boundaries.
    #[inline(always)]
    fn zero_lanes(x: u64) -> u64 {
        const LOW: u64 = 0x7f7f7f7f7f7f7f7f;
        !(x | ((x & LOW) + LOW)) & !LOW
    }
    #[inline(always)]
    fn word(chunk: &[u8]) -> u64 {
        u64::from_le_bytes(chunk.try_into().expect("eight scan bytes"))
    }
    let first_blocks = bytes[prefix..count].chunks_exact(8);
    let mid_blocks = bytes[prefix + center..count + center].chunks_exact(8);
    let last_blocks = bytes[prefix + tail..].chunks_exact(8);
    for ((first, mid), last) in first_blocks.zip(mid_blocks).zip(last_blocks) {
        let mut mask = zero_lanes(word(first) ^ words);
        if mask != 0 {
            mask &= zero_lanes(word(mid) ^ centers) & zero_lanes(word(last) ^ ends);
            while mask != 0 {
                let pos = i + (mask.trailing_zeros() as usize / 8);
                if bytes[pos..].starts_with(pattern) { return Some(pos); }
                if ALLOW_EARLY_DENSE {
                    false_hits += 1;
                    if false_hits == 8 && pos < PREFIX + 64 {
                        return bytes[pos + 1..].windows(pattern.len()).position(|w| w == pattern)
                            .map(|k| pos + 1 + k);
                    }
                }
                mask &= mask - 1;
            }
        }
        i += 8;
    }
    for pos in i..count {
        if bytes[pos] == pattern[0] && bytes[pos + center] == pattern[center]
            && bytes[pos + tail] == pattern[tail] && bytes[pos..].starts_with(pattern) {
            return Some(pos);
        }
    }
    None
}

pub(crate) fn byte_window_index(bytes:&[u8], needle:&[u8])->Option<usize>{
    match needle {
        []=>Some(0),
        [b]=>bytes.iter().position(|x|x==b),
        _=>bytes.windows(needle.len()).position(|w| w==needle)
    }
}

pub fn strings_split(src:Str, sep:Str)->Slice<Str>{
    strings_split_literal(src,sep.bytes())
}
pub fn strings_split_literal(src:Str, pattern:&[u8])->Slice<Str>{
    Slice::literal(strings_split_owned(src,pattern))
}
pub(crate) fn strings_split_owned(src:Str, pattern:&[u8])->Vec<Str>{
    let bytes=src.bytes();
    if pattern.is_empty(){
        let mut fields=Vec::with_capacity(src.char_indices().count());
        let mut chars=src.char_indices().map(|(i,_)|i).peekable();
        while let Some(start)=chars.next(){
            fields.push(src.view(Some(start),Some(chars.peek().copied().unwrap_or(bytes.len()))));
        }
        return fields;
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
        let end=start+relative;
        fields.push(src.view(Some(start),Some(end)));
        start=end+pattern.len();
    }
    fields.push(src.view(Some(start),None));
    fields
}

pub fn strings_has_suffix(s:Str, suffix:Str)->bool{
    s.bytes().ends_with(suffix.bytes())
}

pub fn strings_has_prefix(src: Str, prefix: Str) -> bool {
    src.bytes().starts_with(prefix.bytes())
}
