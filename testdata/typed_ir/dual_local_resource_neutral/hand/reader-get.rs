#![forbid(unsafe_code)]

use super::{Arg0, Callbacks, Fault, Outcome, Receiver, SourceRoot, State};
use crate::go_native_readonly_snapshot::ReadonlyByteView;

// The returned descriptor borrows the same immutable original resource
// backing. No copying/fresh Slice construction, raw pointer, or hand
// materialization; checked generated bridge and actual caller proof own
// that boundary (including no capacity/tail/write/escape observer).
pub(super) fn invoke(
    receiver: Receiver<'_>,
    a0: Arg0,
    _callbacks: Callbacks,
) -> Outcome<ReadonlyByteView> {
    Outcome::from_state(receiver.with_state(|state| {
        if state.is_closed() || a0 >= state.blocks() {
            return Outcome::SourceError(SourceRoot::Role_bounds);
        }
        let Some(start) = a0.checked_mul(State::BLOCK_SIZE) else {
            return Outcome::Unsupported(Fault::Unsupported("actual block offset outside supported extent"));
        };
        let view = match state.window(start, State::BLOCK_SIZE) {
            Ok(view) => view,
            Err(fault) => return Outcome::Unsupported(Fault::from(fault)),
        };
        if view.len() != State::BLOCK_SIZE {
            return Outcome::Unsupported(Fault::Unsupported("different actual borrowed block extent"));
        }
        if state.verify_enabled() {
            let mut sum: u8 = 0;
            for i in 0..State::BLOCK_SIZE - 1 {
                let Some(byte) = view.get(i) else {
                    return Outcome::Unsupported(Fault::Unsupported("actual borrowed checksum byte missing"));
                };
                sum = sum.wrapping_add(byte);
            }
            let Some(expected) = view.get(State::BLOCK_SIZE - 1) else {
                return Outcome::Unsupported(Fault::Unsupported("actual borrowed checksum trailer missing"));
            };
            if sum != expected {
                return Outcome::SourceError(SourceRoot::Role_extent);
            }
        }
        Outcome::Success(view)
    }))
}
