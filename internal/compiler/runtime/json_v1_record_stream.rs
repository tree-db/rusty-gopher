// A bounded first v1 Decoder slice. The caller proves a real in-memory
// io.Reader, a standalone decoding loop, and ordinary string-record inputs.
// No records are computed at translation time; this runtime consumes the
// same live reader, keeps read-ahead bytes, and fills each result on demand.
use crate::go_io::{unexpected_eof, GError, Reader};
use crate::go_slice::Slice;
use crate::go_string::Str;

pub(crate) struct RecordDecoder {
    input: Reader,
    bytes: Vec<u8>,
    used: usize,
    go_capacity: usize,
    eof: bool,
}

impl RecordDecoder {
    pub(crate) fn new(input: Reader) -> Self {
        Self { input, bytes: Vec::new(), used: 0, go_capacity: 0, eof: false }
    }

    pub(crate) fn next_record(&mut self, names: &[&[u8]]) -> Result<Option<Vec<Str>>, GError> {
        let Some(frame) = self.next_frame()? else { return Ok(None) };
        record(frame, names).map(Some).ok_or_else(unexpected_eof)
    }

    // Only a certified ordinary stream is admitted. The original case
    // uses strings.Reader, which returns read bytes or the singleton EOF.
    // Do not pass an arbitrary Reader until its complete result interop
    // is admitted. Successful decoded JSON null is not reader EOF.
    fn next_frame(&mut self) -> Result<Option<&[u8]>, GError> {
        if self.eof {
            return Ok(None);
        }
        // The admitted StringReader returns EOF only when the source has no
        // bytes left; keep the refill error local like Go Decoder.readValue.
        let mut last_error = None;
        loop {
            let bytes = &self.bytes[self.used..];
            if let Some(at) = bytes.iter().position(|b| !space(*b)) {
                if let Some(end) = json_value_end(bytes) {
                    // Closing a top-level object or array is immediately
                    // decisive. Scalars wait for a lookahead byte or EOF;
                    // a number at the read boundary can be longer than it looks.
                    if matches!(bytes[at], b'{' | b'[') || end < bytes.len() || last_error.is_some() {
                        let start = self.used + at;
                        self.used += end;
                        return Ok(Some(&self.bytes[start..self.used]));
                    }
                }
                if last_error.is_some() {
                    return Err(unexpected_eof());
                }
            } else if last_error.is_some() {
                self.eof = true;
                return Ok(None);
            }

            // Go1.26.3 Decoder.refill first removes the consumed prefix,
            // then requests all spare bytes; cap doubles plus minRead (512).
            // Track logical Go capacity independently of Rust's Vec growth.
            if self.used != 0 {
                self.bytes.drain(..self.used);
                self.used = 0;
            }
            if self.go_capacity - self.bytes.len() < 512 {
                self.go_capacity = self.go_capacity * 2 + 512;
            }
            let spare = self.go_capacity - self.bytes.len();
            let window = Slice::<u8>::make(spare, None);
            let (n, err) = self.input.read(window.clone());
            assert!(n >= 0 && (n as usize) <= spare, "certified Go JSON reader count");
            window.with_values(|b| self.bytes.extend_from_slice(&b[..n as usize]));
            last_error = err;
        }
    }
}

fn space(c: u8) -> bool {
    matches!(c, b' ' | b'\t' | b'\r' | b'\n')
}

fn ws(b: &[u8], i: &mut usize) {
    while b.get(*i).copied().is_some_and(space) {
        *i += 1;
    }
}

fn hex4(b: &[u8], i: &mut usize) -> Option<u16> {
    let end = (*i).checked_add(4)?;
    let h = b.get(*i..end)?;
    let mut result = 0u16;
    for d in h {
        result = result * 16 + (*d as char).to_digit(16)? as u16;
    }
    *i = end;
    Some(result)
}

fn text(b: &[u8], i: &mut usize) -> Option<Vec<u8>> {
    if b.get(*i) != Some(&b'"') {
        return None;
    }
    *i += 1;
    let mut out = Vec::new();
    loop {
        let c = *b.get(*i)?;
        *i += 1;
        match c {
            b'"' => return Some(out),
            b'\\' => {
                let code = *b.get(*i)?;
                *i += 1;
                match code {
                    b'u' => {
                        let upper = hex4(b, i)? as u32;
                        let mut scalar = upper;
                        if (0xd800..=0xdbff).contains(&upper) && b.get(*i..*i + 2) == Some(b"\\u".as_slice()) {
                            let mut look = *i + 2;
                            let lower = hex4(b, &mut look)? as u32;
                            if (0xdc00..=0xdfff).contains(&lower) {
                                scalar = 0x10000 + ((upper - 0xd800) << 10) + lower - 0xdc00;
                                *i = look;
                            }
                        }
                        let mut bytes = [0; 4];
                        out.extend_from_slice(char::from_u32(scalar).unwrap_or('\u{fffd}').encode_utf8(&mut bytes).as_bytes());
                    }
                    b'"' | b'\\' | b'/' => out.push(code),
                    b'b' => out.push(8),
                    b'f' => out.push(12),
                    b'n' => out.push(b'\n'),
                    b'r' => out.push(b'\r'),
                    b't' => out.push(b'\t'),
                    _ => return None,
                }
            }
            0..=31 => return None,
            _ => out.push(c),
        }
    }
}

// Supported destination names are ASCII. Go's simple-fold classes that
// connect a non-ASCII rune to ASCII are Kelvin sign/K and long s/S.
fn fold_matches(name: &[u8], key: &[u8]) -> bool {
    let Ok(key) = std::str::from_utf8(key) else { return false };
    name.iter().map(|b| b.to_ascii_uppercase() as char).eq(key.chars().map(|c| match c {
        '\u{212a}' => 'K',
        '\u{017f}' => 'S',
        _ => c.to_ascii_uppercase(),
    }))
}

fn record(b: &[u8], names: &[&[u8]]) -> Option<Vec<Str>> {
    let mut values = vec![Str::default(); names.len()];
    if b == b"null" {
        return Some(values);
    }
    if b.first() != Some(&b'{') {
        return None;
    }
    let mut i = 1;
    ws(b, &mut i);
    if b.get(i) == Some(&b'}') {
        return Some(values);
    }
    loop {
        let key = text(b, &mut i)?;
        ws(b, &mut i);
        if b.get(i) != Some(&b':') {
            return None;
        }
        i += 1;
        ws(b, &mut i);
        let n = json_value_end(b.get(i..)?)?;
        let end = i + n;
        let slot = names.iter().position(|x| *x == key.as_slice())
            .or_else(|| names.iter().position(|x| fold_matches(x, &key)));
        if let Some(slot) = slot {
            if b.get(i..end) != Some(b"null".as_slice()) {
                let mut at = i;
                let bytes = text(b, &mut at)?;
                if at != end {
                    return None;
                }
                values[slot] = Str::new(&bytes);
            }
        }
        i = end;
        ws(b, &mut i);
        match b.get(i) {
            Some(b'}') => return Some(values),
            Some(b',') => { i += 1; ws(b, &mut i); }
            _ => return None,
        }
    }
}

// Return the first complete value's end without consuming a following value.
// Stream decoder callers retain any read-ahead and know when EOF arrives.
fn json_value_end(b: &[u8]) -> Option<usize> {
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
