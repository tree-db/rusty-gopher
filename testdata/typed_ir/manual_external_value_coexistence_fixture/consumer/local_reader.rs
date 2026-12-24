use super::{Arg0, Result0};

pub(super) fn invoke(data: Arg0<'_>) -> Result0 {
    Result0 {
        f_0_g_Number: u32::from_le_bytes([data.get(0), data.get(1), data.get(2), data.get(3)]),
        f_1_g_Tag: data.get(4),
    }
}
