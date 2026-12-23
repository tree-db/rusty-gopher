use crate::go_cli_input_choice::Factory;
use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::{GoError, Value};
use crate::go_io;
use crate::go_ptr::Ptr;
use crate::go_slice::Slice;
use crate::go_string::Str;

// Adapters admitted by the existing physical File/Reader plan. In
// particular it owns the actual io.Closer assertion then the live
// interface identity guard. It may not compare input bytes or paths.
pub(crate) struct FilePorts<R> {
    pub(crate) is_nil: fn(&R) -> bool,
    pub(crate) open: fn(Str) -> Result<R, Value>,
    pub(crate) close_if_distinct: fn(R, R),
}

struct FilesInput<R> {
    make: Factory<R>,
    remaining: Slice<Str>,
    stdin: R,
    child: InputIter,
    current: R,
    err: GoError,
    ports: FilePorts<R>,
}

fn current_nil<R: Clone>(owner: &Ptr<FilesInput<R>>) -> bool {
    let (is_nil, current) = owner.with(|s| (s.ports.is_nil, s.current.clone()));
    is_nil(&current)
}

fn close_lease<R: Clone>(owner: &Ptr<FilesInput<R>>) {
    let (close, current, stdin) =
        owner.with(|s| (s.ports.close_if_distinct, s.current.clone(), s.stdin.clone()));
    close(current, stdin);
}

fn close_child<R>(owner: &Ptr<FilesInput<R>>, clear: bool) {
    let child = owner.with(|s| s.child.clone());
    if !child.is_nil() {
        // Ignore the returned error, but not the call's effects.
        let _ = child.close();
        if clear {
            owner.with_mut(|s| s.child = InputIter::default());
        }
    }
}

fn next<R: Clone + Default>(owner: Ptr<FilesInput<R>>) -> (ScalarAny, bool) {
    if owner.with(|s| s.err.is_some()) {
        return (ScalarAny::Nil, false);
    }
    loop {
        if current_nil(&owner) {
            if owner.with(|s| s.remaining.len() == 0) {
                owner.with_mut(|s| s.err = go_io::eof());
                close_child(&owner, true);
                return (ScalarAny::Nil, false);
            }

            let mut name = owner.with_mut(|s| {
                let first = s.remaining.get(0);
                s.remaining = s.remaining.view(Some(1), None, None);
                first
            });
            let borrowed = if name.bytes() == b"-" {
                let (is_nil, stdin) = owner.with(|s| (s.ports.is_nil, s.stdin.clone()));
                if !is_nil(&stdin) {
                    name = Str::new(b"<stdin>");
                    Some(stdin)
                } else {
                    None
                }
            } else {
                None
            };
            if let Some(stdin) = borrowed {
                owner.with_mut(|s| s.current = stdin);
            } else {
                let open = owner.with(|s| s.ports.open);
                match open(name.clone()) {
                    Ok(file) => owner.with_mut(|s| s.current = file),
                    // A failed open discards that filename, not the
                    // prior child/Name or the iterator's live status.
                    Err(error) => return (ScalarAny::Error(error), true),
                }
            }
            close_child(&owner, false);
            let (make, file) = owner.with(|s| (s.make, s.current.clone()));
            let new_child = make(file, name);
            owner.with_mut(|s| s.child = new_child);
        }

        let child = owner.with(|s| s.child.clone());
        let (value, ok) = child.next();
        if ok {
            return (value, ok);
        }
        close_lease(&owner);
        owner.with_mut(|s| s.current = R::default());
    }
}

fn close<R: Clone + Default>(owner: Ptr<FilesInput<R>>) -> GoError {
    if !current_nil(&owner) {
        close_lease(&owner);
        owner.with_mut(|s| {
            s.current = R::default();
            s.err = go_io::eof();
        });
    }
    // A direct Close neither closes nor clears the retained child. An
    // empty current reader does not make this call stop future input.
    None
}

fn name<R>(owner: Ptr<FilesInput<R>>) -> Str {
    let child = owner.with(|s| s.child.clone());
    if child.is_nil() {
        Str::new(b"")
    } else {
        child.name()
    }
}

pub(crate) fn new_input<R: Clone + Default + 'static>(
    make: Factory<R>, remaining: Slice<Str>, stdin: R, ports: FilePorts<R>,
) -> InputIter {
    InputIter::own(
        Ptr::new(FilesInput {
            make,
            remaining,
            stdin,
            child: InputIter::default(),
            current: R::default(),
            err: None,
            ports,
        }),
        next,
        name,
        close,
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::go_error::new_text;

    fn make_child(_reader: u8, name: Str) -> InputIter {
        InputIter::own(
            Ptr::new((name, true)),
            |p| p.with_mut(|s| {
                if std::mem::take(&mut s.1) {
                    (ScalarAny::Str(s.0.clone()), true)
                } else {
                    (ScalarAny::Nil, false)
                }
            }),
            |p| p.with(|s| s.0.clone()),
            |_| None,
        )
    }

    #[test]
    fn failed_open_leaves_last_name_and_close_does_not_clear_child() {
        let input = new_input(
            make_child,
            Slice::literal(vec![Str::new(b"first"), Str::new(b"missing"), Str::new(b"-")]),
            2,
            FilePorts {
                is_nil: |r| *r == 0,
                open: |p| {
                    if p.bytes() == b"missing" {
                        Err(new_text(p).unwrap())
                    } else {
                        assert_eq!(p.bytes(), b"first");
                        Ok(1)
                    }
                },
                close_if_distinct: |cur, stdin| {
                    if cur != stdin {
                        assert_eq!(cur, 1);
                    }
                },
            },
        );
        assert!(input.close().is_none());
        assert!(matches!(input.next(), (ScalarAny::Str(_), true)));
        assert_eq!(input.name().bytes(), b"first");
        assert!(matches!(input.next(), (ScalarAny::Error(_), true)));
        assert_eq!(input.name().bytes(), b"first");
        assert!(matches!(input.next(), (ScalarAny::Str(_), true)));
        assert_eq!(input.name().bytes(), b"<stdin>");
        assert!(input.close().is_none());
        assert_eq!(input.name().bytes(), b"<stdin>");
        assert!(!input.next().1);
    }
}
