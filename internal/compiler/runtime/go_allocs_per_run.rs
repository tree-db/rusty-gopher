use std::alloc::{GlobalAlloc, Layout, System};
use std::cell::Cell;
use std::io::Write;
use std::sync::{Mutex, MutexGuard, PoisonError};

#[derive(Clone, Copy)]
struct Counts {
    allocations: u64,
    bytes: u64,
}

impl Counts {
    const ZERO: Self = Self {
        allocations: 0,
        bytes: 0,
    };
}

thread_local! {
    static ACTIVE_ROOT: Cell<bool> = const { Cell::new(false) };
    static COUNTS: Cell<Option<Counts>> = const { Cell::new(None) };
}

static ROOTS: Mutex<()> = Mutex::new(());

pub(crate) struct SerialRoot {
    _guard: MutexGuard<'static, ()>,
}

pub(crate) fn enter_root() -> SerialRoot {
    ACTIVE_ROOT.with(|active| assert!(!active.get(), "nested Go test root"));
    let guard = ROOTS.lock().unwrap_or_else(PoisonError::into_inner);
    ACTIVE_ROOT.with(|active| active.set(true));
    SerialRoot { _guard: guard }
}

impl Drop for SerialRoot {
    fn drop(&mut self) {
        ACTIVE_ROOT.with(|active| active.set(false));
    }
}

struct ObservedAllocator;

#[global_allocator]
static ALLOCATOR: ObservedAllocator = ObservedAllocator;

fn record(result: *mut u8, size: usize) -> *mut u8 {
    if !result.is_null() {
        // Constant, non-destructible TLS does not allocate during initialization.
        // A thread tearing down outside a callback need not have accessible TLS.
        let _ = COUNTS.try_with(|slot| {
            if let Some(mut counts) = slot.get() {
                counts.allocations = counts.allocations.wrapping_add(1);
                counts.bytes = counts.bytes.wrapping_add(size as u64);
                slot.set(Some(counts));
            }
        });
    }
    result
}

unsafe impl GlobalAlloc for ObservedAllocator {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        record(unsafe { System.alloc(layout) }, layout.size())
    }

    unsafe fn alloc_zeroed(&self, layout: Layout) -> *mut u8 {
        record(unsafe { System.alloc_zeroed(layout) }, layout.size())
    }

    unsafe fn realloc(&self, ptr: *mut u8, layout: Layout, size: usize) -> *mut u8 {
        record(unsafe { System.realloc(ptr, layout, size) }, size)
    }

    unsafe fn dealloc(&self, ptr: *mut u8, layout: Layout) {
        unsafe { System.dealloc(ptr, layout) }
    }
}

struct Observation {
    trace: bool,
    warm_end: Option<Counts>,
    entered: u64,
    completed: u64,
    average: Option<u64>,
}

impl Drop for Observation {
    fn drop(&mut self) {
        let end = COUNTS.with(|slot| slot.take().expect("missing allocation observation"));
        if self.trace {
            let start = self.warm_end.unwrap_or(Counts::ZERO);
            let _ = writeln!(
                std::io::stderr().lock(),
                "GO2RUST_ALLOCS warm_complete={} measured_entered={} measured_completed={} \
                 allocation_start={} allocation_end={} byte_start={} byte_end={} average={:?}",
                self.warm_end.is_some(),
                self.entered,
                self.completed,
                start.allocations,
                end.allocations,
                start.bytes,
                end.bytes,
                self.average,
            );
        }
    }
}

// Both the root and callback execute on the same thread. Count real system
// allocations from that thread only. Unrelated libtest and Rust runtime
// allocations are outside the observed interval. This scope has no compiled
// Go worker pool and provides no runtime.GOMAXPROCS adapter.
pub(crate) fn observe(runs: i64, mut callback: impl FnMut()) -> f64 {
    assert!(
        ACTIVE_ROOT.with(Cell::get),
        "allocation observation requires a serial Go test root"
    );
    let trace = std::env::var_os("GO2RUST_ALLOCS_RECEIPT").is_some();
    COUNTS.with(|slot| {
        assert!(slot.get().is_none(), "nested allocation observation");
        slot.set(Some(Counts::ZERO));
    });
    let mut observation = Observation {
        trace,
        warm_end: None,
        entered: 0,
        completed: 0,
        average: None,
    };
    callback();
    let warm_end = COUNTS.with(|slot| slot.get().unwrap());
    observation.warm_end = Some(warm_end);
    for _ in 0..runs {
        observation.entered += 1;
        callback();
        observation.completed += 1;
    }
    let end = COUNTS.with(|slot| slot.get().unwrap());
    assert_ne!(runs, 0, "runtime error: integer divide by zero");
    let average = end.allocations.wrapping_sub(warm_end.allocations) / runs as u64;
    observation.average = Some(average);
    average as f64
}

// Serial processor settings.
//
// The admitted Go graph has no concurrent Go worker work. The actual
// launch setting is process-wide and only accessible under the same
// serial test guard that excludes other Go roots from the callback.
use std::sync::atomic::{AtomicI32, Ordering};
use std::sync::OnceLock;

static WORKER_LIMIT: OnceLock<AtomicI32> = OnceLock::new();

pub(crate) fn enter_worker_root() -> SerialRoot {
    let root = enter_root();
    WORKER_LIMIT.get_or_init(|| {
        let initial = std::env::var("GOMAXPROCS")
            .ok()
            .and_then(|value| value.parse::<i32>().ok())
            .filter(|value| *value > 0)
            .expect("serial Go test requires an explicit positive GOMAXPROCS");
        AtomicI32::new(initial)
    });
    root
}

pub(crate) fn worker_limit() -> i64 {
    assert!(
        ACTIVE_ROOT.with(Cell::get),
        "processor query requires a serial Go test root"
    );
    i64::from(WORKER_LIMIT.get().unwrap().load(Ordering::Relaxed))
}

struct WorkerScope {
    previous: i32,
}

impl Drop for WorkerScope {
    fn drop(&mut self) {
        WORKER_LIMIT.get().unwrap().store(self.previous, Ordering::Relaxed);
        if std::env::var_os("GO2RUST_ALLOCS_RECEIPT").is_some() {
            let _ = writeln!(
                std::io::stderr().lock(),
                "GO2RUST_ALLOCS_WORKERS previous={} restored={}",
                self.previous,
                WORKER_LIMIT.get().unwrap().load(Ordering::Relaxed),
            );
        }
    }
}

pub(crate) fn observe_workers(runs: i64, callback: impl FnMut()) -> f64 {
    assert!(
        ACTIVE_ROOT.with(Cell::get),
        "processor scope requires a serial Go test root"
    );
    let _worker_scope = WorkerScope {
        previous: WORKER_LIMIT.get().unwrap().swap(1, Ordering::Relaxed),
    };
    observe(runs, callback)
}
