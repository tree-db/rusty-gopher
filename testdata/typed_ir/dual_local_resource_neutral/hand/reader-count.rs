#![forbid(unsafe_code)]

use super::{Callbacks, Fault, Receiver, Result0};

pub(super) fn invoke(receiver: Receiver<'_>, _callbacks: Callbacks) -> Result<Result0, Fault> {
    receiver.with_state(|state| state.blocks()).map_err(Fault::from)
}
