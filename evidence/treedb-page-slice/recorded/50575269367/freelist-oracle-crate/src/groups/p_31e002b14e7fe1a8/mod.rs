#[path="../../ported/engine/page/freelist.rs"] mod f_040a183ab1632298;
pub use f_040a183ab1632298::{g_ErrFreelistFull,g_ErrFreelistEmpty,g_FreelistPageBody,g_MaxFreeIDs,g_DecodeFreelistBody};
#[cfg(test)] #[path="../../ported/engine/page/freelist_port_test.rs"] mod f_8776d649f621ecc9;
