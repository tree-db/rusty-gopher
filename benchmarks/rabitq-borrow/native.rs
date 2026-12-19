use go2rust_output::{go_error::GoError, go_ptr::Ptr, go_slice::Slice, p_60e02512510b3672 as rq};
use std::{hint::black_box, time::Instant};

#[cfg(rabitq_alloc)]
mod counter {
    use std::alloc::{GlobalAlloc, Layout, System};
    use std::sync::atomic::{AtomicBool, AtomicU64, Ordering::Relaxed};
    struct Meter;
    #[global_allocator]
    static METER: Meter = Meter;
    static ON: AtomicBool = AtomicBool::new(false);
    static CALLS: AtomicU64 = AtomicU64::new(0);
    static BYTES: AtomicU64 = AtomicU64::new(0);
    fn record(p: *mut u8, n: usize) {
        if !p.is_null() && ON.load(Relaxed) {
            CALLS.fetch_add(1, Relaxed);
            BYTES.fetch_add(n as u64, Relaxed);
        }
    }
    // This diagnostic only counts successful requested alloc/realloc bytes;
    // allocator implementation, lifetimes, and measured timing arm stay unchanged.
    unsafe impl GlobalAlloc for Meter {
        unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
            let p = unsafe { System.alloc(layout) };
            record(p, layout.size());
            p
        }
        unsafe fn alloc_zeroed(&self, layout: Layout) -> *mut u8 {
            let p = unsafe { System.alloc_zeroed(layout) };
            record(p, layout.size());
            p
        }
        unsafe fn realloc(&self, p: *mut u8, old: Layout, new_len: usize) -> *mut u8 {
            let p = unsafe { System.realloc(p, old, new_len) };
            record(p, new_len);
            p
        }
        unsafe fn dealloc(&self, p: *mut u8, layout: Layout) {
            unsafe { System.dealloc(p, layout) }
        }
    }
    pub fn start() {
        ON.store(true, Relaxed);
    }
    pub fn end() -> (u64,u64) {
        ON.store(false, Relaxed);
        (CALLS.load(Relaxed), BYTES.load(Relaxed))
    }
}

fn must(e: GoError) {
    assert!(e.is_none(), "generated RaBitQ returned an error");
}
fn hex(v: &[u8]) -> String {
    use std::fmt::Write;
    let mut r = String::with_capacity(v.len() * 2);
    for x in v { write!(&mut r, "{x:02x}").unwrap(); }
    r
}
fn main() {
    let argv: Vec<_> = std::env::args().collect();
    assert_eq!(argv.len(), 4, "usage: bench score128|score1536|chain16 rounds time|alloc");
    let n = argv[2].parse::<usize>().unwrap();
    assert!(n > 0);
    let alloc = argv[3] == "alloc";
    assert_eq!(argv[3], if cfg!(rabitq_alloc) { "alloc" } else { "time" });
    let mode = argv[1].as_str();
    let mut cfg = rq::g_DefaultConfig();
    let (d, v, q) = match mode {
        "score128" | "score1536" => {
            let d = if mode == "score1536" { 1536i64 } else { 128i64 };
            let v: Vec<_> = (0..d).map(|i| ((i%17)-8) as f32 / 17.0f32).collect();
            let q: Vec<_> = (0..d).map(|i| ((i%23)-11) as f32 / 23.0f32).collect();
            (d,v,q)
        }
        "chain16" => {
            cfg.g_Seed = 0x2449;
            (
                16,
                vec![0.30, -0.20, 0.70, 0.10, -0.55, 0.40, 0.05, -0.15, 0.33, -0.44, 0.12, 0.88, -0.25, 0.31, -0.05, 0.18],
                vec![-0.10, 0.35, 0.62, -0.41, 0.22, -0.09, 0.54, 0.13, -0.49, 0.27, 0.16, -0.31, 0.71, -0.06, 0.24, -0.19],
            )
        }
        _ => panic!("unknown case"),
    };
    let (p,e) = rq::g_NewPlan(d,cfg);
    must(e);
    let v = Slice::literal(v);
    let q = Slice::literal(q);
    let ws = Ptr::new(rq::g_Workspace::default());
    let dst = if mode == "chain16" { Slice::make(0, Some(rq::g_Plan::g_BytesPerCode(p.clone()) as usize)) } else { Slice::default() };
    let (mut enc,e) = rq::g_Plan::g_Encode(p.clone(),dst.clone(),v.clone(),ws.clone());
    must(e);
    let (mut query,e) = rq::g_Plan::g_EncodeQuery(p.clone(),q.clone(),ws.clone());
    must(e);
    let (one,e) = rq::g_Plan::g_ScoreEncoded(p.clone(),query.clone(),enc.clone());
    must(e);
    let mut acc = 0.0;
    #[cfg(rabitq_alloc)]
    counter::start();
    let t0 = Instant::now();
    if mode == "chain16" {
        for _ in 0..n {
            let (out,e) = rq::g_Plan::g_Encode(p.clone(),dst.clone(),v.clone(),ws.clone());
            must(e);
            enc = out;
            let (out,e) = rq::g_Plan::g_EncodeQuery(p.clone(),q.clone(),ws.clone());
            must(e);
            query = out;
            let (s,e) = rq::g_Plan::g_ScoreEncoded(p.clone(),query.clone(),enc.clone());
            must(e);
            acc += s;
        }
    } else {
        for _ in 0..n {
            let (s,e) = rq::g_Plan::g_ScoreEncoded(p.clone(),query.clone(),enc.clone());
            must(e);
            acc += s;
        }
    }
    let elapsed = t0.elapsed().as_nanos();
    #[cfg(rabitq_alloc)]
    let (allocs,bytes) = counter::end();
    #[cfg(not(rabitq_alloc))]
    let (allocs,bytes) = (0,0);
    black_box(acc);
    println!("{mode} {n} {} {} {:016x} {:016x} {:08x} {:08x} {} {} {elapsed} {allocs} {bytes}",
        rq::g_Plan::g_CodeDimensions(p), enc.g_CodeCount, one.to_bits(), acc.to_bits(),
        enc.g_QuantizedDotProductInv.to_bits(), query.g_WeightSum.to_bits(),
        hex(&enc.g_Code.to_vec()), hex(&query.g_SignBits.to_vec()));
    black_box(alloc);
}
