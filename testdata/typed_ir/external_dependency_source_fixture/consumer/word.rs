use super::{Arg0, Result0};

pub(super) fn invoke(input: Arg0<'_>) -> Result0 {
    u32::from(input.get(0))
        | (u32::from(input.get(1)) << 8)
        | (u32::from(input.get(2)) << 16)
        | (u32::from(input.get(3)) << 24)
}
