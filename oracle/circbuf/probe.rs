use go2rust_output::{
    go_ptr::Ptr,
    go_slice::Slice,
    PACKAGE::{g_Buffer as Buffer, g_NewBuffer as new_buffer},
};
use std::{
    alloc::{GlobalAlloc, Layout, System},
    hint::black_box,
    sync::atomic::{AtomicBool, AtomicUsize, Ordering::Relaxed},
};

struct Measured;
static COUNTING: AtomicBool = AtomicBool::new(false);
static ALLOCS: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for Measured {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        if COUNTING.load(Relaxed) {
            ALLOCS.fetch_add(1, Relaxed);
        }
        unsafe { System.alloc(layout) }
    }
    unsafe fn dealloc(&self, p: *mut u8, layout: Layout) {
        unsafe { System.dealloc(p, layout) }
    }
    unsafe fn realloc(&self, p: *mut u8, layout: Layout, n: usize) -> *mut u8 {
        if COUNTING.load(Relaxed) {
            ALLOCS.fetch_add(1, Relaxed);
        }
        unsafe { System.realloc(p, layout, n) }
    }
}
#[global_allocator]
static ALLOCATOR: Measured = Measured;

fn ring(n: usize) -> Ptr<Buffer> {
    let (p, e) = new_buffer(n as i64);
    assert!(e.is_none());
    p
}
fn put(p: &Ptr<Buffer>, data: Slice<u8>) {
    let n = data.len();
    let (used, err) = Buffer::g_Write(p.clone(), data);
    assert!(err.is_none());
    assert_eq!(used, n);
}
fn raw(p: &[u8]) -> Slice<u8> {
    Slice::literal(p.to_vec())
}
fn hex(p: &[u8]) -> String {
    p.iter().map(|b| format!("{b:02x}")).collect()
}
fn signature(p: &[u8]) -> String {
    if p.len() <= 32 {
        return hex(p);
    }
    let h = p.iter().fold(0xcbf29ce484222325u64, |h, &b| {
        (h ^ u64::from(b)).wrapping_mul(0x100000001b3)
    });
    format!(
        "{h:016x}:{:02x}{:02x}{:02x}",
        p[0],
        p[p.len() / 2],
        p[p.len() - 1]
    )
}
fn shape(p: &Slice<u8>) -> String {
    format!(
        "{}/{}/{}:{}",
        p.len(),
        p.cap(),
        p.is_nil(),
        signature(&p.to_vec())
    )
}
fn sequence(n: usize, seed: usize) -> Vec<u8> {
    let mut x = seed as u32;
    (0..n)
        .map(|_| {
            x = x.wrapping_mul(1664525).wrapping_add(1013904223);
            (x >> 24) as u8
        })
        .collect()
}
fn measure(tag: &str, mut f: impl FnMut()) {
    const RUNS: usize = 500;
    f();
    ALLOCS.store(0, Relaxed);
    COUNTING.store(true, Relaxed);
    for _ in 0..RUNS {
        f();
    }
    COUNTING.store(false, Relaxed);
    let total = ALLOCS.load(Relaxed);
    assert_eq!(total % RUNS, 0);
    println!("ALLOC {tag} {}", total / RUNS);
}
fn allocations() {
    let p = raw(&sequence(4096, 11));
    let short = raw(&sequence(7, 17));
    let b = ring(p.len() as usize);
    put(&b, p.clone());
    measure("aligned_view", || {
        black_box(Buffer::g_Bytes(b.clone()));
    });
    measure("foreign_write", || put(&b, black_box(short.clone())));
    Buffer::g_Reset(b.clone());
    put(&b, p.view(None, Some(1), None));
    put(&b, p.clone());
    measure("wrapped_snapshot", || {
        black_box(Buffer::g_Bytes(b.clone()));
    });
    measure("wrapped_string", || {
        black_box(Buffer::g_String(b.clone()));
    });
    Buffer::g_Reset(b.clone());
    put(&b, p);
    let old = Buffer::g_Bytes(b.clone());
    measure("overlapping_write", || {
        Buffer::g_Reset(b.clone());
        put(&b, black_box(old.view(Some(2), Some(9), None)));
    });
}
fn main() {
    if std::env::args().nth(1).as_deref() == Some("--alloc") {
        allocations();
        return;
    }
    for n in [1usize, 2, 3, 7, 16, 63, 257, 4096, 65521, 1048576] {
        let b = ring(n);
        let mut total = 0;
        let mut want = Vec::<u8>::new();
        for (i, width) in [
            0,
            1,
            n - 1,
            1,
            n + 1,
            0,
            n.min(7),
            2 * n + 7,
            n - 1,
            1,
            17,
            2,
        ]
        .into_iter()
        .enumerate()
        {
            if i == 6 {
                Buffer::g_Reset(b.clone());
                total = 0;
                want.clear();
            }
            let body = sequence(width, 31 * n + i + 1);
            put(&b, if i == 0 { Slice::default() } else { raw(&body) });
            total += width;
            want.extend_from_slice(&body);
            if want.len() > n {
                want.drain(..want.len() - n);
            }
            let have = Buffer::g_Bytes(b.clone());
            assert_eq!(have.to_vec(), want);
            assert_eq!(Buffer::g_String(b.clone()).bytes(), want);
            assert_eq!(Buffer::g_Size(b.clone()), n as i64);
            assert_eq!(Buffer::g_TotalWritten(b.clone()), total as i64);
            println!("M {n} {i} {width} {total} {}", shape(&have));
        }
    }
    for n in [i64::MIN, -1, 0] {
        let (b, e) = new_buffer(n);
        println!("ERR {n} {} {}", b.is_nil(), hex(e.unwrap().bytes()));
    }
    let z = Ptr::new(Buffer::default());
    println!(
        "ZERO {} {} {} {}",
        Buffer::g_Size(z.clone()),
        Buffer::g_TotalWritten(z.clone()),
        shape(&Buffer::g_Bytes(z.clone())),
        hex(Buffer::g_String(z).bytes())
    );
    let b = ring(8);
    let empty = Buffer::g_Bytes(b.clone());
    put(&b, raw(b"abc"));
    let partial = Buffer::g_Bytes(b.clone());
    println!(
        "PARTIAL before {} {}",
        shape(&empty.view(None, Some(3), None)),
        shape(&partial)
    );
    Buffer::g_Reset(b.clone());
    put(&b, raw(b"XYZQ"));
    println!(
        "PARTIAL after {} {} {}",
        shape(&empty.view(None, Some(4), None)),
        shape(&partial),
        shape(&Buffer::g_Bytes(b))
    );

    let b = ring(8);
    put(&b, raw(b"ABCDEFGH"));
    let full = Buffer::g_Bytes(b.clone());
    let save = Buffer::g_String(b.clone());
    put(&b, raw(b"xy"));
    let snapshot = Buffer::g_Bytes(b.clone());
    println!(
        "FULL wrap {} {} {}",
        shape(&full),
        shape(&snapshot),
        hex(save.bytes())
    );
    Buffer::g_Reset(b.clone());
    put(&b, raw(b"87654321"));
    println!(
        "FULL after {} {} {} {}",
        shape(&full),
        shape(&snapshot),
        shape(&Buffer::g_Bytes(b)),
        hex(save.bytes())
    );

    let b = ring(8);
    put(&b, raw(b"01234567"));
    let full = Buffer::g_Bytes(b.clone());
    put(&b, raw(b"ab"));
    put(&b, full.clone());
    println!(
        "ALIAS both-copies {} {}",
        shape(&full),
        shape(&Buffer::g_Bytes(b))
    );
    let b = ring(8);
    put(&b, raw(b"01234567"));
    let full = Buffer::g_Bytes(b.clone());
    put(&b, raw(b"z"));
    put(&b, full.view(Some(3), Some(7), None));
    println!(
        "ALIAS left-shift {} {}",
        shape(&full),
        shape(&Buffer::g_Bytes(b))
    );
}
