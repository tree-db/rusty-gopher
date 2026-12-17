// Driver only: all codec work calls emitted Rust.
use go2rust_output::{go_slice::Slice, PACKAGE as a};
use std::fmt::Write;
use std::io::{self, BufRead, Write as _};

fn decode_hex(s: &str) -> Vec<u8> {
    assert_eq!(s.len() % 2, 0);
    (0..s.len())
        .step_by(2)
        .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
        .collect()
}

fn hex(b: &[u8]) -> String {
    let mut s = String::new();
    for v in b {
        write!(&mut s, "{v:02x}").unwrap();
    }
    s
}

fn replay() {
    std::panic::set_hook(Box::new(|_| {}));
    let mut out = io::BufWriter::new(io::stdout().lock());
    for row in io::stdin().lock().lines() {
        let row = row.unwrap();
        let f: Vec<_> = row.split_ascii_whitespace().collect();
        let pos = |i: usize| f[i].parse::<usize>().unwrap();
        let buf = Slice::literal(decode_hex(f[1]));
        let src = if f[2] == "shared" {
            buf.clone()
        } else {
            Slice::literal(decode_hex(f[2]))
        };
        let src = src.view(Some(pos(3)), Some(pos(4)), None);
        let dst = buf.view(Some(pos(5)), Some(pos(6)), None);
        let got = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            if f[0] == "E" {
                a::g_Encode(dst, src).to_string()
            } else {
                let (n, used, e) = a::g_Decode(dst, src, f[7] == "1");
                match &e {
                    None => format!("{n}/{used}/-"),
                    Some(ref e) => format!(
                        "{n}/{used}/{}/{}",
                        e.int_payload().unwrap().1,
                        hex(e.text().bytes())
                    ),
                }
            }
        }))
        .unwrap_or_else(|payload| {
            let reason = payload
                .downcast_ref::<String>()
                .map(String::as_str)
                .or_else(|| payload.downcast_ref::<&str>().copied())
                .unwrap_or_default();
            assert!(
                reason.contains("bound") || reason.contains("index"),
                "{reason}"
            );
            "panic".into()
        });
        writeln!(out, "{got};{}", hex(&buf.to_vec())).unwrap();
    }
}

fn main() {
    replay()
}
