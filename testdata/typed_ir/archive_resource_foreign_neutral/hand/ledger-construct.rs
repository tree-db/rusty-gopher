#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault};

pub(crate) struct State { pub(crate) enabled: bool }

pub(super) fn invoke(a0: Arg0, _callbacks: Callbacks) -> Result<State, Fault> {
    Ok(State { enabled: a0 })
}
