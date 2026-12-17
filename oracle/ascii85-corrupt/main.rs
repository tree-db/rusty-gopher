// Extra malformed, whitespace and typed terminal cases; emitted runtime only.
use go2rust_output::{
    go_error::{error_eq, new_text, GoError},
    go_io::{eof, Reader},
    go_slice::Slice,
    go_string::Str,
    PACKAGE as p,
};
use std::cell::RefCell;
use std::fmt::Write;
use std::rc::Rc;

const START: u64 = 14695981039346656037;
fn fail(e: &GoError, marker: &GoError) -> String {
    if e.is_none() {
        return "-".to_owned();
    }
    if error_eq(e, &eof()) {
        return "E".to_owned();
    }
    if error_eq(e, marker) {
        return "L".to_owned();
    }
    let e = e.as_ref().unwrap();
    let (tag, off) = e.int_payload().unwrap();
    assert!(tag.ends_with(".CorruptInputError"));
    let mut h = format!("C{off}/");
    for v in e.text().bytes() {
        write!(h, "{v:02x}").unwrap();
    }
    h
}

fn update(h: u64, b: u8) -> u64 {
    (h ^ u64::from(b)).wrapping_mul(1099511628211)
}

struct Input {
    pos: usize,
    calls: usize,
    h: u64,
}

fn trace(which: usize, text: &[u8], step: usize, room: usize, mode: usize) {
    let marker = new_text(Str::new(b"EOF"));
    let saved = marker.clone();
    let s = Rc::new(RefCell::new(Input {
        pos: 0,
        calls: 0,
        h: START,
    }));
    let state = s.clone();
    let text = text.to_vec();
    let input = Reader::from_fn(move |b| {
        let mut s = state.borrow_mut();
        s.calls += 1;
        let n = step.min(b.len() as usize).min(text.len() - s.pos);
        for i in 0..n {
            b.set(i, text[s.pos + i]);
        }
        s.pos += n;
        s.h = update(s.h, b.len() as u8);
        s.h = update(s.h, b.cap() as u8);
        s.h = update(s.h, n as u8);
        let e = if s.pos == text.len() && (mode != 0 || n == 0) {
            if mode == 2 {
                saved.clone()
            } else {
                eof()
            }
        } else {
            None
        };
        (n as i64, e)
    });
    let r = p::g_NewDecoder(input);
    let alias = r.clone();
    let (mut h, mut w, mut total) = (START, START, 0);
    for turn in 0..20000 {
        let b = Slice::literal(vec![0xac; room + 4]);
        let d = if turn % 2 == 0 { &r } else { &alias };
        let (n, e) = d.read(b.view(Some(2), Some(room + 2), None));
        for x in b.view(Some(2), Some(2 + n as usize), None).to_vec() {
            h = update(h, x);
        }
        for x in b.to_vec() {
            w = update(w, x);
        }
        total += n;
        if e.is_some() {
            let (z, ze) = alias.read(Slice::default());
            let (ny, ey) = r.read(b);
            let s = s.borrow();
            println!(
                "{which}/{step}/{room}/{mode};{total}/{};{z}/{};{ny}/{};{}/{:016x};{h:016x}/{w:016x}",
                fail(&e, &marker), fail(&ze, &marker), fail(&ey, &marker), s.calls, s.h
            );
            return;
        }
    }
    panic!("decoder never returned terminal status");
}

fn main() {
    let texts = [
        b"z".to_vec(),
        b"A".to_vec(),
        b"!".to_vec(),
        b"z z v".to_vec(),
        b"!!!!!zz\xff".to_vec(),
        b"z!!z".to_vec(),
        [b" ".repeat(3075), b"z!!!!!\t".to_vec()].concat(),
        [b"\r \t".repeat(1024), b"!!!\xff".to_vec()].concat(),
        [b"z ".repeat(515), b"!!!".to_vec()].concat(),
        [b"z\r\n".repeat(701), b"v".to_vec()].concat(),
        [
            b" ".repeat(1024),
            b"!".to_vec(),
            b" ".repeat(1029),
            b"!!!!!".to_vec(),
        ]
        .concat(),
    ];
    for (k, text) in texts.iter().enumerate() {
        for step in [1, 73, 1023, 8192] {
            for room in [1, 7, 1031] {
                for mode in 0..3 {
                    trace(k, text, step, room, mode);
                }
            }
        }
    }
}
