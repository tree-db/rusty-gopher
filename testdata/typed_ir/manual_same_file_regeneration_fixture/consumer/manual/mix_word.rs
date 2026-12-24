use super::{Arg0, Result0};

// Second independent user-maintained implementation.
pub(super) fn invoke(value: Arg0) -> Result0 {
    value.wrapping_mul(3).wrapping_add(7)
}
