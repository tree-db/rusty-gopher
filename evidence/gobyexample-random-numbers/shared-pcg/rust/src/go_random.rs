
pub(crate) fn write_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    // Same writable-stdio scope as the other native fmt adapters.
    let mut dst = std::io::stdout().lock();
    let _ = dst.write_all(bytes);
    let _ = dst.flush();
}

pub(crate) fn word_float(word: u64) -> f64 {
    ((word & ((1u64 << 53) - 1)) as f64) / ((1u64 << 53) as f64)
}
