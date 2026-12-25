#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault, Receiver, Result0};

pub(super) fn invoke(receiver: Receiver<'_>, a0: Arg0, _callbacks: Callbacks) -> Result<Result0, Fault> {
    Ok(receiver.with_state(|state| state.enabled && a0 % 2 == 0)?)
}
