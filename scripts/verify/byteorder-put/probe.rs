use go2rust_output::{go_slice::Slice, p_cab76a5d1a52c22d::g_Put};
use std::panic::{catch_unwind, AssertUnwindSafe};
fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    for word in [0, 0x1234, 0xff80, 0xffff] {
        for little in [false, true] {
            for n in 0..=3 {
                let b = Slice::literal(vec![0xa5, 0x11, 0x22, 0x33, 0x5a]);
                let alias = b.clone();
                let p = b.view(Some(1), Some(1+n), Some(4));
                let caught = catch_unwind(AssertUnwindSafe(|| g_Put(p, little, word))).is_err();
                let hex = alias.to_vec().iter().map(|x| format!("{x:02x}")).collect::<String>();
                println!("{word:04x} {little} {n} {caught} {hex}");
            }
        }
    }
}
