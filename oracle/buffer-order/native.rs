use go2rust_output::{go_slice::Slice, PACKAGE::*};
use std::panic::{catch_unwind, AssertUnwindSafe};
fn main() {
    std::panic::set_hook(Box::new(|_| ()));
    let cases: [fn(i64, Slice<u8>); 15] = [
        g_NestedBuffer,
        |d, t| {
            g_NestedSpace(d, t);
        },
        |d, t| {
            g_OuterSpace(d, t);
        },
        |d, t| {
            g_OuterBuffer(d, t);
        },
        |d, t| {
            g_OuterLocalWrite(d, t);
        },
        |d, t| {
            g_OuterLocalRead(d, t);
        },
        |d, t| {
            g_OuterLocalReadByte(d, t);
        },
        |d, t| {
            g_OuterLocalString(d, t);
        },
        |d, t| {
            g_OuterAddressed(d, t);
        },
        |d, t| {
            g_OuterAliased(d, t);
        },
        |d, t| {
            g_OuterRebound(d, t);
        },
        |d, t| {
            g_OuterPassed(d, t);
        },
        |d, t| {
            g_OuterWriter(d, t);
        },
        |d, t| {
            g_OuterReader(d, t);
        },
        |d, t| {
            g_OuterReadFull(d, t);
        },
    ];
    for d in [0, 1] {
        for (i, f) in cases.into_iter().enumerate() {
            let t = Slice::literal(vec![0]);
            let trapped = catch_unwind(AssertUnwindSafe(|| f(d, t.clone()))).is_err();
            println!("{d} {i} {trapped} {}", t.get(0));
        }
    }
}
