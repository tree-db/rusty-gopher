#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault, Receiver, Result0};
use crate::go_native_local_inventory::{LocalDirectory, LocalEntryKind};

// A first positive local-regular-file scope only. Unsupported host
// failures/closed or duplicate resource states refuse explicitly,
// rather than manufacture the original Go error or a nil success.
pub(super) fn invoke(
    receiver: Receiver<'_>,
    a0: Arg0,
    callbacks: Callbacks,
) -> Result<Result0, Fault> {
    let directory = LocalDirectory::from_canonical_path(a0)
        .map_err(|_| Fault::Unsupported("outside canonical local directory contract"))?;
    let entries = directory.list_complete()
        .map_err(|_| Fault::Unsupported("complete local listing failed"))?;

    for entry in entries {
        let item = entry.classify()
            .map_err(|_| Fault::Unsupported("local entry classification failed"))?;
        if item.kind() == LocalEntryKind::Directory {
            continue;
        }
        // Actual generated original parser, not a filename rule in the
        // hand source. Callbacks occur before entering any state borrow.
        let (id, accepted) = callbacks.callback_parse_id(item.raw_name().to_vec());
        if !accepted {
            continue;
        }
        let file = item.open_regular()
            .map_err(|_| Fault::Unsupported("supported real regular file open/stat failed"))?;
        let (group, _) = callbacks.callback_decode_id(id);
        let tagged = callbacks.callback_keep_tag(group, file.raw_path().to_vec());

        // This owns the original register source suboperation. All
        // callbacks and host acquisition completed before the short
        // outer and inner inventory state borrows. A failed insert
        // refuses; the rejected real File is retired after inner borrow.
        receiver.with_state(move |state| state.register(id, file, tagged))?
            .map_err(|_| Fault::Unsupported("unsupported closed, duplicate, or busy inventory registration"))?;
    }
    Ok(())
}
