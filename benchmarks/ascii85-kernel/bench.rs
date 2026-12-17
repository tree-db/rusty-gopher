use go2rust_output::{go_slice::Slice, PACKAGE as a};
use std::fmt::Write;
use std::hint::black_box;
use std::io::{self, BufRead, Write as _};
use std::time::Instant;

#[cfg(feature = "alloc")]
mod tracking {
    use std::alloc::{GlobalAlloc, Layout, System};
    use std::sync::atomic::{AtomicU64, Ordering::Relaxed};
    static CALLS: AtomicU64 = AtomicU64::new(0);
    static BYTES: AtomicU64 = AtomicU64::new(0);
    struct Measure;
    #[global_allocator]
    static GLOBAL: Measure = Measure;
    unsafe impl GlobalAlloc for Measure {
        unsafe fn alloc(&self, l: Layout) -> *mut u8 {
            CALLS.fetch_add(1, Relaxed);
            BYTES.fetch_add(l.size() as u64, Relaxed);
            unsafe { System.alloc(l) }
        }
        unsafe fn alloc_zeroed(&self, l: Layout) -> *mut u8 {
            CALLS.fetch_add(1, Relaxed);
            BYTES.fetch_add(l.size() as u64, Relaxed);
            unsafe { System.alloc_zeroed(l) }
        }
        unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
            unsafe { System.dealloc(p, l) }
        }
        unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
            CALLS.fetch_add(1, Relaxed);
            BYTES.fetch_add(n as u64, Relaxed);
            unsafe { System.realloc(p, l, n) }
        }
    }
    pub fn state() -> (u64, u64) {
        (CALLS.load(Relaxed), BYTES.load(Relaxed))
    }
}
#[cfg(not(feature = "alloc"))]
mod tracking {
    pub fn state() -> (u64, u64) {
        (0, 0)
    }
}

fn data(kind: &str, n: usize) -> Vec<u8> {
    let mut x = 0x191e17a4b63c495fu64;
    let mut b = vec![0; n];
    if kind != "zero" {
        for v in &mut b {
            x ^= x << 13;
            x ^= x >> 7;
            x ^= x << 17;
            *v = x as u8;
        }
    }
    b
}

fn hash(b: &[u8]) -> u64 {
    b.iter().fold(14695981039346656037, |h, &x| {
        (h ^ u64::from(x)).wrapping_mul(1099511628211)
    })
}

fn bench(op: &str, pattern: &str, size: usize, reps: usize) {
    let payload = Slice::literal(data(pattern, size));
    let encoded = Slice::make(a::g_MaxEncodedLen(size as i64) as usize, None);
    let en = a::g_Encode(encoded.clone(), payload.clone());
    let encoded = encoded.view(None, Some(en as usize), None);
    let want = if op == "decode" { &payload } else { &encoded };
    let seen = if op == "decode" { &encoded } else { &payload };
    let dst = Slice::make(want.len() as usize + 16, None);
    let f = || {
        if op == "decode" {
            let (n, used, e) = a::g_Decode(dst.clone(), encoded.clone(), true);
            assert!(n == size as i64 && used == en && e.is_none());
            n
        } else {
            a::g_Encode(dst.clone(), payload.clone())
        }
    };
    let mut n = 0;
    for _ in 0..2.max(reps / 4) {
        n = f();
    }
    assert_eq!(n, want.len());
    assert_eq!(
        hash(&dst.view(None, Some(n as usize), None).to_vec()),
        hash(&want.to_vec())
    );
    let before = tracking::state();
    let start = Instant::now();
    for _ in 0..reps {
        n = f();
        black_box(&dst);
    }
    let ns = start.elapsed().as_nanos();
    let after = tracking::state();
    let digest = hash(&dst.view(None, Some(n as usize), None).to_vec());
    assert_eq!(n, want.len());
    assert_eq!(digest, hash(&want.to_vec()));
    println!(
        "{op},{pattern},{size},{reps},{ns},{n},{digest:016x},{:016x},{},{}",
        hash(&seen.to_vec()),
        after.0 - before.0,
        after.1 - before.1
    );
}

fn decode_hex(s: &str) -> Vec<u8> {
    assert_eq!(s.len() % 2, 0);
    (0..s.len())
        .step_by(2)
        .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
        .collect()
}

fn hex(b: &[u8]) -> String {
    let mut s = String::new();
    for v in b {
        write!(&mut s, "{v:02x}").unwrap();
    }
    s
}

fn replay() {
    std::panic::set_hook(Box::new(|_| {}));
    let mut out = io::BufWriter::new(io::stdout().lock());
    for row in io::stdin().lock().lines() {
        let row = row.unwrap();
        let f: Vec<_> = row.split_ascii_whitespace().collect();
        let pos = |i: usize| f[i].parse::<usize>().unwrap();
        let buf = Slice::literal(decode_hex(f[1]));
        let src = if f[2] == "shared" {
            buf.clone()
        } else {
            Slice::literal(decode_hex(f[2]))
        };
        let src = src.view(Some(pos(3)), Some(pos(4)), None);
        let dst = buf.view(Some(pos(5)), Some(pos(6)), None);
        let got = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            if f[0] == "E" {
                a::g_Encode(dst, src).to_string()
            } else {
                let (n, used, e) = a::g_Decode(dst, src, f[7] == "1");
                match &e {
                    None => format!("{n}/{used}/-"),
                    Some(ref e) => format!(
                        "{n}/{used}/{}/{}",
                        e.int_payload().unwrap().1,
                        hex(e.text().bytes())
                    ),
                }
            }
        }))
        .unwrap_or_else(|payload| {
            let reason = payload
                .downcast_ref::<String>()
                .map(String::as_str)
                .or_else(|| payload.downcast_ref::<&str>().copied())
                .unwrap_or_default();
            assert!(
                reason.contains("bound") || reason.contains("index"),
                "{reason}"
            );
            "panic".into()
        });
        writeln!(out, "{got};{}", hex(&buf.to_vec())).unwrap();
    }
}

fn main() {
    let f: Vec<_> = std::env::args().skip(1).collect();
    if f[0] == "replay" {
        replay();
    } else {
        bench(&f[0], &f[1], f[2].parse().unwrap(), f[3].parse().unwrap());
    }
}
