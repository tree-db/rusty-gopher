use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::GoError;
use crate::go_io::{self, Reader};
use crate::go_ptr::Ptr;
use crate::go_string::Str;

struct ReadAllInput {
    reader: Reader,
    fname: Str,
    err: GoError,
}

fn next(owner: Ptr<ReadAllInput>) -> (ScalarAny, bool) {
    let Some(reader) = owner.with_mut(|state| {
        if state.err.is_some() {
            return None;
        }
        // The original stores EOF before io.ReadAll, not only on a
        // successful read. Do not hold the owner borrow across this call.
        state.err = go_io::eof();
        Some(state.reader.clone())
    }) else {
        return (ScalarAny::Nil, false);
    };
    let (bytes, error) = go_io::read_all(reader);
    if let Some(error) = error {
        return (ScalarAny::Error(error), true);
    }
    // The original returns string(cnt), including a real empty string
    // (not nil) when the live input has zero bytes.
    (ScalarAny::Str(bytes.with_values(Str::new)), true)
}

fn close(owner: Ptr<ReadAllInput>) -> GoError {
    owner.with_mut(|state| state.err = go_io::eof());
    None
}

fn name(owner: Ptr<ReadAllInput>) -> Str {
    owner.with(|state| state.fname.clone())
}

pub(crate) fn new_input(reader: Reader, fname: Str) -> InputIter {
    InputIter::own(
        Ptr::new(ReadAllInput { reader, fname, err: None }),
        next, name, close,
    )
}
