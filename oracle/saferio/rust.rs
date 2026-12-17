// Driver only. Production functions and I/O/slice runtime must be emitted.
use go2rust_output::{
    go_io::{
        eof, new_bytes_reader, new_section_reader, read_full, unexpected_eof, BytesReader, GError,
        ReadResult, Reader, ReaderAt, SectionReader,
    },
    go_slice::Slice,
    go_string::Str,
    PACKAGE as p,
};
use std::cell::RefCell;
use std::fmt::Write;
use std::io::{self, BufRead};
use std::rc::Rc;

fn named(s: &[u8]) -> GError {
    Some(Rc::new(Str::new(s)))
}

fn terminal(mode: &str) -> GError {
    match mode {
        "plain" | "eof" | "zero" => eof(),
        "unexpected" => unexpected_eof(),
        "lookalike" => named(b"EOF"),
        "fault" => named(b"scripted fault"),
        _ => panic!("unknown mode {mode}"),
    }
}

fn hex(data: impl IntoIterator<Item = u8>) -> String {
    let mut out = String::new();
    for x in data {
        write!(out, "{x:02x}").unwrap();
    }
    out
}

fn failure(e: &GError) -> String {
    match e {
        None => "-".into(),
        Some(e) if Rc::ptr_eq(e, &eof().unwrap()) => "E".into(),
        Some(e) if Rc::ptr_eq(e, &unexpected_eof().unwrap()) => "U".into(),
        Some(e) => format!("X{}", hex(e.bytes().iter().copied())),
    }
}

fn pattern(i: u64, salt: u8) -> u8 {
    (i ^ (i >> 8) ^ (i >> 13) ^ (i >> 20) ^ (i >> 29) ^ u64::from(salt)) as u8
}

fn fill(buf: &Slice<u8>, n: usize, off: u64, salt: u8) {
    if n <= 1024 {
        for i in 0..n {
            buf.set(i, pattern(off.wrapping_add(i as u64), salt));
        }
    } else {
        let tmp = Slice::literal(
            (0..n)
                .map(|i| pattern(off.wrapping_add(i as u64), salt))
                .collect(),
        );
        assert_eq!(buf.copy_from(tmp), n as i64);
    }
}

struct Scripted {
    available: u64,
    step: usize,
    salt: u8,
    mode: String,
    pos: u64,
    trace: Vec<String>,
}

impl Scripted {
    fn record(&mut self, off: i64, buf: &Slice<u8>, result: ReadResult) -> ReadResult {
        self.trace.push(format!(
            "{off}/{}/{}/{}/{}",
            buf.len(),
            buf.cap(),
            result.0,
            failure(&result.1)
        ));
        result
    }

    fn read(&mut self, buf: Slice<u8>) -> ReadResult {
        let off = self.pos;
        let result = if self.trace.is_empty() && self.mode == "zero" {
            (0, None)
        } else if off == self.available {
            (0, terminal(&self.mode))
        } else {
            let n = (buf.len() as usize)
                .min(self.step)
                .min((self.available - off) as usize);
            fill(&buf, n, off, self.salt);
            self.pos += n as u64;
            let e = if self.pos == self.available && self.mode != "plain" && self.mode != "zero" {
                terminal(&self.mode)
            } else {
                None
            };
            (n as i64, e)
        };
        self.record(off as i64, &buf, result)
    }

    fn read_at(&mut self, buf: Slice<u8>, off: i64) -> ReadResult {
        let result = if off < 0 {
            (0, named(b"scripted negative offset"))
        } else if self.mode != "wrap" && (off as u64) >= self.available {
            (0, terminal(&self.mode))
        } else {
            let len = buf.len() as usize;
            let n = if self.mode == "wrap" {
                len
            } else {
                len.min((self.available - off as u64) as usize)
            };
            fill(&buf, n, off as u64, self.salt);
            let e = if n < len
                || ((off as u64 + n as u64 == self.available)
                    && self.mode != "plain"
                    && self.mode != "wrap")
            {
                terminal(&self.mode)
            } else {
                None
            };
            (n as i64, e)
        };
        self.record(off, &buf, result)
    }
}

fn data(buf: Slice<u8>, off: u64, salt: u8) -> String {
    let b = buf.to_vec();
    let payload = if b.len() <= 1024 {
        hex(b)
    } else {
        let mut digest = 14695981039346656037u64;
        for (i, x) in b.into_iter().enumerate() {
            let want = pattern(off.wrapping_add(i as u64), salt);
            assert_eq!(x, want, "large read diverged at byte {i}");
            digest = (digest ^ u64::from(x)).wrapping_mul(1099511628211);
        }
        format!("#{digest:016x}")
    };
    format!("{}/{}/{}/{payload}", buf.is_nil(), buf.len(), buf.cap())
}

fn summary((b, e): (Slice<u8>, GError), off: u64, salt: u8) -> String {
    format!("{}:{}", failure(&e), data(b, off, salt))
}

fn alias_and_section(seed: usize) -> String {
    let init = Slice::literal(
        (0..17 + seed % 13)
            .map(|i| (seed * 23 + i * 71) as u8)
            .collect(),
    );
    let tail = init.view(Some(1), None, None);
    let r = new_bytes_reader(tail.clone());
    let alias = r.as_reader();
    let at = r.as_reader_at();
    init.set(1, init.get(1) ^ 0x85);
    let a = summary(p::g_ReadData(r.as_reader(), (1 + seed % 3) as u64), 0, 0);
    let m = 1 + seed % tail.len() as usize;
    init.set(m, init.get(m) ^ 0xef);
    let b = summary(
        p::g_ReadDataAt(at.clone(), 5, (seed % tail.len() as usize) as i64),
        0,
        0,
    );
    let c = summary(p::g_ReadData(alias.clone(), (4 + seed % 5) as u64), 0, 0);
    let d = summary(p::g_ReadDataAt(at.clone(), 1, -1), 0, 0);
    let e = summary(p::g_ReadDataAt(at.clone(), 0, tail.len()), 0, 0);
    let f = summary(p::g_ReadData(r.as_reader(), 0), 0, 0);
    let base = (seed % 3) as i64;
    let len = (5 + seed % 5) as i64;
    let s = new_section_reader(at, base, len);
    let g = summary(p::g_ReadDataAt(s.as_reader_at(), 0, len), 0, 0);
    let h = summary(p::g_ReadDataAt(s.as_reader_at(), 1, -1), 0, 0);
    let i = summary(p::g_ReadDataAt(s.as_reader_at(), 3, len - 1), 0, 0);
    let j = summary(p::g_ReadData(s.as_reader(), (len - 1) as u64), 0, 0);
    let k = summary(p::g_ReadData(s.as_reader(), 2), 0, 0);
    let l = summary(p::g_ReadData(s.as_reader(), 1), 0, 0);
    let m = summary(p::g_ReadDataAt(s.as_reader_at(), 2, 0), 0, 0);
    let child = new_section_reader(s.as_reader_at(), 1, 3);
    let n = summary(p::g_ReadData(child.as_reader(), 3), 0, 0);
    let o = summary(p::g_ReadDataAt(child.as_reader_at(), 0, 3), 0, 0);
    let p0 = summary(p::g_ReadData(alias.clone(), 2), 0, 0);
    let q = summary(p::g_ReadData(alias, 99), 0, 0);
    let overflow = Rc::new(RefCell::new(Scripted {
        available: 0,
        step: 0,
        pos: 0,
        mode: "wrap".into(),
        salt: seed as u8,
        trace: Vec::new(),
    }));
    let script = overflow.clone();
    let driver = ReaderAt::from_fn(move |b, off| script.borrow_mut().read_at(b, off));
    let hi = new_section_reader(driver, i64::MAX - 2, 9);
    let r0 = summary(p::g_ReadDataAt(hi.as_reader_at(), 1, 2), 0, 0);
    let r1 = summary(p::g_ReadDataAt(hi.as_reader_at(), 2, 1), 0, 0);
    let r2 = summary(p::g_ReadData(hi.as_reader(), 3), 0, 0);
    let probes = overflow.borrow().trace.join(",");
    [
        a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p0, q, r0, r1, r2, probes,
    ]
    .join(";")
}

fn nil_cases() -> String {
    fn record(f: impl FnOnce() -> String) -> String {
        std::panic::catch_unwind(std::panic::AssertUnwindSafe(f)).unwrap_or_else(|_| "panic".into())
    }
    let hook = std::panic::take_hook();
    std::panic::set_hook(Box::new(|_| {}));
    let r = Reader::default();
    let at = ReaderAt::default();
    let br = BytesReader::default();
    let sr = SectionReader::default();
    let out = [
        record(|| summary(p::g_ReadData(r.clone(), 0), 0, 0)),
        record(|| summary(p::g_ReadData(r, 1), 0, 0)),
        record(|| summary(p::g_ReadDataAt(at, 0, -1), 0, 0)),
        record(|| summary(p::g_ReadDataAt(br.as_reader_at(), 0, -1), 0, 0)),
        record(|| summary(p::g_ReadDataAt(br.as_reader_at(), 0, 0), 0, 0)),
        record(|| summary(p::g_ReadDataAt(sr.as_reader_at(), 0, -1), 0, 0)),
        record(|| summary(p::g_ReadDataAt(sr.as_reader_at(), 0, 0), 0, 0)),
        record(|| summary(p::g_ReadData(br.as_reader(), 0), 0, 0)),
        record(|| summary(p::g_ReadData(sr.as_reader(), 1), 0, 0)),
    ];
    std::panic::set_hook(hook);
    out.join(";")
}

fn main() {
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let fields: Vec<&str> = line.split_ascii_whitespace().collect();
        let u = |i: usize| fields[i].parse::<u64>().unwrap();
        let i = |i: usize| fields[i].parse::<i64>().unwrap();
        let op = fields[0];
        print!("{op};");
        match op {
            "R" | "A" | "F" => {
                let n = u(1);
                let salt = u(5) as u8;
                let state = Rc::new(RefCell::new(Scripted {
                    available: u(2),
                    step: if op == "A" { 0 } else { i(3) as usize },
                    mode: fields[4].to_owned(),
                    salt,
                    pos: 0,
                    trace: Vec::new(),
                }));
                let read = state.clone();
                let result = if op == "A" {
                    let off = i(3);
                    let reader =
                        ReaderAt::from_fn(move |buf, off| read.borrow_mut().read_at(buf, off));
                    summary(p::g_ReadDataAt(reader, n, off), off as u64, salt)
                } else {
                    let reader = Reader::from_fn(move |buf| read.borrow_mut().read(buf));
                    if op == "R" {
                        summary(p::g_ReadData(reader, n), 0, salt)
                    } else {
                        let back = Slice::literal(vec![0x1d; n as usize + 4]);
                        let (read, err) =
                            read_full(reader, back.view(Some(2), Some(2 + n as usize), None));
                        format!("{read}:{}", summary((back, err), 0, 0))
                    }
                };
                println!("{result};{}", state.borrow().trace.join(","));
            }
            "B" => println!("{}", alias_and_section(u(1) as usize)),
            "N" => println!("{}", nil_cases()),
            "C" => println!("{}", p::g_SliceCapWithSize(u(1), u(2))),
            _ => panic!("unknown operation {op}"),
        }
    }
}
