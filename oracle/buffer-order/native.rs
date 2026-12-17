use go2rust_output::{go_slice::Slice, PACKAGE::*};
use std::panic::{catch_unwind, AssertUnwindSafe};
fn main() {
    std::panic::set_hook(Box::new(|_| ()));
    let cases: [fn(i64, Slice<u8>); 4] = [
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
    ];
    for d in [0, 1] {
        for (i, f) in cases.into_iter().enumerate() {
            let t = Slice::literal(vec![0]);
            let trapped = catch_unwind(AssertUnwindSafe(|| f(d, t.clone()))).is_err();
            println!("{d} {i} {trapped} {}", t.get(0));
        }
    }
}
