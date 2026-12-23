use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::GoError;
use crate::go_io;
use crate::go_ptr::Ptr;
use crate::go_string::Str;

#[derive(Default)]
struct NullInput {
    err: GoError,
}

fn next(owner: Ptr<NullInput>) -> (ScalarAny, bool) {
    owner.with_mut(|state| {
        if state.err.is_some() {
            return (ScalarAny::Nil, false);
        }
        state.err = go_io::eof();
        (ScalarAny::Nil, true)
    })
}

fn close(owner: Ptr<NullInput>) -> GoError {
    owner.with_mut(|state| state.err = go_io::eof());
    None
}

fn name(_owner: Ptr<NullInput>) -> Str {
    Str::new(b"")
}

pub(crate) fn new_input() -> InputIter {
    InputIter::own(Ptr::new(NullInput::default()), next, name, close)
}

#[cfg(test)]
mod tests {
    use super::new_input;

    #[test]
    fn aliases_share_one_nil_value_and_close() {
        let input = new_input();
        let alias = input.clone();
        let pull = input.as_pull();

        assert!(alias.name().bytes().is_empty());
        let (first, ok) = pull.next();
        assert!(first.is_nil() && ok);
        let (exhausted, ok) = alias.next();
        assert!(exhausted.is_nil() && !ok);

        let another = new_input();
        let another_pull = another.as_pull();
        assert!(another.clone().close().is_none());
        let (closed, ok) = another_pull.next();
        assert!(closed.is_nil() && !ok);
        assert!(another.close().is_none());
    }
}
