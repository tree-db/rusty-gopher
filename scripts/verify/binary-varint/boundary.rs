use go2rust_output::go_slice::Slice;
use go2rust_output::go_std::{put_varint, varint};
use std::panic::{catch_unwind, AssertUnwindSafe};
fn hex(data: &[u8]) -> String { data.iter().map(|b| format!("{b:02x}")).collect() }
fn short(buf: Slice<u8>) -> bool {
    catch_unwind(AssertUnwindSafe(|| put_varint(buf, -65))).is_err()
}
fn main() {
    for x in [i64::MIN, -8193, -8192, -65, -64, -1, 0, 1, 63, 64, 8191, 8192, i64::MAX] {
        let b = Slice::make(12,None);
        b.set(0,0xaa); b.set(11,0xbb);
        let dst = b.view(Some(1),Some(11),None);
        let n = put_varint(dst.clone(),x);
        let (y,m) = varint(dst);
        println!("round {x} {n} {y} {m} {}",hex(&b.to_vec()));
    }
    let inputs: Vec<Slice<u8>> = vec![Slice::default(), Slice::literal(vec![]),
        Slice::literal(vec![0x80]),Slice::literal(vec![0x80,0]),Slice::literal(vec![0xff,1,0x42]),
        Slice::literal(vec![0x80;10]),Slice::literal([&[0x80;9][..],&[2]].concat()),
        Slice::literal([&[0x80;10][..],&[1]].concat())];
    for (i,b) in inputs.into_iter().enumerate() {
        let (y,n) = varint(b);
        println!("decode {i} {y} {n}");
    }
    std::panic::set_hook(Box::new(|_|{}));
    let b = Slice::literal(vec![0xaa,0xbb,0xcc]);
    let nil = short(Slice::default());
    let one = short(b.view(Some(1),Some(2),None));
    println!("short {nil} {one} {}",hex(&b.to_vec()));
}
