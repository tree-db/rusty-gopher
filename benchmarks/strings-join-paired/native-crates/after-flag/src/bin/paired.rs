use go2rust_output::{go_ptr::Ptr, go_slice::Slice, go_string::Str, p_63bebd299e1ec72b as q};
use q::_g_slice_466c6167_537472696e67 as flag_string;

struct Record(Slice<Str>, Ptr<q::g_Flag>);
const APP: &str = "flag";

fn record(input: Slice<Str>, _: Str) -> Record {
    let flag = Ptr::new(input.clone());
    Record(input, flag)
}

#[inline(never)]
fn operation(r: &Record) -> Str {
    flag_string(r.1.clone())
}

fn classify(r: &Record) -> &'static str {
    let (_, err) = q::g_Join(r.0.clone());
    if err.is_some() { "fallback" } else { "quoted" }
}

use std::{env, fmt::Write as _, fs, hint::black_box, time::Instant};

#[cfg(feature = "count-alloc")]
mod counter {
    use std::{
        alloc::{GlobalAlloc, Layout, System},
        sync::atomic::{AtomicU64, Ordering::Relaxed},
    };

    struct Observer;
    static N: AtomicU64 = AtomicU64::new(0);
    static BYTES: AtomicU64 = AtomicU64::new(0);
    #[global_allocator]
    static ALLOC: Observer = Observer;

    fn add(n: usize) {
        N.fetch_add(1, Relaxed);
        BYTES.fetch_add(n as u64, Relaxed);
    }

    // The wrapper observes requests and forwards unchanged to Rust's System allocator.
    unsafe impl GlobalAlloc for Observer {
        unsafe fn alloc(&self, l: Layout) -> *mut u8 {
            add(l.size());
            unsafe { System.alloc(l) }
        }
        unsafe fn alloc_zeroed(&self, l: Layout) -> *mut u8 {
            add(l.size());
            unsafe { System.alloc_zeroed(l) }
        }
        unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
            add(n);
            unsafe { System.realloc(p, l, n) }
        }
        unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
            unsafe { System.dealloc(p, l) }
        }
    }

    pub fn read() -> (u64, u64) {
        (N.load(Relaxed), BYTES.load(Relaxed))
    }
}

fn viewed(encoded: &str) -> Str {
    assert_eq!(encoded.len() % 2, 0);
    let mut b = Vec::with_capacity(2 + encoded.len() / 2);
    b.push(b'^');
    b.extend((0..encoded.len()).step_by(2).map(|i| u8::from_str_radix(&encoded[i..i + 2], 16).unwrap()));
    b.push(b'$');
    Str::new(&b).view(Some(1), Some(b.len() - 1))
}

fn load(path: &str) -> Vec<Record> {
    fs::read_to_string(path).unwrap().lines().map(|line| {
        let cols: Vec<&str> = line.split('\t').collect();
        let sep = viewed(cols[1]);
        let input = match cols[0] {
            "nil" => {
                assert_eq!(cols.len(), 5);
                Slice::default()
            }
            "slice" => {
                let raw = Slice::literal(cols[5..].iter().map(|x| viewed(x)).collect());
                let idx = |i: usize| Some(cols[i].parse::<usize>().unwrap());
                raw.view(idx(2), idx(3), idx(4))
            }
            _ => panic!("bad input shape"),
        };
        record(input, sep)
    }).collect()
}

#[inline(never)]
fn repeat(records: &[Record], calls: usize, run: fn(&Record) -> Str) -> u64 {
    let mut sum = 0u64;
    let mut sink = None;
    for j in 0..calls {
        let out = run(&records[j % records.len()]);
        let b = out.bytes();
        sum += b.len() as u64;
        if !b.is_empty() {
            sum += (b[0] as u64) + (b[b.len() / 2] as u64) + (b[b.len() - 1] as u64);
        }
        sink = Some(out);
    }
    black_box(sink);
    black_box(sum)
}

#[cfg(feature = "count-alloc")]
fn controls() {
    const N: usize = 128;
    let s = Str::new(b"^held$").view(Some(1), Some(5));
    for _ in 0..N {
        black_box(s.clone());
        black_box(vec![9u8; 13]);
    }
    let a = counter::read();
    for _ in 0..N {
        black_box(s.clone());
    }
    let b = counter::read();
    for _ in 0..N {
        black_box(vec![9u8; 13]);
    }
    let c = counter::read();
    println!("{} {} {} {}", b.0 - a.0, b.1 - a.1, c.0 - b.0, c.1 - b.1);
}

fn main() {
    let args: Vec<String> = env::args().collect();
    assert_eq!(args[1], APP);
    let records = load(&args[2]);
    let mode = args[3].as_str();
    if mode == "check" && !cfg!(feature = "count-alloc") {
        for r in &records {
            let out = operation(r);
            let mut line = format!("{}\t", classify(r));
            for b in out.bytes() {
                write!(&mut line, "{b:02x}").unwrap();
            }
            println!("{line}");
        }
        return;
    }
    #[cfg(feature = "count-alloc")]
    if mode == "alloc-control" {
        return controls();
    }
    let calls = args[4].parse::<usize>().unwrap();
    assert!(calls > 0 && !records.is_empty());
    let run = black_box(operation as fn(&Record) -> Str);
    repeat(&records, std::cmp::max(32, records.len()), run);
    match mode {
        #[cfg(feature = "count-alloc")]
        "alloc" => {
            let before = counter::read();
            let checksum = repeat(&records, calls, run);
            let after = counter::read();
            println!("{} {} {checksum}", after.0 - before.0, after.1 - before.1);
        }
        #[cfg(not(feature = "count-alloc"))]
        "time" => {
            let start = Instant::now();
            let checksum = repeat(&records, calls, run);
            let ns = start.elapsed().as_nanos();
            println!("{ns} {checksum}");
        }
        _ => panic!("driver mode does not match binary"),
    }
}
