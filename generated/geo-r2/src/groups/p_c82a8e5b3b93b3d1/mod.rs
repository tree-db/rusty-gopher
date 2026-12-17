#[path="../../ported/r2/doc.rs"] mod f_9e106e158c8de276;
#[path="../../ported/r2/rect.rs"] mod f_c91b4e9b6c7f53f5;
pub use f_c91b4e9b6c7f53f5::{g_Point,g_Rect,g_RectFromPoints,g_RectFromCenterSize,g_EmptyRect};
#[cfg(test)] #[path="../../ported/r2/rect_test.rs"] mod f_aa39c02b8bcc2a02;
#[cfg(test)] pub use f_aa39c02b8bcc2a02::{g_float64Eq,g_pointsApproxEqual};
#[cfg(test)] pub(crate) use f_aa39c02b8bcc2a02::{g_sw,g_se,g_ne,g_nw,g_empty,g_rect,g_rectMid,g_rectSW,g_rectNE};
