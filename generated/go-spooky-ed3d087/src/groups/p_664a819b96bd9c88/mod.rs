#[path="../../ported/spooky.rs"] mod f_19e0a5ee6e20fbdf;
pub use f_19e0a5ee6e20fbdf::{g_sc_numVars,g_sc_blockSize,g_sc_bufSize,g_sc_const,g_rot64,g_shortMix,g_shortEnd,g_Short,g_mix,g_endPartial,g_end,g_Hash128,g_Hash64,g_Hash64Seed,g_Hash32,g_Hash32Seed,g_Spooky,g_New};
#[cfg(test)] #[path="../../ported/bench_test.rs"] mod f_d85e4bbdd3120d2d;
#[cfg(test)] #[path="../../ported/spooky_test.rs"] mod f_3982d50f28581a4e;
#[cfg(test)] pub use f_3982d50f28581a4e::{g__Golden};
#[cfg(test)] pub(crate) use f_3982d50f28581a4e::{g_shortGolden};
