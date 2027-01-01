//! Generic native adapter for the exact pinned Go strings.Reader record.
//! The concrete record and pointer/Place identity are emitted by the
//! common typed memory backend. No alternate Reader reference type exists.

use crate::go_interface::{InterfaceValue, MethodKey};
use crate::go_interface_std::{io_error, new_text_error, IoError};
use crate::go_memory::{Ptr, Slice};

// These noncapturing functions are generated from the actual canonical
// strings.Reader field identities and types. They are not user callbacks,
// never reenter the Go program, and do not manufacture a different record.
pub struct ReaderAccess<T> {
    pub bytes: for<'a> fn(&'a T) -> &'a [u8],
    pub offset: fn(&T) -> i64,
    pub after_read: fn(&mut T, i64),
    pub fresh: fn(Vec<u8>) -> T,
}

pub fn new_reader<T: 'static>(s: Vec<u8>, access: ReaderAccess<T>) -> Ptr<T> {
    Ptr::new((access.fresh)(s))
}

pub fn reset<T: 'static>(receiver: Ptr<T>, s: Vec<u8>, access: ReaderAccess<T>) {
    receiver.deref_place().store((access.fresh)(s));
}

pub fn len<T: Clone + 'static>(receiver: Ptr<T>, access: ReaderAccess<T>) -> i64 {
    let state = receiver.deref_place().load();
    let i = (access.offset)(&state);
    let size = (access.bytes)(&state).len() as i64;
    if i >= size { 0 } else { size - i }
}

pub fn size<T: Clone + 'static>(receiver: Ptr<T>, access: ReaderAccess<T>) -> i64 {
    let state = receiver.deref_place().load();
    (access.bytes)(&state).len() as i64
}

pub fn read<T: Clone + 'static>(
    receiver: Ptr<T>,
    dst: Slice<u8>,
    access: ReaderAccess<T>,
    error_method: MethodKey,
) -> (i64, InterfaceValue) {
    let slot = receiver.deref_place();
    // The ordinary value transfer of this record copies its cursor.
    // Updating the actual slot below retains all pointer/interface aliases.
    // No location borrow is held while writing the destination view.
    let mut state = slot.load();
    let i = (access.offset)(&state);
    let n = {
        let s = (access.bytes)(&state);
        // Stock Reader.Read returns EOF before resetting prevRune.
        if i >= s.len() as i64 {
            return (0, io_error(IoError::Eof, error_method));
        }
        // The admitted constructors/reset and read operations preserve
        // nonnegative indices. Go's unsafe/private field access is not
        // authorized by this adapter.
        let start = usize::try_from(i).expect("invalid strings.Reader offset");
        let n = dst.len().min((s.len() - start) as i64);
        for j in 0..n {
            dst.set(j, s[start + j as usize]);
        }
        n
    };
    // Even an empty destination while data remains resets prevRune;
    // a final successful copy returns nil, and only a later read gets EOF.
    (access.after_read)(&mut state, i + n);
    slot.store(state);
    (n, InterfaceValue::nil())
}

pub fn read_at<T: Clone + 'static>(
    receiver: Ptr<T>,
    dst: Slice<u8>,
    off: i64,
    access: ReaderAccess<T>,
    error_method: MethodKey,
) -> (i64, InterfaceValue) {
    // Go tests a negative offset before touching even a nil receiver.
    // Each negative call creates a fresh errorString object.
    if off < 0 {
        return (0, new_text_error(b"strings.Reader.ReadAt: negative offset".to_vec(), error_method));
    }
    let state = receiver.deref_place().load();
    let s = (access.bytes)(&state);
    if off >= s.len() as i64 {
        return (0, io_error(IoError::Eof, error_method));
    }
    let start = usize::try_from(off).expect("invalid strings.Reader.ReadAt offset");
    let n = dst.len().min((s.len() - start) as i64);
    for j in 0..n {
        dst.set(j, s[start + j as usize]);
    }
    // Positional reads never advance the cursor or reset prevRune.
    // EOF is returned for a short copy, not a successful full copy.
    let err = if n < dst.len() { io_error(IoError::Eof, error_method) } else { InterfaceValue::nil() };
    (n, err)
}
