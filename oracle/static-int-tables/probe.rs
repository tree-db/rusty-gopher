use go2rust_output::{go_slice::Slice, go_string::Str, PACKAGE::*};
use std::panic::{catch_unwind, AssertUnwindSafe};

fn main() {
    let keys = [i64::MIN, -9, -2, -1, 0, 1, 2, 3, 4, 7, 34, i64::MAX];
    for a in keys {
        for b in keys {
            let (v, ok) = g_Query(a, b);
            assert_eq!(g_Value(a, b), v);
            println!("M {a} {b} {ok} {} {} {}", v[0], v[1], v[2]);
        }
    }
    let (l, c) = g_Dim();
    println!("L {l} {c}");
    for i in 0..l {
        let (a, b) = g_RowCopy(i);
        assert_eq!(g_Row(i), b);
        println!("R {i} {} {} {} {}", a[0], b[0], b[1], b[2]);
    }
    std::panic::set_hook(Box::new(|_| {}));
    for i in [i64::MIN, -1, l, i64::MAX] {
        let tripped = catch_unwind(AssertUnwindSafe(|| g_Row(i))).is_err();
        println!("E {i} {tripped}");
    }
    let trace = Slice::literal(vec![0i64]);
    let (v, ok) = g_One(trace.clone());
    println!("X {ok} {} {} {} {}", v[0], v[1], v[2], trace.get(0));
    for n in 0..=255u8 {
        for (j, s) in [
            &[n][..],
            &[n, 0x80],
            &[n, 0xc3, 0xa9, 0xfe, b'Z'],
            &[n, 0x80, 0x80, 0x80],
        ]
        .into_iter()
        .enumerate()
        {
            println!("U {n} {j} {}", g_Count(Str::new(s)));
        }
    }
}
