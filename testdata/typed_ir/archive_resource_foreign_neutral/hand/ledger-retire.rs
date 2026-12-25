#![forbid(unsafe_code)]

use super::{Callbacks, Fault, State};

pub(super) fn invoke(_state: State, _callbacks: Callbacks) -> Result<(), Fault> {
    Ok(())
}
