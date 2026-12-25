#![forbid(unsafe_code)]

use super::{Callbacks, Fault, State};

// Consume the actual generated owner's state exactly once. Unknown host
// close error parity is not claimed by the first supported normal route.
pub(super) fn invoke(state: State, _callbacks: Callbacks) -> Result<(), Fault> {
    state.retire();
    Ok(())
}
