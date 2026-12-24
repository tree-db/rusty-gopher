use super::{Arg0, Result0};

pub(super) fn invoke(state: &crate::manual_external_startup::RootValue, index: Arg0) -> Result0 {
    state.get(index)
}
