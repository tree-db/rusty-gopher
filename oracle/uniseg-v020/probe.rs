use go2rust_output::{
    go_ptr::Ptr,
    go_string::Str,
    PACKAGE::{g_GraphemeClusterCount as count, g_Graphemes as Graphemes, g_NewGraphemes as new},
};
use std::io::{self, BufRead};
fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(2 * b.len());
    use std::fmt::Write;
    for k in b {
        write!(&mut s, "{k:02x}").unwrap();
    }
    s
}
fn unhex(s: &str) -> Vec<u8> {
    s.as_bytes()
        .chunks_exact(2)
        .map(|x| u8::from_str_radix(std::str::from_utf8(x).unwrap(), 16).unwrap())
        .collect()
}
fn state(prefix: &str, id: usize, i: usize, g: &Ptr<Graphemes>) {
    let (lo, hi) = Graphemes::g_Positions(g.clone());
    let runes = Graphemes::g_Runes(g.clone());
    let text = Graphemes::g_Str(g.clone());
    let b = Graphemes::g_Bytes(g.clone());
    let tail = b.view(Some(b.len() as usize), Some(b.cap() as usize), None);
    assert!(tail.to_vec().iter().all(|&n| n == 0));
    print!(
        "{prefix} {id} {i} {lo} {hi} {} {} {}/{}:{} {}",
        runes.is_nil(),
        b.is_nil(),
        b.len(),
        b.cap(),
        hex(&b.to_vec()),
        hex(text.bytes())
    );
    for c in runes.to_vec() {
        print!(" {c:x}");
    }
    println!();
}
fn main() {
    let mut lines = io::stdin().lock().lines();
    println!("CORPUS {}", lines.next().unwrap().unwrap());
    for (id, line) in lines.enumerate() {
        let bytes = unhex(&line.unwrap());
        let s = Str::new(&bytes);
        let g = new(s.clone());
        println!("C {id} {} {}", bytes.len(), count(s));
        state("E", id, 0, &g);
        let mut i = 0;
        while Graphemes::g_Next(g.clone()) {
            assert!(i <= bytes.len());
            state("T", id, i, &g);
            i += 1;
        }
        state("L", id, i, &g);
        Graphemes::g_Reset(g.clone());
        if Graphemes::g_Next(g.clone()) {
            state("R", id, 0, &g);
        }
    }
    let x = new(Str::new("a\u{301}b".as_bytes()));
    Graphemes::g_Next(x.clone());
    let r = Graphemes::g_Runes(x.clone());
    let old = Graphemes::g_Str(x.clone());
    let b = Graphemes::g_Bytes(x.clone());
    r.set(0, 'x' as i32);
    r.set(1, -1);
    println!(
        "ALIAS {} {} {} {}",
        hex(old.bytes()),
        hex(&b.to_vec()),
        hex(Graphemes::g_Str(x.clone()).bytes()),
        hex(&Graphemes::g_Bytes(x).to_vec())
    );
}
