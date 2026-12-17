use go2rust_output::PACKAGE as p;
use std::io::{self, BufRead};

fn main() {
    for f in io::stdin().lock().lines() {
        let f = f.unwrap();
        let (i, n) = f.split_once(' ').unwrap();
        println!("{}", p::g_Layout(i.parse().unwrap(), n.parse().unwrap()));
    }
}
