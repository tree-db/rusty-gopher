use go2rust_output::{go_slice::Slice, PACKAGE::*};
fn hex(data: &[u8]) -> String {
    data.iter().map(|k| format!("{k:02x}")).collect()
}
fn main() {
    for i in 0..=255u8 {
        println!("B {i} {}", hex(g_Octet(i).bytes()));
    }
    for r in [
        i32::MIN,
        -99,
        -1,
        0,
        1,
        127,
        128,
        2047,
        2048,
        0xd7ff,
        0xd800,
        0xdfff,
        0xe000,
        0xfffd,
        0xffff,
        0x10000,
        0x10ffff,
        0x110000,
        i32::MAX,
    ] {
        println!("R {r} {}", hex(g_Rune(r).bytes()));
    }
    let cases = [
        Slice::default(),
        Slice::literal(vec![]),
        Slice::literal(vec![0]),
        Slice::literal(vec![0x61, 0x301]),
        Slice::literal(vec![0x1f1e9, 0x1f1ea, 0x1f3fd]),
        Slice::literal(vec![-4, 0x61, 0xd800, 0x110000, 0x10ffff]),
    ];
    for s in cases {
        println!("S {} {}", g_Sized(s.clone()), hex(g_Text(s).bytes()));
    }
    let s = Slice::literal(vec![0x61, 0x301]);
    let (a, b) = g_Snap(s.clone());
    println!("A {} {} {}", hex(a.bytes()), hex(b.bytes()), s.get(0));
}
