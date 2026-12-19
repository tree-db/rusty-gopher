#[cfg(feature="count-alloc")]
mod counter{
 use std::alloc::{GlobalAlloc,Layout,System};use std::sync::atomic::{AtomicU64,Ordering::Relaxed};
 struct Count;static N:AtomicU64=AtomicU64::new(0);#[global_allocator]static A:Count=Count;
 unsafe impl GlobalAlloc for Count{
   unsafe fn alloc(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.alloc(l)}}
   unsafe fn alloc_zeroed(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.alloc_zeroed(l)}}
   unsafe fn realloc(&self,p:*mut u8,l:Layout,n:usize)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.realloc(p,l,n)}}
   unsafe fn dealloc(&self,p:*mut u8,l:Layout){unsafe{System.dealloc(p,l)}}
 }
 pub fn events()->u64{N.load(Relaxed)}
}
#[cfg(feature="count-alloc")] use counter::events;
#[cfg(not(feature="count-alloc"))] fn events()->u64{0}
use go2rust_output::{p_885e3c9059401e31 as m, go_slice::Slice};
use std::{env, hint::black_box, time::Instant};

fn main() {
    let args: Vec<_> = env::args().collect();
    let name = args[1].as_str();
    let calls: usize = args[2].parse().unwrap();
    assert!(calls > 0, "invalid call count");
    let (size, heavy) = match name {
        "nil" | "empty" => (0, false),
        "tiny-4" => (4, false),
        "light-64" => (64, false),
        "heavy-64" => (64, true),
        "light-1024" => (1024, false),
        "heavy-1024" => (1024, true),
        "light-8192" => (8192, false),
        "heavy-8192" => (8192, true),
        _ => panic!("unknown workload"),
    };
    let input: Vec<Slice<u8>> = (0usize..64)
        .map(|j| {
            if name == "nil" {
                return Slice::default();
            }
            let off = 1 + (j & 3);
            let end = off + size;
            let mut raw = vec![0u8; end + 2];
            for i in 0..size {
                if (heavy && (i + 3*j) % 4 != 0) || (!heavy && (i + 17*j) % 257 == 0) {
                    continue;
                }
                raw[off+i] = ((i*17 + 53*j) % 255 + 1) as u8;
            }
            Slice::literal(raw).view(Some(off), Some(end), Some(end))
        })
        .collect();
    let begin = events();
    let start = Instant::now();
    let mut sum = 0u64;
    for i in 0..calls {
        let (n, err) = m::g_EncodedLen(black_box(input[i & 63].clone()));
        assert!(err.is_none(), "unexpected encoded length error");
        sum = sum.wrapping_add(n as u64);
    }
    let ns = start.elapsed().as_nanos();
    let count = events() - begin;
    let amount = if cfg!(feature = "count-alloc") { count as u128 } else { ns };
    println!("{} {}", amount, black_box(sum));
}
