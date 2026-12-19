
pub(crate) fn write_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    // Same writable-stdio scope as the other native fmt adapters.
    let mut dst = std::io::stdout().lock();
    let _ = dst.write_all(bytes);
    let _ = dst.flush();
}

use std::cell::RefCell;
use std::fs::File;
use std::io::Read as _;

thread_local! {
    // Only the closed ordinary main may access the sampler. Use
    // existing Linux entropy, never a fixed seed or a clock as entropy.
    static ENTROPY: RefCell<Option<File>> = const { RefCell::new(None) };
}

pub(crate) fn global_word() -> u64 {
    ENTROPY.with(|slot| {
        let mut slot = slot.borrow_mut();
        let fd = slot.get_or_insert_with(|| File::open("/dev/urandom").expect("Linux OS entropy unavailable"));
        let mut raw = [0u8; 8];
        fd.read_exact(&mut raw).expect("Linux OS entropy read failed");
        u64::from_ne_bytes(raw)
    })
}

pub(crate) fn global_intn(n: i64) -> i64 {
    debug_assert!(n > 0);
    let n = n as u64;
    if n.is_power_of_two() {
        return (global_word() & (n - 1)) as i64;
    }
    // Accept complete groups of n values; do not reduce the biased tail.
    let threshold = n.wrapping_neg() % n;
    loop {
        let word = global_word();
        if word >= threshold {
            return (word % n) as i64;
        }
    }
}

pub(crate) fn word_float(word: u64) -> f64 {
    ((word & ((1u64 << 53) - 1)) as f64) / ((1u64 << 53) as f64)
}
