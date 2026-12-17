// Driver only. Production functions and run-time types are compiler output.
use go2rust_output::{go_ptr::Ptr, go_slice::Slice, go_string::Str, PACKAGE as p};
use p::g_Reader as R;
use std::fmt::Write;
use std::io::{self, BufRead, Write as _};
use std::panic::{catch_unwind, AssertUnwindSafe};
use std::rc::Rc;

fn num(s: &str) -> i64 {
    s.parse().unwrap()
}

fn pos(s: &str) -> usize {
    num(s).try_into().unwrap()
}

fn data(s: &str) -> Slice<u8> {
    match s {
        "-" => Slice::default(),
        "_" => Slice::literal(Vec::new()),
        s => {
            assert_eq!(s.len() % 2, 0);
            Slice::literal(
                (0..s.len())
                    .step_by(2)
                    .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
                    .collect(),
            )
        }
    }
}

fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(b.len() * 2);
    for v in b {
        write!(&mut s, "{v:02x}").unwrap();
    }
    s
}

fn status(err: Option<Rc<Str>>) -> String {
    err.map_or_else(|| "-".into(), |e| format!("+{}", hex(e.bytes())))
}

fn call(r: Ptr<R>, backing: &Slice<u8>, op: &str) -> String {
    let f: Vec<&str> = op.split(':').collect();
    let failure = catch_unwind(AssertUnwindSafe(|| match f[0] {
        "S" => {
            let (p, e) = R::g_Seek(r, num(f[1]), num(f[2]));
            format!("{p}/{}", status(e))
        }
        "8" => R::g_ReadUint8(r).to_string(),
        "32" => R::g_ReadUint32(r).to_string(),
        "64" => R::g_ReadUint64(r).to_string(),
        "V" => R::g_ReadULEB128(r).to_string(),
        "T" => hex(R::g_ReadString(r, num(f[1])).bytes()),
        "R" => {
            let l = pos(f[1]);
            let full = Slice::literal(vec![0x97; 4 + l]);
            let (n, e) = R::g_Read(r, full.view(Some(2), Some(2 + l), None));
            format!("{n}/{}/{}", status(e), hex(&full.to_vec()))
        }
        "A" => {
            let (n, e) = R::g_Read(r, backing.view(Some(pos(f[1])), Some(pos(f[2])), None));
            format!("{n}/{}/{}", status(e), hex(&backing.to_vec()))
        }
        "M" => {
            backing.set(pos(f[1]), pos(f[2]).try_into().unwrap());
            hex(&backing.to_vec())
        }
        "Q" => "q".into(),
        _ => panic!("bad command: {op}"),
    }));
    match failure {
        Ok(result) => result,
        Err(payload) => {
            let reason = payload
                .downcast_ref::<String>()
                .map(String::as_str)
                .or_else(|| payload.downcast_ref::<&str>().copied())
                .unwrap_or_default();
            assert!(
                reason.contains("bound") || reason.contains("index"),
                "unexpected panic in {op}: {reason}"
            );
            "!".into()
        }
    }
}

fn ordinary_copy() -> String {
    let b = Slice::literal(vec![0x80, 0xff, 0x00, 0x70, 0x11]);
    let r = p::g_NewReader(b.view(Some(0), Some(4), None), false);
    let s = R::g_ReadString(r.clone(), 3);
    b.set(0, 8);
    b.set(1, 9);
    b.set(2, 10);
    format!(
        "COPY;{};{};{}",
        hex(s.bytes()),
        hex(&b.to_vec()),
        R::g_Offset(r)
    )
}

fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    let mut out = io::BufWriter::new(io::stdout().lock());
    writeln!(out, "{}", ordinary_copy()).unwrap();
    for row in io::stdin().lock().lines() {
        let row = row.unwrap();
        let f: Vec<_> = row.split_ascii_whitespace().collect();
        let buf = data(f[0]);
        let ro = f[1] == "1";
        let b = buf.view(Some(pos(f[2])), Some(pos(f[3])), Some(pos(f[4])));
        let r = p::g_NewReader(b.clone(), ro);
        let alias = r.clone();
        let s = p::g_NewReader(b.clone(), ro);
        write!(out, "{}/{}/{}", b.is_nil(), b.len(), b.cap()).unwrap();
        for (k, cmd) in f[5..].iter().enumerate() {
            let (r0, op) = if let Some(op) = cmd.strip_prefix('.') {
                (s.clone(), op)
            } else if k % 2 != 0 {
                (alias.clone(), *cmd)
            } else {
                (r.clone(), *cmd)
            };
            let got = call(r0, &buf, op);
            write!(
                out,
                ";{got}@{}/{}/{}",
                R::g_Offset(r.clone()),
                R::g_Offset(alias.clone()),
                R::g_Offset(s.clone())
            )
            .unwrap();
        }
        writeln!(out, ";final:{}", hex(&buf.to_vec())).unwrap();
    }
}
