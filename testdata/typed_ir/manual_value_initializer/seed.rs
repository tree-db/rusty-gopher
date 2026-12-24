use super::Result0;

pub(super) fn invoke() -> Result0 {
    let a = 17u32;
    Result0 { f_0_g_tag: a, f_1_g_value: a * 3 }
}
