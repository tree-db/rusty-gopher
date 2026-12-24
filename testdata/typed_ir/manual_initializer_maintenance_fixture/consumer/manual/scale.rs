use super::Result0;

// User-owned initializer, retained even if an automatic candidate is promoted.
pub(super) fn invoke() -> Result0 {
    let x = 7u32;
    x.wrapping_mul(3).wrapping_add(2)
}
