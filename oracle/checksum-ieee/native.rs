use go2rust_output::{go_slice::Slice, PACKAGE::*};
use std::io::{self, BufRead};

fn main() {
    for raw in io::stdin().lock().lines() {
        let raw = raw.unwrap();
        let parts = raw.split_ascii_whitespace().collect::<Vec<_>>();
        let data = match parts[0] {
            "-" => Slice::<u8>::default(),
            "~" => Slice::literal(Vec::new()),
            text => Slice::literal((0..text.len()).step_by(2)
                .map(|i| u8::from_str_radix(&text[i..i+2],16).unwrap())
                .collect()),
        };
        let lo: i64 = parts[1].parse().unwrap();
        let hi: i64 = parts[2].parse().unwrap();
        let a = g_Plain(data.clone());
        let w = g_Window(data.clone(), lo, hi);
        let z = if data.len() != 0 {
            g_ChangedWindow(data,lo,hi,parts[3].parse().unwrap(),parts[4].parse().unwrap())
        } else { w };
        println!("{a:08x} {w:08x} {z:08x}");
    }
}
