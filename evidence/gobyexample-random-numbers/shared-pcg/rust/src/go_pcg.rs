
use std::cell::Cell;

pub(crate) struct Pcg(Cell<u128>);
impl Pcg {
    pub(crate) fn new(high: u64, low: u64) -> Self {
        Self(Cell::new(((high as u128) << 64) | low as u128))
    }
    pub(crate) fn uint64(&self) -> u64 {
        let state = self.0.get()
            .wrapping_mul((2549297995355413924u128 << 64) | 4865540595714422341u128)
            .wrapping_add((6364136223846793005u128 << 64) | 1442695040888963407u128);
        self.0.set(state);
        let lo = state as u64;
        let mut hi = (state >> 64) as u64;
        hi ^= hi >> 32;
        hi = hi.wrapping_mul(0xda942042e4dd58b5);
        hi ^= hi >> 48;
        hi.wrapping_mul(lo | 1)
    }
    pub(crate) fn int_n(&self, n: i64) -> i64 {
        assert!(n > 0, "invalid argument to IntN");
        let n = n as u64;
        if n.is_power_of_two() { return (self.uint64() & (n - 1)) as i64; }
        let mut p = self.uint64() as u128 * n as u128;
        if (p as u64) < n {
            let cutoff = n.wrapping_neg() % n;
            while (p as u64) < cutoff { p = self.uint64() as u128 * n as u128; }
        }
        (p >> 64) as i64
    }
}
