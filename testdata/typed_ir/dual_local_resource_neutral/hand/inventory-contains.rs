#![forbid(unsafe_code)]

use super::{Arg0, Arg1, Callbacks, Fault, Receiver, Result0};

pub(super) fn invoke(
    receiver: Receiver<'_>,
    a0: Arg0,
    a1: Arg1,
    _callbacks: Callbacks,
) -> Result<Result0, Fault> {
    receiver.with_state(|state| state.contains(a0, a1))?
        .map_err(|_| Fault::Unsupported("inventory captured-size lookup refused"))
}
