#![forbid(unsafe_code)]

use super::{Callbacks, Fault, State};

// The generated owner takes State once before invoking this hand entry.
// Consume it and retire the real files without retaining a receiver or
// inventing Go host-close errno / errors.Join behavior.
pub(super) fn invoke(state: State, _callbacks: Callbacks) -> Result<(), Fault> {
    state.retire()
        .map_err(|_| Fault::Unsupported("supported normal inventory retirement refused"))
}
