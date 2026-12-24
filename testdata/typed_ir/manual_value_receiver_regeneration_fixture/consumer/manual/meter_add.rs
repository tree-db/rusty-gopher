use super::{Receiver, Arg0, Result0};

// The sampled Go value receiver is owned; mutating this copy
// must never mutate the original caller's Meter.
pub(super) fn invoke(mut receiver: Receiver, value: Arg0) -> Result0 {
    receiver.f_0_g_Base = receiver.f_0_g_Base.wrapping_add(value);
    receiver.f_0_g_Base.wrapping_add(receiver.f_1_g_Step)
}
