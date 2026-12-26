//! Explicit no-growth derived Copy bridge. This is not a Go heap
//! capacity model. Only an exact checked source/IR append site may call
//! it, with the source row bound and independently checked destination
//! capacity. Unsupported values refuse before destination mutation.
use crate::go_memory::Slice;
pub(crate) fn checked_copy(dst: Slice<u8>, tail: &Slice<u8>, max_view: i64, min_capacity: i64) -> Slice<u8> {
    assert!(max_view >= 0 && min_capacity >= max_view && !dst.is_nil()
        && dst.len() == 0 && dst.cap() >= min_capacity && tail.len() <= max_view,
        "unsupported checked derived copy source or destination capacity");
    dst.append_slice(tail, |_old, _new_len| panic!("unsupported checked derived copy growth"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::panic::{catch_unwind, AssertUnwindSafe};

    #[test]
    fn exact_non_growing_copy_preserves_destination_and_empty_identity() {
        let base = Slice::literal(vec![99u8; 8]);
        let tail = Slice::literal(vec![17u8, 18]);
        let dst = base.view(None, Some(0), None);
        let out = checked_copy(dst, &tail, 2, 8);
        assert_eq!((out.len(), out.cap()), (2, 8));
        assert_eq!((base.get(0), base.get(1)), (17, 18));
        out.set(1, 42);
        assert_eq!(base.get(1), 42);
        assert_eq!(tail.to_vec(), vec![17,18]);
        let empty = Slice::literal(Vec::<u8>::new());
        let retained = checked_copy(base.view(None, Some(0), None), &empty, 2, 8);
        assert!(!retained.is_nil());
        assert_eq!((retained.len(), retained.cap()), (0, 8));
        retained.view(None, Some(8), None).set(0, 77);
        assert_eq!(base.get(0), 77);
        // append(dst[:0], nil...) retains the exact existing nonnil
        // zero-length destination header/backing and performs no write.
        let nil = Slice::<u8>::default();
        let before = base.to_vec();
        let retained_nil = checked_copy(base.view(None, Some(0), None), &nil, 2, 8);
        assert!(!retained_nil.is_nil());
        assert_eq!((retained_nil.len(), retained_nil.cap()), (0, 8));
        assert_eq!(base.to_vec(), before);
        retained_nil.view(None, Some(8), None).set(1, 73);
        assert_eq!(base.get(1), 73);
    }

    fn assert_capacity_refusal(result: std::thread::Result<Slice<u8>>) {
        let Err(fault) = result else { panic!("unexpected successful out-of-bound copy") };
        let message = fault.downcast_ref::<&'static str>().copied()
            .or_else(|| fault.downcast_ref::<String>().map(String::as_str));
        assert_eq!(message, Some("unsupported checked derived copy source or destination capacity"));
    }

    #[test]
    fn out_of_bound_or_growth_refuses_before_destination_write() {
        let base = Slice::literal(vec![99u8; 8]);
        let oversized = Slice::literal(vec![1u8, 2, 3]);
        let denied = catch_unwind(AssertUnwindSafe(|| checked_copy(base.view(None, Some(0), None), &oversized, 2, 8)));
        assert_capacity_refusal(denied);
        assert_eq!(base.to_vec(), vec![99u8; 8]);
        let small = Slice::literal(vec![55u8]);
        let two = Slice::literal(vec![1u8, 2]);
        let denied = catch_unwind(AssertUnwindSafe(|| checked_copy(small.view(None, Some(0), None), &two, 2, 8)));
        assert_capacity_refusal(denied);
        assert_eq!(small.to_vec(), vec![55u8]);
        // A nil spread does not bypass the existing destination guards.
        let nil = Slice::<u8>::default();
        let denied = catch_unwind(AssertUnwindSafe(|| checked_copy(Slice::<u8>::default(), &nil, 2, 8)));
        assert_capacity_refusal(denied);
        let denied = catch_unwind(AssertUnwindSafe(|| checked_copy(small.view(None, Some(0), None), &nil, 2, 8)));
        assert_capacity_refusal(denied);
        assert_eq!(small.to_vec(), vec![55u8]);
        let denied = catch_unwind(AssertUnwindSafe(|| checked_copy(base.view(None, Some(1), None), &nil, 2, 8)));
        assert_capacity_refusal(denied);
        assert_eq!(base.to_vec(), vec![99u8; 8]);
    }
}
