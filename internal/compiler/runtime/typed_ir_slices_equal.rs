// Generic stock slices equality loop. Semantics follow Go1.26.3
// src/slices/slices.go (Go Authors; BSD license in
// licenses/GO-STOCK-SLICES.txt). Comparators are supplied by the
// actual typed Go equality or Func value; no Rust blanket Eq bound.
use crate::go_callable::{Func, nil_call};
use crate::go_memory::Slice;

// Both slice headers are already evaluated and copied before this
// call. The length check precedes every element read or callback.
// Load the current left and right values in order at each index,
// releasing their backing borrows before invoking the comparator:
// it may mutate shared backing visible at subsequent indices.
pub(crate) fn equal_by<L: Clone + 'static, R: Clone + 'static>(
    left: Slice<L>,
    right: Slice<R>,
    mut equal: impl FnMut(L, R) -> bool,
) -> bool {
    let n = left.len();
    if n != right.len() {
        return false;
    }
    for i in 0..n {
        let a = left.get(i);
        let b = right.get(i);
        if !equal(a, b) {
            return false;
        }
    }
    true
}

// Keep the actual sampled function value, including nil. An empty
// pair or mismatched length makes no invocation; nonempty equal
// lengths call exactly in index order, through the common Func ABI.
pub(crate) fn equal_func<L: Clone + 'static, R: Clone + 'static>(
    left: Slice<L>,
    right: Slice<R>,
    equal: Func<(L, R), bool>,
) -> bool {
    equal_by(left, right, move |a, b| equal.call_or((a, b), nil_call))
}
