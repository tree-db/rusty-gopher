#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault};
use crate::go_native_local_inventory::{
    new_local_inventory, with_local_inventory_ref, LocalInventoryFault,
    LocalInventoryHandle, OpenedLocalFile,
};

// The outer generated resource owns this non-Clone state. The inner
// inventory handle is trusted private storage, not another Go resource
// identity. The key, opened file/path/captured size and tag preserve the
// original parcel fields without exposing the original private layout.
pub(crate) struct State {
    _capture_tag: bool,
    inventory: LocalInventoryHandle<bool>,
}

impl State {
    pub(crate) fn register(
        &self,
        id: u32,
        file: OpenedLocalFile,
        tagged: bool,
    ) -> Result<(), LocalInventoryFault> {
        with_local_inventory_ref(&self.inventory, |inner| {
            inner.insert(id, file, tagged)
        })
    }

    pub(crate) fn contains(
        &self,
        id: u32,
        minimum: u64,
    ) -> Result<bool, LocalInventoryFault> {
        with_local_inventory_ref(&self.inventory, |inner| {
            inner.has_captured_minimum(id, minimum)
        })
    }

    pub(crate) fn retire(self) -> Result<(), LocalInventoryFault> {
        with_local_inventory_ref(&self.inventory, |inner| inner.retire())
    }
}

pub(super) fn invoke(a0: Arg0, _callbacks: Callbacks) -> Result<State, Fault> {
    Ok(State {
        _capture_tag: a0,
        inventory: new_local_inventory::<bool>(),
    })
}
