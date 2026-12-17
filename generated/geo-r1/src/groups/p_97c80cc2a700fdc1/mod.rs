#[path="../../ported/r1/doc.rs"] mod f_acb7e59aaced7c70;
#[path="../../ported/r1/interval.rs"] mod f_766c6dbf6fecb3fd;
pub use f_766c6dbf6fecb3fd::{g_Interval,g_EmptyInterval,g_IntervalFromPoint,g_epsilon,g_machineEpsilon64};
#[cfg(test)] #[path="../../ported/r1/interval_test.rs"] mod f_7a37caf60e53540b;
#[cfg(test)] pub(crate) use f_7a37caf60e53540b::{g_unit,g_negunit,g_half,g_empty};
