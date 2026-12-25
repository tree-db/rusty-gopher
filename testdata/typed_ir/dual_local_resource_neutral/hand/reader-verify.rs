#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault, Receiver};

pub(super) fn invoke(receiver: Receiver<'_>, a0: Arg0, _callbacks: Callbacks) -> Result<(), Fault> {
    receiver.with_state_mut(|state| state.set_verify(a0))?;
    Ok(())
}
