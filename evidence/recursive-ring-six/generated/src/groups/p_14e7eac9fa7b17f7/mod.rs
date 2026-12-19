#[path="../../ported/container/ring/ring.rs"] mod f_79147b691721e2ca;
pub use f_79147b691721e2ca::{g_Ring,g_New};
#[cfg(test)] #[path="../../ported/container/ring/ring_test.rs"] mod f_570c87eb87e6fd3e;
#[cfg(test)] pub use f_570c87eb87e6fd3e::{g_makeN,g_sumN};
#[cfg(test)] pub(crate) use f_570c87eb87e6fd3e::{g_verify};
