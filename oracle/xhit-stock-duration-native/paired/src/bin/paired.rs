
use std::io::{self, BufRead};
use std::fmt::Write;
use go2rust_output::go_string::Str;
use go2rust_output::p_7b99c911cde9e636::{g_ParseDuration, g_String, g_StockDurationText};
fn hex(x: &[u8]) -> String {
    let mut out = String::with_capacity(x.len() * 2);
    for n in x { write!(&mut out, "{n:02x}").unwrap(); }
    out
}
fn main() {
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let s = &line[1..];
        match line.as_bytes()[0] {
            b'N' => {
                let n: i64 = s.parse().unwrap();
                let stock = g_StockDurationText(n);
                let custom = g_String(n);
                let (again, error) = g_ParseDuration(custom.clone());
                match error {
                    Some(ref err) => println!("{}|{}|err|{}", hex(stock.bytes()),hex(custom.bytes()),hex(err.bytes())),
                    None => println!("{}|{}|ok|{again}", hex(stock.bytes()),hex(custom.bytes())),
                }
            }
            b'P' => {
                let bytes: Vec<_> = (0..s.len()).step_by(2).map(|i| u8::from_str_radix(&s[i..i+2], 16).unwrap()).collect();
                let (n, error) = g_ParseDuration(Str::new(&bytes));
                match error {
                    Some(ref err) => println!("err|{n}|{}", hex(err.bytes())),
                    None => println!("ok|{n}"),
                }
            }
            _ => panic!("bad tape"),
        }
    }
}
