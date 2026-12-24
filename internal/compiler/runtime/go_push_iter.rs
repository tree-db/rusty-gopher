// Canonical push iterator kernels for Go 1.26.3 strings.SplitSeq and
// slices.Collect. Actual Go Seq is the existing typed Func value, not
// a Rust Iterator or a detached list. These kernels are held until
// actual stock source/instance/startup and heap-profile authorization.
use crate::go_callable::{nil_call, range_run, Func};
use crate::go_memory::{Place, Slice};

// The source splitSeq closure captures mutable s and immutable sep.
// Copies of the returned Go function share the same actual captured
// state. The current tail is updated only *after* yield returns true;
// a callback may reenter that same closure, so do not retain a borrow
// or snapshot the later tail update before invoking it.
pub(crate) fn split_seq(
    input: Vec<u8>,
    separator: Vec<u8>,
) -> Func<(Func<(Vec<u8>,), bool>,), ()> {
    let state = Place::new(input);
    Func::new(move |(yield_value,): (Func<(Vec<u8>,), bool>,)| {
        if separator.is_empty() {
            loop {
                let current = state.load();
                if current.is_empty() {
                    return;
                }
                let width = crate::go_string_range::raw_rune_width(&current);
                let fragment = current[..width].to_vec();
                if !yield_value.call_or((fragment,), nil_call) {
                    return;
                }
                // Read the live captured string after the callback.
                let live = state.load();
                state.store(live[width..].to_vec());
            }
        }
        loop {
            let current = state.load();
            let Some(index) = current.windows(separator.len()).position(|w| w == separator.as_slice()) else {
                // The last source yield does not clear s. Its bool is
                // ignored because there are no subsequent fragments.
                let _ = yield_value.call_or((current,), nil_call);
                return;
            };
            let fragment = current[..index].to_vec();
            if !yield_value.call_or((fragment,), nil_call) {
                return;
            }
            let live = state.load();
            state.store(live[index + separator.len()..].to_vec());
        }
    })
}

// Actual slices.Collect is AppendSeq from a nil slice, using the real
// range-over-function callback. Append each yielded Go value before
// the producer resumes. The compiler supplies the *actual selected*
// element layout and qualified Go heap capacity policy; do not use
// Rust Vec capacity or materialize a different eager intermediate.
pub(crate) fn collect<T: Clone + Default + 'static>(
    seq: Func<(Func<(T,), bool>,), ()>,
    grow: fn(usize, usize) -> usize,
) -> Slice<T> {
    let output = Place::new(Slice::<T>::default());
    let sink = output.clone();
    let yield_body = Func::new(move |(value,): (T,)| {
        let current = sink.load();
        let next = current.append_values(vec![value], grow);
        sink.store(next);
        true
    });
    // Reuse the actual synchronous Go range protocol (including the
    // callback lifetime checks in the common runtime). No store borrow
    // is held across user producer or yield invocation.
    range_run(seq, yield_body);
    output.load()
}
