use go2rust_output::PACKAGE as determinant;
use std::io::Read;
fn main() {
    let mut input = String::new();
    std::io::stdin().read_to_string(&mut input).unwrap();
    let raw: Vec<_> = input
        .split_ascii_whitespace()
        .map(|s| f64::from_bits(s.parse::<u64>().unwrap()))
        .collect();
    assert_eq!(raw.len() % 4, 0);
    for a in raw.chunks_exact(4) {
        println!("{}", determinant::g_SignOfDet2x2(a[0], a[1], a[2], a[3]));
    }
}
