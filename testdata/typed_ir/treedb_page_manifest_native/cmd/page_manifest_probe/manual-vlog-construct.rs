#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault};
use crate::go_native_local_inventory::{
    new_local_inventory, with_local_inventory_ref, LocalInventoryFault,
    LocalInventoryHandle, OpenedLocalFile,
};

// The exact original constructor samples verifyChecksums and the
// defaultFrameCacheMaxBytes constant. This first selected metadata-only
// lifetime owns segment files and the observed captured-size state.
// Original cache/dictionary/pool fields are outside this hand layout:
// admission must prove no selected observer of those private fields
// or their effects, not assume a general vlogStore implementation.
const DEFAULT_FRAME_CACHE_MAX_BYTES: i64 = 4 << 20;

pub(crate) struct State {
    _verify_checksums: bool,
    segments: LocalInventoryHandle<bool>,
    _cache_max_bytes: i64,
}

impl State {
    // Own the original private registerSegment suboperation only for
    // this selected scanner. Each row retains the actual fileID, raw
    // path, one captured handle size, one real open File serving both
    // reader and closer, and actual allowCompactLeaf callback result.
    pub(crate) fn register(
        &self,
        file_id: u32,
        file: OpenedLocalFile,
        allow_compact_leaf: bool,
    ) -> Result<(), LocalInventoryFault> {
        with_local_inventory_ref(&self.segments, |segments| {
            segments.insert(file_id, file, allow_compact_leaf)
        })
    }

    pub(crate) fn contains(
        &self,
        file_id: u32,
        min_bytes: u64,
    ) -> Result<bool, LocalInventoryFault> {
        with_local_inventory_ref(&self.segments, |segments| {
            segments.has_captured_minimum(file_id, min_bytes)
        })
    }

    // Consume the actual owner after the generated lifetime has ended.
    // The generic inventory detaches its map before dropping real Files.
    // This is not a host close errno/errors.Join or decoder-cache claim.
    pub(crate) fn retire(self) -> Result<(), LocalInventoryFault> {
        with_local_inventory_ref(&self.segments, |segments| segments.retire())
    }
}

pub(super) fn invoke(a0: Arg0, _callbacks: Callbacks) -> Result<State, Fault> {
    Ok(State {
        _verify_checksums: a0,
        segments: new_local_inventory::<bool>(),
        _cache_max_bytes: DEFAULT_FRAME_CACHE_MAX_BYTES,
    })
}
