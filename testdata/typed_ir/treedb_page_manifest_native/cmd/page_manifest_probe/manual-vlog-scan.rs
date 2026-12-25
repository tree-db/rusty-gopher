#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault, Receiver, Result0};
use crate::go_native_local_inventory::{LocalDirectory, LocalEntryKind};

// First explicitly selected immutable local regular-file profile.
// Actual original scanLocalDir's missing-directory, other host-error,
// closed or duplicate registration branches are not represented as
// invented nil/Go error results. Outside the proven present-directory,
// successful registration profile, refuse with the separate hand Fault.
pub(super) fn invoke(
    receiver: Receiver<'_>,
    a0: Arg0,
    callbacks: Callbacks,
) -> Result<Result0, Fault> {
    let directory = LocalDirectory::from_canonical_path(a0)
        .map_err(|_| Fault::Unsupported("outside canonical local segment directory contract"))?;
    let entries = directory.list_complete()
        .map_err(|_| Fault::Unsupported("complete local segment listing failed"))?;

    // Go os.ReadDir's successful result has sorted raw names. Preserve
    // its directory skip and original generated name parser before
    // acquiring each accepted actual local file.
    for entry in entries {
        let item = entry.classify()
            .map_err(|_| Fault::Unsupported("local segment entry classification failed"))?;
        if item.kind() == LocalEntryKind::Directory {
            continue;
        }
        let (file_id, accepted) = callbacks.callback_parse_id(item.raw_name().to_vec());
        if !accepted {
            continue;
        }
        // The canonical directory/one raw filename token has the exact
        // selected filepath.Join path. Acquire one real open owner and
        // sample its size once on that handle; no path restat/reopen.
        let file = item.open_regular()
            .map_err(|_| Fault::Unsupported("supported regular segment open/stat failed"))?;

        // Keep the exact actual original generated decode and compact
        // flag callbacks in source order, using the actual returned
        // lane and same acquired path. No filename/ID rewrite here.
        let (lane, _) = callbacks.callback_decode_id(file_id);
        let allow_compact_leaf = callbacks.callback_compact_leaf(lane, file.raw_path().to_vec());

        // All callbacks/host acquisition occur before the short shared
        // state borrow. The private register operation owns this row;
        // any rejected real File is retired by the inventory kernel.
        receiver.with_state(move |state| state.register(file_id, file, allow_compact_leaf))?
            .map_err(|_| Fault::Unsupported("unsupported closed, duplicate, or busy segment registration"))?;
    }
    Ok(())
}
