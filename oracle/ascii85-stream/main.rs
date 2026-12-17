use go2rust_output::go_error::{error_eq, new_text, GoError};
use go2rust_output::go_io::{eof, Reader, Writer};
use go2rust_output::go_slice::Slice;
use go2rust_output::go_string::Str;
use go2rust_output::PACKAGE as p;
use p::{g_Encode, g_MaxEncodedLen, g_NewDecoder, g_NewEncoder};
use std::cell::RefCell;
use std::rc::Rc;

const INITIAL: u64 = 14695981039346656037;
fn mix(h: u64, n: i64) -> u64 {
    (h ^ n as u64).wrapping_mul(1099511628211)
}
fn hash(data: &[u8]) -> u64 {
    data.iter().fold(INITIAL, |h, b| mix(h, i64::from(*b)))
}
fn data(n: usize, pat: usize) -> Vec<u8> {
    let mut s = 0x4551u64;
    let mut p = vec![0; n];
    for v in &mut p {
        s ^= s << 13;
        s ^= s >> 7;
        s ^= s << 17;
        if pat == 1 {
            *v = (s >> 29) as u8;
        }
    }
    p
}
fn kind(e: &GoError, marker: &GoError) -> i64 {
    if e.is_none() {
        0
    } else if error_eq(e, &eof()) {
        1
    } else if error_eq(e, marker) {
        2
    } else {
        panic!("unexpected error identity")
    }
}
struct Sink {
    buf: Vec<u8>,
    h: u64,
    calls: i64,
    fail: i64,
}
impl Sink {
    fn parts(fail: i64, marker: GoError) -> (Rc<RefCell<Self>>, Writer) {
        let s = Rc::new(RefCell::new(Self {
            buf: Vec::new(),
            h: INITIAL,
            calls: 0,
            fail,
        }));
        let h = s.clone();
        (
            s,
            Writer::from_fn(move |p| {
                let mut s = h.borrow_mut();
                s.calls += 1;
                s.h = mix(s.h, p.len());
                let err = s.calls == s.fail;
                let n = if err { p.len() / 2 } else { p.len() };
                s.buf
                    .extend_from_slice(&p.view(None, Some(n as usize), None).to_vec());
                s.h = mix(s.h, n);
                (n, if err { marker.clone() } else { None })
            }),
        )
    }
}
struct Source {
    pos: usize,
    h: u64,
    calls: i64,
}
impl Source {
    fn parts(
        data: Vec<u8>,
        mode: i64,
        split: usize,
        marker: GoError,
    ) -> (Rc<RefCell<Self>>, Reader) {
        let s = Rc::new(RefCell::new(Self {
            pos: 0,
            h: INITIAL,
            calls: 0,
        }));
        let h = s.clone();
        (
            s,
            Reader::from_fn(move |p| {
                let mut s = h.borrow_mut();
                s.calls += 1;
                s.h = mix(s.h, p.len());
                if s.calls == 1 {
                    s.h = mix(s.h, 0);
                    return (0, None);
                }
                let n = (p.len() as usize).min(split).min(data.len() - s.pos);
                for i in 0..n {
                    p.set(i, data[s.pos + i]);
                }
                s.pos += n;
                s.h = mix(s.h, n as i64);
                let end = s.pos == data.len() && (mode != 0 || n == 0);
                (
                    n as i64,
                    if !end {
                        None
                    } else if mode == 2 {
                        marker.clone()
                    } else {
                        eof()
                    },
                )
            }),
        )
    }
}
fn run(n: usize, pat: usize, split: usize, mode: i64, marker: GoError) {
    let raw = data(n, pat);
    let buffer = Slice::literal(raw.clone());
    let dst = Slice::make(g_MaxEncodedLen(n as i64) as usize, None);
    let ne = g_Encode(dst.clone(), buffer.clone());
    let (s, writer) = Sink::parts(0, marker.clone());
    let enc = g_NewEncoder(writer);
    let mut eh = INITIAL;
    for i in (0..n).step_by(split) {
        let k = split.min(n - i);
        let (nw, e) = enc.write(buffer.view(Some(i), Some(i + k), None));
        assert!(nw == k as i64 && e.is_none(), "encode short write");
        eh = mix(eh, nw);
    }
    assert!(enc.close().is_none());
    let s = s.borrow();
    assert_eq!(
        dst.view(None, Some(ne as usize), None).to_vec(),
        s.buf,
        "stream vs direct Encode"
    );
    let mut folded = Vec::new();
    for (i, b) in s.buf.iter().copied().enumerate() {
        if i % 53 == 0 {
            folded.extend_from_slice(b"\r\n ");
        }
        folded.push(b);
    }
    let limit = 2 * folded.len() + 50;
    let (src, reader) = Source::parts(folded, mode, split, marker.clone());
    let dec = g_NewDecoder(reader);
    let (got, err) = dec.read(Slice::default());
    assert!(
        got == 0 && err.is_none() && src.borrow().calls == 0,
        "zero read consumed input"
    );
    let read_buf = Slice::make((split + 2) % 997 + 1, None);
    let mut output = Vec::new();
    let mut rh = INITIAL;
    for _ in 0..limit {
        let (k, e) = dec.read(read_buf.clone());
        rh = mix(mix(rh, k), kind(&e, &marker));
        output.extend_from_slice(&read_buf.view(None, Some(k as usize), None).to_vec());
        if e.is_some() {
            assert_eq!(
                kind(&e, &marker),
                if mode == 2 { 2 } else { 1 },
                "terminal kind"
            );
            assert_eq!(output, raw, "stream roundtrip");
            let (k2, e2) = dec.read(Slice::default());
            assert!(k2 == 0 && e2.is_none(), "postterminal zero read");
            let (k2, e2) = dec.read(read_buf.clone());
            assert!(k2 == 0 && error_eq(&e2, &e), "non-sticky terminal");
            let src = src.borrow();
            println!(
                "ok {n} {pat} {split} {mode} {eh:x} {} {:x} {:x} {} {:x} {rh:x} {:x}",
                s.calls,
                s.h,
                hash(&s.buf),
                src.calls,
                src.h,
                hash(&output)
            );
            return;
        }
    }
    panic!("no terminal error");
}
const SPLITS: [usize; 12] = [1, 3, 4, 5, 31, 127, 815, 816, 817, 1023, 1024, 4096];
fn main() {
    let marker = new_text(Str::new(b"EOF"));
    for n in [
        0, 1, 2, 3, 4, 5, 31, 127, 815, 816, 817, 1023, 1024, 1025, 2051, 65539,
    ] {
        for pat in 0..2 {
            for split in SPLITS {
                for mode in 0..3 {
                    run(n, pat, split, mode, marker.clone());
                }
            }
        }
    }
    for split in SPLITS {
        for fail in 1..=3 {
            let raw = Slice::literal(data(6007, 1));
            let (s, writer) = Sink::parts(fail, marker.clone());
            let enc = g_NewEncoder(writer);
            let mut wh = INITIAL;
            for i in (0..raw.len() as usize).step_by(split) {
                let (n, e) =
                    enc.write(raw.view(Some(i), Some((i + split).min(raw.len() as usize)), None));
                wh = mix(mix(wh, n), kind(&e, &marker));
                if e.is_some() {
                    break;
                }
            }
            let close = kind(&enc.close(), &marker);
            let (again, e) = enc.write(Slice::literal(b"abc".to_vec()));
            assert!(
                close == 2 && again == 0 && error_eq(&e, &marker),
                "partial write error must be sticky"
            );
            let s = s.borrow();
            println!(
                "fault {split} {fail} {} {:x} {wh:x} {:x} {close} {again} {}",
                s.calls,
                s.h,
                hash(&s.buf),
                kind(&e, &marker)
            );
        }
    }
}
