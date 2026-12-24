use super::{Arg0, Result0};

pub(super) fn invoke(data: Arg0<'_>) -> Result0 {
    Result0 {
        f_0_g_Word: u16::from_le_bytes([data.get(0), data.get(1)]),
        f_1_g_Kind: data.get(2),
    }
}
