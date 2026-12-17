// Bench driver only. It calls exactly the emitted APIs for each package.
#[cfg(feature = "saferio")]
use go2rust_output::go_io::new_bytes_reader;
use go2rust_output::{go_slice::Slice, PACKAGE as p};
use std::hint::black_box;
use std::time::Instant;

const SALT: u64 = 0x9e3779b97f4a7c15;
const LARGE: usize = (24 << 20) + 4096;
const PAGE: usize = 4096;
const PAGES: usize = 8192;
const BLOCK: usize = 64 << 10;
const BLOCKS: usize = 384;
const IMAGE: usize = 32 << 20;

#[cfg(feature = "count_alloc")]
mod profiling {
    use std::alloc::{GlobalAlloc, Layout, System};
    use std::sync::atomic::{AtomicU64, Ordering::Relaxed};
    static CALLS: AtomicU64 = AtomicU64::new(0);
    static BYTES: AtomicU64 = AtomicU64::new(0);
    struct Measured;
    #[global_allocator]
    static ALLOC: Measured = Measured;
    unsafe impl GlobalAlloc for Measured {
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

#[cfg(not(feature = "count_alloc"))]
mod profiling {
    pub fn state() -> (u64, u64) {
        (0, 0)
    }
}

struct Result {
    ticks: u64,
    n: u64,
    last: Slice<u8>,
}

fn hash(b: &[u8]) -> u64 {
    b.iter().fold(14695981039346656037, |h, &v| {
        (h ^ u64::from(v)).wrapping_mul(1099511628211)
    })
}

fn image(n: usize) -> Vec<u8> {
    (0..n)
        .map(|i| (i ^ (i >> 4) ^ (i >> 9) ^ (i >> 13) ^ (i >> 20)) as u8)
        .collect()
}

#[cfg(feature = "saferio")]
fn read_at(data: Slice<u8>, n: usize, huge: bool, count: usize) -> Result {
    let r = new_bytes_reader(data).as_reader_at();
    let mut sum = 0u64;
    let mut last = Slice::default();
    for i in 0..count {
        let off = if huge {
            (i & 7) * (1 << 20)
        } else {
            ((i * 2654435761) & (PAGES - 1)) * PAGE
        };
        let (b, e) = p::g_ReadDataAt(r.clone(), n as u64, off as i64);
        assert!(e.is_none() && b.len() as usize == n && !b.is_nil());
        sum = sum.wrapping_add(u64::from(b.get(17)));
        last = b;
        black_box(&last);
    }
    Result {
        ticks: sum,
        n: (n * count) as u64,
        last,
    }
}

#[cfg(feature = "slicereader")]
fn read_blocks(data: Slice<u8>, count: usize) -> Result {
    use p::g_Reader as R;
    let r = p::g_NewReader(data, true);
    let b = Slice::make(BLOCK, None);
    let mut sum = 0u64;
    for i in 0..count {
        if i % BLOCKS == 0 {
            let (p, e) = R::g_Seek(r.clone(), 0, 0);
            assert!(e.is_none() && p == 0);
        }
        let (n, e) = R::g_Read(r.clone(), b.clone());
        assert!(e.is_none() && n == b.len());
        sum = sum.wrapping_add(u64::from(b.get(17)));
    }
    Result {
        ticks: sum.wrapping_add(R::g_Offset(r) as u64),
        n: (BLOCK * count) as u64,
        last: b,
    }
}

#[cfg(feature = "slicereader")]
fn uleb(data: &mut Vec<u8>, mut word: u64) {
    while word >= 128 {
        data.push(word as u8 | 0x80);
        word >>= 7;
    }
    data.push(word as u8);
}

#[cfg(feature = "slicereader")]
fn record_data(count: usize) -> Vec<u8> {
    let mut data = Vec::with_capacity(53 * count);
    for i in 0..count {
        let w = (i as u64 + 1).wrapping_mul(SALT);
        let a = (w >> 15) as u32;
        let b = w ^ (w >> 33);
        data.extend(a.to_le_bytes());
        data.extend(b.to_le_bytes());
        uleb(&mut data, w & 0xffffff);
        let l = ((w >> 48) & 31) as usize + 4;
        uleb(&mut data, l as u64);
        for j in 0..l {
            data.push((w >> (j % 8 * 8)) as u8 ^ (j * 29) as u8);
        }
    }
    data
}

#[cfg(feature = "slicereader")]
fn read_records(data: Slice<u8>, count: usize) -> Result {
    use p::g_Reader as R;
    let r = p::g_NewReader(data, true);
    let mut sum = 0u64;
    for _ in 0..count {
        let a = R::g_ReadUint32(r.clone());
        let b = R::g_ReadUint64(r.clone());
        let c = R::g_ReadULEB128(r.clone());
        let l = R::g_ReadULEB128(r.clone());
        let s = R::g_ReadString(r.clone(), l as i64);
        assert!(s.len() >= 4 && s.len() as u64 == l);
        sum = sum.wrapping_add(
            u64::from(a) ^ b ^ (c << 8) ^ u64::from(s.get(0)) ^ u64::from(s.get(s.len() - 1)) ^ l,
        );
    }
    let n = R::g_Offset(r) as u64;
    Result {
        ticks: sum.wrapping_add(n),
        n,
        last: Slice::default(),
    }
}

fn main() {
    let mut args = std::env::args().skip(1);
    let workload = args.next().unwrap();
    let count: usize = args.next().unwrap().parse().unwrap();
    assert!(count > 0);
    let input = match workload.as_str() {
        #[cfg(feature = "saferio")]
        "extent" | "page" => image(IMAGE),
        #[cfg(feature = "slicereader")]
        "bulk" => image(BLOCK * BLOCKS),
        #[cfg(feature = "slicereader")]
        "records" => record_data(count),
        _ => panic!("unknown workload"),
    };
    let setup_hash = hash(&input);
    let input = Slice::literal(input);
    let run = |count| match workload.as_str() {
        #[cfg(feature = "saferio")]
        "extent" => read_at(input.clone(), LARGE, true, count),
        #[cfg(feature = "saferio")]
        "page" => read_at(input.clone(), PAGE, false, count),
        #[cfg(feature = "slicereader")]
        "bulk" => read_blocks(input.clone(), count),
        #[cfg(feature = "slicereader")]
        "records" => read_records(input.clone(), count),
        _ => panic!("unknown workload"),
    };
    let warm = run(1.max(count / 4));
    assert_ne!(warm.n, 0);
    drop(warm);
    let before = profiling::state();
    let start = Instant::now();
    let r = run(count);
    let ns = start.elapsed().as_nanos();
    let after = profiling::state();
    let digest = hash(&r.last.to_vec());
    println!(
        "{workload},{count},{ns},{},{:016x},{digest:016x},{setup_hash:016x},{},{},0",
        r.n,
        r.ticks,
        after.0 - before.0,
        after.1 - before.1
    );
}
