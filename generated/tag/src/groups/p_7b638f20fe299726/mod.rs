#[path = "../../ported/internal/tag/tag.rs"]
mod f_fed5469fb1d199b7;
pub use f_fed5469fb1d199b7::{
    _g_scalar_496e646578_456c656d, _g_scalar_496e646578_496e646578, _g_scalar_496e646578_4e657874,
    g_Compare, g_FixCase, g_Index, g_cmp,
};
#[cfg(test)]
#[path = "../../ported/internal/tag/tag_test.rs"]
mod f_cd0a04f00e716b0c;
#[cfg(test)]
pub use f_cd0a04f00e716b0c::{g_strdata, g_testCases};
