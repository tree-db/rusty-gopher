// Driver only. The implementation and its runtime must be compiler output.
use go2rust_output::{go_ptr::Ptr, go_slice::Slice, go_string::Str, PACKAGE as q};
use q::{_g_slice_466c6167_536574 as set, _g_slice_466c6167_537472696e67 as string};
use std::fmt::Write;
use std::io::{self, BufRead};
use std::rc::Rc;

fn decode(s: &str) -> Str {
    assert_eq!(s.len() % 2, 0);
    Str::new(
        &(0..s.len())
            .step_by(2)
            .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
            .collect::<Vec<_>>(),
    )
}
fn hex(x: &Str) -> String {
    let mut s = String::with_capacity(2 * x.len());
    for b in x.bytes() {
        write!(&mut s, "{b:02x}").unwrap();
    }
    s
}
fn failure(e: Option<Rc<Str>>) -> String {
    match e {
        None => "-".into(),
        Some(x) => format!("+{}", hex(&x)),
    }
}
fn list(xs: &Slice<Str>) -> String {
    let mut out = format!("{}:{}:{}", xs.is_nil(), xs.len(), xs.cap());
    for s in xs.to_vec() {
        write!(&mut out, ":{}", hex(&s)).unwrap();
    }
    out
}
fn flag_case(s: Str) {
    let old = q::g_Flag::make(2, Some(5));
    old.set(0, Str::new(b"start"));
    old.set(1, Str::new(b"'\""));
    let f = Ptr::new(old.clone());
    let alias = f.clone();
    let e = set(alias.clone(), s);
    print!(
        "F;{};{};{}",
        failure(e),
        f.with(list),
        hex(&string(f.clone()))
    );
    old.set(0, Str::new(b"saved"));
    print!(";{}", alias.with(list));
    f.with(|v| {
        if v.len() > 0 {
            v.set(0, Str::new(b"current"));
        }
    });
    println!(";{};{}", list(&old), alias.with(list));
}
fn main() {
    for row in io::stdin().lock().lines() {
        let row = row.unwrap();
        match row.as_bytes()[0] {
            b'S' => {
                let (xs, e) = q::g_Split(decode(&row[2..]));
                println!("S;{};{}", failure(e), list(&xs));
            }
            b'J' => {
                let args = match row.as_bytes()[1] {
                    b'-' => Slice::default(),
                    b'+' => Slice::literal(vec![]),
                    b':' => Slice::literal(row[2..].split(',').map(decode).collect()),
                    _ => panic!("bad record"),
                };
                let (s, e) = q::g_Join(args);
                println!("J;{};{}", failure(e), hex(&s));
            }
            b'F' => flag_case(decode(&row[2..])),
            b'N' => {
                let f = Ptr::<q::g_Flag>::default();
                let s = string(f.clone());
                let e = set(f.clone(), Str::new(b"'"));
                let hook = std::panic::take_hook();
                std::panic::set_hook(Box::new(|_| {}));
                let p = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
                    set(f, Str::new(b"a"))
                }));
                std::panic::set_hook(hook);
                let payload = p.expect_err("valid Set through nil must panic");
                let reason = payload
                    .downcast_ref::<String>()
                    .map(String::as_str)
                    .or_else(|| payload.downcast_ref::<&str>().copied())
                    .unwrap_or_default();
                assert!(
                    reason.contains("nil Go pointer"),
                    "unexpected panic: {reason}"
                );
                println!("N;{};{};true", hex(&s), failure(e));
            }
            _ => panic!("bad record"),
        }
    }
}
