// Optional Go JSON v1 Token/More support, inserted inside live_window.
// It shares the actual Decoder read window and never constructs an array
// or object merely to enumerate its tokens.
use crate::go_closed_any::{JsonDelim, ScalarAny};

#[derive(Clone, Copy, PartialEq, Eq)]
enum TokenState {
    Top,
    ArrayStart,
    ArrayValue,
    ArrayComma,
    ObjectStart,
    ObjectKey,
    ObjectColon,
    ObjectValue,
    ObjectComma,
}

impl FrameReader {
    fn peek_json_token(&mut self) -> Result<u8, GError> {
        let mut pending = None;
        let mut i = self.consumed;
        loop {
            while let Some(&byte) = self.buffer.get(i) {
                if !super::space(byte) {
                    self.consumed = i;
                    return Ok(byte);
                }
                i += 1;
            }
            if pending.is_some() {
                return Err(pending);
            }
            // Keep the scan position across short reads, relative to the
            // shared refill's compaction. Unlike a successful peek, a
            // transport error does not commit the whitespace to consumed.
            let (dropped, err) = self.refill_bytes();
            i -= dropped;
            pending = err;
        }
    }
}

struct TokenCursor {
    input: FrameReader,
    state: TokenState,
    stack: Vec<TokenState>,
    use_number: bool,
}

impl TokenCursor {
    fn new(input: Reader) -> Self {
        Self { input: FrameReader::new(input), state: TokenState::Top,
            stack: Vec::new(), use_number: false }
    }

    fn value_allowed(&self) -> bool {
        matches!(self.state, TokenState::Top | TokenState::ArrayStart |
                 TokenState::ArrayValue | TokenState::ObjectValue)
    }

    fn value_end(&mut self) {
        self.state = match self.state {
            TokenState::ArrayStart | TokenState::ArrayValue => TokenState::ArrayComma,
            TokenState::ObjectValue => TokenState::ObjectComma,
            old => old,
        };
    }

    fn syntax_at_current(&self, byte: u8) -> GError {
        // Go token errors use InputOffset(), unlike the scanner's
        // one-based bad byte. The returned token error itself is not sticky.
        let context = match self.state {
            TokenState::ArrayComma => " after array element",
            TokenState::ObjectStart => "",
            TokenState::ObjectKey => " looking for beginning of object key string",
            TokenState::ObjectColon => " after object key",
            TokenState::ObjectComma => " after object key:value pair",
            _ => " looking for beginning of value",
        };
        let at = self.input.discarded + self.input.consumed as i64;
        let mut message = b"invalid character ".to_vec();
        quote_character(&mut message, byte);
        message.extend_from_slice(context.as_bytes());
        let own = SyntaxError(Rc::new(SyntaxFields {
            offset: Ptr::new(at), message: Str::new(&message),
        }));
        crate::go_error::new_json_syntax(own)
    }

    fn scalar(&mut self) -> Result<ScalarAny, GError> {
        let frame = match self.input.next(crate::go_io::is_eof) {
            Ok(frame) => frame,
            Err(End::Eof) => return Err(crate::go_io::eof()),
            Err(End::UnexpectedEof) => return Err(crate::go_io::unexpected_eof()),
            Err(End::Io(error)) | Err(End::Syntax(error)) => return Err(error),
        };
        let value = super::numbered::box_frame(frame).ok_or_else(crate::go_io::unexpected_eof)?;
        if self.use_number {
            return Ok(value);
        }
        match value {
            ScalarAny::JsonNumber(number) => {
                // The first default Token profile authorizes only an
                // independently proved finite exact literal input. The
                // actual incremental general profile keeps UseNumber.
                let digits = std::str::from_utf8(number.0.bytes()).expect("ASCII Go JSON number");
                let number = digits.parse::<f64>().expect("proved finite Go JSON number lexeme");
                assert!(number.is_finite(), "outside certified finite default JSON Token profile");
                Ok(ScalarAny::Float64(number))
            }
            value => Ok(value),
        }
    }

    fn token(&mut self) -> Result<ScalarAny, GError> {
        loop {
            let byte = self.input.peek_json_token()?;
            match byte {
                b'[' | b'{' if self.value_allowed() => {
                    self.input.consumed += 1;
                    self.stack.push(self.state);
                    self.state = if byte == b'[' { TokenState::ArrayStart } else { TokenState::ObjectStart };
                    return Ok(ScalarAny::JsonDelim(JsonDelim(i32::from(byte))));
                }
                b']' if matches!(self.state, TokenState::ArrayStart | TokenState::ArrayComma) => {
                    self.input.consumed += 1;
                    self.state = self.stack.pop().expect("Go JSON Token counted array");
                    self.value_end();
                    return Ok(ScalarAny::JsonDelim(JsonDelim(i32::from(byte))));
                }
                b'}' if matches!(self.state, TokenState::ObjectStart | TokenState::ObjectComma) => {
                    self.input.consumed += 1;
                    self.state = self.stack.pop().expect("Go JSON Token counted object");
                    self.value_end();
                    return Ok(ScalarAny::JsonDelim(JsonDelim(i32::from(byte))));
                }
                b':' if self.state == TokenState::ObjectColon => {
                    self.input.consumed += 1;
                    self.state = TokenState::ObjectValue;
                }
                b',' if self.state == TokenState::ArrayComma => {
                    self.input.consumed += 1;
                    self.state = TokenState::ArrayValue;
                }
                b',' if self.state == TokenState::ObjectComma => {
                    self.input.consumed += 1;
                    self.state = TokenState::ObjectKey;
                }
                b'[' | b'{' | b']' | b'}' | b':' | b',' => return Err(self.syntax_at_current(byte)),
                b'"' if matches!(self.state, TokenState::ObjectStart | TokenState::ObjectKey) => {
                    let key = self.scalar()?;
                    self.state = TokenState::ObjectColon;
                    return Ok(key);
                }
                _ if self.value_allowed() => {
                    let value = self.scalar()?;
                    self.value_end();
                    return Ok(value);
                }
                _ => return Err(self.syntax_at_current(byte)),
            }
        }
    }
}

#[derive(Clone)]
pub(crate) struct TokenDecoder(crate::go_ptr::Ptr<TokenCursor>);

impl TokenDecoder {
    pub(crate) fn new(input: Reader) -> Self {
        Self(crate::go_ptr::Ptr::new(TokenCursor::new(input)))
    }

    pub(crate) fn set_use_number(&self) {
        self.0.with_mut(|d| d.use_number = true);
    }

    pub(crate) fn token(&self) -> (ScalarAny, GError) {
        match self.0.with_mut(TokenCursor::token) {
            Ok(value) => (value, None),
            Err(status) => (ScalarAny::Nil, status),
        }
    }

    pub(crate) fn more(&self) -> bool {
        self.0.with_mut(|d| d.input.peek_json_token().is_ok_and(|b| b != b']' && b != b'}'))
    }
}
