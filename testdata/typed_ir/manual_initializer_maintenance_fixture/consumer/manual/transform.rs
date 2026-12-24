use super::{Arg0, Result0};

// A separate manual body must remain selected when the initializer is considered.
pub(super) fn invoke(value: Arg0) -> Result0 {
    value.wrapping_mul(2).wrapping_add(1)
}
