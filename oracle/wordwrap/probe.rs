use go2rust_output::{go_string::Str, PACKAGE::g_WrapString};
use std::io::{self, BufRead, Write};
fn main() {
    let mut stdout = io::BufWriter::new(io::stdout().lock());
    for input in io::stdin().lock().lines() {
        let raw = input.unwrap();
        let (hex, width) = raw.split_once(' ').unwrap();
        let data = if hex == "-" {
            vec![]
        } else {
            (0..hex.len())
                .step_by(2)
                .map(|i| u8::from_str_radix(&hex[i..i + 2], 16).unwrap())
                .collect()
        };
        let out = g_WrapString(Str::new(&data), width.parse().unwrap());
        for b in out.bytes() {
            write!(stdout, "{b:02x}").unwrap();
        }
        writeln!(stdout).unwrap();
    }
}
