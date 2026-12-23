
mod live_window {
// Requires a complete native Reader error certificate. This window is
// not yet enabled in production; no file/error status is made up.
use crate::go_io::{GError, Reader};
use crate::go_slice::Slice;

#[derive(Clone)]
pub(super) enum End {
    Eof,
    UnexpectedEof,
    Io(GError),
    Syntax(GError),
}

pub(super) struct FrameReader {
    reader: Reader,
    buffer: Vec<u8>,
    consumed: usize,
    discarded: i64,
    go_capacity: usize,
    sticky: Option<End>,
}

impl FrameReader {
    pub(super) fn new(reader: Reader) -> Self {
        Self {
            reader, buffer: Vec::new(), consumed: 0, discarded: 0,
            go_capacity: 0, sticky: None,
        }
    }

    fn stop<T>(&mut self, end: End) -> Result<T, End> {
        self.sticky = Some(end.clone());
        Err(end)
    }

    fn take(&mut self, end: usize) -> &[u8] {
        let start = self.consumed;
        self.consumed = end;
        &self.buffer[start..end]
    }

    pub(super) fn next(&mut self, is_eof: impl Fn(&GError) -> bool) -> Result<&[u8], End> {
        if let Some(end) = &self.sticky {
            return Err(end.clone());
        }
        let mut scan = Scan::fresh();
        let mut i = self.consumed;
        let mut read_error = None;
        let mut non_space = false;
        loop {
            while let Some(&byte) = self.buffer.get(i) {
                // The looks-ahead byte on EndBeforeByte is not consumed.
                // Any real syntax fault reports the currently examined
                // byte's one-based absolute offset, not the read-ahead end.
                match scan.feed(byte) {
                    Step::Consume => {
                        non_space |= !super::space(byte);
                        i += 1;
                    }
                    Step::EndAfterByte => return Ok(self.take(i + 1)),
                    Step::EndBeforeByte => return Ok(self.take(i)),
                    Step::Syntax(reason) => {
                        let offset = self.discarded + (i as i64) + 1;
                        let e = SyntaxError::from_scanner(offset, byte, reason);
                        return self.stop(End::Syntax(crate::go_error::new_json_syntax(e)));
                    }
                }
            }
            if read_error.is_some() {
                if is_eof(&read_error) {
                    // Go models one space of lookahead on clean EOF only.
                    // This probe is not an actual byte and cannot introduce
                    // a reported syntax offset.
                    if let Step::EndBeforeByte = scan.feed(b' ') {
                        return Ok(self.take(i));
                    }
                    return self.stop(if non_space { End::UnexpectedEof } else { End::Eof });
                }
                return self.stop(End::Io(read_error));
            }
            if self.consumed > 0 {
                let start = self.consumed;
                self.buffer.drain(..start);
                self.discarded += start as i64;
                self.consumed = 0;
                i -= start;
            }
            const MIN_READ: usize = 512;
            if self.go_capacity - self.buffer.len() < MIN_READ {
                self.go_capacity = 2 * self.go_capacity + MIN_READ;
            }
            let spare = self.go_capacity - self.buffer.len();
            let dst = Slice::<u8>::make(spare, None);
            let (n, err) = self.reader.read(dst.clone());
            assert!(n >= 0 && (n as usize) <= spare, "proved ordinary Reader count");
            dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));
            read_error = err;
        }
    }
}

// Incremental Go encoding/json v1 stream scanner state. See the Go 1.26.3
// scanner and Decoder.readValue pins in the compiler-side source receipt.
// An incoming byte is not necessarily consumed: top-level scalar framing
// uses it only as lookahead; the following Decode must see it again.
enum Step {
    Consume,
    EndAfterByte,
    EndBeforeByte,
    Syntax(Reason),
}

#[derive(Clone, Copy)]
pub(super) enum Reason {
    Context(&'static str),
    Keyword { word: &'static str, want: u8 },
}

#[derive(Clone, Copy)]
enum Phase {
    Value,
    FirstArrayValue,
    FirstObjectKey,
    ObjectKey,
    AfterValue,
    String,
    Escape,
    Hex(u8),
    Sign,
    Zero,
    Integer,
    FirstFraction,
    Fraction,
    ExponentMark,
    ExponentSign,
    Exponent,
    Word { label: &'static str, next: usize },
}

#[derive(Clone, Copy)]
enum Frame {
    Array,
    ObjectKey,
    ObjectValue,
}

struct Scan {
    phase: Phase,
    stack: Vec<Frame>,
}

impl Scan {
    fn fresh() -> Self {
        Self { phase: Phase::Value, stack: Vec::new() }
    }

    fn enter(&mut self, frame: Frame, phase: Phase) -> Step {
        if self.stack.len() == 10_000 {
            return Step::Syntax(Reason::Context("exceeded max depth"));
        }
        self.stack.push(frame);
        self.phase = phase;
        Step::Consume
    }

    fn close(&mut self) -> Step {
        self.stack.pop();
        self.phase = Phase::AfterValue;
        if self.stack.is_empty() { Step::EndAfterByte } else { Step::Consume }
    }

    fn begin(&mut self, b: u8) -> Step {
        self.phase = match b {
            b'{' => return self.enter(Frame::ObjectKey, Phase::FirstObjectKey),
            b'[' => return self.enter(Frame::Array, Phase::FirstArrayValue),
            b'"' => Phase::String,
            b'-' => Phase::Sign,
            b'0' => Phase::Zero,
            b'1'..=b'9' => Phase::Integer,
            b't' => Phase::Word { label: "true", next: 1 },
            b'f' => Phase::Word { label: "false", next: 1 },
            b'n' => Phase::Word { label: "null", next: 1 },
            _ => return Step::Syntax(Reason::Context("looking for beginning of value")),
        };
        Step::Consume
    }

    fn finish(&mut self, b: u8) -> Step {
        let Some(frame) = self.stack.last().copied() else {
            // Exactly like Decoder.readValue: the current byte is part of
            // the next call even if it isn't whitespace. This scan has
            // already proved a valid complete scalar before this byte.
            return Step::EndBeforeByte;
        };
        self.phase = Phase::AfterValue;
        if super::space(b) {
            return Step::Consume;
        }
        match (frame, b) {
            (Frame::Array, b',') => self.phase = Phase::Value,
            (Frame::ObjectKey, b':') => {
                *self.stack.last_mut().expect("active object frame") = Frame::ObjectValue;
                self.phase = Phase::Value;
            }
            (Frame::ObjectValue, b',') => {
                *self.stack.last_mut().expect("active object frame") = Frame::ObjectKey;
                self.phase = Phase::ObjectKey;
            }
            (Frame::Array, b']') | (Frame::ObjectValue, b'}') => return self.close(),
            (Frame::Array, _) => return Step::Syntax(Reason::Context("after array element")),
            (Frame::ObjectKey, _) => return Step::Syntax(Reason::Context("after object key")),
            (Frame::ObjectValue, _) => return Step::Syntax(Reason::Context("after object key:value pair")),
        }
        Step::Consume
    }

    fn feed(&mut self, b: u8) -> Step {
        use Phase::*;
        let digit = b.is_ascii_digit();
        self.phase = match self.phase {
            Value | FirstArrayValue if super::space(b) => return Step::Consume,
            FirstArrayValue if b == b']' => return self.close(),
            Value | FirstArrayValue => return self.begin(b),
            FirstObjectKey | ObjectKey if super::space(b) => return Step::Consume,
            FirstObjectKey if b == b'}' => return self.close(),
            FirstObjectKey | ObjectKey if b == b'"' => String,
            FirstObjectKey | ObjectKey => {
                return Step::Syntax(Reason::Context("looking for beginning of object key string"));
            }
            AfterValue => return self.finish(b),
            String if b == b'"' => AfterValue,
            String if b == b'\\' => Escape,
            String if b >= 0x20 => String,
            String => return Step::Syntax(Reason::Context("in string literal")),
            Escape if b == b'u' => Hex(4),
            Escape if matches!(b, b'b' | b'f' | b'n' | b'r' | b't' | b'\\' | b'/' | b'"') => String,
            Escape => return Step::Syntax(Reason::Context("in string escape code")),
            Hex(n) if b.is_ascii_hexdigit() => if n == 1 { String } else { Hex(n - 1) },
            Hex(_) => return Step::Syntax(Reason::Context("in \\u hexadecimal character escape")),
            Sign if b == b'0' => Zero,
            Sign if digit => Integer,
            Sign => return Step::Syntax(Reason::Context("in numeric literal")),
            Integer if digit => Integer,
            Zero | Integer if b == b'.' => FirstFraction,
            Zero | Integer | Fraction if matches!(b, b'e' | b'E') => ExponentMark,
            Zero | Integer => return self.finish(b),
            FirstFraction if digit => Fraction,
            FirstFraction => return Step::Syntax(Reason::Context("after decimal point in numeric literal")),
            Fraction if digit => Fraction,
            Fraction => return self.finish(b),
            ExponentMark if matches!(b, b'+' | b'-') => ExponentSign,
            ExponentMark | ExponentSign if digit => Exponent,
            ExponentMark | ExponentSign => return Step::Syntax(Reason::Context("in exponent of numeric literal")),
            Exponent if digit => Exponent,
            Exponent => return self.finish(b),
            Word { label, next } => {
                let want = label.as_bytes()[next];
                if b != want {
                    return Step::Syntax(Reason::Keyword { word: label, want });
                }
                if next + 1 == label.len() { AfterValue } else { Word { label, next: next + 1 } }
            }
        };
        Step::Consume
    }
}

// Hold named Go error identity and its addressable Offset independently
// from the later display of the error. Do not replace it by text: the
// actual GoJQ caller type-asserts *json.SyntaxError and adjusts &Offset.
use std::rc::Rc;
use crate::go_ptr::Ptr;
use crate::go_string::Str;

#[derive(Clone, Debug)]
pub(crate) struct SyntaxError(Rc<SyntaxFields>);

#[derive(Debug)]
struct SyntaxFields {
    offset: Ptr<i64>,
    message: Str,
}

impl SyntaxError {
    pub(super) fn from_scanner(offset: i64, bad: u8, why: Reason) -> Self {
        let mut message = b"invalid character ".to_vec();
        quote_character(&mut message, bad);
        message.push(b' ');
        match why {
            Reason::Context(t) => message.extend_from_slice(t.as_bytes()),
            Reason::Keyword { word, want } => {
                message.extend_from_slice(b"in literal ");
                message.extend_from_slice(word.as_bytes());
                message.extend_from_slice(b" (expecting '");
                message.push(want);
                message.extend_from_slice(b"')");
            }
        }
        Self(Rc::new(SyntaxFields { offset: Ptr::new(offset), message: Str::new(&message) }))
    }

    pub(crate) fn same(&self, other: &Self) -> bool {
        Rc::ptr_eq(&self.0, &other.0)
    }

    pub(crate) fn offset_slot(&self) -> Ptr<i64> {
        // Field assignment, taking &Offset, and cloning the original error
        // interface continue to alias the same signed offset.
        self.0.offset.clone()
    }

    pub(crate) fn offset(&self) -> i64 {
        self.0.offset.with(|n| *n)
    }

    pub(crate) fn display(&self) -> Str {
        self.0.message.clone()
    }
}

fn quote_character(out: &mut Vec<u8>, byte: u8) {
    match byte {
        b'\'' => out.extend_from_slice(b"'\\''"),
        b'"' => out.extend_from_slice(b"'\"'"),
        _ => {
            let mut text = [0u8; 4];
            // Go's string(byte) converts the numeric byte to a Unicode
            // code point, not an arbitrary isolated UTF-8 byte.
            let scalar = (byte as char).encode_utf8(&mut text);
            let quoted = crate::go_string::go_quote(&Str::new(scalar.as_bytes()));
            out.push(b'\'');
            out.extend_from_slice(&quoted[1..quoted.len() - 1]);
            out.push(b'\'');
        }
    }
}


#[cfg(test)]
mod typed_status_tests {
    use super::*;
    use std::cell::Cell;

    #[test]
    fn shared_status_identity_and_offset() {
        // Pure typed status ledger: create a normal named error object
        // as metadata. No invalid JSON, process or OS failure is used.
        let reads = Rc::new(Cell::new(0));
        let observed = reads.clone();
        let src = Reader::from_fn(move |_| {
            observed.set(observed.get() + 1);
            (0, crate::go_io::eof())
        });
        let syntax = SyntaxError(Rc::new(SyntaxFields {
            offset: Ptr::new(17),
            message: Str::new(b"ordinary named metadata"),
        }));
        let mut reader = FrameReader::new(src);
        let first: Result<(), End> =
            reader.stop(End::Syntax(crate::go_error::new_json_syntax(syntax)));
        let Err(End::Syntax(first)) = first else { panic!("unavailable initial named status") };
        let (first_ptr, known) = crate::go_error::as_json_v1_syntax(&first);
        assert!(known);
        first_ptr.expect("original status pointer").offset_slot().with_mut(|x| *x = 23);
        for _ in 0..2 {
            let Err(End::Syntax(next)) = reader.next(crate::go_io::is_eof) else {
                panic!("sticky typed status was lost");
            };
            assert!(crate::go_error::error_eq(&first, &next));
            let (held, known) = crate::go_error::as_json_v1_syntax(&next);
            assert!(known && held.expect("shared status pointer").offset() == 23);
        }
        assert_eq!(reads.get(), 0);
    }
}
}

pub(crate) use live_window::SyntaxError;

enum NumberedWindow {
    Closed(RecordDecoder),
    Stdin(live_window::FrameReader),
}

impl NumberedWindow {
    fn next_numbered(&mut self) -> Result<Option<crate::go_closed_any::ScalarAny>, GError> {
        match self {
            Self::Closed(reader) => reader.next_numbered(),
            Self::Stdin(reader) => match reader.next(crate::go_io::is_eof) {
                Ok(frame) => numbered::box_frame(frame).map(Some).ok_or_else(unexpected_eof),
                Err(live_window::End::Eof) => Ok(None),
                Err(live_window::End::UnexpectedEof) => Err(unexpected_eof()),
                Err(live_window::End::Io(e)) => Err(e),
                Err(live_window::End::Syntax(error)) => Err(error),
            },
        }
    }
}

impl NumberedDecoder {
    pub(crate) fn new_stdio_numbered() -> Self {
        let input = crate::go_live_input_file::numbered_stdin();
        Self(crate::go_ptr::Ptr::new(NumberedState {
            window: NumberedWindow::Stdin(live_window::FrameReader::new(input)),
            use_number: false,
        }))
    }
}
