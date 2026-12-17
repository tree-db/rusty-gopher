use go2rust_output::{go_slice::Slice, p_162fe48a1ae7ee36::g_IndentBytes};
use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering::Relaxed};

struct Count;
static CALLS: AtomicUsize = AtomicUsize::new(0);
#[global_allocator]
static ALLOCATOR: Count = Count;

// Only the counters are added. The original layout and pointer are
// forwarded to System, which is also responsible for every deallocation.
unsafe impl GlobalAlloc for Count {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        CALLS.fetch_add(1, Relaxed);
        unsafe { System.alloc(layout) }
    }
    unsafe fn alloc_zeroed(&self, layout: Layout) -> *mut u8 {
        CALLS.fetch_add(1, Relaxed);
        unsafe { System.alloc_zeroed(layout) }
    }
    unsafe fn dealloc(&self, p: *mut u8, layout: Layout) {
        unsafe { System.dealloc(p, layout) }
    }
    unsafe fn realloc(&self, p: *mut u8, layout: Layout, size: usize) -> *mut u8 {
        CALLS.fetch_add(1, Relaxed);
        unsafe { System.realloc(p, layout, size) }
    }
}

fn main() {
    let input = Slice::literal(b"abcdefghijklmno\n".repeat(256));
    let prefix = Slice::literal(b"> ".to_vec());
    let want = b"> abcdefghijklmno\n".repeat(256);
    let call = || g_IndentBytes(input.clone(), prefix.clone());
    std::hint::black_box(call());
    for _ in 0..3 {
        let mut sink = call();
        let before = CALLS.load(Relaxed);
        for _ in 0..200 {
            sink = std::hint::black_box(call());
        }
        let calls = CALLS.load(Relaxed) - before;
        assert_eq!(sink.len() as usize, want.len());
        let sum: u64 = want
            .iter()
            .enumerate()
            .map(|(i, &expected)| {
                let byte = sink.get(i);
                assert_eq!(byte, expected);
                u64::from(byte)
            })
            .sum();
        println!("{:.2} {} {}", calls as f64 / 200.0, sink.len(), sum);
    }
}
