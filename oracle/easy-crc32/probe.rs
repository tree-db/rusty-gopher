use go2rust_output::{go_string::Str, PACKAGE::*};
use std::io::{self, BufRead};
fn main() {
    for row in io::stdin().lock().lines() {
        let row=row.unwrap();
        let data=(0..row.len()).step_by(2).map(|i| u8::from_str_radix(&row[i..i+2],16).unwrap()).collect::<Vec<_>>();
        println!("{:08x}",g_Do(Str::new(&data)));
    }
}
