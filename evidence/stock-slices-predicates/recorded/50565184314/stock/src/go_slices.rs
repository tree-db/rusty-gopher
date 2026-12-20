use crate::go_slice::Slice;

pub(crate) fn index_func<T: Clone + Default, F: FnMut(T) -> bool>(s: Slice<T>, mut pred: Option<F>) -> i64 {
    let len = s.len();
    for i in 0..len {
        let item = s.get(i as usize);
        if pred.as_mut().expect("call of nil predicate")(item) {
            return i;
        }
    }
    -1
}
