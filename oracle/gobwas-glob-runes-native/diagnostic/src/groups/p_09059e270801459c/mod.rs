#[path="../../ported/source.rs"] mod f_a4d006ab5233eeae;
#[cfg(test)] #[path="../../ported/fixture_test.rs"] mod f_9eb54739937d19b3;
#[cfg(test)] pub use f_9eb54739937d19b3::{g_sample,g_create,g_seed,g_measure,g_measureIndirect};
#[cfg(test)] pub(crate) use f_9eb54739937d19b3::{_g_rune_ctor_table_g_table as g_table,g_apply};
