use go2rust_output::{go_slice::Slice, PACKAGE as p};
use std::fmt::Write;
use std::panic::{catch_unwind, AssertUnwindSafe};

fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    let a = Slice::literal(vec![12, 0xff, 0x80, 0, 65, 71, 23]);
    for b in [
        Slice::default(),
        a.view(Some(1), Some(1), Some(5)),
        a.view(Some(1), Some(5), None),
        a.view(Some(0), Some(1), None),
        a.view(Some(2), Some(3), None),
        a.view(Some(1), Some(4), Some(4)),
        a.view(Some(3), Some(5), None),
    ] {
        match catch_unwind(AssertUnwindSafe(|| p::g_Bytes(b))) {
            Ok(s) => {
                let mut h = String::new();
                for x in s.bytes() {
                    write!(&mut h, "{x:02x}").unwrap();
                }
                println!("{h}");
            }
            Err(e) => {
                assert!(e
                    .downcast_ref::<&str>()
                    .is_some_and(|s| s.contains("slice index out of range")));
                println!("panic");
            }
        }
    }
}
