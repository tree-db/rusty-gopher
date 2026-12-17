#[path="../../ported/bitstream.rs"] mod f_42a340da07ce921e;
pub use f_42a340da07ce921e::{g_Bit,g_Zero,g_One,g_BitReader,g_BitWriter,g_NewReader,g_NewWriter};
#[cfg(test)] #[path="../../ported/bitstream_test.rs"] mod f_89c04c2e24417f81;
#[cfg(test)] pub use f_89c04c2e24417f81::{g_eofReader,g_myError,g_badWriter};
