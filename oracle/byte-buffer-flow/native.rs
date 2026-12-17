use go2rust_output::{go_slice::Slice, PACKAGE::*};
use std::alloc::{GlobalAlloc, Layout, System};
use std::panic::{catch_unwind, AssertUnwindSafe};
use std::sync::atomic::{AtomicUsize, Ordering};
struct Count;
static ALLOCS: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for Count {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        unsafe { System.alloc(l) }
    }
    unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        unsafe { System.realloc(p, l, n) }
    }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
        unsafe { System.dealloc(p, l) }
    }
}
#[global_allocator]
static COUNT: Count = Count;
fn hex(b: &[u8]) -> String {
    b.iter().map(|v| format!("{v:02x}")).collect()
}
fn main() {
    let mut i = 0usize;
    for r in [0, -1, 0x80, 0xd800, 0x10ffff, 0x110000, 0x263a, 0x10000] {
        for take in 0..16 {
            let len = (3 * i + take) % 21;
            let buf = Slice::literal((0..len).map(|k| (k * 97 + i) as u8).collect());
            let (a, n, c, m, d, x, y, z) = g_Inspect(buf, r, take as i64);
            println!(
                "B {i} {a} {n} {c} {m} {d} {} {} {}",
                hex(x.bytes()),
                hex(y.bytes()),
                hex(z.bytes())
            );
            i += 1;
        }
    }
    std::panic::set_hook(Box::new(|_| {}));
    for full in [false, true] {
        let marked = Slice::literal(vec![0, 0]);
        let trapped = catch_unwind(AssertUnwindSafe(|| g_NilTarget(marked.clone(), full))).is_err();
        println!("NIL {full} {trapped} {}", hex(&marked.to_vec()));
    }
    for r in -128..0x110080 {
        if g_Space(r) {
            println!("S {r:x}");
        }
    }
    println!("EXTREME {} {}", g_Space(i32::MIN), g_Space(i32::MAX));
    let (a, b) = (g_Fresh(), g_Fresh());
    assert_eq!(g_Warm(a.clone(), b.clone()), 3);
    let before = ALLOCS.load(Ordering::Relaxed);
    for _ in 0..64 {
        assert_eq!(g_Warm(a.clone(), b.clone()), 3);
    }
    let after = ALLOCS.load(Ordering::Relaxed);
    println!(
        "ALLOC Rust {} allocation/reallocation calls in 64 warm transfers",
        after - before
    );
}
