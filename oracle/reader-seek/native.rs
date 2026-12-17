use go2rust_output::{
    go_io::{BytesReader, GError},
    go_slice::Slice,
    PACKAGE::*,
};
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
fn code(e: GError) -> String {
    if g_EOF(e.clone()) {
        return "EOF".to_owned();
    }
    e.map_or_else(
        || "-".to_owned(),
        |v| ERROR_BYTES.iter().map(|b| format!("{b:02x}")).collect(),
    )
}
fn main() {
    let mut i = 0;
    for kind in 0..3 {
        for start in [0, 1, 2, 4, 8, 1 << 62, i64::MAX] {
            for delta in [
                i64::MIN,
                i64::MIN + 1,
                -(1 << 62),
                -10,
                -6,
                -2,
                -1,
                0,
                1,
                2,
                5,
                6,
                10,
                1 << 62,
                i64::MAX - 1,
                i64::MAX,
            ] {
                for mode in [-1, 0, 1, 2, 3] {
                    let buf = match kind {
                        0 => Slice::default(),
                        1 => Slice::literal(vec![]),
                        _ => Slice::literal(vec![9, 4, 0, 255, 7, 22, 37]).view(
                            Some(1),
                            Some(6),
                            None,
                        ),
                    };
                    let r: BytesReader = g_Open(buf.clone());
                    let alias = r.clone();
                    assert!(g_Seek(r.clone(), start, 0).1.is_none());
                    let (n, e) = g_Seek(alias.clone(), delta, mode);
                    let (c, ce) = g_Cursor(r.clone());
                    assert!(ce.is_none());
                    let copy_equal = g_Same(e.clone(), e.clone());
                    let independently_equal = if e.is_some() {
                        let (_, another) = g_Seek(alias.clone(), delta, mode);
                        assert_eq!(code(another.clone()), code(e.clone()));
                        g_Same(e.clone(), another)
                    } else {
                        false
                    };
                    if buf.len() != 0 {
                        let idx = (i + 3) % (buf.len() as usize);
                        buf.set(idx, buf.get(idx) ^ (i as u8));
                    }
                    let (val, re) = g_ReadOne(r.as_byte_reader());
                    let (end, ce) = g_Cursor(alias.clone());
                    assert!(ce.is_none());
                    g_Rewind(alias);
                    let (rewound, rr) = g_ReadOne(r.as_byte_reader());
                    println!("ROW {i} {n} {} {c} {copy_equal} {independently_equal} {val} {} {end} {rewound} {}",
                        code(e),code(re),code(rr));
                    i += 1;
                }
            }
        }
    }
    std::panic::set_hook(Box::new(|_| {}));
    let marked = Slice::literal(vec![0]);
    let trapped = catch_unwind(AssertUnwindSafe(|| g_NilTrap(marked.clone()))).is_err();
    println!("NIL {trapped} {}", marked.get(0));
    let r = g_Open(Slice::literal(b"xy".to_vec()));
    let b = r.as_byte_reader();
    g_Rewind(r.clone());
    assert_eq!(g_ReadOne(b.clone()).0, b'x');
    let before = ALLOCS.load(Ordering::Relaxed);
    for _ in 0..64 {
        g_Rewind(r.clone());
        let (x, e) = g_ReadOne(b.clone());
        assert_eq!(x, b'x');
        assert!(e.is_none());
    }
    let after = ALLOCS.load(Ordering::Relaxed);
    println!("ALLOC {} per successful rewind/read", after - before);
}
