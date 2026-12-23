use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::{error_eq, GoError};
use crate::go_io::{self, Reader};
use crate::go_native_bufio::BufferedReader;
use crate::go_ptr::Ptr;
use crate::go_string::Str;

struct RawInput {
    reader: BufferedReader,
    fname: Str,
    err: GoError,
}

fn next(owner: Ptr<RawInput>) -> (ScalarAny, bool) {
    // Keep the same underlying buffered cursor and release the record
    // borrow before touching its live Reader. EOF/error is observed only
    // after the actual ReadString operation, just as in the Go body.
    let Some(reader) = owner.with(|state| {
        state.err.is_none().then(|| state.reader.clone())
    }) else {
        return (ScalarAny::Nil, false);
    };
    let (line, status) = reader.read_string(b'\n');
    if status.is_some() {
        let at_eof = error_eq(&status, &go_io::eof());
        owner.with_mut(|state| state.err = status.clone());
        if !at_eof {
            // A non-EOF status discards partial text, but does not
            // flatten or allocate a replacement Go error.
            return (ScalarAny::Error(status.expect("non-nil ReadString error")), true);
        }
        if line.bytes().is_empty() {
            return (ScalarAny::Nil, false);
        }
    }
    let text = if let Some(bytes) = line.bytes().strip_suffix(b"\n") {
        Str::new(bytes)
    } else {
        line
    };
    (ScalarAny::Str(text), true)
}

fn close(owner: Ptr<RawInput>) -> GoError {
    // Original Close changes this iterator's status, not the Reader or
    // an aliased file descriptor owned by the enclosing Files iterator.
    owner.with_mut(|state| state.err = go_io::eof());
    None
}

fn name(owner: Ptr<RawInput>) -> Str {
    owner.with(|state| state.fname.clone())
}

pub(crate) fn new_input(reader: Reader, fname: Str) -> InputIter {
    InputIter::own(
        Ptr::new(RawInput { reader: BufferedReader::new(reader), fname, err: None }),
        next, name, close,
    )
}
