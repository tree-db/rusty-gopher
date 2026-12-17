#[path="../../ported/ewma.rs"] mod f_baed6bb17e05643c;
pub use f_baed6bb17e05643c::{g_AVG_METRIC_AGE,g_DECAY,g_WARMUP_SAMPLES,g_MovingAverage,g_NewMovingAverage,g_SimpleEWMA,g_VariableEWMA};
#[cfg(test)] #[path="../../ported/ewma_test.rs"] mod f_84651ef997ccef68;
#[cfg(test)] pub use f_84651ef997ccef68::{g_testMargin,g_samples,g_withinMargin};
