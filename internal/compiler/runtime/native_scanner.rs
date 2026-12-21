
// The observable state transitions and sentinel text follow Go 1.26.3
// src/bufio/scan.go (Go Authors, BSD; see LICENSE-Go).
mod scanner {
    use super::{is_eof, scanner_word_space, GError, Reader, Slice, Str};
    use crate::go_string::raw_rune;
    use std::cell::RefCell;
    use std::rc::Rc;

    const INITIAL_BUFFER: usize = 4096;
    const MAX_TOKEN_SIZE: i64 = 64 * 1024;
    const MAX_EMPTY_READS: usize = 100;
    thread_local! {
        static TOO_LONG: Rc<Str> = Rc::new(Str::new(b"bufio.Scanner: token too long"));
        static BAD_READ_COUNT: Rc<Str> =
            Rc::new(Str::new(b"bufio.Scanner: Read returned impossible count"));
        static NO_PROGRESS: Rc<Str> =
            Rc::new(Str::new(b"multiple Read calls return no data or error"));
    }

    pub fn scanner_err_too_long() -> GError { TOO_LONG.with(|e| Some(e.clone())) }
    pub fn scanner_err_bad_read_count() -> GError { BAD_READ_COUNT.with(|e| Some(e.clone())) }
    pub fn scanner_err_no_progress() -> GError { NO_PROGRESS.with(|e| Some(e.clone())) }

    #[derive(Clone, Copy)]
    enum SplitMode { Lines, Bytes, Words }

    // Match Go's pinned ScanWords on the visible buffered bytes. The consumed
    // prefix is independent of the token: a buffer with only whitespace can
    // advance without emitting, and leading whitespace is not part of Bytes.
    fn scan_words(data: &[u8], at_eof: bool) -> (usize, Option<(usize, usize)>) {
        let mut start = None;
        let mut at = 0;
        while at < data.len() {
            let (rune, width) = raw_rune(&data[at..]);
            if scanner_word_space(rune) {
                if let Some(lo) = start {
                    return (at + width, Some((lo, at)));
                }
            } else if start.is_none() {
                start = Some(at);
            }
            at += width;
        }
        match start {
            Some(lo) if at_eof => (at, Some((lo, at))),
            Some(lo) => (lo, None),
            None => (at, None),
        }
    }

    struct State {
        reader: Reader,
        scratch: Slice<u8>,
        token: Slice<u8>,
        start: usize,
        end: usize,
        max: i64,
        scan_called: bool,
        split: SplitMode,
        error: GError,
    }

    #[derive(Clone, Default)]
    pub struct Scanner(Option<Rc<RefCell<State>>>);

    impl Scanner {
        pub fn new(reader: Reader) -> Self {
            Self(Some(Rc::new(RefCell::new(State {
                reader,
                scratch: Slice::default(),
                token: Slice::default(),
                start: 0,
                end: 0,
                max: MAX_TOKEN_SIZE,
                scan_called: false,
                split: SplitMode::Lines,
                error: None,
            }))))
        }

        fn state(&self) -> &RefCell<State> {
            self.0.as_deref().expect("nil *bufio.Scanner")
        }

        pub fn is_nil(&self) -> bool { self.0.is_none() }

        pub fn buffer(&self, backing: Slice<u8>, max: i64) {
            let mut q = self.state().borrow_mut();
            assert!(!q.scan_called, "Buffer called after Scan");
            q.scratch = backing.view(Some(0), Some(backing.cap() as usize), None);
            q.max = max;
        }

        fn set_split(&self, split: SplitMode) {
            let mut q = self.state().borrow_mut();
            assert!(!q.scan_called, "Split called after Scan");
            q.split = split;
        }

        pub fn set_byte_split(&self, byte_split: bool) {
            self.set_split(if byte_split { SplitMode::Bytes } else { SplitMode::Lines });
        }

        pub fn set_word_split(&self) { self.set_split(SplitMode::Words); }

        pub fn bytes(&self) -> Slice<u8> { self.state().borrow().token.clone() }

        pub fn text(&self) -> Str { self.bytes().with_values(Str::new) }

        pub fn err(&self) -> GError {
            let q = self.state().borrow();
            if is_eof(&q.error) { None } else { q.error.clone() }
        }

        pub fn scan(&self) -> bool {
            let state = self.state();
            state.borrow_mut().scan_called = true;
            loop {
                {
                    let mut q = state.borrow_mut();
                    let n = q.end - q.start;
                    let final_input = q.error.is_some();
                    if n != 0 || final_input {
                        let data = q.scratch.view(Some(q.start), Some(q.end), None);
                        // Return offsets, not borrowed bytes; Scanner.Bytes
                        // must expose a shared sub-view of the original backing.
                        let (advance, selected) = match q.split {
                            SplitMode::Bytes => if n == 0 { (0, None) } else { (1, Some((0, 1))) },
                            SplitMode::Lines => data.with_values(|v| {
                                let nl = v.iter().position(|&b| b == b'\n');
                                if let Some(end) = nl.or_else(|| (final_input && n != 0).then_some(n)) {
                                    let len = end - usize::from(end != 0 && v[end - 1] == b'\r');
                                    (end + usize::from(nl.is_some()), Some((0, len)))
                                } else {
                                    (0, None)
                                }
                            }),
                            SplitMode::Words => data.with_values(|v| scan_words(v, final_input)),
                        };
                        q.token = Slice::default();
                        q.start += advance;
                        if let Some((lo, hi)) = selected {
                            q.token = data.view(Some(lo), Some(hi), None);
                            return true;
                        }
                    }
                    if final_input {
                        q.start = 0;
                        q.end = 0;
                        return false;
                    }

                    let len = q.scratch.len() as usize;
                    if q.start != 0 && (q.end == len || q.start > len / 2) {
                        q.scratch.copy_from(q.scratch.view(Some(q.start), Some(q.end), None));
                        q.end -= q.start;
                        q.start = 0;
                    }
                    if q.end == len {
                        if len as i64 >= q.max || len > i64::MAX as usize / 2 {
                            q.error = scanner_err_too_long();
                            return false;
                        }
                        let next = if len == 0 { INITIAL_BUFFER } else { 2 * len };
                        let grown = Slice::make(next.min(q.max as usize), None);
                        grown.copy_from(q.scratch.view(Some(q.start), Some(q.end), None));
                        q.scratch = grown;
                        q.end -= q.start;
                        q.start = 0;
                    }
                }
                let mut empty_reads = true;
                for _ in 0..=MAX_EMPTY_READS {
                    // Release state and backing borrows before a Go Reader
                    // callback. It must receive the real writable suffix.
                    let (reader, output) = {
                        let q = state.borrow();
                        (q.reader.clone(), q.scratch.view(Some(q.end), None, None))
                    };
                    let bound = output.len();
                    let (n, error) = reader.read(output);
                    let mut q = state.borrow_mut();
                    if n < 0 || n > bound {
                        q.error = scanner_err_bad_read_count();
                        empty_reads = false;
                        break;
                    }
                    q.end += n as usize;
                    if error.is_some() || n > 0 {
                        q.error = error;
                        empty_reads = false;
                        break;
                    }
                }
                if empty_reads {
                    state.borrow_mut().error = scanner_err_no_progress();
                }
            }
        }
    }
}

pub use scanner::{scanner_err_bad_read_count, scanner_err_no_progress, scanner_err_too_long, Scanner};

// Native-only state controls. The hosted driver runs these separately from
// the one unchanged stock Example; they do not count as upstream roots.
#[cfg(test)]
mod scanner_controls {
    use super::{eof, scanner_err_bad_read_count, Reader, Scanner, Slice};
    use std::cell::Cell;

    fn reader_with_chunks(data: Vec<u8>, max: usize) -> Reader {
        let pos = Cell::new(0);
        Reader::from_fn(move |dst| {
            let from = pos.get();
            let n = (data.len() - from).min(max).min(dst.len() as usize);
            if n == 0 { return (0, eof()); }
            dst.copy_from(Slice::literal(data[from..from + n].to_vec()));
            pos.set(from + n);
            (n as i64, None)
        })
    }

    #[test]
    fn scanner_control_shared_bytes_and_stable_text() {
        let s = Scanner::new(reader_with_chunks(b"xy\r\nlast\r\n\r".to_vec(), 5));
        let initial = Slice::make(0, Some(16));
        let provided = initial.view(Some(0), Some(16), None);
        s.buffer(initial, 5);
        let alias = s.clone();
        assert!(alias.bytes().is_nil());
        assert!(alias.scan());
        assert_eq!(s.bytes().cap(), 16);
        let token = s.bytes();
        let copy = s.text();
        token.set(0, b'z');
        assert_eq!(provided.get(0), b'z');
        assert_eq!(copy.bytes(), b"xy");
        assert_eq!(s.text().bytes(), b"zy");
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"last");
        assert!(alias.scan());
        assert!(!s.bytes().is_nil());
        assert_eq!(s.bytes().len(), 0);
        assert!(!alias.scan());
        assert!(!s.scan());
        assert!(s.err().is_none());
    }

    #[test]
    fn scanner_control_boundary_and_split() {
        for (size, newline, ok) in [
            (4096usize, true, true), (65535, true, true),
            (65535, false, true), (65536, true, false), (65536, false, false),
        ] {
            let mut row = vec![b'x'; size];
            if newline { row.push(b'\n'); }
            let s = Scanner::new(reader_with_chunks(row, 8191));
            assert_eq!(s.scan(), ok);
            assert_eq!(s.bytes().len(), if ok { size as i64 } else { 0 });
            if ok { assert!(!s.scan()); }
            assert_eq!(s.err().is_none(), ok);
        }
        let s = Scanner::new(reader_with_chunks(vec![b'A', 255], 1));
        s.set_byte_split(true);
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"A");
        assert!(s.scan());
        assert_eq!(s.text().bytes(), &[255]);
        assert!(!s.scan());
        assert!(s.err().is_none());
        assert!(std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            s.buffer(Slice::default(), 32);
        })).is_err());
        assert!(std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            s.set_byte_split(false);
        })).is_err());
    }

    #[test]
    fn scanner_control_partial_error_and_empty_reads() {
        let s = Scanner::new(Reader::from_fn(|dst| {
            dst.copy_from(Slice::literal(b"x\ny".to_vec()));
            (3, scanner_err_bad_read_count())
        }));
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"x");
        assert!(s.err().is_some());
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"y");
        assert!(!s.scan());
        assert!(s.err().is_some());
        for negative in [true, false] {
            let bad = Scanner::new(Reader::from_fn(move |dst| {
                (if negative { -1 } else { dst.len() + 1 }, None)
            }));
            assert!(!bad.scan());
            assert!(bad.err().is_some());
        }
        let calls = std::rc::Rc::new(Cell::new(0));
        let observe = calls.clone();
        let empty = Scanner::new(Reader::from_fn(move |_| {
            calls.set(calls.get() + 1);
            (0, None)
        }));
        assert!(!empty.scan());
        assert!(empty.err().is_some());
        assert_eq!(observe.get(), 101);
    }
}
