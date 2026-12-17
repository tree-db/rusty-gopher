use go2rust_output::{go_slice::Slice, MOD::*};
use std::panic::{catch_unwind, AssertUnwindSafe};

fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    let div: i64 = std::env::args().nth(1).unwrap().parse().unwrap();
    let calls: &[(&str, fn(i64, Slice<i64>) -> f64)] = &[
        ("Min", g_MinTrap), ("Max", g_MaxTrap), ("Abs", g_AbsTrap),
        ("Inf", g_InfTrap), ("Floor", g_FloorTrap),
        ("Pair", g_Pair), ("Required", g_Required), ("Staged", g_Staged),
        ("Divide", g_Divide), ("DivideAfter", g_DivideAfter), ("DivideNaN", g_DivideNaN),
    ];
    for (label, call) in calls {
        let trace = Slice::literal(vec![0]);
        match catch_unwind(AssertUnwindSafe(|| call(div, trace.clone()))) {
            Ok(v) if v.is_nan() => println!("{} nan {}", label, trace.get(0)),
            Ok(v) => println!("{} {:016x} {}", label, v.to_bits(), trace.get(0)),
            Err(_) => println!("{} trap {}", label, trace.get(0)),
        }
    }
}
