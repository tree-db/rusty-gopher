#![forbid(unsafe_code)]

use super::{Callbacks, Fault, State};

// The generated retirement takes the sole actual State out of the
// live owner first. Detach all real opened segments and retire them;
// do not retain a resource header or reopen/stat paths. Selected
// normal successful close only, not arbitrary host close errors,
// repeated close observations, or unselected cache/decoder behavior.
pub(super) fn invoke(state: State, _callbacks: Callbacks) -> Result<(), Fault> {
    state.retire()
        .map_err(|_| Fault::Unsupported("supported normal segment retirement refused"))
}
