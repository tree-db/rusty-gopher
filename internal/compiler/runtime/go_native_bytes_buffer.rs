//! Canonical Go bytes.Buffer owned-state subset. The checked nominal
//! record and its pointer/Place identity are the ordinary memory backend.
//! No backing alias from NewBuffer, Bytes/Next view, capacity observation,
//! private field access, by-value copy or escaping method is admitted.

use crate::go_interface::{InterfaceValue, MethodKey};
use crate::go_interface_std::{io_error, IoError};
use crate::go_memory::{Ptr, Slice};

pub struct BufferAccess<T> {
    pub state: fn(&T) -> (Slice<u8>, i64),
    pub update: fn(&mut T, Slice<u8>, i64, i8),
    pub fresh: fn(Slice<u8>) -> T,
}

pub fn new_buffer<T: 'static>(seed: Slice<u8>, access: BufferAccess<T>) -> Ptr<T> {
    Ptr::new((access.fresh)(seed))
}

pub fn len<T: Clone + 'static>(receiver: Ptr<T>, access: BufferAccess<T>) -> i64 {
    let (bytes, off) = (access.state)(&receiver.deref_place().load());
    bytes.len() - off
}

pub fn string<T: Clone + 'static>(receiver: Ptr<T>, access: BufferAccess<T>) -> Vec<u8> {
    let (bytes, off) = (access.state)(&receiver.deref_place().load());
    // Go strings are immutable raw-byte snapshots, not Rust UTF-8 text.
    (off..bytes.len()).map(|i| bytes.get(i)).collect()
}

pub fn reset<T: 'static>(receiver: Ptr<T>, access: BufferAccess<T>) {
    // Capacity and borrowed backing views have no authority in the
    // admitted profile; only the logical unread state is observable.
    receiver.deref_place().store((access.fresh)(Slice::default()));
}

pub fn write<T: Clone + 'static>(
    receiver: Ptr<T>, src: Slice<u8>, access: BufferAccess<T>,
) -> (i64, InterfaceValue) {
    let slot = receiver.deref_place();
    let mut state = slot.load();
    let (bytes, off) = (access.state)(&state);
    let n = src.len();
    let mut unread: Vec<u8> = (off..bytes.len()).map(|i| bytes.get(i)).collect();
    // Sample the actual caller value before committing the new state.
    unread.extend(src.to_vec());
    (access.update)(&mut state, Slice::literal(unread), 0, 0);
    slot.store(state);
    (n, InterfaceValue::nil())
}

pub fn read<T: Clone + 'static>(
    receiver: Ptr<T>, dst: Slice<u8>, access: BufferAccess<T>, error_method: MethodKey,
) -> (i64, InterfaceValue) {
    let slot = receiver.deref_place();
    let mut state = slot.load();
    let (bytes, off) = (access.state)(&state);
    if off >= bytes.len() {
        slot.store((access.fresh)(Slice::default()));
        if dst.len() == 0 { return (0, InterfaceValue::nil()); }
        return (0, io_error(IoError::Eof, error_method));
    }
    let n = dst.len().min(bytes.len() - off);
    // Even overlapping caller destination descriptors are assigned
    // in source byte order; the buffer's own backing is not exposed.
    let values: Vec<u8> = (0..n).map(|j| bytes.get(off + j)).collect();
    for (j, value) in values.into_iter().enumerate() {
        dst.set(j as i64, value);
    }
    (access.update)(&mut state, bytes, off + n, if n > 0 { -1 } else { 0 });
    slot.store(state);
    (n, InterfaceValue::nil())
}

pub fn read_byte<T: Clone + 'static>(
    receiver: Ptr<T>, access: BufferAccess<T>, error_method: MethodKey,
) -> (u8, InterfaceValue) {
    let slot = receiver.deref_place();
    let mut state = slot.load();
    let (bytes, off) = (access.state)(&state);
    if off >= bytes.len() {
        slot.store((access.fresh)(Slice::default()));
        return (0, io_error(IoError::Eof, error_method));
    }
    let b = bytes.get(off);
    (access.update)(&mut state, bytes, off + 1, -1);
    slot.store(state);
    (b, InterfaceValue::nil())
}
