use crate::go_ptr::Ptr;
use crate::go_slice::Slice;
use crate::go_string::Str;
use std::rc::Rc;

pub type GError = Option<Rc<Str>>;
pub type ReadResult = (i64, GError);

std::thread_local! {
    static EOF: Rc<Str> = Rc::new(Str::new(b"EOF"));
    static UNEXPECTED_EOF: Rc<Str> = Rc::new(Str::new(b"unexpected EOF"));
}

pub fn eof() -> GError {
    EOF.with(|e| Some(e.clone()))
}

pub fn unexpected_eof() -> GError {
    UNEXPECTED_EOF.with(|e| Some(e.clone()))
}

fn is_eof(err: &GError) -> bool {
    err.as_ref().is_some_and(|err| EOF.with(|e| Rc::ptr_eq(e, err)))
}

// None is the zero interface. Some may hold a boxed, nil concrete pointer.
// Cloning the interface preserves that distinction, and never clones the reader state.
#[derive(Clone, Default)]
pub struct Reader(Option<Rc<dyn Fn(Slice<u8>) -> ReadResult>>, Option<Rc<dyn std::any::Any>>);

impl Reader {
    pub(crate) fn with_identity<T: 'static>(mut self, value: T) -> Self { self.1=Some(Rc::new(value)); self }
    pub(crate) fn identity<T: 'static>(&self) -> Option<&T> { self.1.as_ref()?.downcast_ref() }
    pub fn from_fn(f: impl Fn(Slice<u8>) -> ReadResult + 'static) -> Self {
        Self(Some(Rc::new(f)), None)
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn read(&self, buf: Slice<u8>) -> ReadResult {
        (self.0.as_ref().expect("nil Go io.Reader"))(buf)
    }
}

#[derive(Clone, Default)]
pub struct ReaderAt(Option<Rc<dyn Fn(Slice<u8>, i64) -> ReadResult>>);

impl ReaderAt {
    pub fn from_fn(f: impl Fn(Slice<u8>, i64) -> ReadResult + 'static) -> Self {
        Self(Some(Rc::new(f)))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn read_at(&self, buf: Slice<u8>, off: i64) -> ReadResult {
        (self.0.as_ref().expect("nil Go io.ReaderAt"))(buf, off)
    }
}

struct BytesState {
    data: Slice<u8>,
    pos: i64,
}

#[derive(Clone, Default)]
pub struct BytesReader(Ptr<BytesState>);

pub fn new_bytes_reader(data: Slice<u8>) -> BytesReader {
    BytesReader(Ptr::new(BytesState { data, pos: 0 }))
}

impl BytesReader {
    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_reader_at(&self) -> ReaderAt {
        let p = self.clone();
        ReaderAt::from_fn(move |buf, off| p.read_at(buf, off))
    }

    pub fn read(&self, buf: Slice<u8>) -> ReadResult {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() {
                return (0, eof());
            }
            // The original header (and length) is kept, but bytes.Reader
            // sees later writes into the same backing storage.
            let n = buf.copy_from(s.data.view(Some(s.pos as usize), None, None));
            s.pos += n;
            (n, None)
        })
    }

    pub fn read_at(&self, buf: Slice<u8>, off: i64) -> ReadResult {
        // Go checks this before dereferencing a possibly nil receiver.
        if off < 0 {
            return (0, Some(Rc::new(Str::new(b"bytes.Reader.ReadAt: negative offset"))));
        }
        self.0.with(|s| {
            if off >= s.data.len() {
                return (0, eof());
            }
            let n = buf.copy_from(s.data.view(Some(off as usize), None, None));
            (n, if n < buf.len() { eof() } else { None })
        })
    }
}

#[derive(Clone)]
struct SectionState {
    inner: ReaderAt,
    base: i64,
    pos: i64,
    limit: i64,
}

#[derive(Clone, Default)]
pub struct SectionReader(Ptr<SectionState>);

pub fn new_section_reader(inner: ReaderAt, off: i64, n: i64) -> SectionReader {
    // Preserve Go's bounded positive addition AND the signed wrap behavior
    // for negative lengths. In particular, do not use saturating_add here.
    let limit = if off <= i64::MAX.wrapping_sub(n) {
        n.wrapping_add(off)
    } else {
        i64::MAX
    };
    SectionReader(Ptr::new(SectionState {
        inner,
        base: off,
        pos: off,
        limit,
    }))
}

impl SectionReader {
    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_reader_at(&self) -> ReaderAt {
        let p = self.clone();
        ReaderAt::from_fn(move |buf, off| p.read_at(buf, off))
    }

    pub fn read(&self, mut buf: Slice<u8>) -> ReadResult {
        let s = self.0.with(Clone::clone);
        if s.pos >= s.limit {
            return (0, eof());
        }
        let max = s.limit.wrapping_sub(s.pos);
        if buf.len() > max {
            buf = buf.view(None, Some(usize::try_from(max).expect("slice bound out of range")), None);
        }
        let (n, err) = s.inner.read_at(buf, s.pos);
        // Never hold a RefCell borrow over a call into the underlying reader.
        self.0.with_mut(|current| current.pos = current.pos.wrapping_add(n));
        (n, err)
    }

    pub fn read_at(&self, mut buf: Slice<u8>, off: i64) -> ReadResult {
        // A negative relative offset is EOF, even on a typed nil SectionReader.
        if off < 0 {
            return (0, eof());
        }
        let s = self.0.with(Clone::clone);
        if off >= s.limit.wrapping_sub(s.base) {
            return (0, eof());
        }
        let start = off.wrapping_add(s.base);
        let max = s.limit.wrapping_sub(start);
        if buf.len() > max {
            buf = buf.view(None, Some(usize::try_from(max).expect("slice bound out of range")), None);
            let (n, err) = s.inner.read_at(buf, start);
            return (n, if err.is_none() { eof() } else { err });
        }
        s.inner.read_at(buf, start)
    }
}

pub fn read_full(r: Reader, buf: Slice<u8>) -> ReadResult {
    let mut n: i64 = 0;
    let mut err = None;
    while n < buf.len() && err.is_none() {
        let window = buf.view(Some(usize::try_from(n).expect("slice bound out of range")), None, None);
        let (count, failure) = r.read(window);
        n = n.wrapping_add(count);
        err = failure;
    }
    if n >= buf.len() {
        err = None;
    } else if n > 0 && is_eof(&err) {
        err = unexpected_eof();
    }
    (n, err)
}

pub type WriteResult = (i64, GError);

#[derive(Clone, Default)]
pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>, Option<Rc<dyn std::any::Any>>);

impl Writer {
    pub(crate) fn with_identity<T: 'static>(mut self, value: T) -> Self { self.1=Some(Rc::new(value)); self }
    pub(crate) fn identity<T: 'static>(&self) -> Option<&T> { self.1.as_ref()?.downcast_ref() }
    pub fn from_fn(f: impl Fn(Slice<u8>) -> WriteResult + 'static) -> Self {
        Self(Some(Rc::new(f)), None)
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn write(&self, buf: Slice<u8>) -> WriteResult {
        (self.0.as_ref().expect("nil Go io.Writer"))(buf)
    }
}

#[derive(Clone, Default)]
pub struct WriteCloser {
    writer: Writer,
    close_fn: Option<Rc<dyn Fn() -> GError>>,
}

impl WriteCloser {
    pub fn from_fns(
        write: impl Fn(Slice<u8>) -> WriteResult + 'static,
        close: impl Fn() -> GError + 'static,
    ) -> Self {
        Self { writer: Writer::from_fn(write), close_fn: Some(Rc::new(close)) }
    }

    pub fn as_writer(&self) -> Writer {
        self.writer.clone()
    }

    pub fn is_nil(&self) -> bool {
        self.close_fn.is_none()
    }

    pub fn write(&self, buf: Slice<u8>) -> WriteResult {
        if self.is_nil() {
            panic!("nil Go io.WriteCloser");
        }
        self.writer.write(buf)
    }

    pub fn close(&self) -> GError {
        // Cloning a handle never starts a separate stream. Close forwards to
        // the same receiver and does not impose a new closed flag of its own.
        (self.close_fn.as_ref().expect("nil Go io.WriteCloser"))()
    }
}

#[derive(Default)]
struct BufferState {
    seed: Option<Slice<u8>>,
    data: Vec<u8>,
    off: usize,
}

#[derive(Clone, Default)]
pub struct BytesBuffer(Ptr<BufferState>);

impl BytesBuffer {
    pub fn new() -> Self {
        Self(Ptr::new(BufferState::default()))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_writer(&self) -> Writer {
        let p = self.clone();
        Writer::from_fn(move |buf| p.write(buf))
    }

    pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|b| {
            if let Some(s) = &b.seed {
                if b.off == s.len() as usize {
                    b.seed = Some(s.view(None, Some(0), None));
                    b.off = 0;
                    return (0, if dst.len() == 0 { None } else { eof() });
                }
                let n = dst.copy_from(s.view(Some(b.off), None, None));
                b.off += n as usize;
                return (n, None);
            }
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
                return (0, if dst.len() == 0 { None } else { eof() });
            }
            let n = dst.write_prefix(&b.data[b.off..]);
            b.off += n as usize;
            (n, None)
        })
    }

    pub fn write(&self, src: Slice<u8>) -> WriteResult {
        self.0.with_mut(|b| {
            assert!(b.seed.is_none(), "seeded bytes.Buffer writes are outside the generated ABI");
            // No byte slices into b.data can escape this supported API.
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
            }
            src.with_bytes(|bytes| {
                // Amortize a sliding-buffer workload instead of copying
                // every time bytes are appended after a partial read.
                let remaining = b.data.len() - b.off;
                if b.off > 0 && b.off >= remaining && bytes.len() > b.data.capacity() - b.data.len() {
                    b.data.copy_within(b.off.., 0);
                    b.data.truncate(remaining);
                    b.off = 0;
                }
                b.data.extend_from_slice(bytes);
                (bytes.len() as i64, None)
            })
        })
    }

    pub fn string(&self) -> Str {
        if self.is_nil() {
            Str::new(b"<nil>")
        } else {
            self.0.with(|b| match &b.seed {
                Some(s) => s.view(Some(b.off), None, None).with_values(Str::new),
                None => Str::new(&b.data[b.off..]),
            })
        }
    }
}

pub fn new_bytes_buffer(data: Slice<u8>) -> BytesBuffer {
    BytesBuffer(Ptr::new(BufferState { seed: Some(data), ..BufferState::default() }))
}

struct StringReadState {
    data: Str,
    pos: usize,
}

#[derive(Clone, Default)]
pub struct StringReader(Ptr<StringReadState>);

pub fn new_string_reader(data: Str) -> StringReader {
    StringReader(Ptr::new(StringReadState { data, pos: 0 }))
}

impl StringReader {
    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_reader_at(&self) -> ReaderAt {
        let p = self.clone();
        ReaderAt::from_fn(move |buf, off| p.read_at(buf, off))
    }

    pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|s| {
            if s.pos == s.data.len() {
                return (0, eof());
            }
            let n = dst.write_prefix(&s.data.bytes()[s.pos..]);
            s.pos += n as usize;
            (n, None)
        })
    }

    pub fn read_at(&self, dst: Slice<u8>, off: i64) -> ReadResult {
        if off < 0 {
            return (0, Some(Rc::new(Str::new(b"strings.Reader.ReadAt: negative offset"))));
        }
        self.0.with(|s| {
            if off >= s.data.len() as i64 {
                return (0, eof());
            }
            let n = dst.write_prefix(&s.data.bytes()[off as usize..]);
            (n, if n < dst.len() { eof() } else { None })
        })
    }
}

impl BytesBuffer {
    pub fn as_byte_reader(&self) -> ByteReader {
        ByteReader::Buffer(self.clone())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|b| {

            if let Some(s) = &b.seed {
                if b.off == s.len() as usize {
                    b.seed = Some(s.view(None, Some(0), None));
                    b.off = 0;
                    return (0, eof());
                }
                let byte = s.get(b.off);
                b.off += 1;
                return (byte, None);
            }
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
                return (0, eof());
            }
            let byte = b.data[b.off];
            b.off += 1;
            (byte, None)
        })
    }
}

#[derive(Clone, Default)]
pub enum ByteReader {
    #[default]
    Nil,
    Bytes(BytesReader),
    Buffered(BufferedReader),
    Callback(Rc<dyn Fn() -> (u8, GError)>),
    Buffer(BytesBuffer),
}

impl ByteReader {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }

    pub fn read_byte(&self) -> (u8, GError) {
        match self {
            Self::Nil => panic!("nil Go io.ByteReader"),
            Self::Bytes(b) => b.read_byte(),
            Self::Buffered(b) => b.read_byte(),
            Self::Callback(f) => f(),
            Self::Buffer(b) => b.read_byte(),
        }
    }
}

impl BytesReader {
    pub fn as_byte_reader(&self) -> ByteReader {
        ByteReader::Bytes(self.clone())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() { return (0, eof()); }
            let byte = s.data.get(s.pos as usize);
            s.pos += 1;
            (byte, None)
        })
    }
}

impl Reader {
    pub(crate) fn byte_reader(&self) -> (ByteReader, bool) {
        if let Some(c) = self.identity::<ByteReader>() {
            return (c.clone(), true);
        }
        if let Some(b) = self.identity::<BufferedReader>() {
            return (b.as_byte_reader(), true);
        }
        (ByteReader::Nil, false)
    }
}
impl ByteReader {
    pub(crate) fn from_read_byte(f: impl Fn() -> (u8, GError) + 'static) -> Self {
        Self::Callback(Rc::new(f))
    }
}

impl BytesBuffer {
    pub(crate) fn as_capable_reader(&self) -> Reader {
        self.as_reader().with_identity(self.as_byte_reader())
    }
}

impl StringReader {
    pub(crate) fn as_capable_reader(&self) -> Reader {
        self.as_reader().with_identity(self.as_byte_reader())
    }
}

impl StringReader {
    pub(crate) fn as_byte_reader(&self) -> ByteReader {
        let same = self.clone();
        ByteReader::from_read_byte(move || same.read_byte())
    }

    pub fn read_byte(&self) -> (u8, GError) {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() { return (0, eof()); }
            let b = s.data.bytes()[s.pos];
            s.pos += 1;
            (b, None)
        })
    }
}

impl BytesReader {
    pub(crate) fn as_capable_reader(&self) -> Reader {
        self.as_reader().with_identity(self.as_byte_reader())
    }
}

std::thread_local! {
    static SHORT_WRITE: Rc<Str> = Rc::new(Str::new(b"short write"));
}
pub fn short_write() -> GError {
    SHORT_WRITE.with(|e| Some(e.clone()))
}

pub use crate::go_native_bufio::{BufferedReader,BufferedWriter};
