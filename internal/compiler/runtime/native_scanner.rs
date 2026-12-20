
// The observable state transitions and sentinel text follow Go 1.26.3
// src/bufio/scan.go (Go Authors, BSD; see LICENSE-Go).
mod scanner {
    use super::{is_eof, GError, Reader, Slice, Str};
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

    struct State {
        reader: Reader,
        scratch: Slice<u8>,
        token: Slice<u8>,
        start: usize,
        end: usize,
        max: i64,
        scan_called: bool,
        split: ScannerSplit,
        error: GError,
    }

    #[derive(Clone, Copy)]
    pub enum ScannerSplit { Lines, Bytes, Words }

    // A stock split can consume bytes without returning a token, and a
    // returned word can start after leading whitespace. Offsets retain
    // Scanner.Bytes backing, not merely the same bytes.
    struct Step { advance: usize, token: Option<(usize, usize)> }

    fn space(r: i32) -> bool {
        matches!(r, 0x09..=0x0d | 0x20 | 0x85 | 0xa0 | 0x1680 | 0x2000..=0x200a |
                    0x2028 | 0x2029 | 0x202f | 0x205f | 0x3000)
    }

    fn split_words(data: &[u8], at_end: bool) -> Step {
        let mut start = 0;
        while start < data.len() {
            let (r, width) = raw_rune(&data[start..]);
            if !space(r) { break; }
            start += width;
        }
        let mut end = start;
        while end < data.len() {
            let (r, width) = raw_rune(&data[end..]);
            if space(r) {
                return Step { advance: end + width, token: Some((start, end - start)) };
            }
            end += width;
        }
        if at_end && start < data.len() {
            return Step { advance: data.len(), token: Some((start, data.len() - start)) };
        }
        Step { advance: start, token: None }
    }

    impl ScannerSplit {
        fn step(self, data: &[u8], at_end: bool) -> Step {
            match self {
                Self::Words => split_words(data, at_end),
                Self::Bytes if !data.is_empty() => Step { advance: 1, token: Some((0, 1)) },
                Self::Bytes => Step { advance: 0, token: None },
                Self::Lines => {
                    let nl = data.iter().position(|&b| b == b'\n');
                    if let Some(end) = nl.or_else(|| (at_end && !data.is_empty()).then_some(data.len())) {
                        let n = end - usize::from(end != 0 && data[end - 1] == b'\r');
                        Step { advance: end + usize::from(nl.is_some()), token: Some((0, n)) }
                    } else {
                        Step { advance: 0, token: None }
                    }
                }
            }
        }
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
                split: ScannerSplit::Lines,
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

        pub fn set_split(&self, split: ScannerSplit) {
            let mut q = self.state().borrow_mut();
            assert!(!q.scan_called, "Split called after Scan");
            q.split = split;
        }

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
                        let step = data.with_values(|v| q.split.step(v, final_input));
                        q.start += step.advance;
                        q.token = Slice::default();
                        if let Some((offset, size)) = step.token {
                            q.token = data.view(Some(offset), Some(offset + size), None);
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

pub use scanner::{scanner_err_bad_read_count, scanner_err_no_progress, scanner_err_too_long, Scanner, ScannerSplit};

// Native-only state controls. The hosted driver runs these separately from
// the one unchanged stock Example; they do not count as upstream roots.
#[cfg(test)]
mod scanner_controls {
    use super::{eof, scanner_err_bad_read_count, Reader, Scanner, ScannerSplit, Slice};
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
        s.set_split(ScannerSplit::Bytes);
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
            s.set_split(ScannerSplit::Lines);
        })).is_err());
    }

    #[test]
    fn scanner_words_offsets_and_fragmented_delimiters() {
        let bytes = b" \t\xc2\xa0alpha\xe2\x80\x83\xffbeta\xe2\x80\x8bgamma\xe2".to_vec();
        for chunk in 1..=4 {
            let s = Scanner::new(reader_with_chunks(bytes.clone(), chunk));
            let raw = Slice::make(0, Some(64));
            s.buffer(raw.clone(), 64);
            s.set_split(ScannerSplit::Words);
            assert!(s.scan());
            let word = s.bytes();
            assert_eq!(word.to_vec(), b"alpha");
            // With one-byte reads, Scanner can compact early while
            // skipping space. In either layout the little slice is live.
            word.set(0, b'A');
            assert_eq!(s.text().bytes(), b"Alpha");
            assert!(s.scan());
            assert_eq!(s.text().bytes(), b"\xffbeta\xe2\x80\x8bgamma\xe2");
            assert!(!s.scan());
            assert!(s.err().is_none());
        }
        let mut blanks = vec![b' '; 70_000];
        blanks.extend_from_slice(b"one two ");
        let s = Scanner::new(reader_with_chunks(blanks, 251));
        s.set_split(ScannerSplit::Words);
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"one");
        assert!(s.scan());
        assert_eq!(s.text().bytes(), b"two");
        assert!(!s.scan());
        assert!(s.err().is_none());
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
