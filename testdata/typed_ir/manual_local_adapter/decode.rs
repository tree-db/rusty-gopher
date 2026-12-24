use super::{Arg0, Result0};

pub(super) fn invoke(input: Arg0<'_>) -> Result0 {
    let tag = u16::from(input.get(0)) | (u16::from(input.get(1)) << 8);
    let value = u32::from(input.get(2))
        | (u32::from(input.get(3)) << 8)
        | (u32::from(input.get(4)) << 16)
        | (u32::from(input.get(5)) << 24);
    Result0 { f_0_g_tag: tag, f_1_g_value: value }
}
