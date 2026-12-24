use super::Result0;

// User-owned initializer producing the value at the original Go startup row.
pub(super) fn invoke() -> Result0 {
    let x = 4u32;
    x.wrapping_add(5)
}
