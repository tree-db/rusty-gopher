use super::{Arg0, Result0};

pub(super) fn invoke(data: Arg0<'_>) -> Result0 {
    let _ = data.get(15);
    Result0 {
        f_0_g_Offset: u64::from_le_bytes([
            data.get(0), data.get(1), data.get(2), data.get(3),
            data.get(4), data.get(5), data.get(6), data.get(7),
        ]),
        f_1_g_Length: u32::from_le_bytes([
            data.get(8), data.get(9), data.get(10), data.get(11),
        ]),
        f_2_g_FileID: u32::from_le_bytes([
            data.get(12), data.get(13), data.get(14), data.get(15),
        ]),
    }
}
