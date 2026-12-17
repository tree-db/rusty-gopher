use go2rust_output::{go_slice::Slice, PACKAGE::*};
use std::io::{self, BufRead};
fn bits(x: f64) -> u64 {
    if x.is_nan() { 0x7ff8000000000000 } else { x.to_bits() }
}
fn main() {
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let mut p = line.split_ascii_whitespace();
        let a = f64::from_bits(u64::from_str_radix(p.next().unwrap(), 16).unwrap());
        let b = f64::from_bits(u64::from_str_radix(p.next().unwrap(), 16).unwrap());
        let sign: i64 = p.next().unwrap().parse().unwrap();
        let steps = Slice::literal(vec![0]);
        let marked = g_Ordered(steps.clone(), a, b);
        let text = g_Format(a,b).bytes().iter().map(|b| format!("{:02x}",b)).collect::<String>();
        println!("{:016x} {:016x} {:016x} {:016x} {:016x} {} {}", bits(g_Min(a,b)), bits(g_Max(a,b)),
                 bits(g_Abs(a)), bits(g_Inf(sign)), bits(marked), text, steps.get(0));
    }
}
