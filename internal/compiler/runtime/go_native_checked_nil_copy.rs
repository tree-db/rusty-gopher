// Selected generated ordinary nil-destination Copy only. The
// final checked source+IR proof must match the actual append instruction
// and an authenticated stock Go size-class table. Not a global default
// append provider; the explicit nil/extent guards precede any allocation.
use crate::go_memory::{qualified_heap_capacity, Slice};

pub(crate) fn checked_nil_copy(
    destination: Slice<u8>,
    tail: &Slice<u8>,
    maximum: i64,
    go_classes: &[usize],
) -> Slice<u8> {
    assert!(
        destination.is_nil() && destination.len() == 0 && destination.cap() == 0,
        "selected generated Copy requires original nil destination"
    );
    assert!(
        !tail.is_nil() && maximum >= 0 && tail.len() >= 0 && tail.len() <= maximum,
        "selected generated Copy exceeds checked byte view budget or nil guard"
    );
    destination.append_slice(tail, |old, new_len| {
        assert!(old == 0, "selected generated nil Copy changed destination");
        qualified_heap_capacity(old, new_len, 1, false, go_classes)
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    // Small prefix of the actual Go size-class table; scope these direct
    // guard tests to lengths <=16. Stock table custody and growth across
    // all classes are separate actual witness evidence, not these tests.
    const CLASSES: &[usize] = &[0, 8, 16];

    #[test]
    fn nil_copy_grows_and_detaches_or_preserves_nil_empty() {
        let input = Slice::literal(vec![17u8, 18]);
        let copy = checked_nil_copy(Slice::default(), &input, 8, CLASSES);
        assert!(!copy.is_nil());
        assert_eq!((copy.len(), copy.cap(), copy.to_vec()), (2, 8, vec![17, 18]));
        copy.set(0, 99);
        assert_eq!(input.to_vec(), vec![17, 18]);
        let empty = Slice::literal(Vec::<u8>::new());
        assert!(!empty.is_nil());
        assert!(checked_nil_copy(Slice::default(), &empty, 8, CLASSES).is_nil());
    }

    #[test]
    fn wrong_destination_or_budget_refuses_before_mutation() {
        use std::panic::{catch_unwind, AssertUnwindSafe};
        let input = Slice::literal(vec![17u8, 18]);
        let destination = Slice::literal(vec![8u8, 9]);
        let bad = catch_unwind(AssertUnwindSafe(|| {
            checked_nil_copy(destination.clone(), &input, 8, CLASSES)
        }));
        assert_eq!(bad.err().unwrap().downcast_ref::<&str>().copied(), Some("selected generated Copy requires original nil destination"));
        assert_eq!(destination.to_vec(), vec![8, 9]);
        let empty_dst = Slice::<u8>::literal(Vec::new());
        let bad = catch_unwind(AssertUnwindSafe(|| checked_nil_copy(empty_dst.clone(), &input, 8, CLASSES)));
        assert_eq!(bad.err().unwrap().downcast_ref::<&str>().copied(), Some("selected generated Copy requires original nil destination"));
        assert!(!empty_dst.is_nil());
        assert_eq!((empty_dst.len(), empty_dst.cap()), (0, 0));
        let bad = catch_unwind(AssertUnwindSafe(|| {
            checked_nil_copy(Slice::default(), &input, 1, CLASSES)
        }));
        assert_eq!(bad.err().unwrap().downcast_ref::<&str>().copied(), Some("selected generated Copy exceeds checked byte view budget or nil guard"));
        let nil_tail = Slice::<u8>::default();
        let bad = catch_unwind(AssertUnwindSafe(|| checked_nil_copy(Slice::default(), &nil_tail, 8, CLASSES)));
        assert_eq!(bad.err().unwrap().downcast_ref::<&str>().copied(), Some("selected generated Copy exceeds checked byte view budget or nil guard"));
        assert_eq!(input.to_vec(), vec![17, 18]);
    }
}
