use crate::{go_ptr::Ptr, go_slice::Slice, go_string::Str};

#[derive(Debug)]
pub(crate) struct DecodeError;

pub(crate) type DecodeResult<T> = Result<T, DecodeError>;

pub(crate) struct RecordReader<'a> {
    rest: &'a [u8],
}

// A given schema uses only a subset of the field readers.
#[allow(dead_code)]
impl<'a> RecordReader<'a> {
    fn ws(&mut self) {
        while matches!(self.rest.first().copied(), Some(b' ' | b'\n' | b'\r' | b'\t')) {
            self.rest = &self.rest[1..];
        }
    }

    fn take(&mut self, byte: u8) -> bool {
        self.ws();
        if let Some(rest) = self.rest.strip_prefix(&[byte]) {
            self.rest = rest;
            true
        } else {
            false
        }
    }

    fn expect(&mut self, byte: u8) -> DecodeResult<()> {
        if self.take(byte) { Ok(()) } else { Err(DecodeError) }
    }

    fn keyword(&mut self, value: &[u8]) -> bool {
        self.ws();
        if let Some(rest) = self.rest.strip_prefix(value) {
            self.rest = rest;
            true
        } else {
            false
        }
    }

    fn next_byte(&mut self) -> DecodeResult<u8> {
        let (&first, rest) = self.rest.split_first().ok_or(DecodeError)?;
        self.rest = rest;
        Ok(first)
    }

    fn text(&mut self) -> DecodeResult<Vec<u8>> {
        self.expect(b'"')?;
        let mut buf = Vec::new();
        loop {
            match self.next_byte()? {
                b'"' => {
                    std::str::from_utf8(&buf).map_err(|_| DecodeError)?;
                    return Ok(buf);
                }
                b'\\' => buf.push(match self.next_byte()? {
                    b'"' => b'"',
                    b'\\' => b'\\',
                    b'/' => b'/',
                    b'b' => 8,
                    b'f' => 12,
                    b'n' => b'\n',
                    b'r' => b'\r',
                    b't' => b'\t',
                    _ => return Err(DecodeError),
                }),
                0..=31 => return Err(DecodeError),
                ch => buf.push(ch),
            }
        }
    }

    pub(crate) fn read_int(&mut self) -> DecodeResult<i64> {
        if self.keyword(b"null") {
            return Ok(0);
        }
        let mut n = if self.rest.first() == Some(&b'-') { 1 } else { 0 };
        let first = n;
        while self.rest.get(n).is_some_and(u8::is_ascii_digit) {
            n += 1;
        }
        if n == first || (n - first > 1 && self.rest[first] == b'0') {
            return Err(DecodeError);
        }
        let (digits, rest) = self.rest.split_at(n);
        let value = std::str::from_utf8(digits).map_err(|_| DecodeError)?
            .parse::<i64>().map_err(|_| DecodeError)?;
        self.rest = rest;
        Ok(value)
    }

    pub(crate) fn read_bool(&mut self) -> DecodeResult<bool> {
        if self.keyword(b"true") {
            Ok(true)
        } else if self.keyword(b"false") || self.keyword(b"null") {
            Ok(false)
        } else {
            Err(DecodeError)
        }
    }

    pub(crate) fn read_string(&mut self) -> DecodeResult<Str> {
        if self.keyword(b"null") {
            Ok(Str::default())
        } else {
            Ok(Str::new(&self.text()?))
        }
    }

    pub(crate) fn read_strings(&mut self) -> DecodeResult<Slice<Str>> {
        if self.keyword(b"null") {
            return Ok(Slice::default());
        }
        self.expect(b'[')?;
        let mut out = Vec::new();
        if !self.take(b']') {
            loop {
                if out.len() == 32 {
                    return Err(DecodeError);
                }
                out.push(self.read_string()?);
                if self.take(b']') {
                    break;
                }
                self.expect(b',')?;
            }
        }
        // Empty [] must be a nonnil slice. The compiler's typed-use proof
        // admits element/length/nil observations but no spare-capacity
        // observation, slicing, append, slice copy, or header escape.
        Ok(Slice::literal(out))
    }

    fn finish(&mut self) -> DecodeResult<()> {
        self.ws();
        if self.rest.is_empty() { Ok(()) } else { Err(DecodeError) }
    }
}

// This safe bounded decoder implements the certified grammar, not general
// encoding/json/v2. It consumes the actual source bytes and stores each
// member in its corresponding live record slot in source order.
pub(crate) fn decode_record<T: Default>(
    input: &[u8],
    dst: Ptr<T>,
    mut set_field: impl FnMut(&[u8], &mut RecordReader<'_>, &mut T) -> DecodeResult<()>,
) -> DecodeResult<()> {
    if input.len() > 4096 || dst.is_nil() {
        return Err(DecodeError);
    }
    let mut parser = RecordReader { rest: input };
    if parser.keyword(b"null") {
        parser.finish()?;
        dst.with_mut(|value| *value = T::default());
        return Ok(());
    }
    parser.expect(b'{')?;
    let mut seen = std::collections::BTreeSet::new();
    if !parser.take(b'}') {
        loop {
            let member = parser.text()?;
            if seen.len() == 16 || !seen.insert(member.clone()) {
                return Err(DecodeError);
            }
            parser.expect(b':')?;
            dst.with_mut(|value| set_field(&member, &mut parser, value))?;
            if parser.take(b'}') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    parser.finish()
}
