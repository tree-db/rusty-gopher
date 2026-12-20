// Scoped stock Go v2 JSON syntax used by a typed, fresh-record adapter.
// No generic value tree, public parser API, or I/O/streaming transport.
use crate::{go_ptr::Ptr, go_slice::Slice, go_string::Str};
use std::collections::HashSet;

type Decode<T> = Result<T, ()>;

pub(crate) fn read_record<T: Default>(
    bytes: Slice<u8>, record: Ptr<T>,
    field: impl Fn(&mut Reader<'_>, &mut T, &[u8]) -> Decode<()>,
) {
    bytes.with_values(|input| read_record_input(input, record, field));
}

pub(crate) fn read_record_string<T: Default>(
    value: Str, record: Ptr<T>,
    field: impl Fn(&mut Reader<'_>, &mut T, &[u8]) -> Decode<()>,
) {
    read_record_input(value.bytes(), record, field);
}

fn read_record_input<T: Default>(
    input: &[u8], record: Ptr<T>,
    field: impl Fn(&mut Reader<'_>, &mut T, &[u8]) -> Decode<()>,
) {
    // Admission only allows a fresh local passed by its direct address.
    // Commit each decoded field before examining the following delimiter.
    let _: Decode<()> = record.with_mut(|row| {
        let mut d = Reader { input, i: 0 };
        if d.literal(b"null") {
            *row = T::default();
            return Ok(());
        }
        d.expect(b'{')?;
        if d.eat(b'}') { return Ok(()); }
        let mut seen = HashSet::new();
        loop {
            let key = d.name(&mut seen)?;
            field(&mut d, row, &key)?;
            if d.eat(b'}') { return Ok(()); }
            d.expect(b',')?;
        }
        // Remaining bytes can make Go return an error, but this call
        // discards it and does not roll back an already-decoded object.
    });
}

pub(crate) struct Reader<'a> {
    input: &'a [u8],
    i: usize,
}

impl<'a> Reader<'a> {
    fn space(&mut self) {
        while matches!(self.input.get(self.i), Some(b' ' | b'\r' | b'\n' | b'\t')) { self.i += 1; }
    }

    fn peek(&mut self) -> Option<u8> {
        self.space();
        self.input.get(self.i).copied()
    }

    fn eat(&mut self, ch: u8) -> bool {
        if self.peek() != Some(ch) { return false; }
        self.i += 1;
        true
    }

    fn expect(&mut self, ch: u8) -> Decode<()> {
        if self.eat(ch) { Ok(()) } else { Err(()) }
    }

    fn literal(&mut self, token: &[u8]) -> bool {
        self.space();
        if !self.input[self.i..].starts_with(token) { return false; }
        self.i += token.len();
        true
    }

    fn raw(&mut self) -> Decode<u8> {
        let b = *self.input.get(self.i).ok_or(())?;
        self.i += 1;
        Ok(b)
    }

    fn hex4(&mut self) -> Decode<u32> {
        let mut n = 0;
        for _ in 0..4 {
            let b = self.raw()?;
            let h = match b {
                b'0'..=b'9' => b - b'0',
                b'a'..=b'f' => 10 + b - b'a',
                b'A'..=b'F' => 10 + b - b'A',
                _ => return Err(()),
            };
            n = n * 16 + u32::from(h);
        }
        Ok(n)
    }

    fn text(&mut self) -> Decode<Vec<u8>> {
        self.expect(b'"')?;
        let mut out = Vec::new();
        loop {
            match self.raw()? {
                b'"' => { std::str::from_utf8(&out).map_err(|_| ())?; return Ok(out); }
                b'\\' => match self.raw()? {
                    b'"' => out.push(b'"'), b'\\' => out.push(b'\\'), b'/' => out.push(b'/'),
                    b'b' => out.push(8), b'f' => out.push(12), b'n' => out.push(10), b'r' => out.push(13),
                    b't' => out.push(9),
                    b'u' => {
                        let first = self.hex4()?;
                        let cp = if (0xd800..=0xdbff).contains(&first) {
                            if self.raw()? != b'\\' || self.raw()? != b'u' { return Err(()); }
                            let second = self.hex4()?;
                            if !(0xdc00..=0xdfff).contains(&second) { return Err(()); }
                            0x10000 + (first - 0xd800) * 1024 + second - 0xdc00
                        } else { first };
                        let mut utf = [0; 4];
                        out.extend_from_slice(char::from_u32(cp).ok_or(())?.encode_utf8(&mut utf).as_bytes());
                    },
                    _ => return Err(()),
                },
                0..=31 => return Err(()),
                b => out.push(b),
            }
        }
    }

    fn digits(&mut self) -> Decode<()> {
        let start = self.i;
        while matches!(self.input.get(self.i), Some(b'0'..=b'9')) { self.i += 1; }
        if start == self.i { Err(()) } else { Ok(()) }
    }

    fn number(&mut self) -> Decode<&'a [u8]> {
        self.space();
        let start = self.i;
        if self.input.get(self.i) == Some(&b'-') { self.i += 1; }
        match self.input.get(self.i) {
            Some(b'0') => self.i += 1,
            Some(b'1'..=b'9') => self.digits()?,
            _ => return Err(()),
        }
        if self.input.get(self.i) == Some(&b'.') {
            self.i += 1;
            self.digits()?;
        }
        if matches!(self.input.get(self.i), Some(b'e' | b'E')) {
            self.i += 1;
            if matches!(self.input.get(self.i), Some(b'+' | b'-')) { self.i += 1; }
            self.digits()?;
        }
        Ok(&self.input[start..self.i])
    }

    pub(crate) fn read_int(&mut self) -> Decode<i64> {
        if self.literal(b"null") { return Ok(0); }
        std::str::from_utf8(self.number()?).map_err(|_| ())?.parse::<i64>().map_err(|_| ())
    }

    pub(crate) fn read_bool(&mut self) -> Decode<bool> {
        if self.literal(b"true") { return Ok(true); }
        if self.literal(b"false") || self.literal(b"null") { return Ok(false); }
        Err(())
    }

    pub(crate) fn read_string(&mut self) -> Decode<Str> {
        if self.literal(b"null") { return Ok(Str::default()); }
        Ok(Str::new(&self.text()?))
    }

    pub(crate) fn read_strings(&mut self, dst: &mut Slice<Str>) -> Decode<()> {
        if self.literal(b"null") { *dst = Slice::default(); return Ok(()); }
        self.expect(b'[')?;
        let mut values = Vec::new();
        if self.eat(b']') {
            *dst = Slice::literal(values);
            return Ok(());
        }
        let status = loop {
            // Go extends and zeroes a slot before every element parse,
            // including the attempt when the next delimiter is malformed.
            match self.read_string() {
                Ok(s) => values.push(s),
                Err(()) => { values.push(Str::default()); break Err(()); },
            }
            if self.eat(b']') { break Ok(()); }
            if !self.eat(b',') { values.push(Str::default()); break Err(()); }
        };
        // The compiler proves no observable capacity or preexisting backing.
        *dst = Slice::literal(values);
        status
    }

    fn name(&mut self, seen: &mut HashSet<Vec<u8>>) -> Decode<Vec<u8>> {
        let key = self.text()?;
        if !seen.insert(key.clone()) { return Err(()); }
        self.expect(b':')?;
        Ok(key)
    }

    pub(crate) fn skip(&mut self) -> Decode<()> {
        enum Frame { Array, Object(HashSet<Vec<u8>>) }
        // Only parser state and keys of the enclosing objects, not decoded values.
        let mut frames = Vec::new();
        'value: loop {
            match self.peek() {
                Some(b'[') => {
                    if frames.len() + 1 >= 10000 { return Err(()); }
                    self.i += 1;
                    if !self.eat(b']') {
                        frames.push(Frame::Array);
                        continue 'value;
                    }
                },
                Some(b'{') => {
                    if frames.len() + 1 >= 10000 { return Err(()); }
                    self.i += 1;
                    if !self.eat(b'}') {
                        let mut keys = HashSet::new();
                        self.name(&mut keys)?;
                        frames.push(Frame::Object(keys));
                        continue 'value;
                    }
                },
                Some(b'"') => { self.text()?; },
                Some(b't') if self.literal(b"true") => {},
                Some(b'f') if self.literal(b"false") => {},
                Some(b'n') if self.literal(b"null") => {},
                Some(b'-' | b'0'..=b'9') => { self.number()?; },
                _ => return Err(()),
            }
            while let Some(frame) = frames.last_mut() {
                let close = match frame { Frame::Array => b']', Frame::Object(_) => b'}' };
                if self.eat(close) {
                    frames.pop();
                } else {
                    self.expect(b',')?;
                    if let Frame::Object(keys) = frame { self.name(keys)?; }
                    continue 'value;
                }
            }
            return Ok(());
        }
    }
}

// Only a proved closed command may observe decoded indexes. Use Go's
// traceback-suppressed terminal panic, not a Rust bounds assertion.
pub(crate) fn record_strings_index(value: Slice<Str>, idx: i64) -> Str {
    checked_strings_index(value, i128::from(idx))
}

pub(crate) fn checked_strings_index(value: Slice<Str>, idx: i128) -> Str {
    value.with_values(|items| {
        usize::try_from(idx).ok().and_then(|i| items.get(i)).cloned()
    }).unwrap_or_else(|| terminal_json_index_panic(idx, value.len() as usize))
}

pub(crate) fn record_string_byte(value: Str, idx: i64) -> u8 {
    let bytes = value.bytes();
    usize::try_from(idx).ok().and_then(|i| bytes.get(i)).copied()
        .unwrap_or_else(|| terminal_json_index_panic(idx, bytes.len()))
}

fn terminal_json_index_panic(idx: impl Into<i128>, length: usize) -> ! {
    let idx = idx.into();
    let detail = if idx < 0 {
        format!("runtime error: index out of range [{idx}]")
    } else {
        format!("runtime error: index out of range [{idx}] with length {length}")
    };
    terminal_json_panic(detail.as_bytes());
}

fn terminal_json_panic(err: &[u8]) -> ! {
    use std::io::Write as _;
    let _ = std::io::stdout().lock().flush();
    let mut stderr = std::io::stderr().lock();
    let _ = stderr.write_all(b"panic: ");
    for (i, part) in err.split(|&c| c == b'\n').enumerate() {
        if i != 0 { let _ = stderr.write_all(b"\n\t"); }
        let _ = stderr.write_all(part);
    }
    let _ = stderr.write_all(b"\n");
    let _ = stderr.flush();
    std::process::exit(2)
}
