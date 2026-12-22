// A bounded first v1 Decoder slice. The caller proves a real in-memory
// io.Reader, a standalone decoding loop, and ordinary string-record inputs.
// No records are computed at translation time; this runtime consumes the
// same live reader, keeps read-ahead bytes, and fills each result on demand.
use crate::go_io::{unexpected_eof, GError, Reader};
use crate::go_slice::Slice;
use crate::go_std::json_value_end;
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
                    // Go concludes object records at '}' without requesting a
                    // lookahead byte; a scalar null observes the next byte/EOF.
                    if bytes[at] == b'{' || end < bytes.len() || last_error.is_some() {
                        let row = record(&bytes[at..end], names).ok_or_else(unexpected_eof)?;
                        self.used += end;
                        return Ok(Some(row));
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
