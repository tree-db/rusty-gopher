use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::GoError;
use crate::go_io;
use crate::go_ptr::Ptr;
use crate::go_slice::Slice;
use crate::go_string::Str;

struct SlurpInput {
    child: InputIter,
    err: GoError,
}

fn next(owner: Ptr<SlurpInput>) -> (ScalarAny, bool) {
    if owner.with(|state| state.err.is_some()) {
        return (ScalarAny::Nil, false);
    }
    let mut values = Slice::default();
    loop {
        let child = owner.with(|state| state.child.clone());
        let (value, ok) = child.next();
        if !ok {
            owner.with_mut(|state| state.err = go_io::eof());
            // This is still a *boxed* []any if no data was appended.
            return (ScalarAny::Array(values), true);
        }
        let item = match value {
            ScalarAny::Error(error) => {
                owner.with_mut(|state| state.err = Some(error.clone()));
                return (ScalarAny::Error(error), true);
            }
            value => value,
        };
        // The original comma-ok assignment writes a nil error on
        // assertion failure, before appending the incoming real value.
        owner.with_mut(|state| state.err = None);
        values = values.append_values(vec![item], 16, true);
    }
}

fn close(owner: Ptr<SlurpInput>) -> GoError {
    let child = owner.with(|state| state.child.clone());
    if !child.is_nil() {
        // Calls may have effects; ignore the result, not the call.
        let _ = child.close();
        owner.with_mut(|state| {
            state.child = InputIter::default();
            state.err = go_io::eof();
        });
    }
    None
}

fn name(owner: Ptr<SlurpInput>) -> Str {
    let child = owner.with(|state| state.child.clone());
    child.name()
}

pub(crate) fn new_input(child: InputIter) -> InputIter {
    InputIter::own(Ptr::new(SlurpInput { child, err: None }), next, name, close)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::go_cli_null_input;
    use crate::go_error::{error_eq, new_text};

    #[test]
    fn boxed_empty_is_not_absent_and_a_live_null_is_an_element() {
        let closed = go_cli_null_input::new_input();
        assert!(closed.close().is_none());
        let input = new_input(closed);
        let (empty, ok) = input.next();
        assert!(ok);
        match empty {
            ScalarAny::Array(values) => assert!(values.is_nil()),
            _ => panic!("the empty result was not a typed []any"),
        }
        assert!(!input.next().1);

        let input = new_input(go_cli_null_input::new_input());
        let (value, ok) = input.next();
        assert!(ok);
        match value {
            ScalarAny::Array(values) => assert_eq!(values.len(), 1),
            _ => panic!("null should be a single live input element"),
        }
    }

    #[test]
    fn original_child_error_is_returned_without_becoming_an_array_item() {
        fn next_with_error(owner: Ptr<GoError>) -> (ScalarAny, bool) {
            owner.with(|stored| (ScalarAny::Error(stored.clone().unwrap()), true))
        }

        let failure = new_text(Str::new(b"child"));
        let child = InputIter::own(
            Ptr::new(failure.clone()),
            next_with_error,
            |_| Str::new(b"live"),
            |_| None,
        );
        let input = new_input(child);
        assert_eq!(input.name().bytes(), b"live");
        let (value, ok) = input.next();
        assert!(ok);
        match value {
            ScalarAny::Error(observed) => assert!(error_eq(&failure, &Some(observed))),
            _ => panic!("the carrier lost the original child error"),
        }
        assert!(!input.next().1);
    }
}
