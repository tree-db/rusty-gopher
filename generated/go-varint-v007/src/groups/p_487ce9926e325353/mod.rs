#[path="../../ported/varint.rs"] mod f_6dff75d3e688f83e;
pub use f_6dff75d3e688f83e::{g_ErrOverflow,g_ErrUnderflow,g_ErrNotMinimal,g_MaxLenUvarint63,g_MaxValueUvarint63,g_UvarintSize,g_ToUvarint,g_FromUvarint,g_ReadUvarint,g_PutUvarint};
#[cfg(test)] #[path="../../ported/varint_test.rs"] mod f_7ced6d3984a5c62d;
#[cfg(test)] pub(crate) use f_7ced6d3984a5c62d::{g_checkVarint};
